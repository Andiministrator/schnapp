// SPDX-License-Identifier: GPL-3.0-or-later

package render

import "github.com/Andiministrator/schnapp/internal/document"

// spotlight zeichnet ein Spotlight (ADR-0053): die Füllung außerhalb des Umrisses über das ganze Bild, je sichtbarem
// Bereich und darauf beschnitten (Punkt 3), dann den Rand wie bei einem Kasten ohne Füllung. Die Punkte des Umrisses
// zählen im Trockenlauf wie bei der Ellipse, die Füllung über ihre Fläche (fuelle).
func (z zeichner) spotlight(v document.Kasten) error {
	if v.Fuellung.A > 0 {
		umriss := document.KastenUmriss(v)
		z.ellipsenKosten(len(umriss))
		flaeche := document.SpotlightFlaeche(z.leinwandRahmen(), umriss)
		for _, st := range z.d.Stuecke(document.Reichweite(v)) {
			zs, ok := z.aufStueck(st)
			if !ok {
				continue
			}
			zs.gerichtet = true // der Umriss ist ein Loch (SpotlightFlaeche)
			polys := make([][]document.Punkt, len(flaeche))
			for i, ring := range flaeche {
				polys[i] = make([]document.Punkt, len(ring))
				for j, p := range ring {
					polys[i][j] = p.Plus(st.Versatz)
				}
			}
			zs.fuelle(polys, nil, v.Fuellung)
		}
	}
	rand := v
	rand.Aussen = false
	rand.Fuellung.A = 0
	return z.objekt(rand)
}
