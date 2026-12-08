// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Tafel „Properties…“ (ADR-0077 Punkt 4): Titel, Autor, Copyright und Beschreibung des Bilds. Modal wie die
// Größentafel; auch über der Export- und der Web-Tafel (Knopf „Properties…“), nach dem Schließen hat die Tafel darunter wieder den
// Fokus. Logik in eigenschaftentafel_logik.go.

import (
	"image"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/Andiministrator/schnapp/internal/i18n"
)

// Maße der Tafel in dp.
const (
	etBreiteDp       = 520
	etZeileDp        = 30
	etBeschreibungDp = 96 // Höhe des Felds der Beschreibung (vier Zeilen)
	etAbstand        = 10
)

// eigenschaftenOeffnen öffnet die Tafel mit den Angaben des Dokuments; der Fokus geht an sie.
func (e *editor) eigenschaftenOeffnen(gtx layout.Context) {
	if !e.s.KannEigenschaftenSetzen() {
		e.meldeNebenbei(i18n.T("Please wait a moment, then try again."), false)
		return
	}
	e.et.oeffne(e.s.D.Eigenschaften())
	e.hilfeOffen = false
	gtx.Execute(key.FocusCmd{Tag: &e.et})
}

// eigenschaftenSchliessen schließt die Tafel; der Fokus geht an die Export- bzw. Web-Tafel, wenn sie darunter offen
// ist, sonst an die Leinwand.
func (e *editor) eigenschaftenSchliessen(gtx layout.Context) {
	e.et.offen = false
	switch {
	case e.ex.offen:
		gtx.Execute(key.FocusCmd{Tag: &e.ex})
	case e.web.offen:
		gtx.Execute(key.FocusCmd{Tag: &e.web})
	default:
		gtx.Execute(key.FocusCmd{Tag: e})
	}
}

// eigenschaftenAnwenden setzt die Angaben als einen Schritt und schließt die Tafel; ruht das Bearbeiten, bleibt sie
// offen (die Eingabe geht nicht verloren).
func (e *editor) eigenschaftenAnwenden(gtx layout.Context) {
	if !e.s.KannEigenschaftenSetzen() {
		e.meldeNebenbei(i18n.T("Please wait a moment, then try again."), false)
		return
	}
	if e.s.SetzeEigenschaften(e.et.angaben()) {
		e.melde(i18n.T("Properties changed"), false)
	}
	e.eigenschaftenSchliessen(gtx)
}

// eigenschaftenFilter sind die Tasten der Tafel; ohne Fokusbindung, damit keine in die Tafeln darunter gerät.
func (e *editor) eigenschaftenFilter() []event.Filter {
	f := []event.Filter{key.FocusFilter{Target: &e.et}}
	for _, n := range []key.Name{key.NameEscape, key.NameReturn, key.NameEnter, key.NameTab, key.NameUpArrow,
		key.NameDownArrow, key.NameDeleteBackward} {
		f = append(f, key.Filter{Name: n, Optional: key.ModShift})
	}
	return f
}

// eigenschaftenAuswerten verarbeitet Klicks und Tasten der offenen Tafel; läuft im Bild vor allen anderen Tafeln.
func (e *editor) eigenschaftenAuswerten(gtx layout.Context) {
	t := &e.et
	if !t.offen {
		return
	}
	for { // modal: Klicks und Mausrad auf die Fläche über dem Fenster abholen, ohne Wirkung
		if _, ok := gtx.Event(pointer.Filter{Target: t, Kinds: pointer.Press | pointer.Scroll,
			ScrollX: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20},
			ScrollY: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20}}); !ok {
			break
		}
	}
	if t.kreuz.Clicked(gtx) || t.knopf[eigAbbrechen].Clicked(gtx) {
		e.eigenschaftenSchliessen(gtx)
		return
	}
	if t.knopf[eigOK].Clicked(gtx) {
		e.eigenschaftenAnwenden(gtx)
		return
	}
	for z := eigTitel; z <= eigBeschreibung; z++ {
		if t.knopf[z].Clicked(gtx) {
			t.ziel = z
		}
	}
	if !gtx.Focused(t) {
		gtx.Execute(key.FocusCmd{Tag: t})
	}
	for {
		ev, ok := gtx.Event(e.eigenschaftenFilter()...)
		if !ok {
			return
		}
		switch ev := ev.(type) {
		case key.EditEvent:
			// Die Leertaste kommt nur als getippter Text: auf „Cancel“ und „Apply“ löst sie aus (Kritik 08.12. K-10 b).
			if ev.Text == " " && t.ziel == eigAbbrechen {
				e.eigenschaftenSchliessen(gtx)
				return
			}
			if ev.Text == " " && t.ziel == eigOK {
				e.eigenschaftenAnwenden(gtx)
				return
			}
			t.tippe(ev.Text)
		case key.Event:
			if ev.State != key.Press {
				continue
			}
			switch t.taste(ev.Name, ev.Modifiers) {
			case etSchliessen:
				e.eigenschaftenSchliessen(gtx)
				return
			case etAnwenden:
				e.eigenschaftenAnwenden(gtx)
				if !t.offen {
					return
				}
			}
		}
	}
}

