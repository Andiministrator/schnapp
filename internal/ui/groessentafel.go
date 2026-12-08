// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Größentafel: Dialoge „Image size…“ und „Margin…“ (ADR-0059 Nachtrag 6 Punkte 5 und 7). Modal über dem Editor wie
// die Einstellungstafel (ADR-0034): Darunter ist alles abgedunkelt, ein Zeigerziel über dem ganzen Fenster fängt
// Klicks und Mausrad ab, die Tafel hält den Tastaturfokus selbst (&e.gt), und groessenAuswerten läuft vor feldTasten
// und tasten (tasten verwirft den Rest). Logik in groessentafel_logik.go.

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

// Maße der Größentafel in dp.
const (
	gtBreiteDp = 440
	gtZeileDp  = 30 // Höhe eines Felds
	gtAbstand  = 10 // zwischen den Zeilen
)

// groessenOeffnen öffnet die Tafel der Art a; der Fokus geht an sie.
func (e *editor) groessenOeffnen(gtx layout.Context, a gtArt) {
	// Ein offener Zuschnitt- oder Stauchrahmen gilt vor dem Öffnen: Die Tafel rechnet mit dem Stand, den sie zeigt
	// (ADR-0059 Nachtrag 7 Punkt 1, Kritik B-1).
	if e.s.RahmenUebernehmen() {
		e.bildNeu()
		e.meldeAnsicht()
	}
	// Nach dem Übernehmen gilt die Vorbedingung neu: Ein Zuschnitt ganz im Bild lässt keine Seite für einen Rand
	// (Kritik #450/#458 B-1).
	if !e.s.KannSkalieren() { // Zug oder Sperre (Speichern, Laden): später noch einmal (Sitzungs-Kritik B-2)
		e.meldeNebenbei(i18n.T("Please wait a moment, then try again."), false)
		return
	}
	if a == gtRand && !e.s.KannRandSetzen() {
		e.meldeNebenbei(i18n.T("Every side is cropped; “Whole image” brings the edges back for a margin."), false)
		return
	}
	if a == gtBild {
		e.gt.oeffneBild(e.s)
	} else {
		e.gt.oeffneRand(e.s)
	}
	e.hilfeOffen = false
	gtx.Execute(key.FocusCmd{Tag: &e.gt})
}

// groessenSchliessen schließt die Tafel; der Fokus geht an die Leinwand.
func (e *editor) groessenSchliessen(gtx layout.Context) {
	e.gt.offen = false
	e.gt.regler.zieht = false
	gtx.Execute(key.FocusCmd{Tag: e})
}

// groessenAnwenden setzt den Stand der Tafel; gelingt es (oder ändert sich nichts), schließt sie. Die Fußzeile nennt
// die neue Größe bzw. was der Rand verbirgt.
func (e *editor) groessenAnwenden(gtx layout.Context) {
	t := &e.gt
	if !t.okAn(e.s) {
		return
	}
	if e.s.Zieht() || e.s.SpeichernLaeuft() || e.s.Ruht() {
		// Bearbeiten ruht: Die Tafel bleibt offen, die Eingabe geht nicht verloren (Kritik B-2).
		e.meldeNebenbei(i18n.T("Please wait a moment, then try again."), false)
		return
	}
	art, zuschnittVor := t.art, e.s.D.Zuschnitt()
	geaendert := t.anwenden(e.s)
	e.groessenSchliessen(gtx)
	if !geaendert {
		return
	}
	if art == gtBild {
		e.melde(skalaMeldung(e.s.Ausgabe()), false)
		return
	}
	e.bildNeu()
	if e.s.D.Zuschnitt() != zuschnittVor { // Rand geändert, auch bei gleicher Größe (Kritik B-2)
		g := e.s.D.Groesse()
		e.melde(fmt.Sprintf(i18n.T("Canvas size %d × %d px"), g.X, g.Y), false)
	} else {
		e.melde(leinwandMeldung(e.s.D.Leinwand()), false) // nur die Farbe (Kritik B-6)
	}
	e.meldeAnsicht() // Beschriftungen in einem weggenommenen Rand (F-1483)
}

