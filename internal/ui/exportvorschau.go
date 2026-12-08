// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Exporttafel „Export“ (ADR-0025 Nachtrag 5): Vorschau vor dem Dateidialog. Modal wie die Drucktafel; der Abzug wird
// einmal gerendert, jede Wahl kodiert im Hintergrund neu (Dateigröße, JPEG mit Artefakten). „Export…“ öffnet danach
// den Dateidialog mit dem gewählten Format. Logik in exportvorschau_logik.go.

import (
	"fmt"
	"image"
	"image/color"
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

	"github.com/Andiministrator/schnapp/internal/export"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

// exportGrau sagt, warum die Exporttafel gerade nicht öffnet (leer: sie öffnet).
func (e *editor) exportGrau() string {
	switch {
	case e.dateidialogOffen():
		return i18n.T("Another file dialog is open. Close it first.")
	case e.s.Zieht() || e.wechsel.laedt || e.s.SpeichernLaeuft() || e.einf.laeuft:
		return i18n.T("Finish the current action first.")
	}
	return ""
}

// exportTafelOeffnen öffnet die Tafel (Strg+Umschalt+E, Datei → „Export…“): Abzug, Rendern in einer Goroutine.
func (e *editor) exportTafelOeffnen(gtx layout.Context) {
	if grund := e.exportGrau(); grund != "" {
		e.meldeNebenbei(grund, false)
		return
	}
	e.s.TextBestaetigen()
	if err := pruefeBudget(e.s.D); err != nil && !e.ohneGrenze {
		diagnoseEditor("Export: %v", err)
		e.meldeNebenbei(i18n.T("Could not export: the image has too many or too large annotations. Remove some first."), true)
		return
	}
	d, vv, err := e.vorschauFuer()
	if err != nil {
		e.meldeNebenbei(fmt.Sprintf(i18n.T("Could not export: %v"), exportFehlerText(err, "")), true)
		return
	}
	t := &e.ex
	t.oeffne(d)
	t.vv = vv
	// Festgehaltene und gestrichene Farben gelten für eine Aufnahme bis zur nächsten Schwärzung: Sonst trügen sie Farben
	// einer anderen Aufnahme oder eines inzwischen geschwärzten Bereichs in die Palette der Datei (F-1541, [S]-Anteil).
	if st := (listenStand{dok: e.s.D, schwaerz: e.s.D.SchwaerzStand()}); t.listenFuer != st {
		t.v.gif.fest, t.v.gif.weg, t.listenFuer = nil, nil, st
	}
	e.hilfeOffen = false
	gtx.Execute(key.FocusCmd{Tag: t})
}

// exportKodieren kodiert für die Vorschau (kodiereVorschau); Naht für Tests.
var exportKodieren = kodiereVorschau

// exportTafelArbeit holt Bild und Kodierung ab und startet das nächste Kodieren, wenn die Wahl sich geändert hat.
func (e *editor) exportTafelArbeit() {
	e.vorschauWeiter()
	t := &e.ex
	if t.ergebnis != nil {
		select {
		case k := <-t.ergebnis:
			t.laeuft = false
			if t.offen && k.gen == t.gen {
				t.kodiert = &k
				if k.palette != nil {
					t.palette = k.palette
					t.ordnePalette(k.palette)
				}
				if k.err != nil {
					diagnoseEditor("Exportvorschau: %v", k.err)
				}
			}
		default:
		}
	}
	if !t.offen || t.vorlage == nil || t.vorlage.err != nil || t.kodiert != nil || t.laeuft || e.kodierLaeufe.Load() > 0 {
		return
	}
	if t.ergebnis == nil {
		t.ergebnis = make(chan exportKodiert, 1)
	}
	t.laeuft = true
	v := t.v
	v.gif = v.gif.kopie() // die Listen ändert das Fenster weiter
	gen, d, b, og, ch, wecker, zahl := t.gen, t.d, t.vorlage.bild, e.ohneGrenze, t.ergebnis, e.wecker, &e.kodierLaeufe
	zahl.Add(1)
	go func() {
		k := exportKodieren(gen, d, b, v, og)
		zahl.Add(-1)
		ch <- k
		if wecker != nil {
			wecker.Anfordern()
		}
	}()
}

// exportTafelSchliessen schließt die Tafel; ein laufendes Rendern oder Kodieren läuft zu Ende und fällt weg.
func (e *editor) exportTafelSchliessen(gtx layout.Context) {
	e.tafelWahlZu()
	e.ex.schliesseOhneFokus()
	gtx.Execute(key.FocusCmd{Tag: e})
}

// exportTafelExportieren schließt die Tafel und öffnet den Dateidialog mit dem gewählten Format.
func (e *editor) exportTafelExportieren(gtx layout.Context) {
	t := &e.ex
	if !t.bereit() {
		return
	}
	// Geschrieben wird genau das Bild der Tafel (Sitzungs-Kritik B-2) mit ihrer Wahl (B-5).
	v := t.v
	v.gif = v.gif.kopie()
	if e.dateidialogOffen() || e.s.Zieht() || e.wechsel.laedt { // sonst schlösse die Tafel ohne Dialog (Kritik A-5)
		e.meldeNebenbei(i18n.T("Finish the current action first."), false)
		return
	}
	auftrag := &exportAuftrag{d: t.d, bild: t.vorlage.bild, v: v, angaben: e.exportAngabenGezeigt(!t.rahmen[ezMetadaten].Empty())}
	e.exportTafelSchliessen(gtx)
	e.exportStarten()
	if e.exportOffen {
		e.exAuftrag = auftrag
	}
}

// exportFilter sind die Tasten der Tafel.
func (e *editor) exportFilter() []event.Filter {
	f := []event.Filter{key.FocusFilter{Target: &e.ex}}
	for _, n := range []key.Name{key.NameEscape, key.NameReturn, key.NameEnter, key.NameSpace, key.NameTab,
		key.NameUpArrow, key.NameDownArrow, key.NameLeftArrow, key.NameRightArrow, key.NameDeleteBackward,
		key.NameHome, key.NameEnd} {
		f = append(f, key.Filter{Name: n, Optional: key.ModShift | key.ModAlt}) // Alt+↓ öffnet die Liste (Nachtrag 8)
	}
	f = append(f, key.Filter{Name: key.NamePageUp}, key.Filter{Name: key.NamePageDown}) // rollen den Inhalt
	return f
}

// exportTafelAuswerten verarbeitet Klicks und Tasten der offenen Tafel; läuft im Bild vor allen anderen.
func (e *editor) exportTafelAuswerten(gtx layout.Context) {
	e.exportTafelArbeit()
	t := &e.ex
	if !t.offen || e.et.offen { // „Properties…“ liegt darüber und hat Tasten und Klicks (ADR-0077 Punkt 5)
		return
	}
	t.roll.radLesen(gtx) // Mausrad über dem Inhalt rollt ihn (F-1543)
	for {
		if _, ok := gtx.Event(pointer.Filter{Target: t, Kinds: pointer.Press | pointer.Scroll,
			ScrollX: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20},
			ScrollY: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20}}); !ok {
			break
		}
	}
	if t.kreuz.Clicked(gtx) || t.knopf[ezAbbrechen].Clicked(gtx) {
		e.exportTafelSchliessen(gtx)
		return
	}
	if t.knopf[ezExportieren].Clicked(gtx) {
		t.fokusAuf(ezExportieren)
		e.exportTafelExportieren(gtx)
		if !t.offen {
			return
		}
	}
	if t.knopf[ezFormat].Clicked(gtx) { // Auswahlliste (ADR-0025 Nachtrag 8 Punkt 1)
		t.fokusAuf(ezFormat)
		e.tafelWahlOeffnen(false)
	}
	if t.knopf[ezSchalter].Clicked(gtx) { // Kästchen „Lossless“ bzw. „Reduce colors“ (Punkt 3)
		t.fokusAuf(ezSchalter)
		t.schalte()
	}
	if t.knopf[ezQualitaet].Clicked(gtx) {
		t.fokusAuf(ezQualitaet)
	}
	if t.knopf[ezMetadaten].Clicked(gtx) { // „Include metadata“ (ADR-0077 Punkt 5)
		t.fokusAuf(ezMetadaten)
		e.metadatenAn = !e.metadatenAn
	}
	if t.knopf[ezEigenschaft].Clicked(gtx) {
		t.fokusAuf(ezEigenschaft)
		e.eigenschaftenOeffnen(gtx)
		return
	}
	if t.knopf[ezFarben].Clicked(gtx) {
		t.fokusAuf(ezFarben)
	}
	if t.knopf[ezDither].Clicked(gtx) {
		t.fokusAuf(ezDither)
		t.v.gif.dithering = !t.v.gif.dithering
		t.geaendert()
	}
	e.exportReglerAuswerten(gtx)
	e.gifZeigerAuswerten(gtx, t.ecke.Sub(image.Pt(0, t.rollGez))) // Position liegt im gerollten Inhalt
	if e.menue.offen {
		// Die offene Liste der Formate bedient tasten wie jedes Menü (wie die Einstellungstafel). Das Fokusziel der Tafel
		// bleibt angemeldet: Sonst verwirft Gio es am Ende des Bilds, und der Fokus, den menueSchliesse beim Schließen
		// der Liste an die Tafel gibt, ginge ins Leere.
		for {
			if _, ok := gtx.Event(key.FocusFilter{Target: t}); !ok {
				break
			}
		}
		e.exportTafelArbeit()
		return
	}
	if !gtx.Focused(t) && !t.reglerZ {
		gtx.Execute(key.FocusCmd{Tag: t})
	}
	for {
		ev, ok := gtx.Event(e.exportFilter()...)
		if !ok {
			break
		}
		switch ev := ev.(type) {
		case key.EditEvent:
			t.tippe(ev.Text)
		case key.Event:
			if ev.State != key.Press {
				continue
			}
			if ev.Modifiers == 0 && (ev.Name == key.NamePageUp || ev.Name == key.NamePageDown) {
				k := &t.roll
				k.rollen, _ = rollTaste(ev.Name, k.rollen, k.rollMax, gtx.Dp(dtZeileDp), k.sicht.Dy())
				gtx.Execute(op.InvalidateCmd{})
				continue
			}
			switch t.taste(ev.Name, ev.Modifiers) {
			case efSchliessen:
				e.exportTafelSchliessen(gtx)
				return
			case efExportieren:
				e.exportTafelExportieren(gtx)
				if !t.offen {
					return
				}
			case efListe:
				e.tafelWahlOeffnen(true)
				e.exportTafelArbeit()
				return // die weiteren Tasten gehören der Liste (tasten)
			case efMetadaten:
				e.metadatenAn = !e.metadatenAn
			case efEigenschaften:
				e.eigenschaftenOeffnen(gtx)
				return // die weiteren Tasten gehören der Tafel „Properties…“
			}
		}
	}
	e.exportTafelArbeit() // eine geänderte Wahl kodiert sofort
}

