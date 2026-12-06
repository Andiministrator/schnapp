// SPDX-License-Identifier: GPL-3.0-or-later

// Package palette reduziert ein Bild auf höchstens 256 Farben (ADR-0067): Palette per Median-Cut, festgehaltene und
// gestrichene Farben, Zuordnung mit oder ohne Floyd–Steinberg. Ohne Gio und ohne Fremdpaket; für den GIF-Export und
// später PNG mit Palette.
package palette

import (
	"image"
	"image/color"
	"slices"
)

// Grenzen der Zahl der Farben (ADR-0067 Punkt 3).
const (
	MinFarben    = 2
	MaxFarben    = 256
	MaxListe     = 32      // höchstens so viele festgehaltene bzw. gestrichene Farben
	maxProben    = 1 << 20 // Median-Cut über höchstens so viele Pixel (festes Raster)
	streichNaehe = 6       // gestrichen heißt: jede Farbe, die bis auf so viele Stufen je Kanal gleicht
)

// Wahl ist, was die Palette bestimmt.
type Wahl struct {
	Farben    int           // 2 bis 256 (außerhalb: begrenzt)
	Fest      []color.NRGBA // stehen immer in der Palette (deckend; Alpha wird übergangen)
	Weg       []color.NRGBA // fallen aus dem Median-Cut
	Dithering bool
}

// Durchsichtig ist die durchsichtige Farbe der Palette.
var Durchsichtig = color.NRGBA{}

// deckend meldet, ob ein Pixel mit Deckung a (16 Bit) als deckend gilt: ab 50 %.
func deckend(a uint32) bool { return a >= 0x8000 }

// rgb ist eine deckende Farbe mit 8 Bit je Kanal.
type rgb [3]uint8

func (c rgb) nrgba() color.NRGBA { return color.NRGBA{R: c[0], G: c[1], B: c[2], A: 255} }

func vonNRGBA(c color.NRGBA) rgb { return rgb{c.R, c.G, c.B} }

// pixel liest die Farbe an x, y ungemischt (nicht vormultipliziert) und ob sie deckend ist.
func pixel(b image.Image, x, y int) (rgb, bool) {
	if n, ok := b.(*image.NRGBA); ok {
		i := n.PixOffset(x, y)
		p := n.Pix[i : i+4 : i+4]
		return rgb{p[0], p[1], p[2]}, p[3] >= 128
	}
	c := color.NRGBAModel.Convert(b.At(x, y)).(color.NRGBA)
	return rgb{c.R, c.G, c.B}, deckend(uint32(c.A) * 0x101)
}

// Berechne liefert die Palette für b nach w: zuerst die durchsichtige Farbe (wenn b durchsichtige Pixel hat), dann
// die festgehaltenen, dann der Median-Cut ohne die gestrichenen. Höchstens w.Farben Einträge, mindestens einer.
func Berechne(b image.Image, w Wahl) color.Palette {
	n := min(MaxFarben, max(MinFarben, w.Farben))
	r := b.Bounds()
	schritt := 1
	for (r.Dx()/schritt)*(r.Dy()/schritt) > maxProben {
		schritt++
	}
	var proben []rgb
	durch := false
	for y := r.Min.Y; y < r.Max.Y; y++ {
		probeZeile := (y-r.Min.Y)%schritt == 0
		for x := r.Min.X; x < r.Max.X; x++ {
			c, ok := pixel(b, x, y)
			if !ok {
				durch = true
				continue
			}
			if probeZeile && (x-r.Min.X)%schritt == 0 {
				proben = append(proben, c)
			}
		}
	}
	var pal color.Palette
	if durch {
		pal = append(pal, Durchsichtig)
	}
	fest := map[rgb]bool{}
	for _, f := range w.Fest {
		c := vonNRGBA(f)
		if !fest[c] && len(pal) < n && len(fest) < MaxListe {
			fest[c] = true
			pal = append(pal, c.nrgba())
		}
	}
	rest := n - len(pal)
	if rest <= 0 || len(proben) == 0 {
		if len(pal) == 0 {
			pal = append(pal, color.NRGBA{A: 255})
		}
		return pal
	}
	for _, c := range medianCut(proben, rest) {
		if fest[c] || gestrichen(c, w.Weg) {
			continue
		}
		pal = append(pal, c.nrgba())
	}
	if !hatDeckende(pal) { // alles gestrichen: eine deckende Farbe muss bleiben, sonst würde alles durchsichtig (F-1542)
		pal = append(pal, color.NRGBA{A: 255})
	}
	return pal
}

