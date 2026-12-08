// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Tafel „Export for web“ (ADR-0069): links das Original, rechts die komprimierte Fassung wieder gelesen, beide im
// selben Ausschnitt und Zoom; Regler für Qualität bzw. Farben, Dateigröße und Anteil am Original. Modal wie Druck- und
// Exporttafel; „Export…“ öffnet danach den Dateidialog mit dem Filter des Formats. Logik in webexport_logik.go.

import (
	"fmt"
	"image"
	"math"

	"gioui.org/f32"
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

const (
	webRandDp     = 24  // Abstand der Tafel zum Fensterrand
	webNebenDp    = 640 // ab dieser Tafelbreite stehen die Hälften nebeneinander
	webLueckeDp   = 12  // Lücke zwischen den Hälften
	webTitelDp    = 24  // Zeile über jeder Hälfte
	webBedienDp   = 84  // zwei Zeilen Bedienung unter den Hälften
	webMinHalbeDp = 80  // kleinste Höhe einer Hälfte
)

// webTafelOeffnen öffnet die Tafel (Datei → „Export for web…“, Strg+Alt+Umschalt+E): Abzug, Rendern über das eine
// Vorschau-Rendern des Fensters (ADR-0069 Punkt 6).
func (e *editor) webTafelOeffnen(gtx layout.Context) {
	if grund := e.exportGrau(); grund != "" {
		e.meldeNebenbei(grund, false)
		return
	}
	e.s.TextBestaetigen()
	if err := pruefeBudget(e.s.D); err != nil && !e.ohneGrenze {
		diagnoseEditor("Web-Export: %v", err)
		e.meldeNebenbei(i18n.T("Could not export: the image has too many or too large annotations. Remove some first."), true)
		return
	}
	d, vv, err := e.vorschauFuer()
	if err != nil {
		e.meldeNebenbei(fmt.Sprintf(i18n.T("Could not export: %v"), exportFehlerText(err, "")), true)
		return
	}
	t := &e.web
	t.oeffne(d)
	t.vv = vv
	e.hilfeOffen = false
	gtx.Execute(key.FocusCmd{Tag: t})
}

// webTafelArbeit holt Ergebnisse ab und startet das nächste Kodieren (höchstens eins zugleich, ADR-0069 Punkt 5)
// und einmal je Öffnung die Größe des Originals.
func (e *editor) webTafelArbeit() {
	e.vorschauWeiter()
	t := &e.web
	if t.ergebnis != nil {
		select {
		case k := <-t.ergebnis:
			t.laeuft = false
			// Auch ein überholtes Ergebnis zeigen, solange kein neueres da ist (der Regler wird gezogen); nach dem
			// Schließen fällt es weg (gen zählt beim Schließen weiter, oeffne ebenso).
			if t.offen && k.gen >= t.genOffen && (t.letztes == nil || k.gen > t.letztes.gen) {
				t.letztes = &k
				if k.err != nil {
					diagnoseEditor("Web-Export: %v", k.err)
				}
			}
		default:
		}
	}
	if t.origCh != nil {
		select {
		case o := <-t.origCh:
			t.origLauf = false
			if t.offen && o.nr == t.nr {
				t.orig = &o
			}
		default:
		}
	}
	if !t.offen || !t.kodierBereit() {
		return
	}
	og, wecker := e.ohneGrenze, e.wecker
	zahl := &e.kodierLaeufe
	if t.orig == nil && !t.origLauf && zahl.Load() == 0 {
		if t.origCh == nil {
			t.origCh = make(chan webOriginal, 1)
		}
		t.origLauf = true
		nr, d, b, ch, groesse := t.nr, t.d, t.vorlage.bild, t.origCh, webOriginalGroesse // Naht vor go lesen (A-9)
		zahl.Add(1)
		go func() {
			n, err := groesse(d, b, og)
			zahl.Add(-1)
			ch <- webOriginal{nr: nr, bytes: n, err: err}
			if wecker != nil {
				wecker.Anfordern()
			}
		}()
	}
	if t.laeuft || !t.veraltet() || (t.ziel == wzWert && !t.wGueltig()) || zahl.Load() > 0 {
		return
	}
	if t.ergebnis == nil {
		t.ergebnis = make(chan webKodiert, 1)
	}
	t.laeuft = true
	gen, d, b, v, ch, kodiere := t.gen, t.d, t.vorlage.bild, t.v, t.ergebnis, webKodierer
	zahl.Add(1)
	go func() {
		k := kodiere(gen, d, b, v, og)
		zahl.Add(-1)
		ch <- k
		if wecker != nil {
			wecker.Anfordern()
		}
	}()
}

// webTafelSchliessen schließt die Tafel; der Fokus geht an die Leinwand.
func (e *editor) webTafelSchliessen(gtx layout.Context) {
	e.tafelWahlZu()
	e.web.schliesseOhneFokus()
	gtx.Execute(key.FocusCmd{Tag: e})
}

// webTafelExportieren schließt die Tafel und öffnet den Dateidialog; geschrieben wird dieser Abzug mit dieser Wahl.
func (e *editor) webTafelExportieren(gtx layout.Context) {
	t := &e.web
	if !t.bereit() {
		return
	}
	if e.dateidialogOffen() || e.s.Zieht() || e.wechsel.laedt { // sonst schlösse die Tafel ohne Dialog (Kritik A-5)
		e.meldeNebenbei(i18n.T("Finish the current action first."), false)
		return
	}
	ev := t.v.exportVorgabe()
	auftrag := &exportAuftrag{d: t.d, bild: t.vorlage.bild, v: ev, angaben: e.exportAngabenGezeigt(!t.rahmen[wzMetadaten].Empty())}
	e.webTafelSchliessen(gtx)
	e.exportStartenMit(ev.format)
	if e.exportOffen {
		e.exAuftrag = auftrag
	}
}

// webFilter sind die Tasten der Tafel.
func (e *editor) webFilter() []event.Filter {
	f := []event.Filter{key.FocusFilter{Target: &e.web}}
	for _, n := range []key.Name{key.NameEscape, key.NameReturn, key.NameEnter, key.NameSpace, key.NameTab,
		key.NameUpArrow, key.NameDownArrow, key.NameLeftArrow, key.NameRightArrow, key.NameDeleteBackward,
		key.NameHome, key.NameEnd, key.NamePageUp, key.NamePageDown} {
		f = append(f, key.Filter{Name: n, Optional: key.ModShift | key.ModAlt}) // Alt+↓ öffnet die Liste (ADR-0025 Nachtrag 8)
	}
	return f
}

// webMasse sind Größe einer Hälfte und des Bilds (Pixel) für Zoom und Ausschnitt.
func (e *editor) webMasse() (halb, bild image.Point) {
	t := &e.web
	halb = t.halb[0].r.Size()
	if t.vorlage != nil && t.vorlage.bild != nil {
		bild = t.vorlage.bild.Bounds().Size()
	}
	return halb, bild
}

// webTafelAuswerten verarbeitet Klicks, Ziehen, Rad und Tasten der offenen Tafel; läuft im Bild vor allen anderen.
func (e *editor) webTafelAuswerten(gtx layout.Context) {
	e.webTafelArbeit()
	t := &e.web
	if !t.offen || e.et.offen { // „Properties…“ liegt darüber (ADR-0077 Punkt 5)
		return
	}
	t.roll.radLesen(gtx) // Mausrad außerhalb der Hälften rollt den Inhalt, wenn er nicht passt (F-1553)
	for {                // modal: Klicks und Rad auf die Fläche über dem Fenster abholen, ohne Wirkung
		if _, ok := gtx.Event(pointer.Filter{Target: t, Kinds: pointer.Press | pointer.Scroll,
			ScrollX: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20},
			ScrollY: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20}}); !ok {
			break
		}
	}
	if t.kreuz.Clicked(gtx) || t.knopf[wzAbbrechen].Clicked(gtx) {
		e.webTafelSchliessen(gtx)
		return
	}
	if t.knopf[wzExportieren].Clicked(gtx) {
		t.fokusAuf(wzExportieren)
		e.webTafelExportieren(gtx)
		if !t.offen {
			return
		}
	}
	halb, bild := e.webMasse()
	if t.knopf[wzFormat].Clicked(gtx) { // Auswahlliste (ADR-0025 Nachtrag 8 Punkt 1)
		t.fokusAuf(wzFormat)
		e.tafelWahlOeffnen(false)
	}
	if t.knopf[wzWert].Clicked(gtx) {
		t.fokusAuf(wzWert)
	}
	if t.knopf[wzMetadaten].Clicked(gtx) { // „Include metadata“ (ADR-0077 Punkt 5)
		t.fokusAuf(wzMetadaten)
		e.metadatenAn = !e.metadatenAn
	}
	if t.knopf[wzEigenschaft].Clicked(gtx) {
		t.fokusAuf(wzEigenschaft)
		e.eigenschaftenOeffnen(gtx)
		return
	}
	if t.knopf[wzDither].Clicked(gtx) {
		t.fokusAuf(wzDither)
		v := t.v
		v.dithering = !v.dithering
		t.setzeV(v)
	}
	if t.knopf[wzZoom].Clicked(gtx) {
		t.fokusAuf(wzZoom)
		if t.ans.einpassen {
			t.setzeZoom(1, halb, bild)
		} else {
			t.ans.einpassen = true
		}
	}
	e.webReglerAuswerten(gtx)
	for i := range t.halb {
		e.webHalbeAuswerten(gtx, i, halb, bild)
	}
	if e.menue.offen {
		// Die offene Liste der Formate bedient tasten (wie die Einstellungstafel); das Fokusziel der Tafel bleibt
		// angemeldet, damit der Fokus beim Schließen der Liste zurückkommt.
		for {
			if _, ok := gtx.Event(key.FocusFilter{Target: t}); !ok {
				break
			}
		}
		e.webTafelArbeit()
		return
	}
	if !gtx.Focused(t) && !t.reglerZ {
		gtx.Execute(key.FocusCmd{Tag: t})
	}
	for {
		ev, ok := gtx.Event(e.webFilter()...)
		if !ok {
			e.webTafelArbeit() // eine geänderte Wahl kodiert im selben Bild (Kritik A-2)
			return
		}
		switch ev := ev.(type) {
		case key.EditEvent:
			t.tippe(ev.Text, halb, bild)
		case key.Event:
			if ev.State != key.Press {
				continue
			}
			if ev.Modifiers == 0 && (ev.Name == key.NamePageUp || ev.Name == key.NamePageDown) {
				// Bild↑/↓ rollen den Inhalt wie in der Exporttafel (F-1553, ADR-0069 Nachtrag 2)
				k := &t.roll
				k.rollen, _ = rollTaste(ev.Name, k.rollen, k.rollMax, gtx.Dp(dtZeileDp), k.sicht.Dy())
				gtx.Execute(op.InvalidateCmd{})
				continue
			}
			switch t.taste(ev.Name, ev.Modifiers, halb, bild) {
			case efSchliessen:
				e.webTafelSchliessen(gtx)
				return
			case efExportieren:
				e.webTafelExportieren(gtx)
				if !t.offen {
					return
				}
			case efListe:
				e.tafelWahlOeffnen(true)
				e.webTafelArbeit()
				return // die weiteren Tasten gehören der Liste (tasten)
			case efMetadaten:
				e.metadatenAn = !e.metadatenAn
			case efEigenschaften:
				e.eigenschaftenOeffnen(gtx)
				return // die weiteren Tasten gehören der Tafel „Properties…“
			}
		}
	}
}

