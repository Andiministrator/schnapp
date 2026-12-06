// SPDX-License-Identifier: GPL-3.0-or-later

package countdown

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// SCHNAPP_BILD_ORDNER schreibt die Plaketten als PNG zum Ansehen (Sichtprobe ohne Compositor).
func TestPlaketteBilder(t *testing.T) {
	ordner := os.Getenv("SCHNAPP_BILD_ORDNER")
	if ordner == "" {
		t.Skip("nur mit SCHNAPP_BILD_ORDNER")
	}
	for _, f := range []struct {
		seite int
		s     Stand
	}{
		{144, Stand{Zahl: 10, Rest: 1, Auftritt: 1}},
		{180, Stand{Zahl: 5, Rest: 0.62, Auftritt: 1}},
		{288, Stand{Zahl: 3, Rest: 0.3, Auftritt: 0.4}},
		{180, Stand{Zahl: 0, Rest: 0, Auftritt: 1}},
		{180, Stand{Zahl: 12, Rest: 0.9, Auftritt: 1}},
		{180, Stand{Zahl: 46, Rest: 0.5, Auftritt: 1}},
		{180, Stand{Zahl: 78, Rest: 0.5, Auftritt: 1}},
		{180, Stand{Zahl: 9, Rest: 0.5, Auftritt: 1}},
	} {
		schreibe(t, filepath.Join(ordner, fmt.Sprintf("plakette-%d-%d.png", f.seite, f.s.Zahl)), Plakette(f.seite, f.s))
	}
	schreibe(t, filepath.Join(ordner, "rahmen.png"), Rahmen(image.Pt(300, 200), image.Rect(0, 0, 300, 200), 3, 24))
}

func schreibe(t *testing.T, pfad string, img image.Image) {
	t.Helper()
	f, err := os.Create(pfad)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

// Jede Ziffer 0 bis 9 hat Züge und färbt in der Plakette Pixel in grau-100; der Ring ist in der Mitte oben orange,
// solange Rest > 0, und grau bei leerem Ring.
func TestPlaketteInhalt(t *testing.T) {
	for d := 0; d <= 9; d++ {
		if len(zifferZuege(d)) == 0 {
			t.Errorf("Ziffer %d ohne Züge", d)
		}
		img := Plakette(144, Stand{Zahl: d, Rest: 1, Auftritt: 1})
		if hell(img) == 0 {
			t.Errorf("Ziffer %d zeichnet nichts", d)
		}
	}
	oben := func(s Stand) color.RGBA {
		img := Plakette(144, s)
		return img.RGBAAt(72, 20) // Mitte des Rings oben
	}
	if c := oben(Stand{Zahl: 3, Rest: 0.5, Auftritt: 1}); c != orange500 {
		t.Errorf("Ring oben %v, Soll orange", c)
	}
	if c := oben(Stand{Zahl: 3, Rest: 0, Auftritt: 1}); c != grau700 {
		t.Errorf("leerer Ring oben %v, Soll grau-700", c)
	}
	// Rechts (3 Uhr) ist der Ring bei Rest 0,5 leer, bei 0,3 auch, bei 0,8 voll (im Uhrzeigersinn ab oben).
	rechts := func(rest float64) color.RGBA {
		return Plakette(144, Stand{Zahl: 3, Rest: rest, Auftritt: 1}).RGBAAt(124, 72)
	}
	if rechts(0.2) != grau700 || rechts(0.3) != orange500 {
		t.Errorf("Ring rechts bei 0,2 %v und 0,3 %v", rechts(0.2), rechts(0.3))
	}
	// Zu Beginn des Auftritts ist die Zahl kleiner und blasser, aber da (kein leeres Blinken).
	anfang, voll := Plakette(144, Stand{Zahl: 8, Rest: 1, Auftritt: 0}), Plakette(144, Stand{Zahl: 8, Rest: 1, Auftritt: 1})
	if blass(anfang) == 0 || blass(anfang) >= blass(voll) {
		t.Errorf("Auftritt: %d Pixel zu Beginn, %d ruhig", blass(anfang), blass(voll))
	}
}

// blass zählt Pixel der Zahl, auch halb deckend (heller als die Fläche grau-900).
func blass(img *image.RGBA) int {
	n := 0
	for i := 0; i < len(img.Pix); i += 4 {
		if r, g := int(img.Pix[i]), int(img.Pix[i+1]); r > 0x60 && r-g < 8 && g-r < 8 {
			n++
		}
	}
	return n
}

// hell zählt Pixel nahe grau-100 (die Zahl).
func hell(img *image.RGBA) int {
	n := 0
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i] > 0xd0 && img.Pix[i+1] > 0xd0 && img.Pix[i+2] > 0xd0 {
			n++
		}
	}
	return n
}

