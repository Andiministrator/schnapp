// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import "github.com/Andiministrator/schnapp/internal/document"

// Freihand als Fläche im SVG (ADR-0063 Nachtrag 4; docs/format.md §8.9): s:flaeche="true" an freihand, ab Version 12.
// Die Punkte (s:punkte) sind dann ein geschlossenes Vieleck, gefüllt in der Farbe von s:strich nach der Windungszahl,
// ohne Strich. Älteren Lesern ist die Angabe unbekannt; sie zeigten einen offenen Strich, darum Version 12.

// versionFlaeche ist die erste Formatversion mit s:flaeche an freihand.
const versionFlaeche = 12

// hatFlaeche meldet, ob eines der Objekte eine Freihand-Fläche ist (Version 12).
func hatFlaeche(objekte []document.Objekt) bool {
	for _, o := range objekte {
		if f, ok := o.(document.Freihand); ok && f.Flaeche {
			return true
		}
	}
	return false
}

// flaecheDarstellung zeichnet die Fläche für Betrachter: ein geschlossener Pfad, gefüllt nach der Windungszahl.
func (s *schreiber) flaecheDarstellung(o document.Freihand) {
	s.WriteString(`<path`)
	s.attr("d", freihandPfad(o.Punkte())+"z")
	s.farbeSVG("fill", o.Strich.Farbe)
	s.attr("fill-rule", "nonzero")
	s.attr("stroke", "none")
	s.WriteString(`/>`)
}

// leseFlaeche setzt die Fläche an f nach s:flaeche (ab Version 12; davor übergangen). Nur "true" gilt; ein anderer Wert
// ist beschädigt. Eine Fläche mit weniger als drei Punkten oder mit Rand lehnt document beim Prüfen ab.
func (l *leser) leseFlaeche(f document.Freihand) document.Freihand {
	v, da := l.a["flaeche"]
	if !da || l.version < versionFlaeche {
		return f
	}
	if v != "true" {
		l.fehler("s:flaeche %q", v)
		return f
	}
	f.Flaeche = true
	return f
}