// webReglerAuswerten setzt den Wert beim Drücken und Ziehen auf dem Regler.
func (e *editor) webReglerAuswerten(gtx layout.Context) {
	t := &e.web
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &t.regler, Kinds: pointer.Press | pointer.Drag | pointer.Release |
			pointer.Cancel})
		if !ok {
			return
		}
		pe, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		breite := float64(max(1, t.regler.Dx()))
		switch pe.Kind {
		case pointer.Press:
			if pe.Buttons != pointer.ButtonPrimary || e.menue.offen { // wie die Exporttafel: hinter der Liste nichts
				continue
			}
			t.fokusAuf(wzWert)
			t.reglerZ = true
			t.reglerZu(float64(pe.Position.X) / breite)
		case pointer.Drag, pointer.Release:
			if !t.reglerZ {
				continue
			}
			t.reglerZu(float64(pe.Position.X) / breite)
			if pe.Kind == pointer.Release {
				t.reglerZ = false
			}
		case pointer.Cancel:
			t.reglerZ = false
		}
	}
}

// webHalbeAuswerten verschiebt beim Ziehen beide Hälften, rollt mit dem Rad und zoomt mit Strg+Rad zum Zeiger.
func (e *editor) webHalbeAuswerten(gtx layout.Context, i int, halb, bild image.Point) {
	t := &e.web
	h := &t.halb[i]
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: h, Kinds: pointer.Press | pointer.Drag | pointer.Release |
			pointer.Cancel | pointer.Scroll,
			ScrollX: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20},
			ScrollY: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20}})
		if !ok {
			return
		}
		pe, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		switch pe.Kind {
		case pointer.Press:
			if pe.Buttons == pointer.ButtonPrimary || pe.Buttons == pointer.ButtonTertiary {
				if t.ans.einpassen { // Ziehen im eingepassten Bild beginnt bei 100 % an dieser Stelle
					t.zoomZu(1/t.ans.zoomFuer(halb, bild), pe.Position, halb, bild)
				}
				h.zieht, h.letzte = true, pe.Position
			}
		case pointer.Drag:
			if h.zieht {
				t.verschiebe(pe.Position.Sub(h.letzte), halb, bild)
				h.letzte = pe.Position
			}
		case pointer.Release, pointer.Cancel:
			h.zieht = false
		case pointer.Scroll:
			if pe.Modifiers.Contain(key.ModShortcut) {
				f := math.Pow(1.1, -float64(pe.Scroll.Y)/40)
				t.zoomZu(f, pe.Position, halb, bild)
				continue
			}
			d := pe.Scroll
			if pe.Modifiers.Contain(key.ModShift) && d.X == 0 {
				d = f32.Pt(d.Y, 0)
			}
			t.verschiebe(d.Mul(-1), halb, bild)
		}
	}
}

