// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Kopf des Abschnitts „Farbe“ (ADR-0031 Nachtrag 17 Punkte 1 bis 4, 6 und 7, Karte #428): links eine Vorschau in der
// Form des Werkzeugs bzw. des gewählten Objekts, rechts je Farbziel eine Zeile (Kästchen · Name · Farbfeld), ⇄
// dazwischen. Ein Klick auf eine Zeile wählt das Ziel und klappt den Farbwähler darunter auf, ein zweiter Klick auf die
// Zeile des gewählten Ziels oder Esc klappt ihn zu. Welche Zeilen es gibt, entscheidet canvas.Sitzung.FarbZeilen.

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

const (
	farbkopfZeilen  = 4  // höchstens so viele Zeilen (Text: Schrift, Rand, Füllung, Schatten)
	farbVorschauDp  = 64 // Seite der Vorschau
	farbZeileDp     = 20 // Höhe einer Zeile; drei Zeilen mit zwei Abständen sind so hoch wie die Vorschau
	farbZeileAbstDp = 2
	farbkopfHoeheDp = farbVorschauDp + 10 // Kopf bis drei Zeilen samt Abstand darunter (farbkopfHoehe)
)

// farbkopfHoehe ist die Höhe des Kopfs mit n Zeilen samt Abstand darunter in dp (wie zeichneFarbkopf): die Vorschau,
// mit vier Zeilen (Text mit Rand, ADR-0021 Nachtrag 31) die Zeilen.
func farbkopfHoehe(n int) int {
	n = min(n, farbkopfZeilen)
	return max(farbVorschauDp, n*farbZeileDp+max(0, n-1)*farbZeileAbstDp) + 10
}

// farbKopf hält Knöpfe, Lage und Zustand des Kopfs; die Rahmen sind die Lage beim letzten Zeichnen (Tests).
type farbKopf struct {
	zeile, haken           [farbkopfZeilen]widget.Clickable
	tausch, mehr, randMehr widget.Clickable
	zeilRahmen, hakRahmen  [farbkopfZeilen]image.Rectangle
	tauschRahmen, vorschau image.Rectangle
	mehrRahmen             image.Rectangle    // „▸“ der Zeile Schatten (Punkt 5, Karte #427)
	randMehrRahmen         image.Rectangle    // „▸“ der Zeile Rand (ADR-0021 Nachtrag 31 Punkt 7)
	randAuf                bool               // Breite des Rands aufgeklappt (je Fenster, beim Start zu)
	zeilen                 []canvas.FarbZeile // gezeigte Zeilen
	auf                    bool               // Farbwähler aufgeklappt (je Fenster, beim Start zu, Punkt 4)
	schattenAuf            bool               // Einzelheiten des Schattens aufgeklappt (je Fenster, beim Start zu, Punkt 5)
	hinweis                string             // Hinweis für die Fußzeile (Zeiger oder Fokus)
	hatteFokus             *widget.Clickable  // Knopf des Kopfs mit Fokus im letzten Bild (farbkopfTasten, K-4)
}

// alle sind die Knöpfe des Kopfs in Tab-Reihenfolge (Punkt 7): je Zeile Kästchen und Zeile, dann ⇄ und „▸“.
func (k *farbKopf) alle() []*widget.Clickable {
	var a []*widget.Clickable
	for i := range k.zeile {
		a = append(a, &k.haken[i], &k.zeile[i])
	}
	return append(a, &k.tausch, &k.randMehr, &k.mehr)
}

// randOffen meldet, ob die Breite des Rands unter dem Kopf steht: aufgeklappt und mit Zeile Rand, die an ist.
func (k *farbKopf) randOffen(zeilen []canvas.FarbZeile) bool {
	return k.randAuf && slices.ContainsFunc(zeilen, func(z canvas.FarbZeile) bool { return z.Feld == canvas.FeldRand && z.An })
}

