// SPDX-License-Identifier: GPL-3.0-or-later

package export

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/palette"
)

// ADR-0067 Punkt 1: GIF ist der fünfte Filter, Endung .gif; Kodiere schreibt ein GIF mit höchstens der gewählten
// Zahl an Farben, durchsichtige Pixel bleiben durchsichtig, Farben 0 gilt als 256.
func TestKodiereGIF(t *testing.T) {
	if AusIndex(4) != GIF || GIF.Endung() != ".gif" || GIF.MIME() != "image/gif" {
		t.Fatal("Filter/Endung")
	}
	if f, ok := AusEndung("bild.GIF"); !ok || f != GIF {
		t.Error("Endung .GIF")
	}
	b := image.NewNRGBA(image.Rect(0, 0, 64, 16))
	for x := range 64 {
		for y := range 16 {
			b.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 4), G: 80, B: 200, A: 255})
		}
	}
	b.SetNRGBA(0, 0, color.NRGBA{})
	d, err := document.Neu(b)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []struct {
		farben int
		max    int
	}{{0, 256}, {8, 8}, {2, 2}} {
		var buf bytes.Buffer
		if err := Kodiere(d, b, GIF, &buf, Optionen{GIF: palette.Wahl{Farben: f.farben}}); err != nil {
			t.Fatal(err)
		}
		g, err := gif.Decode(&buf)
		if err != nil {
			t.Fatal(err)
		}
		p := g.(*image.Paletted)
		if len(p.Palette) > f.max || (f.farben == 0 && len(p.Palette) < 60) {
			t.Errorf("Farben %d: Palette %d", f.farben, len(p.Palette))
		}
		if _, _, _, a := p.At(0, 0).RGBA(); a != 0 {
			t.Errorf("Farben %d: durchsichtiges Pixel deckend", f.farben)
		}
	}
	// Ohne Bild rendert Kodiere selbst.
	var buf bytes.Buffer
	if err := Kodiere(d, nil, GIF, &buf, Optionen{}); err != nil || buf.Len() == 0 {
		t.Errorf("ohne Bild: %v", err)
	}
}
