// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"image/color"
	"testing"
)

// ADR-0021 Nachtrag 31 Punkt 2: automatische Breite je Art, gerundet und mindestens 1 px; eine gesetzte Breite gilt;
// Textmarker und Kasten tragen keinen Rand; die Reichweite wächst um die Breite.
func TestRandBreiteUndTraeger(t *testing.T) {
	weiss := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	pf := GeraderPfeil(Pt(10, 10), Pt(100, 10), Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 6})
	for _, f := range []struct {
		name string
		o    Objekt
		auto float64
	}{
		{"Pfeil 6", pf, 2},
		{"Pfeil 1", Pfeil{A: Pt(0, 0), B: Pt(9, 0), Strich: Strich{Breite: 1}}, 1},
		{"Freihand 12", Freihand{Strich: Strich{Breite: 12}}, 4},
		{"Text 24", Text{Schriftgrad: 24}, 2},
		{"Text 30", Text{Schriftgrad: 30}, 3}, // 2,5 rundet auf
		{"Nummer r 14", Nummer{Radius: 14}, 2},
		{"Nummer r 3", Nummer{Radius: 3}, 1},
	} {
		if got := RandAuto(f.o); got != f.auto {
			t.Errorf("%s: automatisch %v, soll %v", f.name, got, f.auto)
		}
		if RandBreite(f.o) != 0 {
			t.Errorf("%s: Breite ohne Rand", f.name)
		}
		mit, ok := MitRand(f.o, Rand{Farbe: weiss})
		if !ok || RandBreite(mit) != f.auto {
			t.Errorf("%s: mit Rand %v, %v", f.name, ok, RandBreite(mit))
		}
		mit, _ = MitRand(f.o, Rand{Farbe: weiss, Breite: 5})
		if RandBreite(mit) != 5 {
			t.Errorf("%s: gesetzte Breite %v", f.name, RandBreite(mit))
		}
	}
	// Textmarker und Kasten: kein Rand.
	tm := pf
	tm.Ebene.Mischung = MischMultiplizieren
	if _, ok := MitRand(tm, Rand{Farbe: weiss}); ok {
		t.Error("Textmarker trägt einen Rand")
	}
	tm.Rand = Rand{Farbe: weiss}
	if RandBreite(tm) != 0 {
		t.Error("Textmarker mit Randbreite")
	}
	if _, ok := MitRand(Kasten{}, Rand{Farbe: weiss}); ok {
		t.Error("Kasten trägt einen Rand")
	}
	// Reichweite wächst um die Breite.
	mit, _ := MitRand(pf, Rand{Farbe: weiss, Breite: 4})
	a, b := Reichweite(pf), Reichweite(mit)
	if b.Min.X != a.Min.X-4 || b.Max.Y != a.Max.Y+4 {
		t.Errorf("Reichweite %v ohne, %v mit", a, b)
	}
	// Prüfen: negative oder unendliche Breite ist ungültig.
	bad := pf
	bad.Rand = Rand{Farbe: weiss, Breite: -1}
	if bad.pruefe() == nil {
		t.Error("negative Randbreite gilt")
	}
	n := Nummer{Mitte: Pt(5, 5), Radius: 4, Wert: 1, Rand: Rand{Breite: MaxGroesse * 2}}
	if n.pruefe() == nil {
		t.Error("übergroße Randbreite gilt")
	}
}
