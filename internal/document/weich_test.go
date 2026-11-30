// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"runtime"
	"slices"
	"testing"
)

// weichBild ist ein Bild w×h mit einem harten Schachbrett aus Schwarz und Weiß in 2er-Feldern, außen grün.
func weichBild(w, h int, innen image.Rectangle) *image.NRGBA {
	b := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.NRGBA{0x20, 0xC0, 0x20, 0xFF}
			if (image.Point{x, y}).In(innen) {
				c = color.NRGBA{A: 0xFF}
				if (x/2+y/2)%2 == 0 {
					c = color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF}
				}
			}
			b.SetNRGBA(x, y, c)
		}
	}
	return b
}

// ADR-0058 Punkt 2: Weichzeichnen glättet nur im Bereich, liest nur Pixel im Bereich und ist ohne Zufall.
func TestWeichzeichnen(t *testing.T) {
	innen := image.Rect(10, 10, 50, 40)
	mk := func() *Dokument {
		d, err := Neu(weichBild(60, 50, innen))
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	d := mk()
	vorher := bytes.Clone(d.Original().Pix)
	if err := d.Schwaerzen(innen, Schwaerzung{Weich: 6}); err != nil {
		t.Fatal(err)
	}
	o := d.Original()
	// Außen unverändert.
	for y := 0; y < 50; y++ {
		for x := 0; x < 60; x++ {
			if (image.Point{x, y}).In(innen) {
				continue
			}
			i := o.PixOffset(x, y)
			if !bytes.Equal(o.Pix[i:i+4], vorher[i:i+4]) {
				t.Fatalf("Pixel (%d,%d) außerhalb geändert", x, y)
			}
		}
	}
	// Innen: das Schachbrett ist weg, alles nahe Grau, kein Grün hineingelaufen (nur Pixel im Bereich gelesen).
	for y := innen.Min.Y; y < innen.Max.Y; y++ {
		for x := innen.Min.X; x < innen.Max.X; x++ {
			c := o.NRGBAAt(x, y)
			if c.R < 0x60 || c.R > 0xA0 || c.R != c.G || c.G != c.B || c.A != 0xFF {
				t.Fatalf("Pixel (%d,%d) = %v, erwartet Grau ohne Grün", x, y, c)
			}
		}
	}
	// Ohne Zufall: ein zweites Dokument ergibt dieselben Pixel, ebenso Rückgängig + Wiederholen.
	e := mk()
	if err := e.Schwaerzen(innen, Schwaerzung{Weich: 6}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(e.Original().Pix, o.Pix) {
		t.Error("Weichzeichnen ist nicht wiederholbar gleich")
	}
	nach := bytes.Clone(o.Pix)
	if err := d.Rueckgaengig(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(d.Original().Pix, vorher) {
		t.Error("Rückgängig holt die alten Pixel nicht zurück")
	}
	if err := d.Wiederholen(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(d.Original().Pix, nach) {
		t.Error("Wiederholen ergibt andere Pixel")
	}
}

// Durchsichtige Pixel schleppen keine Farbe ein (vormultipliziert): Ein roter, deckender Fleck neben durchsichtigem
// Weiß bleibt rot, wo er deckt; ganz durchsichtig bleibt durchsichtig.
func TestWeichzeichnenDurchsichtig(t *testing.T) {
	b := image.NewNRGBA(image.Rect(0, 0, 40, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 40; x++ {
			c := color.NRGBA{0xFF, 0xFF, 0xFF, 0} // durchsichtiges Weiß
			if x < 20 {
				c = color.NRGBA{0xFF, 0, 0, 0xFF}
			}
			b.SetNRGBA(x, y, c)
		}
	}
	d, err := Neu(b)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Schwaerzen(b.Rect, Schwaerzung{Weich: 4}); err != nil {
		t.Fatal(err)
	}
	o := d.Original()
	for x := 0; x < 40; x++ {
		c := o.NRGBAAt(x, 20)
		if c.A > 8 && (c.R < 0xF0 || c.G > 0x10 || c.B > 0x10) {
			t.Errorf("x=%d: %v — Weiß aus durchsichtigen Pixeln eingeschleppt", x, c)
		}
	}
	if c := o.NRGBAAt(39, 20); c.A != 0 {
		t.Errorf("ganz rechts: %v, erwartet durchsichtig", c)
	}
	if c := o.NRGBAAt(0, 20); c != (color.NRGBA{0xFF, 0, 0, 0xFF}) {
		t.Errorf("ganz links: %v, erwartet deckendes Rot", c)
	}
}

// Eine gleichmäßige Fläche bleibt exakt (keine Rundungsdrift), auch mit Halbtransparenz.
func TestWeichzeichnenGleichmaessig(t *testing.T) {
	for _, c := range []color.NRGBA{{0x12, 0x34, 0x56, 0xFF}, {0xFF, 0x80, 0x01, 0x80}, {0, 0, 0, 0xFF}, {0xFF, 0xFF, 0xFF, 0xFF}} {
		b := image.NewNRGBA(image.Rect(0, 0, 30, 20))
		for i := 0; i < len(b.Pix); i += 4 {
			b.Pix[i], b.Pix[i+1], b.Pix[i+2], b.Pix[i+3] = c.R, c.G, c.B, c.A
		}
		d, err := Neu(b)
		if err != nil {
			t.Fatal(err)
		}
		if err := d.Schwaerzen(b.Rect, Schwaerzung{Weich: MaxWeich}); err != nil {
			t.Fatal(err)
		}
		for y := 0; y < 20; y++ {
			for x := 0; x < 30; x++ {
				if g := d.Original().NRGBAAt(x, y); g != c {
					t.Fatalf("%v: Pixel (%d,%d) = %v", c, x, y, g)
				}
			}
		}
	}
}

// Prüfung der Art: Werte außerhalb 0..MaxWeich, Weich mit Block und zu schmale Bereiche werden abgelehnt; ohne Farbe
// ist Weichzeichnen gültig (die Füllfarbe gilt nur beim Schwärzen).
func TestWeichzeichnenPruefung(t *testing.T) {
	d := neu(t, 40, 20)
	for _, f := range []struct {
		r image.Rectangle
		s Schwaerzung
	}{
		{image.Rect(0, 0, 20, 20), Schwaerzung{Weich: -1}},
		{image.Rect(0, 0, 20, 20), Schwaerzung{Weich: MaxWeich + 1}},
		{image.Rect(0, 0, 20, 20), Schwaerzung{Weich: 4, Block: 12}},
		{image.Rect(0, 0, MinBlock-1, 20), Schwaerzung{Weich: 4}},
		{image.Rect(0, 0, 20, MinBlock-1), Schwaerzung{Weich: 4}},
	} {
		if _, err := d.PruefeSchwaerzung(f.r, f.s); err == nil {
			t.Errorf("%v %+v angenommen", f.r, f.s)
		}
		if err := d.Schwaerzen(f.r, f.s); err == nil {
			t.Errorf("Schwaerzen %v %+v angenommen", f.r, f.s)
		}
	}
	if err := d.Schwaerzen(image.Rect(0, 0, MinBlock, MinBlock), Schwaerzung{Weich: MaxWeich}); err != nil {
		t.Errorf("kleinster Bereich: %v", err)
	}
}

// Die drei Kästen nähern den Gauß: Ihre Varianz Σ (b²−1)/12 liegt nahe σ².
func TestKastenBreiten(t *testing.T) {
	for _, s := range []float64{1, 2, 3, 6, 10, 17, 32, MaxWeich} {
		b := KastenBreiten(s)
		var v float64
		for _, w := range b {
			if w < 1 || w%2 == 0 {
				t.Fatalf("σ=%v: Breite %d", s, w)
			}
			v += float64(w*w-1) / 12
		}
		if math.Abs(math.Sqrt(v)-s) > 0.6 {
			t.Errorf("σ=%v: Kästen %v ergeben σ≈%.2f", s, b, math.Sqrt(v))
		}
		// Unter den Mischungen aus k Kästen wl und 3−k Kästen wl+2 (wl die ungerade Breite unter der idealen) trifft die
		// gewählte σ² am besten.
		wl := int(math.Sqrt(4*s*s + 1))
		if wl%2 == 0 {
			wl--
		}
		for k := 0; k <= 3; k++ {
			u := (float64(k)*float64(wl*wl-1) + float64(3-k)*float64((wl+2)*(wl+2)-1)) / 12
			if math.Abs(u-s*s) < math.Abs(v-s*s)-1e-9 {
				t.Errorf("σ=%v: Kästen %v (σ²≈%.2f), %d × %d und %d × %d träfen besser (%.2f)", s, b, v, k, wl, 3-k, wl+2, u)
			}
		}
	}
}

// Ganzflächig auf 4K (ADR-0058 Konsequenzen: einige Zehntelsekunden).
func BenchmarkWeichzeichnen4K(b *testing.B) {
	d, err := Neu(weichBild(3840, 2160, image.Rect(100, 100, 3000, 2000)))
	if err != nil {
		b.Fatal(err)
	}
	r := image.Rect(0, 0, 3840, 2160)
	for b.Loop() {
		d.weichzeichne(r, 64)
	}
}

// Der Kehrwert teilt für alle vorkommenden Breiten und Zähler exakt wie die Ganzzahldivision.
func TestTeilerExakt(t *testing.T) {
	for s := 1; s <= MaxWeich; s++ { // alle vorkommenden Breiten (Kritik #331 K-5)
		for _, b := range KastenBreiten(float64(s)) {
			tl := neuerTeiler(b)
			for n := uint32(0); n <= uint32(b)*0xFFFF; n++ {
				if g, w := tl.gerundet(n), uint16((n+uint32(b/2))/uint32(b)); g != w {
					t.Fatalf("b=%d n=%d: %d statt %d", b, n, g, w)
				}
			}
		}
	}
}

// Mehrere Kerne ergeben dieselben Pixel wie einer.
func TestWeichzeichnenKerneGleich(t *testing.T) {
	innen := image.Rect(3, 5, 197, 151)
	a, err := Neu(weichBild(200, 160, image.Rect(20, 20, 180, 140)))
	if err != nil {
		t.Fatal(err)
	}
	b, err := Neu(weichBild(200, 160, image.Rect(20, 20, 180, 140)))
	if err != nil {
		t.Fatal(err)
	}
	a.weichzeichne(innen, 9)
	alt := runtime.GOMAXPROCS(1)
	b.weichzeichne(innen, 9)
	runtime.GOMAXPROCS(alt)
	if !bytes.Equal(a.Original().Pix, b.Original().Pix) {
		t.Error("mehrere Kerne weichen von einem ab")
	}
}

// referenzWeich rechnet dasselbe wie weichPuffer ohne Kniffe: je Kasten und Achse jeden Wert neu als gerundetes Mittel
// seines Fensters aus einer Kopie (Randwert geklemmt), in Ganzzahlen.
func referenzWeich(buf []uint16, w, h, sigma int) []uint16 {
	cur := append([]uint16(nil), buf...)
	for _, b := range KastenBreiten(float64(sigma)) {
		rad := (b - 1) / 2
		for achse := 0; achse < 2; achse++ {
			alt := append([]uint16(nil), cur...)
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					for k := 0; k < 4; k++ {
						var sum int
						for d := -rad; d <= rad; d++ {
							xx, yy := x, y
							if achse == 0 {
								xx = max(0, min(w-1, x+d))
							} else {
								yy = max(0, min(h-1, y+d))
							}
							sum += int(alt[4*(yy*w+xx)+k])
						}
						cur[4*(y*w+x)+k] = uint16((sum + b/2) / b)
					}
				}
			}
		}
	}
	return cur
}

// weichPuffer ergibt genau die Werte der Referenz: laufende Summen, Ring der überschriebenen Zeilen, Kehrwert und
// Aufteilung auf Kerne ändern nichts — auf Zufallswerten, schmalen und hohen Bereichen, kleinem und großem σ.
func TestWeichPufferWieReferenz(t *testing.T) {
	zufall := rand.New(rand.NewPCG(331, 58))
	for _, f := range []struct{ w, h, sigma int }{{40, 30, 2}, {64, 48, 6}, {9, 70, 5}, {70, 9, 5}, {33, 33, 20}, {200, 40, 3}} {
		buf := make([]uint16, 4*f.w*f.h)
		for i := range buf {
			buf[i] = uint16(zufall.IntN(0x10000))
		}
		for i := 0; i < len(buf); i += 4 { // vormultipliziert: keine Farbe über der Deckung
			for k := 0; k < 3; k++ {
				buf[i+k] = min(buf[i+k], buf[i+3])
			}
		}
		want := referenzWeich(buf, f.w, f.h, f.sigma)
		weichPuffer(buf, f.w, f.h, f.sigma)
		for i := range buf {
			if buf[i] != want[i] {
				t.Fatalf("%dx%d σ %d: Wert %d (Pixel %d) = %d, Referenz %d", f.w, f.h, f.sigma, i, i/4, buf[i], want[i])
			}
		}
	}
}

// Hin und zurück ergibt jedes deckende und halbdurchsichtige Pixel genau wieder; die Deckung wird gerundet, nicht
// abgeschnitten.
func TestVormultipliziertZurueck(t *testing.T) {
	q := make([]uint16, 4)
	p := make([]uint8, 4)
	for a := 1; a < 256; a++ {
		for c := 0; c < 256; c++ {
			vormultipliziert([]uint8{uint8(c), uint8(255 - c), uint8(c / 2), uint8(a)}, q)
			zurueck(q, p)
			if p[3] != uint8(a) || (a == 255 && (p[0] != uint8(c) || p[1] != uint8(255-c) || p[2] != uint8(c/2))) {
				t.Fatalf("a %d c %d: %v", a, c, p)
			}
		}
	}
	// Vormultiplikation rundet: 64 · 257 · 257 / 65535 = 64,502 ergibt 65 (abgeschnitten 64; Kritik #331 K-5).
	vormultipliziert([]uint8{64, 0, 0, 1}, q)
	if q[0] != 65 || q[3] != 257 {
		t.Errorf("vormultipliziert %v, want [65 0 0 257]", q)
	}
	// 33096 = 128,78 · 257: gerundet 129, abgeschnitten 128.
	zurueck([]uint16{0, 0, 0, 33096}, p)
	if p[3] != 129 {
		t.Errorf("Deckung %d, want 129 (gerundet)", p[3])
	}
	zurueck([]uint16{100, 100, 100, 0}, p)
	if p[0] != 0 || p[3] != 0 {
		t.Errorf("ohne Deckung: %v", p)
	}
}

// F-1198 (Kritik #331 K-2): Ein Rahmen über einer Naht mittelt nicht über die Streifenkante — zwei Bilder, die sich nur
// im verborgenen Streifen unterscheiden, ergeben außerhalb des Streifens dieselben Pixel.
func TestWeichzeichnenUeberNahtTrenntStreifen(t *testing.T) {
	for _, zeilen := range []bool{true, false} {
		mk := func(hell bool) *image.NRGBA {
			b := weichBild(300, 300, image.Rect(0, 0, 300, 300))
			if hell {
				for i := 100; i < 200; i++ {
					for j := 0; j < 300; j++ {
						x, y := j, i
						if !zeilen {
							x, y = i, j
						}
						b.SetNRGBA(x, y, color.NRGBA{0xFF, 0, 0xFF, 0xFF})
					}
				}
			}
			d, err := Neu(b)
			if err != nil {
				t.Fatal(err)
			}
			if err := d.SetzeStreifen([]Streifen{{Zeilen: zeilen, Von: 100, Bis: 200}}); err != nil {
				t.Fatal(err)
			}
			if err := d.Schwaerzen(image.Rect(80, 80, 220, 220), Schwaerzung{Weich: 20}); err != nil {
				t.Fatal(err)
			}
			return d.Original()
		}
		a, b, roh := mk(false), mk(true), weichBild(300, 300, image.Rect(0, 0, 300, 300))
		geglaettet := false
		for y := 0; y < 300; y++ {
			for x := 0; x < 300; x++ {
				k := y
				if !zeilen {
					k = x
				}
				if k >= 100 && k < 200 {
					continue
				}
				if a.NRGBAAt(x, y) != b.NRGBAAt(x, y) {
					t.Fatalf("Zeilen %v: Pixel (%d,%d) hängt vom verborgenen Streifen ab", zeilen, x, y)
				}
				geglaettet = geglaettet || a.NRGBAAt(x, y) != roh.NRGBAAt(x, y)
			}
		}
		if !geglaettet {
			t.Errorf("Zeilen %v: sichtbarer Teil über der Naht nicht weichgezeichnet", zeilen)
		}
	}
}

// F-1200 (Kritik #331 K-4): In Bändern ergibt das Weichzeichnen genau dasselbe wie in einem Stück, auch wenn das Band
// kürzer ist als die Reichweite der Kästen.
func TestWeichzeichnenBaenderGleich(t *testing.T) {
	zufall := rand.New(rand.NewPCG(1200, 331))
	b := image.NewNRGBA(image.Rect(0, 0, 90, 230))
	for i := range b.Pix {
		b.Pix[i] = uint8(zufall.IntN(256))
	}
	r := image.Rect(5, 3, 83, 227)
	for _, sigma := range []int{2, 9, 30} {
		var ergebnis [][]byte
		for _, band := range []int{1 << 20, 1, 7, 40} {
			alt := weichBand
			weichBand = band
			d, err := Neu(b)
			if err != nil {
				t.Fatal(err)
			}
			d.weichzeichne(r, sigma)
			weichBand = alt
			ergebnis = append(ergebnis, d.Original().Pix)
		}
		for i := 1; i < len(ergebnis); i++ {
			if !bytes.Equal(ergebnis[0], ergebnis[i]) {
				t.Errorf("σ %d: Band Nr. %d weicht vom ganzen Bereich ab", sigma, i)
			}
		}
	}
}

// F-1209 (Sitzungskritik Q-4): Mit Streifen beider Achsen, mehreren, anliegenden und solchen, deren Kante genau auf dem
// Rand des Bereichs liegt, ist das Ergebnis die Rechnung je Feld zwischen den Kanten — kein Feld hängt vom anderen ab,
// und kein leeres Stück entsteht.
func TestWeichzeichnenStreifenZellen(t *testing.T) {
	zufall := rand.New(rand.NewPCG(5, 6))
	r := image.Rect(20, 20, 120, 120)
	for nr, st := range [][]Streifen{
		{{Zeilen: true, Von: 40, Bis: 60}, {Zeilen: false, Von: 50, Bis: 70}},
		{{Zeilen: true, Von: 0, Bis: 30}, {Zeilen: true, Von: 30, Bis: 45}, {Zeilen: true, Von: 100, Bis: 150}},
		{{Zeilen: false, Von: 10, Bis: 25}, {Zeilen: false, Von: 25, Bis: 26}, {Zeilen: true, Von: 20, Bis: 21}, {Zeilen: true, Von: 119, Bis: 150}},
		{{Zeilen: true, Von: 20, Bis: 120}},
		{{Zeilen: false, Von: 20, Bis: 30}, {Zeilen: false, Von: 110, Bis: 120}, {Zeilen: true, Von: 60, Bis: 61}},
		{{Zeilen: true, Von: 90, Bis: 100}, {Zeilen: false, Von: 80, Bis: 90}, {Zeilen: true, Von: 30, Bis: 40}, {Zeilen: false, Von: 30, Bis: 31}},
	} {
		b := image.NewNRGBA(image.Rect(0, 0, 150, 150))
		for i := range b.Pix {
			b.Pix[i] = uint8(zufall.IntN(256))
		}
		d, err := Neu(b)
		if err != nil {
			t.Fatal(err)
		}
		if err := d.SetzeStreifen(st); err != nil {
			t.Fatal(nr, err)
		}
		if err := d.Schwaerzen(r, Schwaerzung{Weich: 13}); err != nil {
			t.Fatal(err)
		}
		kanten := func(zeilen bool) []int {
			k := []int{20, 120}
			for _, s := range st {
				for _, v := range []int{s.Von, s.Bis} {
					if s.Zeilen == zeilen && v > 20 && v < 120 && !slices.Contains(k, v) {
						k = append(k, v)
					}
				}
			}
			slices.Sort(k)
			return k
		}
		xs, ys := kanten(false), kanten(true)
		soll, err := Neu(b)
		if err != nil {
			t.Fatal(err)
		}
		for i := 1; i < len(ys); i++ {
			for j := 1; j < len(xs); j++ {
				soll.weichzeichneStueck(image.Rect(xs[j-1], ys[i-1], xs[j], ys[i]), 13)
			}
		}
		if !bytes.Equal(d.Original().Pix, soll.Original().Pix) {
			t.Errorf("Fall %d: nicht die Rechnung je Feld (xs %v ys %v)", nr, xs, ys)
		}
	}
}
