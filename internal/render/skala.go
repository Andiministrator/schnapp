// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image"

	xdraw "golang.org/x/image/draw"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/errprefix"
)

// Ansicht liefert das Bild des Dokuments in Ansichtspixeln, ohne die Ausgabeskala (ADR-0059 Nachtrag 3 Punkt 3): für
// die Texterkennung, die an der vollen Auflösung besser liest. Sonst wie Bild.
func Ansicht(d *document.Dokument) (b *image.NRGBA, fehler error) {
	defer errprefix.Defer("render", &fehler)
	b, _, err := bildMitAufwandOpt(d, true)
	return b, err
}

// skalierGewicht sind die Kosten je Pixel von Ansicht plus Ausgabe beim Skalieren über Catmull-Rom: gemessen rund
// 19 bis 24 ns je Pixel auf einem Kern (BenchmarkSkalieren, 30.11.2026, 4K auf 25 bis 150 %), bei rund 0,28 ns je
// Einheit wie die Füllungen (fuellGewicht) also 80. Ganzzahliges Vergrößern kostet rund 1 ns je Pixel und zählt mit 4.
const (
	skalierGewicht   = 80.0
	wiederholGewicht = 4.0
)

// skalierKosten sind die Kosten des Skalierens am Ende von Bild (Pruefe, ADR-0059 Nachtrag 3 Punkt 4).
func skalierKosten(d *document.Dokument) float64 {
	g, a := d.Groesse(), d.AusgabeGroesse()
	if g == a {
		return 0
	}
	f := float64(g.X)*float64(g.Y) + float64(a.X)*float64(a.Y)
	if ganzzahlig(g, a) {
		return wiederholGewicht * f
	}
	return skalierGewicht * f
}

// ganzzahlig meldet, ob a ein ganzzahliges Vielfaches von q ist (gleicher Faktor je Achse): dann wiederholen.
func ganzzahlig(q, a image.Point) bool {
	return q.X > 0 && q.Y > 0 && a.X%q.X == 0 && a.Y%q.Y == 0 && a.X/q.X == a.Y/q.Y
}

// skalieren rechnet b auf die Größe g um (ADR-0059 Nachtrag 3 Punkt 2): ganzzahliges Vergrößern wiederholt die
// Pixel, alles andere läuft über Catmull-Rom (beim Verkleinern flächentreu, vormultipliziert). Gleiche Größe liefert b
// selbst.
func skalieren(b *image.NRGBA, g image.Point) *image.NRGBA {
	q := b.Bounds().Size()
	if g == q {
		return b
	}
	if ganzzahlig(q, g) {
		return wiederholen(b, g.X/q.X)
	}
	// x/image/draw hat schnelle Wege für *image.NRGBA → *image.RGBA; das Ergebnis ist vormultipliziert und wird zurück
	// in NRGBA gewandelt (PNG, JPEG und die Zwischenablage erwarten das Bild wie aus Bild).
	z := image.NewRGBA(image.Rectangle{Max: g})
	xdraw.CatmullRom.Scale(z, z.Bounds(), b, b.Bounds(), xdraw.Src, nil)
	return zuNRGBA(z)
}

// wiederholen vergrößert b um den ganzzahligen Faktor k: jedes Pixel wird ein k×k-Block.
func wiederholen(b *image.NRGBA, k int) *image.NRGBA {
	q := b.Bounds()
	z := image.NewNRGBA(image.Rect(0, 0, q.Dx()*k, q.Dy()*k))
	for y := 0; y < q.Dy(); y++ {
		o := b.PixOffset(q.Min.X, q.Min.Y+y)
		quelle := b.Pix[o : o+4*q.Dx()]
		zeile := z.Pix[y*k*z.Stride : y*k*z.Stride+4*q.Dx()*k]
		for x := 0; x < q.Dx(); x++ {
			px := quelle[4*x : 4*x+4]
			for j := 0; j < k; j++ {
				copy(zeile[4*(x*k+j):], px)
			}
		}
		for j := 1; j < k; j++ {
			copy(z.Pix[(y*k+j)*z.Stride:], zeile)
		}
	}
	return z
}

// zuNRGBA wandelt ein vormultipliziertes Bild in NRGBA (gerundet wie color.NRGBAModel).
func zuNRGBA(r *image.RGBA) *image.NRGBA {
	n := image.NewNRGBA(r.Bounds())
	for i := 0; i < len(r.Pix); i += 4 {
		a := r.Pix[i+3]
		switch a {
		case 0:
			// bleibt (0,0,0,0)
		case 255:
			copy(n.Pix[i:i+4], r.Pix[i:i+4])
		default:
			for c := 0; c < 3; c++ {
				n.Pix[i+c] = uint8(min(255, (uint32(r.Pix[i+c])*255+uint32(a)/2)/uint32(a)))
			}
			n.Pix[i+3] = a
		}
	}
	return n
}
