// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"image"
	"math"
	"runtime"
	"sync"
)

// Weichzeichnen als dritte Art der Schwärzung (ADR-0058): Gauß, angenähert durch drei Kastenfilter je Achse, in
// vormultiplizierter Deckung mit 16 Bit je Kanal. Gelesen werden nur Pixel im Bereich; am Rand gilt das Randpixel
// weiter. Ohne Zufall: dieselben Eingaben ergeben dieselben Pixel.

// MaxWeich begrenzt Schwaerzung.Weich (σ in Pixeln).
const MaxWeich = 64

// KastenBreiten liefert die ungeraden Breiten dreier Kastenfilter, deren Folge einen Gauß mit σ annähert (die übliche
// Formel: ideale Breite √(12σ²/n + 1), abgerundet auf ungerade wl, die ersten m Kästen wl, die übrigen wl + 2). Auch
// der Schatten des Renderers rechnet damit.
func KastenBreiten(sigma float64) [3]int {
	const n = 3
	ideal := math.Sqrt(12*sigma*sigma/n + 1)
	wl := int(math.Floor(ideal))
	if wl%2 == 0 {
		wl--
	}
	wl = max(1, wl)
	wu := wl + 2
	m := int(math.Round((12*sigma*sigma - n*float64(wl*wl) - 4*n*float64(wl) - 3*n) / (-4*float64(wl) - 4)))
	var b [3]int
	for i := range b {
		if i < m {
			b[i] = wl
		} else {
			b[i] = wu
		}
	}
	return b
}

// weichzeichne überschreibt die Pixel im Bereich r des Originals (r liegt im Bild) mit ihrer weichgezeichneten Fassung.
func (d *Dokument) weichzeichne(r image.Rectangle, sigma int) {
	o := d.original
	w, h := r.Dx(), r.Dy()
	if w <= 0 || h <= 0 || sigma <= 0 {
		return
	}
	buf := make([]uint16, 4*w*h)
	for y := 0; y < h; y++ {
		i := o.PixOffset(r.Min.X, r.Min.Y+y)
		for x := 0; x < w; x++ {
			vormultipliziert(o.Pix[i+4*x:i+4*x+4], buf[4*(y*w+x):4*(y*w+x)+4])
		}
	}
	weichPuffer(buf, w, h, sigma)
	for y := 0; y < h; y++ {
		i := o.PixOffset(r.Min.X, r.Min.Y+y)
		for x := 0; x < w; x++ {
			zurueck(buf[4*(y*w+x):4*(y*w+x)+4], o.Pix[i+4*x:i+4*x+4])
		}
	}
}

// vormultipliziert setzt q (16 Bit, Farbe × Deckung) aus dem NRGBA-Pixel p.
func vormultipliziert(p []uint8, q []uint16) {
	a := uint32(p[3]) * 0x101
	for k := 0; k < 3; k++ {
		q[k] = uint16((uint32(p[k])*0x101*a + 0x7FFF) / 0xFFFF)
	}
	q[3] = uint16(a)
}

// zurueck setzt das NRGBA-Pixel p aus q (vormultipliziert, 16 Bit), gerundet; ohne Deckung durchsichtiges Schwarz.
func zurueck(q []uint16, p []uint8) {
	a := uint32(q[3])
	if a == 0 {
		p[0], p[1], p[2], p[3] = 0, 0, 0, 0
		return
	}
	for k := 0; k < 3; k++ {
		p[k] = uint8(min(255, (uint32(q[k])*255+a/2)/a))
	}
	p[3] = uint8((a*255 + 0x7FFF) / 0xFFFF)
}

// weichPuffer zeichnet buf (w×h Pixel, je vier Kanäle, vormultipliziert) mit σ weich: drei Kästen, je waagerecht und
// senkrecht, Zeilen bzw. Spalten auf bis zu weichKerne Kerne verteilt.
func weichPuffer(buf []uint16, w, h, sigma int) {
	kerne := max(1, min(weichKerne, runtime.GOMAXPROCS(0), h/16, w/16))
	for _, b := range KastenBreiten(float64(sigma)) {
		rad := (b - 1) / 2
		parallel(kerne, func(k int) { // waagerecht: Zeilen aufgeteilt
			tmp := make([]uint16, 4*w)
			for y := k * h / kerne; y < (k+1)*h/kerne; y++ {
				kasten(buf[4*y*w:4*(y+1)*w], w, rad, tmp)
			}
		})
		parallel(kerne, func(k int) { // senkrecht: Spalten aufgeteilt
			kastenSenkrecht(buf, w, h, 4*(k*w/kerne), 4*((k+1)*w/kerne), rad)
		})
	}
}

