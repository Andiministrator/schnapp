// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"strings"

	"github.com/Andiministrator/schnapp/internal/document"
)

// spotlight schreibt einen Kasten mit Aussen (ADR-0053 Punkt 8) als <g> mit den Angaben des Kastens und s:aussen:
// darin die abgedunkelte Fläche als <path> (Rahmen des Originals mit dem Umriss als Loch, Füllregel evenodd; der Umriss
// liegt ganz im äußeren Ring, so gleicht das der Regel nonzero des Renderers) und der Rand wie bei einem Kasten ohne
// Füllung, ohne eigene Angaben.
func (s *schreiber) spotlight(d *document.Dokument, o document.Kasten) {
	b := o.Bereich
	s.WriteString(`<g`)
	s.attr("s:typ", "kasten")
	s.ebene(o.Ebenenwerte())
	s.attr("s:bereich", punkt(b.Min)+" "+punkt(b.Max))
	s.attr("s:strich", strich(o.Strich))
	s.attr("s:fuellung", farbeHex(o.Fuellung))
	s.attr("s:eckradius", zahl(o.Eckradius))
	s.kastenForm(o)
	s.strichart(o.Strich)
	s.attr("s:aussen", "true")
	s.WriteString(`>`)
	// Im Export verrät ein heller Bereich, der ganz weggeschnitten oder weggestaucht ist, weder Lage noch Rand: nur die
	// gleichmäßige Abdunklung, wie der Renderer sie zeigt (F-1107, wie F-66 und F-842).
	hw := 0.0 // nur ein sichtbarer Rand reicht über den Bereich hinaus (F-1111)
	if o.Strich.Breite > 0 && o.Strich.Farbe.A > 0 {
		hw = o.Strich.Breite/2 + 1
	}
	verborgen := !s.rundlauf && !d.Sichtbar(document.Rechteck{Min: b.Min.Minus(document.Pt(hw, hw)),
		Max: b.Max.Plus(document.Pt(hw, hw))})
	if o.Fuellung.A > 0 {
		g := d.OriginalGroesse()
		rahmen := document.R(document.Pt(0, 0), document.Pt(float64(g.X), float64(g.Y)))
		s.WriteString(`<path`)
		if verborgen {
			s.attr("d", spotlightPfad(rahmen, document.Kasten{Bereich: document.R(rahmen.Min, rahmen.Min)}))
		} else {
			s.attr("d", spotlightPfad(rahmen, o))
		}
		s.farbeSVG("fill", o.Fuellung)
		s.attr("fill-rule", "evenodd")
		s.WriteString(`/>`)
	}
	if o.Strich.Breite > 0 && o.Strich.Farbe.A > 0 && !verborgen {
		// Der Rand als gewöhnlicher Kasten ohne Füllung und ohne Ebene (die trägt das <g>), ohne s:-Angaben: Er ist
		// Darstellung, kein zweites Objekt.
		rand := o
		rand.Aussen, rand.Ebene = false, document.Ebene{}
		rand.Fuellung.A = 0
		innen := *s
		innen.Builder = strings.Builder{}
		innen.ohneAngaben = true
		innen.schattenID = ""
		innen.kasten(rand)
		s.WriteString(innen.String())
	}
	s.WriteString(`</g>`)
}

// spotlightPfad ist die Fläche eines Spotlights als SVG-Pfad: der Rahmen r, vereint mit dem Bereich, und der Umriss
// (Rechteck, Rechteck mit Bögen oder Ellipse aus zwei Bögen). Ohne Fläche des Bereichs nur der Rahmen.
func spotlightPfad(r document.Rechteck, o document.Kasten) string {
	b := document.R(o.Bereich.Min, o.Bereich.Max)
	a := r.Vereint(b)
	var p strings.Builder
	p.WriteString("M" + punkt(a.Min) + " H" + zahl(a.Max.X) + " V" + zahl(a.Max.Y) + " H" + zahl(a.Min.X) + " Z")
	if b.Breite() <= 0 || b.Hoehe() <= 0 {
		return p.String()
	}
	if o.Ellipse() {
		rx, ry := b.Breite()/2, b.Hoehe()/2
		cy := b.Min.Y + ry
		bogen := " A" + zahl(rx) + " " + zahl(ry) + " 0 1 0 "
		p.WriteString(" M" + punkt(document.Pt(b.Min.X, cy)) + bogen + punkt(document.Pt(b.Max.X, cy)) + bogen +
			punkt(document.Pt(b.Min.X, cy)) + " Z")
		return p.String()
	}
	rad := document.WirksamerEckradius(o.Eckradius, b.Breite(), b.Hoehe())
	if rad == 0 {
		p.WriteString(" M" + punkt(b.Min) + " H" + zahl(b.Max.X) + " V" + zahl(b.Max.Y) + " H" + zahl(b.Min.X) + " Z")
		return p.String()
	}
	bogen := func(x, y float64) string {
		return " A" + zahl(rad) + " " + zahl(rad) + " 0 0 1 " + punkt(document.Pt(x, y))
	}
	p.WriteString(" M" + punkt(document.Pt(b.Min.X+rad, b.Min.Y)) + " H" + zahl(b.Max.X-rad) + bogen(b.Max.X, b.Min.Y+rad) +
		" V" + zahl(b.Max.Y-rad) + bogen(b.Max.X-rad, b.Max.Y) + " H" + zahl(b.Min.X+rad) + bogen(b.Min.X, b.Max.Y-rad) +
		" V" + zahl(b.Min.Y+rad) + bogen(b.Min.X+rad, b.Min.Y) + " Z")
	return p.String()
}