// zeichneEigenschaften zeichnet die offene Tafel über dem Editor (und über Export- und Web-Tafel).
func (e *editor) zeichneEigenschaften(gtx layout.Context) {
	t := &e.et
	t.rahmen = etRahmen{}
	if !t.offen {
		return
	}
	mx := gtx.Constraints.Max
	ganz := image.Rectangle{Max: mx}
	paint.FillShape(gtx.Ops, farbeTafelDunkel, clip.Rect(ganz).Op())
	ha := clip.Rect(ganz).Push(gtx.Ops)
	event.Op(gtx.Ops, t)
	ha.Pop()

	dp := gtx.Dp
	kopf, fuss, zeile, abst := dp(tafelKopfDp), dp(tafelFussDp), dp(etZeileDp), dp(etAbstand)
	inhaltH := dp(20) + 3*(zeile+abst) + dp(etBeschreibungDp) + abst + dp(40)
	groesse := image.Pt(max(dp(300), min(dp(etBreiteDp), mx.X-dp(32))), min(kopf+inhaltH+fuss, max(dp(200), mx.Y-dp(16))))
	ecke := ganz.Size().Sub(groesse).Div(2)
	ecke = image.Pt(max(0, ecke.X), max(0, ecke.Y))
	W, H := groesse.X, groesse.Y
	off := op.Offset(ecke).Push(gtx.Ops)
	rand := clip.Rect(image.Rectangle{Max: groesse}).Push(gtx.Ops)
	fenster := func(r image.Rectangle) image.Rectangle { return r.Add(ecke) }
	t.rahmen.tafel = fenster(image.Rectangle{Max: groesse})
	ring := func(r image.Rectangle) {
		paint.FillShape(gtx.Ops, farbeAkzent, clip.Stroke{Path: clip.Rect(r.Inset(-dp(3))).Path(), Width: float32(dp(2))}.Op())
	}

	paint.FillShape(gtx.Ops, farbeLeisteVoll, clip.Rect(image.Rectangle{Max: groesse}).Op())
	paint.FillShape(gtx.Ops, farbeFenster, clip.Rect(image.Rect(0, kopf, W, H-fuss)).Op())
	linie := func(r image.Rectangle) { paint.FillShape(gtx.Ops, farbeLinie, clip.Rect(r).Op()) }
	linie(image.Rect(0, kopf-dp(1), W, kopf))
	linie(image.Rect(0, H-fuss, W, H-fuss+dp(1)))
	paint.FillShape(gtx.Ops, farbeLinie, clip.Stroke{Path: clip.Rect(image.Rectangle{Max: groesse}).Path(), Width: float32(dp(1))}.Op())

	// Kopf
	ti := e.tafelText(gtx, i18n.T("Properties"), unit.Sp(17), farbeText, W-dp(80), 1, true)
	ti.setze(gtx, image.Pt(dp(20), (kopf-ti.groesse.Y)/2))
	kr := image.Rect(W-dp(16)-dp(32), (kopf-dp(32))/2, W-dp(16), (kopf-dp(32))/2+dp(32))
	if t.kreuz.Hovered() {
		paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(kr).Op())
	}
	zeichneKreuz(gtx, kr, dp(12), farbeText)
	tafelKnopf(gtx, &t.kreuz, kr)
	t.rahmen.kreuz = fenster(kr)

	// Inhalt
	ic := clip.Rect(image.Rect(0, kopf, W, H-fuss)).Push(gtx.Ops)
	x0 := dp(20)
	feldX := x0 + min(dp(110), (W-x0)/3)
	y := kopf + dp(20)
	feld := func(z int, titel string, hoehe, zeilen int) {
		tt := e.tafelText(gtx, titel, unit.Sp(14), farbeText, feldX-x0-dp(8), 1, false)
		tt.setze(gtx, image.Pt(x0, y+(min(hoehe, zeile)-tt.groesse.Y)/2))
		r := image.Rect(feldX, y, W-x0, y+hoehe)
		paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(r).Op())
		paint.FillShape(gtx.Ops, farbeLinie, clip.Stroke{Path: clip.Rect(r).Path(), Width: float32(dp(1))}.Op())
		text := t.felder[z]
		if zeilen > 1 { // die letzten Zeilen zeigen, damit das Getippte sichtbar bleibt
			text = letzteZeilen(text, zeilen)
		}
		s, gezeigt := e.tafelTextEnde(gtx, text, unit.Sp(14), farbeText, r.Dx()-dp(16), zeilen)
		t.rahmen.gezeigt[z] = gezeigt
		s.setze(gtx, image.Pt(r.Min.X+dp(8), r.Min.Y+(min(hoehe, zeile)-min(s.groesse.Y, zeile))/2))
		if t.ziel == z {
			ring(r)
			if zeilen == 1 { // Einfügemarke hinter dem Text
				cx := min(r.Max.X-dp(4), r.Min.X+dp(8)+s.groesse.X+dp(1))
				paint.FillShape(gtx.Ops, farbeText, clip.Rect(image.Rect(cx, y+dp(6), cx+dp(1), y+zeile-dp(6))).Op())
			}
		}
		tafelKnopf(gtx, &t.knopf[z], r)
		t.rahmen.ziel[z] = fenster(r)
		y += hoehe + abst
	}
	feld(eigTitel, i18n.T("Title"), zeile, 1)
	feld(eigAutor, i18n.T("Author"), zeile, 1)
	feld(eigCopyright, i18n.T("Copyright"), zeile, 1)
	feld(eigBeschreibung, i18n.T("Description"), dp(etBeschreibungDp), 4)
	hinweis := e.tafelText(gtx, i18n.T("Saved with the image. Exports include them and the keywords of the capture only with “Include metadata”."),
		unit.Sp(12), farbeNebentext, W-2*x0, 2, false)
	hinweis.setze(gtx, image.Pt(x0, y))
	ic.Pop()

	// Fuß: Abbrechen und OK rechts
	fy := H - fuss
	okR := image.Rect(W-dp(20)-dp(100), fy+(fuss-dp(32))/2, W-dp(20), fy+(fuss-dp(32))/2+dp(32))
	abR := image.Rect(okR.Min.X-dp(12)-dp(100), okR.Min.Y, okR.Min.X-dp(12), okR.Max.Y)
	for _, kk := range []struct {
		z    int
		r    image.Rectangle
		text string
	}{{eigAbbrechen, abR, i18n.T("Cancel")}, {eigOK, okR, i18n.T("Apply")}} {
		c := &t.knopf[kk.z]
		g, tc := farbeLinie, farbeText
		if kk.z == eigOK {
			g, tc = farbeAuswahl, farbeWeiss
		}
		if c.Hovered() {
			g = farbeGrund
			if kk.z == eigOK {
				tc = farbeGruenText
			}
		}
		paint.FillShape(gtx.Ops, g, clip.Rect(kk.r).Op())
		s := e.tafelText(gtx, kk.text, unit.Sp(14), tc, kk.r.Dx(), 1, false)
		s.setze(gtx, kk.r.Min.Add(kk.r.Size().Sub(s.groesse).Div(2)))
		if t.ziel == kk.z {
			ring(kk.r)
		}
		tafelKnopf(gtx, c, kk.r)
		t.rahmen.ziel[kk.z] = fenster(kk.r)
	}
	rand.Pop()
	off.Pop()
}

// letzteZeilen liefert die letzten n Zeilen von s (nach Umbrüchen im Text; ein langer Absatz bricht die Anzeige selbst).
func letzteZeilen(s string, n int) string {
	z := 0
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '\n' {
			if z++; z == n {
				return s[i+1:]
			}
		}
	}
	return s
}
