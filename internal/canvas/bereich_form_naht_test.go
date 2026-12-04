// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// zaehleGeaendert zählt die Pixel des Originals in r, die sich gegenüber vorher geändert haben.
func zaehleGeaendert(vor, nach *image.NRGBA, r image.Rectangle) int {
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if vor.NRGBAAt(x, y) != nach.NRGBAAt(x, y) {
				n++
			}
		}
	}
	return n
}

func kopieBild(b *image.NRGBA) *image.NRGBA {
	k := image.NewNRGBA(b.Bounds())
	copy(k.Pix, b.Pix)
	return k
}

// Bereich, dessen untere bzw. rechte Kante genau auf der Naht liegt (er reicht NICHT über die Naht): Wie viele Pixel
// des verborgenen Streifens ändert das Schwärzen je Form?
func TestFormAnDerNahtNimmtStreifenNicht(t *testing.T) {
	for _, zeilen := range []bool{false, true} {
		for _, form := range []BereichForm{BereichRechteck, BereichEllipse, BereichLasso} {
			s := bereichSitzung(t, 200, 200)
			if err := s.D.SetzeStreifen([]document.Streifen{{Zeilen: zeilen, Von: 80, Bis: 120}}); err != nil {
				t.Fatal(err)
			}
			// Naht in der Ansicht bei 80. Bereich (20,20)-(80,80): rechte und untere Kante auf der Naht bzw. frei.
			s.SetzeBereichForm(BereichRechteck)
			ziehe(s, document.Pt(20, 20), document.Pt(80, 80))
			s.SetzeBereichForm(form)
			b, _ := s.Bereich()
			vor := kopieBild(s.D.Original())
			if g := s.BereichSchwaerzen(SchwaerzSchwarz); g != BereichGeht {
				t.Fatalf("Form %v: %v", form, g)
			}
			streifen := image.Rect(80, 0, 120, 200)
			if zeilen {
				streifen = image.Rect(0, 80, 200, 120)
			}
			n := zaehleGeaendert(vor, s.D.Original(), streifen)
			t.Logf("zeilen=%v Form=%v Rahmen=%v: %d Pixel im verborgenen Streifen geändert", zeilen, form, b.Rahmen, n)
			if n != 0 {
				t.Errorf("zeilen=%v Form=%v: %d Pixel des verborgenen Streifens zerstört, obwohl der Bereich die Naht nur berührt", zeilen, form, n)
			}
		}
	}
}
