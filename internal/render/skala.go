// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image"
	"math"
	"runtime"
	"sync"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/errprefix"
)

// Ansicht liefert das Bild des Dokuments in Ansichtspixeln, ohne Bildeffekte (ADR-0060 Punkt 5) und ohne die
// Ausgabeskala (ADR-0059 Nachtrag 3 Punkt 3): für
// die Texterkennung, die an der vollen Auflösung besser liest, und für Agenten, die in diesen Koordinaten beschriften
// (Nachtrag 4). Sonst wie Bild.
func Ansicht(d *document.Dokument) (b *image.NRGBA, fehler error) {
	defer errprefix.Defer("render", &fehler)
	b, _, err := bildMitAufwandOpt(d, true)
	return b, err
}

// skalierGewicht sind die Kosten je Pixel von Ansicht plus Ausgabe beim Skalieren über Catmull-Rom (skalierenCR), auf
// einem Kern gemessen (BenchmarkSkalierenEinKern, 30.11.2026, 4K auf 25 bis 150 %: rund 9 bis 13 ns je Pixel; auf
// 8 Kernen rund 2 bis 3 ns), bei rund 0,28 ns je Einheit wie die Füllungen (fuellGewicht) also rund 46, aufgerundet
// 50. Ganzzahliges Vergrößern kostet rund 1 ns je Pixel und zählt mit 4. Gezählt wird auch,
// wo nicht skaliert wird (SVG-Export, Texterkennung): zur sicheren Seite (ADR-0059 Nachtrag 4 Punkt 4 a).
const (
	skalierGewicht   = 50.0
	wiederholGewicht = 4.0
)

// skalierKosten sind die Kosten des Skalierens am Ende von Bild (Pruefe, ADR-0059 Nachtrag 3 Punkt 4).
func skalierKosten(d *document.Dokument) float64 {
	return skalierKostenVon(d.EffektGroesse(), d.AusgabeGroesse()) // skaliert wird das Bild mit Effekten (ADR-0060 Punkt 4)
}

