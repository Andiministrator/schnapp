// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Werkzeug „Bereich“ (ADR-0063, Karte #325 Teil a): Ameisenlinie und Griffe auf der Leinwand, Abschnitt „Area“ der
// rechten Leiste, Kontextmenü auf dem Bereich und die Handlungen, die die Oberfläche selbst ausführt (Kopieren und
// Ausschneiden über die Zwischenablage, Text aus dem Bereich). Den Bereich und die Änderungen am Dokument führt die
// Sitzung (canvas/bereich.go).

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"slices"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/icons"
	"github.com/Andiministrator/schnapp/internal/render"
	"github.com/Andiministrator/schnapp/internal/wlclip"
)

// bereichZustand ist der Zustand der Oberfläche zum Bereich: ein Ausschneiden, das nach gelungenem Kopieren abdeckt.
type bereichZustand struct {
	schneide      *canvas.Bereich // Bereich beim Auslösen von Strg+X; nil: kein Ausschneiden offen
	schneideStand uint64          // Stand des Dokuments beim Auslösen
	// ausschnitte zählt die gelungenen Ausschnitte; doppelnPerTaste erkennt daran, dass sein Strg+D einen anlegte.
	ausschnitte uint64
	// doppelnHaelt: Das Strg+D, das eben einen Ausschnitt anlegte, ist noch gedrückt (F-1461, F-1464). Nach dem
	// Ausschnitt ist der Bereich weg und der Ausschnitt gewählt; die Tastenwiederholung käme als Doppeln an.
	doppelnHaelt bool
}

// Strg+D gehalten nach einem Ausschnitt (F-1461, ADR-0063 Nachtrag 7 Punkt 18, F-1464): Gios Tastenereignis
// unterscheidet die Wiederholung nicht vom neuen Druck. Gio wiederholt aber nur, solange kein anderes Tastenereignis
// kommt (os_wayland: jedes Drücken oder Loslassen und der Verlust des Tastaturfokus beenden die Wiederholung). Also gilt
// jedes Strg+D als Wiederholung, bis ein anderes Tastenereignis ankommt: das Loslassen von D (mit oder ohne Strg) oder
// von Strg, ein Druck einer anderen Taste, oder das Fenster verliert den Fokus. Keine Zeitfrist: Die Wiederholung kann
// beliebig spät einsetzen (Verzögerung in den Tastatur-Einstellungen). Nur der Tastenweg setzt die Sperre und nur er
// wird gesperrt; Leiste, Menü und Kontextmenü legen den Ausschnitt an bzw. doppeln wie immer.

// doppelnPerTaste führt ein gedrücktes Strg+D aus, außer es ist die Wiederholung des Strg+D, das einen Ausschnitt
// anlegte; legt es selbst einen an, gilt die Sperre bis zum nächsten anderen Tastenereignis.
func (e *editor) doppelnPerTaste(gtx layout.Context) {
	if e.ber.doppelnHaelt {
		return
	}
	vor := e.ber.ausschnitte
	e.fuehreAus(gtx, aktDoppeln, false)
	e.ber.doppelnHaelt = e.ber.ausschnitte != vor
}

// istStrgD meldet, ob k ein Druck von Strg+D ist, wie ihn die Tastenwiederholung des Ausschnitts schickt.
func istStrgD(k key.Event) bool {
	return k.State == key.Press && k.Name == "D" && k.Modifiers == key.ModShortcut
}

// doppelnHaltenFolgen hebt die Sperre bei jedem Tastenereignis außer einem weiteren Strg+D auf.
func (e *editor) doppelnHaltenFolgen(k key.Event) {
	if e.ber.doppelnHaelt && !istStrgD(k) {
		e.ber.doppelnHaelt = false
	}
}

// doppelnHaltenFilter sind, solange die Sperre gilt, die Filter für das Loslassen von D und Strg mit jedem Umschalter
// (das Kürzel Strg+D allein sähe D nicht, wenn Strg zuerst losgelassen wird). Ohne Sperre keine: ein einfaches D
// bleibt dann unberührt.
func (e *editor) doppelnHaltenFilter() []key.Filter {
	if !e.ber.doppelnHaelt {
		return nil
	}
	alle := key.ModShortcut | key.ModCtrl | key.ModShift | key.ModAlt | key.ModSuper | key.ModCommand
	return []key.Filter{{Name: "D", Optional: alle}, {Name: key.NameCtrl, Optional: alle},
		{Name: key.NameCommand, Optional: alle}}
}

