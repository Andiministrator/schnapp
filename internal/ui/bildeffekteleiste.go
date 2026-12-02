// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Abschnitt „Image effects“ der rechten Leiste (ADR-0060 Nachtrag 7, Karte #420): solange Auswählen ohne gewähltes
// Objekt aktiv ist, drei Kästchen „Border“, „Rounded corners“, „Drop shadow“ und darunter die Werte der eingeschalteten
// Effekte — Breite und Farbe des Rahmens, Radius der Ecken, Richtung (Scheibe), Abstand, Weichheit und Farbe des
// Schlagschattens. Regler und Scheibe sind dieselben Bausteine wie beim Schatten der Ebenen (schattenleiste.go); die
// Logik steht in canvas (bildeffekteleiste.go).

import (
	"fmt"
	"image"
	"math"
	"strings"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

// effektScheibe ist die Art „Scheibe“ in effektReglerAuswerten (sonst der canvas.EffektWert des Reglers).
const effektScheibe = 4

// effektLeiste hält Knöpfe und Lagen des Abschnitts; die Rahmen sind Inhaltskoordinaten der Leiste beim letzten
// Zeichnen (leer: nicht gezeigt), für Tests und den Zeiger.
type effektLeiste struct {
	schalter      [3]widget.Clickable // Border, Rounded corners, Drop shadow (canvas.Bildeffekt)
	schalterRahm  [3]image.Rectangle
	stufe         [4][2]widget.Clickable // − und + je canvas.EffektWert
	stufeRahmen   [4][2]image.Rectangle
	regler        [4]image.Rectangle // Regler je canvas.EffektWert, zugleich Ziele ihrer Zeigerereignisse
	scheibe       widget.Clickable   // Tastaturfokus der Richtungsscheibe
	scheibeRahmen image.Rectangle
	farbe         [2]widget.Clickable // Farbe des Rahmens, des Schlagschattens
	farbRahmen    [2]image.Rectangle
	zieht         int    // gezogen wird an Art zieht−1 (ein canvas.EffektWert oder effektScheibe); 0: an keinem
	richtText     string // angezeigte Richtung beim letzten Zeichnen (Tests)
	gezeigt       bool   // der Abschnitt stand beim letzten Zeichnen da
}

// alle sind die gezeigten Knöpfe (fokussierterKnopf).
func (k *effektLeiste) alle() []*widget.Clickable {
	if !k.gezeigt {
		return nil
	}
	a := []*widget.Clickable{&k.schalter[0], &k.schalter[1], &k.schalter[2]}
	for i := range k.stufe {
		if !k.regler[i].Empty() {
			a = append(a, &k.stufe[i][0], &k.stufe[i][1])
		}
	}
	if !k.scheibeRahmen.Empty() {
		a = append(a, &k.scheibe)
	}
	for i := range k.farbe {
		if !k.farbRahmen[i].Empty() {
			a = append(a, &k.farbe[i])
		}
	}
	return a
}

// leeren vergisst die Lagen vor dem Zeichnen (zeichneSeitenleiste).
func (k *effektLeiste) leeren() {
	k.schalterRahm, k.stufeRahmen, k.regler = [3]image.Rectangle{}, [4][2]image.Rectangle{}, [4]image.Rectangle{}
	k.scheibeRahmen, k.farbRahmen, k.richtText, k.gezeigt = image.Rectangle{}, [2]image.Rectangle{}, "", false
}

// effektMeldeAbgelehnt sagt in der Fußzeile, dass Effekte über dem Budget nicht übernommen wurden (ADR-0060 Nachtrag 7
// Punkt 5).
func (e *editor) effektMeldeAbgelehnt() {
	if e.s.EffekteAbgelehnt() {
		e.melde(i18n.T("The effects would be too large for this image."), true)
	}
}

// effektAuswerten verarbeitet Klicks und Ziehen des Abschnitts; während des Speicherns ruht das Bearbeiten.
func (e *editor) effektAuswerten(gtx layout.Context) {
	k := &e.effektL
	for i, w := range []canvas.Bildeffekt{canvas.EffektRahmen, canvas.EffektEcken, canvas.EffektSchatten} {
		if k.schalter[i].Clicked(gtx) && e.seiteAn() {
			if an, ok := e.s.SchalteBildeffekt(w); ok {
				e.melde(bildeffektMeldung(w, an), false)
			}
		}
	}
	for i := range k.stufe {
		for j, dir := range []int{-1, 1} {
			if k.stufe[i][j].Clicked(gtx) && e.seiteAn() {
				e.s.EffektStufe(canvas.EffektWert(i), dir)
			}
		}
	}
	for i, f := range []canvas.Farbfeld{canvas.FeldRahmen, canvas.FeldBildschatten} {
		if k.farbe[i].Clicked(gtx) && e.seiteAn() && e.s.SetzeFeld(f) {
			// Der Farbwähler wirkt jetzt auf diesen Effekt: Abschnitt „Farbe“ aufklappen und ins Bild rollen, wie das
			// Farbfeld des Ebenenschattens.
			e.seite.farbeZu, e.ebenen.vorrang, e.seite.farbeZeigen = false, false, true
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	for i := range k.regler {
		e.effektReglerAuswerten(gtx, &k.regler[i], i)
	}
	e.effektReglerAuswerten(gtx, &k.scheibeRahmen, effektScheibe)
	e.effektMeldeAbgelehnt()
}

// effektScheibeTaste: Pfeile an der Scheibe mit Fokus drehen den Schlagschatten um 15° (wie scheibeTaste).
func (e *editor) effektScheibeTaste(gtx layout.Context, taste key.Event) bool {
	k := &e.effektL
	if k.scheibeRahmen.Empty() || !gtx.Focused(&k.scheibe) || taste.Modifiers != 0 {
		return false
	}
	switch taste.Name {
	case key.NameRightArrow, key.NameUpArrow:
		e.s.EffektRichtungStufe(1)
	case key.NameLeftArrow, key.NameDownArrow:
		e.s.EffektRichtungStufe(-1)
	default:
		return false
	}
	e.effektMeldeAbgelehnt()
	return true
}

// effektReglerAuswerten verarbeitet Drücken, Ziehen, Loslassen und Abbruch an einem Regler oder der Scheibe (art).
func (e *editor) effektReglerAuswerten(gtx layout.Context, ziel *image.Rectangle, art int) {
	k := &e.effektL
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: ziel, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel})
		if !ok {
			return
		}
		pe, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		switch pe.Kind {
		case pointer.Press:
			if pe.Buttons != pointer.ButtonPrimary || k.zieht != 0 || !e.seiteAn() {
				continue
			}
			if art == effektScheibe {
				gtx.Execute(key.FocusCmd{Tag: &k.scheibe}) // danach drehen die Pfeile (wie F-875)
			}
			if e.s.BeginneEffektZug() {
				k.zieht = art + 1
				e.effektZiehen(art, pe.Position, pe.Modifiers.Contain(key.ModShift))
			}
		case pointer.Drag, pointer.Release:
			if k.zieht != art+1 {
				continue
			}
			e.effektZiehen(art, pe.Position, pe.Modifiers.Contain(key.ModShift))
			if pe.Kind == pointer.Release {
				e.s.BeendeBreiteZug()
				k.zieht = 0
			}
		case pointer.Cancel:
			if k.zieht == art+1 {
				e.s.BrecheBreiteZugAb()
				k.zieht = 0
			}
		}
	}
}