// schattenOffen meldet, ob die Einzelheiten des Schattens unter dem Kopf stehen: aufgeklappt und mit Zeile Schatten,
// die an ist (aus gibt es nichts einzustellen). Gilt für den Schatten der Ebenen wie für den Schlagschatten der
// Bildeffekte (Teil c). zeilen sind die Zeilen dieses Bilds (canvas.Sitzung.FarbZeilen): Die Platzrechnung fragt vor dem
// Zeichnen des Kopfs (Kritik #428 K-3).
func (k *farbKopf) schattenOffen(zeilen []canvas.FarbZeile) bool {
	return k.schattenAuf && slices.ContainsFunc(zeilen, func(z canvas.FarbZeile) bool { return z.Name == canvas.ZielSchatten && z.An })
}

// waehlerSteht meldet, ob der Farbwähler gezeichnet wird: aufgeklappt und, bei den Bildeffekten, mit gewähltem
// Farbziel (sonst färbte er das Werkzeug Auswählen). Zeichnen, Platzrechnung und Esc fragen dasselbe (Kritik #428 K-1).
func (e *editor) waehlerSteht() bool {
	i := e.s.Seitenleiste()
	return e.seite.fk.auf && (!i.Bildeffekte || i.EffektFarbe)
}

// knopfGezeigt meldet, ob der Knopf c des Kopfs im letzten Bild angemeldet war (Lage nicht leer).
func (k *farbKopf) knopfGezeigt(c *widget.Clickable) bool {
	for i := range k.zeile {
		switch c {
		case &k.zeile[i]:
			return !k.zeilRahmen[i].Empty()
		case &k.haken[i]:
			return !k.hakRahmen[i].Empty()
		}
	}
	switch c {
	case &k.tausch:
		return !k.tauschRahmen.Empty()
	case &k.mehr:
		return !k.mehrRahmen.Empty()
	case &k.randMehr:
		return !k.randMehrRahmen.Empty()
	}
	return false
}

// leeren setzt die Lagen zurück (jedes Bild, bevor die Leiste zeichnet).
func (k *farbKopf) leeren() {
	k.zeilRahmen, k.hakRahmen = [farbkopfZeilen]image.Rectangle{}, [farbkopfZeilen]image.Rectangle{}
	k.tauschRahmen, k.vorschau, k.mehrRahmen, k.zeilen, k.hinweis = image.Rectangle{}, image.Rectangle{}, image.Rectangle{}, nil, ""
	k.randMehrRahmen = image.Rectangle{}
}

// farbzielText ist der Name einer Zeile (Regel „Rand = Umrandung, Füllung = Fläche innen“, Punkt 2).
func farbzielText(n canvas.FarbzielName) string {
	switch n {
	case canvas.ZielRand:
		return i18n.TK("color field", "Outline")
	case canvas.ZielFuellung:
		return i18n.TK("color field", "Fill")
	case canvas.ZielSchrift:
		return i18n.TK("color field", "Text")
	case canvas.ZielZeichen:
		return i18n.TK("color field", "Symbol")
	case canvas.ZielAbdunklung:
		return i18n.TK("color field", "Dimming")
	case canvas.ZielSchatten:
		return i18n.TK("color field", "Shadow")
	case canvas.ZielRahmen:
		return i18n.TK("color field", "Border")
	}
	return i18n.TK("color field", "Color")
}

// farbkopfAuswerten verarbeitet Kästchen, Zeilen und ⇄ (aus seiteAuswerten).
func (e *editor) farbkopfAuswerten(gtx layout.Context) {
	k := &e.seite.fk
	for i := range k.zeile {
		if k.haken[i].Clicked(gtx) && e.seiteAn() && i < len(k.zeilen) {
			f := k.zeilen[i].Feld
			if e.s.SchalteFarbziel(f) {
				e.bildeffektGeschaltet(f)
			}
		}
		if k.zeile[i].Clicked(gtx) && e.seiteAn() && i < len(k.zeilen) {
			e.farbzielWaehlen(k.zeilen[i].Feld)
		}
	}
	if k.tausch.Clicked(gtx) && e.seiteAn() {
		e.s.TauscheFarben()
	}
	if k.mehr.Clicked(gtx) && !e.hilfeOffen { // nur Ansicht; nichts hinter der Übersicht (F-1323), ändert nichts am Bild: auch während des Speicherns
		k.schattenAuf = !k.schattenAuf
	}
	if k.randMehr.Clicked(gtx) && !e.hilfeOffen { // wie „▸“ des Schattens
		k.randAuf = !k.randAuf
	}
}

