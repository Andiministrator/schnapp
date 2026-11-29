// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0052 Punkt 2: Die Teile eines Zeichens überlappen (Haken: zwei Striche am Knick); durchscheinend gefüllt deckt
// die Überlappung nicht doppelt. Plakette in der Füllfarbe, Zeichen darauf; außerhalb der Plakette bleibt das Bild.
func TestStempelGezeichnet(t *testing.T) {
	weiss := image.NewNRGBA(image.Rect(0, 0, 260, 260))
	for i := range weiss.Pix {
		weiss.Pix[i] = 255
	}
	d, err := document.Neu(weiss)
	if err != nil {
		t.Fatal(err)
	}
	// Haken ohne Plakette, 240 px (10 px je Rastereinheit), halb durchscheinend.
	if _, err := d.Hinzufuegen(document.Stempel{Name: "check", Bereich: document.R(document.Pt(0, 0), document.Pt(240, 240)),
		Farbe: color.NRGBA{B: 200, A: 128}}); err != nil {
		t.Fatal(err)
	}
	b, err := Bild(d)
	if err != nil {
		t.Fatal(err)
	}
	knick := b.NRGBAAt(95, 175)    // im Knick: beide Striche
	einzeln := b.NRGBAAt(140, 125) // nur im langen Strich
	if knick != einzeln || knick == (color.NRGBA{255, 255, 255, 255}) {
		t.Errorf("Knick %v, einzelner Strich %v: Überlappung doppelt gedeckt oder nichts gezeichnet", knick, einzeln)
	}
	if b.NRGBAAt(20, 20) != (color.NRGBA{255, 255, 255, 255}) {
		t.Errorf("außerhalb des Zeichens gefärbt: %v", b.NRGBAAt(20, 20))
	}
	// Mit Plakette: Ecke des Bereichs bleibt (Kreis), Mitte des Kreises außerhalb des Zeichens in der Füllfarbe.
	d2, err := document.Neu(weiss)
	if err != nil {
		t.Fatal(err)
	}
	gruen := color.NRGBA{G: 160, A: 255}
	if _, err := d2.Hinzufuegen(document.Stempel{Name: "minus", Bereich: document.R(document.Pt(0, 0), document.Pt(240, 240)),
		Farbe: color.NRGBA{R: 255, G: 255, B: 255, A: 255}, Grund: gruen}); err != nil {
		t.Fatal(err)
	}
	b2, err := Bild(d2)
	if err != nil {
		t.Fatal(err)
	}
	if b2.NRGBAAt(3, 3) != (color.NRGBA{255, 255, 255, 255}) || b2.NRGBAAt(120, 60) != gruen ||
		b2.NRGBAAt(120, 120) != (color.NRGBA{255, 255, 255, 255}) {
		t.Errorf("Plakette: Ecke %v, oben %v, Mitte (Minus) %v", b2.NRGBAAt(3, 3), b2.NRGBAAt(120, 60), b2.NRGBAAt(120, 120))
	}
}
