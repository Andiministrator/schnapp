// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"fmt"
	"image"
	"image/color"
	"runtime"
	"slices"
	"testing"

	xdraw "golang.org/x/image/draw"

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
		if err := d.SetzeSkala(document.SkalaProzent(p)); err != nil {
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
		g := document.AusgabeGroesseVon(q.Bounds().Size(), document.SkalaProzent(p))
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
		if err := d.SetzeSkala(document.SkalaProzent(f.p)); err != nil {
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

// BenchmarkSkalierenEinKern misst Catmull-Rom auf einem Kern (Grundlage von skalierGewicht).
func BenchmarkSkalierenEinKern(b *testing.B) {
	q := skalaTestbild(3840, 2160)
	for _, p := range []int{25, 50, 67, 150} {
		g := document.AusgabeGroesseVon(q.Bounds().Size(), document.SkalaProzent(p))
		b.Run(fmt.Sprintf("%d", p), func(b *testing.B) {
			for b.Loop() {
				skalierenCR(q, g, 1)
			}
			flaeche := float64(3840*2160 + g.X*g.Y)
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/flaeche, "ns/px")
		})
	}
}

// F-1232: Das Ergebnis hängt weder von der Zahl der Kerne noch von der Größe der Bänder ab (bitgleich).
func TestSkalierenBaenderBitgleich(t *testing.T) {
	q := skalaTestbild(301, 173)
	for _, g := range []image.Point{{75, 43}, {451, 259}, {100, 58}, {30, 17}, {301, 50}, {40, 173}} {
		ref := skalierenCRBand(q, g, 1, 1<<30)
		for _, f := range []struct{ kerne, band int }{{1, 1}, {8, 1}, {3, 16 * 451 * 7}, {8, 1 << 20}} {
			if z := skalierenCRBand(q, g, f.kerne, f.band); !slices.Equal(ref.Pix, z.Pix) {
				t.Errorf("%v mit %d Kernen, Band %d: weicht ab", g, f.kerne, f.band)
			}
		}
	}
}

// F-1232: Der Speicher bleibt begrenzt: 4K auf 150 % fordert weniger als 200 MiB an (vorher 522 MiB), davon rund
// 71 MiB das Ergebnis.
func TestSkalierenSpeicher(t *testing.T) {
	q := skalaTestbild(3840, 2160)
	g := document.AusgabeGroesseVon(q.Bounds().Size(), document.SkalaProzent(150))
	runtime.GC()
	var vor, nach runtime.MemStats
	runtime.ReadMemStats(&vor)
	skalieren(q, g)
	runtime.ReadMemStats(&nach)
	if mib := (nach.TotalAlloc - vor.TotalAlloc) >> 20; mib >= 200 {
		t.Errorf("angefordert %d MiB", mib)
	}
}

// Ein deckendes Bild bleibt nach Catmull-Rom in jedem Pixel deckend, ein durchsichtiges durchsichtig.
func TestSkalierenDeckend(t *testing.T) {
	q := skalaTestbild(97, 61)
	for i := 3; i < len(q.Pix); i += 4 {
		q.Pix[i] = 255
	}
	for _, g := range []image.Point{{65, 41}, {145, 91}, {24, 15}} {
		z := skalieren(q, g)
		for i := 3; i < len(z.Pix); i += 4 {
			if z.Pix[i] != 255 {
				t.Fatalf("%v: Pixel %d Alpha %d", g, i/4, z.Pix[i])
			}
		}
	}
	leer := image.NewNRGBA(image.Rect(0, 0, 50, 30))
	if z := skalieren(leer, image.Pt(33, 20)); slices.ContainsFunc(z.Pix, func(b uint8) bool { return b != 0 }) {
		t.Error("durchsichtiges Bild nicht durchsichtig")
	}
}

// Das Ergebnis liegt nahe an x/image/draw (Catmull-Rom als Bezug, ADR-0059 Nachtrag 3 Punkt 2): im Inneren höchstens
// 2 Stufen je Kanal Abweichung.
func TestSkalierenWieXDraw(t *testing.T) {
	q := skalaTestbild(200, 120)
	for i := 3; i < len(q.Pix); i += 4 {
		q.Pix[i] = 255
	}
	for _, g := range []image.Point{{100, 60}, {67, 40}, {300, 180}, {150, 90}} {
		ref := image.NewRGBA(image.Rectangle{Max: g})
		xdraw.CatmullRom.Scale(ref, ref.Bounds(), q, q.Bounds(), xdraw.Src, nil)
		z := skalieren(q, g)
		schlimmst := 0
		for y := 3; y < g.Y-3; y++ {
			for x := 3; x < g.X-3; x++ {
				i := z.PixOffset(x, y)
				for c := range 4 {
					schlimmst = max(schlimmst, abs(int(z.Pix[i+c])-int(ref.Pix[i+c])))
				}
			}
		}
		if schlimmst > 2 {
			t.Errorf("%v: Abweichung %d", g, schlimmst)
		}
	}
}
