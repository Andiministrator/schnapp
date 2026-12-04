// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"fmt"
	"image"
	"math"
)

// Naht ist eine Stauch-Naht in der Ansicht (ADR-0023 Punkt 6): bei Zeilen eine waagrechte Linie in Höhe Lage (dort
// fehlen Zeilen), sonst eine senkrechte bei x = Lage. Lage in Pixeln der Ansicht.
type Naht struct {
	Zeilen bool
	Lage   int
}

// Form, Maße und Schichten der Kante an einer Naht stehen in kante.go (ADR-0023 Nachtrag 6).

// KantenReferenz ist die kurze Seite der Ansicht, bis zu der die Kante in den Grundmaßen bleibt (Faktor 1).
const KantenReferenz = 1080

// KantenFaktor ist der ganzzahlige Faktor der Kantenmaße für ein Bild der Größe g: max(1, kurze Seite / 1080),
// ganzzahlig geteilt (F-173). So bleibt die Kante bei HiDPI-Aufnahmen und kleinem Zoom erkennbar.
func KantenFaktor(g image.Point) int { return max(1, min(g.X, g.Y)/KantenReferenz) }

// KantenFaktor ist der Kantenfaktor des Dokuments (ADR-0023 Nachtrag 2 und 4): der Faktor nach der Größe des
// **Originals** (Nachtrag 2: eine gestauchte 4K-Aufnahme behält ihre Pixeldichte), gedeckelt durch die kurze Seite der
// **aktuellen Ansicht** (Nachtrag 4, F-226): Die Bandhöhe (2·KantenBandHalb) bleibt höchstens ein Viertel der kurzen
// Ansichtsseite, mindestens aber bei Faktor 1. Eine 8K-Aufnahme, die auf 300×80 zugeschnitten wird, trägt so kein
// ±64-Pixel-Band auf 80 Pixeln Höhe. Renderer, SVG-Export, Editor und Trefferweite holen den Wert von hier. Mit der
// halben Bandhöhe 16 (Nachtrag 7; vorher 11) ist der Teiler 128.
func (d *Dokument) KantenFaktor() int {
	kurz := min(d.abbX.groesse(), d.abbY.groesse())
	return min(KantenFaktor(d.original.Rect.Size()), max(1, kurz/(8*KantenBandHalb)))
}

// OriginalGroesse liefert die Größe des unbeschnittenen Originals, ohne es zu kopieren (anders als Original).
func (d *Dokument) OriginalGroesse() image.Point { return d.original.Rect.Size() }

// Naehte liefert die Stauch-Nähte der Ansicht, je Achse nach Lage sortiert. Eine Naht am Rand der Ansicht (der
// Streifen schließt an den Zuschnitt an) zählt nicht, mehrere Streifen an derselben Stelle ergeben eine Naht.
func (d *Dokument) Naehte() []Naht {
	var res []Naht
	for _, zeilen := range []bool{false, true} {
		m := d.abbX
		if zeilen {
			m = d.abbY
		}
		g, letzte := m.groesse(), -1
		for i, w := range m.weg {
			lage := w[0] - m.von - m.kum[i]
			if lage <= 0 || lage >= g || lage == letzte {
				continue
			}
			res = append(res, Naht{Zeilen: zeilen, Lage: lage})
			letzte = lage
		}
	}
	return res
}

// ObjektSichtbar meldet, ob o in die Ansicht reicht (ADR-0023 Punkt 7): Sichtbar für seine Reichweite (bei Text und
// Nummer die echte Tinte der Glyphen, F-181). Ein Objekt, für das es nicht gilt, liegt ganz im Verborgenen (außerhalb
// des Zuschnitts, ganz in einem Streifen oder neben dem Bild); Editor, Renderer, SVG-Export, Trefferprüfung und der
// Zähler der verborgenen Beschriftungen lassen es aus.
//
// Gedreht (ADR-0062) zählt das gedrehte Viereck der Reichweite des ungedrehten Objekts, nicht dessen achsparallele Hülle:
// Ragt nur eine leere Ecke der Hülle ins Bild, ist nichts sichtbar, und der SVG-Export schreibt das Objekt nicht (F-1373,
// Kritik #324 B-4). Bei der Nummer liegt der Kreis um die Drehmitte in diesem Viereck.
func (d *Dokument) ObjektSichtbar(o Objekt) bool {
	if dr := DrehungVon(o); !dr.Null() {
		return d.rechteckSichtbar(Reichweite(Lokal(o)), dr)
	}
	return d.Sichtbar(Reichweite(o))
}