// zeichneExportTafel zeichnet die offene Tafel über dem Editor.
func (e *editor) zeichneExportTafel(gtx layout.Context) {
	t := &e.ex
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
	breite := vorschauTafelBreite(gtx, mx.X)
	// Höhe des Inhalts: gemessen, nicht geschätzt (F-1543); passt sie nicht ins Fenster, rollt der Inhalt.
	_, rx0, _, _ := vorschauSpalten(gtx, breite, dp(dtSeiteDp))
	inhaltH := max(dp(dtSeiteDp)+dp(40), dp(20)+e.exportRechtsHoehe(gtx, breite, rx0)+dp(20))
	groesse := image.Pt(breite, min(kopf+inhaltH+fuss, max(dp(240), mx.Y-dp(16))))
	ecke := ganz.Size().Sub(groesse).Div(2)
	ecke = image.Pt(max(0, ecke.X), max(0, ecke.Y))
	t.ecke = ecke
	W, H := groesse.X, groesse.Y
	off := op.Offset(ecke).Push(gtx.Ops)
	rand := clip.Rect(image.Rectangle{Max: groesse}).Push(gtx.Ops)
	fenster := func(r image.Rectangle) image.Rectangle { return r.Add(ecke) }
	ring := func(r image.Rectangle) {
		paint.FillShape(gtx.Ops, farbeAkzent, clip.Stroke{Path: clip.Rect(r.Inset(-dp(3))).Path(), Width: float32(dp(2))}.Op())
	}
	paint.FillShape(gtx.Ops, farbeLeisteVoll, clip.Rect(image.Rectangle{Max: groesse}).Op())
	paint.FillShape(gtx.Ops, farbeFenster, clip.Rect(image.Rect(0, kopf, W, H-fuss)).Op())
	linie := func(r image.Rectangle) { paint.FillShape(gtx.Ops, farbeLinie, clip.Rect(r).Op()) }
	linie(image.Rect(0, kopf-dp(1), W, kopf))
	linie(image.Rect(0, H-fuss, W, H-fuss+dp(1)))
	paint.FillShape(gtx.Ops, farbeLinie, clip.Stroke{Path: clip.Rect(image.Rectangle{Max: groesse}).Path(), Width: float32(dp(1))}.Op())

	ti := e.tafelText(gtx, i18n.T("Export"), unit.Sp(17), farbeText, W-dp(80), 1, true)
	ti.setze(gtx, image.Pt(dp(20), (kopf-ti.groesse.Y)/2))
	kr := image.Rect(W-dp(16)-dp(32), (kopf-dp(32))/2, W-dp(16), (kopf-dp(32))/2+dp(32))
	if t.kreuz.Hovered() {
		paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(kr).Op())
	}
	zeichneKreuz(gtx, kr, dp(12), farbeText)
	tafelKnopf(gtx, &t.kreuz, kr)
	t.tafelR = fenster(image.Rectangle{Max: groesse})

	sicht := image.Rect(0, kopf, W, H-fuss)
	ic := clip.Rect(sicht).Push(gtx.Ops)
	rk := &t.roll
	rk.anmelden(sicht, gtx)
	rk.rollen = rollBegrenze(rk.rollen, rk.rollMax)
	t.rollGez = rk.rollen
	vers := op.Offset(image.Pt(0, -rk.rollen)).Push(gtx.Ops) // der Inhalt rollt (F-1543), Lagen in Inhaltskoordinaten
	fensterR := func(r image.Rectangle) image.Rectangle { return fenster(r).Sub(image.Pt(0, rk.rollen)) }
	x0, y0 := dp(20), kopf+dp(20)
	kasten, rx, feldX, feldB := vorschauSpalten(gtx, W, max(dp(96), min(dp(dtSeiteDp), H-fuss-y0-dp(20))))
	b := e.zeichneExportBild(gtx, image.Rect(x0, y0, x0+kasten, y0+kasten))
	t.bildR = image.Rectangle{}
	if t.mitPalette() && !b.Empty() {
		t.bildR = fensterR(b)
		e.bildZiel(gtx, b)
	}

	y := y0
	titel := func(s string) {
		tt := e.tafelText(gtx, s, unit.Sp(14), farbeText, feldX-rx-dp(8), 1, false)
		tt.setze(gtx, image.Pt(rx, y+(zeile-tt.groesse.Y)/2))
	}
	feld := func(z int, r image.Rectangle, wert string, fehler bool) {
		g := farbeGrund
		if t.knopf[z].Hovered() {
			g = farbeLinie
		}
		paint.FillShape(gtx.Ops, g, clip.Rect(r).Op())
		rc := farbeLinie
		if fehler {
			rc = farbeRot
		}
		paint.FillShape(gtx.Ops, rc, clip.Stroke{Path: clip.Rect(r).Path(), Width: float32(dp(1))}.Op())
		s := e.tafelText(gtx, wert, unit.Sp(14), farbeText, max(0, r.Dx()-dp(30)), 1, false)
		s.setze(gtx, image.Pt(r.Min.X+dp(10), r.Min.Y+(r.Dy()-s.groesse.Y)/2))
		if t.ziel == z {
			rk.fokus = r
			ring(r)
			if (z == ezQualitaet && !t.qNeu) || (z == ezFarben && !t.fNeu) {
				cx := r.Min.X + dp(10) + s.groesse.X + dp(1)
				paint.FillShape(gtx.Ops, farbeText, clip.Rect(image.Rect(cx, r.Min.Y+dp(6), cx+dp(1), r.Max.Y-dp(6))).Op())
			}
		}
		tafelKnopf(gtx, &t.knopf[z], r)
		t.rahmen[z] = fensterR(r)
	}
	// Auswahlfeld mit ▾ (ADR-0025 Nachtrag 8 Punkt 1): ein Klick klappt die Liste auf.
	auswahl := func(z int, name, wert string) {
		titel(name)
		r := image.Rect(feldX, y, feldX+feldB, y+zeile)
		feld(z, r, wert, false)
		zeichneAufklappPfeil(gtx, image.Pt(r.Max.X-dp(15), r.Min.Y+zeile/2), farbeText)
		y += zeile + abst
	}
	// Wertfeld mit Regler (Punkt 2): das Feld schmal, der Regler daneben oder in der Zeile darunter.
	unten := e.exportReglerUnten(gtx, W)
	wertRegler := func(z int, name, wert string, fehler bool) {
		titel(name)
		wb := min(feldB, dp(exWertDp))
		feld(z, image.Rect(feldX, y, feldX+wb, y+zeile), wert, fehler)
		links, rechts, ry := feldX+wb+dp(16), feldX+feldB, y
		if unten {
			y += zeile + abst
			links, rechts, ry = rx, W-dp(20), y
		}
		t.regler = image.Rectangle{}
		if rechts-links >= dp(24) {
			rr := image.Rect(links, ry, rechts, ry+zeile)
			zeichneTafelRegler(gtx, rr, t.reglerLage())
			t.regler = fensterR(rr)
			reglerAnmelden(gtx, &t.regler, rr)
		}
		y += zeile + abst
	}
	// Kästchen mit Text (Punkt 3): ein Klick oder die Leertaste schaltet.
	kaestchen := func(z int, text string, an bool) {
		kr := image.Rect(rx, y+(zeile-dp(18))/2, rx+dp(18), y+(zeile+dp(18))/2)
		zeichneKaestchen(gtx, kr, an)
		tt := e.tafelText(gtx, text, unit.Sp(14), farbeText, max(0, W-dp(20)-kr.Max.X-dp(8)), 1, false)
		tt.setze(gtx, image.Pt(kr.Max.X+dp(8), y+(zeile-tt.groesse.Y)/2))
		br := image.Rect(rx-dp(4), y, kr.Max.X+dp(8)+tt.groesse.X+dp(4), y+zeile)
		if t.ziel == z {
			rk.fokus = br
			ring(br)
		}
		tafelKnopf(gtx, &t.knopf[z], br)
		t.rahmen[z] = fensterR(br)
		y += zeile + abst
	}
	for _, z := range []int{ezSchalter, ezQualitaet, ezFarben, ezDither, ezPalette} {
		t.rahmen[z] = image.Rectangle{}
	}
	t.regler = image.Rectangle{}
	t.felderR = t.felderR[:0]
	auswahl(ezFormat, i18n.T("Format"), formatName(t.v.format))
	if t.mitSchalter() {
		text := i18n.T("Lossless")
		if t.v.format == export.PNG {
			text = i18n.T("Reduce colors")
		}
		kaestchen(ezSchalter, text, t.schalterAn())
	}
	if t.mitQualitaet() {
		wertRegler(ezQualitaet, i18n.T("Quality"), t.qText, !t.qGueltig())
	}
	if t.mitPalette() {
		wertRegler(ezFarben, i18n.T("Colors"), t.fText, !t.fGueltig())
		kaestchen(ezDither, i18n.T("Dithering"), t.v.gif.dithering)
		if len(t.gifFelder()) > 0 {
			fr := image.Rect(rx, y, W-dp(20), y+e.gifFelderHoehe(gtx, W-rx-dp(20)))
			e.zeichneGifFelder(gtx, fr, fensterR(image.Rectangle{}).Min)
			t.rahmen[ezPalette] = fensterR(fr)
			y = fr.Max.Y + abst
		}
	}
	for _, an := range e.exportAngaben() {
		a := e.tafelText(gtx, an.text, unit.Sp(12), an.farbe, W-rx-dp(20), 3, false)
		a.setze(gtx, image.Pt(rx, y))
		y += a.groesse.Y + dp(8)
	}
	t.rechtsGez = y - y0
	vers.Pop()
	rk.abschluss(gtx, max(y, y0+kasten)+dp(20), dp(8))
	rk.balken(gtx, sicht)
	ic.Pop()

	fy := H - fuss
	okR := image.Rect(W-dp(20)-dp(110), fy+(fuss-dp(32))/2, W-dp(20), fy+(fuss-dp(32))/2+dp(32))
	abR := image.Rect(okR.Min.X-dp(12)-dp(100), okR.Min.Y, okR.Min.X-dp(12), okR.Max.Y)
	okAn := t.bereit()
	for _, kk := range []struct {
		z    int
		r    image.Rectangle
		text string
	}{{ezAbbrechen, abR, i18n.T("Cancel")}, {ezExportieren, okR, i18n.T("Export…")}} {
		c := &t.knopf[kk.z]
		g, tc := farbeLinie, farbeText
		if kk.z == ezExportieren {
			g, tc = farbeAuswahl, farbeWeiss
			if !okAn {
				g, tc = farbeLinie, farbeNebentext
			}
		}
		if c.Hovered() && (kk.z != ezExportieren || okAn) {
			g = farbeGrund
			if kk.z == ezExportieren {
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
	}
	// links: „Include metadata“ und „Properties…“ (ADR-0077 Punkt 5), dahinter der Zustand, wenn Platz bleibt. Ein
	// Fehler der Vorschau hat Vorrang und bekommt die ganze Breite; ohne Vorschau gibt es nichts zu exportieren, also
	// auch keine Angaben (Kritik 08.12. K-8).
	if t.vorlage != nil && t.vorlage.err != nil {
		t.rahmen[ezMetadaten], t.rahmen[ezEigenschaft] = image.Rectangle{}, image.Rectangle{}
		s := e.tafelText(gtx, zustand, unit.Sp(12), zc, abR.Min.X-dp(32), 2, false)
		s.setze(gtx, image.Pt(dp(20), fy+(fuss-s.groesse.Y)/2))
		rand.Pop()
		off.Pop()
		return
	}
	x := e.zeichneFussMetadaten(gtx, image.Rect(dp(20), fy+(fuss-dp(32))/2, abR.Min.X-dp(12), fy+(fuss+dp(32))/2),
		fenster, ring, &t.knopf[ezMetadaten], &t.knopf[ezEigenschaft], &t.rahmen[ezMetadaten], &t.rahmen[ezEigenschaft],
		t.ziel == ezMetadaten, t.ziel == ezEigenschaft)
	if rest := abR.Min.X - dp(12) - x; zustand != "" && rest >= dp(80) {
		s := e.tafelText(gtx, zustand, unit.Sp(12), zc, rest, 2, false)
		s.setze(gtx, image.Pt(x, fy+(fuss-s.groesse.Y)/2))
	}
	rand.Pop()
	off.Pop()
}

// zeichneExportBild zeichnet das Bild eingepasst auf Schachbrett in r (bei JPEG und GIF das kodierte, sobald es da
// ist); Rückgabe: wo das Bild steht (leer ohne Bild).
func (e *editor) zeichneExportBild(gtx layout.Context, r image.Rectangle) image.Rectangle {
	t := &e.ex
	paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(r).Op())
	if t.vorlage == nil || t.vorlage.klein == nil {
		return image.Rectangle{}
	}
	k := t.vorlage.klein
	if t.kodiert != nil && t.kodiert.klein != nil { // JPEG, GIF und PNG mit Palette: das kodierte Bild
		k = t.kodiert.klein
	}
	kg := k.Bounds().Size()
	f := min(float64(r.Dx())/float64(kg.X), float64(r.Dy())/float64(kg.Y))
	w, h := max(1, int(float64(kg.X)*f+0.5)), max(1, int(float64(kg.Y)*f+0.5))
	bmin := image.Pt(r.Min.X+(r.Dx()-w)/2, r.Min.Y+(r.Dy()-h)/2)
	b := image.Rectangle{Min: bmin, Max: bmin.Add(image.Pt(w, h))}
	// Schachbrett unter Durchsichtigem (8 dp)
	q := max(2, gtx.Dp(8))
	for y := b.Min.Y; y < b.Max.Y; y += q {
		for x := b.Min.X; x < b.Max.X; x += q {
			c := schachHell // dasselbe Schachbrett wie auf der Leinwand (Sitzungs-Kritik B-8)
			if ((x-b.Min.X)/q+(y-b.Min.Y)/q)%2 == 1 {
				c = schachDunkel
			}
			paint.FillShape(gtx.Ops, c, clip.Rect(image.Rect(x, y, min(x+q, b.Max.X), min(y+q, b.Max.Y))).Op())
		}
	}
	cl := clip.Rect(b).Push(gtx.Ops)
	sx, sy := float32(w)/float32(kg.X), float32(h)/float32(kg.Y)
	a := op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(sx, sy)).Offset(f32.Pt(float32(b.Min.X), float32(b.Min.Y)))).Push(gtx.Ops)
	bo := paint.NewImageOp(k)
	bo.Filter = paint.FilterLinear
	if t.mitPalette() { // jedes Pixel in einer Farbe der Palette, auch vergrößert
		bo.Filter = paint.FilterNearest
	}
	bo.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	a.Pop()
	cl.Pop()
	return b
}