// bildeffektGeschaltet meldet in der Fußzeile, dass ein Kästchen der Bildeffekte (Rahmen, Schlagschatten) einen
// Effekt geschaltet hat, wie das Menü Bild (ADR-0060 Nachtrag 7).
func (e *editor) bildeffektGeschaltet(f canvas.Farbfeld) {
	w := canvas.EffektRahmen
	switch f {
	case canvas.FeldRahmen:
	case canvas.FeldBildschatten:
		w = canvas.EffektSchatten
	default:
		return
	}
	e.melde(bildeffektMeldung(w, e.s.BildeffektAn(w)), false)
	e.effektMeldeAbgelehnt()
}

// farbzielWaehlen ist der Klick auf eine Zeile: Ziel wählen und den Wähler aufklappen; die Zeile des schon gewählten
// Ziels bei offenem Wähler klappt ihn zu. Lässt sich das Ziel nicht wählen (Schatten aus, Farbzug), bleibt alles.
func (e *editor) farbzielWaehlen(f canvas.Farbfeld) {
	k := &e.seite.fk
	if k.auf && e.s.AktivesFeld() == f {
		k.auf = false
		return
	}
	if !e.s.SetzeFeld(f) {
		return
	}
	// Kein Rollen ins Bild: Es verschöbe die eben geklickte Zeile unter dem Zeiger; was unten nicht passt, erreicht das
	// Mausrad der Leiste (ADR-0031 Nachtrag 8; Kritik #428 K-3, Entscheidung in Nachtrag 17 Punkt 13).
	k.auf = true
}

// farbeAufklappen zeigt den Farbwähler: Abschnitt und Wähler auf, Vorrang vor den Ebenen, ins Bild rollen (Farbfeld
// der Werkzeugleiste, F-817; Farbfelder von Schatten und Bildeffekten).
func (e *editor) farbeAufklappen() {
	e.seite.farbeZu, e.ebenen.vorrang, e.seite.farbeZeigen, e.seite.fk.auf = false, false, true, true
}

// farbkopfTasten: Esc mit Fokus im Kopf oder an einem Knopf des Wählers (Pipette, Farbfelder) klappt den Wähler zu;
// steht keiner, geht der Fokus an die Leinwand (Punkt 4, Kritik #428 K-1, K-5). Hat ein Knopf des Kopfs den Fokus, der
// im letzten Bild nicht mehr angemeldet war (Zeile weg, „▸“ weg, Abschnitt zu), geht der Fokus an die Leinwand (K-4,
// wie F-574). Läuft vor tasten, damit Esc nicht als allgemeines Esc durchgeht; bei offenem Menü gehört Esc dem Menü.
func (e *editor) farbkopfTasten(gtx layout.Context) {
	k := &e.seite.fk
	// Verschwindet ein Knopf mit Fokus, setzt Gio den Fokus ohne Ereignis auf nil: Gemerkt wird der Knopf mit Fokus vom
	// letzten Bild; hat jetzt keiner des Kopfs den Fokus und war er nicht mehr angemeldet, war es das Verschwinden.
	var jetzt *widget.Clickable
	for _, c := range k.alle() {
		if gtx.Focused(c) {
			jetzt = c
		}
	}
	switch {
	case jetzt != nil && !k.knopfGezeigt(jetzt):
		gtx.Execute(key.FocusCmd{Tag: e})
		jetzt = nil
	case jetzt == nil && k.hatteFokus != nil && !k.knopfGezeigt(k.hatteFokus):
		gtx.Execute(key.FocusCmd{Tag: e})
	}
	k.hatteFokus = jetzt
	if e.menue.offen {
		return
	}
	knoepfe := append(k.alle(), &e.seite.fw.pipette)
	for j := range e.seite.farben {
		knoepfe = append(knoepfe, &e.seite.farben[j])
	}
	knoepfe = append(knoepfe, e.seite.ff.alle()...)
	for _, c := range knoepfe {
		for {
			ev, ok := gtx.Event(key.Filter{Focus: c, Name: key.NameEscape})
			if !ok {
				break
			}
			if ke, ok := ev.(key.Event); !ok || ke.State != key.Press {
				continue
			}
			if e.waehlerSteht() {
				k.auf = false
			} else {
				gtx.Execute(key.FocusCmd{Tag: e})
			}
		}
	}
}