// weichKerne begrenzt die Kerne des Weichzeichnens (wie die Spaltenstreifen des Renderers, Karte #212).
const weichKerne = 8

// parallel ruft f(0) … f(n−1) nebenläufig und wartet auf alle.
func parallel(n int, f func(int)) {
	if n <= 1 {
		f(0)
		return
	}
	var wg sync.WaitGroup
	for k := range n {
		wg.Go(func() { f(k) })
	}
	wg.Wait()
}

// teiler teilt durch eine feste Breite b < 256 per Multiplikation mit dem Kehrwert: exakt für Zähler unter b·2¹⁶ + b
// (Fehler n/2³² < 1/b). Die Ganzzahldivision je Wert kostete die Hälfte der Laufzeit.
type teiler struct{ inv, halb uint64 }

func neuerTeiler(b int) teiler { return teiler{inv: 1<<32/uint64(b) + 1, halb: uint64(b / 2)} }

// gerundet liefert round(s / b).
func (t teiler) gerundet(s uint32) uint16 { return uint16(((uint64(s) + t.halb) * t.inv) >> 32) }

// kasten glättet eine Zeile von n Pixeln (je vier Kanäle hintereinander in z) mit einem Kasten der Breite 2·rad+1;
// außerhalb gilt das Randpixel. tmp ist ein Puffer mit mindestens 4·n Werten.
func kasten(z []uint16, n, rad int, tmp []uint16) {
	copy(tmp, z[:4*n])
	t := neuerTeiler(2*rad + 1)
	var s0, s1, s2, s3 uint32
	for i := -rad; i <= rad; i++ {
		j := 4 * max(0, min(n-1, i))
		s0, s1, s2, s3 = s0+uint32(tmp[j]), s1+uint32(tmp[j+1]), s2+uint32(tmp[j+2]), s3+uint32(tmp[j+3])
	}
	for i := 0; i < n; i++ {
		o := 4 * i
		z[o], z[o+1], z[o+2], z[o+3] = t.gerundet(s0), t.gerundet(s1), t.gerundet(s2), t.gerundet(s3)
		rein, raus := i+rad+1, i-rad
		if rein >= n {
			rein = n - 1
		}
		if raus < 0 {
			raus = 0
		}
		r, a := 4*rein, 4*raus
		s0 += uint32(tmp[r]) - uint32(tmp[a])
		s1 += uint32(tmp[r+1]) - uint32(tmp[a+1])
		s2 += uint32(tmp[r+2]) - uint32(tmp[a+2])
		s3 += uint32(tmp[r+3]) - uint32(tmp[a+3])
	}
}

// kastenSenkrecht glättet in buf (w×h Pixel, je vier Kanäle) die Werte [von, bis) jeder Zeile senkrecht mit einem
// Kasten der Breite 2·rad+1, Zeile für Zeile mit laufenden Summen (cachefreundlich); außerhalb gilt die Randzeile. Die
// schon überschriebenen Zeilen, die noch abgezogen werden, hält ein Ring aus rad+1 Zeilen.
func kastenSenkrecht(buf []uint16, w, h, von, bis, rad int) {
	zl, n := 4*w, bis-von
	if n <= 0 {
		return
	}
	zeile := func(y int) []uint16 { y = max(0, min(h-1, y)); return buf[y*zl+von : y*zl+bis] }
	summen := make([]uint32, n)
	for y := -rad; y <= rad; y++ {
		for i, v := range zeile(y) {
			summen[i] += uint32(v)
		}
	}
	erste := append([]uint16(nil), zeile(0)...)
	ring := make([]uint16, (rad+1)*n)
	platz := func(y int) []uint16 { k := y % (rad + 1); return ring[k*n : (k+1)*n] }
	t := neuerTeiler(2*rad + 1)
	for y := 0; y < h; y++ {
		z := zeile(y)
		copy(platz(y), z)
		for i := range z {
			z[i] = t.gerundet(summen[i])
		}
		if y == h-1 {
			break
		}
		rein := zeile(y + rad + 1) // noch nicht überschrieben: y+rad+1 > y, oder die Randzeile h-1 > y
		raus := erste
		if y-rad > 0 {
			raus = platz(y - rad)
		}
		for i := range summen {
			summen[i] += uint32(rein[i]) - uint32(raus[i])
		}
	}
}
