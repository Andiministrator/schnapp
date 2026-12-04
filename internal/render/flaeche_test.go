// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0063 Nachtrag 4: Eine Freihand-Fläche füllt ihr Vieleck in der Farbe des Strichs, ohne Strich; über einer Naht je
// sichtbarem Stück wie die Ellipse (die Fläche reicht durch den verborgenen Streifen, gezeigt wird nur das Sichtbare).
func TestFreihandFlaeche(t *testing.T) {
	grund := image.NewNRGBA(image.Rect(0, 0, 80, 60))
	for i := range grund.Pix {
		grund.Pix[i] = 0xFF
	}
	rot := color.NRGBA{R: 200, A: 255}
	pts := []document.Punkt{document.Pt(10, 10), document.Pt(70, 12), document.Pt(40, 50)}
	for _, streifen := range [][]document.Streifen{nil, {{Von: 36, Bis: 44}}} {
		d, err := document.Neu(grund)
		if err != nil {
			t.Fatal(err)
		}
		if err := d.SetzeStreifen(streifen); err != nil {
			t.Fatal(err)
		}
		leer, err := Bild(d) // ohne Fläche: Grund samt Kante der Naht; dort nur außen vergleichen
		if err != nil {
			t.Fatal(err)
		}
		f := document.NeuerFreihand(pts, document.Strich{Farbe: rot, Breite: 9})
		f.Flaeche = true
		if _, err := d.Hinzufuegen(f); err != nil {
			t.Fatal(err)
		}
		b, err := Bild(d)
		if err != nil {
			t.Fatal(err)
		}
		for y := range b.Bounds().Dy() {
			for x := range b.Bounds().Dx() {
				o := d.ZuOriginal(document.Pt(float64(x)+0.5, float64(y)+0.5))
				c := b.NRGBAAt(x, y)
				innen := document.VieleckEnthaelt(pts, o)
				// Kantenglättung: nur Pixel mit Abstand zum Umriss prüfen.
				if nahAmUmriss(pts, o, 1.5) {
					continue
				}
				if g := leer.NRGBAAt(x, y); g != (color.NRGBA{255, 255, 255, 255}) {
					if !innen && c != g {
						t.Fatalf("Streifen %v: Pixel (%d,%d) an der Kante außen geändert: %v", streifen, x, y, c)
					}
					continue
				}
				if innen && c != rot || !innen && c != (color.NRGBA{255, 255, 255, 255}) {
					t.Fatalf("Streifen %v: Pixel (%d,%d) innen %v: %v", streifen, x, y, innen, c)
				}
			}
		}
	}
}

// nahAmUmriss meldet, ob p näher als d an einer Kante des geschlossenen Vielecks liegt.
func nahAmUmriss(pts []document.Punkt, p document.Punkt, d float64) bool {
	for i := range pts {
		a, b := pts[i], pts[(i+1)%len(pts)]
		ab := b.Minus(a)
		t := ((p.X-a.X)*ab.X + (p.Y-a.Y)*ab.Y) / (ab.X*ab.X + ab.Y*ab.Y)
		t = max(0, min(1, t))
		if p.Minus(a.Plus(ab.Mal(t))).Laenge() < d {
			return true
		}
	}
	return false
}
