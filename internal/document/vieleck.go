// SPDX-License-Identifier: GPL-3.0-or-later

package document

// Vielecke für Bereiche in Form (ADR-0063 Nachtrag 4, Karte #325 Teil b): Ein geschlossener Linienzug (Lasso, Ellipse
// als umschriebenes Vieleck) gilt nach der Windungszahl (nonzero) wie die Füllungen von Renderer und Gio. Ein Pixel
// gehört zum Vieleck, wenn seine Mitte darin liegt. Dieselbe Rechnung entscheidet beim Schwärzen in Form, welche Pixel
// des Originals überschrieben werden, und beim Kopieren, welche durchsichtig werden.

import (
	"cmp"
	"image"
	"math"
	"math/bits"
	"slices"
	"sort"
	"sync/atomic"
)

// MaxFormPunkte begrenzt die Punkte der Form einer Schwärzung (Schwaerzung.Form): ein Lasso hat höchstens 4096 Punkte
// (MaxFreihandPunkte), jede Naht, die eine Kante kreuzt, fügt beim Umrechnen ins Original zwei hinzu
// (VieleckZuOriginal). Mehr lehnt Schwaerzen ab; die Oberfläche sagt es (canvas.BereichZuKomplex).
const MaxFormPunkte = 1 << 16

// VieleckHuelle ist der umgebende Rahmen der Punkte (leer ohne Punkte).
func VieleckHuelle(pts []Punkt) Rechteck {
	if len(pts) == 0 {
		return Rechteck{}
	}
	r := Rechteck{Min: pts[0], Max: pts[0]}
	for _, p := range pts[1:] {
		r = r.Vereint(Rechteck{Min: p, Max: p})
	}
	return r
}

// VieleckEnthaelt meldet, ob p im geschlossenen Vieleck pts liegt (Windungszahl ungleich 0; Treffer, Zeiger).
func VieleckEnthaelt(pts []Punkt, p Punkt) bool {
	w := 0
	for i := range pts {
		a, b := pts[i], pts[(i+1)%len(pts)]
		if a.Y <= p.Y {
			if b.Y > p.Y && kreuz(a, b, p) > 0 {
				w++
			}
		} else if b.Y <= p.Y && kreuz(a, b, p) < 0 {
			w--
		}
	}
	return w != 0
}

// kreuz ist das Kreuzprodukt (b − a) × (p − a): positiv, wenn p links von a→b liegt (y nach unten: rechts im Bild).
func kreuz(a, b, p Punkt) float64 {
	return (b.X-a.X)*(p.Y-a.Y) - (p.X-a.X)*(b.Y-a.Y)
}

// VieleckZeilen ruft f für jede Zeile y von r mit jedem Lauf [x0, x1) von Pixeln, deren Mitte im Vieleck pts liegt
// (Windungszahl ungleich 0), beschnitten auf r; je Zeile von links nach rechts. Die Kanten werden einmal nach ihrer
// oberen Lage sortiert und zeilenweise als aktive Liste geführt: Kosten etwa Zeilen × aktive Kanten.
func VieleckZeilen(pts []Punkt, r image.Rectangle, f func(y, x0, x1 int)) {
	vieleckZeilen(pts, r, func(y, x0, x1 int) bool { f(y, x0, x1); return true })
}

// VieleckHatPixel meldet, ob im Vieleck pts eine Pixelmitte von r liegt; es hört beim ersten Lauf auf (F-1439: die
// Prüfung „leer?“ fuhr vorher alle Zeilen).
func VieleckHatPixel(pts []Punkt, r image.Rectangle) bool {
	da := false
	vieleckZeilen(pts, r, func(int, int, int) bool { da = true; return false })
	return da
}

// FormAufHundertstel ist eine Kopie der Form f mit jedem Punkt auf 1/100 px gerundet, wie sie Schwaerzen speichert
// (die Rettungskopie trägt sie verlustfrei). Prüfung und Anwenden sehen so dieselbe Form (F-1440).
func FormAufHundertstel(f []Punkt) []Punkt {
	g := make([]Punkt, len(f))
	for i, p := range f {
		g[i] = aufHundertstel(p)
	}
	return g
}