// Reichweite ist die Fläche, die Renderer, Editor und SVG von o zeichnen (Original), knapp nach oben abgeschätzt.
// Text: die echte Tinte der Glyphen in Go Regular (textTinte, F-181) plus 1 Pixel Kantenglättung, mit Hintergrund
// zusätzlich dessen Fläche (Grenzen); ohne Tinte (nur Leerraum) und ohne Hintergrund der Ort. Nummer: der Kreis
// (Grenzen) und die Tinte der Ziffern in Go Bold (nummerTinte) — Ziffern können breiter sein als der Kreis. Pfeil: das
// Dreieck der Spitze (Ecken wie beim Zeichnen) plus halbe Strichbreite und 1 Pixel. Nur wenn die Schrift nicht zu laden ist, gilt die alte grobe Schätzung (schaetzung).
//
// Gedreht (ADR-0062) ist es das achsparallele Rechteck um die gedrehte Reichweite des ungedrehten Objekts; bei der
// Nummer dreht der Kreis in sich, nur die Ziffern zählen gedreht.
func Reichweite(o Objekt) Rechteck {
	if dr := DrehungVon(o); !dr.Null() {
		if n, ok := o.(Nummer); ok {
			l := n
			l.Drehung = 0
			kreis := Rechteck{Min: n.Mitte.Minus(Pt(n.Radius, n.Radius)), Max: n.Mitte.Plus(Pt(n.Radius, n.Radius))}
			r := kreis.Vereint(dr.Huelle(reichweiteOhneRand(l)))
			if b := RandBreite(o); b > 0 {
				r = Rechteck{Min: r.Min.Minus(Pt(b, b)), Max: r.Max.Plus(Pt(b, b))}
			}
			return r
		}
		return dr.Huelle(Reichweite(Lokal(o)))
	}
	r := reichweiteOhneRand(o)
	// Der Rand liegt außen um die Gestalt (ADR-0021 Nachtrag 31 Punkt 4).
	if b := RandBreite(o); b > 0 {
		if t, ok := o.(Text); ok { // ohne Füllung umgibt der Rand das leere Schild, nicht nur die Tinte
			r = r.Vereint(t.Huelle())
		}
		r = Rechteck{Min: r.Min.Minus(Pt(b, b)), Max: r.Max.Plus(Pt(b, b))}
	}
	return r
}

// reichweiteOhneRand ist Reichweite ohne den Rand.
func reichweiteOhneRand(o Objekt) Rechteck {
	g := o.Grenzen()
	switch v := o.(type) {
	case Text:
		r := textReichweite(v, g)
		if v.Spitze != nil {
			// Dreieck der Sprechblase (Füllung oder Schenkel samt Linienbreite) und 1 Pixel Reserve; die Spitze liegt immer
			// in der Hülle, das Dreieck innerhalb von ihr (ADR-0021 Nachtrag 13 Punkt 4).
			h := v.Huelle()
			rand := v.SchenkelBreite()/2 + 1
			r = r.Vereint(Rechteck{Min: h.Min.Minus(Pt(rand, rand)), Max: h.Max.Plus(Pt(rand, rand))})
		}
		return r
	case Nummer:
		r, ok, geschaetzt := nummerTinte(v)
		switch {
		case geschaetzt:
			return schaetzung(v, g)
		case ok:
			return g.Vereint(r)
		}
		return g
	case Kasten:
		if v.Aussen { // Spotlight: die Füllung reicht über das ganze Bild (ADR-0053 Punkt 4)
			return Rechteck{Min: Pt(-MaxKoordinate, -MaxKoordinate), Max: Pt(MaxKoordinate, MaxKoordinate)}
		}
	case Stempel: // der Bereich und 1 Pixel für die Kantenglättung (ADR-0052 Punkt 5)
		return Rechteck{Min: g.Min.Minus(Pt(1, 1)), Max: g.Max.Plus(Pt(1, 1))}
	case Vieleck: // Strich samt Gehrung (Grenzen) und 1 Pixel für die Kantenglättung (ADR-0065 Punkt 2)
		return Rechteck{Min: g.Min.Minus(Pt(1, 1)), Max: g.Max.Plus(Pt(1, 1))}
	case Freihand: // Hülle um die halbe Breite (Grenzen) und 1 Pixel für die Kantenglättung (ADR-0049 Punkt 2)
		return Rechteck{Min: g.Min.Minus(Pt(1, 1)), Max: g.Max.Plus(Pt(1, 1))}
	case Pfeil:
		// Schaft und Köpfe genau wie Renderer und SVG (Pfeil.Form, ADR-0021 Nachtrag 19), dazu 1 Pixel Reserve für die
		// Kantenglättung.
		h := v.Form().Huelle(v.Strich.Breite)
		return g.Vereint(Rechteck{Min: h.Min.Minus(Pt(1, 1)), Max: h.Max.Plus(Pt(1, 1))})
	}
	return g
}

