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
// Stauch-Streifen teilen r: Jedes Stück zwischen den Kanten der Streifen wird für sich weichgezeichnet, damit nichts
// aus einem verborgenen Streifen ins Sichtbare läuft und umgekehrt (ADR-0058 Nachtrag 1, F-1198).
func (d *Dokument) weichzeichne(r image.Rectangle, sigma int) { d.weichzeichneIn(r, sigma, nil) }

// weichzeichneIn ist weichzeichne über die Pixel der Maske m (nil: alle; ADR-0063 Nachtrag 4).
func (d *Dokument) weichzeichneIn(r image.Rectangle, sigma int, m *maske) {
	if r.Empty() || sigma <= 0 {
		return
	}
	for _, ys := range streifenTeile(r.Min.Y, r.Max.Y, d.streifen, true) {
		for _, xs := range streifenTeile(r.Min.X, r.Max.X, d.streifen, false) {
			d.weichzeichneStueckIn(image.Rect(xs[0], ys[0], xs[1], ys[1]), sigma, m)
		}
	}
}

// streifenTeile teilt [von, bis) an den Kanten der Streifen der Achse (zeilen) in Abschnitte; sichtbare und verborgene
// Abschnitte wechseln sich ab.
func streifenTeile(von, bis int, st []Streifen, zeilen bool) [][2]int {
	kanten := []int{von}
	for _, s := range st {
		if s.Zeilen != zeilen {
			continue
		}
		for _, k := range []int{s.Von, s.Bis} {
			if k > kanten[len(kanten)-1] && k < bis {
				kanten = append(kanten, k)
			}
		}
	}
	kanten = append(kanten, bis)
	res := make([][2]int, 0, len(kanten)-1)
	for i := 1; i < len(kanten); i++ {
		res = append(res, [2]int{kanten[i-1], kanten[i]})
	}
	return res
}

// weichBandBytes begrenzt den Zwischenspeicher eines Bands ohne Rand (8 Bytes je Pixel): So viele Zeilen gibt
// weichzeichneStueck zugleich aus; dazu kommen oben und unten je die Reichweite der drei Kästen (bei σ 64: 190 Zeilen)
// und die Kopie der Randzeilen (F-1200, F-1208). Gemessen: 3840 breit 2184 Zeilen je Band (4K in einem Band, rund
// 75 MiB samt Rand); 32767 breit 256 Zeilen, rund 158 MiB samt Rand und 47 MiB Kopie, Spitze rund 220 MiB.
const weichBandBytes = 64 << 20

// weichBand setzt die Bandhöhe fest (Tests); 0 rechnet sie aus weichBandBytes.
var weichBand = 0

// weichzeichneStueck zeichnet den Bereich r des Originals weich, in Bändern aus weichBand Zeilen. Jedes Band liest
// oben und unten die Reichweite der Kästen (Summe ihrer Radien) mit: Weiter reicht keine Zeile, also ist das Ergebnis
// genau das des ganzen Bereichs. Die Zeilen über dem Band, die das vorige Band schon überschrieben hat, kommen aus
// einer Kopie (vorher).
func (d *Dokument) weichzeichneStueck(r image.Rectangle, sigma int) {
	d.weichzeichneStueckIn(r, sigma, nil)
}

