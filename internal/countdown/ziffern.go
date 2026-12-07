// SPDX-License-Identifier: GPL-3.0-or-later

package countdown

import "math"

// punkt ist ein Punkt in Ziffereinheiten: Jede Ziffer steht in einem Feld 10 breit und 16 hoch, y wächst nach unten.
type punkt struct{ x, y float64 }

// Maße der Ziffern in Einheiten (ADR-0042 Nachtrag 3 Punkt 2): Monoline mit runden Enden, Bögen als Kreise bzw.
// abgerundete Rechtecke, in der Formsprache des Schriftzugs.
const (
	zifferBreite  = 10.0
	zifferHoehe   = 16.0
	zifferStrich  = 2.4 // Strichstärke
	zifferAbstand = 3.0 // Lücke zwischen zwei Ziffern
)

// zug baut einen Linienzug aus Strecken und Kreisbögen.
type zug struct {
	pts []punkt
}

func (z *zug) l(x, y float64) *zug { z.pts = append(z.pts, punkt{x, y}); return z }

// b hängt einen Kreisbogen um (cx, cy) mit Radius r von a0 nach a1 Grad an (0° rechts, 90° unten).
func (z *zug) b(cx, cy, r, a0, a1 float64) *zug {
	n := int(math.Ceil(math.Abs(a1-a0) / 6))
	for i := 0; i <= n; i++ {
		a := (a0 + (a1-a0)*float64(i)/float64(n)) * math.Pi / 180
		z.pts = append(z.pts, punkt{cx + r*math.Cos(a), cy + r*math.Sin(a)})
	}
	return z
}

// zifferZuege liefert die Linienzüge der Ziffer d (0 bis 9); andere Werte liefern nichts.
func zifferZuege(d int) [][]punkt {
	var z []*zug
	neu := func() *zug { n := &zug{}; z = append(z, n); return n }
	switch d {
	case 0: // abgerundetes Rechteck, Radius = halbe Breite
		neu().b(5, 5, 5, 180, 360).l(10, 11).b(5, 11, 5, 0, 180).l(0, 5)
	case 1:
		neu().l(1.5, 3.5).l(5.5, 0).l(5.5, 16)
	case 2:
		neu().b(5, 5, 5, 180, 360).l(10, 6).l(0, 16).l(10, 16)
	case 3:
		neu().b(5, 4, 4, 200, 450).b(5, 12, 4, 270, 520)
	case 4:
		neu().l(7.5, 16).l(7.5, 0).l(0, 11).l(10, 11)
	case 5:
		neu().l(9.5, 0).l(1, 0).l(1, 7.2).b(5, 11, 4.6, 225, 520)
	case 6:
		neu().b(5, 11, 5, 0, 360)
		neu().l(0.2, 9.6).l(6.5, 0)
	case 7:
		neu().l(0, 0).l(10, 0).l(3, 16)
	case 8:
		neu().b(5, 3.75, 3.75, 0, 360)
		neu().b(5, 11.75, 4.25, 0, 360)
	case 9:
		neu().b(5, 5, 5, 0, 360)
		neu().l(9.8, 6.4).l(3.5, 16)
	}
	res := make([][]punkt, 0, len(z))
	for _, n := range z {
		res = append(res, n.pts)
	}
	return res
}

// zahlZuege setzt die Ziffern von n (0 bis 99) nebeneinander und liefert die Züge samt Gesamtbreite in Einheiten.
func zahlZuege(n int) (zuege [][]punkt, breite float64) {
	if n < 0 {
		n = 0
	}
	ziffern := []int{n % 10}
	if n >= 10 {
		ziffern = []int{(n / 10) % 10, n % 10}
	}
	return setzeZiffern(ziffern)
}

// ziffernVon zerlegt n (negativ wie 0) in seine Dezimalziffern, höchstwertige zuerst, ohne Grenze nach oben.
func ziffernVon(n int) []int {
	n = max(n, 0)
	var d []int
	for {
		d = append([]int{n % 10}, d...)
		n /= 10
		if n == 0 {
			return d
		}
	}
}

// setzeZiffern setzt die Ziffern nebeneinander und liefert die Züge samt Gesamtbreite in Einheiten.
func setzeZiffern(ziffern []int) (zuege [][]punkt, breite float64) {
	x := 0.0
	for i, d := range ziffern {
		if i > 0 {
			x += zifferBreite + zifferAbstand
		}
		for _, zz := range zifferZuege(d) {
			v := make([]punkt, len(zz))
			for j, p := range zz {
				v[j] = punkt{p.x + x, p.y}
			}
			zuege = append(zuege, v)
		}
	}
	return zuege, x + zifferBreite
}
