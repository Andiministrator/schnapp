// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"github.com/Andiministrator/schnapp/internal/document"
)

// Drehung eines Objekts im SVG (ADR-0062 Punkt 4, Nachtrag 1; docs/format.md §8.12): die Angabe s:drehung (Grad im
// Uhrzeigersinn um die Mitte des ungedrehten Rahmens) an kasten, text, nummer und stempel, ab Version 11. Die Daten
// (s:bereich, s:ort, s:mitte, s:spitze) bleiben ungedreht bzw. im Original; die Darstellung steht ungedreht in einer
// inneren Gruppe mit transform="rotate(W CX CY)". Die Gruppe ist eine eigene, damit ein Schatten (filter am äußeren
// Element) in Bildrichtung fällt und nicht mitdreht (ADR-0062 Punkt 2).

// versionDrehung ist die erste Formatversion mit s:drehung (ADR-0062 Nachtrag 1).
const versionDrehung = 11

// hatDrehung meldet, ob eines der Objekte gedreht ist (Version 11).
func hatDrehung(objekte []document.Objekt) bool {
	for _, o := range objekte {
		if !document.DrehungVon(o).Null() {
			return true
		}
	}
	return false
}

// drehungAttr schreibt s:drehung, wenn o gedreht ist (Angabe am äußeren Element).
func (s *schreiber) drehungAttr(o document.Objekt) {
	if dr := document.DrehungVon(o); !dr.Null() {
		s.attr("s:drehung", zahl(dr.Winkel))
	}
}

// drehungAuf öffnet die Gruppe der gedrehten Darstellung von o (nichts, wenn o nicht gedreht ist) und liefert die
// Funktion, die sie schließt.
func (s *schreiber) drehungAuf(o document.Objekt) func() {
	dr := document.DrehungVon(o)
	if dr.Null() {
		return func() {}
	}
	s.WriteString(`<g`)
	s.attr("transform", "rotate("+zahl(dr.Winkel)+" "+zahl(dr.Mitte.X)+" "+zahl(dr.Mitte.Y)+")")
	s.WriteString(`>`)
	return func() { s.WriteString(`</g>`) }
}

// kastenGedreht schreibt einen gedrehten Kasten: die Daten am äußeren <g>, darin die Darstellung des ungedrehten
// Kastens (ohne Angaben und ohne Ebene, die trägt das äußere Element) in der gedrehten Gruppe.
func (s *schreiber) kastenGedreht(o document.Kasten) {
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
	s.drehungAttr(o)
	s.WriteString(`>`)
	zu := s.drehungAuf(o)
	l := document.Lokal(o).(document.Kasten)
	l.Ebene = document.Ebene{}
	vorher := s.ohneAngaben
	s.ohneAngaben = true
	s.kasten(l)
	s.ohneAngaben = vorher
	zu()
	s.WriteString(`</g>`)
}

// leseDrehung liest s:drehung an o (ab Version 11; davor übergangen). Ein Wert, der keine Zahl ist, nicht endlich ist
// oder außerhalb (−180, 180] liegt, ist beschädigt; gültige Werte werden auf 1/100 Grad gerundet (NormDrehung). Am
// Spotlight gilt keine Drehung (ADR-0062 Punkt 1), dort wird sie übergangen.
func (l *leser) leseDrehung(o document.Objekt) document.Objekt {
	v, da := l.a["drehung"]
	if !da || l.version < versionDrehung {
		return o
	}
	w, ok := parseZahl(v)
	if !ok || !document.DrehungGueltig(w) { // ±Inf liegt außerhalb
		l.fehler("s:drehung ungültig: %q", v)
		return o
	}
	if neu, ok := document.MitDrehung(o, w); ok {
		return neu
	}
	return o
}