// VieleckAufwand schätzt die Arbeit einer Zeilenfahrt über das Vieleck pts: je nicht waagerechter Kante die Zahl der
// Zeilen, die sie überspannt (|Δy| + 1). So viele Kreuzungen rechnet VieleckZeilen über alle Zeilen; ein Zickzack über
// die ganze Höhe kostet Punkte × Höhe, eine gewöhnliche Form etwa zweimal die Höhe (F-1439). Dazu kommen die
// Vertauschungen der sortiert geführten Liste: sich kreuzende Kanten tauschen höchstens einmal, neue werden einmal
// eingereiht, zusammen höchstens Kanten² (F-1449). Kollineare Kanten kippen nur, wo die Gerade an einer Pixelgrenze
// liegt; dort deckelt zeilenTausch die Zeile auf die Kosten des Sortierens wie vor F-1449 (Kritik #440 K-1, gemessen
// kollinear 0,45 s statt 1,7 s vorher). Die Grenze rechnet so mit den Kreuzungen, das Sortieren je Zeile ist ein
// seltener Rest.
func VieleckAufwand(pts []Punkt) int64 {
	var a, kanten int64
	for i := range pts {
		p, q := pts[i], pts[(i+1)%len(pts)]
		if p.Y != q.Y && endlich(p.X, p.Y) && endlich(q.X, q.Y) {
			a += int64(math.Abs(q.Y-p.Y)) + 1
			kanten++
		}
	}
	return a + kanten*kanten
}

