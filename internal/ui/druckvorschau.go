// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Drucktafel „Print“ (ADR-0057 Nachtrag 2): eigene Vorschau vor dem Druckdialog des Desktops. Modal wie die
// Größentafel: abgedunkelt, Zeigerziel über dem ganzen Fenster, die Tafel hält den Tastaturfokus (&e.dt). Beim Öffnen
// wird der Abzug einmal gerendert; „Print…“ druckt genau dieses Bild. Logik in druckvorschau_logik.go.

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	xdraw "golang.org/x/image/draw"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/pdf"
	"github.com/Andiministrator/schnapp/internal/render"
)

// Maße der Drucktafel in dp.
const (
	dtBreiteDp   = 720
	dtSeiteDp    = 320 // Kasten der Seitenvorschau
	dtZeileDp    = 30
	dtAbstandDp  = 12
	dtKleinMaxPx = 900 // längste Seite des verkleinerten Vorschaubilds
)

// druckRender rendert den Abzug für Druck und Vorschau; Naht für Tests.
var druckRender = render.Bild

// druckTafelOeffnen öffnet die Tafel (Strg+P, Datei → „Print…“): prüft wie bisher, nimmt den Abzug und rendert in
// einer Goroutine.
func (e *editor) druckTafelOeffnen(gtx layout.Context) {
	if grund := e.druckGrau(); grund != "" {
		e.meldeNebenbei(grund, false)
		return
	}
	e.s.TextBestaetigen()
	if err := pruefeBudget(e.s.D); err != nil && !e.ohneGrenze {
		diagnoseEditor("Drucken: %v", err)
		e.meldeNebenbei(i18n.T("Could not print: the image has too many or too large annotations. Remove some first."), true)
		return
	}
	d, vv, err := e.vorschauFuer()
	if err != nil {
		e.meldeNebenbei(fmt.Sprintf(i18n.T("Could not print: %v"), exportFehlerText(err, "")), true)
		return
	}
	t := &e.dt
	t.oeffne(d, os.Getenv)
	t.vv = vv
	e.hilfeOffen = false
	gtx.Execute(key.FocusCmd{Tag: t})
}

// vorschauRendern rendert d und verkleinert das Bild für die Vorschau.
func vorschauRendern(d *document.Dokument) druckVorschau {
	b, err := druckRender(d)
	if err != nil {
		return druckVorschau{err: err}
	}
	return druckVorschau{bild: b, klein: verkleinert(b)}
}

// verkleinert bringt b für eine Vorschau auf höchstens dtKleinMaxPx an der längsten Seite (kleinere bleiben).
func verkleinert(b image.Image) image.Image {
	g := b.Bounds().Size()
	f := min(1, float64(dtKleinMaxPx)/float64(max(g.X, g.Y, 1)))
	if f >= 1 {
		return b
	}
	k := image.NewNRGBA(image.Rect(0, 0, max(1, int(float64(g.X)*f+0.5)), max(1, int(float64(g.Y)*f+0.5))))
	xdraw.ApproxBiLinear.Scale(k, k.Bounds(), b, b.Bounds(), xdraw.Src, nil)
	return k
}

// druckTafelSchliessen schließt die Tafel; der Fokus geht an die Leinwand. Ein noch laufendes Rendern läuft zu Ende
// und fällt weg, wenn keine Tafel darauf wartet (vorschauWeiter).
func (e *editor) druckTafelSchliessen(gtx layout.Context) {
	e.dt.schliesseOhneFokus()
	gtx.Execute(key.FocusCmd{Tag: e})
}

// druckTafelDrucken schließt die Tafel und startet den Druckdialog mit dem gerenderten Bild.
func (e *editor) druckTafelDrucken(gtx layout.Context) {
	t := &e.dt
	if !t.bereit() {
		return
	}
	d, bild, v := t.d, t.vorlage.bild, t.v
	e.druckTafelSchliessen(gtx)
	e.druckLos(d, bild, v)
}