// textReichweite ist die Reichweite eines Texts ohne Spitze (g = Grenzen): die Tinte der Glyphen, mit Hintergrund dazu
// das Schild, ohne Tinte und Hintergrund der Ort.
func textReichweite(v Text, g Rechteck) Rechteck {
	r, ok, geschaetzt := textTinte(v)
	switch {
	case geschaetzt:
		r = schaetzung(v, g)
	case !ok:
		r = Rechteck{Min: v.Ort, Max: v.Ort}
	}
	if !geschaetzt && v.Hintergrund.A > 0 {
		r = r.Vereint(g)
	}
	return r
}

// TextSichtbar trennt für einen Text, was davon in die Ansicht reicht (F-692, ADR-0021 Nachtrag 14): schrift meldet, ob
// Glyphen oder Schild sichtbar sind (Reichweite ohne Spitze), dreieck, ob das Dreieck einer Sprechblase sichtbar ist
// (Spitzendreieck samt halber Schenkelbreite und 1 Pixel; bei der Gedankenblase einer ihrer Kreise). Ohne Spitze oder
// ohne Dreieck bzw. Kreise ist dreieck false. Der
// SVG-Export schreibt den Text nur bei schrift, das Dreieck allein ohne Text, und lässt das Objekt bei keinem von
// beiden weg: Ein Text, dessen Glyphen und Schild nirgends sichtbar sind, steht nicht im Klartext in der Datei (F-181).
// Reichweite (Huelle samt Spitze) bleibt für Treffer, Auswahl und Ebenen-Zwischenbild.
//
// Gedreht (ADR-0062 Punkt 3) prüft sie das gedrehte Rechteck der Tinte bzw. des Schilds, die gedrehten Teile des
// Körpers, das gedrehte Dreieck und die gedrehten Kreise gegen die sichtbaren Rechtecke, nicht deren Hülle: Ein ganz
// verborgener gedrehter Text steht so nicht im Klartext in der Datei.
func (d *Dokument) TextSichtbar(t Text) (schrift, dreieck bool) {
	dr := DrehungVon(t)
	l := t.lokal()
	if l.rundeForm() && l.Hintergrund.A > 0 {
		// Runde Blase (F-1069): die Tinte, dazu der Körper selbst, nicht sein Rahmen — dessen Ecken liegen außerhalb.
		ohne := l
		ohne.Hintergrund.A = 0
		schrift = d.rechteckSichtbar(textReichweite(ohne, l.lokalGrenzen()), dr) || d.koerperSichtbar(t)
	} else {
		schrift = d.rechteckSichtbar(textReichweite(l, l.lokalGrenzen()), dr)
	}
	// Spitze am Gezeichneten selbst (um den Rand geweitet), nicht an ihrem Rechteck: dessen leere Ecken brächten
	// Dreieck oder Kreise in den Export, obwohl nichts von ihnen zu sehen ist (F-1083, F-1085). Ohne Füllung zählt
	// nur der Strich: die Schenkel bzw. der Ring der Kreise (F-1084).
	// Rand: ohne Füllung die halbe Schenkelbreite plus 1 px Kantenglättung, mit Füllung (kein Strich) nur die
	// Kantenglättung (F-1088).
	gefuellt := t.Hintergrund.A > 0
	rand := t.SchenkelBreite()/2 + 1
	if gefuellt {
		rand = 1
	}
	if a, sp, b, ok := l.Spitzendreieck(); ok {
		dreieck = d.dreieckSichtbar(dr.Gedreht(a), dr.Gedreht(sp), dr.Gedreht(b), gefuellt, rand)
	} else if kreise, _ := l.Gedankenkreise(); len(kreise) > 0 {
		// Gedankenblase: die Kreise der Spitze gelten wie das Dreieck (ADR-0051 Nachtrag 3).
		for _, k := range kreise {
			innen := -1.0
			if !gefuellt {
				innen = k.Radius - rand
			}
			if d.kreisSichtbar(dr.Gedreht(k.Mitte), k.Radius+rand, innen) {
				dreieck = true
				break
			}
		}
	}
	return schrift, dreieck
}

