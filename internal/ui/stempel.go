// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"fmt"
	"image"
	"math"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/icons"
)

// stempelLeiste ist der Abschnitt „Stamp“ der rechten Leiste (ADR-0052 Punkt 7): je Zeichen eine Kachel mit dem
// Stempel in seinen Standardfarben, darunter die Größe mit − und +.
type stempelLeiste struct {
	knoepfe [12]widget.Clickable
	rahmen  [12]image.Rectangle // Lage beim letzten Zeichnen (Inhaltskoordinaten der Leiste), leer: nicht gezeigt
	groesse [2]widget.Clickable // − und +
	gRahmen [2]image.Rectangle
	hinweis string // Name der Kachel unter dem Zeiger oder mit Fokus (Statuszeile)
}

// alle sind die Knöpfe, wenn sie gezeigt werden (fokussierterKnopf).
func (k *stempelLeiste) alle() []*widget.Clickable {
	if k.rahmen[0].Empty() {
		return nil
	}
	var a []*widget.Clickable
	for i := range k.knoepfe {
		a = append(a, &k.knoepfe[i])
	}
	return append(a, &k.groesse[0], &k.groesse[1])
}

// leeren setzt die Lage vor dem Zeichnen zurück.
func (k *stempelLeiste) leeren() {
	k.rahmen, k.gRahmen, k.hinweis = [12]image.Rectangle{}, [2]image.Rectangle{}, ""
}

// stempelName ist der Name eines Zeichens in der Oberfläche.
func stempelName(name string) string {
	switch name {
	case "check":
		return i18n.TK("stamp", "Check mark")
	case "cross":
		return i18n.TK("stamp", "Cross")
	case "warning":
		return i18n.TK("stamp", "Warning")
	case "info":
		return i18n.TK("stamp", "Information")
	case "question":
		return i18n.TK("stamp", "Question")
	case "exclamation":
		return i18n.TK("stamp", "Exclamation mark")
	case "star":
		return i18n.TK("stamp", "Star")
	case "plus":
		return i18n.TK("stamp", "Plus")
	case "minus":
		return i18n.TK("stamp", "Minus")
	case "heart":
		return i18n.TK("stamp", "Heart")
	case "idea":
		return i18n.TK("stamp", "Idea")
	case "flag":
		return i18n.TK("stamp", "Flag")
	}
	return name // ein Zeichen aus einer neueren Fassung: sein Name
}

// stempelAuswerten verarbeitet Klicks auf Kacheln und Größe; während des Speicherns ruht das Bearbeiten (seiteAn).
func (e *editor) stempelAuswerten(gtx layout.Context) {
	k := &e.stempelL
	for i, z := range icons.Stempel {
		if i < len(k.knoepfe) && k.knoepfe[i].Clicked(gtx) && e.seiteAn() {
			e.s.SetzeStempelzeichen(z.Name)
		}
	}
	for j, dir := range []int{-1, 1} {
		if k.groesse[j].Clicked(gtx) && e.seiteAn() {
			e.s.StempelGroessenStufe(dir)
		}
	}
}