// tauschbar meldet, ob ⇄ steht: nur wo es Rand bzw. Schrift und Füllung gibt, bei Pfeil, Freihand und Nummer Füllung
// und Rand (ADR-0021 Nachtrag 31 Punkt 7; beim Text bleibt es Schrift und Füllung).
func tauschbar(zeilen []canvas.FarbZeile) bool {
	vorn, fl, rand := false, false, false
	for _, z := range zeilen {
		vorn = vorn || z.Feld == canvas.FeldVordergrund
		fl = fl || z.Feld == canvas.FeldFuellung
		rand = rand || z.Feld == canvas.FeldRand && z.An // nur mit eingeschaltetem Rand (F-1341)
	}
	return vorn && (fl || rand)
}

// zeichneFarbkopf zeichnet den Kopf ab y in der Breite breite bei x und liefert das neue y.
func (e *editor) zeichneFarbkopf(gtx layout.Context, x, y, breite int) int {
	k := &e.seite.fk
	k.zeilen = e.s.FarbZeilen()
	v := gtx.Dp(farbVorschauDp)
	k.vorschau = image.Rect(x, y, x+v, y+v)
	e.zeichneFarbVorschau(gtx, k.vorschau)

	tb := gtx.Dp(18)
	tx := x + v + gtx.Dp(6)
	zx := tx + tb + gtx.Dp(6)
	zh, za := gtx.Dp(farbZeileDp), gtx.Dp(farbZeileAbstDp)
	n := min(len(k.zeilen), farbkopfZeilen)
	zy := y + max(0, (v-(n*zh+max(0, n-1)*za))/2)
	aktiv := e.s.AktivesFeld()
	for i, z := range k.zeilen[:n] {
		r := image.Rect(zx, zy, x+breite, zy+zh)
		e.zeichneFarbzeile(gtx, i, z, r, z.Feld == aktiv)
		zy += zh + za
	}
	// ⇄ nach den Zeilen angemeldet: Gio fährt den Fokus in der Reihenfolge der Anmeldung (Punkt 7).
	if tauschbar(k.zeilen) {
		k.tauschRahmen = image.Rect(tx, y+(v-tb)/2, tx+tb, y+(v-tb)/2+tb)
		e.tauschKnopf(gtx, &k.tausch, k.tauschRahmen)
		if k.tausch.Hovered() || gtx.Focused(&k.tausch) {
			k.hinweis = i18n.T("Swap colors") + " (" + kuerzelText(aktFarbenTauschen) + ")"
		}
	}
	if pf := k.randMehrRahmen; !pf.Empty() { // vor dem des Schattens: die Zeile Rand steht darüber (Tab-Reihenfolge)
		c := farbeNebentext
		if k.randMehr.Hovered() {
			c = farbeText
		}
		zeichneKlappPfeil(gtx, pf, k.randAuf, c)
		e.knopfAn(gtx, &k.randMehr, pf)
		if k.randMehr.Hovered() || gtx.Focused(&k.randMehr) {
			k.hinweis = i18n.T("Outline width")
		}
	}
	if pf := k.mehrRahmen; !pf.Empty() {
		c := farbeNebentext
		if k.mehr.Hovered() {
			c = farbeText
		}
		zeichneKlappPfeil(gtx, pf, k.schattenAuf, c)
		e.knopfAn(gtx, &k.mehr, pf)
		if k.mehr.Hovered() || gtx.Focused(&k.mehr) {
			k.hinweis = i18n.T("Shadow details: direction, distance, softness")
		}
	}
	return max(y+v, zy-za) + gtx.Dp(10)
}