// sichtbareRechtecke ruft f für jedes sichtbare Rechteck (senkrechter mal waagerechter Abschnitt), das r schneidet,
// bis f true liefert; das Ergebnis ist, ob f je true lieferte.
func (d *Dokument) sichtbareRechtecke(r Rechteck, f func(Rechteck) bool) bool {
	ys := d.abbY.abschnitte(r.Min.Y, r.Max.Y)
	for _, x := range d.abbX.abschnitte(r.Min.X, r.Max.X) {
		for _, y := range ys {
			if f(Rechteck{Min: Pt(float64(x.a), float64(y.a)), Max: Pt(float64(x.b), float64(y.b))}) {
				return true
			}
		}
	}
	return false
}

// kreisSichtbar meldet, ob der Ring um m zwischen den Radien innen und aussen einen sichtbaren Bereich mit positiver
// Fläche schneidet (innen < 0: die ganze Scheibe): Der nächste Punkt eines sichtbaren Rechtecks liegt näher als aussen
// und sein fernster weiter als innen.
func (d *Dokument) kreisSichtbar(m Punkt, aussen, innen float64) bool {
	return d.sichtbareRechtecke(Rechteck{Min: m.Minus(Pt(aussen, aussen)), Max: m.Plus(Pt(aussen, aussen))},
		func(r Rechteck) bool {
			nah := math.Hypot(math.Max(0, math.Max(r.Min.X-m.X, m.X-r.Max.X)), math.Max(0, math.Max(r.Min.Y-m.Y, m.Y-r.Max.Y)))
			fern := math.Hypot(math.Max(math.Abs(r.Min.X-m.X), math.Abs(r.Max.X-m.X)),
				math.Max(math.Abs(r.Min.Y-m.Y), math.Abs(r.Max.Y-m.Y)))
			return nah < aussen && fern > innen
		})
}

// dreieckSichtbar meldet, ob das Dreieck a, sp, b (gefüllt) bzw. seine Schenkel a–sp, sp–b (ohne Füllung), um rand
// geweitet, einen sichtbaren Bereich mit positiver Fläche schneidet (F-1085).
func (d *Dokument) dreieckSichtbar(a, sp, b Punkt, gefuellt bool, rand float64) bool {
	h := Rechteck{Min: a, Max: a}.Vereint(Rechteck{Min: sp, Max: sp}).Vereint(Rechteck{Min: b, Max: b})
	strecken := [][2]Punkt{{a, sp}, {sp, b}}
	if gefuellt {
		strecken = append(strecken, [2]Punkt{b, a})
	}
	return d.sichtbareRechtecke(Rechteck{Min: h.Min.Minus(Pt(rand, rand)), Max: h.Max.Plus(Pt(rand, rand))},
		func(r Rechteck) bool {
			if gefuellt && imVieleck([]Punkt{a, sp, b}, Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)) {
				return true
			}
			for _, st := range strecken {
				if abstandStreckeRechteck(st[0], st[1], r) < rand {
					return true
				}
			}
			return false
		})
}

// abstandStreckeRechteck ist der kleinste Abstand der Strecke pq zum Rechteck r (0, wenn sie es berührt oder schneidet).
func abstandStreckeRechteck(p, q Punkt, r Rechteck) float64 {
	if r.Enthaelt(p) || r.Enthaelt(q) {
		return 0
	}
	ecken := []Punkt{r.Min, Pt(r.Max.X, r.Min.Y), r.Max, Pt(r.Min.X, r.Max.Y)}
	for i := range ecken {
		if streckenSchneiden(p, q, ecken[i], ecken[(i+1)%4]) {
			return 0
		}
	}
	best := math.Inf(1)
	for _, e := range ecken {
		best = math.Min(best, abstandZumUmriss([]Punkt{p, q}, e))
	}
	for _, e := range []Punkt{p, q} {
		best = math.Min(best, math.Hypot(math.Max(0, math.Max(r.Min.X-e.X, e.X-r.Max.X)),
			math.Max(0, math.Max(r.Min.Y-e.Y, e.Y-r.Max.Y))))
	}
	return best
}

