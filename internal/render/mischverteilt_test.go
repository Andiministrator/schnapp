// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"bytes"
	"image"
	"image/color"
	"math/rand/v2"
	"runtime"
	"slices"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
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
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(8)) // mehrere Bänder auch auf kleinen Rechnern (Kritik #441 V-1)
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
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(8)) // mehrere Teile auch auf kleinen Rechnern (Kritik #441 V-1)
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

// TestMischeEinsWieMisch hält mischeEins gleich zu misch für jede Quelle, jede Deckung und jedes Zielpixel: mischeEbene
// und lupenBild mischen seit F-1473/F-1476 über mischeEins (Zufall, dazu die Randwerte 0 und 0xffff).
func TestMischeEinsWieMisch(t *testing.T) {
	r := rand.New(rand.NewPCG(1476, 1))
	for range 2_000_000 {
		f := color.NRGBA{R: uint8(r.IntN(256)), G: uint8(r.IntN(256)), B: uint8(r.IntN(256)), A: uint8(r.IntN(256))}
		var ma uint32
		switch r.IntN(4) {
		case 0:
		case 1:
			ma = 0xffff
		default:
			ma = uint32(r.IntN(0x10000))
		}
		p := []byte{uint8(r.IntN(256)), uint8(r.IntN(256)), uint8(r.IntN(256)), uint8(r.IntN(256))}
		switch r.IntN(4) {
		case 0:
			p[3] = 0xff
		case 1:
			p[0], p[1], p[2], p[3] = 0, 0, 0, 0
		}
		a, b := slices.Clone(p), slices.Clone(p)
		e := neuerEinmischer(nil, f)
		e.misch(a, ma)
		e.mischeEins(ma, b)
		if !bytes.Equal(a, b) {
			t.Fatalf("Quelle %v, Deckung %#x, Ziel %v: misch %v, mischeEins %v", f, ma, p, a, b)
		}
	}
}

// TestLupenBildVerteiltBitgleich: Lupen (alle Formen, vergrößernd und verkleinernd, mit Deckkraft, über einer Naht)
// rendern auf einem und auf acht Kernen dieselben Pixel (Kritik #441 K-1, F-1476).
func TestLupenBildVerteiltBitgleich(t *testing.T) {
	r := rand.New(rand.NewPCG(1476, 2))
	org := zufallsMischbild(r, image.Rect(0, 0, 700, 500), 0.7, 0.1, 9)
	d, err := document.Neu(org)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeStreifen([]document.Streifen{{Von: 300, Bis: 340}}); err != nil {
		t.Fatal(err)
	}
	for i, form := range document.Lupenformen {
		l := document.Lupe{Quelle: document.R(document.Pt(50+float64(i)*30, 40), document.Pt(250, 200)),
			Ziel:   document.R(document.Pt(10, 60+float64(i)*20), document.Pt(640, 470)),
			Strich: document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 3}, Form: form}
		if _, err := d.Hinzufuegen(document.MitEbene(l, document.Ebene{Transparenz: uint8(30 * i)})); err != nil {
			t.Fatal(err)
		}
	}
	klein := document.Lupe{Quelle: document.R(document.Pt(0, 0), document.Pt(690, 490)),
		Ziel: document.R(document.Pt(400, 300), document.Pt(600, 440)), Strich: document.Strich{Breite: 0}}
	if _, err := d.Hinzufuegen(klein); err != nil {
		t.Fatal(err)
	}
	bild := func(kerne int) []byte {
		defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(kerne))
		b, err := Bild(d)
		if err != nil {
			t.Fatal(err)
		}
		return b.Pix
	}
	if !bytes.Equal(bild(1), bild(8)) {
		t.Fatal("Lupen auf acht Kernen nicht bitgleich zu einem Kern")
	}
}

// TestLupenBildWieVorher: Eine Lupe ohne Rahmen über halbdurchsichtigem Grund mit durchsichtigen Quellpixeln zeichnet
// dieselben Pixel wie die Regel vor F-1476 (je Pixel neuerEinmischer und misch, durchsichtige Quelle übergangen).
func TestLupenBildWieVorher(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(8))
	r := rand.New(rand.NewPCG(1476, 3))
	org := zufallsMischbild(r, image.Rect(0, 0, 600, 400), 0.3, 0.3, 5)
	ohne, err := document.Neu(org)
	if err != nil {
		t.Fatal(err)
	}
	grund, err := Bild(ohne)
	if err != nil {
		t.Fatal(err)
	}
	d, err := document.Neu(org)
	if err != nil {
		t.Fatal(err)
	}
	l := document.Lupe{Quelle: document.R(document.Pt(20, 30), document.Pt(220, 180)),
		Ziel: document.R(document.Pt(5, 5), document.Pt(595, 395)), Strich: document.Strich{Breite: 0}}
	if _, err := d.Hinzufuegen(l); err != nil {
		t.Fatal(err)
	}
	neu, err := Bild(d)
	if err != nil {
		t.Fatal(err)
	}
	inhalt := LupenInhalt(d, l)
	for y := inhalt.Rect.Min.Y; y < inhalt.Rect.Max.Y; y++ {
		for x := inhalt.Rect.Min.X; x < inhalt.Rect.Max.X; x++ {
			q := inhalt.Pix[inhalt.PixOffset(x, y):]
			if q[3] == 0 {
				continue
			}
			e := neuerEinmischer(grund, color.NRGBA{R: q[0], G: q[1], B: q[2], A: q[3]})
			i := grund.PixOffset(x, y)
			e.misch(grund.Pix[i:i+4:i+4], 0xffff)
		}
	}
	if !bytes.Equal(grund.Pix, neu.Pix) {
		t.Fatal("Lupe zeichnet anders als die Regel vor F-1476")
	}
}