// zeichneFarbzeile zeichnet die Zeile i in r: Kästchen (nur abschaltbare; gesperrt grau), Name, Farbfeld; das Ziel des
// Wählers mit orangem Rahmen.
func (e *editor) zeichneFarbzeile(gtx layout.Context, i int, z canvas.FarbZeile, r image.Rectangle, aktiv bool) {
	k := &e.seite.fk
	name := farbzielText(z.Name)
	hq := gtx.Dp(14)
	hk := image.Rect(r.Min.X, r.Min.Y+(r.Dy()-hq)/2, r.Min.X+hq, r.Min.Y+(r.Dy()-hq)/2+hq)
	zr := image.Rect(hk.Max.X+gtx.Dp(4), r.Min.Y, r.Max.X, r.Max.Y) // Klickfläche der Zeile: Name und Farbfeld
	// Rechts ist in jeder Zeile Platz für „▸“, damit die Farbfelder untereinander stehen; die Zeile endet davor.
	pf := image.Rect(zr.Max.X-gtx.Dp(16), r.Min.Y, zr.Max.X, r.Max.Y)
	zr.Max.X = pf.Min.X
	switch {
	case aktiv:
		paint.FillShape(gtx.Ops, farbeAkzent, clip.Stroke{Path: clip.Rect(zr).Path(), Width: float32(gtx.Dp(1))}.Op())
	case k.zeile[i].Hovered():
		paint.FillShape(gtx.Ops, farbeNebentext, clip.Stroke{Path: clip.Rect(zr).Path(), Width: float32(gtx.Dp(1))}.Op())
	}
	if z.Abschaltbar {
		k.hakRahmen[i] = hk
		switch {
		case z.Gesperrt:
			zeichneHakenFeld(gtx, hk, farbeLinie, farbeNebentext)
		case z.Teils: // mehrere, ein Teil an, ein Teil aus (Punkt 6)
			zeichneKaestchenTeils(gtx, hk)
		default:
			zeichneKaestchen(gtx, hk, z.An)
		}
		e.knopfAn(gtx, &k.haken[i], hk)
		if k.haken[i].Hovered() || gtx.Focused(&k.haken[i]) {
			k.hinweis = fmt.Sprintf(i18n.T("%s on or off"), name)
			if z.Gesperrt {
				k.hinweis = i18n.T("Outline and fill cannot both be off.")
			}
		}
	}
	fb := image.Rect(zr.Max.X-gtx.Dp(28), r.Min.Y+gtx.Dp(3), zr.Max.X-gtx.Dp(2), r.Max.Y-gtx.Dp(3))
	text := farbeText
	if z.Abschaltbar && !z.An {
		text = farbeNebentext
	}
	e.seiteText(gtx, name, 12, text, image.Pt(zr.Min.X+gtx.Dp(4), r.Min.Y+(r.Dy()-gtx.Dp(16))/2),
		max(0, fb.Min.X-zr.Min.X-gtx.Dp(8)), 1)
	e.farbFeld(gtx, z.Farbe, fb, false, false)
	if z.Farbe.A == 0 {
		zeichneKeine(gtx, fb)
	}
	e.zweiteFarbe(gtx, z.Feld, fb)
	k.zeilRahmen[i] = zr
	e.knopfAn(gtx, &k.zeile[i], zr)
	if k.zeile[i].Hovered() || gtx.Focused(&k.zeile[i]) {
		k.hinweis = fmt.Sprintf(i18n.T("Edit %s: click to open or close the color picker"), name)
		if !z.An && z.Feld != canvas.FeldVordergrund && z.Feld != canvas.FeldFuellung && z.Feld != canvas.FeldRand {
			// Schatten, Rahmen, Schlagschatten: aus lassen sie sich nicht wählen (Kritik #428 K-6).
			k.hinweis = fmt.Sprintf(i18n.T("%s is off: tick the box to turn it on"), name)
		}
	}
	if z.Name == canvas.ZielSchatten && z.An { // „▸“ klappt Richtung, Abstand und Weichheit auf (Punkt 5)
		k.mehrRahmen = pf // gezeichnet und angemeldet nach ⇄ (zeichneFarbkopf)
	}
	if z.Feld == canvas.FeldRand && z.An { // „▸“ klappt die Breite auf (ADR-0021 Nachtrag 31 Punkt 7)
		k.randMehrRahmen = pf
	}
}

