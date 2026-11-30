// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// skalaTestbild ist ein Bild w×h mit Mustern und einem durchsichtigen Streifen in der Mitte.
func skalaTestbild(w, h int) *image.NRGBA {
	b := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.NRGBA{R: uint8(x * 7), G: uint8(y * 5), B: uint8((x ^ y) * 3), A: 255}
			if x >= w/2-2 && x < w/2+2 {
				c = color.NRGBA{}
			}
			b.SetNRGBA(x, y, c)
		}
	}
	return b
}

// ADR-0059 Nachtrag 3 Punkt 3: render.Bild liefert die Ausgabegröße, render.Ansicht die Ansicht.
func TestBildMitSkala(t *testing.T) {
	d, err := document.Neu(skalaTestbild(64, 40))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []int{10, 25, 33, 50, 67, 75, 100, 150, 200, 300, 400} {
		if err := d.SetzeSkala(p); err != nil {
			t.Fatal(err)
		}
		b, err := Bild(d)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := b.Bounds().Size(), d.AusgabeGroesse(); got != want || b.Bounds().Min != (image.Point{}) {
			t.Errorf("%d %%: Bild %v, Ausgabe %v", p, b.Bounds(), want)
		}
		a, err := Ansicht(d)
		if err != nil {
			t.Fatal(err)
		}
		if a.Bounds().Size() != d.Groesse() {
			t.Errorf("%d %%: Ansicht %v, Ansicht des Dokuments %v", p, a.Bounds(), d.Groesse())
		}
	}
}

// Ganzzahliges Vergrößern wiederholt die Pixel genau (Punkt 2).
func TestSkalierenWiederholt(t *testing.T) {
	q := skalaTestbild(9, 5)
	for k := 2; k <= 4; k++ {
		z := skalieren(q, image.Pt(9*k, 5*k))
		for y := 0; y < 5*k; y++ {
			for x := 0; x < 9*k; x++ {
				if z.NRGBAAt(x, y) != q.NRGBAAt(x/k, y/k) {
					t.Fatalf("Faktor %d: (%d,%d) %v, Quelle %v", k, x, y, z.NRGBAAt(x, y), q.NRGBAAt(x/k, y/k))
				}
			}
		}
	}
}

// Ein Bild mit Versatz (Bounds nicht bei 0) wird ebenso genau wiederholt.
func TestSkalierenWiederholtMitVersatz(t *testing.T) {
	q := skalaTestbild(12, 8).SubImage(image.Rect(3, 2, 9, 7)).(*image.NRGBA)
	z := skalieren(q, image.Pt(12, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 12; x++ {
			if z.NRGBAAt(x, y) != q.NRGBAAt(3+x/2, 2+y/2) {
				t.Fatalf("(%d,%d) %v, Quelle %v", x, y, z.NRGBAAt(x, y), q.NRGBAAt(3+x/2, 2+y/2))
			}
		}
	}
}

// Verkleinern einer einfarbigen Fläche bleibt dieselbe Farbe (flächentreu, keine Abdunklung durch den Spalt im
// vormultiplizierten Raum), Durchsichtiges bleibt durchsichtig.
func TestSkalierenFarbtreu(t *testing.T) {
	q := image.NewNRGBA(image.Rect(0, 0, 40, 30))
	for i := 0; i < len(q.Pix); i += 4 {
		q.Pix[i], q.Pix[i+1], q.Pix[i+2], q.Pix[i+3] = 200, 100, 50, 255
	}
	for x := 0; x < 10; x++ { // linke Spalten durchsichtig
		for y := 0; y < 30; y++ {
			q.SetNRGBA(x, y, color.NRGBA{})
		}
	}
	for _, g := range []image.Point{{20, 15}, {10, 8}, {60, 45}, {13, 9}} {
		z := skalieren(q, g)
		// Mitte des rechten, deckenden Teils
		if c := z.NRGBAAt(g.X*3/4, g.Y/2); c != (color.NRGBA{200, 100, 50, 255}) {
			t.Errorf("%v: deckende Fläche %v", g, c)
		}
		if c := z.NRGBAAt(0, g.Y/2); c.A != 0 {
			t.Errorf("%v: durchsichtiger Rand %v", g, c)
		}
		// Am Übergang: nie dunkler als die Farbe (vormultipliziert gerechnet).
		for x := 0; x < g.X; x++ {
			c := z.NRGBAAt(x, g.Y/2)
			if c.A > 0 && c.A < 255 && (c.R < 190 || c.G < 90) {
				t.Errorf("%v: Übergang bei x=%d dunkel: %v", g, x, c)
			}
		}
	}
}

// Gleiche Größe liefert das Bild selbst, ohne Kopie.
func TestSkalierenGleicheGroesse(t *testing.T) {
	q := skalaTestbild(5, 5)
	if skalieren(q, image.Pt(5, 5)) != q {
		t.Error("Kopie bei gleicher Größe")
	}
}

// BenchmarkSkalieren misst die Zeit des Skalierens je Pixel (Ansicht plus Ausgabe) für skalierGewicht.
func BenchmarkSkalieren(b *testing.B) {
	q := skalaTestbild(3840, 2160)
	for _, p := range []int{25, 50, 67, 150, 200, 400} {
		g := document.AusgabeGroesseVon(q.Bounds().Size(), p)
		b.Run(fmt.Sprintf("%d", p), func(b *testing.B) {
			for b.Loop() {
				skalieren(q, g)
			}
			flaeche := float64(3840*2160 + g.X*g.Y)
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/flaeche, "ns/px")
		})
	}
}

// Punkt 4: Pruefe zählt das Skalieren (Fläche von Ansicht und Ausgabe), ganzzahliges Vergrößern billiger.
func TestSkalierKostenImAufwand(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 100, 50)))
	if err != nil {
		t.Fatal(err)
	}
	ohne := Aufwand(d)
	for _, f := range []struct {
		p    int
		soll float64
	}{
		{50, skalierGewicht * (5000 + 1250)},
		{150, skalierGewicht * (5000 + 11250)},
		{200, wiederholGewicht * (5000 + 20000)},
		{100, 0},
	} {
		if err := d.SetzeSkala(f.p); err != nil {
			t.Fatal(err)
		}
		if got := Aufwand(d) - ohne; got != f.soll {
			t.Errorf("%d %%: Mehraufwand %v, erwartet %v", f.p, got, f.soll)
		}
	}
	// Eine größte Ansicht mit Skala bleibt unter dem Budget (Fläche allein).
	if k := skalierGewicht * 2 * document.MaxPixel; k > grenzen.gesamt/2 {
		t.Errorf("Skalieren der größten Ansicht kostet %v, über der Hälfte des Budgets %v", k, grenzen.gesamt)
	}
}
