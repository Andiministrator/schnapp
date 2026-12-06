// SPDX-License-Identifier: GPL-3.0-or-later

package export

import (
	"errors"
	"image"
	"image/color"
	"io"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/document"
)

// webpMessbild ist ein Bildschirmfoto-ähnliches Bild: Flächen, Kanten, ein Verlauf und Rauschen (wie ein Foto-Ausschnitt).
func webpMessbild(w, h int) *image.NRGBA {
	b := image.NewNRGBA(image.Rect(0, 0, w, h))
	z := uint32(12345)
	for y := range h {
		for x := range w {
			var c color.NRGBA
			switch {
			case y < h/10:
				c = color.NRGBA{0x1F, 0x29, 0x37, 0xFF}
			case x < w/6:
				c = color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF}
			case (x/40+y/40)%7 == 0:
				c = color.NRGBA{0x25, 0x63, 0xEB, 0xFF}
			case x > w*2/3 && y > h/2:
				z = z*1664525 + 1013904223
				c = color.NRGBA{uint8(x), uint8(y), uint8(z >> 24), 0xFF}
			default:
				c = color.NRGBA{0xF4, 0xF5, 0xF7, 0xFF}
			}
			b.SetNRGBA(x, y, c)
		}
	}
	return b
}

// spitze misst den größten belegten Heap während f läuft (Abtastung alle 5 ms) abzüglich des Heaps davor.
func spitze(f func()) uint64 {
	runtime.GC()
	var vor runtime.MemStats
	runtime.ReadMemStats(&vor)
	var max atomic.Uint64
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		var m runtime.MemStats
		for {
			runtime.ReadMemStats(&m)
			if m.HeapInuse > max.Load() {
				max.Store(m.HeapInuse)
			}
			select {
			case <-stop:
				return
			case <-time.After(5 * time.Millisecond):
			}
		}
	}()
	f()
	close(stop)
	wg.Wait()
	if max.Load() < vor.HeapInuse {
		return 0
	}
	return max.Load() - vor.HeapInuse
}

// TestWebPSpeicher misst den Speicherbedarf des Kodierers je Pixel (F-1555, ADR-0068 Nachtrag 3). Von Hand:
//
//	SCHNAPP_MESSUNG=1 go test ./internal/export -run TestWebPSpeicher -v
func TestWebPSpeicher(t *testing.T) {
	if os.Getenv("SCHNAPP_MESSUNG") == "" {
		t.Skip("Messung: SCHNAPP_MESSUNG=1 setzen")
	}
	// Kritik B-7, F-1568, Kritik A-2 zum Abschluss Sprint 15: auch Bilder aus Rauschen (fotoartig) und mit Rauschen im
	// Alphakanal (Teiltransparenz, die verlustfrei neben den Farben kodiert wird), dort genau an der Grenze MaxWebPPixel
	// (4096 × 2048) mit jeder Qualität; die Spitze soll unter rund 1 GiB bleiben.
	for _, f := range []struct {
		g        image.Point
		rauschen int // 0 keins, 1 Farben, 2 Farben und Alpha
		q        []int
	}{
		{image.Pt(2000, 2000), 0, []int{0, 75}},
		{image.Pt(4000, 4000), 0, []int{0, 75}},
		{image.Pt(8000, 8000), 0, []int{0, 75}},
		{image.Pt(2000, 2000), 1, []int{0, 75}},
		{image.Pt(4096, 2048), 1, []int{0, 1, 75, 100}},
		{image.Pt(4096, 2048), 2, []int{0, 1, 75, 100}},
	} {
		g := f.g
		b := webpMessbild(g.X, g.Y)
		if f.rauschen > 0 {
			z := uint32(7)
			for i := range b.Pix {
				z = z*1664525 + 1013904223
				if i%4 != 3 || f.rauschen == 2 {
					b.Pix[i] = uint8(z >> 24)
				}
			}
		}
		px := float64(g.X * g.Y)
		for _, q := range f.q {
			var err error
			t0 := time.Now()
			s := spitze(func() { err = kodiereWebPOhneGrenze(io.Discard, b, q) })
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%d×%d (Rauschen %d) Qualität %d: Spitze %.0f MiB, %.1f Byte je Pixel, %v", g.X, g.Y, f.rauschen, q, float64(s)/(1<<20), float64(s)/px, time.Since(t0))
		}
	}
}

