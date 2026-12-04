// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"strings"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Vieleck im SVG (ADR-0065 Punkt 6, docs/format.md §8.13): Objekttyp s:typ="vieleck" mit s:ecken (dieselbe Schreibweise
// wie s:punkte der Freihand: der erste Punkt absolut, die übrigen als Abstand zum Vorgänger, in Hundertsteln), s:strich,
// s:strichart und s:fuellung. Ein neuer Objekttyp braucht eine neue Version (§11 Regel 2): ab Version 13; in jeder
// älteren ist er unbekannt und die Datei beschädigt.

// versionVieleck ist die erste Formatversion mit dem Objekttyp „vieleck“.
const versionVieleck = 13

// hatVieleck meldet, ob eines der Objekte ein Vieleck ist (Version 13).
func hatVieleck(objekte []document.Objekt) bool {
	for _, o := range objekte {
		if _, ok := o.(document.Vieleck); ok {
			return true
		}
	}
	return false
}

// vieleck schreibt das Vieleck o: Angaben am <g>, darin die Darstellung (Fläche und Strich).
func (s *schreiber) vieleck(o document.Vieleck) {
	s.WriteString(`<g`)
	s.attr("s:typ", "vieleck")
	s.ebene(o.Ebenenwerte())
	s.attr("s:ecken", strings.Join(punkteRelativ(o.Punkte()), " "))
	s.attr("s:strich", strich(o.Strich))
	s.strichart(o.Strich)
	s.attr("s:fuellung", farbeHex(o.Fuellung))
	s.WriteString(`>`)
	s.vieleckDarstellung(o)
	s.WriteString(`</g>`)
}

// vieleckDarstellung zeichnet das Vieleck für Betrachter: ein geschlossener Pfad, gefüllt nach der Windungszahl, mit
// eckigem Strich (Gehrung bis 4, darüber abgeschrägt, wie der Renderer). Gemustert schreibt der Export die Stücke
// ausdrücklich (ADR-0021 Nachtrag 25), die Arbeitsdatei eine Näherung über stroke-dasharray.
func (s *schreiber) vieleckDarstellung(o document.Vieleck) {
	d := freihandPfad(o.Punkte()) + "Z"
	strichDa := o.Strich.Breite > 0 && o.Strich.Farbe.A > 0
	muster := strichDa && o.Strich.Art != document.StrichVoll && !s.rundlauf
	s.WriteString(`<path`)
	s.attr("d", d)
	if o.Fuellung.A > 0 {
		s.farbeSVG("fill", o.Fuellung)
		s.attr("fill-rule", "nonzero")
	} else {
		s.attr("fill", "none")
	}
	if strichDa && !muster {
		s.farbeSVG("stroke", o.Strich.Farbe)
		s.attr("stroke-width", zahl(o.Strich.Breite))
		s.attr("stroke-linejoin", "miter")
		s.attr("stroke-miterlimit", zahl(document.VieleckGehrungsGrenze))
		s.strichNaeherung(o.Strich, false)
	} else {
		s.attr("stroke", "none")
	}
	s.WriteString(`/>`)
	if muster {
		m := document.VieleckAbschnitte(o.Punkte(), o.Strich.Art, o.Strich.Breite)
		if m.Ersatz { // zu viele Stücke: voll (F-840)
			s.WriteString(`<path`)
			s.attr("d", d)
			s.attr("fill", "none")
			s.farbeSVG("stroke", o.Strich.Farbe)
			s.attr("stroke-width", zahl(o.Strich.Breite))
			s.attr("stroke-linejoin", "miter")
			s.attr("stroke-miterlimit", zahl(document.VieleckGehrungsGrenze))
			s.WriteString(`/>`)
			return
		}
		s.musterSVGMit(m, o.Strich.Breite, o.Strich.Farbe, "miter")
	}
}

// leseVieleck liest ein Vieleck (ab Version 13; die Version prüft leseSVG vorher).
func (l *leser) leseVieleck() document.Vieleck {
	return document.NeuesVieleck(l.punkteZahl("ecken", 3, document.MaxVieleckEcken), l.strichMitArt("strich"),
		l.farbe("fuellung"))
}
