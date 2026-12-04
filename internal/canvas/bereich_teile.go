// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

// Mehrteilige Bereiche (ADR-0063 Punkt 2, Teil c, Nachtrag 7): Strg beim Aufziehen fügt einen Teil zum stehenden Bereich
// hinzu; der Bereich ist dann die Vereinigung seiner Teile. Schwärzen braucht dafür eine Form im Original, die genau die
// Pixel der Vereinigung trägt (vereinigungImOriginal), und die Mindestgröße fürs Verpixeln und Weichzeichnen misst an
// der Form (formStaerke, F-1415).

import (
	"image"
	"math"
	"slices"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ganzePixel ist der Rahmen r nach außen auf ganze Pixel gerundet (nicht begrenzt).
func ganzePixel(r document.Rechteck) image.Rectangle {
	return image.Rect(int(math.Floor(r.Min.X)), int(math.Floor(r.Min.Y)), int(math.Ceil(r.Max.X)), int(math.Ceil(r.Max.Y)))
}

// bereichFormMerker hält die Form des zuletzt gefragten mehrteiligen Bereichs im Original: Leiste und Menüs fragen in
// jedem Bild, ob Schwärzen geht (formPasst), und die Rechnung läuft über jedes Pixel des Rahmens. Sie gilt für denselben
// Bereich bei derselben Ansicht (Zuschnitt, Streifen, Größe der Ansicht).
type bereichFormMerker struct {
	ok  bool
	b   Bereich
	z   image.Rectangle
	st  []document.Streifen
	g   image.Point
	pts []document.Punkt
}

// vereinigungImOriginal ist die Form des mehrteiligen Bereichs b im Original (gemerkt, VereinigungImOriginal).
func (s *Sitzung) vereinigungImOriginal(b Bereich) []document.Punkt {
	m := &s.berFormMerker
	z, st, g := s.D.Zuschnitt(), s.D.Streifen(), s.D.Groesse()
	if m.ok && m.b.Gleich(b) && m.z == z && m.g == g && slices.Equal(m.st, st) {
		return m.pts
	}
	pts := VereinigungImOriginal(s.D, b)
	*m = bereichFormMerker{ok: true, b: b, z: z, st: st, g: g, pts: pts}
	return pts
}

// lauf ist ein Lauf [a, e) von Spalten des Originals.
type lauf struct{ a, e int }

// VereinigungImOriginal ist die Form des Bereichs b als Vieleck im Original (Teil c, Nachtrag 7): genau die Pixel, die
// b.PixelMaske in der Ansicht trägt (Rechteck-Teile mit jedem angeschnittenen Pixel wie das einfache Rechteck, Ellipse
// und Lasso mit den Pixeln, deren Mitte darin liegt), als Rechtecke ganzer Pixel des Originals. Ein Lauf der Ansicht,
// der über eine Naht reicht, nimmt den verborgenen Streifen dazwischen mit; ein Streifen zwischen zwei Zeilen gehört
// dazu, soweit beide Zeilen ihn bedecken (wie beim Rechteck, F-1412, und bei den Formen, Nachtrag 4). Endet ein Lauf an
// der Naht, bleibt der Streifen dahinter (F-1418).
//
// Die Rechtecke werden zu einem Vieleck (Windungszahl) verbunden: alle im selben Umlauf, jedes von seiner Ecke oben
// links aus, die Verbindungen hin zum nächsten und am Ende zurück auf demselben Weg, so heben sie sich auf. Da sich die
// Rechtecke nicht überlappen, ist jedes Pixel darin genau einmal umlaufen — kein Teil hebt einen anderen auf, wie es
// zwei verschieden umlaufene Lassos in einem Vieleck täten. Das Ergebnis ist nie nil (nil hieße beim Schwärzen „das
// ganze Rechteck“): ohne Pixel ein leeres Vieleck, das Schwaerzen ablehnt.
func VereinigungImOriginal(d *document.Dokument, b Bereich) []document.Punkt {
	pts := []document.Punkt{}
	px := ganzePixel(b.Rahmen).Intersect(image.Rectangle{Max: d.Groesse()})
	if px.Empty() {
		return pts
	}
	maske := b.PixelMaske(px)
	ox := func(x int) int { return int(math.Floor(d.ZuOriginal(document.Pt(float64(x)+0.5, 0.5)).X)) }
	oy := func(y int) int { return int(math.Floor(d.ZuOriginal(document.Pt(0.5, float64(y)+0.5)).Y)) }
	zeile := func(y int) []lauf {
		var l []lauf
		i := (y - px.Min.Y) * px.Dx()
		for x := px.Min.X; x < px.Max.X; {
			if !maske[i+x-px.Min.X] {
				x++
				continue
			}
			x0 := x
			for x < px.Max.X && maske[i+x-px.Min.X] {
				x++
			}
			l = append(l, lauf{ox(x0), ox(x-1) + 1})
		}
		return l
	}
	// Bänder [y0, y1) des Originals mit ihren Läufen, von oben nach unten.
	type band struct {
		y0, y1 int
		l      []lauf
	}
	var baender []band
	var vor []lauf
	for y := px.Min.Y; y < px.Max.Y; y++ {
		l, o := zeile(y), oy(y)
		if y > px.Min.Y {
			if ov := oy(y - 1); o > ov+1 { // verborgener Streifen zwischen den Zeilen
				if s := schnittLaeufe(vor, l); len(s) > 0 {
					baender = append(baender, band{ov + 1, o, s})
				}
			}
		}
		if len(l) > 0 {
			baender = append(baender, band{o, o + 1, l})
		}
		vor = l
	}
	// Läufe mit gleicher Spanne in anschließenden Bändern werden ein Rechteck.
	type rechteck struct{ x0, y0, x1, y1 int }
	var fertig []rechteck
	offen := map[lauf]int{} // Lauf → Stelle in fertig, solange er weiterläuft
	for _, bd := range baender {
		weiter := map[lauf]int{}
		for _, l := range bd.l {
			if i, ok := offen[l]; ok && fertig[i].y1 == bd.y0 {
				fertig[i].y1 = bd.y1
				weiter[l] = i
				continue
			}
			fertig = append(fertig, rechteck{l.a, bd.y0, l.e, bd.y1})
			weiter[l] = len(fertig) - 1
		}
		offen = weiter
	}
	if len(fertig) == 0 {
		return pts
	}
	pt := func(x, y int) document.Punkt { return document.Pt(float64(x), float64(y)) }
	pts = make([]document.Punkt, 0, 6*len(fertig))
	for _, r := range fertig {
		a := pt(r.x0, r.y0)
		pts = append(pts, a, pt(r.x1, r.y0), pt(r.x1, r.y1), pt(r.x0, r.y1), a)
	}
	for i := len(fertig) - 2; i >= 1; i-- { // zurück auf dem Weg der Verbindungen (zu fertig[0] schließt das Vieleck)
		pts = append(pts, pt(fertig[i].x0, fertig[i].y0))
	}
	return pts
}

// schnittLaeufe ist der Schnitt zweier geordneter, überlappungsfreier Lauflisten.
func schnittLaeufe(a, b []lauf) []lauf {
	var s []lauf
	for i, j := 0, 0; i < len(a) && j < len(b); {
		lo, hi := max(a[i].a, b[j].a), min(a[i].e, b[j].e)
		if lo < hi {
			s = append(s, lauf{lo, hi})
		}
		if a[i].e < b[j].e {
			i++
		} else {
			j++
		}
	}
	return s
}

// FormStaerkeAufwand ist die Arbeit, die formStaerke für b in der Art art kostet, in Einheiten der Kreuzungen von
// document.VieleckAufwand: die Maske und das größte Quadrat über den Bildanteil des Rahmens, je Pixel rund ein Achtel
// einer Kreuzung (gemessen: 36 Mpx 30 ms, 131 M Kreuzungen 1 s). 0, wenn formStaerke nicht rechnet (Rechteck,
// Schwärzen). --annotate zählt sie gegen MaxFormAufwand, auch für Einträge, die später leer sind (F-1459).
func FormStaerkeAufwand(d *document.Dokument, b Bereich, art SchwaerzArt) int64 {
	if art == SchwaerzSchwarz || b.Form == BereichRechteck && !b.Mehrteilig() {
		return 0
	}
	px := ganzePixel(b.Rahmen).Intersect(d.BildInAnsicht())
	if px.Empty() {
		return 0
	}
	return int64(px.Dx()) * int64(px.Dy()) / 8
}

// formStaerke prüft die Mindestgröße fürs Verpixeln und Weichzeichnen an der Form des Bereichs b statt an seinem
// Rahmen (F-1415, Nachtrag 7): Passt in die Pixel der Form (im Bildanteil der Ansicht) kein Quadrat von
// document.MinBlock Pixeln, wird geschwärzt (ersatz); beim Verpixeln braucht der große Block ein Quadrat seiner Größe,
// sonst gilt der kleine. sw und ersatz kommen von SchwaerzBereich (gemessen am Rahmen).
func formStaerke(d *document.Dokument, b Bereich, sw document.Schwaerzung, ersatz bool) (document.Schwaerzung, bool) {
	if ersatz || sw.Block == 0 && sw.Weich == 0 { // schon Schwarz
		return sw, ersatz
	}
	px := ganzePixel(b.Rahmen).Intersect(d.BildInAnsicht())
	st := 0
	if !px.Empty() {
		st = quadratStaerke(b.PixelMaske(px), px.Dx(), VerpixelnBlock)
	}
	switch {
	case st < document.MinBlock:
		return document.Schwaerzung{Farbe: Schwaerzfarbe}, true
	case sw.Block > document.MinBlock && st < sw.Block:
		sw.Block = document.MinBlock
	}
	return sw, false
}

// quadratStaerke ist die Seite des größten Quadrats aus wahren Zellen der Maske m (Zeilen der Breite w), höchstens
// grenze.
func quadratStaerke(m []bool, w, grenze int) int {
	if w <= 0 {
		return 0
	}
	vor, akt := make([]int, w), make([]int, w)
	best := 0
	for y := range len(m) / w {
		for x := range w {
			if !m[y*w+x] {
				akt[x] = 0
				continue
			}
			v := 1
			if x > 0 && y > 0 {
				v = min(vor[x], akt[x-1], vor[x-1]) + 1
			}
			akt[x] = min(v, grenze)
			if best = max(best, akt[x]); best >= grenze {
				return grenze
			}
		}
		vor, akt = akt, vor
	}
	return best
}
