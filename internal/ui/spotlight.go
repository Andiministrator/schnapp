// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/Andiministrator/schnapp/internal/document"
)

// zeichneSpotlightFlaeche zeichnet die abgedunkelte Fläche eines Spotlights (ADR-0053 Punkt 3): dieselbe Fläche wie der
// Renderer (document.SpotlightFlaeche über dem Rahmen des Originals), der Umriss in Gegenrichtung als Loch; Gio füllt
// nach der Windungszahl wie der Renderer. Je sichtbarem Bereich abgespielt und darauf beschnitten; in der Vorschau
// der Ebenenliste einmal.
func (e *editor) zeichneSpotlightFlaeche(gtx layout.Context, v document.Kasten, an func(document.Punkt) f32.Point,
	vorschau bool) {
	if v.Fuellung.A == 0 {
		return
	}
	g := e.s.D.OriginalGroesse()
	flaeche := document.SpotlightFlaeche(document.R(document.Pt(0, 0), document.Pt(float64(g.X), float64(g.Y))),
		document.KastenUmriss(v))
	e.jeStueck(gtx, document.Reichweite(v), 0, an, vorschau, func(abb func(document.Punkt) f32.Point) {
		var pfad clip.Path
		pfad.Begin(gtx.Ops)
		for _, ring := range flaeche {
			for i, p := range ring {
				if i == 0 {
					pfad.MoveTo(abb(p))
				} else {
					pfad.LineTo(abb(p))
				}
			}
			pfad.Close()
		}
		paint.FillShape(gtx.Ops, v.Fuellung, clip.Outline{Path: pfad.End()}.Op())
	})
}
