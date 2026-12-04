// SPDX-License-Identifier: GPL-3.0-or-later

package document

// Kritik #325 Teil b (B-2): Ersatzmittel beim Weichzeichnen in Form und Rückfall des Mittels, wenn alle Pixel der Form
// in Streifen liegen.

import (
	"image"
	"image/color"
	"testing"
)

func einfarbig(w, h int, c color.NRGBA) *image.NRGBA {
	b := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(b.Pix); i += 4 {
		b.Pix[i], b.Pix[i+1], b.Pix[i+2], b.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	return b
}

// Eine Form aus einem Pixel bei großem σ behält ihre Farbe (normierte Faltung) und lässt das Umfeld unberührt. Das
// Gewicht rundet dabei nicht auf 0 (gemessen: mindestens 2 bei σ ≤ MaxWeich); den Ersatzzweig erreicht dieser Test
// nicht, er bleibt Absicherung (ADR-0063 Nachtrag 5 Punkt 2, Verify V-3).
func TestWeichInFormErsatzmittel(t *testing.T) {
	rot := color.NRGBA{R: 200, G: 30, B: 40, A: 255}
	d, err := Neu(einfarbig(64, 64, rot))
	if err != nil {
		t.Fatal(err)
	}
	// Ein Pixel (25, 25) mit einer Spitze ohne Fläche, damit der Rahmen die Mindestgröße hat.
	f := []Punkt{Pt(25, 25), Pt(26, 25), Pt(26, 26), Pt(34, 34), Pt(26, 26), Pt(25, 26)}
	if err := d.Schwaerzen(image.Rect(10, 10, 40, 40), Schwaerzung{Weich: MaxWeich, Form: &f}); err != nil {
		t.Fatal(err)
	}
	if c := d.Original().NRGBAAt(25, 25); c != rot {
		t.Errorf("Pixel der Form %v, Farbe der Form %v erwartet", c, rot)
	}
	if c := d.Original().NRGBAAt(25, 27); c != rot {
		t.Errorf("Pixel außerhalb verändert: %v", c)
	}
}

// Liegen alle Pixel der Form in einem Streifen, nimmt das Mittel sie alle (nicht 0, nicht unsichtbar „nichts“).
func TestMittelFormNurImStreifen(t *testing.T) {
	gruen := color.NRGBA{R: 10, G: 180, B: 60, A: 255}
	d, err := Neu(einfarbig(100, 60, gruen))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeStreifen([]Streifen{{Von: 30, Bis: 60}}); err != nil {
		t.Fatal(err)
	}
	f := []Punkt{Pt(35, 10), Pt(50, 10), Pt(50, 30), Pt(35, 30)}
	m := formMaske(&f, image.Rect(30, 5, 60, 35))
	c, ok := d.mittelSichtbarIn(image.Rect(30, 5, 60, 35), m)
	if !ok || c != gruen {
		t.Errorf("Mittel %v (%v), %v erwartet", c, ok, gruen)
	}
}