// flaechenBild ist ein einfarbiges Bild beliebiger Größe ohne Pixelspeicher.
type flaechenBild image.Rectangle

func (f flaechenBild) ColorModel() color.Model { return color.NRGBAModel }
func (f flaechenBild) Bounds() image.Rectangle { return image.Rectangle(f) }
func (f flaechenBild) At(int, int) color.Color { return color.NRGBA{0x80, 0x80, 0x80, 0xFF} }

// F-1555, ADR-0068 Nachtrag 5: höchstens MaxWebPPixel mit jeder Qualität — der Export lehnt vor
// dem Kodieren ab, ohne ein Byte zu schreiben.
func TestWebPPixelgrenze(t *testing.T) {
	for _, f := range []struct {
		g    image.Point
		q    int
		soll bool
	}{
		{image.Pt(3840, 2160), 0, true},
		{image.Pt(4096, 2048), 0, true},
		{image.Pt(4096, 2049), 0, false},
		{image.Pt(3840, 2160), 100, true},
		{image.Pt(4096, 2048), 75, true},
		{image.Pt(4097, 2048), 75, false},
		{image.Pt(7680, 4320), 75, false},
		{image.Pt(16383, 512), 75, true},
		{image.Pt(16384, 2), 75, false},
		{image.Pt(2, 16384), 0, false},
	} {
		if got := WebPPasst(f.g, f.q); got != f.soll {
			t.Errorf("WebPPasst(%v, %d) = %v, erwartet %v", f.g, f.q, got, f.soll)
		}
	}
	var b strings.Builder
	err := Kodiere(nil, flaechenBild(image.Rect(0, 0, 4096, 2049)), WEBP, &b, Optionen{})
	if !errors.Is(err, ErrWebPZuGross) || b.Len() != 0 {
		t.Errorf("verlustfrei über der Grenze: %v, %d Bytes", err, b.Len())
	}
	err = Kodiere(nil, flaechenBild(image.Rect(0, 0, 4097, 2048)), WEBP, &b, Optionen{WebPQualitaet: 75})
	if !errors.Is(err, ErrWebPZuGross) || b.Len() != 0 {
		t.Errorf("mit Qualität über der Grenze: %v, %d Bytes", err, b.Len())
	}
}

// F-1561: Kodiere lehnt ein Dokument, dessen Ausgabe über der WebP-Grenze liegt, vor dem Rendern ab (--export,
// --output, MCP und Export mehrerer übergeben kein fertiges Bild).
func TestWebPGrenzeVorDemRendern(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 1500, 1500)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeSkala(document.SkalaProzent(400)); err != nil {
		t.Fatal(err)
	}
	if g := d.AusgabeGroesse(); WebPPasst(g, 0) {
		t.Fatalf("Ausgabe %v passt, der Test prüft nichts", g)
	}
	alt, n := renderBild, 0
	renderBild = func(d *document.Dokument) (*image.NRGBA, error) { n++; return alt(d) }
	t.Cleanup(func() { renderBild = alt })
	var b strings.Builder
	err = Kodiere(d, nil, WEBP, &b, Optionen{})
	if !errors.Is(err, ErrWebPZuGross) || b.Len() != 0 {
		t.Errorf("über der Grenze: %v, %d Bytes", err, b.Len())
	}
	if n != 0 {
		t.Errorf("vor der Ablehnung %d-mal gerendert", n)
	}
}