// exportAngabe ist eine Zeile der Angaben unter den Wahlfeldern.
type exportAngabe struct {
	text  string
	farbe color.NRGBA
}

// exportAngaben sind die Angaben unter den Wahlfeldern in der Reihenfolge des Zeichnens; Zeichnen und Messen
// (exportRechtsHoehe) lesen dieselbe Liste.
func (e *editor) exportAngaben() []exportAngabe {
	t := &e.ex
	var l []exportAngabe
	if t.d != nil {
		a := t.d.AusgabeGroesse()
		l = append(l, exportAngabe{fmt.Sprintf(i18n.T("Size %d × %d px"), a.X, a.Y), farbeNebentext})
	}
	switch {
	case t.kodiert == nil:
		l = append(l, exportAngabe{i18n.T("File size: …"), farbeNebentext})
	case t.kodiert.err != nil:
		l = append(l, exportAngabe{fmt.Sprintf(i18n.T("Could not export: %v"), exportFehlerText(t.kodiert.err, "")), farbeRot})
	default:
		l = append(l, exportAngabe{fmt.Sprintf(i18n.T("File size: %s"), groesseText(t.kodiert.bytes)), farbeText})
	}
	if t.mitQualitaet() && !t.qGueltig() {
		l = append(l, exportAngabe{i18n.T("Quality: 1 to 100."), farbeRot})
	}
	if t.v.format == export.WEBP && t.v.webp == 0 {
		l = append(l, exportAngabe{i18n.T("WebP: Lossless keeps every pixel; a quality from 1 to 100 makes the file smaller."), farbeNebentext})
	}
	if t.mitPalette() {
		if !t.fGueltig() {
			l = append(l, exportAngabe{i18n.T("Colors: 2 to 256."), farbeRot})
		}
		if t.v.format == export.PNG {
			l = append(l, exportAngabe{i18n.T("PNG with a palette: partly transparent pixels become fully transparent or opaque."), farbeNebentext})
		}
		l = append(l, exportAngabe{i18n.T("Click a color to keep it, again to remove it, a third time to free it. Click the preview to keep the color there."), farbeNebentext})
	}
	return append(l, exportAngabe{i18n.T("The file dialog that follows chooses the name and folder."), farbeNebentext})
}