// groessenFilter sind die Tasten der Tafel; ohne Fokusbindung, damit keine in die Leisten darunter gerät.
func (e *editor) groessenFilter() []event.Filter {
	f := []event.Filter{key.FocusFilter{Target: &e.gt}}
	for _, n := range []key.Name{key.NameEscape, key.NameReturn, key.NameEnter, key.NameSpace, key.NameTab,
		key.NameUpArrow, key.NameDownArrow, key.NameLeftArrow, key.NameRightArrow, key.NameDeleteBackward} {
		f = append(f, key.Filter{Name: n, Optional: key.ModShift})
	}
	return f
}

// groessenAuswerten verarbeitet Klicks, Regler und Tasten der offenen Tafel; läuft im Bild vor allen anderen.
func (e *editor) groessenAuswerten(gtx layout.Context) {
	t := &e.gt
	if !t.offen {
		return
	}
	for { // Klicks und Mausrad auf die Fläche über dem Fenster: abholen, ohne Wirkung (modal)
		if _, ok := gtx.Event(pointer.Filter{Target: t, Kinds: pointer.Press | pointer.Scroll,
			ScrollX: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20},
			ScrollY: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20}}); !ok {
			break
		}
	}
	e.groessenRegler(gtx)
	if t.kreuz.Clicked(gtx) || t.knopf[gzAbbrechen].Clicked(gtx) {
		e.groessenSchliessen(gtx)
		return
	}
	if t.knopf[gzOK].Clicked(gtx) {
		t.fokusAuf(gzOK)
		e.groessenAnwenden(gtx)
		if !t.offen {
			return
		}
	}
	for _, z := range t.ziele() {
		if z == gzAbbrechen || z == gzOK || !t.knopf[z].Clicked(gtx) {
			continue
		}
		t.fokusAuf(z)
		switch {
		case z == gzKette:
			t.kette = !t.kette
		case z >= gzFarbe && z < gzFarbe+len(t.farben):
			t.farbe = t.farben[z-gzFarbe]
		}
	}
	if !gtx.Focused(t) {
		gtx.Execute(key.FocusCmd{Tag: t})
	}
	for {
		ev, ok := gtx.Event(e.groessenFilter()...)
		if !ok {
			return
		}
		switch ev := ev.(type) {
		case key.EditEvent:
			t.tippe(ev.Text)
		case key.Event:
			if ev.State != key.Press {
				continue
			}
			switch t.taste(ev.Name, ev.Modifiers) {
			case gtSchliessen:
				e.groessenSchliessen(gtx)
				return
			case gtAnwenden:
				e.groessenAnwenden(gtx)
				if !t.offen {
					return
				}
			}
		}
	}
}

// groessenRegler verarbeitet Drücken und Ziehen am Regler der Bildgröße.
func (e *editor) groessenRegler(gtx layout.Context) {
	t := &e.gt
	r := &t.regler
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: r, Kinds: pointer.Press | pointer.Drag | pointer.Release |
			pointer.Cancel})
		if !ok {
			return
		}
		pe, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		switch pe.Kind {
		case pointer.Press:
			if pe.Buttons != pointer.ButtonPrimary {
				continue
			}
			r.zieht = true
			t.fokusAuf(gzRegler)
			fallthrough
		case pointer.Drag:
			if r.zieht && r.schiene.Dx() > 0 {
				// Ereignisse kommen in den Koordinaten des Ziels (Ursprung an der Schiene).
				t.bild.MitReglerLage(float64(pe.Position.X) / float64(r.schiene.Dx()))
				t.alleNeu()
			}
		case pointer.Release, pointer.Cancel:
			r.zieht = false
		}
	}
}

