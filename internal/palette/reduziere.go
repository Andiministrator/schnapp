// SPDX-License-Identifier: GPL-3.0-or-later

package palette

import (
	"image"
	"image/color"
)

// Reduziere ordnet jedes Pixel von b einer Farbe von pal zu (ADR-0067 Punkt 2): Pixel unter 50 % Deckung an die
// durchsichtige Farbe (gibt es keine, an die nächste), die übrigen an die nächste deckende Farbe. Mit dithering
// verteilt Floyd–Steinberg den Fehler auf die Nachbarn (nur zwischen deckenden Pixeln). puls wird je Zeile gerufen
// (Fortschritt des Speicherns) oder ist nil.
func Reduziere(b image.Image, pal color.Palette, dithering bool, puls func()) *image.Paletted {
	r := b.Bounds()
	out := image.NewPaletted(image.Rect(0, 0, r.Dx(), r.Dy()), pal)
	z := neueZuordnung(pal)
	if !dithering {
		for y := range r.Dy() {
			zeile := out.Pix[y*out.Stride : y*out.Stride+r.Dx()]
			for x := range r.Dx() {
				c, ok := pixel(b, r.Min.X+x, r.Min.Y+y)
				if !ok {
					zeile[x] = z.durch
					continue
				}
				zeile[x] = z.genau(c)
			}
			if puls != nil {
				puls()
			}
		}
		return out
	}
	// Floyd–Steinberg mit Fehlern in 1/16 Stufen, zwei Zeilen Puffer.
	w := r.Dx()
	jetzt, naechst := make([][3]int32, w+2), make([][3]int32, w+2)
	for y := range r.Dy() {
		clear(naechst)
		zeile := out.Pix[y*out.Stride : y*out.Stride+w]
		for x := range w {
			c, ok := pixel(b, r.Min.X+x, r.Min.Y+y)
			if !ok {
				zeile[x] = z.durch
				continue
			}
			var soll [3]int32
			for k := range 3 {
				soll[k] = min(255, max(0, int32(c[k])+(jetzt[x+1][k]+8)/16))
			}
			i := z.genaehert(rgb{uint8(soll[0]), uint8(soll[1]), uint8(soll[2])})
			zeile[x] = i
			p := z.alle[i]
			fehler := [3]int32{soll[0] - int32(p[0]), soll[1] - int32(p[1]), soll[2] - int32(p[2])}
			for k := range 3 {
				jetzt[x+2][k] += fehler[k] * 7
				naechst[x][k] += fehler[k] * 3
				naechst[x+1][k] += fehler[k] * 5
				naechst[x+2][k] += fehler[k] * 1
			}
		}
		jetzt, naechst = naechst, jetzt
		if puls != nil {
			puls()
		}
	}
	return out
}

// zuordnung sucht die nächste deckende Farbe einer Palette und merkt sich die Antworten.
type zuordnung struct {
	alle    []rgb   // Farbe je Platz der Palette
	farben  []rgb   // deckende Farben
	index   []uint8 // ihr Platz in der Palette
	durch   uint8   // Platz der durchsichtigen Farbe (sonst der nächsten zu Schwarz)
	merk    map[rgb]uint8
	tabelle []int16 // 6 Bit je Kanal, -1: noch nicht gerechnet
}

func neueZuordnung(pal color.Palette) *zuordnung {
	z := &zuordnung{merk: map[rgb]uint8{}}
	hatDurch := false
	for i, c := range pal {
		n := color.NRGBAModel.Convert(c).(color.NRGBA)
		z.alle = append(z.alle, rgb{n.R, n.G, n.B})
		if n.A == 0 {
			if !hatDurch {
				z.durch, hatDurch = uint8(i), true
			}
			continue
		}
		z.farben = append(z.farben, rgb{n.R, n.G, n.B})
		z.index = append(z.index, uint8(i))
	}
	if len(z.farben) == 0 { // nur durchsichtig: alles dorthin
		z.farben, z.index = []rgb{{}}, []uint8{z.durch}
	}
	if !hatDurch {
		z.durch = z.naechste(rgb{})
	}
	return z
}

// naechste rechnet die nächste deckende Farbe (euklidisch in sRGB; bei Gleichstand die frühere).
func (z *zuordnung) naechste(c rgb) uint8 {
	best, bestD := 0, int32(1<<30)
	for i, f := range z.farben {
		dr, dg, db := int32(c[0])-int32(f[0]), int32(c[1])-int32(f[1]), int32(c[2])-int32(f[2])
		if d := dr*dr + dg*dg + db*db; d < bestD {
			best, bestD = i, d
		}
	}
	return z.index[best]
}

// genau ist naechste mit Merker je vorkommender Farbe (ohne Dithering; Bildschirmfotos haben wenige Farben). Wächst der
// Merker über 1<<20 Einträge, fängt er neu an.
func (z *zuordnung) genau(c rgb) uint8 {
	if i, ok := z.merk[c]; ok {
		return i
	}
	if len(z.merk) >= 1<<20 {
		clear(z.merk)
	}
	i := z.naechste(c)
	z.merk[c] = i
	return i
}

// genaehert ist naechste über eine Tabelle mit 6 Bit je Kanal (mit Dithering entstehen fast beliebige Farben).
func (z *zuordnung) genaehert(c rgb) uint8 {
	if z.tabelle == nil {
		z.tabelle = make([]int16, 1<<18)
		for i := range z.tabelle {
			z.tabelle[i] = -1
		}
	}
	k := int(c[0]>>2)<<12 | int(c[1]>>2)<<6 | int(c[2]>>2)
	if v := z.tabelle[k]; v >= 0 {
		return uint8(v)
	}
	mitte := rgb{c[0]&^3 | 2, c[1]&^3 | 2, c[2]&^3 | 2}
	i := z.naechste(mitte)
	z.tabelle[k] = int16(i)
	return i
}
