// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"math"
	"math/rand"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

func rauschSitzung(t *testing.T, rnd *rand.Rand, w, h int) *Sitzung {
	t.Helper()
	b := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(b.Pix); i += 4 {
		b.Pix[i], b.Pix[i+1], b.Pix[i+2], b.Pix[i+3] = uint8(1+rnd.Intn(250)), uint8(1+rnd.Intn(250)), uint8(1+rnd.Intn(250)), 0xFF
	}
	d, err := document.Neu(b)
	if err != nil {
		t.Fatal(err)
	}
	s := NeueSitzung(d)
	s.Abb = Abbildung{Zoom: 1}
	s.eingepasst = false
	s.SetzeWerkzeug(WerkzeugBereich)
	return s
}

// [S] Zufallsprobe: Nach dem Schwärzen in Form ist jedes Ansichtspixel mit Mitte in der Form schwarz (soweit es Bild
// ist), und beim Lasso ist jedes Ansichtspixel außerhalb unverändert.
func TestZufallFormDeckt(t *testing.T) {
	rnd := rand.New(rand.NewSource(325))
	schwarz := Schwaerzfarbe
	faelle, uebersprungen := 0, 0
	for lauf := 0; lauf < 400; lauf++ {
		s := rauschSitzung(t, rnd, 300, 260)
		var st []document.Streifen
		if rnd.Intn(3) > 0 {
			a := 60 + rnd.Intn(60)
			st = append(st, document.Streifen{Von: a, Bis: a + 5 + rnd.Intn(40)})
		}
		if rnd.Intn(3) > 0 {
			a := 60 + rnd.Intn(60)
			st = append(st, document.Streifen{Zeilen: true, Von: a, Bis: a + 5 + rnd.Intn(40)})
		}
		if rnd.Intn(4) == 0 {
			a := 190 + rnd.Intn(10)
			st = append(st, document.Streifen{Von: a, Bis: a + 20})
		}
		z := image.Rect(0, 0, 300, 260)
		if rnd.Intn(2) == 0 {
			z = image.Rect(rnd.Intn(20), rnd.Intn(20), 300-rnd.Intn(20), 260-rnd.Intn(20))
		}
		if rnd.Intn(4) == 0 { // Rand der Leinwand
			z = image.Rect(-rnd.Intn(15), -rnd.Intn(15), 300+rnd.Intn(15), 260+rnd.Intn(15))
		}
		if err := s.D.SetzeAnsicht(z, st); err != nil {
			uebersprungen++
			continue
		}
		g := s.D.Groesse()
		var b Bereich
		lasso := rnd.Intn(3) > 0
		if lasso {
			n := 3 + rnd.Intn(12)
			pts := make([]document.Punkt, n)
			for i := range pts {
				x, y := rnd.Float64()*float64(g.X), rnd.Float64()*float64(g.Y)
				switch rnd.Intn(3) {
				case 0: // ganze Koordinaten (Zoom 1)
					x, y = math.Round(x), math.Round(y)
				case 1: // halbe (Zoom 2): Kanten durch Pixelmitten
					x, y = math.Round(x*2)/2, math.Round(y*2)/2
				}
				pts[i] = document.Pt(x, y)
			}
			b = Bereich{Form: BereichLasso, Punkte: pts, Rahmen: document.VieleckHuelle(pts)}
		} else {
			x0, y0 := rnd.Float64()*float64(g.X-30), rnd.Float64()*float64(g.Y-30)
			x1, y1 := x0+10+rnd.Float64()*(float64(g.X)-x0-10), y0+10+rnd.Float64()*(float64(g.Y)-y0-10)
			if rnd.Intn(2) == 0 {
				x0, y0, x1, y1 = math.Round(x0), math.Round(y0), math.Round(x1), math.Round(y1)
			}
			b = Bereich{Form: BereichEllipse, Rahmen: document.R(document.Pt(x0, y0), document.Pt(x1, y1))}
		}
		s.ber = bereichZustand{steht: true, b: b}
		vorher := s.D.Ansichtsbild()
		if gr := s.BereichSchwaerzen(SchwaerzSchwarz); gr != BereichGeht {
			uebersprungen++
			continue
		}
		faelle++
		nach := s.D.Ansichtsbild()
		bild := s.D.BildInAnsicht()
		for y := 0; y < g.Y; y++ {
			for x := 0; x < g.X; x++ {
				if !image.Pt(x, y).In(bild) {
					continue
				}
				innen := b.PixelDrin(x, y)
				if lasso && nahKante(b.Punkte, document.Pt(float64(x)+0.5, float64(y)+0.5), 0.02) {
					continue // Mitte (fast) auf der Kante: Gleichstand, nicht gewertet
				}
				c := nach.NRGBAAt(x, y)
				if innen && c != schwarz {
					t.Fatalf("Lauf %d (lasso=%v, Zuschnitt %v, Streifen %v, Bereich %+v): Pixel (%d,%d) in der Form nicht geschwärzt: %v",
						lauf, lasso, z, st, b, x, y, c)
				}
				if lasso && !innen && c != vorher.NRGBAAt(x, y) {
					t.Fatalf("Lauf %d (Zuschnitt %v, Streifen %v, Bereich %+v): Pixel (%d,%d) außerhalb geändert", lauf, z, st, b, x, y)
				}
			}
		}
	}
	t.Logf("%d Fälle geprüft, %d übersprungen", faelle, uebersprungen)
}

var _ = color.NRGBA{}

func nahKante(pts []document.Punkt, p document.Punkt, tol float64) bool {
	for i := range pts {
		a, c := pts[i], pts[(i+1)%len(pts)]
		v, w := c.Minus(a), p.Minus(a)
		l := v.X*v.X + v.Y*v.Y
		u := 0.0
		if l > 0 {
			u = math.Max(0, math.Min(1, (w.X*v.X+w.Y*v.Y)/l))
		}
		if p.Minus(a.Plus(v.Mal(u))).Laenge() <= tol {
			return true
		}
	}
	return false
}