// bereichAktionen sind die Handlungen der Leiste „Area“ in ihrer Reihenfolge (zwei Spalten).
// Der Ausschnitt (Teil c) ist aktDoppeln: Strg+D wirkt mit stehendem Bereich auf ihn wie Strg+C, Strg+X und Entf
// (bereichWirkung, ADR-0063 Nachtrag 7).
var bereichAktionen = []aktion{aktKopieren, aktAusschneiden, aktLoeschen, aktBereichZuschneiden,
	aktBereichSchwaerzen, aktBereichVerpixeln, aktBereichWeich, aktTextKopieren, aktBereichSpotlight, aktDoppeln}

// bereichLeiste ist der Abschnitt „Area“ der rechten Leiste: drei Knöpfe der Form, dann die Handlungen.
type bereichLeiste struct {
	form       [3]widget.Clickable
	formRahmen [3]image.Rectangle
	akt        [10]widget.Clickable
	aktRahmen  [10]image.Rectangle
	hinweis    string
}

// leeren vergisst die Lage vom letzten Bild (der Abschnitt wird nicht gezeigt).
func (k *bereichLeiste) leeren() {
	k.formRahmen, k.aktRahmen, k.hinweis = [3]image.Rectangle{}, [10]image.Rectangle{}, ""
}

// alle sind die Knöpfe, wenn sie gezeigt werden (fokussierterKnopf).
func (k *bereichLeiste) alle() []*widget.Clickable {
	if k.formRahmen[0].Empty() {
		return nil
	}
	c := []*widget.Clickable{&k.form[0], &k.form[1], &k.form[2]}
	for i := range k.akt {
		c = append(c, &k.akt[i])
	}
	return c
}

// bereichFormName ist der Name einer Form des Bereichs.
func bereichFormName(f canvas.BereichForm) string {
	switch f {
	case canvas.BereichEllipse:
		return i18n.TK("area shape", "Ellipse")
	case canvas.BereichLasso:
		return i18n.TK("area shape", "Lasso")
	}
	return i18n.TK("area shape", "Rectangle")
}

// bereichEintrag ist der Eintrag einer Handlung am Bereich (Leiste, Kontextmenü, Menü Bearbeiten): Text, an, und die
// Erklärung, wenn sie grau ist.
func (e *editor) bereichEintrag(a aktion) menueEintrag {
	s := e.s
	en := menueEintrag{akt: a, an: s.BereichSteht()}
	grund := func(g canvas.BereichGrund) {
		en.an = g == canvas.BereichGeht
		en.erklaerung = bereichGrundText(g)
	}
	switch a {
	case aktKopieren:
		en.text = i18n.T("Copy area")
	case aktAusschneiden:
		en.text = i18n.T("Cut area")
		grund(s.BereichAbdeckenGrund())
	case aktLoeschen:
		en.text = i18n.T("Delete area")
		grund(s.BereichAbdeckenGrund())
	case aktBereichZuschneiden:
		en.text, en.an = i18n.T("Crop to area"), s.KannBereichZuschneiden()
	case aktBereichSchwaerzen:
		en.text = i18n.T("Redact")
		grund(s.BereichSchwaerzenGrund(canvas.SchwaerzSchwarz))
	case aktBereichVerpixeln:
		en.text = i18n.T("Pixelate")
		grund(s.BereichSchwaerzenGrund(canvas.SchwaerzMosaik))
	case aktBereichWeich:
		en.text = i18n.T("Blur")
		grund(s.BereichSchwaerzenGrund(canvas.SchwaerzWeich))
	case aktTextKopieren:
		en.text = i18n.T("Copy text from area")
		if t := e.ocrGrau(); t != "" {
			en.an, en.erklaerung = false, t
		}
	case aktBereichSpotlight:
		en.text = i18n.T("Spotlight from area")
		grund(s.BereichSpotlightGrund())
	case aktDoppeln: // Ausschnitt (Teil c)
		en.text = i18n.T("Excerpt from area")
		grund(s.BereichAusschnittGrund())
	}
	if !s.BereichSteht() {
		en.an, en.erklaerung = false, ""
	}
	return en
}