// weichzeichneStueckIn ist weichzeichneStueck über die Pixel der Maske m (nil: alle). Mit Maske ist es eine
// normierte Faltung (ADR-0063 Nachtrag 4): Gefaltet werden die Pixel der Form (außen 0) und daneben ihr Gewicht (1 in
// der Form); jedes Pixel der Form bekommt Summe durch Gewicht. So wirkt nichts von außen hinein, und überschrieben
// werden nur Pixel der Form — nichts von innen läuft hinaus. Rundet das Gewicht eines Pixels auf 0 (winzige Inseln bei
// großem σ), bekommt es das Mittel der Form in diesem Stück.
func (d *Dokument) weichzeichneStueckIn(r image.Rectangle, sigma int, m *maske) {
	if r.Empty() { // Gürtel: streifenTeile liefert keine leeren Stücke (F-1209)
		return
	}
	var ersatz [4]uint16 // Mittel der Form in r, vormultipliziert (nur mit Maske)
	if m != nil {
		var sum [4]uint64
		n := uint64(0)
		var q [4]uint16
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				if m.drin(x, y) {
					i := d.original.PixOffset(x, y)
					vormultipliziert(d.original.Pix[i:i+4], q[:])
					for k := range q {
						sum[k] += uint64(q[k])
					}
					n++
				}
			}
		}
		if n == 0 {
			return // kein Pixel der Form in diesem Stück
		}
		for k := range ersatz {
			ersatz[k] = uint16((sum[k] + n/2) / n)
		}
	}
	o := d.original
	w := r.Dx()
	reich := 0
	for _, b := range KastenBreiten(float64(sigma)) {
		reich += (b - 1) / 2
	}
	var vorher []uint16 // vormultipliziert: Zeilen [y0-len/4w, y0) des Originals vor dem Überschreiben
	band := weichBand
	if band <= 0 {
		band = max(1, weichBandBytes/(8*w))
	}
	for y0 := r.Min.Y; y0 < r.Max.Y; y0 += band {
		y1 := min(r.Max.Y, y0+band)
		a, b := max(r.Min.Y, y0-reich), min(r.Max.Y, y1+reich)
		h := b - a
		buf := make([]uint16, 4*w*h)
		alt := (y0 - a) // Zeilen aus vorher
		copy(buf, vorher[len(vorher)-4*w*alt:])
		for y := y0; y < b; y++ {
			i := o.PixOffset(r.Min.X, y)
			for x := 0; x < w; x++ {
				j := 4 * ((y-a)*w + x)
				if !m.drin(r.Min.X+x, y) {
					continue // außerhalb der Form: 0, wirkt nicht hinein (buf ist frisch, also schon 0)
				}
				vormultipliziert(o.Pix[i+4*x:i+4*x+4], buf[j:j+4])
			}
		}
		// Ursprüngliche Zeilen [y1-reich, y1) für das nächste Band sichern, bevor sie überschrieben werden.
		s := max(a, y1-reich)
		vorher = append(vorher[:0], buf[4*w*(s-a):4*w*(y1-a)]...)
		var gew []uint16 // Gewicht der Form (Kanal 3), wie buf gefaltet; die Maske ändert sich nicht, kein Merken nötig
		if m != nil {
			gew = make([]uint16, 4*w*h)
			for y := a; y < b; y++ {
				for x := 0; x < w; x++ {
					if m.drin(r.Min.X+x, y) {
						gew[4*((y-a)*w+x)+3] = 0xFFFF
					}
				}
			}
			weichPuffer(gew, w, h, sigma)
		}
		weichPuffer(buf, w, h, sigma)
		for y := y0; y < y1; y++ {
			i := o.PixOffset(r.Min.X, y)
			for x := 0; x < w; x++ {
				j := 4 * ((y-a)*w + x)
				if m != nil {
					if !m.drin(r.Min.X+x, y) {
						continue // nur Pixel der Form werden überschrieben
					}
					normiert(buf[j:j+4], gew[j+3], ersatz)
				}
				zurueck(buf[j:j+4], o.Pix[i+4*x:i+4*x+4])
			}
		}
	}
}

// normiert teilt die gefaltete Summe q durch das gefaltete Gewicht g (0xFFFF = volles Gewicht): q · 0xFFFF / g,
// gerundet, höchstens 0xFFFF. Ohne Gewicht gilt ersatz (das Mittel der Form).
func normiert(q []uint16, g uint16, ersatz [4]uint16) {
	if g == 0 {
		copy(q, ersatz[:])
		return
	}
	for k := range 4 {
		q[k] = uint16(min(0xFFFF, (uint32(q[k])*0xFFFF+uint32(g)/2)/uint32(g)))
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
