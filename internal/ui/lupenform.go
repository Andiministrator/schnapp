// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/color"
	"math"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

// lupenformLeiste ist der Abschnitt „Shape“ der rechten Leiste (ADR-0050 Punkt 9): drei Knöpfe mit dem Umriss der Form
// (Rechteck, abgerundet, Ellipse) beim Werkzeug Lupe und bei gewählten Lupen.
type lupenformLeiste struct {
	knoepfe [3]widget.Clickable
	rahmen  [3]image.Rectangle // Lage beim letzten Zeichnen (Inhaltskoordinaten der Leiste), leer: nicht gezeigt
	hinweis string             // Text für die Statuszeile, wenn ein Knopf unter dem Zeiger liegt oder den Fokus hat
}

// alle sind die Knöpfe, wenn sie gezeigt werden (fokussierterKnopf).
func (k *lupenformLeiste) alle() []*widget.Clickable {
	if k.rahmen[0].Empty() {
		return nil
	}
	return []*widget.Clickable{&k.knoepfe[0], &k.knoepfe[1], &k.knoepfe[2]}
}

// lupenformName ist der Name einer Form für Statuszeile und Meldungen.
func lupenformName(f document.Lupenform) string {
	switch f {
	case document.LupeAbgerundet:
		return i18n.TK("magnifier shape", "Rounded")
	case document.LupeEllipse:
		return i18n.TK("magnifier shape", "Ellipse")
	}
	return i18n.TK("magnifier shape", "Rectangle")
}

// lupenformAuswerten verarbeitet Klicks auf die Knöpfe; während des Speicherns ruht das Bearbeiten (seiteAn).
func (e *editor) lupenformAuswerten(gtx layout.Context) {
	for j, f := range document.Lupenformen {
		if e.lupenform.knoepfe[j].Clicked(gtx) && e.seiteAn() {
			e.s.SetzeLupenform(f)
		}
	}
}

// zeichneLupenform zeichnet Beschriftung und Knöpfe bei y und liefert das neue y. Bei gemischten Formen mehrerer
// gewählter Lupen ist kein Knopf hervorgehoben.
func (e *editor) zeichneLupenform(gtx layout.Context, x, y, breite, spalte int) int {
	k := &e.lupenform
	hoch := gtx.Dp(26)
	kb := (breite - spalte - 2*gtx.Dp(4)) / len(document.Lupenformen) // wie die Kantenform
	e.seiteText(gtx, i18n.T("Shape"), 13, farbeNebentext, image.Pt(x, y+gtx.Dp(4)), spalte-gtx.Dp(4), 1)
	jetzt := e.s.Lupenform()
	gemischt := e.s.Gemischt(canvas.EigLupenform)
	for j, f := range document.Lupenformen {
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
		zeichneFormSymbol(gtx, lupenSymbol(f), r.Inset(gtx.Dp(6)), linie)
		e.knopfAn(gtx, &k.knoepfe[j], r)
		if k.knoepfe[j].Hovered() || gtx.Focused(&k.knoepfe[j]) {
			k.hinweis = i18n.T("Shape") + ": " + lupenformName(f)
		}
	}
	return y + hoch + gtx.Dp(10)
}

// formSymbol ist die Art eines Umriss-Symbols der Form-Knöpfe (Lupe, Sprechblase).
type formSymbol int

const (
	symbolRechteck formSymbol = iota
	symbolAbgerundet
	symbolPille
	symbolEllipse
	symbolWolke // Gedankenblase (ADR-0051 Nachtrag 3): kleine Wolke mit einem Kreis links unten
)

// lupenSymbol ist das Symbol der Lupenform f.
func lupenSymbol(f document.Lupenform) formSymbol {
	switch f {
	case document.LupeAbgerundet:
		return symbolAbgerundet
	case document.LupeEllipse:
		return symbolEllipse
	}
	return symbolRechteck
}

// zeichneFormSymbol zeichnet den Umriss f in r (Strich 2 dp): Rechteck, Rechteck mit runden Ecken, Pille oder Ellipse.
// Das Symbol steht mittig im Seitenverhältnis 3 : 2, nicht über die ganze Breite des Knopfs: Flach gestreckt sähe
// „abgerundet“ wie eine Pille aus.
func zeichneFormSymbol(gtx layout.Context, f formSymbol, r image.Rectangle, farbe color.NRGBA) {
	w := float32(gtx.Dp(2))
	b := r.Dy() * 3 / 2
	if f == symbolPille {
		b = r.Dy() * 5 / 2 // die Pille ist länglich
	}
	if b < r.Dx() {
		x := r.Min.X + (r.Dx()-b)/2
		r = image.Rect(x, r.Min.Y, x+b, r.Max.Y)
	}
	if f == symbolWolke {
		zeichneWolkenSymbol(gtx, r, farbe, w)
		return
	}
	var pfad clip.PathSpec
	switch f {
	case symbolEllipse:
		pfad = clip.Ellipse(r).Path(gtx.Ops)
	case symbolAbgerundet:
		rad := int(float64(min(r.Dx(), r.Dy())) * document.LupenRundung * 2) // im kleinen Symbol etwas deutlicher
		pfad = clip.UniformRRect(r, rad).Path(gtx.Ops)
	case symbolPille:
		pfad = clip.UniformRRect(r, min(r.Dx(), r.Dy())/2).Path(gtx.Ops)
	default:
		pfad = clip.Rect(r).Path()
	}
	paint.FillShape(gtx.Ops, farbe, clip.Stroke{Path: pfad, Width: w}.Op())
}

// zeichneWolkenSymbol zeichnet die Wolke der Gedankenblase (dieselbe Rechnung wie das Dokument, document.WolkenUmriss)
// in den oberen rechten Teil von r und einen kleinen Kreis links unten.
func zeichneWolkenSymbol(gtx layout.Context, r image.Rectangle, farbe color.NRGBA, w float32) {
	u, rahmen := document.WolkenUmriss(document.R(document.Pt(0, 0), document.Pt(30, 14)), 14)
	ziel := image.Rect(r.Min.X+r.Dx()/6, r.Min.Y, r.Max.X, r.Max.Y-r.Dy()/6)
	sx := float64(ziel.Dx()) / rahmen.Breite()
	sy := float64(ziel.Dy()) / rahmen.Hoehe()
	sk := math.Min(sx, sy)
	ox := float64(ziel.Min.X) + (float64(ziel.Dx())-rahmen.Breite()*sk)/2
	oy := float64(ziel.Min.Y) + (float64(ziel.Dy())-rahmen.Hoehe()*sk)/2
	var pfad clip.Path
	pfad.Begin(gtx.Ops)
	for i, p := range u {
		q := f32.Pt(float32(ox+(p.X-rahmen.Min.X)*sk), float32(oy+(p.Y-rahmen.Min.Y)*sk))
		if i == 0 {
			pfad.MoveTo(q)
		} else {
			pfad.LineTo(q)
		}
	}
	pfad.Close()
	paint.FillShape(gtx.Ops, farbe, clip.Stroke{Path: pfad.End(), Width: w}.Op())
	k := max(2, r.Dy()/7)
	kr := image.Rect(r.Min.X, r.Max.Y-2*k, r.Min.X+2*k, r.Max.Y)
	paint.FillShape(gtx.Ops, farbe, clip.Stroke{Path: clip.Ellipse(kr).Path(gtx.Ops), Width: w}.Op())
}
