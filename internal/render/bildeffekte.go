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
func effektKosten(d *document.Dokument) float64 { return effektKostenVon(d.Groesse(), d.Bildeffekte()) }

// effektKostenVon sind die Kosten der Effekte e um eine Ansicht der Größe g.
func effektKostenVon(g image.Point, e document.Bildeffekte) float64 {
	if e.Leer() {
		return 0
	}
	k := document.EffektKontur(g, e)
	kosten := fuellGewicht * float64(k.Dx()) * float64(k.Dy())
	if e.Schatten.Sichtbar() {
		r := document.EffektRahmenVon(g, e)
		kosten += fuellGewicht * schattenGewicht * float64(r.Dx()) * float64(r.Dy())
	}
	return kosten
}

// EffektePassen meldet, ob die Effekte e um eine Ansicht der Größe g mit der Ausgabeskala skala allein im
// Budget bleiben: Kosten der Effekte und des Skalierens, nur gerechnet, ohne Trockenlauf (ADR-0060 Nachtrag 7 Punkt 5).
// Die Leiste nimmt größere Effekte nicht an; was erst mit den Objekten darüber kommt, meldet Pruefe.
func EffektePassen(g image.Point, skala document.Skala, e document.Bildeffekte) bool {
	return effektKostenMitSkala(g, skala, e) <= grenzen.gesamt
}

// EffekteAnnehmbar entscheidet über den Wechsel der Bildeffekte von alt zu neu (Sitzung.EffektePassen): angenommen,
// wenn neu passt oder nicht teurer ist als alt — über dem Budget (größere Skala, --ignore-limit) lässt sich verkleinern
// (ADR-0060 Nachtrag 8 Punkt 2, Kritik K-2).
//
// Ändern sich nur Farben oder die Richtung des Schlagschattens, gilt der Wechsel immer: Die Kosten hängen über den
// Rahmen des Schattens schwach von der Richtung ab (am kleinsten bei 45°, 135° …), über dem Budget ließe sich der
// Schatten sonst nicht drehen (ADR-0060 Nachtrag 9 Punkt 1).
func EffekteAnnehmbar(g image.Point, skala document.Skala, alt, neu document.Bildeffekte) bool {
	if nurRichtungOderFarbe(alt, neu) {
		return true
	}
	k := effektKostenMitSkala(g, skala, neu)
	return k <= grenzen.gesamt || k <= effektKostenMitSkala(g, skala, alt)
}

// nurRichtungOderFarbe meldet, ob sich neu von alt höchstens in Rahmenfarbe, Schattenfarbe und Richtung des
// Schattens unterscheidet.
func nurRichtungOderFarbe(alt, neu document.Bildeffekte) bool {
	neu.RahmenFarbe, neu.Schatten.Farbe, neu.Schatten.Winkel = alt.RahmenFarbe, alt.Schatten.Farbe, alt.Schatten.Winkel
	return neu == alt // ein ein- oder ausgeschalteter Schatten unterscheidet sich weiter in An
}

// effektKostenMitSkala sind die Kosten der Effekte e samt Skalieren auf die Ausgabegröße.
func effektKostenMitSkala(g image.Point, skala document.Skala, e document.Bildeffekte) float64 {
	eg := document.EffektRahmenVon(g, e).Size()
	return effektKostenVon(g, e) + skalierKostenVon(eg, document.AusgabeGroesseVon(eg, skala))
}

// mitEffekten legt die Effekte e um das Ansichtsbild b (Fläche ab (0, 0)) und liefert das Bild der Effektgröße mit
// Fläche ab (0, 0); ohne Effekte b selbst. Neben b entsteht nur das Ergebnis: Bild und Rahmen kommen pixelweise aus
// kontur, der Schatten in Kacheln (ADR-0060 Nachtrag 3, F-1241).
func mitEffekten(b *image.NRGBA, e document.Bildeffekte) *image.NRGBA {
	if e.Leer() {
		return b
	}
	r := document.EffektRahmenVon(b.Rect.Size(), e)
	ko := neueKontur(b, e)
	out := image.NewNRGBA(r)
	if e.Schatten.Sichtbar() {
		// Unter deckenden Bildpixeln bleibt vom Schatten nichts (Over mit Deckkraft 255 ergibt das Bildpixel): eine
		// Kachel im glatten Teil, deren Bildpixel alle deckend sind, rechnet der Renderer nicht (F-1254). Der glatte
		// Balken bekommt eigene Kacheln, damit keine Kachel halb über den Rand der Ansicht reicht.
		es := neuerEffektSchatten(e.Schatten, r)
		es.puls = true
		f := e.Schatten.Farbe
		balken := ko.glatterBalken()
		auslassen := func(k image.Rectangle) bool { return k.In(balken) && ko.deckend(k) }
		es.kacheln(append(ohne(r, balken), balken), auslassen, ko.zeile, func(y, x0 int, a []uint8) {
			i := out.PixOffset(x0, y)
			for j, al := range a {
				if al == 0 {
					continue
				}
				p := out.Pix[i+4*j : i+4*j+4 : i+4*j+4]
				p[0], p[1], p[2], p[3] = f.R, f.G, f.B, al
			}
		})
	}
	ko.ueber(out, e.Schatten.Sichtbar())
	out.Rect = out.Rect.Sub(r.Min) // dieselben Pixel, Lage ab (0, 0)
	return out
}