// ausschnittEintrag ist der Eintrag „Excerpt from area“ im Menü Bearbeiten (Teil c): Strg+D steht in der Übersicht F1
// schon beim Menü Ebene als Doppeln.
func (e *editor) ausschnittEintrag() menueEintrag {
	en := e.bereichEintrag(aktDoppeln)
	en.nichtInHilfe = true
	return en
}

// bereichOder liefert den Eintrag en des Menüs Bearbeiten, solange kein Bereich steht, sonst den Eintrag seiner
// Handlung am Bereich („Copy area“ …, ADR-0063 Konsequenzen); die Trennlinie bleibt.
func (e *editor) bereichOder(en menueEintrag) menueEintrag {
	if e.s == nil || !e.s.BereichSteht() {
		return en
	}
	b := e.bereichEintrag(en.akt)
	b.gruppe = en.gruppe
	return b
}

// bereichEintraege sind die Einträge des Kontextmenüs auf dem Bereich (ADR-0063 Punkt 3).
func (e *editor) bereichEintraege() []menueEintrag {
	var en []menueEintrag
	for _, a := range bereichAktionen {
		m := e.bereichEintrag(a)
		m.gruppe = a == aktBereichZuschneiden || a == aktTextKopieren || a == aktBereichSpotlight
		en = append(en, m)
	}
	return en
}

// bereichGrundText erklärt, warum eine Handlung am Bereich nicht geht (leer: sie geht).
func bereichGrundText(g canvas.BereichGrund) string {
	switch g {
	case canvas.BereichKeinLasso: // Spotlight aus dem Bereich (Teil b)
		return i18n.T("A spotlight needs a rectangle or ellipse area.")
	case canvas.BereichAusschnittLasso: // Ausschnitt aus dem Bereich (Teil c)
		return i18n.T("An excerpt needs a rectangle or ellipse area.")
	case canvas.BereichMehrteilig: // Spotlight, Ausschnitt aus einem Bereich mit mehreren Teilen (Teil c)
		return i18n.T("This needs a single area; this one has several parts.")
	case canvas.BereichZuKomplex: // sehr viele Punkte über vielen Nähten (Teil b)
		return i18n.T("The area is too complex here. Draw it with fewer turns.")
	case canvas.BereichOhneBild:
		return i18n.T("The area holds no part of the image.")
	case canvas.BereichFormLeer: // keine Pixelmitte in Ellipse oder Lasso (F-1441)
		return i18n.T("The shape holds no pixel centre of the image. Draw it larger.")
	case canvas.BereichVoll:
		return fmt.Sprintf(i18n.T("The limit of %d annotations is reached. Delete some to add more."), document.MaxObjekte)
	case canvas.BereichGesperrt: // Speichern, Laden, ein Zug am Dokument (F-1409)
		return i18n.T("Finish the current action first.")
	case canvas.BereichSchonGetan: // dieselbe Handlung am selben Bereich, Tastenwiederholung (F-1406)
		return i18n.T("Already done to this area. Move or resize the area, or undo, to do it again.")
	}
	return ""
}

// bereichWirkung ist die Handlung a am stehenden Bereich (nil: a gilt nicht dem Bereich). Strg+C, Strg+X, Entf und
// Strg+Umschalt+T wirken auf den Bereich, solange er steht (ADR-0063 Konsequenzen).
func (e *editor) bereichWirkung(a aktion) func(layout.Context) {
	if e.s == nil || e.bibl.offen || !e.s.BereichSteht() { // die volle Ansicht der Bibliothek hat ihre eigenen
		return nil
	}
	switch a {
	case aktKopieren:
		return func(layout.Context) { e.bereichKopieren(false) }
	case aktAusschneiden:
		return func(layout.Context) { e.bereichKopieren(true) }
	case aktLoeschen:
		return func(layout.Context) { e.bereichAbdecken() }
	case aktTextKopieren:
		return func(layout.Context) { e.bereichText() }
	case aktDoppeln: // Strg+D: Ausschnitt (Teil c, Nachtrag 7)
		return func(layout.Context) { e.bereichAusschnitt() }
	}
	return nil
}

