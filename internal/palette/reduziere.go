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
				soll[k] = min(255, max(0, int32(c[k])+sechzehntel(jetzt[x+1][k])))
			}
			i := z.genau(rgb{uint8(soll[0]), uint8(soll[1]), uint8(soll[2])})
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

// zuordnung sucht die nächste deckende Farbe einer Palette. Genau, aber schnell (F-1540): je Zelle von 4×4×4
// Farbstufen (2¹⁸ Zellen) werden einmal die Kandidaten bestimmt, die für irgendeine Farbe der Zelle die nächste sein
// können; jede Farbe sucht dann nur unter ihnen. So kostet ein Bild mit lauter verschiedenen Farben nicht mehr die
// lineare Suche über 256 Farben je Pixel, und Dithering trifft Farben, die genau in der Palette stehen (F-1542).
type zuordnung struct {
	alle   []rgb   // Farbe je Platz der Palette
	farben []rgb   // deckende Farben
	index  []uint8 // ihr Platz in der Palette
	durch  uint8   // Platz der durchsichtigen Farbe (sonst der nächsten zu Schwarz)
	kand   [][]uint8
}

func neueZuordnung(pal color.Palette) *zuordnung {
	z := &zuordnung{}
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
	z.kand = make([][]uint8, 1<<18)
	if !hatDurch {
		z.durch = z.genau(rgb{})
	}
	return z
}

// abstand ist das Quadrat des euklidischen Abstands in sRGB.
func abstand(a, b rgb) int32 {
	dr, dg, db := int32(a[0])-int32(b[0]), int32(a[1])-int32(b[1]), int32(a[2])-int32(b[2])
	return dr*dr + dg*dg + db*db
}

// kandidaten liefert die Stellen in z.farben, die für eine Farbe der Zelle k die nächste sein können: alle, deren
// kleinster Abstand zur Zelle nicht größer ist als der kleinste größte Abstand irgendeiner Farbe zur Zelle.
func (z *zuordnung) kandidaten(k int) []uint8 {
	if c := z.kand[k]; c != nil {
		return c
	}
	lo := [3]int32{int32(k>>12) << 2, int32(k>>6&63) << 2, int32(k&63) << 2}
	nah, fern := make([]int32, len(z.farben)), int32(1<<30)
	for i, f := range z.farben {
		var dmin, dmax int32
		for j := range 3 {
			v := int32(f[j])
			switch {
			case v < lo[j]:
				dmin += (lo[j] - v) * (lo[j] - v)
			case v > lo[j]+3:
				dmin += (v - lo[j] - 3) * (v - lo[j] - 3)
			}
			m := max(v-lo[j], lo[j]+3-v)
			dmax += m * m
		}
		nah[i], fern = dmin, min(fern, dmax)
	}
	c := make([]uint8, 0, 4)
	for i := range z.farben {
		if nah[i] <= fern {
			c = append(c, uint8(i))
		}
	}
	z.kand[k] = c
	return c
}

// genau ist der Platz der nächsten deckenden Farbe zu c (bei Gleichstand die frühere in der Palette).
func (z *zuordnung) genau(c rgb) uint8 {
	k := int(c[0]>>2)<<12 | int(c[1]>>2)<<6 | int(c[2]>>2)
	best, bestD := uint8(0), int32(1<<30)
	for _, i := range z.kandidaten(k) {
		if d := abstand(c, z.farben[i]); d < bestD {
			best, bestD = i, d
		}
	}
	return z.index[best]
}

// sechzehntel teilt einen Fehler in 1/16 Stufen durch 16 und rundet symmetrisch (Go schneidet negative Werte zur Null
// hin ab; das machte das Mittel heller, F-1542).
func sechzehntel(v int32) int32 {
	if v < 0 {
		return -((-v + 8) / 16)
	}
	return (v + 8) / 16
}
