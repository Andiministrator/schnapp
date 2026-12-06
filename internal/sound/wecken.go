// SPDX-License-Identifier: GPL-3.0-or-later

package sound

import (
	"io"
	"os"
	"os/exec"
	"sync"
	"time"
)

// Wecken der Audioausgabe (ADR-0066 Nachtrag 4): PipeWire legt eine Ausgabe schlafen, solange nichts spielt; beim ersten
// Ton wacht sie erst auf — bei USB- und HDMI-Audio oft eine halbe bis ganze Sekunde, und das Auslösegeräusch kam erst
// nach dem Editor-Fenster (Echtprobe Andi 06.12.2026). Wecke hält die Ausgabe mit einem stillen Strom wach, bis Stopp
// gerufen wird; das Auslösegeräusch klingt dann sofort.

// WeckDauer ist die harte Obergrenze eines Weckstroms: danach endet er von selbst, auch ohne Stopp.
const WeckDauer = 90 * time.Second

// Rohformat des stillen Stroms: 48 kHz, Stereo, 16 Bit — jede Ausgabe nimmt das an.
const (
	weckRate     = 48000
	weckBytesSek = weckRate * 2 * 2
	weckStueck   = weckBytesSek / 20 // 50 ms je Schreiben
)

// weckProgramme: pw-play, sonst paplay, je mit den Angaben für Rohdaten von der Standardeingabe.
var weckProgramme = []struct {
	name string
	args []string
}{
	{"pw-play", []string{"--raw", "--rate", "48000", "--channels", "2", "--format", "s16", "-"}},
	{"paplay", []string{"--raw", "--rate=48000", "--channels=2", "--format=s16le"}},
}

// starteMitEingabe startet prog mit einer Eingabe-Leitung; Naht für Tests. Anders als starte ohne eigene Sitzung: Endet
// Schnapp, schließt sich die Leitung, und das Programm endet mit.
var starteMitEingabe = func(prog string, args ...string) (io.WriteCloser, func() error, error) {
	c := exec.Command(prog, args...)
	c.Dir = "/"
	c.Env = ohneWaylandSocket(os.Environ())
	ein, err := c.StdinPipe()
	if err != nil {
		return nil, nil, err
	}
	if err := c.Start(); err != nil {
		return nil, nil, err
	}
	return ein, c.Wait, nil
}

// weckFrist ist die Zeitgrenze; Naht für Tests.
var weckFrist = WeckDauer

// Wecke startet den stillen Strom und gibt die Funktion zurück, die ihn beendet (mehrfach rufbar). Fehlt beides oder
// startet nichts, ist Stopp wirkungslos — dann bleibt es beim alten Verhalten. Zurück kommt auch das gestartete
// Programm (leer ohne) für das Protokoll.
func Wecke() (stopp func(), programm string) {
	for _, w := range weckProgramme {
		p, err := suche(w.name)
		if err != nil {
			continue
		}
		ein, warte, err := starteMitEingabe(p, w.args...)
		if err != nil {
			continue
		}
		fertig := make(chan struct{})
		var einmal sync.Once
		stopp = func() { einmal.Do(func() { close(fertig) }) }
		imHintergrund(func() { schreibeStille(ein, fertig, weckFrist); _ = warte() })
		return stopp, p
	}
	return func() {}, ""
}

// schreibeStille schreibt Nullen, bis fertig geschlossen wird, die Frist abläuft oder das Programm nicht mehr liest;
// dann schließt es die Leitung (das Programm endet). Die Leitung bremst von selbst auf Abspieltempo.
func schreibeStille(ein io.WriteCloser, fertig <-chan struct{}, frist time.Duration) {
	defer ein.Close()
	stille := make([]byte, weckStueck)
	ende := time.After(frist)
	for {
		select {
		case <-fertig:
			return
		case <-ende:
			return
		default:
		}
		if _, err := ein.Write(stille); err != nil {
			return
		}
	}
}