// exWertDp ist die Breite des Wertfelds vor dem Regler (ADR-0025 Nachtrag 8 Punkt 2).
const exWertDp = 64

// exportReglerUnten meldet, ob der Regler bei der Tafelbreite W in einer eigenen Zeile unter dem Wertfeld steht: wenn
// neben dem Feld weniger als 100 dp blieben. Zeichnen und Messen fragen dasselbe.
func (e *editor) exportReglerUnten(gtx layout.Context, W int) bool {
	_, _, _, feldB := vorschauSpalten(gtx, W, gtx.Dp(dtSeiteDp))
	return feldB-min(feldB, gtx.Dp(exWertDp))-gtx.Dp(16) < gtx.Dp(100)
}

// exportRechtsHoehe ist die gemessene Höhe der rechten Spalte (Wahlfelder, Farbfelder, Angaben) bei der Tafelbreite W
// und dem linken Rand rx der Spalte.
func (e *editor) exportRechtsHoehe(gtx layout.Context, W, rx int) int {
	t := &e.ex
	dp := gtx.Dp
	zeile, abst := dp(dtZeileDp), dp(dtAbstandDp)
	n := 1 // Format
	regler := 0
	if t.mitSchalter() {
		n++ // Kästchen
	}
	if t.mitQualitaet() {
		n++
		regler++
	}
	if t.mitPalette() {
		n += 2 // Farben, Dithering
		regler++
	}
	if e.exportReglerUnten(gtx, W) {
		n += regler
	}
	h := n * (zeile + abst)
	if t.mitPalette() && len(t.gifFelder()) > 0 {
		h += e.gifFelderHoehe(gtx, W-rx-dp(20)) + abst
	}
	for _, a := range e.exportAngaben() {
		h += e.tafelText(gtx, a.text, unit.Sp(12), a.farbe, W-rx-dp(20), 3, false).groesse.Y + dp(8)
	}
	return h
}

