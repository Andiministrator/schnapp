// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"math"
	"math/rand"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// abstandZumUmriss ist der kleinste Abstand von p zu einer Kante des geschlossenen Vielecks pts.
func abstandZumUmriss(pts []document.Punkt, p document.Punkt) float64 {
	best := math.Inf(1)
	for i := range pts {
		a, b := pts[i], pts[(i+1)%len(pts)]
		d := b.Minus(a)
		t := 0.0
		if l := d.X*d.X + d.Y*d.Y; l > 0 {
			t = math.Max(0, math.Min(1, ((p.X-a.X)*d.X+(p.Y-a.Y)*d.Y)/l))
		}
		best = math.Min(best, p.Minus(a.Plus(d.Mal(t))).Laenge())
	}
	return best
}

// F-1450 ([S], ADR-0063 Nachtrag 7 Punkt 14): Ein einfaches Lasso über Nähten schwärzt genau die Pixel, deren Mitte im
// gespeicherten, auf Hundertstel gerundeten Vieleck liegt — die Zusage von SchwaerzForm (ADR-0030 Nachtrag 17 Punkt 5),
// auch im verborgenen Streifen. Gegenüber dem gezeigten Lasso (Ameisenlinie, Kopie) weicht es nur an Pixeln ab, deren
// Mitte höchstens 0,01 px vom Umriss entfernt liegt (Rundung der an Nähten eingefügten Punkte).
func TestLassoUeberNahtGerundeteZusage(t *testing.T) {
	zr := rand.New(rand.NewSource(1450))
	abweichend := 0
	for fall := range 300 {
		s := buntSitzung(t, 120, 90)
		st := []document.Streifen{{Von: 30 + zr.Intn(20), Bis: 55 + zr.Intn(10)},
			{Zeilen: true, Von: 20 + zr.Intn(15), Bis: 40 + zr.Intn(10)}}
		if err := s.D.SetzeStreifen(st); err != nil {
			t.Fatal(err)
		}
		g := s.D.Groesse()
		zufall := func() document.Punkt {
			return document.Pt(zr.Float64()*float64(g.X), zr.Float64()*float64(g.Y))
		}
		a := zufall()
		zieheLassoZug(s, a, a.Plus(document.Pt(25, 3)), zufall(), a.Plus(document.Pt(-4, 22)), zufall())
		b, ok := s.Bereich()
		if !ok {
			continue
		}
		vorOrig := kopieBild(s.D.Original())
		vorAnsicht := s.D.Ansichtsbild()
		if s.BereichSchwaerzen(SchwaerzSchwarz) != BereichGeht {
			continue
		}
		liste, _ := s.D.SchwaerzungenImVerlauf()
		f := *liste[len(liste)-1].Art.Form
		// 1. Im Original: geändert ist genau, was das gerundete Vieleck trägt.
		soll := map[image.Point]bool{}
		document.VieleckZeilen(f, s.D.Original().Bounds(), func(y, x0, x1 int) {
			for x := x0; x < x1; x++ {
				soll[image.Pt(x, y)] = true
			}
		})
		o := s.D.Original()
		for y := range 90 {
			for x := range 120 {
				if geaendert := o.NRGBAAt(x, y) != vorOrig.NRGBAAt(x, y); geaendert != soll[image.Pt(x, y)] {
					t.Fatalf("Fall %d: Pixel (%d,%d) geändert %v, im gerundeten Vieleck %v", fall, x, y, geaendert, soll[image.Pt(x, y)])
				}
			}
		}
		// 2. In der Ansicht: Abweichungen vom gezeigten Lasso nur am Umriss.
		nach := s.D.Ansichtsbild()
		maske := b.PixelMaske(image.Rectangle{Max: g}) // die Maske der Kopie (gleiche Regel am Umriss wie Schwaerzen)
		for y := range g.Y {
			for x := range g.X {
				m := document.Pt(float64(x)+0.5, float64(y)+0.5)
				drin := maske[y*g.X+x]
				geaendert := nach.NRGBAAt(x, y) != vorAnsicht.NRGBAAt(x, y)
				if drin == geaendert {
					continue
				}
				abweichend++
				if d := abstandZumUmriss(b.Punkte, m); d > 0.01 {
					t.Fatalf("Fall %d: Pixel (%d,%d) weicht ab (drin %v), %.4f px vom Umriss", fall, x, y, drin, d)
				}
			}
		}
	}
	t.Logf("%d Pixel weichen am Umriss ab (Rundung an den Nähten)", abweichend)
}
