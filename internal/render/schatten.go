// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image"
	"image/draw"
	"math"

	"golang.org/x/image/font"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/raster16"
	"github.com/Andiministrator/schnapp/internal/saveprogress"
)

// Schatten einer Ebene (ADR-0021 Nachtrag 26 Punkt 3): Die Deckung des Objekts im Zwischenbild wird um ganze Pixel der
// Ansicht versetzt, mit drei Kastenfiltern je Richtung weichgezeichnet (Näherung der Gauß-Unschärfe mit σ = Weich/2) und
// in der Schattenfarbe unter das Objekt gelegt; Schatten und Objekt zusammen mischt ebene mit der Deckkraft der Ebene ein.

// schattenGewicht: Ein Schatten kostet je Pixel seiner Fläche so viel wie so viele Füllungen — Zwischenbild, sechs Läufe
// des Kastenfilters, Färben und Übereinanderlegen (Kostenmodell wie fuellGewicht).
const schattenGewicht = 10.0

// schattenVersatz ist der Versatz des Schattens in ganzen Pixeln der Ansicht.
func schattenVersatz(s document.Schatten) image.Point {
	v := s.Versatz()
	return image.Pt(int(math.Round(v.X)), int(math.Round(v.Y)))
}

// schattenRahmen ist die Fläche, die Objekt (Rahmen r) und Schatten s zusammen decken, aufs Bild begrenzt.
func schattenRahmen(r image.Rectangle, s document.Schatten, rand image.Rectangle) image.Rectangle {
	rad := int(math.Ceil(1.5*s.Weich)) + 1
	sr := r.Add(schattenVersatz(s)).Inset(-rad)
	return r.Union(sr).Intersect(rand)
}

// schattenUnter legt unter das gezeichnete Objekt obj (Zwischenbild, Fläche obj.Rect) seinen Schatten s und liefert beides
// zusammen auf der Fläche ziel; mitObjekt false liefert nur den Schatten (Editor).
func schattenUnter(obj *image.NRGBA, s document.Schatten, ziel image.Rectangle, mitObjekt bool) *image.NRGBA {
	out := image.NewNRGBA(ziel)
	w, h := ziel.Dx(), ziel.Dy()
	if w <= 0 || h <= 0 {
		return out
	}
	maske := make([]float32, w*h)
	v := schattenVersatz(s)
	quelle := obj.Rect.Add(v).Intersect(ziel)
	for y := quelle.Min.Y; y < quelle.Max.Y; y++ {
		qi := obj.PixOffset(quelle.Min.X-v.X, y-v.Y)
		mi := (y-ziel.Min.Y)*w + quelle.Min.X - ziel.Min.X
		for x := 0; x < quelle.Dx(); x++ {
			maske[mi+x] = float32(obj.Pix[qi+4*x+3]) / 255
		}
	}
	weichzeichnen(maske, w, h, s.Weich/2)
	a := float32(s.Farbe.A)
	for y := 0; y < h; y++ {
		saveprogress.Puls()
		oi := out.PixOffset(ziel.Min.X, ziel.Min.Y+y)
		for x := 0; x < w; x++ {
			m := maske[y*w+x] * a
			if m < 0.5 {
				continue
			}
			p := out.Pix[oi+4*x : oi+4*x+4 : oi+4*x+4]
			p[0], p[1], p[2], p[3] = s.Farbe.R, s.Farbe.G, s.Farbe.B, uint8(min(255, m+0.5))
		}
	}
	if mitObjekt {
		draw.Draw(out, obj.Rect, obj, obj.Rect.Min, draw.Over)
	}
	return out
}

// kastenBreiten sind die Breiten dreier Kastenfilter, deren Folge eine Gauß-Unschärfe mit σ annähert; dieselbe
// Rechnung wie das Weichzeichnen der Schwärzung (document.KastenBreiten, ADR-0058).
func kastenBreiten(sigma float64) [3]int { return document.KastenBreiten(sigma) }

// weichzeichnen zeichnet die Maske m (Breite w, Höhe h) mit σ weich; außerhalb gilt 0.
func weichzeichnen(m []float32, w, h int, sigma float64) {
	if sigma < 0.25 {
		return
	}
	puffer := make([]float32, max(w, h))
	if sigma < 2 { // drei Kastenfilter der Breite 1 täten nichts (F-846): kleiner Gaußkern, getrennt je Richtung
		kern := gaussKern(sigma)
		for y := 0; y < h; y++ {
			falten(m[y*w:(y+1)*w], 1, w, kern, puffer)
		}
		saveprogress.Puls()
		for x := 0; x < w; x++ {
			falten(m[x:], w, h, kern, puffer)
		}
		saveprogress.Puls()
		return
	}
	for _, b := range kastenBreiten(sigma) {
		r := b / 2
		if r == 0 {
			continue
		}
		for y := 0; y < h; y++ {
			kasten(m[y*w:(y+1)*w], 1, w, r, puffer)
		}
		saveprogress.Puls()
		for x := 0; x < w; x++ {
			kasten(m[x:], w, h, r, puffer)
		}
		saveprogress.Puls()
	}
}

