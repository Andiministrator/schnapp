// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"gioui.org/f32"
	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/render"
)

// zeichneRand zeichnet den Rand von o unter das Objekt (ADR-0021 Nachtrag 31 Punkt 2): dieselben Teile wie der Renderer
// (render.ZerlegeRand) als ein Pfad in der Randfarbe — gleich herum, Gio füllt nach der Windungszahl, eine Deckung —,
// je sichtbarem Bereich und darauf beschnitten wie das Objekt (Punkt 5). Freihand-Striche merken ihren Rand mit dem
// Strich (freihandmerker.go) und kommen hier nicht vorbei.
func (e *editor) zeichneRand(gtx layout.Context, o document.Objekt, an func(document.Punkt) f32.Point, vorschau bool) {
	if _, ok := o.(document.Freihand); ok {
		return
	}
	nurSpitze := false
	if t, ok := o.(document.Text); ok && !vorschau {
		nurSpitze = e.s.D.NurSpitzeSichtbar(t)
	}
	// Gedreht (ADR-0062 Punkt 3): zerlegt im ungedrehten Rahmen wie im Renderer, jeder Punkt danach gedreht.
	rz := render.ZerlegeRand(document.Lokal(o), nurSpitze)
	if rz.Leer() {
		return
	}
	dr := document.DrehungVon(o)
	e.jeStueck(gtx, dr.Huelle(rz.Huelle), 1, an, vorschau, func(abb func(document.Punkt) f32.Point) {
		fuelleRand(gtx, rz, func(p document.Punkt) f32.Point { return abb(dr.Gedreht(p)) })
	})
}

// fuelleRand füllt Teile und Kreise der Zerlegung rz (Original, über abb abgebildet) als einen Pfad: Kreise als
// Vielecke wie im Renderer, damit ein halbdurchsichtiger Rand auch dort einmal deckt, wo eine Scheibe einen Teil
// überlappt (Kappe am freien Ende eines Pfeils, Punkt eines gepunkteten Strichs).
func fuelleRand(gtx layout.Context, rz render.RandZerlegung, abb func(document.Punkt) f32.Point) {
	fuelleTeile(gtx, rz.AlleTeile(), rz.Farbe, abb)
}