// vieleckZeilen ist VieleckZeilen; gibt f false zurück, endet die Fahrt.
func vieleckZeilen(pts []Punkt, r image.Rectangle, f func(y, x0, x1 int) bool) {
	if len(pts) < 3 || r.Empty() {
		return
	}
	type kante struct {
		y0, y1, x0, dx float64 // y0 < y1; x bei y0, Steigung dx/dy
		w              int     // +1 abwärts, −1 aufwärts
	}
	ks := make([]kante, 0, len(pts))
	for i := range pts {
		a, b := pts[i], pts[(i+1)%len(pts)]
		if a.Y == b.Y {
			continue // waagerecht: keine Kreuzung mit einer Zeilenmitte (halboffen gezählt)
		}
		w := 1
		if a.Y > b.Y {
			a, b, w = b, a, -1
		}
		ks = append(ks, kante{y0: a.Y, y1: b.Y, x0: a.X, dx: (b.X - a.X) / (b.Y - a.Y), w: w})
	}
	sort.Slice(ks, func(i, j int) bool { return ks[i].y0 < ks[j].y0 })
	type kreuzung struct {
		g float64 // Pixelgrenze ceil(x − 0,5): der erste Pixel, dessen Mitte rechts der Kreuzung liegt
		w int
		k int // Stelle in ks
	}
	// kr ist die aktive Liste, sortiert geführt (F-1449): Jede Zeile rechnet die Kreuzungen in der Reihenfolge der
	// vorigen Zeile neu und sortiert durch Einfügen nach. Das kostet die Kreuzungen plus die Vertauschungen; zwei gerade
	// Kanten tauschen ihre Reihenfolge höchstens einmal, eine neue Kante wird einmal eingereiht. Vorher sortierte jede
	// Zeile von vorn (k log k), ein Zickzack mit ungeordneten Kreuzungen kostete an der Grenze von annotate rund das
	// Neunfache des Gezählten.
	//
	// Geordnet wird nach der Pixelgrenze g, nicht nach x: g ist in x monoton, und zwischen Kreuzungen mit gleichem g
	// liegt keine Pixelmitte; ihre Folge ändert die Läufe nicht, die Windungszahl danach ist dieselbe. Kollineare,
	// sich überdeckende Kanten haben x, die nur im Rundungsrauschen verschieden sind und je Zeile anders kippen
	// (Kritik #440 K-1: 10,6 s statt 1,9 s), aber fast immer dasselbe g (auch genau an Pixelgrenzen gemessen ohne
	// Mehrkosten, Verify #440/#441). Als Sicherung sortiert eine Zeile mit mehr als zeilenTausch(k) Vertauschungen von vorn
	// (höchstens so teuer wie vorher, k log k); sie greift etwa in der ersten Zeile eines Ausschnitts, unter dem viele
	// Kanten in anderer Folge als ihrer Lage begonnen haben (TestVieleckZeilenRueckfallGreift).
	var kr []kreuzung
	naechste := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		yc := float64(y) + 0.5
		for naechste < len(ks) && ks[naechste].y0 <= yc {
			kr = append(kr, kreuzung{k: naechste, w: ks[naechste].w})
			naechste++
		}
		n := 0
		for _, c := range kr {
			k := ks[c.k]
			if k.y1 <= yc {
				continue // vorbei: fällt aus der Liste
			}
			x := k.x0 + (yc-k.y0)*k.dx // derselbe Ausdruck wie vor F-1449, dann dieselbe Grenze
			c.g = math.Ceil(x - 0.5)
			kr[n] = c
			n++
		}
		kr = kr[:n]
		if len(kr) < 2 {
			continue
		}
		// Einfügen; cmp.Less ordnet NaN wie cmp.Compare zuerst.
		grenze, tausch := zeilenTausch(len(kr)), 0
	einfuegen:
		for i := 1; i < len(kr); i++ {
			for j := i; j > 0 && cmp.Less(kr[j].g, kr[j-1].g); j-- {
				kr[j], kr[j-1] = kr[j-1], kr[j]
				if tausch++; tausch > grenze {
					zeilenRueckfaelle.Add(1)
					slices.SortFunc(kr, func(a, b kreuzung) int { return cmp.Compare(a.g, b.g) })
					break einfuegen
				}
			}
		}
		w := 0
		for i := 0; i+1 < len(kr); i++ {
			w += kr[i].w
			if w == 0 {
				continue
			}
			// Pixel x mit Mitte x+0,5 in [x der Kreuzung i, x der Kreuzung i+1)
			x0 := int(kr[i].g)
			x1 := int(kr[i+1].g)
			x0, x1 = max(x0, r.Min.X), min(x1, r.Max.X)
			if x0 < x1 && !f(y, x0, x1) {
				return
			}
		}
	}
}

// zeilenRueckfaelle zählt die Zeilen, die nach zeilenTausch von vorn sortierten (nur für Tests: Verify #440/#441 V-1,
// ohne Zähler überlebte „Rückfall nie“). Typischer Auslöser ist die erste Zeile eines Ausschnitts, unter dem viele
// Kanten schon begonnen haben: Sie kommen in der Folge ihres Beginns, nicht ihrer Lage.
var zeilenRueckfaelle atomic.Int64

// zeilenTausch ist die Zahl der Vertauschungen, nach der eine Zeile mit k Kreuzungen von vorn sortiert: etwa so viele,
// wie das Sortieren selbst kostet (k · log₂ k), mindestens 64.
func zeilenTausch(k int) int { return max(64, k*bits.Len(uint(k))) }

// VieleckPixel ist der Rahmen der Pixel, deren Mitte im Rahmen der Punkte liegen kann (nach außen gerundet).
func VieleckPixel(pts []Punkt) image.Rectangle {
	h := VieleckHuelle(pts)
	return image.Rect(int(math.Floor(h.Min.X)), int(math.Floor(h.Min.Y)), int(math.Ceil(h.Max.X)), int(math.Ceil(h.Max.Y)))
}

