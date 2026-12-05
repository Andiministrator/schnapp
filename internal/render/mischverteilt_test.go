// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"bytes"
	"image"
	"image/color"
	"math/rand/v2"
	"testing"
)

// zufallsMischbild liefert ein Bild mit zufälligen Pixeln; anteilDeckend der Pixel ist deckend, anteilLeer ganz durchsichtig
// (0,0,0,0), der Rest halb durchsichtig. Flächen gleicher Farbe entstehen über laenge (Läufe gleicher Pixel).
func zufallsMischbild(r *rand.Rand, rect image.Rectangle, anteilDeckend, anteilLeer float64, laenge int) *image.NRGBA {
	b := image.NewNRGBA(rect)
	var c color.NRGBA
	for i := 0; i < len(b.Pix); i += 4 {
		if (i/4)%laenge == 0 {
			c = color.NRGBA{R: uint8(r.IntN(256)), G: uint8(r.IntN(256)), B: uint8(r.IntN(256)), A: uint8(1 + r.IntN(254))}
			switch x := r.Float64(); {
			case x < anteilDeckend:
				c.A = 255
			case x < anteilDeckend+anteilLeer:
				c = color.NRGBA{}
			}
		}
		b.Pix[i], b.Pix[i+1], b.Pix[i+2], b.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	return b
}

// mischeEbeneAlt ist mischeEbene vor F-1473 (einkernig, je Pixel ein neuer Einmischer und misch): die Vorgabe, gegen
// die die verteilte Fassung bitgleich sein muss.
func mischeEbeneAlt(bild, q *image.NRGBA, p int, mult bool) {
	ma := uint32(p) * 0xffff / 100
	r := q.Rect.Intersect(bild.Rect)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		qi, bi := q.PixOffset(r.Min.X, y), bild.PixOffset(r.Min.X, y)
		for x := 0; x < r.Dx(); x++ {
			s := q.Pix[qi+4*x : qi+4*x+4 : qi+4*x+4]
			if s[3] == 0 {
				continue
			}
			if mult {
				mischeMultipliziert(bild.Pix[bi+4*x:bi+4*x+4:bi+4*x+4], color.NRGBA{R: s[0], G: s[1], B: s[2], A: s[3]}, ma)
				continue
			}
			e := neuerEinmischer(bild, color.NRGBA{R: s[0], G: s[1], B: s[2], A: s[3]})
			e.misch(bild.Pix[bi+4*x:bi+4*x+4:bi+4*x+4], ma)
		}
	}
}

// TestMischeEbeneBitgleich hält die verteilte mischeEbene (F-1473) bitgleich zur einkernigen Fassung: Grund deckend,
// gemischt und durchsichtig, Zwischenbild teils außerhalb des Bilds, groß genug für mehrere Bänder, Deckkraft 1 bis
// 99 und multiplizierend.
func TestMischeEbeneBitgleich(t *testing.T) {
	r := rand.New(rand.NewPCG(1473, 1))
	bildRect := image.Rect(0, 0, 900, 700)
	for _, fall := range []struct {
		name          string
		deckend, leer float64
	}{
		{"Grund deckend", 1, 0},
		{"Grund gemischt", 0.5, 0.25},
		{"Grund durchsichtig", 0, 1},
	} {
		for _, p := range []int{1, 33, 50, 99} {
			for _, mult := range []bool{false, true} {
				grund := zufallsMischbild(r, bildRect, fall.deckend, fall.leer, 7)
				q := zufallsMischbild(r, image.Rect(-30, 20, 880, 760), 0.6, 0.2, 13)
				alt := image.NewNRGBA(bildRect)
				copy(alt.Pix, grund.Pix)
				mischeEbeneAlt(alt, q, p, mult)
				mischeEbene(grund, q, p, mult)
				if !bytes.Equal(alt.Pix, grund.Pix) {
					t.Fatalf("%s, Deckkraft %d, mult %v: verteilt nicht bitgleich", fall.name, p, mult)
				}
			}
		}
	}
}

// TestWendeBlockAnVerteiltBitgleich hält das Aufteilen eines frisch gerasterten Blocks (F-1473) bitgleich zum
// Abspielen Zeile für Zeile, auch mit einem Ausschnitt, der oben, links und rechts über das Bild ragt, und einem Block,
// der nur teilweise sichtbar ist.
func TestWendeBlockAnVerteiltBitgleich(t *testing.T) {
	r := rand.New(rand.NewPCG(1473, 2))
	bildRect := image.Rect(0, 0, 1200, 400)
	ausschnitt := image.Rect(-40, -10, 1250, 380)
	sichtbar := ausschnitt.Intersect(bildRect)
	e := neuerEinmischer(nil, color.NRGBA{R: 200, G: 40, B: 90, A: 180})
	zeile := func(m []uint32, pix []byte) { mischeZeile(&e, m, pix) }
	for _, y0 := range []int{0, 64, 320, 384} {
		maske := make([]uint32, 64*ausschnitt.Dx())
		for i := range maske {
			switch x := r.IntN(4); x {
			case 0:
				maske[i] = 0
			case 1:
				maske[i] = 0xffff
			default:
				maske[i] = uint32(r.IntN(0x10000))
			}
		}
		for _, f := range []func([]uint32, []byte){zeile, radiereZeile[uint32]} {
			a := zufallsMischbild(r, bildRect, 0.5, 0.25, 5)
			b := image.NewNRGBA(bildRect)
			copy(b.Pix, a.Pix)
			wendeBlockAn(a, ausschnitt, sichtbar, y0, maske, f)
			wendeBlockAnVerteilt(b, ausschnitt, sichtbar, y0, maske, f)
			if !bytes.Equal(a.Pix, b.Pix) {
				t.Fatalf("Block ab %d: verteilt nicht bitgleich", y0)
			}
		}
	}
}