// druckFilter sind die Tasten der Tafel.
func (e *editor) druckFilter() []event.Filter {
	f := []event.Filter{key.FocusFilter{Target: &e.dt}}
	for _, n := range []key.Name{key.NameEscape, key.NameReturn, key.NameEnter, key.NameSpace, key.NameTab,
		key.NameUpArrow, key.NameDownArrow, key.NameLeftArrow, key.NameRightArrow, key.NameDeleteBackward} {
		f = append(f, key.Filter{Name: n, Optional: key.ModShift})
	}
	return f
}

// druckTafelAuswerten verarbeitet Klicks und Tasten der offenen Tafel; läuft im Bild vor allen anderen.
func (e *editor) druckTafelAuswerten(gtx layout.Context) {
	e.vorschauWeiter()
	t := &e.dt
	if !t.offen {
		return
	}
	for { // modal: Klicks und Rad auf die Fläche über dem Fenster abholen, ohne Wirkung
		if _, ok := gtx.Event(pointer.Filter{Target: t, Kinds: pointer.Press | pointer.Scroll,
			ScrollX: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20},
			ScrollY: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20}}); !ok {
			break
		}
	}
	if t.kreuz.Clicked(gtx) || t.knopf[dzAbbrechen].Clicked(gtx) {
		e.druckTafelSchliessen(gtx)
		return
	}
	if t.knopf[dzDrucken].Clicked(gtx) {
		t.fokusAuf(dzDrucken)
		e.druckTafelDrucken(gtx)
		if !t.offen {
			return
		}
	}
	for z := dzPapier; z <= dzRand; z++ {
		if t.knopf[z].Clicked(gtx) {
			if t.ziel == z || z != dzRand {
				t.wechsle(z, 1)
			}
			t.fokusAuf(z)
		}
	}
	if !gtx.Focused(t) {
		gtx.Execute(key.FocusCmd{Tag: t})
	}
	for {
		ev, ok := gtx.Event(e.druckFilter()...)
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
			case dfSchliessen:
				e.druckTafelSchliessen(gtx)
				return
			case dfDrucken:
				e.druckTafelDrucken(gtx)
				if !t.offen {
					return
				}
			}
		}
	}
}

// Namen der Wahl für die Oberfläche.
func druckAusrichtungName(a druckAusrichtung) string {
	switch a {
	case druckHoch:
		return i18n.T("Portrait")
	case druckQuer:
		return i18n.T("Landscape")
	}
	return i18n.T("Automatic")
}

func druckGroesseName(fuellen bool) string {
	if fuellen {
		return i18n.T("Fit to page")
	}
	return i18n.T("Shrink to fit")
}

// mmText setzt Millimeter ohne Nachkommastelle.
func mmText(pt float64) string { return fmt.Sprintf("%d", int(math.Round(pt*25.4/72))) }