// gaussKern ist der normierte Gaußkern zu σ mit Radius ⌈3σ⌉.
func gaussKern(sigma float64) []float32 {
	r := int(math.Ceil(3 * sigma))
	k := make([]float32, 2*r+1)
	summe := 0.0
	for i := -r; i <= r; i++ {
		v := math.Exp(-float64(i*i) / (2 * sigma * sigma))
		k[i+r] = float32(v)
		summe += v
	}
	for i := range k {
		k[i] /= float32(summe)
	}
	return k
}

// falten faltet n Werte von z (Abstand schritt) mit kern (ungerade Länge, Mitte in der Mitte), außerhalb 0.
func falten(z []float32, schritt, n int, kern []float32, puffer []float32) {
	for i := range n {
		puffer[i] = z[i*schritt]
	}
	r := len(kern) / 2
	for i := range n {
		var v float32
		for j := max(0, i-r); j <= min(n-1, i+r); j++ {
			v += puffer[j] * kern[j-i+r]
		}
		z[i*schritt] = v
	}
}

// kasten mittelt n Werte von z (Abstand schritt) über das Fenster ±r, außerhalb 0, mit laufender Summe.
func kasten(z []float32, schritt, n, r int, puffer []float32) {
	for i := range n {
		puffer[i] = z[i*schritt]
	}
	var summe float32
	for i := 0; i <= min(r, n-1); i++ {
		summe += puffer[i]
	}
	f := 1 / float32(2*r+1)
	for i := range n {
		z[i*schritt] = summe * f
		if j := i + r + 1; j < n {
			summe += puffer[j]
		}
		if j := i - r; j >= 0 {
			summe -= puffer[j]
		}
	}
}

// Schattenbild ist der Schatten von o in der Ansicht von d ohne das Objekt selbst (für den Editor, ADR-0021 Nachtrag 26
// Punkt 4), mit der Fläche des Bilds in Ansichtspixeln; nil ohne sichtbaren Schatten.
func Schattenbild(d *document.Dokument, o document.Objekt) (*image.NRGBA, error) {
	s := o.Ebenenwerte().Schatten
	if !s.Sichtbar() {
		return nil, nil
	}
	rand := image.Rectangle{Max: d.Groesse()}
	z := zeichner{rand: rand, d: d, faces: map[faceSchluessel]font.Face{}, auf: &aufwand{}, ras: &raster16.Rasterizer{},
		masken: neuerMaskenCache(), ohneZaehlen: true}
	defer z.schliessen()
	r := z.ebenenRahmen(o)
	if r.Empty() {
		return nil, nil
	}
	z.bild = image.NewNRGBA(r)
	if err := z.objekt(o); err != nil {
		return nil, err
	}
	return schattenUnter(z.bild, s, schattenRahmen(r, s, rand), false), nil
}

// schattenEbene zeichnet o mit Schatten und mischt beides mit der Deckkraft p ein (ebene); r ist der Umriss von o in der
// ganzen Ansicht (z.ansichtGanz). Rastert der Zeichner nur ein Band (Objektebene), entstehen Objekt und Schatten in einem
// Fenster um das Band, das um rad = ⌈1,5·Weich⌉+1 übersteht: Die Kastenfilter sehen außerhalb des Fensters 0, ihr Fehler
// wandert je Lauf um seinen Radius nach innen; die Summe der Radien (bzw. der Gaußradius ⌈3σ⌉) bleibt für jedes Weich
// unter rad und erreicht das Band nicht. Das Objekt wird dafür auch außerhalb des Bands gezeichnet, soweit es den
// Schatten im Fenster wirft, und nur dort gerastert (F-1744).
func (z zeichner) schattenEbene(o document.Objekt, r image.Rectangle, p int) error {
	s := o.Ebenenwerte().Schatten
	ganz := z.ansichtGanz()
	gesamt := schattenRahmen(r, s, ganz)
	ziel := gesamt.Intersect(z.rand)
	if ziel.Empty() {
		return nil
	}
	if !z.ohneZaehlen {
		z.auf.flaeche += fuellGewicht * schattenGewicht * float64(ziel.Dx()) * float64(ziel.Dy())
	}
	if z.trocken() {
		return z.objekt(o)
	}
	fenster, objRahmen, objRand := gesamt, r, ganz
	if ziel != gesamt {
		rad := int(math.Ceil(1.5*s.Weich)) + 1
		fenster = gesamt.Intersect(z.rand.Inset(-rad))
		v := schattenVersatz(s)
		objRahmen = r.Intersect(fenster.Union(fenster.Sub(v)))
		objRand = objRahmen // nur das Fenster rastern, nicht die ganze Hülle des Objekts (Verify aec6ad6c V-1)
	}
	zo := z
	zo.rand, zo.voll = objRand, image.Rectangle{}
	zo.bild = image.NewNRGBA(objRahmen)
	if err := zo.objekt(o); err != nil {
		return err
	}
	q := schattenUnter(zo.bild, s, fenster, true).SubImage(ziel).(*image.NRGBA)
	mischeEbene(z.bild, q, p, o.Ebenenwerte().Multipliziert())
	return nil
}
