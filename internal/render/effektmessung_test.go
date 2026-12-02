// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image"
	"image/color"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Speicher und Zeit der Bildeffekte (F-1240, F-1241, ADR-0060 Nachtrag 3); aus den Messtests der Kritik 88ed9135.

// groessteEffekte sind Rahmen, Ecken und Schatten an ihren Grenzen.
var groessteEffekte = document.Bildeffekte{Rahmen: document.MaxRahmen, RahmenFarbe: color.NRGBA{R: 1, G: 2, B: 3, A: 255},
	Ecken: document.MaxEcken, Schatten: document.Schatten{An: true, Winkel: 135, Laenge: document.MaxSchattenLaenge,
		Weich: document.MaxSchattenWeich, Farbe: color.NRGBA{A: 255}}}

func deckendesBild(w, h int) *image.NRGBA {
	b := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 3; i < len(b.Pix); i += 4 {
		b.Pix[i] = 255
	}
	return b
}

// F-1241: mitEffekten legt neben dem Ergebnis nur die Zwischenspeicher der Kacheln an (vorher Kontur, Maske und
// Ergebnis, drei Vollbilder). Gemessen an allem, was der Aufruf anlegt, auf einem Kern.
func TestMitEffektenSpeicher(t *testing.T) {
	k := kachelKerne
	t.Cleanup(func() { kachelKerne = k })
	kachelKerne = 1
	e := document.Bildeffekte{Rahmen: 20, RahmenFarbe: color.NRGBA{R: 9, A: 255}, Ecken: 60,
		Schatten: document.Schatten{An: true, Winkel: 135, Laenge: 30, Weich: 60, Farbe: color.NRGBA{A: 128}}}
	// Deckend (Schatten nur im Ring) und durchsichtig (Schatten über die ganze Fläche, in Kacheln).
	for _, b := range []*image.NRGBA{deckendesBild(3000, 2000), image.NewNRGBA(image.Rect(0, 0, 3000, 2000))} {
		var vor, nach runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&vor)
		out := mitEffekten(b, e)
		runtime.ReadMemStats(&nach)
		ergebnis := uint64(len(out.Pix))
		extra := nach.TotalAlloc - vor.TotalAlloc - ergebnis
		t.Logf("Ergebnis %d MiB, dazu angelegt %d MiB", ergebnis>>20, extra>>20)
		if grenze := uint64(kachelSpeicher) * 3; extra > grenze {
			t.Errorf("neben dem Ergebnis %d MiB angelegt, Grenze %d MiB", extra>>20, grenze>>20)
		}
	}
}

// Messung von Hand (SCHNAPP_MESSUNG=1, ohne -race): Vorschau und Rendern bei üblichen Größen und bei der größten
// Ansicht mit den größten Effekten; Sollwerte aus F-1240 (8K-Vorschau unter 50 ms bzw. im Hintergrund) und F-1241
// (HeapSys unter dem Doppelten des Laufs ohne Effekte).
func TestEffektMessung(t *testing.T) {
	if os.Getenv("SCHNAPP_MESSUNG") == "" {
		t.Skip("Messung: SCHNAPP_MESSUNG=1 setzen")
	}
	for _, g := range []image.Point{{1920, 1080}, {3840, 2160}, {7680, 4320}} {
		f := document.KantenFaktor(g)
		e := document.Bildeffekte{Rahmen: 4 * f, RahmenFarbe: document.StandardRahmenFarbe, Ecken: 12 * f,
			Schatten: document.StandardBildschatten(float64(f))}
		t0 := time.Now()
		r := Effektrand(g, e)
		t.Logf("Effektrand %v: %v (%d MiB)", g, time.Since(t0), len(r.Pix)>>20)
		b := deckendesBild(g.X, g.Y)
		t0 = time.Now()
		_ = mitEffekten(b, e)
		t.Logf("mitEffekten %v deckend: %v", g, time.Since(t0))
		b.Pix[3] = 0 // ein durchsichtiges Pixel (F-1254)
		t0 = time.Now()
		_ = mitEffekten(b, e)
		t.Logf("mitEffekten %v ein Pixel durchsichtig: %v", g, time.Since(t0))
	}
	// Enden der Regler der Leiste (ADR-0060 Nachtrag 7 Punkt 2): so viel rechnet die Vorschau je Bild, solange die Fläche
	// unter effektSofort (4 Mi Pixel) bleibt.
	for _, g := range []image.Point{{1000, 1000}, {1920, 1080}, {2400, 1600}} {
		f := float64(document.KantenFaktor(g))
		e := document.Bildeffekte{Rahmen: int(40 * f), RahmenFarbe: document.StandardRahmenFarbe, Ecken: int(80 * f),
			Schatten: document.Schatten{An: true, Winkel: 135, Laenge: 40 * f, Weich: 20 * f, Farbe: document.StandardBildschatten(1).Farbe}}
		t0 := time.Now()
		r := Effektrand(g, e)
		t.Logf("Effektrand %v Regler-Ende: %v (%d Mi Pixel)", g, time.Since(t0), r.Rect.Dx()*r.Rect.Dy()>>20)
	}
	heap := func() uint64 {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return m.HeapSys >> 20
	}
	g := image.Pt(16384, 16384)
	// Deckend (der Normalfall eines Bildschirmfotos); ganz durchsichtig rechnet den Schatten über die ganze Fläche.
	d, err := document.Neu(deckendesBild(g.X, g.Y))
	if err != nil {
		t.Fatal(err)
	}
	t0 := time.Now()
	if _, err := Bild(d); err != nil {
		t.Fatal(err)
	}
	runtime.GC()
	t.Logf("%v ohne Effekte: %v, HeapSys %d MiB", g, time.Since(t0), heap())
	if err := d.SetzeBildeffekte(groessteEffekte); err != nil {
		t.Fatal(err)
	}
	t0 = time.Now()
	if _, err := Bild(d); err != nil {
		t.Fatal(err)
	}
	t.Logf("%v mit den größten Effekten: %v, HeapSys %d MiB, Pruefe %v", g, time.Since(t0), heap(), Pruefe(d))
	t0 = time.Now()
	r := Effektrand(g, groessteEffekte)
	t.Logf("%v Effektrand: %v, %d MiB", g, time.Since(t0), len(r.Pix)>>20)
}