// zeichneKlappPfeil zeichnet ein kleines Dreieck mittig in r: nach rechts (zu) bzw. nach unten (auf).
func zeichneKlappPfeil(gtx layout.Context, r image.Rectangle, auf bool, c color.NRGBA) {
	m := f32.Pt(float32(r.Min.X+r.Max.X)/2, float32(r.Min.Y+r.Max.Y)/2)
	h := float32(gtx.Dp(4))
	var p clip.Path
	p.Begin(gtx.Ops)
	if auf {
		p.MoveTo(m.Add(f32.Pt(-h, -h/2)))
		p.LineTo(m.Add(f32.Pt(h, -h/2)))
		p.LineTo(m.Add(f32.Pt(0, h/2)))
	} else {
		p.MoveTo(m.Add(f32.Pt(-h/2, -h)))
		p.LineTo(m.Add(f32.Pt(h/2, 0)))
		p.LineTo(m.Add(f32.Pt(-h/2, h)))
	}
	p.Close()
	paint.FillShape(gtx.Ops, c, clip.Outline{Path: p.End()}.Op())
}

// --- Vorschau ---

// zeichneFarbVorschau zeichnet in r das Objekt des Werkzeugs bzw. der Auswahl klein mit Rand, Füllung und Schatten der
// aktuellen Werte (Punkt 1) auf dunklem Schachbrett mit Abdunklung zum Rand; bei den Bildeffekten ein Bild mit Rahmen
// und Schatten.
func (e *editor) zeichneFarbVorschau(gtx layout.Context, r image.Rectangle) {
	zelle := max(1, gtx.Dp(8))
	paint.FillShape(gtx.Ops, farbeLeisteVoll, clip.Rect(r).Op())
	for zy := 0; zy*zelle < r.Dy(); zy++ {
		for zx := 0; zx*zelle < r.Dx(); zx++ {
			if (zx+zy)%2 == 0 {
				z := image.Rect(r.Min.X+zx*zelle, r.Min.Y+zy*zelle, r.Min.X+(zx+1)*zelle, r.Min.Y+(zy+1)*zelle).Intersect(r)
				paint.FillShape(gtx.Ops, farbeLinie, clip.Rect(z).Op())
			}
		}
	}
	c := clip.Rect(r).Push(gtx.Ops)
	switch {
	case e.s.Seitenleiste().Bildeffekte:
		e.vorschauBildeffekte(gtx, r)
	default:
		e.vorschauObjekt(gtx, r)
	}
	// Vignette: dezente Abdunklung zum Rand, über dem Inhalt.
	for i := 0; i < 4; i++ {
		ring := r.Inset(i*gtx.Dp(2) + gtx.Dp(1))
		paint.FillShape(gtx.Ops, color.NRGBA{A: uint8(0x38 - i*0x0C)},
			clip.Stroke{Path: clip.Rect(ring).Path(), Width: float32(gtx.Dp(2))}.Op())
	}
	c.Pop()
	paint.FillShape(gtx.Ops, farbeLinie, clip.Stroke{Path: clip.Rect(r).Path(), Width: float32(gtx.Dp(1))}.Op())
}

