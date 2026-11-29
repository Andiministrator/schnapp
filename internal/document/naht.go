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
func (d *Dokument) ObjektSichtbar(o Objekt) bool { return d.Sichtbar(Reichweite(o)) }

// Reichweite ist die Fläche, die Renderer, Editor und SVG von o zeichnen (Original), knapp nach oben abgeschätzt.
// Text: die echte Tinte der Glyphen in Go Regular (textTinte, F-181) plus 1 Pixel Kantenglättung, mit Hintergrund
// zusätzlich dessen Fläche (Grenzen); ohne Tinte (nur Leerraum) und ohne Hintergrund der Ort. Nummer: der Kreis
// (Grenzen) und die Tinte der Ziffern in Go Bold (nummerTinte) — Ziffern können breiter sein als der Kreis. Pfeil: das
// Dreieck der Spitze (Ecken wie beim Zeichnen) plus halbe Strichbreite und 1 Pixel. Nur wenn die Schrift nicht zu laden ist, gilt die alte grobe Schätzung (schaetzung).
func Reichweite(o Objekt) Rechteck {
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
func (d *Dokument) TextSichtbar(t Text) (schrift, dreieck bool) {
	if t.rundeForm() && t.Hintergrund.A > 0 {
		// Runde Blase (F-1069): die Tinte, dazu der Körper selbst, nicht sein Rahmen — dessen Ecken liegen außerhalb.
		ohne := t
		ohne.Hintergrund.A = 0
		schrift = d.Sichtbar(textReichweite(ohne, t.Grenzen())) || d.koerperSichtbar(t)
	} else {
		schrift = d.Sichtbar(textReichweite(t, t.Grenzen()))
	}
	rand := t.SchenkelBreite()/2 + 1
	if a, sp, b, ok := t.Spitzendreieck(); ok {
		r := Rechteck{Min: a, Max: a}.Vereint(Rechteck{Min: sp, Max: sp}).Vereint(Rechteck{Min: b, Max: b})
		dreieck = d.Sichtbar(Rechteck{Min: r.Min.Minus(Pt(rand, rand)), Max: r.Max.Plus(Pt(rand, rand))})
	} else if kreise, _ := t.Gedankenkreise(); len(kreise) > 0 {
		// Gedankenblase: die Kreise der Spitze gelten wie das Dreieck (ADR-0051 Nachtrag 3).
		// Am Kreis selbst (um den Rand geweitet), nicht an seinem Rechteck: dessen leere Ecken brächten die Kreise in
		// den Export, obwohl nichts von ihnen zu sehen ist (F-1083).
		for _, k := range kreise {
			if d.kreisSichtbar(k.Mitte, k.Radius+rand) {
				dreieck = true
				break
			}
		}
	}
	return schrift, dreieck
}

// kreisSichtbar meldet, ob die Scheibe um m mit Radius r einen sichtbaren Bereich mit positiver Fläche schneidet: Ihr
// Abstand zu einem sichtbaren Rechteck (senkrechter mal waagerechter Abschnitt) ist kleiner als r.
func (d *Dokument) kreisSichtbar(m Punkt, r float64) bool {
	ys := d.abbY.abschnitte(m.Y-r, m.Y+r)
	for _, x := range d.abbX.abschnitte(m.X-r, m.X+r) {
		dx := math.Max(0, math.Max(float64(x.a)-m.X, m.X-float64(x.b)))
		for _, y := range ys {
			dy := math.Max(0, math.Max(float64(y.a)-m.Y, m.Y-float64(y.b)))
			if math.Hypot(dx, dy) < r {
				return true
			}
		}
	}
	return false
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