// streckenSchneiden meldet, ob sich die Strecken ab und cd schneiden oder berühren.
func streckenSchneiden(a, b, c, d Punkt) bool {
	kreuz := func(o, p, q Punkt) float64 { return (p.X-o.X)*(q.Y-o.Y) - (p.Y-o.Y)*(q.X-o.X) }
	d1, d2, d3, d4 := kreuz(c, d, a), kreuz(c, d, b), kreuz(a, b, c), kreuz(a, b, d)
	return ((d1 >= 0) != (d2 >= 0) || d1 == 0 || d2 == 0) && ((d3 >= 0) != (d4 >= 0) || d3 == 0 || d4 == 0) &&
		!(d1 == 0 && d2 == 0) // gleiche Gerade: über Endpunkte und Ecken abgedeckt
}

// NurSpitzeSichtbar meldet, ob von einer Sprechblase t nur noch die Spitze in der Ansicht liegt: Schrift und Schild sind
// weggeschnitten oder ganz in einem Streifen. Renderer und Editor zeichnen dann nur das Dreieck (bzw. die Schenkel),
// nie die Zeilen: sonst stünde ein weggestauchter Text, starr am Anker gesetzt, hinter der Naht im Bild (F-735), wie
// der SVG-Export ihn seit F-692 weglässt. Ein Text ohne Spitze fällt dort ohnehin über ObjektSichtbar weg.
func (d *Dokument) NurSpitzeSichtbar(t Text) bool {
	if t.Spitze == nil {
		return false
	}
	schrift, _ := d.TextSichtbar(t)
	return !schrift
}

// schaetzung ist die grobe obere Schranke für Text und Nummer ohne Schrift (sollte nie gebraucht werden): Text je
// Zeichen höchstens 1,1 Schriftgrad (Tabulator vier Zeichen), Glyphen bis 0,25 Schriftgrad links und rechts über, von
// 0,2 Schriftgrad über der Zeile bis 0,3 unter der letzten Grundlinie; Nummer die Ziffernbox des Renderers (halbe
// Breite Grad·(0,4·Stellen + 1), Grad 1,2·Radius).
func schaetzung(o Objekt, g Rechteck) Rechteck {
	switch v := o.(type) {
	case Text:
		zeilen, laengste, akt := 1, 0, 0
		for _, r := range v.Inhalt {
			switch r {
			case '\n':
				zeilen++
				akt = 0
				continue
			case '\t':
				akt += 4
			default:
				akt++
			}
			laengste = max(laengste, akt)
		}
		s := v.Schriftgrad
		// 1 Pixel Reserve rundum: ein Obermaß auch für Zeichen wie U+2044 und U+21A8, deren Tinte weiter reicht.
		return g.Vereint(Rechteck{Min: v.Ort.Minus(Punkt{0.25*s + 1, 0.2*s + 1}),
			Max: v.Ort.Plus(Punkt{(1.1*float64(laengste)+0.25)*s + 1, s*(1+1.3*float64(zeilen-1)) + 0.3*s + 1})})
	case Nummer:
		grad := 1.2 * v.Radius
		halb := grad * (0.4*float64(len(fmt.Sprint(v.Wert))) + 1)
		return g.Vereint(Rechteck{Min: v.Mitte.Minus(Punkt{halb, grad}), Max: v.Mitte.Plus(Punkt{halb, grad})})
	}
	return g
}

// Sichtbar meldet, ob das Rechteck r (Original) mit positiver Überdeckung in einen sichtbaren Teil der Ansicht reicht
// (Regel aus F-66): je Achse schneidet es einen Bereich zwischen Zuschnittkante und Streifen.
func (d *Dokument) Sichtbar(r Rechteck) bool {
	return d.abbX.sichtbar(r.Min.X, r.Max.X) && d.abbY.sichtbar(r.Min.Y, r.Max.Y)
}

// sichtbar meldet, ob [lo, hi] einen sichtbaren Bereich [a, b) der Achse schneidet (lo < b und hi > a).
func (m abbildung) sichtbar(lo, hi float64) bool {
	trifft := func(a, b int) bool { return a < b && lo < float64(b) && hi > float64(a) }
	start := m.von
	for _, w := range m.weg {
		if trifft(start, w[0]) {
			return true
		}
		start = w[1]
	}
	return trifft(start, m.bis)
}
