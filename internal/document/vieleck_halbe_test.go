// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"image"
	"math"
	"math/rand"
	"testing"
)

// Ecken auf halben Koordinaten (Zoom 200 %): Ecken liegen auf Zeilenmitten. VieleckZeilen muss auch dann mit
// VieleckEnthaelt übereinstimmen (außer bei Mitten genau auf einer Kante), auch bei sich überlappenden Schlingen.
func TestVieleckHalbeLagen(t *testing.T) {
	rnd := rand.New(rand.NewSource(7))
	r := image.Rect(0, 0, 40, 30)
	for lauf := 0; lauf < 3000; lauf++ {
		n := 3 + rnd.Intn(9)
		pts := make([]Punkt, n)
		for i := range pts {
			pts[i] = Pt(float64(rnd.Intn(80))/2, float64(rnd.Intn(60))/2)
		}
		drin := make([]bool, r.Dx()*r.Dy())
		VieleckZeilen(pts, r, func(y, x0, x1 int) {
			for x := x0; x < x1; x++ {
				drin[y*r.Dx()+x] = true
			}
		})
		for y := 0; y < r.Dy(); y++ {
			for x := 0; x < r.Dx(); x++ {
				p := Pt(float64(x)+0.5, float64(y)+0.5)
				aufKante := false
				for i := range pts {
					a, b := pts[i], pts[(i+1)%n]
					v, w := b.Minus(a), p.Minus(a)
					l := v.X*v.X + v.Y*v.Y
					u := 0.0
					if l > 0 {
						u = math.Max(0, math.Min(1, (w.X*v.X+w.Y*v.Y)/l))
					}
					if p.Minus(a.Plus(v.Mal(u))).Laenge() < 1e-6 {
						aufKante = true
					}
				}
				if aufKante {
					continue
				}
				if drin[y*r.Dx()+x] != VieleckEnthaelt(pts, p) {
					t.Fatalf("Lauf %d: Pixel (%d,%d) Zeilen=%v Enthaelt=%v, Punkte %v", lauf, x, y, drin[y*r.Dx()+x], !drin[y*r.Dx()+x], pts)
				}
			}
		}
	}
}
