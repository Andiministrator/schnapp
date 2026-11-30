// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image"
	"image/color"
	"image/draw"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/saveprogress"
)

// Bildeffekte (ADR-0060): Rahmen außen um die Ansicht, abgerundete Ecken an der Kontur und ein Schlagschatten von Bild
// und Rahmen. Bild wendet sie nach der Ansicht und vor der Ausgabeskala an; der Editor zeigt Rahmen und Schatten über
// Effektrand.

// effektKosten sind die Kosten der Bildeffekte im Kostenmodell (ADR-0060 Punkt 11): die Kontur mal fuellGewicht, mit
// Schatten zusätzlich die ganze Effektfläche wie ein Ebenenschatten.
func effektKosten(d *document.Dokument) float64 {
	e := d.Bildeffekte()
	if e.Leer() {
		return 0
	}
	g := d.Groesse()
	k := document.EffektKontur(g, e)
	kosten := fuellGewicht * float64(k.Dx()) * float64(k.Dy())
	if e.Schatten.Sichtbar() {
		r := document.EffektRahmenVon(g, e)
		kosten += fuellGewicht * schattenGewicht * float64(r.Dx()) * float64(r.Dy())
	}
	return kosten
}

// mitEffekten legt die Effekte e um das Ansichtsbild b (Fläche ab (0, 0)) und liefert das Bild der Effektgröße mit
// Fläche ab (0, 0); ohne Effekte b selbst.
func mitEffekten(b *image.NRGBA, e document.Bildeffekte) *image.NRGBA {
	if e.Leer() {
		return b
	}
	g := b.Rect.Size()
	r := document.EffektRahmenVon(g, e)
	out := gerahmt(b, e)
	if e.Schatten.Sichtbar() {
		out = schattenUnter(out, e.Schatten, r, true)
	}
	out.Rect = out.Rect.Sub(r.Min) // dieselben Pixel, Lage ab (0, 0)
	return out
}

// gerahmt liefert Bild und Rahmen auf der Kontur (Fläche EffektKontur in Ansichtskoordinaten): das Bild an der inneren
// Kontur abgeschnitten, der Rahmen im Band bis zur äußeren (ADR-0060 Punkt 2).
func gerahmt(b *image.NRGBA, e document.Bildeffekte) *image.NRGBA {
	g := b.Rect.Size()
	k := document.EffektKontur(g, e)
	ansicht := image.Rectangle{Max: g}
	aussen, innen := document.EckRadien(g, e)
	out := image.NewNRGBA(k)
	draw.Draw(out, ansicht, b, b.Rect.Min, draw.Src)
	rahmen := e.MitRahmen()
	// Rahmen: das Band außerhalb der Ansicht, an den äußeren Ecken nach der Deckung.
	if rahmen {
		for y := k.Min.Y; y < k.Max.Y; y++ {
			saveprogress.Puls()
			for x := k.Min.X; x < k.Max.X; x++ {
				if (image.Point{x, y}).In(ansicht) {
					x = ansicht.Max.X - 1 // die Zeile im Bild überspringen
					continue
				}
				if co := document.RundDeckung(k, aussen, x, y); co > 0 {
					setze(out, x, y, mische(color.NRGBA{}, 0, e.RahmenFarbe, co))
				}
			}
		}
	}
	// Ecken der inneren Kontur: Bild nach der inneren Deckung, darunter der Rahmen nach dem Rest der äußeren.
	if innen > 0 {
		for _, q := range eckQuadrate(ansicht, innen) {
			for y := q.Min.Y; y < q.Max.Y; y++ {
				for x := q.Min.X; x < q.Max.X; x++ {
					ci := document.RundDeckung(ansicht, innen, x, y)
					rest := 0.0
					if rahmen {
						rest = max(document.RundDeckung(k, aussen, x, y)-ci, 0)
					}
					setze(out, x, y, mische(b.NRGBAAt(b.Rect.Min.X+x, b.Rect.Min.Y+y), ci, e.RahmenFarbe, rest))
				}
			}
		}
	}
	return out
}

// eckQuadrate sind die vier Eckquadrate der Seite rad in r.
func eckQuadrate(r image.Rectangle, rad int) []image.Rectangle {
	return []image.Rectangle{
		image.Rect(r.Min.X, r.Min.Y, r.Min.X+rad, r.Min.Y+rad),
		image.Rect(r.Max.X-rad, r.Min.Y, r.Max.X, r.Min.Y+rad),
		image.Rect(r.Min.X, r.Max.Y-rad, r.Min.X+rad, r.Max.Y),
		image.Rect(r.Max.X-rad, r.Max.Y-rad, r.Max.X, r.Max.Y),
	}
}