// webMinHoehe ist die Tafelhöhe in Pixeln, ab der beide Hälften mindestens webMinHalbeDp hoch sind (F-1553): nebeneinander
// (Tafelbreite W ab webNebenDp) Kopf, Fuß, Bedienung, eine Titelzeile und eine Hälfte; schmal übereinander zwei
// Titelzeilen und zwei Hälften, die Bedienung mit eigener Dithering-Zeile. Ist das Fenster niedriger, nimmt die Tafel
// die ganze Höhe, die Hälften schrumpfen, die Bedienung bleibt (Grenze in ADR-0069 Nachtrag 2).
func webMinHoehe(gtx layout.Context, W int) int {
	dp := gtx.Dp
	h := dp(tafelKopfDp) + dp(tafelFussDp) + dp(webBedienDp) + 2*dp(12)
	if W >= dp(webNebenDp) {
		return h + dp(webTitelDp) + dp(webMinHalbeDp)
	}
	return h + dp(dtZeileDp) + dp(12) + 2*dp(webTitelDp) + dp(webLueckeDp) + 2*dp(webMinHalbeDp)
}

// webLagen teilt den Inhalt der Tafel (Breite W, Inhalt von y0 bis y1) in die zwei Hälften samt Titelzeilen und
// die Bedienung darunter (Tafelkoordinaten).
func webLagen(gtx layout.Context, W, y0, y1 int) (titel, halb [2]image.Rectangle, bedien image.Rectangle) {
	dp := gtx.Dp
	rand, luecke, tz := dp(20), dp(webLueckeDp), dp(webTitelDp)
	bh := dp(webBedienDp)
	if W < dp(webNebenDp) { // schmal: Dithering bekommt eine eigene Zeile
		bh += dp(dtZeileDp) + dp(12)
	}
	bedien = image.Rect(rand, max(y0, y1-bh), W-rand, y1)
	oben, unten := y0+dp(12), bedien.Min.Y-dp(12)
	if W >= dp(webNebenDp) {
		b := (W - 2*rand - luecke) / 2
		for i := range 2 {
			x := rand + i*(b+luecke)
			titel[i] = image.Rect(x, oben, x+b, oben+tz)
			halb[i] = image.Rect(x, oben+tz, x+b, max(oben+tz, unten))
		}
		return titel, halb, bedien
	}
	h := max(0, (unten-oben-2*tz-luecke)/2)
	y := oben
	for i := range 2 {
		titel[i] = image.Rect(rand, y, W-rand, y+tz)
		halb[i] = image.Rect(rand, y+tz, W-rand, y+tz+h)
		y += tz + h + luecke
	}
	return titel, halb, bedien
}