// gestrichen meldet, ob c einer gestrichenen Farbe bis auf streichNaehe je Kanal gleicht.
func gestrichen(c rgb, weg []color.NRGBA) bool {
	for i, w := range weg {
		if i >= MaxListe {
			break
		}
		if abst(c[0], w.R) <= streichNaehe && abst(c[1], w.G) <= streichNaehe && abst(c[2], w.B) <= streichNaehe {
			return true
		}
	}
	return false
}

func abst(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

// kasten ist ein Teil der Proben im Median-Cut.
type kasten struct{ p []rgb }

// spanne liefert den Kanal mit der größten Spannweite und diese.
func (k kasten) spanne() (kanal int, weite int) {
	lo, hi := [3]uint8{255, 255, 255}, [3]uint8{}
	for _, c := range k.p {
		for i := range 3 {
			lo[i], hi[i] = min(lo[i], c[i]), max(hi[i], c[i])
		}
	}
	for i := range 3 {
		if w := int(hi[i]) - int(lo[i]); w > weite {
			kanal, weite = i, w
		}
	}
	return kanal, weite
}

// mittel ist die gerundete mittlere Farbe des Kastens.
func (k kasten) mittel() rgb {
	var s [3]int
	for _, c := range k.p {
		for i := range 3 {
			s[i] += int(c[i])
		}
	}
	n := len(k.p)
	return rgb{uint8((s[0] + n/2) / n), uint8((s[1] + n/2) / n), uint8((s[2] + n/2) / n)}
}

// medianCut teilt die Proben in höchstens n Kästen und liefert deren mittlere Farben, ohne doppelte. Gibt es nicht
// mehr verschiedene Farben als n, sind es genau diese.
func medianCut(proben []rgb, n int) []rgb {
	verschieden := map[rgb]bool{}
	for _, c := range proben {
		verschieden[c] = true
		if len(verschieden) > n {
			break
		}
	}
	if len(verschieden) <= n {
		out := make([]rgb, 0, len(verschieden))
		for c := range verschieden {
			out = append(out, c)
		}
		slices.SortFunc(out, vergleiche)
		return out
	}
	kaesten := []kasten{{p: proben}}
	for len(kaesten) < n {
		best, bestWeite, bestKanal := -1, 0, 0
		for i, k := range kaesten {
			if len(k.p) < 2 {
				continue
			}
			kanal, w := k.spanne()
			// Gewicht: Spannweite mal Zahl der Pixel, die Zahl bei 2¹⁶ gekappt: Über dieser Größe entscheidet nur noch die
			// Spannweite (große Kästen sind dann gleich wichtig, F-1546).
			if g := w * min(len(k.p), 1<<16); w > 0 && g > bestWeite {
				best, bestWeite, bestKanal = i, g, kanal
			}
		}
		if best < 0 {
			break
		}
		k := kaesten[best]
		slices.SortFunc(k.p, func(a, b rgb) int {
			if a[bestKanal] != b[bestKanal] {
				return int(a[bestKanal]) - int(b[bestKanal])
			}
			return vergleiche(a, b)
		})
		m := len(k.p) / 2
		// Nicht mitten in gleichen Werten teilen: den Schnitt an die nächste Grenze des Kanals schieben.
		for m < len(k.p) && m > 0 && k.p[m][bestKanal] == k.p[m-1][bestKanal] {
			m++
		}
		if m >= len(k.p) {
			m = len(k.p) / 2
			for m > 0 && k.p[m][bestKanal] == k.p[m-1][bestKanal] {
				m--
			}
		}
		if m == 0 {
			break // ein Kanal ohne Spannweite kommt hier nicht an; zur Sicherheit
		}
		kaesten[best] = kasten{p: k.p[:m]}
		kaesten = append(kaesten, kasten{p: k.p[m:]})
	}
	seen := map[rgb]bool{}
	out := make([]rgb, 0, len(kaesten))
	for _, k := range kaesten {
		c := k.mittel()
		if !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	slices.SortFunc(out, vergleiche)
	return out
}

func vergleiche(a, b rgb) int {
	for i := range 3 {
		if a[i] != b[i] {
			return int(a[i]) - int(b[i])
		}
	}
	return 0
}

// hatDeckende meldet, ob die Palette eine deckende Farbe hat.
func hatDeckende(p color.Palette) bool {
	for _, c := range p {
		if _, _, _, a := c.RGBA(); a != 0 {
			return true
		}
	}
	return false
}