// Rahmen: Band an den Kanten grün, Ecken orange, innen durchsichtig; inShm tauscht Rot und Blau.
func TestRahmenUndShm(t *testing.T) {
	img := Rahmen(image.Pt(100, 60), image.Rect(10, 10, 90, 50), 2, 8)
	if c := img.RGBAAt(50, 10); c != gruen500 {
		t.Errorf("Kante %v", c)
	}
	if c := img.RGBAAt(11, 11); c != orange500 {
		t.Errorf("Ecke %v", c)
	}
	if c := img.RGBAAt(50, 30); c.A != 0 {
		t.Errorf("innen %v", c)
	}
	if c := img.RGBAAt(5, 5); c.A != 0 {
		t.Errorf("außen %v", c)
	}
	b := make([]byte, 100*60*4)
	inShm(b, img)
	o := (10*100 + 50) * 4
	if b[o] != gruen500.B || b[o+2] != gruen500.R || b[o+3] != 0xff {
		t.Errorf("shm %v", b[o:o+4])
	}
}

// ADR-0042 Nachtrag 6: außerhalb des Lochs die Abdunklung des Overlays (vormultipliziert), im Loch unberührt; ohne
// Loch alles abgedunkelt.
func TestAbdunkeln(t *testing.T) {
	img := Rahmen(image.Pt(100, 60), image.Rect(10, 10, 90, 50), 2, 8)
	Abdunkeln(img, image.Rect(10, 10, 90, 50))
	soll := color.RGBA{R: mult(0x16, 0x5D), G: mult(0x18, 0x5D), B: mult(0x1B, 0x5D), A: 0x5D}
	for _, p := range []image.Point{{0, 0}, {99, 59}, {5, 30}, {95, 30}, {50, 5}, {50, 55}} {
		if c := img.RGBAAt(p.X, p.Y); c != soll {
			t.Errorf("außen %v: %v, Soll %v", p, c, soll)
		}
	}
	if c := img.RGBAAt(50, 30); c != (color.RGBA{}) {
		t.Errorf("Mitte des Lochs %v, Soll durchsichtig", c)
	}
	if c := img.RGBAAt(10, 30); c != gruen500 {
		t.Errorf("Band im Loch %v, Soll gruen-500", c)
	}
	voll := image.NewRGBA(image.Rect(0, 0, 4, 4))
	Abdunkeln(voll, image.Rectangle{})
	if voll.RGBAAt(2, 2) != soll {
		t.Errorf("ohne Loch %v", voll.RGBAAt(2, 2))
	}
}

// Kritik B-10: Das Bild der Rahmen-Fläche ist abgedunkelt außerhalb des Bands, durchsichtig im Bereich, das Band liegt
// um den Bereich; bei Skala 2 in physischen Pixeln.
func TestRahmenBildAbgedunkelt(t *testing.T) {
	l := Lage(image.Rect(200, 100, 600, 400), 2, image.Pt(800, 500))
	img := rahmenBild(l, func(x int) int { return x * 2 })
	if img.Rect.Size() != image.Pt(1600, 1000) {
		t.Fatalf("Größe %v", img.Rect.Size())
	}
	dunkel := color.RGBA{R: mult(0x16, 0x5D), G: mult(0x18, 0x5D), B: mult(0x1B, 0x5D), A: 0x5D}
	if c := img.RGBAAt(0, 0); c != dunkel {
		t.Errorf("außen %v, Soll %v", c, dunkel)
	}
	if c := img.RGBAAt(400, 250); c != (color.RGBA{}) {
		t.Errorf("im Bereich %v, Soll durchsichtig", c)
	}
	if c := img.RGBAAt(197, 250); c != gruen500 { // Band links: (100-2)*2 = 196 bis 200
		t.Errorf("Band %v, Soll gruen-500", c)
	}
}