// EllipsenVieleck ist ein Vieleck, das die Ellipse im Rahmen r ganz enthält (umschrieben): Ein regelmäßiges n-Eck um
// den Einheitskreis, affin auf die Ellipse abgebildet, umschließt sie; n so, dass es höchstens 0,05 px über sie
// hinausreicht (ADR-0063 Nachtrag 4). Schwärzen in Form überschreibt so jedes Pixel, dessen Mitte in der Ellipse liegt,
// und höchstens wenig mehr — nie weniger. Zusätzlich 0,01 px nach außen gegen das Runden auf Hundertstel.
func EllipsenVieleck(r Rechteck) []Punkt {
	rx, ry := r.Breite()/2, r.Hoehe()/2
	if rx <= 0 || ry <= 0 {
		return nil
	}
	cx, cy := r.Min.X+rx, r.Min.Y+ry
	// Abstand umschriebenes n-Eck zum Kreis: R(1/cos(π/n) − 1) ≈ R(π/n)²/2 ≤ 0,05 → n ≥ π·√(10R).
	n := int(math.Ceil(math.Pi * math.Sqrt(10*math.Max(rx, ry))))
	n = max(16, min(MaxFreihandPunkte, n))
	f := 1 / math.Cos(math.Pi/float64(n))
	ax, ay := rx*f+0.01, ry*f+0.01
	pts := make([]Punkt, n)
	for i := range pts {
		t := 2 * math.Pi * float64(i) / float64(n)
		pts[i] = Pt(cx+ax*math.Cos(t), cy+ay*math.Sin(t))
	}
	// Auf den Rahmen beschnitten: Das umschriebene Vieleck ragt an den Scheiteln über r hinaus; liegt eine Kante von r
	// auf einer Naht, reichte es sonst über sie und nähme den verborgenen Streifen mit (Kritik #325 Teil b, F-1418).
	// Jede Pixelmitte in der Ellipse liegt in r, die Deckung bleibt. Nach außen auf Hundertstel gerundet, weil Schwaerzen
	// die Form auf Hundertstel rundet: sonst fiele eine Kante knapp hinter einer Pixelmitte vor sie.
	ab := func(v float64) float64 { return math.Floor(v*100) / 100 }
	auf := func(v float64) float64 { // eine Kante, die nicht auf einer ganzen Zahl (möglicher Naht) liegt, 0,01 hinaus:
		w := math.Ceil(v*100) / 100 // eine Pixelmitte genau auf ihr (Zoom 2, x,5) zählt zur Ellipse (Verify V-2)
		if w != math.Floor(w) {
			w += 0.01
		}
		return w
	}
	return clipVieleck(pts, Rechteck{Min: Pt(ab(r.Min.X), ab(r.Min.Y)), Max: Pt(auf(r.Max.X), auf(r.Max.Y))})
}

// VieleckZuOriginal rechnet das geschlossene Vieleck pts der Ansicht ins Original um (ADR-0063 Nachtrag 4). Die
// Abbildung ist je Achse eine stückweise Verschiebung mit Sprüngen an den Nähten; jede Kante, die eine Naht kreuzt (oder
// an ihr endet), bekommt dort zwei Punkte: die Lage vor und die nach dem verborgenen Streifen. So ist jedes sichtbare
// Stück des Vielecks im Original genau die Verschiebung des gezeigten, und die verborgenen Streifen dazwischen gehören
// dazu, soweit das Vieleck über die Naht reicht (wie beim Rechteck, F-1412). Ohne Nähte ist es nur die Verschiebung
// um den Zuschnitt.
func (d *Dokument) VieleckZuOriginal(pts []Punkt) []Punkt {
	if len(pts) < 3 {
		return slices.Clone(pts)
	}
	x := nahtEinfuegen(pts, d.abbX, false)
	return nahtEinfuegen(x, d.abbY, true)
}