// zeichneStempelwahl zeichnet Kacheln und Größe ab y und liefert das neue y.
func (e *editor) zeichneStempelwahl(gtx layout.Context, x, y, breite, spalte int) int {
	k := &e.stempelL
	e.seiteText(gtx, i18n.T("Stamp"), 13, farbeNebentext, image.Pt(x, y+gtx.Dp(4)), spalte-gtx.Dp(4), 1)
	jetzt := e.s.Stempelzeichen()
	n := 6
	abstand := gtx.Dp(4)
	kb := (breite - spalte - (n-1)*abstand) / n
	for i, z := range icons.Stempel {
		if i >= len(k.knoepfe) {
			break
		}
		zx := x + spalte + (i%n)*(kb+abstand)
		zy := y + (i/n)*(kb+abstand)
		r := image.Rect(zx, zy, zx+kb, zy+kb)
		k.rahmen[i] = r
		grund, rnd := farbeGrund, farbeLinie
		switch {
		case z.Name == jetzt:
			grund, rnd = farbeAuswahlFlaeche, farbeAuswahl
		case k.knoepfe[i].Hovered():
			rnd = farbeNebentext
		}
		paint.FillShape(gtx.Ops, grund, clip.Rect(r).Op())
		paint.FillShape(gtx.Ops, rnd, clip.Stroke{Path: clip.Rect(r).Path(), Width: float32(gtx.Dp(1))}.Op())
		vorn, plakette := canvas.StempelFarben(z.Name)
		innen := r.Inset(gtx.Dp(4))
		zeichneStempelSymbol(gtx, document.Stempel{Name: z.Name, Farbe: vorn, Grund: plakette,
			Bereich: document.R(document.Pt(float64(innen.Min.X), float64(innen.Min.Y)),
				document.Pt(float64(innen.Max.X), float64(innen.Max.Y)))})
		e.knopfAn(gtx, &k.knoepfe[i], r)
		if k.knoepfe[i].Hovered() || gtx.Focused(&k.knoepfe[i]) {
			k.hinweis = i18n.T("Stamp") + ": " + stempelName(z.Name)
		}
	}
	reihen := (len(icons.Stempel) + n - 1) / n
	y += reihen*(kb+abstand) + gtx.Dp(6)
	// Größe: − Wert +
	hoch, kn := gtx.Dp(26), gtx.Dp(30)
	e.seiteText(gtx, i18n.T("Size"), 13, farbeNebentext, image.Pt(x, y+gtx.Dp(4)), spalte-gtx.Dp(4), 1)
	wert := image.Rect(x+spalte+kn, y, x+spalte+kn+gtx.Dp(64), y+hoch)
	for j, zeichen := range []string{"−", "+"} {
		r := image.Rect(x+spalte, y, x+spalte+kn, y+hoch)
		if j == 1 {
			r = image.Rect(wert.Max.X, y, wert.Max.X+kn, y+hoch)
		}
		k.gRahmen[j] = r
		rnd := farbeLinie
		if k.groesse[j].Hovered() {
			rnd = farbeNebentext
		}
		paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(r).Op())
		paint.FillShape(gtx.Ops, rnd, clip.Stroke{Path: clip.Rect(r).Path(), Width: float32(gtx.Dp(1))}.Op())
		e.seiteText(gtx, zeichen, 14, farbeText, image.Pt(r.Min.X+r.Dx()/2-gtx.Dp(4), r.Min.Y+gtx.Dp(4)), r.Dx(), 1)
		e.knopfAn(gtx, &k.groesse[j], r)
	}
	e.seiteText(gtx, stempelGroesseText(e.s.Stempelgroesse()), 13, farbeText,
		image.Pt(wert.Min.X+gtx.Dp(10), y+gtx.Dp(5)), wert.Dx(), 1)
	return y + hoch + gtx.Dp(10)
}

// stempelGroesseText ist der Wert der Größe in der Leiste: „gemischt“ bei 0 (verschiedene Größen mehrerer gewählter
// Stempel, F-1096), sonst ganze Pixel.
func stempelGroesseText(g float64) string {
	if g > 0 {
		return fmt.Sprintf("%d px", int(math.Round(g)))
	}
	return gemischtText()
}

// zeichneStempelSymbol füllt die Teile des Stempels s (Bereich in Fensterpixeln), wie der Editor ihn im Bild zeichnet.
func zeichneStempelSymbol(gtx layout.Context, s document.Stempel) {
	teile := document.StempelTeile(s)
	for _, grund := range []bool{true, false} {
		farbe := s.Farbe
		if grund {
			farbe = s.Grund
		}
		if farbe.A == 0 {
			continue
		}
		var pfad clip.Path
		pfad.Begin(gtx.Ops)
		leer := true
		for _, t := range teile {
			if t.Grund != grund {
				continue
			}
			for i, p := range t.Punkte {
				q := f32.Pt(float32(p.X), float32(p.Y))
				if i == 0 {
					pfad.MoveTo(q)
				} else {
					pfad.LineTo(q)
				}
			}
			pfad.Close()
			leer = false
		}
		spec := pfad.End()
		if !leer {
			paint.FillShape(gtx.Ops, farbe, clip.Outline{Path: spec}.Op())
		}
	}
}
