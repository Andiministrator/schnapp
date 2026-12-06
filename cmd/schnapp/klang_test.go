// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"image"
	"io"
	"path/filepath"
	"testing"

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

// Nachtrag 3: Beim Bereich spielt das Geräusch, sobald die Auswahl feststeht — noch im Overlay, vor dem Schließen der
// Fenster —, und nur einmal; bei Abbruch gar nicht.
func TestBereichKlangImOverlay(t *testing.T) {
	l := neuerLauf(t)
	l.overlayErg = ui.OverlayErgebnis{Monitor: 0, Bereich: image.Rect(0, 0, 2, 2)}
	imOverlay, n, drin := false, 0, 0
	l.an.klang = func(io.Writer) {
		n++
		if imOverlay {
			drin++
		}
	}
	ov := l.an.overlay
	l.an.overlay = func(b []ui.MonitorBild, m selection.Modus, beiErgebnis func()) (ui.OverlayErgebnis, error) {
		imOverlay = true
		defer func() { imOverlay = false }()
		return ov(b, m, beiErgebnis)
	}
	if code, _, f := l.fuehre(Auftrag{Modus: ModusBereich, Klang: true}); code != 0 {
		t.Fatalf("Exit %d: %s", code, f)
	}
	if n != 1 || drin != 1 {
		t.Errorf("Klang %d mal, davon %d im Overlay; erwartet einmal im Overlay", n, drin)
	}
	l.overlayErr = ui.ErrAbgebrochen
	n = 0
	l.fuehre(Auftrag{Modus: ModusBereich, Klang: true})
	if n != 0 {
		t.Errorf("Abbruch: %d mal gespielt", n)
	}
}