// bereichAusschnitt legt aus dem Bereich einen Ausschnitt an (Strg+D, Leiste, Kontextmenü, Menü Bearbeiten), oder sagt,
// warum nicht; danach ist er gewählt (Werkzeug Auswählen).
func (e *editor) bereichAusschnitt() {
	if _, g := e.s.BereichAusschnitt(i18n.T("Excerpt")); g != canvas.BereichGeht {
		if t := bereichGrundText(g); t != "" {
			e.melde(t, g == canvas.BereichVoll)
		}
		return
	}
	e.ber.ausschnitte++ // per Taste: ein gehaltenes Strg+D doppelt den frischen Ausschnitt nicht (doppelnPerTaste)
}

// bereichSchwaerzen macht den Bereich unkenntlich (B, P, U, Leiste, Kontextmenü), oder sagt, warum nicht.
func (e *editor) bereichSchwaerzen(art canvas.SchwaerzArt) {
	if g := e.s.BereichSchwaerzen(art); g != canvas.BereichGeht {
		if t := bereichGrundText(g); t != "" {
			e.melde(t, false)
		}
		return
	}
	e.bildNeu()
	if a, ok := e.s.NimmErsetzt(); ok {
		if a == canvas.SchwaerzWeich {
			e.melde(i18n.T("Too narrow to blur; the area was blacked out instead."), false)
		} else {
			e.melde(i18n.T("Too narrow to pixelate; the area was blacked out instead."), false)
		}
	}
}

// bereichSchwaerzArt ist die Art, die die Werkzeugtaste w auf den Bereich anwendet (B, P, U; ADR-0063 Punkt 3).
func bereichSchwaerzArt(w canvas.Werkzeug) (canvas.SchwaerzArt, bool) {
	switch w {
	case canvas.WerkzeugSchwaerzen:
		return canvas.SchwaerzSchwarz, true
	case canvas.WerkzeugVerpixeln:
		return canvas.SchwaerzMosaik, true
	case canvas.WerkzeugWeichzeichnen:
		return canvas.SchwaerzWeich, true
	}
	return 0, false
}

// bereichSpotlight legt ein Spotlight in Form des Bereichs an (Leiste, Kontextmenü, Menü Bearbeiten), oder sagt, warum
// nicht.
func (e *editor) bereichSpotlight() {
	if _, g := e.s.BereichSpotlight(); g != canvas.BereichGeht {
		if t := bereichGrundText(g); t != "" {
			e.melde(t, g == canvas.BereichVoll)
		}
	}
}

// bereichZuschneiden schneidet auf den Rahmen des Bereichs zu.
func (e *editor) bereichZuschneiden() {
	if e.s.BereichZuschneiden() {
		e.bildNeu()
	}
	e.meldeAnsicht()
}

// abdeckMeldung sagt nach dem Löschen, was geschah (ADR-0063 Punkt 3a).
func abdeckMeldung() string {
	return i18n.T("Erased as a cover — the original stays in the Schnapp file. Use Redact (B) for secrets.")
}

// bereichAbdecken löscht den Bereich als Abdeckung (Entf, ADR-0063 Punkt 3a).
func (e *editor) bereichAbdecken() {
	b, ok := e.s.Bereich()
	if !ok {
		return
	}
	if _, g := e.s.BereichAbdecken(b, i18n.T("Erased area")); g != canvas.BereichGeht {
		if t := bereichGrundText(g); t != "" {
			e.melde(t, g == canvas.BereichVoll) // die Grenze hält; die übrigen Gründe sind gleich wieder vorbei
		}
		return
	}
	e.melde(abdeckMeldung(), false)
}

// bereichText erkennt den Text im Bereich, ohne den Bereichsmodus (ADR-0063 Punkt 3); bei einer Ellipse im umgebenden
// Rahmen (Nachtrag 1).
func (e *editor) bereichText() {
	if t := e.ocrGrau(); t != "" {
		e.melde(t, false)
		return
	}
	if px, ok := e.s.BereichPixel(); ok {
		e.ocrStarten(px)
	}
}

