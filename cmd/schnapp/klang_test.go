// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"image"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/selection"
	"github.com/Andiministrator/schnapp/internal/settings"
	"github.com/Andiministrator/schnapp/internal/ui"
)

// ADR-0066 Punkt 1: Das Auslösegeräusch folgt [capture] sound, nur bei Aufnahmen und nie mit --output.
func TestPlaneKlang(t *testing.T) {
	an, aus := settings.Voreinstellungen(), settings.Voreinstellungen()
	aus.Klang = false
	if !plane(Aufruf{Modus: ModusBereich}, an).Klang || plane(Aufruf{Modus: ModusBereich}, aus).Klang {
		t.Error("Einstellung wirkt nicht")
	}
	if plane(Aufruf{Modus: ModusBereich, Ausgabe: "x.png"}, an).Klang {
		t.Error("Klang mit --output")
	}
	if plane(Aufruf{Modus: ModusOeffnen, Datei: "x.png"}, an).Klang {
		t.Error("Klang beim Öffnen einer Datei")
	}
}

// Punkt 2: einmal je Aufnahme, vor dem Ablegen; ohne Klang im Auftrag still.
func TestAufnahmeSpieltKlang(t *testing.T) {
	for _, mit := range []bool{true, false} {
		l := neuerLauf(t)
		n := 0
		l.an.klang = func(io.Writer) { n++ }
		l.fuehre(Auftrag{Modus: ModusFenster, Klang: mit})
		if soll := map[bool]int{true: 1, false: 0}[mit]; n != soll {
			t.Errorf("Klang %v: %d mal gespielt", mit, n)
		}
	}
	// --output: speichere spielt nichts, auch wenn der Auftrag es verlangte (plane setzt es dort nie).
	n := 0
	an := anschluesse{klang: func(io.Writer) { n++ }}
	var aus, fehler bytes.Buffer
	b := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	an.speichere(b, b.Rect, Auftrag{Ausgabe: filepath.Join(t.TempDir(), "a.png"), Klang: true}, &aus, &fehler)
	if n != 0 {
		t.Errorf("--output: %d mal gespielt", n)
	}
}

// Nachtrag 4: Beim Bereich spielt das Geräusch beim Auslösen — nach dem Einfrieren der Monitore, vor dem Overlay —,
// genau einmal, auch wenn danach abgebrochen oder die Auswahl verworfen wird (wie Spectacle und Kameras).
func TestBereichKlangBeimAusloesen(t *testing.T) {
	l := neuerLauf(t)
	l.overlayErg = ui.OverlayErgebnis{Monitor: 0, Bereich: image.Rect(0, 0, 2, 2)}
	var folge []string
	l.an.klang = func(io.Writer) { folge = append(folge, "klang") }
	ov := l.an.overlay
	l.an.overlay = func(b []ui.MonitorBild, m selection.Modus, beiErgebnis func(ui.OverlayErgebnis)) (ui.OverlayErgebnis, error) {
		folge = append(folge, "overlay")
		return ov(b, m, beiErgebnis)
	}
	if code, _, f := l.fuehre(Auftrag{Modus: ModusBereich, Klang: true}); code != 0 {
		t.Fatalf("Exit %d: %s", code, f)
	}
	if got := strings.Join(folge, " "); got != "klang overlay" {
		t.Errorf("Folge %q, erwartet „klang overlay“ (einmal, vor dem Overlay)", got)
	}
	l.overlayErr, folge = ui.ErrAbgebrochen, nil
	l.fuehre(Auftrag{Modus: ModusBereich, Klang: true})
	if got := strings.Join(folge, " "); got != "klang overlay" {
		t.Errorf("Abbruch: Folge %q, erwartet „klang overlay“", got)
	}
	l.overlayErr, l.overlayErg, folge = nil, ui.OverlayErgebnis{Monitor: 0, Bereich: image.Rect(0, 0, 99, 99)}, nil
	if code, _, _ := l.fuehre(Auftrag{Modus: ModusBereich, Klang: true}); code != exitFehler || strings.Join(folge, " ") != "klang overlay" {
		t.Errorf("Auswahl außerhalb: Exit %d, Folge %v", code, folge)
	}
	folge = nil
	l.overlayErg = ui.OverlayErgebnis{Monitor: 0, Bereich: image.Rect(0, 0, 2, 2)}
	l.fuehre(Auftrag{Modus: ModusBereich, Klang: false})
	if len(folge) != 1 || folge[0] != "overlay" {
		t.Errorf("ohne Klang: %v", folge)
	}
}

// F-1562: Mit Countdown über dem gewählten Bereich spielt das Geräusch erst nach dem Countdown, genau einmal.
func TestKlangNachDemCountdown(t *testing.T) {
	i18n.Setze(nil)
	z := neuerZielLauf(t)
	z.overlayErg = ui.OverlayErgebnis{Monitor: 1, Bereich: image.Rect(1, 1, 4, 3)}
	z.waehrend = func() { z.q.bilder["B"] = testbild(6, 4, 7) }
	z.an.klang = func(io.Writer) { z.folge = append(z.folge, "klang") }
	if code, _, f := z.fuehre(Auftrag{Modus: ModusBereich, Verzoegerung: 5, Klang: true}); code != exitOK {
		t.Fatalf("Exit %d: %s", code, f)
	}
	got := strings.Join(z.folge, ",")
	if strings.Count(got, "klang") != 1 || strings.Index(got, "klang") < strings.Index(got, "countdown") {
		t.Errorf("Folge %q: Geräusch nicht genau einmal nach dem Countdown", got)
	}
}
