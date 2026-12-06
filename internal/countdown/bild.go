// SPDX-License-Identifier: GPL-3.0-or-later

package countdown

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"golang.org/x/image/vector"
)

// Farben der Marke (brand/corporate-design.md), deckend.
var (
	grau900   = color.RGBA{0x1e, 0x21, 0x24, 0xff}
	grau700   = color.RGBA{0x3a, 0x3f, 0x45, 0xff}
	grau100   = color.RGBA{0xec, 0xea, 0xe5, 0xff}
	gruen500  = color.RGBA{0x4f, 0x94, 0x79, 0xff}
	orange500 = color.RGBA{0xf5, 0xa6, 0x5b, 0xff}
)

// PlaketteDp ist die Seite der Plakette in logischen Pixeln (ADR-0042 Nachtrag 3 Punkt 2).
const PlaketteDp = 144

// RahmenDp ist die Stärke des Rahmens um den Bereich, EckeDp die Schenkellänge seiner orangen Eckwinkel.
const (
	RahmenDp = 2
	EckeDp   = 16
)

// Stand ist, was die Plakette in einem Bild zeigt.
type Stand struct {
	Zahl int // verbleibende Sekunden
	// Rest ist der Anteil des Rings, der noch steht (1 = voll, 0 = leer).
	Rest float64
	// Auftritt ist der Fortschritt des Auftritts einer neuen Zahl von 0 bis 1; 1 = ruhig, volle Größe und deckend.
	Auftritt float64
}

// Plakette zeichnet die Plakette in seite × seite physischen Pixeln (vormultipliziert).
func Plakette(seite int, s Stand) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, seite, seite))
	p := float64(seite)
	rand := math.Max(1, math.Round(p/PlaketteDp))
	radius := p * 0.07
	fuelle(img, grau700, rundesRechteck(0, 0, p, p, radius))
	fuelle(img, grau900, rundesRechteck(rand, rand, p-rand, p-rand, math.Max(0, radius-rand)))

	// Ring: Spur in grau-700, darüber der Rest in orange-500 von oben im Uhrzeigersinn, mit runden Enden.
	mx, my := p/2, p/2
	rm, rb := p*0.36, p*0.055
	fuelle(img, grau700, ring(mx, my, rm+rb/2, rm-rb/2)...)
	rest := math.Max(0, math.Min(1, s.Rest))
	if rest >= 0.9995 {
		fuelle(img, orange500, ring(mx, my, rm+rb/2, rm-rb/2)...)
	} else if rest > 0 {
		a0 := -math.Pi / 2
		a1 := a0 + 2*math.Pi*rest
		pfade := [][]punkt{bogenBand(mx, my, rm+rb/2, rm-rb/2, a0, a1)}
		pfade = append(pfade, scheibe(mx+rm*math.Cos(a0), my+rm*math.Sin(a0), rb/2))
		pfade = append(pfade, scheibe(mx+rm*math.Cos(a1), my+rm*math.Sin(a1), rb/2))
		fuelle(img, orange500, pfade...)
	}

	// Zahl: wächst beim Auftritt von 85 % auf volle Größe und blendet von 40 % ein (ease-out); sie verschwindet nie
	// ganz, damit die Plakette beim Wechsel nicht leer blinkt.
	t := math.Max(0, math.Min(1, s.Auftritt))
	e := 1 - (1-t)*(1-t)*(1-t)
	hoehe := 0.30 // Anteil der Seite; zwei Ziffern etwas kleiner, damit sie im Ring Luft haben
	if s.Zahl >= 10 {
		hoehe = 0.25
	}
	h := p * hoehe * (0.85 + 0.15*e)
	u := h / zifferHoehe
	zuege, breite := zahlZuege(s.Zahl)
	ox, oy := mx-breite*u/2, my-h/2
	var pfade [][]punkt
	for _, z := range zuege {
		v := make([]punkt, len(z))
		for i, q := range z {
			v[i] = punkt{ox + q.x*u, oy + q.y*u}
		}
		pfade = append(pfade, strich(v, zifferStrich*u/2)...)
	}
	a := uint8(math.Round(255 * (0.4 + 0.6*e)))
	fuelle(img, color.RGBA{mult(grau100.R, a), mult(grau100.G, a), mult(grau100.B, a), a}, pfade...)
	return img
}

