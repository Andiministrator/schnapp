// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

// blasenformLeiste ist der Abschnitt „Shape“ der Sprechblase (ADR-0051 Punkt 6, Nachtrag 3): fünf Knöpfe mit dem
// Umriss der Form (eckig, abgerundet, Pille, Ellipse, Wolke) unter dem Schalter „Spitze“.
type blasenformLeiste struct {
	knoepfe [5]widget.Clickable
	rahmen  [5]image.Rectangle // Lage beim letzten Zeichnen (Inhaltskoordinaten der Leiste), leer: nicht gezeigt
	hinweis string             // Text für die Statuszeile, wenn ein Knopf unter dem Zeiger liegt oder den Fokus hat
}

// alle sind die Knöpfe, wenn sie gezeigt werden (fokussierterKnopf).
func (k *blasenformLeiste) alle() []*widget.Clickable {
	if k.rahmen[0].Empty() {
		return nil
	}
	return []*widget.Clickable{&k.knoepfe[0], &k.knoepfe[1], &k.knoepfe[2], &k.knoepfe[3], &k.knoepfe[4]}
}

// blasenformName ist der Name einer Form für die Statuszeile.
func blasenformName(f document.Blasenform) string {
	switch f {
	case document.BlaseAbgerundet:
		return i18n.TK("callout shape", "Rounded")
	case document.BlasePille:
		return i18n.TK("callout shape", "Pill")
	case document.BlaseEllipse:
		return i18n.TK("callout shape", "Ellipse")
	case document.BlaseWolke:
		return i18n.TK("callout shape", "Thought (cloud)")
	}
	return i18n.TK("callout shape", "Rectangle")
}

// blasenSymbol ist das Symbol der Blasenform f.
func blasenSymbol(f document.Blasenform) formSymbol {
	switch f {
	case document.BlaseAbgerundet:
		return symbolAbgerundet
	case document.BlasePille:
		return symbolPille
	case document.BlaseEllipse:
		return symbolEllipse
	case document.BlaseWolke:
		return symbolWolke
	}
	return symbolRechteck
}

// blasenformAuswerten verarbeitet Klicks auf die Knöpfe; während des Speicherns ruht das Bearbeiten (seiteAn).
func (e *editor) blasenformAuswerten(gtx layout.Context) {
	for j, f := range document.Blasenformen {
		if e.blasenform.knoepfe[j].Clicked(gtx) && e.seiteAn() {
			e.s.SetzeBlasenform(f)
		}
	}
}

// zeichneBlasenform zeichnet Beschriftung und Knöpfe bei y und liefert das neue y. Bei gemischten Formen mehrerer
// gewählter Sprechblasen ist kein Knopf hervorgehoben.
func (e *editor) zeichneBlasenform(gtx layout.Context, x, y, breite, spalte int) int {
	k := &e.blasenform
	hoch := gtx.Dp(26)
	n := len(document.Blasenformen)
	kb := (breite - spalte - (n-1)*gtx.Dp(4)) / n
	e.seiteText(gtx, i18n.T("Shape"), 13, farbeNebentext, image.Pt(x, y+gtx.Dp(4)), spalte-gtx.Dp(4), 1)
	jetzt := e.s.Blasenform()
	gemischt := e.s.Gemischt(canvas.EigBlasenform)
	for j, f := range document.Blasenformen {
		r := image.Rect(x+spalte+j*(kb+gtx.Dp(4)), y, x+spalte+j*(kb+gtx.Dp(4))+kb, y+hoch)
		k.rahmen[j] = r
		grund, rnd, linie := farbeGrund, farbeLinie, farbeText
		switch {
		case f == jetzt && !gemischt:
			grund, rnd, linie = farbeAuswahl, farbeAuswahl, color.NRGBA{255, 255, 255, 255}
		case k.knoepfe[j].Hovered():
			rnd = farbeNebentext
		}
		paint.FillShape(gtx.Ops, grund, clip.Rect(r).Op())
		paint.FillShape(gtx.Ops, rnd, clip.Stroke{Path: clip.Rect(r).Path(), Width: float32(gtx.Dp(1))}.Op())
		zeichneFormSymbol(gtx, blasenSymbol(f), r.Inset(gtx.Dp(6)), linie)
		e.knopfAn(gtx, &k.knoepfe[j], r)
		if k.knoepfe[j].Hovered() || gtx.Focused(&k.knoepfe[j]) {
			k.hinweis = i18n.T("Shape") + ": " + blasenformName(f)
		}
	}
	return y + hoch + gtx.Dp(10)
}