// bereichKopieren legt den Bereich als PNG in die Zwischenablage, wie man ihn sieht: Bild mit Beschriftungen, in
// Ansichtspixeln (ADR-0063 Punkt 3, Nachtrag 1), außerhalb einer Ellipse durchsichtig; nie Objekte. Rendern und Übergabe
// laufen wie beim Kopieren des Bilds auf einem Abzug in einer Goroutine (kopierAntwort). ausschneiden: nach gelungenem
// Kopieren den Bereich als Abdeckung löschen (kopierenAbholen), nur bei unverändertem Stand (wie F-989).
func (e *editor) bereichKopieren(ausschneiden bool) {
	if e.kopierLaeuft {
		e.melde(i18n.T("Copying is already in progress."), false)
		return
	}
	b, ok := e.s.Bereich()
	px, ok2 := b.Pixel(e.s.D.Groesse())
	if !ok || !ok2 {
		return
	}
	if ausschneiden {
		if g := e.s.BereichAbdeckenGrund(); g != canvas.BereichGeht {
			e.melde(bereichGrundText(g), g == canvas.BereichVoll)
			return
		}
	}
	if !e.kopierBudgetPasst() {
		return
	}
	abzug, err := e.s.D.Abzug()
	if err != nil {
		e.melde(i18n.T("Could not copy: finish the current action first."), true)
		return
	}
	e.kopierLaeuft, e.kopierStart, e.kopierStand = true, time.Now(), e.s.D.Stand()
	e.ber.schneide = nil
	if ausschneiden {
		bb := b
		e.ber.schneide, e.ber.schneideStand = &bb, e.s.D.Stand()
	}
	e.melde(i18n.T("Copying…"), false)
	if e.kopierAntwort == nil {
		e.kopierAntwort = make(chan kopierErgebnis, 1)
	}
	ch, wecker := e.kopierAntwort, e.wecker
	go func() {
		var r kopierErgebnis
		daten, err := bereichPNG(abzug, b, px)
		switch {
		case err != nil:
			r.err = err
		default:
			if err := halteZwischenablage(daten, wlclip.ArtBild); err != nil {
				diagnoseEditor("Halter der Zwischenablage nicht gestartet, Fenster bietet selbst an: %v", err)
				r.daten = daten
			}
		}
		ch <- r
		if wecker != nil {
			wecker.Anfordern()
		}
	}()
}

