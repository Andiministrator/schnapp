// SPDX-License-Identifier: GPL-3.0-or-later

package export

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"golang.org/x/image/webp"
)

// F-1554: WebP mit Qualität auf Metadaten-Blöcke, 1×1 und ganz durchsichtig.

// Auch mit Qualität schreibt der Kodierer keine Metadaten-Blöcke (Kernprinzip 3).
func TestWebPMetadatenQualitaet(t *testing.T) {
	for _, q := range []int{1, 50, 100} {
		var b bytes.Buffer
		if err := Kodiere(nil, webpTestbild(), WEBP, &b, Optionen{WebPQualitaet: q}); err != nil {
			t.Fatal(err)
		}
		for _, block := range []string{"EXIF", "XMP ", "ICCP"} {
			if bytes.Contains(b.Bytes(), []byte(block)) {
				t.Errorf("Qualität %d: Block %q in der Datei", q, block)
			}
		}
		if b.Len() < 16 || string(b.Bytes()[:4]) != "RIFF" || string(b.Bytes()[8:12]) != "WEBP" {
			t.Errorf("Qualität %d: kein WebP-Kopf", q)
		}
	}
}

// Ein Bild aus einem einzigen Pixel geht verlustfrei und mit Qualität hin und zurück.
func TestWebPEinPixel(t *testing.T) {
	m := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	m.SetNRGBA(0, 0, color.NRGBA{R: 200, G: 30, B: 90, A: 255})
	for _, q := range []int{0, 80} {
		var b bytes.Buffer
		if err := Kodiere(nil, m, WEBP, &b, Optionen{WebPQualitaet: q}); err != nil {
			t.Fatalf("Qualität %d: %v", q, err)
		}
		g, err := webp.Decode(bytes.NewReader(b.Bytes()))
		if err != nil {
			t.Fatalf("Qualität %d: %v", q, err)
		}
		if g.Bounds().Size() != (image.Point{X: 1, Y: 1}) {
			t.Fatalf("Qualität %d: Größe %v", q, g.Bounds())
		}
		r, gr, bl, a := g.At(0, 0).RGBA()
		if a>>8 != 255 {
			t.Errorf("Qualität %d: Deckung %d", q, a>>8)
		}
		if q == 0 && (r>>8 != 200 || gr>>8 != 30 || bl>>8 != 90) {
			t.Errorf("verlustfrei: Farbe %d %d %d", r>>8, gr>>8, bl>>8)
		}
	}
}

// Ein ganz durchsichtiges Bild bleibt ganz durchsichtig, verlustfrei wie mit Qualität.
func TestWebPGanzDurchsichtig(t *testing.T) {
	m := image.NewNRGBA(image.Rect(0, 0, 33, 17)) // alles 0: durchsichtig
	for _, q := range []int{0, 60} {
		var b bytes.Buffer
		if err := Kodiere(nil, m, WEBP, &b, Optionen{WebPQualitaet: q}); err != nil {
			t.Fatalf("Qualität %d: %v", q, err)
		}
		g, err := webp.Decode(bytes.NewReader(b.Bytes()))
		if err != nil {
			t.Fatalf("Qualität %d: %v", q, err)
		}
		for y := range 17 {
			for x := range 33 {
				if _, _, _, a := g.At(x, y).RGBA(); a != 0 {
					t.Fatalf("Qualität %d: Pixel (%d, %d) hat Deckung %d", q, x, y, a>>8)
				}
			}
		}
	}
}
