// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"fmt"
	"image"
	"math"

	"gioui.org/layout"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/i18n"
)

// breitenLeiste ist das Kästchen „Fixed width“ der rechten Leiste (ADR-0021 Nachtrag 30 Punkt 5): Bei einem gewählten
// Text macht es ihn zum Textfeld mit der Breite seines Blocks oder wieder zu freiem Text, je ein Rückgängig-Schritt.
type breitenLeiste struct {
	knopf  widget.Clickable
	rahmen image.Rectangle // Lage beim letzten Zeichnen (Inhaltskoordinaten der Leiste), leer: nicht gezeigt
}

// festeBreiteAuswerten verarbeitet einen Klick auf das Kästchen; während des Speicherns ruht das Bearbeiten.
func (e *editor) festeBreiteAuswerten(gtx layout.Context) {
	if e.feld.knopf.Clicked(gtx) && e.seiteAn() {
		e.s.SchalteFesteBreite()
	}
}

// zeichneFesteBreite zeichnet die Zeile „[ ] Fixed width: 230 px“ bei y und liefert das neue y.
func (e *editor) zeichneFesteBreite(gtx layout.Context, x, y, breite int) int {
	hoch := gtx.Dp(26)
	q := gtx.Dp(18)
	kr := image.Rect(x, y+(hoch-q)/2, x+q, y+(hoch-q)/2+q)
	b, an := e.s.FesteBreite()
	zeichneKaestchen(gtx, kr, an)
	text := i18n.T("Fixed width")
	if an {
		text = fmt.Sprintf(i18n.T("Fixed width: %d px"), int(math.Round(b)))
	}
	e.seiteText(gtx, text, 13, farbeText, image.Pt(kr.Max.X+gtx.Dp(8), y+gtx.Dp(4)), breite-q-gtx.Dp(8), 1)
	e.feld.rahmen = image.Rect(x, y, x+breite, y+hoch)
	seiteKnopf(gtx, &e.feld.knopf, e.feld.rahmen)
	return y + hoch + gtx.Dp(10)
}
