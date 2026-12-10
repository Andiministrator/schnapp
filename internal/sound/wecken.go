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

// starteMitEingabe startet prog mit einer Eingabe-Leitung; Naht für Tests. Zurück kommen die Leitung, das Warten auf
// das Ende und beende, das genau diesen gestarteten Prozess beendet (Kill über das beim Start erhaltene Handle, nie
// über einen Namen). Anders als starte ohne eigene Sitzung: Endet Schnapp, schließt sich die Leitung.
var starteMitEingabe = func(prog string, args ...string) (io.WriteCloser, func() error, func(), error) {
	c := exec.Command(prog, args...)
	c.Dir = "/"
	c.Env = ohneWaylandSocket(os.Environ())
	ein, err := c.StdinPipe()
	if err != nil {
		return nil, nil, nil, err
	}
	if err := c.Start(); err != nil {
		return nil, nil, nil, err
	}
	return ein, c.Wait, func() { _ = c.Process.Kill() }, nil
}

// weckFrist ist die Zeitgrenze, weckNachlauf die Frist, in der das Programm nach dem Schließen der Leitung enden muss,
// bevor es beendet wird; Nähte für Tests. Endet ein Programm binnen weckAnlauf von selbst (eine alte pw-play-Fassung
// ohne --raw, PipeWire läuft nicht), nimmt der Lauf das nächste Programm (F-1594, Kritik B-5).
var (
	weckFrist    = WeckDauer
	weckNachlauf = 2 * time.Second
	weckAnlauf   = time.Second
)

// Wecke startet den stillen Strom und gibt die Funktion zurück, die ihn beendet (mehrfach rufbar). Fehlt beides oder
// startet nichts, ist Stopp wirkungslos — dann bleibt es beim alten Verhalten. Zurück kommt auch das zuerst gestartete
// Programm (leer ohne) für das Protokoll; ein späterer Rückfall im Hintergrund steht dort nicht.
func Wecke() (stopp func(), programm string) {
	ab := 0
	ein, warte, beende, p, ok := starteWeckprogramm(&ab)
	if !ok {
		return func() {}, ""
	}
	fertig := make(chan struct{})
	var einmal sync.Once
	stopp = func() { einmal.Do(func() { close(fertig) }) }
	ende := time.Now().Add(weckFrist) // die Obergrenze gilt für alle Programme zusammen
	imHintergrund(func() {
		for {
			start := time.Now()
			selbst := wecklauf(ein, warte, beende, fertig, time.Until(ende))
			if !selbst || time.Since(start) >= weckAnlauf || gestoppt(fertig) {
				return
			}
			if ein, warte, beende, _, ok = starteWeckprogramm(&ab); !ok {
				return
			}
		}
	})
	return stopp, p
}

// starteWeckprogramm startet das erste Programm ab weckProgramme[*ab], das sich findet und startet, und rückt *ab
// dahinter.
func starteWeckprogramm(ab *int) (ein io.WriteCloser, warte func() error, beende func(), p string, ok bool) {
	for ; *ab < len(weckProgramme); *ab++ {
		w := weckProgramme[*ab]
		pfad, err := suche(w.name)
		if err != nil {
			continue
		}
		if ein, warte, beende, err = starteMitEingabe(pfad, w.args...); err != nil {
			continue
		}
		*ab++
		return ein, warte, beende, pfad, true
	}
	return nil, nil, nil, "", false
}

// gestoppt meldet, ob Stopp schon gerufen ist.
func gestoppt(fertig <-chan struct{}) bool {
	select {
	case <-fertig:
		return true
	default:
		return false
	}
}

// wecklauf schreibt Stille, bis Stopp, Frist oder ein Schreibfehler (Programm liest nicht mehr) kommt. Das Schließen
// der Leitung geschieht von außen und löst auch ein blockiertes Schreiben, wenn das Programm hängt und nicht liest
// (Kritik B-1). Endet das Programm danach nicht binnen weckNachlauf, wird es beendet: Auch dann bleibt nichts zurück.
// selbst meldet, dass das Programm von sich aus aufhörte zu lesen (weder Stopp noch Frist).
func wecklauf(ein io.WriteCloser, warte func() error, beende func(), fertig <-chan struct{}, frist time.Duration) (selbst bool) {
	geschrieben := make(chan struct{})
	go func() { schreibeStille(ein); close(geschrieben) }()
	select {
	case <-fertig:
	case <-time.After(frist):
	case <-geschrieben:
		selbst = true
	}
	_ = ein.Close()
	<-geschrieben
	ende := make(chan struct{})
	go func() { _ = warte(); close(ende) }()
	select {
	case <-ende:
	case <-time.After(weckNachlauf):
		beende()
		<-ende
	}
	return selbst
}

// schreibeStille schreibt Nullen, bis das Schreiben scheitert (Leitung geschlossen oder Programm liest nicht mehr). Die
// Leitung bremst von selbst auf Abspieltempo.
func schreibeStille(ein io.Writer) {
	stille := make([]byte, weckStueck)
	for {
		if _, err := ein.Write(stille); err != nil {
			return
		}
	}
}