// Rahmen zeichnet den Rahmen in ein Bild der Größe groesse (physische Pixel): ein Band der Stärke staerke an den
// Kanten von linie in gruen-500, an den vier Ecken Winkel mit der Schenkellänge ecke in orange-500. Außerhalb ist das
// Bild durchsichtig.
func Rahmen(groesse image.Point, linie image.Rectangle, staerke, ecke int) *image.RGBA {
	img := image.NewRGBA(image.Rectangle{Max: groesse})
	linie = linie.Intersect(img.Bounds())
	if linie.Empty() || staerke < 1 {
		return img
	}
	band := func(c color.RGBA, rs ...image.Rectangle) {
		for _, r := range rs {
			draw.Draw(img, r.Intersect(linie), &image.Uniform{c}, image.Point{}, draw.Src)
		}
	}
	x0, y0, x1, y1 := linie.Min.X, linie.Min.Y, linie.Max.X, linie.Max.Y
	s := staerke
	band(gruen500,
		image.Rect(x0, y0, x1, y0+s), image.Rect(x0, y1-s, x1, y1),
		image.Rect(x0, y0, x0+s, y1), image.Rect(x1-s, y0, x1, y1))
	ecke = min(ecke, linie.Dx()/2, linie.Dy()/2)
	band(orange500,
		image.Rect(x0, y0, x0+ecke, y0+s), image.Rect(x0, y0, x0+s, y0+ecke),
		image.Rect(x1-ecke, y0, x1, y0+s), image.Rect(x1-s, y0, x1, y0+ecke),
		image.Rect(x0, y1-s, x0+ecke, y1), image.Rect(x0, y1-ecke, x0+s, y1),
		image.Rect(x1-ecke, y1-s, x1, y1), image.Rect(x1-s, y1-ecke, x1, y1))
	return img
}

// abdunkeln ist die Abdunklung außerhalb des Bereichs, wie im Overlay (grau-950, Deckkraft 0x5D; internal/ui
// farbeAbdunkeln), vormultipliziert.
var abdunkeln = color.RGBA{R: mult(0x16, 0x5D), G: mult(0x18, 0x5D), B: mult(0x1B, 0x5D), A: 0x5D}

// Abdunkeln füllt alles außerhalb von loch mit der Abdunklung (ADR-0042 Nachtrag 6); loch selbst bleibt unberührt.
func Abdunkeln(img *image.RGBA, loch image.Rectangle) {
	b := img.Bounds()
	loch = loch.Intersect(b)
	for _, r := range []image.Rectangle{
		image.Rect(b.Min.X, b.Min.Y, b.Max.X, loch.Min.Y),
		image.Rect(b.Min.X, loch.Max.Y, b.Max.X, b.Max.Y),
		image.Rect(b.Min.X, loch.Min.Y, loch.Min.X, loch.Max.Y),
		image.Rect(loch.Max.X, loch.Min.Y, b.Max.X, loch.Max.Y),
	} { // leeres Loch: das zweite Rechteck deckt das ganze Bild
		draw.Draw(img, r.Intersect(b), &image.Uniform{abdunkeln}, image.Point{}, draw.Src)
	}
}

// inShm schreibt img als ARGB8888 (Bytefolge B, G, R, A im Speicher, vormultipliziert) nach ziel.
func inShm(ziel []byte, img *image.RGBA) {
	b := img.Bounds()
	i := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		zeile := img.Pix[img.PixOffset(b.Min.X, y):]
		for x := 0; x < b.Dx(); x++ {
			o := 4 * x
			ziel[i], ziel[i+1], ziel[i+2], ziel[i+3] = zeile[o+2], zeile[o+1], zeile[o], zeile[o+3]
			i += 4
		}
	}
}

func mult(c, a uint8) uint8 { return uint8((uint16(c)*uint16(a) + 127) / 255) }

// fuelle füllt alle Pfade in einem Zug mit c. Die Pfade müssen gleich umlaufen (orientiert): Überlappungen sättigen
// dann bei voller Deckung, statt doppelt zu mischen.
func fuelle(img *image.RGBA, c color.RGBA, pfade ...[]punkt) {
	b := img.Bounds()
	r := vector.NewRasterizer(b.Dx(), b.Dy())
	for _, p := range pfade {
		if len(p) < 3 {
			continue
		}
		r.MoveTo(float32(p[0].x), float32(p[0].y))
		for _, q := range p[1:] {
			r.LineTo(float32(q.x), float32(q.y))
		}
		r.ClosePath()
	}
	r.Draw(img, b, &image.Uniform{c}, image.Point{})
}