// kontur sind Bild und Rahmen auf der äußeren Kontur (Fläche EffektKontur in Ansichtskoordinaten): das Bild an der
// inneren Kontur abgeschnitten, der Rahmen im Band bis zur äußeren (ADR-0060 Punkt 2). Ohne Bild (b nil, Editor) gilt
// die Kontur als deckend.
type kontur struct {
	b             *image.NRGBA
	e             document.Bildeffekte
	k, ansicht    image.Rectangle
	aussen, innen int
	rahmen        bool
}

func neueKontur(b *image.NRGBA, e document.Bildeffekte) kontur {
	return konturFuer(b.Rect.Size(), e, b)
}

func konturFuer(g image.Point, e document.Bildeffekte, b *image.NRGBA) kontur {
	aussen, innen := document.EckRadien(g, e)
	return kontur{b: b, e: e, k: document.EffektKontur(g, e), ansicht: image.Rectangle{Max: g}, aussen: aussen,
		innen: innen, rahmen: e.MitRahmen()}
}

// glatt ist der Teil der Zeile y, in dem das Bild unverändert steht (Ansicht ohne die Eckquadrate der inneren
// Kontur); leer außerhalb der Ansicht.
func (ko kontur) glatt(y int) (x0, x1 int) {
	a := ko.ansicht
	if y < a.Min.Y || y >= a.Max.Y {
		return 0, 0
	}
	if ko.innen > 0 && (y < a.Min.Y+ko.innen || y >= a.Max.Y-ko.innen) {
		return a.Min.X + ko.innen, a.Max.X - ko.innen
	}
	return a.Min.X, a.Max.X
}

// pixel ist das Pixel von Bild und Rahmen an (x, y) außerhalb des glatten Teils: im Band der Rahmen nach der äußeren
// Deckung, in den inneren Ecken das Bild nach der inneren Deckung und darunter der Rahmen nach dem Rest.
func (ko kontur) pixel(x, y int) color.NRGBA {
	p := image.Point{x, y}
	if !p.In(ko.k) {
		return color.NRGBA{}
	}
	if !p.In(ko.ansicht) {
		if !ko.rahmen {
			return color.NRGBA{}
		}
		if co := document.RundDeckung(ko.k, ko.aussen, x, y); co > 0 {
			return mische(color.NRGBA{}, 0, ko.e.RahmenFarbe, co)
		}
		return color.NRGBA{}
	}
	ci := document.RundDeckung(ko.ansicht, ko.innen, x, y)
	rest := 0.0
	if ko.rahmen {
		rest = max(document.RundDeckung(ko.k, ko.aussen, x, y)-ci, 0)
	}
	return mische(ko.b.NRGBAAt(ko.b.Rect.Min.X+x, ko.b.Rect.Min.Y+y), ci, ko.e.RahmenFarbe, rest)
}

// zeile füllt z mit der Deckkraft von Bild und Rahmen in der Zeile y ab x0 (die Form, die den Schatten wirft); ohne Bild
// die Deckung der äußeren Kontur.
func (ko kontur) zeile(y, x0 int, z []uint8) {
	if y < ko.k.Min.Y || y >= ko.k.Max.Y {
		return
	}
	von, bis := max(x0, ko.k.Min.X), min(x0+len(z), ko.k.Max.X)
	if ko.b == nil {
		for x := von; x < bis; x++ {
			if co := document.RundDeckung(ko.k, ko.aussen, x, y); co > 0 {
				z[x-x0] = uint8(co*255 + 0.5)
			}
		}
		return
	}
	g0, g1 := ko.glatt(y)
	for x := von; x < bis; x++ {
		if x >= g0 && x < g1 {
			i := ko.b.PixOffset(ko.b.Rect.Min.X+x, ko.b.Rect.Min.Y+y)
			for ; x < min(g1, bis); x, i = x+1, i+4 {
				z[x-x0] = ko.b.Pix[i+3]
			}
			x--
			continue
		}
		z[x-x0] = ko.pixel(x, y).A
	}
}

