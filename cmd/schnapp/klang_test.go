// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"image"
	"io"
	"path/filepath"
	"testing"

	"github.com/Andiministrator/schnapp/internal/settings"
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
