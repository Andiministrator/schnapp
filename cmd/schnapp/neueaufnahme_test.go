// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/capture"
	"github.com/Andiministrator/schnapp/internal/ui"
)

// ADR-0046 Punkt 7, Kritik K-7: Nur genau das interne Argument schließt geerbte Deskriptoren ab 3 und nimmt dann auf
// wie ohne Argumente; jede andere Liste bleibt unberührt.
func TestNeueAufnahmeArgs(t *testing.T) {
	var ab []int
	schliesse := func(n int) []int { ab = append(ab, n); return nil }
	if got, aus := neueAufnahmeArgs([]string{ui.NeueAufnahmeArgument}, schliesse); len(got) != 0 || !aus || !slices.Equal(ab, []int{3}) {
		t.Errorf("internes Argument: %v (aus dem Editor %v), geschlossen ab %v", got, aus, ab)
	}
	// ADR-0042 Nachtrag 2: genau ein --delay=… danach geht an die gewöhnliche Prüfung weiter.
	ab = nil
	if got, aus := neueAufnahmeArgs([]string{ui.NeueAufnahmeArgument, "--delay=5"}, schliesse); !slices.Equal(got, []string{"--delay=5"}) ||
		!aus || !slices.Equal(ab, []int{3}) {
		t.Errorf("mit Verzögerung: %v, geschlossen ab %v", got, ab)
	}
	// ADR-0046 Nachtrag 5: genau ein --scroll danach ebenso (Menü Datei → „Scrolling capture“).
	ab = nil
	if got, aus := neueAufnahmeArgs([]string{ui.NeueAufnahmeArgument, "--scroll"}, schliesse); !slices.Equal(got, []string{"--scroll"}) ||
		!aus || !slices.Equal(ab, []int{3}) {
		t.Errorf("lange Seite: %v, geschlossen ab %v", got, ab)
	}
	for _, args := range [][]string{nil, {"--region"}, {ui.NeueAufnahmeArgument, "x"}, {"mcp"}, {ui.NeueAufnahmeArgument, "--scroll=1"},
		{ui.NeueAufnahmeArgument, "--scroll", "--delay=3"}, {ui.NeueAufnahmeArgument, "--scrollx"},
		{ui.NeueAufnahmeArgument, "--delay=5", "--window"}, {ui.NeueAufnahmeArgument, "--delay"}, {"--delay=5", ui.NeueAufnahmeArgument}} {
		ab = nil
		if got, aus := neueAufnahmeArgs(args, schliesse); !slices.Equal(got, args) || aus || ab != nil {
			t.Errorf("%v: %v, geschlossen %v", args, got, ab)
		}
	}
}

// ADR-0046 Nachtrag 4, Karte #448: Eine Aufnahme aus Strg+N wartet vor der Verbindung zu KWin, bis das minimierte
// Editorfenster ausgeblendet ist; mit Verzögerung deckt der Countdown die Zeit, ohne Strg+N wird nicht gewartet.
func TestNeueAufnahmeWartetNachMinimieren(t *testing.T) {
	l := neuerLauf(t)
	var folge []string
	q := l.an.quelle
	l.an.quelle = func(capture.Erkannt) (capture.Quelle, error) {
		folge = append(folge, "quelle")
		return q(capture.Erkannt{})
	}
	l.an.warte = func(int, io.Writer) bool { folge = append(folge, "countdown"); return false }
	l.an.nachMinimieren = func() { folge = append(folge, "pause") }
	l.fuehre(Auftrag{Modus: ModusFenster})
	if got := strings.Join(folge, ","); got != "pause,quelle" {
		t.Errorf("aus dem Editor: %v", got)
	}
	folge = nil
	l.fuehre(Auftrag{Modus: ModusFenster, Verzoegerung: 3})
	if got := strings.Join(folge, ","); got != "countdown,quelle" {
		t.Errorf("mit Verzögerung: %v", got)
	}
	folge = nil
	l.an.nachMinimieren = nil
	l.fuehre(Auftrag{Modus: ModusFenster})
	if got := strings.Join(folge, ","); got != "quelle" {
		t.Errorf("ohne Strg+N: %v", got)
	}
}

// Kritik #448 K-4: main setzt die Pause genau für Strg+N, mit minimierPause; sonst keine.
func TestMitPause(t *testing.T) {
	var geschlafen []time.Duration
	schlaf := func(d time.Duration) { geschlafen = append(geschlafen, d) }
	if an := mitPause(anschluesse{}, false, schlaf); an.nachMinimieren != nil {
		t.Error("Pause ohne Strg+N")
	}
	an := mitPause(anschluesse{}, true, schlaf)
	if an.nachMinimieren == nil {
		t.Fatal("keine Pause bei Strg+N")
	}
	an.nachMinimieren()
	if len(geschlafen) != 1 || geschlafen[0] != minimierPause {
		t.Errorf("geschlafen %v, Soll [%v]", geschlafen, minimierPause)
	}
	// Verify S14 V-9: die Pause selbst muss die Animation decken (rund 250 ms, ADR-0046 Nachtrag 4)
	if minimierPause < 500*time.Millisecond || minimierPause > time.Second {
		t.Errorf("minimierPause %v außerhalb 0,5 bis 1 s", minimierPause)
	}
}