// skalierKostenVon sind die Kosten, ein Bild der Größe g auf die Größe a zu bringen.
func skalierKostenVon(g, a image.Point) float64 {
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
// Pixel, alles andere läuft über Catmull-Rom (skalierenCR). Gleiche Größe liefert b selbst.
func skalieren(b *image.NRGBA, g image.Point) *image.NRGBA {
	q := b.Bounds().Size()
	if g == q {
		return b
	}
	if ganzzahlig(q, g) {
		return wiederholen(b, g.X/q.X)
	}
	return skalierenCR(b, g, min(runtime.GOMAXPROCS(0), skalierKerne))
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

// Catmull-Rom in Bändern (ADR-0059 Nachtrag 4 Punkt 2, F-1232): x/image/draw legte einen Zwischenpuffer von 32 Byte
// je Pixel aus Zielbreite × Quellhöhe an (4K auf 150 % rund 0,5 GiB, eine präparierte Datei bis rund 8 GiB). Hier
// rechnet jedes Band nur die Quellzeilen, die es braucht, in einem Puffer von rund skalierBand Byte; Bänder laufen auf
// bis zu skalierKerne Kernen. Jedes Zielpixel entsteht mit denselben Gewichten in derselben Reihenfolge, gleich wie die
// Bänder fallen: bitgleich (TestSkalierenBaenderBitgleich).
const (
	skalierKerne = 8
	skalierBand  = 8 << 20 // Byte Zwischenpuffer je Band (ungefähr: mindestens eine Zielzeile mit ihren Quellzeilen)
)

// gewichte sind die Filtergewichte einer Achse: Zielpunkt i liest die Quellpunkte start[i] … start[i]+len(w[i])-1.
type gewichte struct {
	start []int
	w     [][]float32
}

// catmullRom ist der Kern mit B = 0, C = 0,5.
func catmullRom(x float64) float64 {
	x = math.Abs(x)
	switch {
	case x < 1:
		return (1.5*x-2.5)*x*x + 1
	case x < 2:
		return ((-0.5*x+2.5)*x-4)*x + 2
	}
	return 0
}

// achsenGewichte rechnet die Gewichte für n Quellpunkte auf m Zielpunkte. Beim Verkleinern wird der Kern um n/m
// verbreitert (flächentreu); Quellpunkte außerhalb fallen weg, die übrigen Gewichte werden auf 1 normiert.
func achsenGewichte(n, m int) gewichte {
	skala := float64(n) / float64(m)
	breite := max(1, skala)
	reichweite := 2 * breite
	g := gewichte{start: make([]int, m), w: make([][]float32, m)}
	for i := range m {
		mitte := (float64(i)+0.5)*skala - 0.5
		von := max(0, int(math.Ceil(mitte-reichweite)))
		bis := min(n-1, int(math.Floor(mitte+reichweite)))
		ws := make([]float32, 0, max(0, bis-von+1))
		var summe float64
		for j := von; j <= bis; j++ {
			w := catmullRom((float64(j) - mitte) / breite)
			ws = append(ws, float32(w))
			summe += w
		}
		if summe != 0 {
			for k := range ws {
				ws[k] = float32(float64(ws[k]) / summe)
			}
		}
		g.start[i], g.w[i] = von, ws
	}
	return g
}

// skalierenCR rechnet b mit Catmull-Rom auf g um, vormultipliziert (der durchsichtige Spalt färbt nicht ab), in
// waagerechten Bändern des Ziels auf höchstens kerne Kernen.
func skalierenCR(b *image.NRGBA, g image.Point, kerne int) *image.NRGBA {
	return skalierenCRBand(b, g, kerne, skalierBand)
}

// skalierenCRBand ist skalierenCR mit dem Zwischenpuffer bandBytes je Band (Tests prüfen damit die Bitgleichheit).
func skalierenCRBand(b *image.NRGBA, g image.Point, kerne, bandBytes int) *image.NRGBA {
	q := b.Bounds()
	gx, gy := achsenGewichte(q.Dx(), g.X), achsenGewichte(q.Dy(), g.Y)
	z := image.NewNRGBA(image.Rectangle{Max: g})
	// Zeilen je Band: Der Puffer hält die Quellzeilen des Bands, waagerecht schon auf Zielbreite gerechnet (16 Byte je
	// Pixel). Quellzeilen je Zielzeile = Quellhöhe / Zielhöhe, dazu die Reichweite des Kerns an beiden Rändern.
	zeilenJe := float64(q.Dy()) / float64(g.Y)
	rand := 4 * max(1, zeilenJe)
	puffer := float64(max(1, bandBytes/(16*g.X)))
	band := max(1, int((puffer-rand)/zeilenJe))
	baender := (g.Y + band - 1) / band
	arbeit := make(chan int, baender)
	for i := range baender {
		arbeit <- i
	}
	close(arbeit)
	var wg sync.WaitGroup
	for range max(1, min(kerne, baender)) {
		wg.Go(func() {
			var tmp []float32
			for i := range arbeit {
				tmp = skalierBandCR(b, z, gx, gy, i*band, min(g.Y, (i+1)*band), tmp)
			}
		})
	}
	wg.Wait()
	return z
}

// skalierBandCR rechnet die Zielzeilen [y0, y1): erst waagerecht die gebrauchten Quellzeilen in tmp, dann senkrecht.
// tmp wird wiederverwendet und zurückgegeben.
func skalierBandCR(b, z *image.NRGBA, gx, gy gewichte, y0, y1 int, tmp []float32) []float32 {
	q := b.Bounds()
	w := z.Bounds().Dx()
	von, bis := gy.start[y0], gy.start[y0]
	for y := y0; y < y1; y++ {
		von = min(von, gy.start[y])
		bis = max(bis, gy.start[y]+len(gy.w[y]))
	}
	n := (bis - von) * w * 4
	if cap(tmp) < n {
		tmp = make([]float32, n)
	}
	tmp = tmp[:n]
	for sy := von; sy < bis; sy++ {
		o := b.PixOffset(q.Min.X, q.Min.Y+sy)
		zeile := b.Pix[o : o+4*q.Dx()]
		aus := tmp[(sy-von)*w*4 : (sy-von+1)*w*4]
		for x := range w {
			var r, gg, bl, a float32
			s := gx.start[x]
			for k, f := range gx.w[x] {
				p := zeile[4*(s+k) : 4*(s+k)+4]
				pa := float32(p[3]) * f
				r += float32(p[0]) * pa
				gg += float32(p[1]) * pa
				bl += float32(p[2]) * pa
				a += pa
			}
			aus[4*x], aus[4*x+1], aus[4*x+2], aus[4*x+3] = r/255, gg/255, bl/255, a
		}
	}
	for y := y0; y < y1; y++ {
		s := gy.start[y] - von
		ziel := z.Pix[y*z.Stride : y*z.Stride+4*w]
		for x := range w {
			var r, gg, bl, a float32
			for k, f := range gy.w[y] {
				i := ((s+k)*w + x) * 4
				r += tmp[i] * f
				gg += tmp[i+1] * f
				bl += tmp[i+2] * f
				a += tmp[i+3] * f
			}
			setzeVormultipliziert(ziel[4*x:4*x+4], r, gg, bl, a)
		}
	}
	return tmp
}

// setzeVormultipliziert schreibt ein vormultipliziertes Pixel (Kanäle 0 bis 255) als NRGBA: Alpha auf 0 … 255, jede
// Farbe auf 0 … Alpha begrenzt (Catmull-Rom schwingt über), dann entmultipliziert und gerundet.
func setzeVormultipliziert(p []uint8, r, g, b, a float32) {
	a = min(255, max(0, a))
	ab := uint8(a + 0.5)
	if ab == 0 {
		p[0], p[1], p[2], p[3] = 0, 0, 0, 0
		return
	}
	f := 255 / a
	p[0] = uint8(min(255, max(0, min(r, a))*f) + 0.5)
	p[1] = uint8(min(255, max(0, min(g, a))*f) + 0.5)
	p[2] = uint8(min(255, max(0, min(b, a))*f) + 0.5)
	p[3] = ab
}