// zeichneWebTafel zeichnet die offene Tafel über dem Editor.
func (e *editor) zeichneWebTafel(gtx layout.Context) {
	t := &e.web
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
	kopf, fuss := dp(tafelKopfDp), dp(tafelFussDp)
	rnd := dp(webRandDp)
	groesse := image.Pt(min(mx.X, max(dp(360), mx.X-2*rnd)),
		min(mx.Y, max(webMinHoehe(gtx, min(mx.X, max(dp(360), mx.X-2*rnd))), mx.Y-2*rnd)))
	ecke := ganz.Size().Sub(groesse).Div(2)
	ecke = image.Pt(max(0, ecke.X), max(0, ecke.Y))
	W, H := groesse.X, groesse.Y
	off := op.Offset(ecke).Push(gtx.Ops)
	rand := clip.Rect(image.Rectangle{Max: groesse}).Push(gtx.Ops)
	fenster := func(r image.Rectangle) image.Rectangle { return r.Add(ecke) }
	t.tafelR = fenster(image.Rectangle{Max: groesse})
	rk := &t.roll
	ring := func(r image.Rectangle) {
		rk.fokus = r // der Fokus rollt ins Bild (F-1553)
		paint.FillShape(gtx.Ops, farbeAkzent, clip.Stroke{Path: clip.Rect(r.Inset(-dp(3))).Path(), Width: float32(dp(2))}.Op())
	}
	paint.FillShape(gtx.Ops, farbeLeisteVoll, clip.Rect(image.Rectangle{Max: groesse}).Op())
	paint.FillShape(gtx.Ops, farbeFenster, clip.Rect(image.Rect(0, kopf, W, H-fuss)).Op())
	linie := func(r image.Rectangle) { paint.FillShape(gtx.Ops, farbeLinie, clip.Rect(r).Op()) }
	linie(image.Rect(0, kopf-dp(1), W, kopf))
	linie(image.Rect(0, H-fuss, W, H-fuss+dp(1)))
	paint.FillShape(gtx.Ops, farbeLinie, clip.Stroke{Path: clip.Rect(image.Rectangle{Max: groesse}).Path(), Width: float32(dp(1))}.Op())

	// Kopf
	ti := e.tafelText(gtx, i18n.T("Export for web"), unit.Sp(17), farbeText, W-dp(80), 1, true)
	ti.setze(gtx, image.Pt(dp(20), (kopf-ti.groesse.Y)/2))
	kr := image.Rect(W-dp(16)-dp(32), (kopf-dp(32))/2, W-dp(16), (kopf-dp(32))/2+dp(32))
	if t.kreuz.Hovered() {
		paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(kr).Op())
	}
	zeichneKreuz(gtx, kr, dp(12), farbeText)
	tafelKnopf(gtx, &t.kreuz, kr)

	// Inhalt: zwei Hälften, darunter die Bedienung; ist das Fenster niedriger als die Anordnung braucht (webMinHoehe),
	// rollt der Inhalt zwischen Kopf und Fuß, die Hälften behalten ihre Mindesthöhe (F-1553).
	sicht := image.Rect(0, kopf, W, H-fuss)
	ic := clip.Rect(sicht).Push(gtx.Ops)
	rk.anmelden(sicht, gtx)
	rk.rollen = rollBegrenze(rk.rollen, rk.rollMax)
	inhaltEnde := kopf + max(sicht.Dy(), webMinHoehe(gtx, W)-kopf-fuss)
	vers := op.Offset(image.Pt(0, -rk.rollen)).Push(gtx.Ops)
	fensterR := func(r image.Rectangle) image.Rectangle { return fenster(r).Sub(image.Pt(0, rk.rollen)) }
	titel, halbR, bedien := webLagen(gtx, W, kopf, inhaltEnde)
	var bild image.Point
	if t.vorlage != nil && t.vorlage.bild != nil {
		bild = t.vorlage.bild.Bounds().Size()
	}
	halbG := halbR[0].Size()
	quelle, ziel := t.ans.ausschnitt(halbG, bild)
	for i := range 2 {
		t.halb[i].r = fensterR(halbR[i])
		var b image.Image
		var text string
		tc := farbeText
		if i == 0 {
			text = i18n.T("Original")
			if t.vorlage != nil {
				b = t.vorlage.bild
			}
			if t.orig != nil && t.orig.err == nil {
				text += " · PNG · " + groesseText(t.orig.bytes)
			}
		} else {
			text = t.v.format.name()
			if k := t.letztes; k != nil {
				if k.err == nil {
					b = k.bild
					text += " · " + groesseText(k.bytes)
					if t.orig != nil && t.orig.err == nil {
						text += " · " + anteilText(k.bytes, t.orig.bytes)
					}
				} else {
					text, tc = fmt.Sprintf(i18n.T("Could not export: %v"), exportFehlerText(k.err, "")), farbeRot
				}
			}
			if t.veraltet() && t.kodierBereit() {
				text += " …"
			}
		}
		s := e.tafelText(gtx, text, unit.Sp(13), tc, titel[i].Dx(), 1, i == 1)
		s.setze(gtx, image.Pt(titel[i].Min.X, titel[i].Min.Y+(titel[i].Dy()-s.groesse.Y)/2))
		e.zeichneWebHalbe(gtx, i, halbR[i], b, quelle, ziel)
	}
	e.zeichneWebBedienung(gtx, bedien, W < dp(webNebenDp), fensterR, ring, halbG, bild)
	vers.Pop()
	rk.abschluss(gtx, inhaltEnde, dp(8))
	rk.balken(gtx, sicht)
	ic.Pop()

	// Fuß: Abbrechen und Exportieren rechts, Zustand links
	fy := H - fuss
	okR := image.Rect(W-dp(20)-dp(110), fy+(fuss-dp(32))/2, W-dp(20), fy+(fuss-dp(32))/2+dp(32))
	abR := image.Rect(okR.Min.X-dp(12)-dp(100), okR.Min.Y, okR.Min.X-dp(12), okR.Max.Y)
	okAn := t.bereit()
	for _, kk := range []struct {
		z    int
		r    image.Rectangle
		text string
	}{{wzAbbrechen, abR, i18n.T("Cancel")}, {wzExportieren, okR, i18n.T("Export…")}} {
		c := &t.knopf[kk.z]
		g, tc := farbeLinie, farbeText
		if kk.z == wzExportieren {
			g, tc = farbeAuswahl, farbeWeiss
			if !okAn {
				g, tc = farbeLinie, farbeNebentext
			}
		}
		if c.Hovered() && (kk.z != wzExportieren || okAn) {
			g = farbeGrund
			if kk.z == wzExportieren {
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
		zustand, zc = fmt.Sprintf(i18n.T("Could not export: %v"), exportFehlerText(t.vorlage.err, "")), farbeRot
	default:
		zustand = i18n.T("Drag to move both halves, Ctrl+wheel zooms.")
	}
	// links: „Include metadata“ und „Properties…“ (ADR-0077 Punkt 5), dahinter der Zustand, wenn Platz bleibt; ein
	// Fehler der Vorschau bekommt die ganze Breite (Kritik 08.12. K-8).
	if t.vorlage != nil && t.vorlage.err != nil {
		t.rahmen[wzMetadaten], t.rahmen[wzEigenschaft] = image.Rectangle{}, image.Rectangle{}
		s := e.tafelText(gtx, zustand, unit.Sp(12), zc, abR.Min.X-dp(32), 2, false)
		s.setze(gtx, image.Pt(dp(20), fy+(fuss-s.groesse.Y)/2))
		rand.Pop()
		off.Pop()
		return
	}
	x := e.zeichneFussMetadaten(gtx, image.Rect(dp(20), fy+(fuss-dp(32))/2, abR.Min.X-dp(12), fy+(fuss+dp(32))/2),
		fenster, ring, &t.knopf[wzMetadaten], &t.knopf[wzEigenschaft], &t.rahmen[wzMetadaten], &t.rahmen[wzEigenschaft],
		t.ziel == wzMetadaten, t.ziel == wzEigenschaft)
	if rest := abR.Min.X - dp(12) - x; rest >= dp(80) {
		s := e.tafelText(gtx, zustand, unit.Sp(12), zc, rest, 2, false)
		s.setze(gtx, image.Pt(x, fy+(fuss-s.groesse.Y)/2))
	}
	rand.Pop()
	off.Pop()
}

// zeichneWebHalbe zeichnet eine Hälfte: Schachbrett, darauf den Ausschnitt quelle von b an der Stelle ziel.
func (e *editor) zeichneWebHalbe(gtx layout.Context, i int, r image.Rectangle, b image.Image, quelle, ziel image.Rectangle) {
	t := &e.web
	paint.FillShape(gtx.Ops, farbeTafelDunkel, clip.Rect(r).Op())
	cl := clip.Rect(r).Push(gtx.Ops)
	o := op.Offset(r.Min).Push(gtx.Ops)
	if b != nil && !ziel.Empty() {
		sichtbar := ziel.Intersect(image.Rectangle{Max: r.Size()})
		e.seite.fw.schachIn(gtx, sichtbar, gtx.Dp(8))
		bo, gross := t.merk[i].fuer(b, quelle, ziel.Size())
		sx, sy := float32(ziel.Dx())/float32(max(1, gross.X)), float32(ziel.Dy())/float32(max(1, gross.Y))
		a := op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(sx, sy)).Offset(f32.Pt(float32(ziel.Min.X), float32(ziel.Min.Y)))).Push(gtx.Ops)
		bo.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		a.Pop()
	}
	ziehZ := clip.Rect(image.Rectangle{Max: r.Size()}).Push(gtx.Ops)
	event.Op(gtx.Ops, &t.halb[i])
	if t.halb[i].zieht {
		pointer.CursorGrabbing.Add(gtx.Ops)
	} else {
		pointer.CursorGrab.Add(gtx.Ops)
	}
	ziehZ.Pop()
	o.Pop()
	cl.Pop()
	paint.FillShape(gtx.Ops, farbeLinie, clip.Stroke{Path: clip.Rect(r).Path(), Width: float32(gtx.Dp(1))}.Op())
}

