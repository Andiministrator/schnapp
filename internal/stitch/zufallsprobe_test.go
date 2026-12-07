// SPDX-License-Identifier: GPL-3.0-or-later

package stitch

// Zufallsprobe (Karte #520): Seiten aus Text, Leerraum und Wiederholmustern, dazu fester und später Kopf, Rollbalken,
// Hover-Zeile unter dem Zeiger und Vermutungen (richtig, daneben, zu groß wie am Seitenende). Der Test hält fest, wie
// viele Fälle je Familie stimmen, und scheitert, wenn eine Regeländerung darunter fällt. Er ersetzt nicht den
// Vergleich alt gegen neu auf denselben Fällen (knowledge/topics/scroll-aufnahme.md), fängt aber Rückschritte ab.
// „Richtig“ ist auch ein anderer Versatz, der genau dasselbe neue Bild ergibt (ununterscheidbar).

import (
	"bytes"
	"image"
	"image/color"
	"math/rand/v2"
	"testing"
)

// probeFall ist ein Paar aus zwei Bildern samt wahrem Versatz, Vermutung und Zeilen unter dem Zeiger.
type probeFall struct {
	familie              string
	h, d, erw            int
	seite                *image.RGBA
	off                  int
	p, n                 *image.RGBA
	zeigerVon, zeigerBis int // ausgeblendete Zeilen (Zeiger in der Mitte)
}

// probeSetze färbt die Zeile y der Seite mit f.
func probeSetze(s *image.RGBA, y int, f func(x int) color.RGBA) {
	for x := 0; x < breite; x++ {
		s.SetRGBA(x, y, f(x))
	}
}

func probeEindeutig(q, x int) color.RGBA {
	v := uint32(q)*2654435761 ^ uint32(x)*40503
	v ^= v >> 15
	v *= 2246822519
	v ^= v >> 13
	return color.RGBA{uint8(v), uint8(v >> 8), uint8(v >> 16), 255}
}

var probeWeiss = color.RGBA{255, 255, 255, 255}

// seite baut eine Seite aus Abschnitten: Text, Leerraum, Wiederholmuster (ganz oder in einigen Bändern).
func probeSeite(r *rand.Rand, hoehe int, fam string) *image.RGBA {
	s := image.NewRGBA(image.Rect(0, 0, breite, hoehe))
	y := 0
	for y < hoehe {
		art := r.IntN(10)
		n := 10 + r.IntN(200)
		switch {
		case fam == "text":
			art = 0
		case fam == "leer" && art < 5:
			art = 5
		}
		switch {
		case art < 5: // Text
			for i := 0; i < n && y < hoehe; i, y = i+1, y+1 {
				q := y
				probeSetze(s, y, func(x int) color.RGBA { return probeEindeutig(q, x) })
			}
		case art < 8: // Leerraum
			for i := 0; i < n && y < hoehe; i, y = i+1, y+1 {
				probeSetze(s, y, func(int) color.RGBA { return probeWeiss })
			}
		default: // Wiederholmuster, in einem Teil der Bänder
			per := 6 + r.IntN(36)
			maske := r.IntN(256) | 1
			if fam == "muster" && r.IntN(2) == 0 {
				maske = 255
			}
			for i := 0; i < n && y < hoehe; i, y = i+1, y+1 {
				q := y
				probeSetze(s, y, func(x int) color.RGBA {
					if maske&(1<<(x*8/breite)) != 0 {
						return probeEindeutig(1<<24+q%per, x)
					}
					return probeEindeutig(q, x)
				})
			}
		}
	}
	return s
}

func probeAusschnitt(s *image.RGBA, off, h int) *image.RGBA {
	b := image.NewRGBA(image.Rect(0, 0, breite, h))
	for y := 0; y < h; y++ {
		copy(b.Pix[y*b.Stride:(y+1)*b.Stride], s.Pix[(off+y)*s.Stride:(off+y)*s.Stride+breite*4])
	}
	return b
}