// glatterBalken ist der größere der beiden Balken des glatten Teils der Ansicht (Ansicht ohne die Eckquadrate der
// inneren Kontur), sonst leer.
func (ko kontur) glatterBalken() image.Rectangle {
	a, n := ko.ansicht, ko.innen
	waag := image.Rect(a.Min.X, a.Min.Y+n, a.Max.X, a.Max.Y-n)
	senk := image.Rect(a.Min.X+n, a.Min.Y, a.Max.X-n, a.Max.Y)
	if rechtFlaeche(senk) > rechtFlaeche(waag) {
		return senk
	}
	if rechtFlaeche(waag) == 0 {
		return image.Rectangle{}
	}
	return waag
}

// deckend meldet, ob jedes Bildpixel im Rechteck r (in der Ansicht) deckend ist.
func (ko kontur) deckend(r image.Rectangle) bool {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		i := ko.b.PixOffset(ko.b.Rect.Min.X+r.Min.X, ko.b.Rect.Min.Y+y)
		for x := 0; x < r.Dx(); x++ {
			if ko.b.Pix[i+4*x+3] != 255 {
				return false
			}
		}
	}
	return true
}

func rechtFlaeche(r image.Rectangle) int {
	if r.Empty() {
		return 0
	}
	return r.Dx() * r.Dy()
}

