// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"

	"gioui.org/layout"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/i18n"
)

// mehrLeiste ist das Kästchen „More options“ am Ende des Werkzeug-Abschnitts der rechten Leiste (ADR-0031 Nachtrag 18,
// Karte #371): Es blendet die seltenen Einstellungen des Werkzeugs ein (Strichart, Spitze am Anfang, Ausrichtung,
// feste Breite, Form der Lupe; Unterstrichen/Durchgestrichen seit Karte #447 immer). Der Zustand gehört dem Werkzeug und steht in tools.ini.
type mehrLeiste struct {
	knopf  widget.Clickable
	rahmen image.Rectangle // Lage beim letzten Zeichnen (Inhaltskoordinaten der Leiste), leer: nicht gezeigt
}

// mehrOptionenAuswerten verarbeitet einen Klick auf das Kästchen; es ist Bedienung, kein Bearbeiten, und wirkt daher
// auch während des Speicherns.
func (e *editor) mehrOptionenAuswerten(gtx layout.Context) {
	// Nicht hinter der Übersicht F1 (wie die Überschriften, F-1323; Kritik 03.12. K-6).
	if e.mehr.knopf.Clicked(gtx) && !e.mehr.rahmen.Empty() && !e.hilfeOffen {
		e.s.SchalteMehrOptionen()
	}
}

// zeichneMehrOptionen zeichnet die Zeile „[ ] More options“ bei y und liefert das neue y.
func (e *editor) zeichneMehrOptionen(gtx layout.Context, x, y, breite int, an bool) int {
	hoch := gtx.Dp(26)
	q := gtx.Dp(18)
	kr := image.Rect(x, y+(hoch-q)/2, x+q, y+(hoch-q)/2+q)
	zeichneKaestchen(gtx, kr, an)
	e.seiteText(gtx, i18n.T("More options"), 13, farbeText, image.Pt(kr.Max.X+gtx.Dp(8), y+gtx.Dp(4)),
		breite-q-gtx.Dp(8), 1)
	e.mehr.rahmen = image.Rect(x, y, x+breite, y+hoch)
	seiteKnopf(gtx, &e.mehr.knopf, e.mehr.rahmen)
	return y + hoch + gtx.Dp(6)
}
