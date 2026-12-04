// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"image/color"
	"math"
	"testing"
)

// DreheUmPunkt (ADR-0062 Nachtrag 6): Objekte mit Winkel bekommen Winkel und Lage (ihre Mitte wandert um m, die
// Spitze mit), Pfeil samt Biegepunkt und Freihand ihre Punkte um m (Freihand auf 1/100 px); Lupe und Spotlight drehen
// nicht; delta 0 ändert nichts.
func TestDreheUmPunkt(t *testing.T) {
	m := Pt(200, 150)
	nah := func(a, b Punkt) bool { return a.Minus(b).Laenge() < 1e-9 }
	for _, delta := range []float64{90, -37.5, 180} {
		dr := NeueDrehung(delta, m)
		sp := Pt(40, 260)
		objekte := []Objekt{
			Kasten{Bereich: R(Pt(100, 100), Pt(160, 140)), Fuellung: color.NRGBA{A: 255}, Drehung: 10},
			Text{Ort: Pt(60, 200), Inhalt: "Hallo", Schriftgrad: 20, Farbe: color.NRGBA{A: 255}, Spitze: &sp},
			Nummer{Mitte: Pt(300, 80), Radius: 14, Wert: 3, Farbe: color.NRGBA{A: 255}},
			Stempel{Name: "check", Bereich: R(Pt(250, 200), Pt(298, 248)), Farbe: color.NRGBA{A: 255}},
		}
		for _, o := range objekte {
			n, ok := DreheUmPunkt(o, delta, m)
			if !ok {
				t.Fatalf("%T dreht nicht", o)
			}
			if w := WinkelVon(n); w != NormDrehung(WinkelVon(o)+delta) {
				t.Errorf("%v° %T: Winkel %v", delta, o, w)
			}
			c0, _ := DrehMitte(o)
			if c, _ := DrehMitte(n); !nah(c, dr.Gedreht(c0)) {
				t.Errorf("%v° %T: Mitte %v, Soll %v", delta, o, c, dr.Gedreht(c0))
			}
			if tx, ist := n.(Text); ist && !nah(*tx.Spitze, dr.Gedreht(sp)) {
				t.Errorf("%v° Spitze %v, Soll %v", delta, *tx.Spitze, dr.Gedreht(sp))
			}
		}
		if sp != Pt(40, 260) {
			t.Error("alter Zeiger der Spitze verändert")
		}
		p := Pfeil{A: Pt(100, 100), B: Pt(180, 120), K: Pt(150, 60), Strich: Strich{Farbe: color.NRGBA{A: 255}, Breite: 3}}
		n, _ := DreheUmPunkt(p, delta, m)
		if v := n.(Pfeil); !nah(v.A, dr.Gedreht(p.A)) || !nah(v.B, dr.Gedreht(p.B)) || !nah(v.K, dr.Gedreht(p.K)) {
			t.Errorf("%v° Pfeil %v %v %v", delta, v.A, v.B, v.K)
		}
		f := NeuerFreihand([]Punkt{{X: 100, Y: 100}, {X: 133.33, Y: 120}, {X: 200, Y: 110}}, Strich{Farbe: color.NRGBA{A: 255}, Breite: 3})
		nf, _ := DreheUmPunkt(f, delta, m)
		for i, q := range nf.(Freihand).Punkte() {
			if math.Abs(q.X*100-math.Round(q.X*100)) > 1e-6 || math.Abs(q.Y*100-math.Round(q.Y*100)) > 1e-6 {
				t.Errorf("%v° Freihand-Punkt %v nicht auf Hundertsteln", delta, q)
			}
			if q.Minus(dr.Gedreht(f.Punkte()[i])).Laenge() > 0.01 {
				t.Errorf("%v° Freihand-Punkt %d: %v", delta, i, q)
			}
		}
	}
	l := Lupe{Quelle: R(Pt(10, 10), Pt(40, 40)), Ziel: R(Pt(100, 100), Pt(160, 160))}
	if _, ok := DreheUmPunkt(l, 90, m); ok {
		t.Error("Lupe dreht")
	}
	sl := Kasten{Bereich: R(Pt(10, 10), Pt(40, 40)), Aussen: true}
	if _, ok := DreheUmPunkt(sl, 90, m); ok {
		t.Error("Spotlight dreht")
	}
	k := Kasten{Bereich: R(Pt(100, 100), Pt(160, 140))}
	if n, ok := DreheUmPunkt(k, 0, m); ok || !Gleich(n, k) {
		t.Error("delta 0")
	}
}
