// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Formen der Lupe im Renderer (ADR-0050): Inhalt nur in der Form des Ziels, Rahmen in der Form.

func TestLupenformInhalt(t *testing.T) {
	q, z := document.R(document.Pt(2, 3), document.Pt(12, 13)), document.R(document.Pt(20, 4), document.Pt(40, 24))
	eckigDok := musterDokument(t, 48, 30)
	hinzu(t, eckigDok, lupeOhneStrich(q, z))
	eckig := bild(t, eckigDok)
	for _, form := range []document.Lupenform{document.LupeAbgerundet, document.LupeEllipse} {
		d := musterDokument(t, 48, 30)
		orig := d.Original()
		l := lupeOhneStrich(q, z)
		l.Form = form
		hinzu(t, d, l)
		b := bild(t, d)
		inhalt := LupenInhalt(d, l)
		for y := 0; y < 30; y++ {
			for x := 0; x < 48; x++ {
				m := document.Pt(float64(x)+0.5, float64(y)+0.5)
				want := orig.NRGBAAt(x, y)
				if l.ZielEnthaelt(m) {
					want = eckig.NRGBAAt(x, y)
					if got := inhalt.NRGBAAt(x, y); got != want {
						t.Errorf("%v: LupenInhalt (%d,%d) = %v, erwartet %v", form, x, y, got, want)
					}
				} else if z.Enthaelt(m) && inhalt.NRGBAAt(x, y).A != 0 {
					t.Errorf("%v: LupenInhalt (%d,%d) außerhalb der Form nicht leer", form, x, y)
				}
				if got := b.NRGBAAt(x, y); got != want {
					t.Errorf("%v: (%d,%d) = %v, erwartet %v", form, x, y, got, want)
				}
			}
		}
	}
}

func TestLupenformRahmen(t *testing.T) {
	q, z := document.R(document.Pt(2, 3), document.Pt(12, 13)), document.R(document.Pt(20, 4), document.Pt(40, 24))
	rot := color.NRGBA{R: 255, A: 255}
	for _, f := range []struct {
		form      document.Lupenform
		eckeRot   bool // Ecke des Ziels (20,4) liegt auf dem Rahmen
		scheitRot bool // Mitte der oberen Kante (30,4)
	}{
		{document.LupeRechteck, true, true},
		{document.LupeAbgerundet, false, true},
		{document.LupeEllipse, false, true},
	} {
		d := musterDokument(t, 48, 30)
		l := document.Lupe{Quelle: q, Ziel: z, Strich: document.Strich{Farbe: rot, Breite: 2}, Form: f.form}
		hinzu(t, d, l)
		b := bild(t, d)
		if got := b.NRGBAAt(20, 4) == rot; got != f.eckeRot {
			t.Errorf("%v: Ecke rot %v, erwartet %v (%v)", f.form, got, f.eckeRot, b.NRGBAAt(20, 4))
		}
		if got := b.NRGBAAt(30, 4) == rot; got != f.scheitRot {
			t.Errorf("%v: obere Kante rot %v, erwartet %v (%v)", f.form, got, f.scheitRot, b.NRGBAAt(30, 4))
		}
		// Der Rahmen kostet im Trockenlauf wie der Kasten: Pruefe läuft durch.
		if err := Pruefe(d); err != nil {
			t.Errorf("%v: Pruefe %v", f.form, err)
		}
	}
}
