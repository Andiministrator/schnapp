// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"image"
	"math"
	"testing"
)

// Formen der Lupe (ADR-0050).

func TestLupenformNamen(t *testing.T) {
	for _, f := range Lupenformen {
		g, ok := LupenformAus(f.Name())
		if !ok || g != f {
			t.Errorf("%v: Name %q liest sich als %v %v", f, f.Name(), g, ok)
		}
	}
	if f, ok := LupenformAus("circle"); ok || f != LupeRechteck {
		t.Errorf("unbekannter Name: %v %v", f, ok)
	}
	if Lupenform(9).Name() != "rectangle" {
		t.Error("unbekannte Form heißt nicht rectangle")
	}
	l := testLupe()
	l.Form = Lupenform(len(Lupenformen))
	if l.pruefe() == nil {
		t.Error("unbekannte Form gilt als gültig")
	}
	l.Form = LupeEllipse
	if err := l.pruefe(); err != nil {
		t.Errorf("Ellipse ungültig: %v", err)
	}
}

func TestLupeRahmen(t *testing.T) {
	l := testLupe()
	r := R(Pt(0, 0), Pt(20, 10))
	if k := l.Rahmen(r); k.Form != FormRechteck || k.Eckradius != 0 || k.Bereich != r || k.Strich != l.Strich || k.Fuellung.A != 0 {
		t.Errorf("Rechteck: %+v", k)
	}
	l.Form = LupeAbgerundet
	if k := l.Rahmen(r); k.Eckradius != 2 || k.Form != FormRechteck { // 0,2 · 10
		t.Errorf("abgerundet: %+v", k)
	}
	l.Form = LupeEllipse
	if k := l.Rahmen(r); !k.Ellipse() || k.Eckradius != 0 {
		t.Errorf("Ellipse: %+v", k)
	}
}

func TestLupeZielEnthaelt(t *testing.T) {
	l := testLupe()
	l.Ziel = R(Pt(0, 0), Pt(20, 10))
	ecke, mitte, kante := Pt(0.5, 0.5), Pt(10, 5), Pt(10, 0.2)
	for _, f := range []struct {
		form                Lupenform
		ecke, mitte, kante  bool
		ausserhalb, nahEcke bool
		nahEckePunkt        Punkt
	}{
		{LupeRechteck, true, true, true, false, true, Pt(1.5, 1.5)},
		{LupeAbgerundet, false, true, true, false, true, Pt(1.5, 1.5)}, // Radius 2, Mitte (2,2): Abstand 0,71
		{LupeEllipse, false, true, true, false, false, Pt(1.5, 1.5)},
	} {
		l.Form = f.form
		if l.ZielEnthaelt(ecke) != f.ecke || l.ZielEnthaelt(mitte) != f.mitte || l.ZielEnthaelt(kante) != f.kante {
			t.Errorf("%v: Ecke %v Mitte %v Kante %v", f.form, l.ZielEnthaelt(ecke), l.ZielEnthaelt(mitte), l.ZielEnthaelt(kante))
		}
		if l.ZielEnthaelt(Pt(-0.5, 5)) {
			t.Errorf("%v: Punkt außerhalb des Rechtecks enthalten", f.form)
		}
		if l.ZielEnthaelt(f.nahEckePunkt) != f.nahEcke {
			t.Errorf("%v: nahe der Ecke %v", f.form, l.ZielEnthaelt(f.nahEckePunkt))
		}
	}
}

// TestLupeLinieForm: Die Linie endet am Rand der Form (ADR-0050 Punkt 5).
func TestLupeLinieForm(t *testing.T) {
	nah := func(p, q Punkt) bool { return math.Abs(p.X-q.X) < 1e-9 && math.Abs(p.Y-q.Y) < 1e-9 }
	l := Lupe{Quelle: R(Pt(0, 0), Pt(10, 10)), Ziel: R(Pt(30, 30), Pt(50, 50)), Strich: Strich{Breite: 2}}
	w := 1 / math.Sqrt2
	for _, f := range []struct {
		form Lupenform
		a, b Punkt
	}{
		{LupeRechteck, Pt(10, 10), Pt(30, 30)},
		{LupeEllipse, Pt(5+5*w, 5+5*w), Pt(40-10*w, 40-10*w)},
		// Radius 2 bzw. 4: Viertelkreis um (8,8) bzw. (34,34).
		{LupeAbgerundet, Pt(8+2*w, 8+2*w), Pt(34-4*w, 34-4*w)},
	} {
		l.Form = f.form
		a, b, ok := l.Linie()
		if !ok || !nah(a, f.a) || !nah(b, f.b) {
			t.Errorf("%v: %v – %v %v, erwartet %v – %v", f.form, a, b, ok, f.a, f.b)
		}
	}
	// Waagerecht: an der geraden Seite, für alle Formen gleich.
	l.Ziel = R(Pt(30, 0), Pt(50, 10))
	for _, form := range Lupenformen {
		l.Form = form
		if a, b, ok := l.Linie(); !ok || !nah(a, Pt(10, 5)) || !nah(b, Pt(30, 5)) {
			t.Errorf("%v waagerecht: %v – %v %v", form, a, b, ok)
		}
	}
	// Schräg, aber noch auf der geraden Seite der abgerundeten Quelle: wie das Rechteck.
	l.Form, l.Ziel = LupeAbgerundet, R(Pt(30, 2), Pt(50, 12))
	r := l
	r.Form = LupeRechteck
	ra, _, _ := r.Linie()
	if a, _, ok := l.Linie(); !ok || !nah(a, ra) {
		t.Errorf("gerade Seite: %v, Rechteck %v", a, ra)
	}
	// Überlappende Rechtecke: keine Linie, auch wenn sich die Ellipsen nicht berühren.
	l.Form, l.Ziel = LupeEllipse, R(Pt(9, 9), Pt(30, 30))
	if _, _, ok := l.Linie(); ok {
		t.Error("Linie trotz überlappender Rechtecke")
	}
}

// TestLupeAbtastenForm: Zielpixel außerhalb der Form zeigen nichts, die übrigen dasselbe wie beim Rechteck.
func TestLupeAbtastenForm(t *testing.T) {
	d := lupenMuster(t, 100, 60)
	l := Lupe{Quelle: R(Pt(4, 4), Pt(14, 14)), Ziel: R(Pt(40, 10), Pt(60, 30))}
	r := image.Rect(40, 10, 60, 30)
	eckig := d.LupenQuelle(l).Zielbild(r)
	for _, form := range []Lupenform{LupeAbgerundet, LupeEllipse} {
		l.Form = form
		bild := d.LupenQuelle(l).Zielbild(r)
		drin, draussen := 0, 0
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				got := bild.NRGBAAt(x, y)
				if l.ZielEnthaelt(Pt(float64(x)+0.5, float64(y)+0.5)) {
					drin++
					if got != eckig.NRGBAAt(x, y) {
						t.Fatalf("%v (%d,%d): %v, Rechteck %v", form, x, y, got, eckig.NRGBAAt(x, y))
					}
				} else {
					draussen++
					if got.A != 0 {
						t.Fatalf("%v (%d,%d) außerhalb der Form: %v", form, x, y, got)
					}
				}
			}
		}
		if drin == 0 || draussen == 0 {
			t.Errorf("%v: %d drin, %d draußen", form, drin, draussen)
		}
	}
}
