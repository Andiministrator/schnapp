// SPDX-License-Identifier: GPL-3.0-or-later

package export

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/palette"
	"github.com/Andiministrator/schnapp/internal/saveprogress"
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

// ADR-0068 Punkt 1: PNG mit Palette schreibt ein PNG mit Farbtyp 3 und höchstens so vielen Farben; ohne bleibt es
// bei allen.
func TestKodierePNGPalette(t *testing.T) {
	b := image.NewNRGBA(image.Rect(0, 0, 64, 4))
	for x := range 64 {
		for y := range 4 {
			b.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 4), G: 30, B: 90, A: 255})
		}
	}
	d, err := document.Neu(b)
	if err != nil {
		t.Fatal(err)
	}
	var mit, ohne bytes.Buffer
	if err := Kodiere(d, b, PNG, &mit, Optionen{PNGPalette: &palette.Wahl{Farben: 4}}); err != nil {
		t.Fatal(err)
	}
	if err := Kodiere(d, b, PNG, &ohne, Optionen{}); err != nil {
		t.Fatal(err)
	}
	g, err := png.Decode(bytes.NewReader(mit.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if p, ok := g.(*image.Paletted); !ok || len(p.Palette) > 4 {
		t.Errorf("mit Palette: %T", g)
	}
	if g, _ := png.Decode(bytes.NewReader(ohne.Bytes())); g == nil {
		t.Fatal("ohne")
	} else if _, ok := g.(*image.Paletted); ok {
		t.Error("ohne Palette paletted")
	}
}

// F-1546 (B-10): PNG mit Palette trägt durchsichtige Pixel (unter 50 %) als durchsichtig (tRNS), deckende als
// deckend.
func TestKodierePNGPaletteDurchsichtig(t *testing.T) {
	b := image.NewNRGBA(image.Rect(0, 0, 8, 2))
	for x := range 8 {
		b.SetNRGBA(x, 0, color.NRGBA{R: 200, A: 255})
		b.SetNRGBA(x, 1, color.NRGBA{G: 200, A: uint8(x * 30)})
	}
	d, err := document.Neu(b)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := Kodiere(d, b, PNG, &buf, Optionen{PNGPalette: &palette.Wahl{Farben: 4}}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(buf.Bytes(), []byte("tRNS")) {
		t.Error("kein tRNS")
	}
	g, err := png.Decode(&buf)
	if err != nil {
		t.Fatal(err)
	}
	for x := range 8 {
		_, _, _, a := g.At(x, 1).RGBA()
		if soll := x*30 >= 128; (a == 0xffff) != soll || (a != 0 && a != 0xffff) {
			t.Errorf("x=%d: Alpha %d", x, a)
		}
	}
}

// F-1545 (B-9): Das Kodieren von GIF und PNG mit Palette meldet keinen Fortschritt des Speicherns (die Vorschau der
// Exporttafel kodiert im Hintergrund, wie F-1273).
func TestKodierePaletteOhnePuls(t *testing.T) {
	b := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	d, err := document.Neu(b)
	if err != nil {
		t.Fatal(err)
	}
	vorher := saveprogress.Pulse()
	var buf bytes.Buffer
	if err := Kodiere(d, b, GIF, &buf, Optionen{}); err != nil {
		t.Fatal(err)
	}
	if err := Kodiere(d, b, PNG, &buf, Optionen{PNGPalette: &palette.Wahl{}}); err != nil {
		t.Fatal(err)
	}
	if saveprogress.Pulse() != vorher {
		t.Error("Kodieren pulst")
	}
}