func mache(r *rand.Rand, fam string) probeFall {
	h := 120 + r.IntN(400)
	sh := 3 * h
	s := probeSeite(r, sh, fam)
	off := r.IntN(h)
	d := 1 + r.IntN(h-30)
	erw := 0
	switch r.IntN(4) {
	case 1:
		erw = d
	case 2:
		erw = max(1, d+r.IntN(d/2+2)-d/4)
	case 3: // Seitenende: weniger gerollt als vermutet
		erw = d + 1 + r.IntN(h)
	}
	if off+d+h > sh {
		d = sh - h - off
	}
	if d < 1 {
		off, d = 0, 1
	}
	f := probeFall{familie: fam, h: h, d: d, erw: erw, seite: s, off: off}
	f.p, f.n = probeAusschnitt(s, off, h), probeAusschnitt(s, off+d, h)
	// Zeiger in der Mitte: ausgeblendete Zeilen wie in cmd/schnapp (±40 logische Pixel, Skala 1).
	m := h / 2
	hb := min(40, h/8)
	f.zeigerVon, f.zeigerBis = max(0, m-hb), min(h, m+hb)
	// Störungen
	if r.IntN(4) == 0 { // fester Kopf in beiden
		k := 5 + r.IntN(40)
		for y := 0; y < k && y < h; y++ {
			probeSetze(f.p, y, func(x int) color.RGBA { return color.RGBA{200, uint8(y * 5), uint8(x), 255} })
			probeSetze(f.n, y, func(x int) color.RGBA { return color.RGBA{200, uint8(y * 5), uint8(x), 255} })
		}
	}
	if r.IntN(6) == 0 { // später Kopf nur im neuen Bild
		k := 5 + r.IntN(30)
		for y := 0; y < k && y < h; y++ {
			probeSetze(f.n, y, func(x int) color.RGBA { return color.RGBA{0, 200, uint8(y), 255} })
		}
	}
	if r.IntN(5) == 0 { // Rollbalken
		for y := 0; y < h; y++ {
			f.p.SetRGBA(breite-1, y, color.RGBA{uint8(y), 1, 0, 255})
			f.n.SetRGBA(breite-1, y, color.RGBA{uint8(y + 9), 1, 0, 255})
		}
	}
	if fam == "hover" || r.IntN(5) == 0 { // Hover-Zeile unter dem Zeiger, beide Bilder
		hv := 10 + r.IntN(30)
		von := m - r.IntN(hv)
		for _, b := range []*image.RGBA{f.p, f.n} {
			for y := max(0, von); y < min(h, von+hv); y++ {
				for x := 0; x < breite; x++ {
					c := b.RGBAAt(x, y)
					c.B ^= 0x80
					b.SetRGBA(x, y, c)
				}
			}
		}
	}
	return f
}

// richtig: gemessener Versatz v ergibt dasselbe neue Bild wie der wahre (ununterscheidbar).
func richtig(f probeFall, v int) bool {
	if v == f.d {
		return true
	}
	if v < 1 || f.off+v+f.h > f.seite.Rect.Dy() {
		return false
	}
	return bytes.Equal(probeAusschnitt(f.seite, f.off+v, f.h).Pix, probeAusschnitt(f.seite, f.off+f.d, f.h).Pix)
}

// mindestRichtig sind die Treffer je Familie bei 2000 Fällen mit Saat 1, Stand Karte #520 (Ausblendung, Bandfehler,
// Leerraum-Regel). Die Fassung davor (ab8ec47d) traf gemischt 322, hover 185, leer 201, muster 309, text 364 — und
// keinen Fall, den die neue verfehlt. Wer eine Regel verbessert, hebt die Werte an.
var mindestRichtig = map[string]int{"gemischt": 345, "hover": 324, "leer": 209, "muster": 340, "text": 388}

func TestZufallsprobe(t *testing.T) {
	if testing.Short() {
		t.Skip("Zufallsprobe dauert einige Sekunden")
	}
	r := rand.New(rand.NewPCG(1, 99))
	fams := []string{"gemischt", "text", "leer", "muster", "hover"}
	richtigJe := map[string]int{}
	for i := 0; i < 2000; i++ {
		fam := fams[i%len(fams)]
		f := mache(r, fam)
		z := Neu(f.p, Grenzen{})
		z.Ausblenden(f.zeigerVon, f.zeigerBis)
		if sch, err := z.Haenge(f.n, f.erw); err == nil && richtig(f, sch.Versatz) {
			richtigJe[fam]++
		}
	}
	for _, fam := range fams {
		t.Logf("%-8s %d richtig von 400", fam, richtigJe[fam])
		if richtigJe[fam] < mindestRichtig[fam] {
			t.Errorf("%s: %d richtig, vorher %d — Rückschritt", fam, richtigJe[fam], mindestRichtig[fam])
		}
	}
}
