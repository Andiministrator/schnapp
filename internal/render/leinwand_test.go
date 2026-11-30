// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0059 Punkte 4 und 5: Der Renderer füllt den Rand mit der Leinwandfarbe, zeichnet Objekte im Rand (auch eine
// Ellipse ganz im Rand) und dunkelt den Rand mit einem Spotlight ab.
func TestBildMitRand(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 40, 30)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeZuschnitt(image.Rect(-30, 0, 40, 30)); err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeLeinwand(color.NRGBA{255, 255, 255, 255}); err != nil {
		t.Fatal(err)
	}
	rot := color.NRGBA{R: 255, A: 255}
	if _, err := d.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(-28, 4), document.Pt(-8, 24)),
		Fuellung: rot, Form: document.FormEllipse}); err != nil {
		t.Fatal(err)
	}
	b, err := Bild(d)
	if err != nil {
		t.Fatal(err)
	}
	if b.Rect.Size() != image.Pt(70, 30) {
		t.Fatalf("Größe %v", b.Rect)
	}
	if c := b.NRGBAAt(1, 1); c != (color.NRGBA{255, 255, 255, 255}) {
		t.Errorf("Rand: %v", c)
	}
	if c := b.NRGBAAt(12, 14); c != rot {
		t.Errorf("Ellipse im Rand: %v", c)
	}
	if c := b.NRGBAAt(50, 14); c != (color.NRGBA{}) {
		t.Errorf("Bild: %v", c)
	}
	if _, err := d.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(10, 5), document.Pt(20, 15)),
		Aussen: true, Fuellung: color.NRGBA{A: 255}}); err != nil {
		t.Fatal(err)
	}
	b, err = Bild(d)
	if err != nil {
		t.Fatal(err)
	}
	if c := b.NRGBAAt(1, 1); c != (color.NRGBA{A: 255}) {
		t.Errorf("Spotlight dunkelt den Rand nicht: %v", c)
	}
}