// umlauf ist die doppelte vorzeichenbehaftete Fläche des Vielecks (positiv: Umlauf im Uhrzeigersinn bei y nach unten).
func umlauf(p []punkt) float64 {
	s := 0.0
	for i := range p {
		j := (i + 1) % len(p)
		s += p[i].x*p[j].y - p[j].x*p[i].y
	}
	return s
}

// orientiert dreht p bei Bedarf so, dass die Fläche positiv ist.
func orientiert(p []punkt) []punkt {
	if umlauf(p) < 0 {
		for i, j := 0, len(p)-1; i < j; i, j = i+1, j-1 {
			p[i], p[j] = p[j], p[i]
		}
	}
	return p
}

// schrittzahl wählt die Zahl der Stützpunkte eines Bogens mit Radius r über den Winkel w, Sehne höchstens rund 1 px.
func schrittzahl(r, w float64) int {
	return max(8, int(math.Ceil(math.Abs(w)*math.Sqrt(math.Max(r, 1))/1.2)))
}

// scheibe ist ein Kreis um (x, y) mit Radius r, positiv umlaufend.
func scheibe(x, y, r float64) []punkt {
	n := schrittzahl(r, 2*math.Pi)
	p := make([]punkt, n)
	for i := range p {
		a := 2 * math.Pi * float64(i) / float64(n)
		p[i] = punkt{x + r*math.Cos(a), y + r*math.Sin(a)}
	}
	return orientiert(p)
}

// ring ist ein Kreisring: außen positiv, innen negativ umlaufend (die Mitte bleibt frei). Nur allein füllen.
func ring(x, y, aussen, innen float64) [][]punkt {
	a := scheibe(x, y, aussen)
	i := scheibe(x, y, innen)
	for l, r := 0, len(i)-1; l < r; l, r = l+1, r-1 {
		i[l], i[r] = i[r], i[l]
	}
	return [][]punkt{a, i}
}

// bogenBand ist das Stück des Kreisrings zwischen den Winkeln a0 und a1 (Bogenmaß, a1 > a0).
func bogenBand(x, y, aussen, innen, a0, a1 float64) []punkt {
	n := schrittzahl(aussen, a1-a0)
	p := make([]punkt, 0, 2*n+2)
	for i := 0; i <= n; i++ {
		a := a0 + (a1-a0)*float64(i)/float64(n)
		p = append(p, punkt{x + aussen*math.Cos(a), y + aussen*math.Sin(a)})
	}
	for i := n; i >= 0; i-- {
		a := a0 + (a1-a0)*float64(i)/float64(n)
		p = append(p, punkt{x + innen*math.Cos(a), y + innen*math.Sin(a)})
	}
	return orientiert(p)
}

// rundesRechteck ist ein Rechteck mit Eckradius r.
func rundesRechteck(x0, y0, x1, y1, r float64) []punkt {
	r = math.Min(r, math.Min(x1-x0, y1-y0)/2)
	if r <= 0 {
		return []punkt{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
	}
	var z zug
	z.b(x1-r, y0+r, r, 270, 360).b(x1-r, y1-r, r, 0, 90).b(x0+r, y1-r, r, 90, 180).b(x0+r, y0+r, r, 180, 270)
	return orientiert(z.pts)
}

// strich zerlegt einen Linienzug mit halber Stärke hw in gleich umlaufende Teile: je Strecke ein Viereck, je Punkt eine
// Scheibe. Zusammen ergeben sie runde Enden und runde Gelenke (Monoline).
func strich(z []punkt, hw float64) [][]punkt {
	var teile [][]punkt
	for i, p := range z {
		teile = append(teile, scheibe(p.x, p.y, hw))
		if i == 0 {
			continue
		}
		q := z[i-1]
		dx, dy := p.x-q.x, p.y-q.y
		l := math.Hypot(dx, dy)
		if l == 0 {
			continue
		}
		nx, ny := -dy/l*hw, dx/l*hw
		teile = append(teile, orientiert([]punkt{{q.x + nx, q.y + ny}, {p.x + nx, p.y + ny}, {p.x - nx, p.y - ny}, {q.x - nx, q.y - ny}}))
	}
	return teile
}