// zeichneWebBedienung zeichnet Format, Dithering und Zoom (erste Zeile) und den Regler (zweite Zeile); schmal steht
// Dithering in einer eigenen Zeile dazwischen (webLagen gibt dafür Platz).
func (e *editor) zeichneWebBedienung(gtx layout.Context, r image.Rectangle, schmal bool, fenster func(image.Rectangle) image.Rectangle,
	ring func(image.Rectangle), halb, bild image.Point) {
	t := &e.web
	dp := gtx.Dp
	zeile := dp(dtZeileDp)
	for i := range t.rahmen[:wzAbbrechen] {
		t.rahmen[i] = image.Rectangle{}
	}
	feld := func(z int, x, w int, y int, wert string, liste, fehler bool) image.Rectangle {
		fr := image.Rect(x, y, x+w, y+zeile)
		g := farbeGrund
		if t.knopf[z].Hovered() {
			g = farbeLinie
		}
		paint.FillShape(gtx.Ops, g, clip.Rect(fr).Op())
		rc := farbeLinie
		if fehler {
			rc = farbeRot
		}
		paint.FillShape(gtx.Ops, rc, clip.Stroke{Path: clip.Rect(fr).Path(), Width: float32(dp(1))}.Op())
		s := e.tafelText(gtx, wert, unit.Sp(14), farbeText, max(0, fr.Dx()-dp(36)), 1, false)
		s.setze(gtx, image.Pt(fr.Min.X+dp(10), y+(zeile-s.groesse.Y)/2))
		if liste { // Auswahlfeld mit ▾ (ADR-0025 Nachtrag 8 Punkt 1)
			zeichneAufklappPfeil(gtx, image.Pt(fr.Max.X-dp(15), y+zeile/2), farbeText)
		}
		if t.ziel == z {
			ring(fr)
			if z == wzWert && !t.wNeu {
				cx := fr.Min.X + dp(10) + s.groesse.X + dp(1)
				paint.FillShape(gtx.Ops, farbeText, clip.Rect(image.Rect(cx, y+dp(6), cx+dp(1), y+zeile-dp(6))).Op())
			}
		}
		tafelKnopf(gtx, &t.knopf[z], fr)
		t.rahmen[z] = fenster(fr)
		return fr
	}
	beschr := func(s string, x, y, w int) int {
		tt := e.tafelText(gtx, s, unit.Sp(14), farbeText, w, 1, false)
		tt.setze(gtx, image.Pt(x, y+(zeile-tt.groesse.Y)/2))
		return x + tt.groesse.X + dp(10)
	}

	// erste Zeile: Format links, Dithering daneben, Zoom rechts
	y := r.Min.Y
	x := beschr(i18n.T("Format"), r.Min.X, y, dp(80))
	fb := min(dp(190), max(dp(110), r.Dx()/3))
	f := feld(wzFormat, x, fb, y, t.v.format.name(), true, false)
	zb := min(dp(150), max(dp(100), r.Dx()/4))
	zr := feld(wzZoom, r.Max.X-zb, zb, y, t.zoomText(halb, bild), false, false)
	dx, dy, rechts := f.Max.X+dp(16), y, zr.Min.X-dp(8)
	if schmal {
		dx, dy, rechts = r.Min.X+dp(4), y+zeile+dp(12), r.Max.X
	}
	if t.v.format.mitPalette() {
		y := dy
		if dx+dp(120) <= rechts {
			kr := image.Rect(dx, y+(zeile-dp(18))/2, dx+dp(18), y+(zeile+dp(18))/2)
			zeichneKaestchen(gtx, kr, t.v.dithering)
			tt := e.tafelText(gtx, i18n.T("Dithering"), unit.Sp(14), farbeText, rechts-kr.Max.X-dp(8), 1, false)
			tt.setze(gtx, image.Pt(kr.Max.X+dp(8), y+(zeile-tt.groesse.Y)/2))
			br := image.Rect(dx-dp(4), y, kr.Max.X+dp(8)+tt.groesse.X+dp(4), y+zeile)
			if t.ziel == wzDither {
				ring(br)
			}
			tafelKnopf(gtx, &t.knopf[wzDither], br)
			t.rahmen[wzDither] = fenster(br)
		}
	}

	// zweite Zeile: Qualität bzw. Farben als Regler mit Wertfeld
	y = dy + zeile + dp(12)
	if !schmal {
		y = r.Min.Y + zeile + dp(12)
	}
	if !t.v.format.mitRegler() { // WebP verlustfrei: kein Regler, ein Hinweis
		t.regler = image.Rectangle{}
		h := e.tafelText(gtx, i18n.T("Lossless: every pixel stays as it is."), unit.Sp(13), farbeNebentext, r.Dx(), 1, false)
		h.setze(gtx, image.Pt(r.Min.X, y+(zeile-h.groesse.Y)/2))
		return
	}
	name := i18n.T("Quality")
	if t.v.format.mitPalette() {
		name = i18n.T("Colors")
	}
	x = beschr(name, r.Min.X, y, dp(80))
	wb := dp(64)
	wr := feld(wzWert, r.Max.X-wb, wb, y, t.wText, false, !t.wGueltig())
	links, rechts := x, wr.Min.X-dp(16)
	if rechts <= links {
		t.regler = image.Rectangle{}
		return
	}
	rr := image.Rect(links, y, rechts, y+zeile)
	zeichneTafelRegler(gtx, rr, t.reglerLage()) // derselbe Regler wie in der Exporttafel
	t.regler = fenster(rr)
	reglerAnmelden(gtx, &t.regler, rr)
}