// bereichPNG ist das PNG des Bereichs b (Pixel px der Ansicht) aus dem Dokument d: render.Ansicht (mit Beschriftungen,
// ohne Bildeffekte und Ausgabeskala), beschnitten auf px; Pixel, deren Mitte außerhalb einer Ellipse liegt, werden
// durchsichtig. Ohne Metadaten (Kernprinzip 3).
func bereichPNG(d *document.Dokument, b canvas.Bereich, px image.Rectangle) ([]byte, error) {
	bild, err := render.Ansicht(d)
	if err != nil {
		return nil, err
	}
	px = px.Intersect(bild.Bounds())
	aus := image.NewNRGBA(image.Rectangle{Max: px.Size()})
	drin := b.PixelMaske(px) // Ellipse und Lasso: Mitte in der Form (Teil b)
	for y := px.Min.Y; y < px.Max.Y; y++ {
		for x := px.Min.X; x < px.Max.X; x++ {
			if drin[(y-px.Min.Y)*px.Dx()+x-px.Min.X] {
				aus.SetNRGBA(x-px.Min.X, y-px.Min.Y, bild.NRGBAAt(x, y))
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, aus); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// bereichAusschneidenAbholen deckt nach gelungenem Kopieren eines Ausschneidens den Bereich ab (kopierenAbholen) und
// liefert die Meldung dazu (leer: kein Ausschneiden offen).
func (e *editor) bereichAusschneidenAbholen() string {
	b := e.ber.schneide
	if b == nil {
		return ""
	}
	e.ber.schneide = nil
	if e.s.D.Stand() != e.ber.schneideStand {
		return i18n.T("Copied to the clipboard; the area was not erased because the image changed. Press Ctrl+X again to erase it.")
	}
	if _, g := e.s.BereichAbdecken(*b, i18n.T("Erased area")); g != canvas.BereichGeht {
		return i18n.T("Copied to the clipboard; the area was not erased. Press Ctrl+X again to erase it.")
	}
	return i18n.T("Cut to the clipboard. Erased as a cover — the original stays in the Schnapp file. Use Redact (B) for secrets.")
}

// --- Leinwand ---

// zeichneBereich zeigt den Bereich als Ameisenlinie (schwarz-weiß gestrichelt, nicht bewegt; ADR-0063 Punkt 2) mit
// acht Griffen am umgebenden Rahmen, in Fensterpixeln.
func (e *editor) zeichneBereich(gtx layout.Context) {
	b, a, c, ok := e.s.BereichZeigen()
	if !ok {
		return
	}
	r := document.R(a, c)
	// Je Teil eine geschlossene Ameisenlinie; ein mehrteiliger Bereich zeigt die Umrisse aller Teile, auch wo sie sich
	// überlappen (Teil c, ADR-0063 Nachtrag 7).
	var zuege [][]f32.Point
	for _, t := range b.Einzelteile() {
		zuege = append(zuege, e.bereichUmrissFenster(t))
	}
	breite := float32(max(1, gtx.Dp(1)))
	strich := func(teil []f32.Point, farbe color.NRGBA) {
		if len(teil) < 2 {
			return
		}
		var p clip.Path
		p.Begin(gtx.Ops)
		p.MoveTo(teil[0])
		for _, q := range teil[1:] {
			p.LineTo(q)
		}
		paint.FillShape(gtx.Ops, farbe, clip.Stroke{Path: p.End(), Width: breite}.Op())
	}
	for _, pts := range zuege {
		strich(pts, color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}) // weiß darunter, schwarze Striche darüber
		for _, teil := range ameisenStriche(pts, float32(gtx.Dp(4))) {
			strich(teil, color.NRGBA{A: 0xFF})
		}
	}
	if !e.s.BereichGriffe() {
		return
	}
	h := gtx.Dp(4)
	rund := func(x, y float64) image.Point { return image.Pt(int(math.Round(x)), int(math.Round(y))) }
	mx, my := (r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2
	for _, m := range []image.Point{rund(r.Min.X, r.Min.Y), rund(mx, r.Min.Y), rund(r.Max.X, r.Min.Y), rund(r.Max.X, my),
		rund(r.Max.X, r.Max.Y), rund(mx, r.Max.Y), rund(r.Min.X, r.Max.Y), rund(r.Min.X, my)} {
		q := image.Rect(m.X-h, m.Y-h, m.X+h, m.Y+h)
		paint.FillShape(gtx.Ops, farbeText, clip.Rect(q).Op())
		rahmen(gtx.Ops, q, gtx.Dp(1), farbeAuswahl)
	}
}

// bereichUmrissFenster ist der geschlossene Umriss des einfachen Bereichs t in Fensterpunkten: Linienzug des Lassos,
// Punkte auf der Ellipse, die vier Ecken des Rechtecks; der erste Punkt steht am Ende noch einmal.
func (e *editor) bereichUmrissFenster(t canvas.Bereich) []f32.Point {
	r := document.R(e.s.Abb.ZuFenster(t.Rahmen.Min), e.s.Abb.ZuFenster(t.Rahmen.Max))
	var pts []f32.Point
	switch t.Form {
	case canvas.BereichLasso: // Linienzug in Fensterpunkten, geschlossen (Teil b)
		for _, q := range append(slices.Clip(t.Punkte), t.Punkte[0]) { // Clip: nie in fremde Kapazität (Kritik #325 b, B-3)
			f := e.s.Abb.ZuFenster(q)
			pts = append(pts, f32.Pt(float32(f.X), float32(f.Y)))
		}
	case canvas.BereichEllipse:
		rx, ry := r.Breite()/2, r.Hoehe()/2
		mx, my := r.Min.X+rx, r.Min.Y+ry
		n := max(32, min(4096, int(math.Ceil(2*math.Pi*math.Max(rx, ry)/2))))
		for i := 0; i <= n; i++ {
			w := 2 * math.Pi * float64(i) / float64(n)
			pts = append(pts, f32.Pt(float32(mx+rx*math.Cos(w)), float32(my+ry*math.Sin(w))))
		}
	default:
		pts = []f32.Point{f32.Pt(float32(r.Min.X), float32(r.Min.Y)), f32.Pt(float32(r.Max.X), float32(r.Min.Y)),
			f32.Pt(float32(r.Max.X), float32(r.Max.Y)), f32.Pt(float32(r.Min.X), float32(r.Max.Y)),
			f32.Pt(float32(r.Min.X), float32(r.Min.Y))}
	}
	return pts
}

// ameisenStriche zerlegt den Linienzug pts in Stücke der Länge l und liefert jedes zweite (die schwarzen Striche der
// Ameisenlinie), über Ecken hinweg fortlaufend.
func ameisenStriche(pts []f32.Point, l float32) [][]f32.Point {
	if l <= 0 || len(pts) < 2 {
		return nil
	}
	var aus [][]f32.Point
	var teil []f32.Point
	schwarz, rest := true, l
	teil = append(teil, pts[0])
	for i := 1; i < len(pts); i++ {
		a, b := pts[i-1], pts[i]
		for {
			d := b.Sub(a)
			lang := float32(math.Hypot(float64(d.X), float64(d.Y)))
			if lang <= rest {
				rest -= lang
				if schwarz {
					teil = append(teil, b)
				}
				break
			}
			m := a.Add(d.Mul(rest / lang))
			if schwarz {
				aus = append(aus, append(teil, m))
				teil = nil
			} else {
				teil = []f32.Point{m}
			}
			schwarz, rest, a = !schwarz, l, m
		}
	}
	if schwarz && len(teil) > 1 {
		aus = append(aus, teil)
	}
	return aus
}

// --- Rechte Leiste ---

// bereichLeisteAuswerten verarbeitet Klicks auf Form und Handlungen; während des Speicherns ruht das Bearbeiten.
func (e *editor) bereichLeisteAuswerten(gtx layout.Context) {
	k := &e.bereichL
	for j, f := range canvas.BereichFormen {
		for {
			c, ok := k.form[j].Update(gtx)
			if !ok {
				break
			}
			switch {
			case !e.seiteAn():
			case c.Modifiers.Contain(key.ModShortcut): // Strg+Klick: nur für den nächsten Teil (Teil c, Nachtrag 7)
				e.s.SetzeBereichFormNeu(f)
			default:
				e.s.SetzeBereichForm(f)
			}
		}
	}
	for j, a := range bereichAktionen {
		if k.akt[j].Clicked(gtx) && e.seiteAn() && e.bereichEintrag(a).an {
			e.fuehreAus(gtx, a, true)
		}
	}
}

// zeichneBereichLeiste zeichnet den Abschnitt bei y und liefert das neue y: Form wie bei der Lupe, darunter die
// Handlungen in zwei Spalten (grau ohne Bereich), dazu ein Hinweis.
func (e *editor) zeichneBereichLeiste(gtx layout.Context, x, y, breite, spalte int) int {
	k := &e.bereichL
	hoch, abst := gtx.Dp(26), gtx.Dp(4)
	kb := (breite - spalte - abst) / len(canvas.BereichFormen)
	e.seiteText(gtx, i18n.T("Shape"), 13, farbeNebentext, image.Pt(x, y+abst), spalte-abst, 1)
	jetzt := e.s.BereichFormJetzt()
	for j, f := range canvas.BereichFormen {
		r := image.Rect(x+spalte+j*(kb+abst), y, x+spalte+j*(kb+abst)+kb, y+hoch)
		k.formRahmen[j] = r
		grund, rnd, linie := farbeGrund, farbeLinie, farbeText
		switch {
		case f == jetzt:
			grund, rnd, linie = farbeAuswahl, farbeAuswahl, color.NRGBA{255, 255, 255, 255}
		case k.form[j].Hovered():
			rnd = farbeNebentext
		}
		paint.FillShape(gtx.Ops, grund, clip.Rect(r).Op())
		paint.FillShape(gtx.Ops, rnd, clip.Stroke{Path: clip.Rect(r).Path(), Width: float32(gtx.Dp(1))}.Op())
		switch f {
		case canvas.BereichLasso: // eigenes Symbol (icons.Lasso)
			s := r.Dy() - gtx.Dp(6)
			zeichneSymbol(gtx, icons.Lasso, image.Pt((r.Min.X+r.Max.X-s)/2, r.Min.Y+gtx.Dp(3)), s, linie, linie)
		case canvas.BereichEllipse:
			zeichneFormSymbol(gtx, symbolEllipse, r.Inset(gtx.Dp(6)), linie)
		default:
			zeichneFormSymbol(gtx, symbolRechteck, r.Inset(gtx.Dp(6)), linie)
		}
		e.knopfAn(gtx, &k.form[j], r)
		if k.form[j].Hovered() || gtx.Focused(&k.form[j]) {
			k.hinweis = i18n.T("Shape") + ": " + bereichFormName(f)
			if e.s.BereichSteht() { // Formen mischen (Teil c)
				k.hinweis += " — " + i18n.T("Ctrl+click: only for the next added part")
			}
		}
	}
	y += hoch + gtx.Dp(10)
	sb := (breite - abst) / 2
	for j, a := range bereichAktionen {
		en := e.bereichEintrag(a)
		sx := x + (j%2)*(sb+abst)
		r := image.Rect(sx, y, sx+sb, y+hoch)
		k.aktRahmen[j] = r
		rnd, schrift := farbeLinie, farbeText
		switch {
		case !en.an:
			schrift = farbeNebentext
		case k.akt[j].Hovered():
			rnd = farbeNebentext
		}
		paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(r).Op())
		paint.FillShape(gtx.Ops, rnd, clip.Stroke{Path: clip.Rect(r).Path(), Width: float32(gtx.Dp(1))}.Op())
		e.textMittig(gtx, bereichKnopfText(a), 12, schrift, r)
		// Auch grau angemeldet wie die Stufenknöpfe: Der Fokus fällt nicht ins Leere, wenn der Bereich endet.
		e.knopfAn(gtx, &k.akt[j], r)
		if k.akt[j].Hovered() || gtx.Focused(&k.akt[j]) {
			k.hinweis = en.text
			if en.erklaerung != "" {
				k.hinweis = en.erklaerung
			}
			if kz := kuerzelText(a); kz != "" && en.an {
				k.hinweis += " (" + kz + ")"
			}
		}
		if j%2 == 1 || j == len(bereichAktionen)-1 {
			y += hoch + abst
		}
	}
	y += gtx.Dp(6)
	t := i18n.T("Drag in the image to select an area; then act on it here, with the keys or by right-click.")
	if e.s.BereichSteht() {
		t = i18n.T("Delete leaves the original in the Schnapp file; use Redact for secrets.")
	}
	return y + e.seiteText(gtx, t, 12, farbeNebentext, image.Pt(x, y), breite, 4) + gtx.Dp(10)
}

// bereichKnopfText ist die kurze Aufschrift eines Knopfs der Leiste.
func bereichKnopfText(a aktion) string {
	switch a {
	case aktKopieren:
		return i18n.T("Copy")
	case aktAusschneiden:
		return i18n.T("Cut")
	case aktLoeschen:
		return i18n.T("Delete")
	case aktBereichZuschneiden:
		return i18n.T("Crop")
	case aktBereichSchwaerzen:
		return i18n.T("Redact")
	case aktBereichVerpixeln:
		return i18n.T("Pixelate")
	case aktBereichWeich:
		return i18n.T("Blur")
	case aktBereichSpotlight:
		return i18n.T("Spotlight")
	case aktDoppeln:
		return i18n.T("Excerpt")
	}
	return i18n.T("Copy text")
}

// bereichHinweis ist der Bedienhinweis der Fußzeile beim Werkzeug Bereich; bei einem mehrteiligen Bereich mit der Zahl
// der Teile (Teil c).
func (e *editor) bereichHinweis() string {
	if b, ok := e.s.Bereich(); ok {
		if n := len(b.Einzelteile()); n > 1 {
			return fmt.Sprintf(i18n.T("Area of %d parts: Ctrl+C copy, Ctrl+X cut, Del delete, B/P/U redact, pixelate, blur. Ctrl+drag adds."), n)
		}
		return i18n.T("Area: Ctrl+C copy, Ctrl+X cut, Del delete, B/P/U redact, pixelate, blur, Ctrl+D excerpt. Ctrl+drag adds.")
	}
	if e.s.BereichFormJetzt() == canvas.BereichLasso {
		return i18n.T("Drag to draw a lasso; it closes when you release. Shift: straight lines. Then copy, cut, delete, redact or crop it.")
	}
	return i18n.T("Drag to select an area. Shift: square or circle. Then copy, cut, delete, redact or crop it.")
}
