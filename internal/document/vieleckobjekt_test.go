// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"image"
	"image/color"
	"testing"
)

// ADR-0065 Punkt 1: Gleich vergleicht die Ecken dem Wert nach, MitEcken rundet auf Hundertstel und kopiert, Prüfen
// verlangt 3 bis MaxVieleckEcken endliche Ecken, drei davon verschieden.
func TestVieleckGleichUndPruefe(t *testing.T) {
	st := Strich{Farbe: color.NRGBA{A: 255}, Breite: 2}
	pts := []Punkt{Pt(1, 1), Pt(10.004, 1), Pt(5, 8)}
	a := NeuesVieleck(pts, st, color.NRGBA{})
	b := NeuesVieleck(pts, st, color.NRGBA{})
	if !Gleich(a, b) || a.Ecken == b.Ecken {
		t.Errorf("gleiche Ecken nicht gleich oder geteilt")
	}
	pts[0] = Pt(2, 2) // die Kopie bleibt
	if a.Punkte()[0] != Pt(1, 1) || a.Punkte()[1] != Pt(10, 1) {
		t.Errorf("Ecken %v: nicht kopiert oder nicht gerundet", a.Punkte())
	}
	if Gleich(a, a.MitEcke(2, Pt(5, 9))) || Gleich(a, a.Verschoben(Pt(1, 0))) {
		t.Error("andere Ecken gelten als gleich")
	}
	if a.pruefe() != nil {
		t.Errorf("gültiges Vieleck abgelehnt: %v", a.pruefe())
	}
	for name, v := range map[string]Vieleck{
		"zwei Ecken":      NeuesVieleck([]Punkt{Pt(1, 1), Pt(9, 9)}, st, color.NRGBA{}),
		"zwei verschied.": NeuesVieleck([]Punkt{Pt(1, 1), Pt(9, 9), Pt(9, 9), Pt(1, 1)}, st, color.NRGBA{}),
		"ABAB":            NeuesVieleck([]Punkt{Pt(1, 1), Pt(9, 9), Pt(1, 1), Pt(9, 9)}, st, color.NRGBA{}),
		"Gerade":          NeuesVieleck([]Punkt{Pt(1, 1), Pt(5, 5), Pt(9, 9), Pt(3, 3)}, st, color.NRGBA{}),
		"fast Gerade":     NeuesVieleck([]Punkt{Pt(1, 1), Pt(5, 5.001), Pt(9, 9)}, st, color.NRGBA{}),
		"unendlich":       NeuesVieleck([]Punkt{Pt(1, 1), Pt(9, 9), Pt(2e6, 1)}, st, color.NRGBA{}),
		"zu viele":        NeuesVieleck(vieleEcken(MaxVieleckEcken+1), st, color.NRGBA{}),
	} {
		if v.pruefe() == nil {
			t.Errorf("%s: angenommen", name)
		}
	}
}

// vieleEcken liefert n verschiedene Ecken.
func vieleEcken(n int) []Punkt {
	r := make([]Punkt, n)
	for i := range r {
		r[i] = Pt(float64(i%100), float64(i/100))
	}
	return r
}

// Die Ecken der Vielecke zählen zur Gesamtgrenze der Freihand-Punkte (ADR-0065 Punkt 1) und zum Speicherbedarf.
func TestVieleckZaehltZurFreihandGrenze(t *testing.T) {
	d, err := Neu(image.NewNRGBA(image.Rect(0, 0, 50, 50)))
	if err != nil {
		t.Fatal(err)
	}
	vor, bedarf := d.FreihandPlatz(), d.Speicherbedarf()
	if _, err := d.Hinzufuegen(NeuesVieleck([]Punkt{Pt(1, 1), Pt(9, 1), Pt(9, 9), Pt(1, 9)}, Strich{Breite: 1},
		color.NRGBA{})); err != nil {
		t.Fatal(err)
	}
	if d.FreihandPlatz() != vor-4 || d.Speicherbedarf() != bedarf+4*16 {
		t.Errorf("Platz %d (vorher %d), Bedarf %d (vorher %d)", d.FreihandPlatz(), vor, d.Speicherbedarf(), bedarf)
	}
}

// Gehrung: bis zum Grenzwert die Spitze, darüber die Abschrägung; Grenzen tragen sie.
func TestVieleckGehrungPunkte(t *testing.T) {
	// rechter Winkel: Spitze bei (−1,−1) um die Ecke (0,0) mit hw 1
	g := VieleckGehrung(Pt(0, 10), Pt(0, 0), Pt(10, 0), 1)
	if len(g) != 4 || g[0] != Pt(-1, -1) {
		t.Errorf("rechter Winkel: %v", g)
	}
	// sehr spitz: nur Abschrägung, nichts weiter als hw vom Punkt
	for _, p := range VieleckGehrung(Pt(0, 0), Pt(100, 1), Pt(0, 2), 1) {
		if d := p.Minus(Pt(100, 1)).Laenge(); d > 1+1e-9 {
			t.Errorf("spitze Ecke: %v reicht %v weit", p, d)
		}
	}
	v := NeuesVieleck([]Punkt{Pt(0, 0), Pt(10, 0), Pt(10, 10), Pt(0, 10)}, Strich{Breite: 2}, color.NRGBA{})
	if r := v.Grenzen(); r.Min != Pt(-1, -1) || r.Max != Pt(11, 11) {
		t.Errorf("Grenzen %v", r)
	}
}