// zeichneDruckTafel zeichnet die offene Tafel über dem Editor.
func (e *editor) zeichneDruckTafel(gtx layout.Context) {
	t := &e.dt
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
	kopf, fuss, zeile, abst := dp(tafelKopfDp), dp(tafelFussDp), dp(dtZeileDp), dp(dtAbstandDp)
	groesse := image.Pt(vorschauTafelBreite(gtx, mx.X), min(kopf+dp(dtSeiteDp)+dp(40)+fuss, max(dp(240), mx.Y-dp(16))))
	ecke := ganz.Size().Sub(groesse).Div(2)
	ecke = image.Pt(max(0, ecke.X), max(0, ecke.Y))
	W, H := groesse.X, groesse.Y
	off := op.Offset(ecke).Push(gtx.Ops)
	rand := clip.Rect(image.Rectangle{Max: groesse}).Push(gtx.Ops)
	fenster := func(r image.Rectangle) image.Rectangle { return r.Add(ecke) }
	t.tafelR = fenster(image.Rectangle{Max: groesse})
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
	ti := e.tafelText(gtx, i18n.T("Print"), unit.Sp(17), farbeText, W-dp(80), 1, true)
	ti.setze(gtx, image.Pt(dp(20), (kopf-ti.groesse.Y)/2))
	kr := image.Rect(W-dp(16)-dp(32), (kopf-dp(32))/2, W-dp(16), (kopf-dp(32))/2+dp(32))
	if t.kreuz.Hovered() {
		paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(kr).Op())
	}
	zeichneKreuz(gtx, kr, dp(12), farbeText)
	tafelKnopf(gtx, &t.kreuz, kr)
	t.kreuzR = fenster(kr)

	// Inhalt: links die Seite, rechts die Wahl
	ic := clip.Rect(image.Rect(0, kopf, W, H-fuss)).Push(gtx.Ops)
	x0, y0 := dp(20), kopf+dp(20)
	kasten, rx, feldX, feldB := vorschauSpalten(gtx, W, H-fuss-y0-dp(20))
	seite := t.seite()
	e.zeichneDruckSeite(gtx, image.Rect(x0, y0, x0+kasten, y0+kasten), seite)

	y := y0
	wahl := func(z int, titel, wert string) {
		tt := e.tafelText(gtx, titel, unit.Sp(14), farbeText, feldX-rx-dp(8), 1, false)
		tt.setze(gtx, image.Pt(rx, y+(zeile-tt.groesse.Y)/2))
		r := image.Rect(feldX, y, feldX+feldB, y+zeile)
		g := farbeGrund
		if t.knopf[z].Hovered() {
			g = farbeLinie
		}
		paint.FillShape(gtx.Ops, g, clip.Rect(r).Op())
		rc := farbeLinie
		if z == dzRand && !t.randGueltig() {
			rc = farbeRot
		}
		paint.FillShape(gtx.Ops, rc, clip.Stroke{Path: clip.Rect(r).Path(), Width: float32(dp(1))}.Op())
		s := e.tafelText(gtx, wert, unit.Sp(14), farbeText, r.Dx()-dp(36), 1, false)
		s.setze(gtx, image.Pt(r.Min.X+dp(10), y+(zeile-s.groesse.Y)/2))
		if z != dzRand {
			p := e.tafelText(gtx, "‹ ›", unit.Sp(14), farbeNebentext, dp(30), 1, false)
			p.setze(gtx, image.Pt(r.Max.X-dp(8)-p.groesse.X, y+(zeile-p.groesse.Y)/2))
		}
		if t.ziel == z {
			ring(r)
			if z == dzRand && !t.randNeu {
				cx := r.Min.X + dp(10) + s.groesse.X + dp(1)
				paint.FillShape(gtx.Ops, farbeText, clip.Rect(image.Rect(cx, y+dp(6), cx+dp(1), y+zeile-dp(6))).Op())
			}
		}
		tafelKnopf(gtx, &t.knopf[z], r)
		t.rahmen[z] = fenster(r)
		y += zeile + abst
	}
	wahl(dzPapier, i18n.T("Paper"), druckPapiere[t.v.papier].PPD)
	aus := druckAusrichtungName(t.v.ausrichtung)
	if t.v.ausrichtung == druckAuto {
		quer := druckAusrichtungName(druckHoch)
		if t.v.quer(t.bildPx()) {
			quer = druckAusrichtungName(druckQuer)
		}
		aus = fmt.Sprintf(i18n.T("Automatic (%s)"), quer)
	}
	wahl(dzAusrichtung, i18n.T("Orientation"), aus)
	wahl(dzGroesse, i18n.T("Size"), druckGroesseName(t.v.fuellen))
	wahl(dzRand, i18n.T("Margin"), t.randText+" mm")
	angabe := func(s string, c color.NRGBA) {
		a := e.tafelText(gtx, s, unit.Sp(12), c, W-rx-dp(20), 3, false)
		a.setze(gtx, image.Pt(rx, y))
		y += a.groesse.Y + dp(8)
	}
	px := t.bildPx()
	_, _, _, _, bw, bh := seite.Platz(px.X, px.Y)
	angabe(fmt.Sprintf(i18n.T("Image on paper: %s × %s mm"), mmText(bw), mmText(bh)), farbeNebentext)
	if !t.randGueltig() {
		angabe(fmt.Sprintf(i18n.T("Margin: 0 to %d mm."), druckRandMax), farbeRot)
	}
	angabe(i18n.T("The print dialog that follows chooses the printer and can still change paper and orientation."), farbeNebentext)
	ic.Pop()

	// Fuß: Abbrechen und Drucken rechts, Zustand links
	fy := H - fuss
	okR := image.Rect(W-dp(20)-dp(110), fy+(fuss-dp(32))/2, W-dp(20), fy+(fuss-dp(32))/2+dp(32))
	abR := image.Rect(okR.Min.X-dp(12)-dp(100), okR.Min.Y, okR.Min.X-dp(12), okR.Max.Y)
	okAn := t.bereit()
	for _, kk := range []struct {
		z    int
		r    image.Rectangle
		text string
	}{{dzAbbrechen, abR, i18n.T("Cancel")}, {dzDrucken, okR, i18n.T("Print…")}} {
		c := &t.knopf[kk.z]
		g, tc := farbeLinie, farbeText
		if kk.z == dzDrucken {
			g, tc = farbeAuswahl, farbeWeiss
			if !okAn {
				g, tc = farbeLinie, farbeNebentext
			}
		}
		if c.Hovered() && (kk.z != dzDrucken || okAn) {
			g = farbeGrund
			if kk.z == dzDrucken {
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
		t.rahmen[kk.z] = fenster(kk.r)
	}
	var zustand string
	zc := farbeNebentext
	switch {
	case t.vorlage == nil:
		zustand = i18n.T("Preparing preview…")
	case t.vorlage.err != nil:
		zustand, zc = fmt.Sprintf(i18n.T("Could not print: %v"), exportFehlerText(t.vorlage.err, "")), farbeRot
	}
	if zustand != "" {
		s := e.tafelText(gtx, zustand, unit.Sp(12), zc, abR.Min.X-dp(32), 2, false)
		s.setze(gtx, image.Pt(dp(20), fy+(fuss-s.groesse.Y)/2))
	}
	rand.Pop()
	off.Pop()
}

// vorschauTafelBreite ist die Breite der Druck- und Exporttafel im Fenster der Breite fenster: 720 dp, im schmalen
// Fenster 32 dp weniger als das Fenster, mindestens 360 dp, nie breiter als das Fenster (F-1533).
func vorschauTafelBreite(gtx layout.Context, fenster int) int {
	return min(fenster, max(gtx.Dp(360), min(gtx.Dp(dtBreiteDp), fenster-gtx.Dp(32))))
}

// vorschauSpalten teilt die Breite W einer Vorschautafel (ADR-0057 Nachtrag 4, F-1533): links der Kasten der Vorschau
// (höchstens hoehe hoch), rechts Beschriftung ab rx und Wahlfeld ab feldX mit der Breite feldB. Das Wahlfeld bekommt
// mindestens 120 dp; dafür schrumpfen erst der Kasten, dann die Beschriftung. Alles bleibt 20 dp vor dem rechten Rand.
func vorschauSpalten(gtx layout.Context, W, hoehe int) (kasten, rx, feldX, feldB int) {
	dp := gtx.Dp
	rand, luecke, beschr := dp(20), dp(24), dp(96)
	platz := W - 2*rand - luecke - dp(120) // für Kasten und Beschriftung
	beschr = max(0, min(beschr, platz-dp(48)))
	kasten = max(0, min(dp(dtSeiteDp), W/2-dp(30), hoehe, platz-beschr))
	rx = rand + kasten + luecke
	feldX = rx + beschr
	feldB = max(0, W-rand-feldX)
	return kasten, rx, feldX, feldB
}

// zeichneDruckSeite zeichnet die Seite in den Kasten r (Tafelkoordinaten): weißes Papier, Rand gestrichelt in
// grau-400, darin das Bild an seinem Platz.
func (e *editor) zeichneDruckSeite(gtx layout.Context, r image.Rectangle, seite pdf.Seite) {
	t := &e.dt
	px := t.bildPx()
	sb, sh, x, y, w, h := seite.Platz(max(px.X, 1), max(px.Y, 1))
	f := min(float64(r.Dx())/sb, float64(r.Dy())/sh)
	pw, ph := int(sb*f+0.5), int(sh*f+0.5)
	min0 := image.Pt(r.Min.X+(r.Dx()-pw)/2, r.Min.Y+(r.Dy()-ph)/2)
	papier := image.Rectangle{Min: min0, Max: min0.Add(image.Pt(pw, ph))}
	paint.FillShape(gtx.Ops, farbeWeiss, clip.Rect(papier).Op())
	paint.FillShape(gtx.Ops, farbeLinie, clip.Stroke{Path: clip.Rect(papier).Path(), Width: float32(gtx.Dp(1))}.Op())
	// Rand gestrichelt (die PDF-Koordinaten haben den Ursprung unten links)
	if rd := seite.Rand; rd > 0 {
		in := image.Rect(papier.Min.X+int(rd*f+0.5), papier.Min.Y+int(rd*f+0.5), papier.Max.X-int(rd*f+0.5), papier.Max.Y-int(rd*f+0.5))
		zeichneGestrichelt(gtx, in, gtx.Dp(4), farbeNebentext)
	}
	bmin := image.Pt(papier.Min.X+int(x*f+0.5), papier.Max.Y-int((y+h)*f+0.5))
	bild := image.Rectangle{Min: bmin, Max: bmin.Add(image.Pt(max(1, int(w*f+0.5)), max(1, int(h*f+0.5))))}
	if t.vorlage == nil || t.vorlage.klein == nil {
		paint.FillShape(gtx.Ops, farbeTafelDunkel, clip.Rect(bild).Op())
		return
	}
	k := t.vorlage.klein
	kg := k.Bounds().Size()
	cl := clip.Rect(bild).Push(gtx.Ops)
	sx, sy := float32(bild.Dx())/float32(kg.X), float32(bild.Dy())/float32(kg.Y)
	a := op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(sx, sy)).Offset(f32.Pt(float32(bild.Min.X), float32(bild.Min.Y)))).Push(gtx.Ops)
	bo := paint.NewImageOp(k)
	bo.Filter = paint.FilterLinear
	bo.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	a.Pop()
	cl.Pop()
}

// zeichneGestrichelt zeichnet den Umriss von r gestrichelt (Strich und Lücke je a, 1 dp stark).
func zeichneGestrichelt(gtx layout.Context, r image.Rectangle, a int, c color.NRGBA) {
	d := max(1, gtx.Dp(1))
	a = max(2, a)
	for x := r.Min.X; x < r.Max.X; x += 2 * a {
		e := min(x+a, r.Max.X)
		paint.FillShape(gtx.Ops, c, clip.Rect(image.Rect(x, r.Min.Y, e, r.Min.Y+d)).Op())
		paint.FillShape(gtx.Ops, c, clip.Rect(image.Rect(x, r.Max.Y-d, e, r.Max.Y)).Op())
	}
	for y := r.Min.Y; y < r.Max.Y; y += 2 * a {
		e := min(y+a, r.Max.Y)
		paint.FillShape(gtx.Ops, c, clip.Rect(image.Rect(r.Min.X, y, r.Min.X+d, e)).Op())
		paint.FillShape(gtx.Ops, c, clip.Rect(image.Rect(r.Max.X-d, y, r.Max.X, e)).Op())
	}
}