// ueber legt Bild und Rahmen der Kontur auf out (Ansichtskoordinaten), mit Schatten darunter per draw.Over, sonst
// unverändert (draw.Src): der glatte Teil direkt aus dem Bild, das Übrige zeilenweise über einen Zeilenpuffer —
// pixelweise dasselbe wie ein Zwischenbild der ganzen Kontur. Deckende Bildpixel kopiert es auch mit Schatten: draw.Over
// mit Deckkraft 255 ergibt genau das Bildpixel, gleich was darunter liegt (F-1254).
func (ko kontur) ueber(out *image.NRGBA, over bool) {
	op := draw.Src
	if over {
		op = draw.Over
	}
	puffer := make([]uint8, 4*ko.k.Dx())
	stueck := func(y, x0, x1 int) {
		if x1 <= x0 {
			return
		}
		z := &image.NRGBA{Pix: puffer[:4*(x1-x0)], Stride: 4 * (x1 - x0), Rect: image.Rect(x0, y, x1, y+1)}
		for x := x0; x < x1; x++ {
			c := ko.pixel(x, y)
			i := 4 * (x - x0)
			z.Pix[i], z.Pix[i+1], z.Pix[i+2], z.Pix[i+3] = c.R, c.G, c.B, c.A
		}
		draw.Draw(out, z.Rect, z, z.Rect.Min, op)
	}
	for y := ko.k.Min.Y; y < ko.k.Max.Y; y++ {
		saveprogress.Puls()
		g0, g1 := ko.glatt(y)
		if g1 <= g0 {
			stueck(y, ko.k.Min.X, ko.k.Max.X)
			continue
		}
		stueck(y, ko.k.Min.X, g0)
		bild := func(x0, x1 int, op draw.Op) {
			if x1 > x0 {
				draw.Draw(out, image.Rect(x0, y, x1, y+1), ko.b, ko.b.Rect.Min.Add(image.Pt(x0, y)), op)
			}
		}
		if !over {
			bild(g0, g1, draw.Src)
		} else {
			// Läufe deckender Pixel kopieren, die übrigen mischen.
			i := ko.b.PixOffset(ko.b.Rect.Min.X+g0, ko.b.Rect.Min.Y+y)
			for x := g0; x < g1; {
				deckt := ko.b.Pix[i+4*(x-g0)+3] == 255
				x1 := x + 1
				for x1 < g1 && (ko.b.Pix[i+4*(x1-g0)+3] == 255) == deckt {
					x1++
				}
				if deckt {
					bild(x, x1, draw.Src)
				} else {
					bild(x, x1, op)
				}
				x = x1
			}
		}
		stueck(y, g1, ko.k.Max.X)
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
// Bild deckend. nil ohne Rahmen und Schatten. Gerechnet wird nur der Ring um EffektrandInnen; dort steht die Farbe des
// voll gedeckten Schattens bzw. nichts (ADR-0060 Nachtrag 3, F-1240).
func Effektrand(g image.Point, e document.Bildeffekte) *image.NRGBA {
	if !e.MitRahmen() && !e.Schatten.Sichtbar() {
		return nil
	}
	ko := konturFuer(g, e, nil)
	r := document.EffektRahmenVon(g, e)
	innen := EffektrandInnen(g, e)
	out := image.NewNRGBA(r)
	if e.Schatten.Sichtbar() {
		f := e.Schatten.Farbe
		for y := innen.Min.Y; y < innen.Max.Y; y++ { // ohne saveprogress.Puls: Vorschau, nicht Speichern (F-1273)
			i := out.PixOffset(innen.Min.X, y)
			for x := 0; x < innen.Dx(); x++ {
				p := out.Pix[i+4*x : i+4*x+4 : i+4*x+4]
				p[0], p[1], p[2], p[3] = f.R, f.G, f.B, f.A
			}
		}
		es := neuerEffektSchatten(e.Schatten, r)
		es.kacheln(ohne(r, innen), nil, ko.zeile, func(y, x0 int, a []uint8) {
			i := out.PixOffset(x0, y)
			for j, al := range a {
				if al == 0 {
					continue
				}
				p := out.Pix[i+4*j : i+4*j+4 : i+4*j+4]
				p[0], p[1], p[2], p[3] = f.R, f.G, f.B, al
			}
		})
	}
	if ko.rahmen {
		// Rahmen mit dem Anteil w über den Schatten (Over): im Band außerhalb der Ansicht und in den inneren Ecken, auch
		// wo beides im einfarbigen Inneren liegt.
		for y := ko.k.Min.Y; y < ko.k.Max.Y; y++ {
			g0, g1 := ko.glatt(y)
			for x := ko.k.Min.X; x < ko.k.Max.X; x++ {
				if x >= g0 && x < g1 {
					x = g1 - 1
					continue
				}
				ci := 0.0
				if (image.Point{x, y}).In(ko.ansicht) {
					ci = document.RundDeckung(ko.ansicht, ko.innen, x, y)
				}
				if w := max(document.RundDeckung(ko.k, ko.aussen, x, y)-ci, 0); w > 0 {
					setze(out, x, y, effektUeber(mische(color.NRGBA{}, 0, e.RahmenFarbe, w), out.NRGBAAt(x, y)))
				}
			}
		}
	}
	return out
}

// EffektrandInnen ist das Rechteck im Inneren des Effektrands, dessen Schatten Effektrand nicht einzeln rechnet: so
// weit innen, dass die Unschärfe nur voll gedeckte Pixel der Kontur sieht — dort hat jedes Pixel die Farbe des
// Schattens; ohne Schatten der glatte Teil der Ansicht, in dem nichts liegt. Der Rahmen kommt danach pixelweise darüber,
// auch wo er im Rechteck liegt. Leer, wenn es kein solches Rechteck gibt.
func EffektrandInnen(g image.Point, e document.Bildeffekte) image.Rectangle {
	ko := konturFuer(g, e, nil)
	a, n := ko.ansicht, ko.innen
	glatt := []image.Rectangle{image.Rect(a.Min.X, a.Min.Y+n, a.Max.X, a.Max.Y-n),
		image.Rect(a.Min.X+n, a.Min.Y, a.Max.X-n, a.Max.Y)}
	kandidaten := glatt
	if e.Schatten.Sichtbar() {
		// Voll gedeckt ist die Kontur ohne ihre Eckquadrate: ein Kreuz aus zwei Balken. Ein Fenster der Unschärfe, das
		// ganz im Kreuz liegt, liegt ganz in einem Balken.
		k, m := ko.k, ko.aussen
		es := neuerEffektSchatten(e.Schatten, document.EffektRahmenVon(g, e))
		v := es.versatz
		kandidaten = nil
		for _, balken := range []image.Rectangle{image.Rect(k.Min.X, k.Min.Y+m, k.Max.X, k.Max.Y-m),
			image.Rect(k.Min.X+m, k.Min.Y, k.Max.X-m, k.Max.Y)} {
			if rechtFlaeche(balken) == 0 {
				continue
			}
			voll := balken.Inset(es.reich).Add(v)
			if rechtFlaeche(voll) == 0 || voll.Dx() != balken.Dx()-2*es.reich || voll.Dy() != balken.Dy()-2*es.reich {
				continue // Inset liefert bei zu kleinem Balken ein Stück in der Mitte, nicht leer
			}
			kandidaten = append(kandidaten, voll)
		}
	}
	var beste image.Rectangle
	for _, r := range kandidaten {
		if rechtFlaeche(r) > rechtFlaeche(beste) {
			beste = r
		}
	}
	return beste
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
