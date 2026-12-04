// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"github.com/Andiministrator/schnapp/internal/document"
)

// Vieleck (ADR-0065 Punkt 2): Füllung nach der Windungszahl im Umriss der Ecken, Strich als überlappungsfreie Teile
// eines geschlossenen Linienzugs mit Gehrung (zerlegeLinieMit, eckig), gemustert je Seite mit halbem Strich bzw. Punkt
// an jeder Ecke (document.VieleckAbschnitte). Renderer, Editor und die Vorschau der Ebenenliste füllen dieselben Teile.

// ZerlegeVieleck zerlegt den Strich s um die Ecken eines Vielecks (Original).
func ZerlegeVieleck(ecken []document.Punkt, s document.Strich) StrichZerlegung {
	hw := s.Breite / 2
	if s.Art != document.StrichVoll && hw > 0 {
		m := document.VieleckAbschnitte(ecken, s.Art, s.Breite)
		if !m.Ersatz {
			sz := zerlegungAus(musterLinieMit(m, hw, true), hw)
			sz.Suche = document.VieleckGehrungsGrenze*hw + 1
			return sz
		}
	}
	sz := zerlegungAus(zerlegeLinieMit(ecken, true, hw, true, true), hw)
	sz.Suche = document.VieleckGehrungsGrenze*hw + 1 // die Spitze der Gehrung reicht so weit über den Eckpunkt
	return sz
}

// vieleck zeichnet v je sichtbarem Bereich: erst die Füllung, dann den Strich. Ecken und Teile zählen im Aufwand wie
// bei der Ellipse (F-1023).
func (z zeichner) vieleck(v document.Vieleck) {
	pts := v.Punkte()
	if len(pts) < 3 {
		return
	}
	z.ellipsenKosten(len(pts))
	if v.Fuellung.A > 0 {
		z.jeStueck(huelleVon(pts, 1), func(zs zeichner, abb func(document.Punkt) document.Punkt) {
			q := make([]document.Punkt, len(pts))
			for i, p := range pts {
				q[i] = abb(p)
			}
			zs.fuelle([][]document.Punkt{q}, nil, v.Fuellung)
		})
	}
	if v.Strich.Breite > 0 && v.Strich.Farbe.A > 0 {
		sz := ZerlegeVieleck(pts, v.Strich)
		z.ellipsenKosten(len(sz.Teile))
		z.strichJeStueckMit(sz.ls, v.Strich, sz.Suche)
	}
}