// effektZiehen setzt den Wert aus der Lage p (relativ zum Regler bzw. zur Scheibe).
func (e *editor) effektZiehen(art int, p f32.Point, frei bool) {
	k := &e.effektL
	if art == effektScheibe {
		m := float64(k.scheibeRahmen.Dx()) / 2
		e.s.EffektRichtungZiehe(float64(p.X)-m, float64(p.Y)-m, frei)
		return
	}
	if r := k.regler[art]; r.Dx() > 0 {
		e.s.EffektZiehe(canvas.EffektWert(art), float64(p.X)/float64(r.Dx()))
	}
}

// zeichneEffektLeiste zeichnet den Abschnitt ab y und liefert das neue y.
func (e *editor) zeichneEffektLeiste(gtx layout.Context, x, y, breite, spalte int) int {
	k := &e.effektL
	k.gezeigt = true
	be := e.s.D.Bildeffekte()
	hoch := gtx.Dp(26)
	beschrift := func(text string, y int) {
		e.seiteText(gtx, text, 13, farbeNebentext, image.Pt(x, y+gtx.Dp(4)), spalte-gtx.Dp(4), 1)
	}
	// Überschrift wie der Kopf der Leiste (Versalien, Nebentext); nicht einklappbar, der Abschnitt ist kurz, solange
	// nichts an ist.
	y += e.seiteText(gtx, strings.ToUpper(i18n.T("Image effects")), 12, farbeNebentext, image.Pt(x, y), breite, 1) + gtx.Dp(10)

	kaestchen := func(i int, text string, an bool) {
		q := gtx.Dp(18)
		kr := image.Rect(x, y+(hoch-q)/2, x+q, y+(hoch-q)/2+q)
		zeichneKaestchen(gtx, kr, an)
		e.seiteText(gtx, text, 13, farbeText, image.Pt(kr.Max.X+gtx.Dp(8), y+gtx.Dp(4)), breite-q-gtx.Dp(8), 1)
		r := image.Rect(x, y, x+breite, y+hoch)
		k.schalterRahm[i] = r
		e.knopfAn(gtx, &k.schalter[i], r)
		y += hoch + gtx.Dp(8)
	}
	regler := func(w canvas.EffektWert, text string) {
		y = e.zeichneWertRegler(gtx, &k.regler[w], &k.stufe[w], &k.stufeRahmen[w], text, e.s.EffektReglerLage(w),
			fmt.Sprintf(i18n.TK("status bar", "%d px"), int(math.Round(e.s.EffektWertVon(w)))), x, y, breite, spalte)
	}
	farbe := func(i int, f canvas.Farbfeld) {
		beschrift(i18n.TK("shadow", "Color"), y)
		r := image.Rect(x+spalte, y, x+spalte+hoch, y+hoch)
		k.farbRahmen[i] = r
		e.farbFeld(gtx, e.s.Farbe(f), r, e.s.AktivesFeld() == f, k.farbe[i].Hovered())
		e.knopfAn(gtx, &k.farbe[i], r)
		y += hoch + gtx.Dp(10)
	}

	kaestchen(0, i18n.T("Border"), be.Rahmen > 0)
	if be.Rahmen > 0 {
		regler(canvas.EffektWertRahmen, i18n.TK("image effects", "Width"))
		farbe(0, canvas.FeldRahmen)
	}
	kaestchen(1, i18n.T("Rounded corners"), be.Ecken > 0)
	if be.Ecken > 0 {
		regler(canvas.EffektWertEcken, i18n.TK("image effects", "Radius"))
		y += gtx.Dp(4)
	}
	kaestchen(2, i18n.T("Drop shadow"), be.Schatten.An)
	if be.Schatten.An {
		beschrift(i18n.TK("shadow", "Direction"), y)
		d := gtx.Dp(scheibeDp)
		sr := image.Rect(x+spalte, y, x+spalte+d, y+d)
		k.scheibeRahmen = sr
		e.zeichneScheibe(gtx, sr, be.Schatten.Winkel, gtx.Focused(&k.scheibe))
		e.knopfAn(gtx, &k.scheibe, sr)
		reglerAnmelden(gtx, &k.scheibeRahmen, sr)
		k.richtText = fmt.Sprintf(i18n.TK("shadow", "%d°"), int(math.Round(be.Schatten.Winkel))%360)
		e.seiteText(gtx, k.richtText, 13, farbeText, image.Pt(sr.Max.X+gtx.Dp(12), y+(d-gtx.Dp(16))/2), gtx.Dp(60), 1)
		y += d + gtx.Dp(10)
		regler(canvas.EffektWertLaenge, i18n.TK("shadow", "Distance"))
		regler(canvas.EffektWertWeich, i18n.TK("shadow", "Softness"))
		farbe(1, canvas.FeldBildschatten)
	}
	return y
}
