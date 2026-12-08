// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// „Include metadata“ und „Properties…“ in Export- und Web-Tafel (ADR-0077 Punkt 5).

import (
	"image"
	"os"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/export"
	"github.com/Andiministrator/schnapp/internal/fileformat"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

// exportAngabenWahl liefert die Angaben für einen Export: nil ohne „Include metadata“, sonst die Eigenschaften des
// Dokuments (jetziger Stand, auch nach „Properties…“ bei offener Tafel) und die Schlagworte der Arbeitsdatei.
func (e *editor) exportAngabenWahl() *export.Angaben {
	if !e.metadatenAn {
		return nil
	}
	return export.AngabenAus(e.s.D.Eigenschaften(), e.dateiSchlagworte())
}

// exportAngabenGezeigt ist exportAngabenWahl, aber nur, wenn das Kästchen „Include metadata“ zuletzt gezeichnet war:
// Der Schalter gilt für das Fenster (ADR-0077 Punkt 5); fehlt die Fußzeile (kein Platz, Vorschaufehler), sähe niemand,
// dass er an ist, und Beschreibung oder Schlagworte gingen ungesehen mit (F-1639).
func (e *editor) exportAngabenGezeigt(gezeigt bool) *export.Angaben {
	if !gezeigt {
		return nil
	}
	return e.exportAngabenWahl()
}

// leseSchlagworte liest die Schlagworte der Arbeitsdatei pfad (nur die Angaben, ohne Pixel); Naht für Tests.
var leseSchlagworte = func(pfad string) []string {
	f, err := os.Open(pfad)
	if err != nil {
		return nil
	}
	defer f.Close()
	k, err := fileformat.LeseMetadaten(f)
	if err != nil {
		return nil
	}
	return k.Meta.Schlagworte
}

// dateiSchlagworte sind die Schlagworte der Datei, die gerade den Stand trägt (Bibliothek, ADR-0016); ohne Datei keine.
func (e *editor) dateiSchlagworte() []string {
	if e.pfad == nil {
		return nil
	}
	p := e.pfad()
	if p == "" {
		return nil
	}
	return leseSchlagworte(p)
}

// zeichneFussMetadaten zeichnet in der Fußzeile der Export- bzw. Web-Tafel (r, eine Zeile) das Kästchen „Include
// metadata“ und den Knopf „Properties…“ (nur wenn er passt; sonst bleibt sein Rahmen leer und die Tab-Folge übergeht
// ihn); zurück kommt die x-Stelle dahinter.
func (e *editor) zeichneFussMetadaten(gtx layout.Context, r image.Rectangle, fenster func(image.Rectangle) image.Rectangle,
	ring func(image.Rectangle), knopfM, knopfE *widget.Clickable, rahmenM, rahmenE *image.Rectangle, fokusM, fokusE bool) int {
	dp := gtx.Dp
	x, y, h := r.Min.X, r.Min.Y, r.Dy()
	kr := image.Rect(x, y+(h-dp(18))/2, x+dp(18), y+(h+dp(18))/2)
	zeichneKaestchen(gtx, kr, e.metadatenAn)
	tt := e.tafelText(gtx, i18n.T("Include metadata"), unit.Sp(14), farbeText, max(0, r.Max.X-kr.Max.X-dp(8)), 1, false)
	tt.setze(gtx, image.Pt(kr.Max.X+dp(8), y+(h-tt.groesse.Y)/2))
	br := image.Rect(x-dp(4), y, kr.Max.X+dp(8)+tt.groesse.X+dp(4), y+h)
	if fokusM {
		ring(br)
	}
	tafelKnopf(gtx, knopfM, br)
	*rahmenM = fenster(br)
	x = br.Max.X + dp(12)
	s := e.tafelText(gtx, i18n.T("Properties…"), unit.Sp(14), farbeText, dp(240), 1, false)
	er := image.Rect(x, y, x+s.groesse.X+dp(24), y+h)
	*rahmenE = image.Rectangle{}
	if er.Max.X > r.Max.X { // zu schmal: nur das Kästchen
		return x
	}
	g := farbeLinie
	if knopfE.Hovered() {
		g = farbeGrund
	}
	paint.FillShape(gtx.Ops, g, clip.Rect(er).Op())
	s.setze(gtx, er.Min.Add(er.Size().Sub(s.groesse).Div(2)))
	if fokusE {
		ring(er)
	}
	tafelKnopf(gtx, knopfE, er)
	*rahmenE = fenster(er)
	return er.Max.X + dp(16)
}