// zeichneTafelRegler zeichnet einen Regler in r (Schiene mittig, gefüllt bis zur Lage x von 0 bis 1, Marke); wie der
// Regler der Web-Tafel.
func zeichneTafelRegler(gtx layout.Context, r image.Rectangle, x float64) {
	dp := gtx.Dp
	mitte := (r.Min.Y + r.Max.Y) / 2
	schiene := dp(4)
	px := r.Min.X + int(math.Round(min(1, max(0, x))*float64(r.Dx())))
	paint.FillShape(gtx.Ops, farbeLinie, clip.Rect(image.Rect(r.Min.X, mitte-schiene/2, r.Max.X, mitte+schiene/2)).Op())
	paint.FillShape(gtx.Ops, farbeNebentext, clip.Rect(image.Rect(r.Min.X, mitte-schiene/2, px, mitte+schiene/2)).Op())
	b := dp(4)
	marke(gtx, image.Rect(px-b, r.Min.Y+dp(5), px+b, r.Max.Y-dp(5)))
}

// exportReglerAuswerten setzt den Wert beim Drücken und Ziehen auf dem Regler; kodiert wird wie bei jeder Wahl im
// Hintergrund, die jüngste gewinnt (ADR-0025 Nachtrag 8 Punkt 2).
func (e *editor) exportReglerAuswerten(gtx layout.Context) {
	t := &e.ex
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
			z := t.reglerZiel()
			if pe.Buttons != pointer.ButtonPrimary || z < 0 || e.menue.offen {
				continue
			}
			t.fokusAuf(z)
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