// nahtEinfuegen bildet die Achse (zeilen: y) der Punkte über m ab und setzt an jeder Naht, die eine Kante kreuzt oder
// berührt, die Lage vor und nach dem Streifen ein. Die andere Achse bleibt (ist sie schon abgebildet, liegt jede Kante
// in einem Stück der anderen Achse oder läuft parallel zu ihr, dort ist das Teilen genau).
func nahtEinfuegen(pts []Punkt, m abbildung, zeilen bool) []Punkt {
	wert := func(p Punkt) float64 {
		if zeilen {
			return p.Y
		}
		return p.X
	}
	setze := func(p Punkt, v float64) Punkt {
		if zeilen {
			p.Y = v
		} else {
			p.X = v
		}
		return p
	}
	// Nähte in der Ansicht: e_i = weg[i][0] − kum[i] − von; links davon gilt weg[i][0], rechts (und auf ihr) weg[i][1].
	naehte := make([]float64, len(m.weg))
	for i, w := range m.weg {
		naehte[i] = float64(w[0] - m.kum[i] - m.von)
	}
	links := func(v float64) float64 { // linksseitiger Grenzwert (vor dem Streifen)
		k := sort.Search(len(naehte), func(i int) bool { return v <= naehte[i] })
		return v + float64(m.von) + float64(m.kum[k])
	}
	rechts := m.zuOriginal // auf der Naht: nach dem Streifen
	// bild ist die Abbildung eines Punkts auf der Seite, von der die Kante kommt bzw. zu der sie geht (nach). Läuft die
	// Kante auf der Naht entlang (nach == v), entscheidet der andere Nachbar (sonst): Ein Vieleck, das links an der
	// Naht endet, bleibt vor dem Streifen und nimmt ihn nicht mit (F-1418).
	bild := func(v, nach, sonst float64) float64 {
		switch {
		case nach < v:
			return links(v)
		case nach > v:
			return rechts(v)
		case sonst < v:
			return links(v)
		}
		return rechts(v)
	}
	if len(naehte) == 0 {
		aus := make([]Punkt, len(pts))
		for i, p := range pts {
			aus[i] = setze(p, rechts(wert(p)))
		}
		return aus
	}
	aus := make([]Punkt, 0, len(pts)+4)
	n := len(pts)
	for i := range n {
		vor, p, nach := pts[(i+n-1)%n], pts[i], pts[(i+1)%n]
		v := wert(p)
		// Ankunft aus Richtung vor, Abfahrt in Richtung nach: liegt p auf einer Naht, unterscheiden sich beide.
		// Liegen Nachbarn ebenfalls auf v (mehrere Ecken in Folge auf der Naht), entscheiden die ersten Punkte davor
		// bzw. danach, die nicht auf v liegen (Verify #325 Teil b V-1, F-1418).
		wv, wn := wert(vor), wert(nach)
		for k := 2; wv == v && k < n; k++ {
			wv = wert(pts[(i+n-k)%n])
		}
		for k := 2; wn == v && k < n; k++ {
			wn = wert(pts[(i+k)%n])
		}
		an, ab := bild(v, wv, wn), bild(v, wn, wv)
		aus = append(aus, setze(p, an))
		if ab != an {
			aus = append(aus, setze(p, ab))
		}
		// Nähte echt zwischen p und nach (in Laufrichtung).
		a, b := v, wert(nach)
		if a == b {
			continue
		}
		lo, hi := min(a, b), max(a, b)
		i0 := sort.Search(len(naehte), func(i int) bool { return naehte[i] > lo })
		i1 := sort.Search(len(naehte), func(i int) bool { return naehte[i] >= hi })
		idx := make([]int, 0, max(0, i1-i0))
		for j := i0; j < i1; j++ {
			idx = append(idx, j)
		}
		if b < a {
			slices.Reverse(idx)
		}
		for _, j := range idx {
			e := naehte[j]
			t := (e - a) / (b - a)
			q := p.Plus(nach.Minus(p).Mal(t))
			l, r := links(e), rechts(e)
			if b > a {
				aus = append(aus, setze(q, l), setze(q, r))
			} else {
				aus = append(aus, setze(q, r), setze(q, l))
			}
		}
	}
	return aus
}