// mische setzt zwei getrennte Anteile eines Pixels zusammen: p mit dem Anteil a, c mit dem Anteil w (a + w ≤ 1,
// vormultipliziert addiert, gerundet).
func mische(p color.NRGBA, a float64, c color.NRGBA, w float64) color.NRGBA {
	ap, ac := float64(p.A)/255*a, float64(c.A)/255*w
	ges := ap + ac
	if ges <= 0 {
		return color.NRGBA{}
	}
	kanal := func(x, y uint8) uint8 { return uint8((float64(x)*ap+float64(y)*ac)/ges + 0.5) }
	return color.NRGBA{R: kanal(p.R, c.R), G: kanal(p.G, c.G), B: kanal(p.B, c.B), A: uint8(min(ges, 1)*255 + 0.5)}
}

// setze schreibt c an (x, y), ohne über das Interface color.Color zu gehen.
func setze(b *image.NRGBA, x, y int, c color.NRGBA) {
	i := b.PixOffset(x, y)
	b.Pix[i], b.Pix[i+1], b.Pix[i+2], b.Pix[i+3] = c.R, c.G, c.B, c.A
}

// Effektrand liefert Rahmen und Schatten der Effekte e um eine Ansicht der Größe g, ohne das Bild (für den Editor,
// ADR-0060 Punkt 9): Fläche EffektRahmenVon in Ansichtskoordinaten. Den Schatten wirft die ganze Kontur, als wäre das
// Bild deckend. nil ohne Rahmen und Schatten.
func Effektrand(g image.Point, e document.Bildeffekte) *image.NRGBA {
	if !e.MitRahmen() && !e.Schatten.Sichtbar() {
		return nil
	}
	k := document.EffektKontur(g, e)
	aussen, innen := document.EckRadien(g, e)
	ansicht := image.Rectangle{Max: g}
	voll := image.NewNRGBA(k) // Deckung der Kontur, deckend weiß
	for y := k.Min.Y; y < k.Max.Y; y++ {
		saveprogress.Puls()
		for x := k.Min.X; x < k.Max.X; x++ {
			if co := document.RundDeckung(k, aussen, x, y); co > 0 {
				setze(voll, x, y, color.NRGBA{R: 255, G: 255, B: 255, A: uint8(co*255 + 0.5)})
			}
		}
	}
	r := document.EffektRahmenVon(g, e)
	var out *image.NRGBA
	if e.Schatten.Sichtbar() {
		out = schattenUnter(voll, e.Schatten, r, false)
	} else {
		out = image.NewNRGBA(r)
	}
	if e.MitRahmen() {
		// Rahmen mit dem Anteil w über den Schatten (Over): im Band außerhalb der Ansicht und in den inneren Ecken.
		male := func(x, y int, ci float64) {
			if w := max(document.RundDeckung(k, aussen, x, y)-ci, 0); w > 0 {
				setze(out, x, y, effektUeber(mische(color.NRGBA{}, 0, e.RahmenFarbe, w), out.NRGBAAt(x, y)))
			}
		}
		for y := k.Min.Y; y < k.Max.Y; y++ {
			for x := k.Min.X; x < k.Max.X; x++ {
				if (image.Point{x, y}).In(ansicht) {
					x = ansicht.Max.X - 1
					continue
				}
				male(x, y, 0)
			}
		}
		if innen > 0 {
			for _, q := range eckQuadrate(ansicht, innen) {
				for y := q.Min.Y; y < q.Max.Y; y++ {
					for x := q.Min.X; x < q.Max.X; x++ {
						male(x, y, document.RundDeckung(ansicht, innen, x, y))
					}
				}
			}
		}
	}
	return out
}

// effektUeber legt o über u (Porter-Duff Over, nicht vormultipliziert, gerundet).
func effektUeber(o, u color.NRGBA) color.NRGBA {
	ao, au := float64(o.A)/255, float64(u.A)/255
	a := ao + au*(1-ao)
	if a <= 0 {
		return color.NRGBA{}
	}
	kanal := func(x, y uint8) uint8 { return uint8((float64(x)*ao+float64(y)*au*(1-ao))/a + 0.5) }
	return color.NRGBA{R: kanal(o.R, u.R), G: kanal(o.G, u.G), B: kanal(o.B, u.B), A: uint8(a*255 + 0.5)}
}