// zeichneGroessen zeichnet die offene Tafel über dem Editor.
func (e *editor) zeichneGroessen(gtx layout.Context) {
	t := &e.gt
	t.rahmen = gtRahmen{}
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
	kopf, fuss, zeile, abst := dp(tafelKopfDp), dp(tafelFussDp), dp(gtZeileDp), dp(gtAbstand)
	inhaltH := dp(20) + 3*(zeile+abst) + dp(36) + dp(30) + dp(44) // Bild: drei Felder, Regler, Angabe, Erklärung
	if t.art == gtRand {
		inhaltH = dp(20) + canvas.Seiten*(zeile+abst) + dp(34) + dp(46) + dp(30) + dp(44)
	}
	groesse := image.Pt(max(dp(280), min(dp(gtBreiteDp), mx.X-dp(32))), min(kopf+inhaltH+fuss, max(dp(200), mx.Y-dp(16))))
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
	titel := i18n.T("Image size")
	if t.art == gtRand {
		titel = i18n.T("Margin")
	}
	ti := e.tafelText(gtx, titel, unit.Sp(17), farbeText, W-dp(80), 1, true)
	ti.setze(gtx, image.Pt(dp(20), (kopf-ti.groesse.Y)/2))
	kr := image.Rect(W-dp(16)-dp(32), (kopf-dp(32))/2, W-dp(16), (kopf-dp(32))/2+dp(32))
	if t.kreuz.Hovered() {
		paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(kr).Op())
	}
	zeichneKreuz(gtx, kr, dp(12), farbeText)
	tafelKnopf(gtx, &t.kreuz, kr)
	t.rahmen.kreuz = fenster(kr)

	// Inhalt (beschnitten: in einem sehr niedrigen Fenster fällt Unteres weg, der Fuß bleibt)
	ic := clip.Rect(image.Rect(0, kopf, W, H-fuss)).Push(gtx.Ops)
	x0 := dp(20)
	feldX := x0 + min(dp(130), (W-x0)/3)
	feldB := dp(100)
	y := kopf + dp(20)
	feld := func(z int, titel, einheit string) {
		f := feldVon(z)
		tt := e.tafelText(gtx, titel, unit.Sp(14), farbeText, feldX-x0-dp(8), 1, false)
		tt.setze(gtx, image.Pt(x0, y+(zeile-tt.groesse.Y)/2))
		r := image.Rect(feldX, y, feldX+feldB, y+zeile)
		paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(r).Op())
		rc := farbeLinie
		if t.felder[f].fehler || f >= gfSeite && !e.s.RandMoeglich(t.rand) { // zu großer Rand: alle Seiten rot (B-6)
			rc = farbeRot
		}
		paint.FillShape(gtx.Ops, rc, clip.Stroke{Path: clip.Rect(r).Path(), Width: float32(dp(1))}.Op())
		text := strings.Replace(t.feldText(f), ".", i18n.TK("decimal separator", "."), 1)
		s := e.tafelText(gtx, text, unit.Sp(14), farbeText, r.Dx()-dp(16), 1, false)
		s.setze(gtx, image.Pt(r.Min.X+dp(10), y+(zeile-s.groesse.Y)/2))
		if t.ziel == z {
			ring(r)
			if !t.felder[f].neu { // Einfügemarke hinter dem getippten Text
				cx := r.Min.X + dp(10) + s.groesse.X + dp(1)
				paint.FillShape(gtx.Ops, farbeText, clip.Rect(image.Rect(cx, y+dp(6), cx+dp(1), y+zeile-dp(6))).Op())
			}
		}
		if einheit != "" {
			u := e.tafelText(gtx, einheit, unit.Sp(14), farbeNebentext, dp(60), 1, false)
			u.setze(gtx, image.Pt(r.Max.X+dp(8), y+(zeile-u.groesse.Y)/2))
		}
		tafelKnopf(gtx, &t.knopf[z], r)
		t.rahmen.ziel[z] = fenster(r)
		y += zeile + abst
	}
	angabe := func(s string) {
		a := e.tafelText(gtx, s, unit.Sp(12), farbeNebentext, W-2*x0, 2, false)
		a.setze(gtx, image.Pt(x0, y))
		y += a.groesse.Y + dp(8)
	}

	if t.art == gtBild {
		feld(gzBreite, i18n.T("Width"), "px")
		feld(gzHoehe, i18n.T("Height"), "px")
		feld(gzProzent, i18n.T("Percent"), "%")
		e.zeichneGroessenRegler(gtx, image.Rect(x0, y, W-x0, y+dp(24)), fenster, ring)
		y += dp(36)
		g, a := e.s.D.Groesse(), t.bild.Ausgabe()
		angabe(fmt.Sprintf(i18n.T("Canvas %d × %d px · output %d × %d px"), g.X, g.Y, a.X, a.Y))
		angabe(t.erklaerung())
	} else {
		namen := [canvas.Seiten]string{i18n.T("Top"), i18n.T("Right"), i18n.T("Bottom"), i18n.T("Left")}
		for i := range canvas.Seiten {
			if t.frei[i] {
				feld(gzSeite+i, namen[i], "px")
				continue
			}
			tt := e.tafelText(gtx, namen[i], unit.Sp(14), farbeNebentext, feldX-x0-dp(8), 1, false)
			tt.setze(gtx, image.Pt(x0, y+(zeile-tt.groesse.Y)/2))
			s := e.tafelText(gtx, i18n.T("Cropped — no margin on this side"), unit.Sp(12), farbeNebentext,
				W-feldX-x0, 1, false)
			s.setze(gtx, image.Pt(feldX, y+(zeile-s.groesse.Y)/2))
			y += zeile + abst
		}
		// Kette: alle Seiten gleich
		q := dp(20)
		kr := image.Rect(feldX, y+dp(2), feldX+q, y+dp(2)+q)
		zeichneKaestchen(gtx, kr, t.kette)
		s := e.tafelText(gtx, i18n.T("Same on all sides"), unit.Sp(14), farbeText, W-feldX-q-x0, 1, false)
		s.setze(gtx, image.Pt(kr.Max.X+dp(10), kr.Min.Y+(q-s.groesse.Y)/2))
		kk := image.Rect(kr.Min.X, kr.Min.Y, kr.Max.X+dp(10)+s.groesse.X+dp(4), kr.Max.Y)
		if t.ziel == gzKette {
			ring(kr)
		}
		tafelKnopf(gtx, &t.knopf[gzKette], kk)
		t.rahmen.ziel[gzKette] = fenster(kk)
		y += dp(34)
		// Leinwandfarbe
		ft := e.tafelText(gtx, i18n.T("Canvas color"), unit.Sp(14), farbeText, feldX-x0-dp(8), 1, false)
		ft.setze(gtx, image.Pt(x0, y+(dp(28)-ft.groesse.Y)/2))
		x := feldX
		for i, c := range t.farben {
			r := image.Rect(x, y, x+dp(28), y+dp(28))
			e.farbFeld(gtx, c, r, c == t.farbe, t.knopf[gzFarbe+i].Hovered())
			if t.ziel == gzFarbe+i {
				ring(r)
			}
			tafelKnopf(gtx, &t.knopf[gzFarbe+i], r)
			t.rahmen.ziel[gzFarbe+i] = fenster(r)
			x += dp(28) + dp(10)
		}
		fn := e.tafelText(gtx, leinwandName(t.farbe), unit.Sp(12), farbeNebentext, max(dp(40), W-x-x0), 1, false)
		fn.setze(gtx, image.Pt(x+dp(4), y+(dp(28)-fn.groesse.Y)/2))
		y += dp(46)
		g := e.s.RandGroesse(t.rand)
		angabe(fmt.Sprintf(i18n.T("New canvas size %d × %d px"), g.X, g.Y))
		angabe(t.erklaerung())
	}
	ic.Pop()

	// Fuß: Satz links, Abbrechen und Übernehmen rechts
	fy := H - fuss
	okR := image.Rect(W-dp(20)-dp(100), fy+(fuss-dp(32))/2, W-dp(20), fy+(fuss-dp(32))/2+dp(32))
	abR := image.Rect(okR.Min.X-dp(12)-dp(100), okR.Min.Y, okR.Min.X-dp(12), okR.Max.Y)
	okAn := t.okAn(e.s)
	for _, kk := range []struct {
		z    int
		r    image.Rectangle
		text string
	}{{gzAbbrechen, abR, i18n.T("Cancel")}, {gzOK, okR, i18n.T("Apply")}} {
		c := &t.knopf[kk.z]
		g, tc := farbeLinie, farbeText
		if kk.z == gzOK {
			g, tc = farbeAuswahl, farbeWeiss
			if !okAn {
				g, tc = farbeLinie, farbeNebentext
			}
		}
		if c.Hovered() && (kk.z != gzOK || okAn) {
			g = farbeGrund
			if kk.z == gzOK {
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
	if text, fehler := t.fussText(e.s); text != "" {
		c := farbeAkzent // begrenzt
		if fehler {
			c = farbeRot
		}
		s := e.tafelText(gtx, text, unit.Sp(12), c, abR.Min.X-dp(32), 3, false)
		s.setze(gtx, image.Pt(dp(20), fy+(fuss-s.groesse.Y)/2))
	}
	rand.Pop()
	off.Pop()
}

// zeichneGroessenRegler zeichnet den Regler der Bildgröße in r (Tafelkoordinaten) und meldet ihn an.
func (e *editor) zeichneGroessenRegler(gtx layout.Context, r image.Rectangle, fenster func(image.Rectangle) image.Rectangle,
	ring func(image.Rectangle)) {
	t := &e.gt
	dp := gtx.Dp
	mitte, schiene := r.Min.Y+r.Dy()/2, dp(4)
	px := r.Min.X + int(t.bild.ReglerLage()*float64(r.Dx())+0.5)
	paint.FillShape(gtx.Ops, farbeLinie, clip.Rect(image.Rect(r.Min.X, mitte-schiene/2, r.Max.X, mitte+schiene/2)).Op())
	paint.FillShape(gtx.Ops, farbeNebentext, clip.Rect(image.Rect(r.Min.X, mitte-schiene/2, px, mitte+schiene/2)).Op())
	// Marke bei 100 %
	h := r.Min.X + int(canvas.Bildgroesse{}.ReglerLage()*float64(r.Dx())+0.5)
	paint.FillShape(gtx.Ops, farbeNebentext, clip.Rect(image.Rect(h, mitte-dp(7), h+dp(1), mitte-dp(4))).Op())
	b := dp(3)
	marke(gtx, image.Rect(max(r.Min.X, px-b), r.Min.Y+dp(3), min(r.Max.X, px+b), r.Max.Y-dp(3)))
	if t.ziel == gzRegler {
		ring(r)
	}
	t.regler.schiene = fenster(r)
	reglerAnmelden(gtx, &t.regler, r)
	t.rahmen.ziel[gzRegler] = fenster(r)
}

// leinwandName ist der Name einer Leinwandfarbe für die Tafel.
func leinwandName(c color.NRGBA) string {
	switch c {
	case canvas.Leinwandfarben[0]:
		return i18n.T("Transparent")
	case canvas.Leinwandfarben[1]:
		return i18n.T("White")
	case canvas.Leinwandfarben[2]:
		return i18n.T("Black")
	}
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

// tafelOffen meldet, ob eine modale Tafel offen ist: Einstellungen, Größentafel, Druck-, Export-, Web-Tafel oder
// „Properties…“.
func (e *editor) tafelOffen() bool {
	return e.einst.offen || e.gt.offen || e.dt.offen || e.ex.offen || e.web.offen || e.et.offen
}
