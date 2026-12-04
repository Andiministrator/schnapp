// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image/color"
	"math"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0065 Punkt 2, F-1472 (Handmutanten H2, H3): Der Trockenlauf zählt Ecken und Teile des Vielecks wie bei der
// Ellipse (musterGewicht je Stück).
func TestVieleckTrockenlaufZaehltEckenUndTeile(t *testing.T) {
	kanten := func(v document.Vieleck) float64 {
		d := weissesDokument(t, 300, 200)
		hinzu(t, d, v)
		return trockenlauf(d, false).kanten
	}
	// Ein kleiner Stern mit 400 Ecken: Füllen und Rastern kosten fast nichts, die Ecken und Teile zählen allein.
	var pts []document.Punkt
	for i := range 400 {
		r := 6.0
		if i%2 == 1 {
			r = 3
		}
		w := 2 * math.Pi * float64(i) / 400
		pts = append(pts, document.Pt(100+r*math.Cos(w), 100+r*math.Sin(w)))
	}
	ohne := kanten(document.NeuesVieleck(pts, document.Strich{}, color.NRGBA{R: 200, A: 255}))
	t.Logf("ohne Strich %.4g", ohne)
	if ohne < musterGewicht*float64(len(pts)) {
		t.Errorf("ohne Strich: Kanten %.3g, Soll mindestens %.3g (Ecken)", ohne, musterGewicht*float64(len(pts)))
	}
	st := document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 1}
	mit := kanten(document.NeuesVieleck(pts, st, color.NRGBA{R: 200, A: 255}))
	teile := len(ZerlegeVieleck(pts, st).Teile)
	if mit-ohne < musterGewicht*float64(teile) {
		t.Errorf("mit Strich: %.3g mehr Kanten, Soll mindestens %.3g (%d Teile)", mit-ohne, musterGewicht*float64(teile), teile)
	}
}

// F-1472 (H6): Die Spitze einer Gehrung, die hinter einer Naht in den nächsten sichtbaren Bereich reicht, wird dort
// gezeichnet: Die Suche nach Bereichen reicht so weit wie die Spitze (4 halbe Breiten), nicht nur die halbe Breite.
func TestVieleckGehrungsspitzeUeberNaht(t *testing.T) {
	d := weissesDokument(t, 260, 200)
	// Ecke bei x = 97, Gehrung (Verhältnis rund 3,8) mit halber Breite 15 bis x ≈ 154; Spalten 100 bis 120 verborgen. Die
	// Seiten enden 23 px vor dem sichtbaren Bereich dahinter: Eine Suche mit der halben Breite (16) fände ihn nicht.
	hinzu(t, d, document.NeuesVieleck([]document.Punkt{document.Pt(40, 84.4), document.Pt(97, 100), document.Pt(40, 115.6)},
		document.Strich{Farbe: color.NRGBA{R: 255, A: 255}, Breite: 30}, color.NRGBA{}))
	if err := d.SetzeStreifen([]document.Streifen{{Von: 100, Bis: 120}}); err != nil {
		t.Fatal(err)
	}
	b := bild(t, d)
	// Original x 140 liegt in der Ansicht bei 120 (hinter Spalt und Kantenband): dort muss die Spitze rot sein.
	if c := b.NRGBAAt(120, 100); c.R < 150 || c.G > 120 {
		t.Errorf("Spitze hinter der Naht fehlt: %v", c)
	}
}

// F-1468: Grenzen eines gepunkteten Vielecks umfassen die Scheiben an abgeschrägten Ecken; gerendert liegt kein Pixel
// außerhalb der Reichweite.
func TestVieleckGepunktetGrenzenUmfassenScheiben(t *testing.T) {
	st := document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 20, Art: document.StrichGepunktet}
	v := document.NeuesVieleck([]document.Punkt{document.Pt(30, 70), document.Pt(250, 100), document.Pt(30, 130)}, st,
		color.NRGBA{})
	d := weissesDokument(t, 300, 200)
	hinzu(t, d, v)
	b := bild(t, d)
	r := v.Grenzen()
	fehlt := 0
	for y := 0; y < 200; y++ {
		for x := 0; x < 300; x++ {
			if b.NRGBAAt(x, y).R < 250 && (float64(x)+1 < r.Min.X || float64(x) > r.Max.X || float64(y)+1 < r.Min.Y ||
				float64(y) > r.Max.Y) {
				fehlt++
			}
		}
	}
	if fehlt > 0 || r.Max.X < 250+10-1e-9 {
		t.Errorf("%d Pixel außerhalb der Grenzen %v (Scheibe an der spitzen Ecke bis x 260)", fehlt, r)
	}
}