// miniArt ist die Darstellung der Schnellstil-Kacheln, die zum Werkzeug w passt; Werkzeuge ohne eigene (mehrere
// verschiedener Art) zeigen einen Kasten.
func miniArt(w canvas.Werkzeug, art bool) canvas.SchnellArt {
	if !art {
		return canvas.SchnellKasten
	}
	switch w {
	case canvas.WerkzeugPfeil:
		return canvas.SchnellPfeil
	case canvas.WerkzeugEllipse:
		return canvas.SchnellEllipse
	case canvas.WerkzeugVieleck:
		return canvas.SchnellVieleck
	case canvas.WerkzeugText:
		return canvas.SchnellText
	case canvas.WerkzeugSprechblase:
		return canvas.SchnellSprechblase
	case canvas.WerkzeugNummer:
		return canvas.SchnellNummer
	case canvas.WerkzeugLupe:
		return canvas.SchnellLupe
	case canvas.WerkzeugFreihand:
		return canvas.SchnellFreihand
	case canvas.WerkzeugLinie:
		return canvas.SchnellLinie
	case canvas.WerkzeugTextmarker:
		return canvas.SchnellTextmarker
	}
	return canvas.SchnellKasten
}

// schattenVersatzDp ist der Versatz des Schattens in der Vorschau: Richtung wie im Bild, Länge verkleinert und auf
// 4 dp begrenzt, damit er in 64 dp zu sehen ist, ohne das Objekt zu verdrängen.
func schattenVersatzDp(sch document.Schatten) f32.Point {
	v := sch.Versatz()
	l := math.Hypot(v.X, v.Y)
	if !(l > 0) {
		return f32.Point{}
	}
	s := math.Min(l*0.4, 4) / l
	return f32.Pt(float32(v.X*s), float32(v.Y*s))
}

// vorschauObjekt zeichnet das Objekt des Werkzeugs in r.
func (e *editor) vorschauObjekt(gtx layout.Context, r image.Rectangle) {
	w, art := e.s.FarbzielArt()
	vorn := e.s.Farbe(canvas.FeldVordergrund)
	fl := color.NRGBA{}
	if e.s.Fuellbar() {
		fl = e.s.Farbe(canvas.FeldFuellung)
	}
	sch := e.s.Schatten()
	schatten := sch.An && !e.s.Seitenleiste().OhneSchatten
	versatz := schattenVersatzDp(sch)
	dp := func(p f32.Point) image.Point {
		return image.Pt(int(math.Round(float64(p.X)*float64(gtx.Dp(1)))), int(math.Round(float64(p.Y)*float64(gtx.Dp(1)))))
	}
	switch {
	case art && w == canvas.WerkzeugStempel:
		innen := r.Inset(gtx.Dp(12))
		stempel := func(q image.Rectangle, zeichen, grund color.NRGBA) {
			zeichneStempelSymbol(gtx, document.Stempel{Name: e.s.Stempelzeichen(), Farbe: zeichen, Grund: grund,
				Bereich: document.R(document.Pt(float64(q.Min.X), float64(q.Min.Y)), document.Pt(float64(q.Max.X), float64(q.Max.Y)))})
		}
		if schatten {
			g := color.NRGBA{}
			if fl.A > 0 {
				g = sch.Farbe
			}
			stempel(innen.Add(dp(versatz)), sch.Farbe, g)
		}
		stempel(innen, vorn, fl)
	case art && w == canvas.WerkzeugSpotlight: // dunkle Fläche um den hellen Bereich, Rand darum (ADR-0053)
		innen := r.Inset(gtx.Dp(16))
		if fl.A > 0 { // vier Streifen um den hellen Bereich, ohne Überlappung
			for _, q := range []image.Rectangle{
				image.Rect(r.Min.X, r.Min.Y, r.Max.X, innen.Min.Y), image.Rect(r.Min.X, innen.Max.Y, r.Max.X, r.Max.Y),
				image.Rect(r.Min.X, innen.Min.Y, innen.Min.X, innen.Max.Y), image.Rect(innen.Max.X, innen.Min.Y, r.Max.X, innen.Max.Y),
			} {
				paint.FillShape(gtx.Ops, fl, clip.Rect(q).Op())
			}
		}
		if vorn.A > 0 {
			paint.FillShape(gtx.Ops, vorn, clip.Stroke{Path: clip.Rect(innen).Path(), Width: float32(gtx.Dp(2))}.Op())
		}
	default:
		a := miniArt(w, art)
		st := canvas.Schnellstil{Art: a, Farbe: vorn, Fuellung: fl, Breite: e.s.Breite()} // strichDp begrenzt die Linie ohnehin
		if stand, ok := e.s.SchnellstilAusStand(a); ok && art {
			st.Schrift, st.Fett, st.Kursiv = stand.Schrift, stand.Fett, stand.Kursiv
		}
		// Die Kacheln der Schnellstile sind 40 dp groß; hier vergrößert auf die Vorschau.
		f := float32(r.Dx()) / float32(gtx.Dp(40))
		mini := func(st canvas.Schnellstil, v f32.Point) {
			o := f32.Pt(float32(r.Min.X), float32(r.Min.Y)).Add(v.Mul(float32(gtx.Dp(1))))
			t := op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(f, f)).Offset(o)).Push(gtx.Ops)
			e.zeichneMini(gtx, st, image.Rect(0, 0, gtx.Dp(40), gtx.Dp(40)))
			t.Pop()
		}
		if schatten {
			s := st
			s.Farbe = sch.Farbe
			if s.Fuellung.A > 0 {
				s.Fuellung = sch.Farbe
			}
			mini(s, versatz)
		}
		if rand := e.s.Rand(); e.s.RandTraeger() && rand.An() && art {
			// Rand (ADR-0021 Nachtrag 31): das Bild in der Randfarbe, deckend in acht Richtungen um 1,5 dp versetzt, als
			// Ganzes mit der Deckkraft des Rands unter dem Bild — ein Umriss, wie ihn Leinwand und Export zeigen.
			s := st
			c := rand.Farbe
			c.A = 255
			s.Farbe = c
			if s.Fuellung.A > 0 {
				s.Fuellung = c
			}
			ebene := paint.PushOpacity(gtx.Ops, float32(rand.Farbe.A)/255)
			for i := range 8 {
				w := float64(i) * math.Pi / 4
				mini(s, f32.Pt(float32(1.5*math.Cos(w)), float32(1.5*math.Sin(w))))
			}
			ebene.Pop()
		}
		mini(st, f32.Point{})
	}
}

