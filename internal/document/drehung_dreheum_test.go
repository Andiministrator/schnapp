// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"image/color"
	"math"
	"testing"
)

// DreheUm (ADR-0062 Punkte 1 und 5, Teil b): Winkel-Objekte um ihre Mitte, die Spitze wandert mit; Pfeil samt
// Biegepunkt und Freihand über die Punkte um die Mitte ihrer Grenzen, Freihand auf Hundertstel; Lupe und Spotlight
// nicht.
func TestDreheUm(t *testing.T) {
	nah := func(a, b Punkt) bool { return math.Abs(a.X-b.X) < 1e-9 && math.Abs(a.Y-b.Y) < 1e-9 }
	k := Kasten{Bereich: R(Pt(0, 0), Pt(100, 40))}
	g, ok := DreheUm(k, 200)
	if !ok || WinkelVon(g) != -160 {
		t.Errorf("Kasten +200°: %v", WinkelVon(g))
	}
	if m, _ := DrehMitte(g); !nah(m, Pt(50, 20)) {
		t.Errorf("Mitte %v", m)
	}
	sp := Pt(0, 100)
	tx := Text{Ort: Pt(20, 20), Inhalt: "Hallo", Schriftgrad: 20, Farbe: color.NRGBA{A: 255}, Spitze: &sp}
	m, _ := DrehMitte(tx)
	gt, _ := DreheUm(tx, 90)
	if soll := NeueDrehung(90, m).Gedreht(sp); !nah(*gt.(Text).Spitze, soll) || sp != Pt(0, 100) {
		t.Errorf("Spitze %v, Soll %v (alter Zeiger %v)", *gt.(Text).Spitze, soll, sp)
	}
	// zweimal 120° = 240° = −120°: die Spitze dreht um den gespeicherten Unterschied
	g2, _ := DreheUm(gt, 120)
	if soll := NeueDrehung(-150, m).Gedreht(sp); !nah(*g2.(Text).Spitze, soll) {
		t.Errorf("Spitze nach 90+120: %v, Soll %v", *g2.(Text).Spitze, soll)
	}
	p := Pfeil{A: Pt(0, 0), B: Pt(100, 0), K: Pt(50, 40), Strich: Strich{Breite: 2}}
	gp, ok := DreheUm(p, 90)
	dr := NeueDrehung(90, Pt(50, 0)) // um die Mitte von A und B (PunktMitte, ADR-0062 Nachtrag 12)
	if v := gp.(Pfeil); !ok || !nah(v.A, dr.Gedreht(p.A)) || !nah(v.B, dr.Gedreht(p.B)) || !nah(v.K, dr.Gedreht(p.K)) {
		t.Errorf("Pfeil: %+v", gp)
	}
	fh := NeuerFreihand([]Punkt{{1, 1}, {33.33, 7}, {60, 2}}, Strich{Breite: 2})
	gf, ok := DreheUm(fh, 17)
	for _, q := range gf.(Freihand).Punkte() {
		if math.Abs(q.X*100-math.Round(q.X*100)) > 1e-6 || math.Abs(q.Y*100-math.Round(q.Y*100)) > 1e-6 {
			t.Errorf("Freihand-Punkt %v nicht auf Hundertsteln", q)
		}
	}
	if !ok {
		t.Error("Freihand dreht nicht")
	}
	if _, ok := DreheUm(Lupe{Quelle: R(Pt(0, 0), Pt(10, 10)), Ziel: R(Pt(20, 20), Pt(40, 40))}, 90); ok {
		t.Error("Lupe dreht")
	}
	if _, ok := DreheUm(Kasten{Bereich: R(Pt(0, 0), Pt(10, 10)), Aussen: true}, 90); ok {
		t.Error("Spotlight dreht")
	}
	if _, ok := DreheUm(k, 0); ok {
		t.Error("0° ist eine Drehung")
	}
}