// vorschauBildeffekte zeichnet ein kleines Bild mit Rahmen, Ecken und Schatten der Bildeffekte (ADR-0060).
func (e *editor) vorschauBildeffekte(gtx layout.Context, r image.Rectangle) {
	be := e.s.D.Bildeffekte()
	bild := r.Inset(gtx.Dp(14))
	aussen := bild
	if be.Rahmen > 0 {
		aussen = bild.Inset(-gtx.Dp(3))
	}
	rund := 0
	if be.Ecken > 0 {
		rund = gtx.Dp(5)
	}
	form := func(q image.Rectangle, rad int) clip.Op { return clip.UniformRRect(q, rad).Op(gtx.Ops) }
	if be.Schatten.An {
		v := schattenVersatzDp(be.Schatten)
		paint.FillShape(gtx.Ops, be.Schatten.Farbe, form(aussen.Add(image.Pt(int(v.X*float32(gtx.Dp(1))),
			int(v.Y*float32(gtx.Dp(1))))), rund))
	}
	if be.Rahmen > 0 {
		paint.FillShape(gtx.Ops, be.RahmenFarbe, form(aussen, rund))
	}
	paint.FillShape(gtx.Ops, color.NRGBA{R: 0xE8, G: 0xEA, B: 0xED, A: 0xFF}, form(bild, max(0, rund-gtx.Dp(3))))
	zeile := func(y, bis int) {
		paint.FillShape(gtx.Ops, color.NRGBA{R: 0x9A, G: 0x9E, B: 0xA3, A: 0xFF},
			clip.Rect(image.Rect(bild.Min.X+gtx.Dp(5), y, bis, y+gtx.Dp(3))).Op())
	}
	zeile(bild.Min.Y+gtx.Dp(8), bild.Max.X-gtx.Dp(5))
	zeile(bild.Min.Y+gtx.Dp(15), bild.Max.X-gtx.Dp(12))
	zeile(bild.Min.Y+gtx.Dp(22), bild.Max.X-gtx.Dp(8))
}
