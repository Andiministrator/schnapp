// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Abschnitt „Ebenen“ der rechten Leiste (ADR-0032 Punkt 6): Deckkraft der gewählten Ebene, Liste von oben (vorderste
// Ebene) nach unten mit Auge, Vorschau, Name und Schloss, zuletzt das Bild; Ziehen ordnet um, Doppelklick oder F2
// benennt um; darunter die Knöpfe ↑ ↓ Doppeln Löschen. Was eine Aktion bewirkt, entscheidet canvas.Sitzung (ebenen.go
// dort); hier stehen Lage, Zeichnen und Ereignisse.

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/icons"
)

// Maße der Liste in dp (ADR-0032 Nachtrag 1).
const (
	ebeneZeileDp   = 40
	ebeneAbstandDp = 3  // Luft zwischen den Karten
	ebeneKopfDp    = 24 // Kopfzeile eines Gruppenkastens
	ebeneEinzugDp  = 8  // Mitglieder stehen im Kasten eingerückt
	ebeneAugeDp    = 26 // Klickfläche des Auges links und des Schlosses rechts
	ebeneVorschauB = 48
	ebeneVorschauH = 32
	ebeneArtDp     = 14 // Symbol der Art vor dem Namen
	// ebenenMaxZeilen: so viele Zeilen zeigt die Liste höchstens, darüber blättert sie.
	ebenenMaxZeilen = 8
)

// Farben der Karten (ADR-0032 Nachtrag 1 Punkt 1).
var (
	farbeKarte     = color.NRGBA{R: 0x33, G: 0x38, B: 0x3E, A: 0xFF}
	farbeKarteRand = color.NRGBA{R: 0x40, G: 0x46, B: 0x4D, A: 0xFF}
	// farbeSchlossOffen: offenes Schloss nur angedeutet (Punkt 2)
	farbeSchlossOffen = color.NRGBA{R: 0x52, G: 0x59, B: 0x61, A: 0xFF}
)

// Knöpfe unter der Liste.
const (
	ebKnopfHoch = iota
	ebKnopfRunter
	ebKnopfDoppeln
	ebKnopfLoeschen
	ebKnopfAnzahl
)

// ebenenArt ist die Art eines Eintrags der Liste.
type ebenenArt int

const (
	eintragZeile ebenenArt = iota // eine Ebene
	eintragKopf                   // Kopfzeile eines Gruppenkastens
	eintragBild                   // das Bild ganz unten
)

// ebenenZeileLage ist ein gezeichneter Eintrag: Art, Kennung (Zeile), Gruppe (Kopf und Mitglieder im Kasten), die
// Mitglieder des Kastens von oben (Kopf), die Stelle in der Liste aller Ebenen von oben (Einfügestelle über ihm; Bild:
// Anzahl) und die Lage im Fenster.
type ebenenZeileLage struct {
	art    ebenenArt
	id     int
	gruppe int
	ids    []int
	slot   int
	rahmen image.Rectangle
}

// ebenenKasten ist ein gezeichneter Gruppenkasten (Fensterpixel).
type ebenenKasten struct {
	gruppe int
	rahmen image.Rectangle
}

// ebenenLeiste hält Lage und Zustand des Abschnitts.
type ebenenLeiste struct {
	deck       eingabe // Deckkraft der gewählten Ebene
	name       eingabe // Name während der Umbenennung
	umbenennen int     // Kennung der Ebene in der Umbenennung, 0 = keine
	// umbenennenFokus: Das Namensfeld bekommt beim nächsten Zeichnen den Fokus (es ist erst dann angemeldet).
	umbenennenFokus bool
	// nameHatteFokus: Erst ein Fokusverlust danach beendet die Umbenennung (feldTasten).
	nameHatteFokus bool

	knoepfe     [ebKnopfAnzahl]widget.Clickable
	knopfRahmen [ebKnopfAnzahl]image.Rectangle
	kopf        widget.Clickable // Überschrift: klappt den Abschnitt ein und aus
	zu          bool
	// autoZu: Die Leiste reicht nicht für Farbwähler und Ebenen; die Ebenen sind in diesem Bild eingeklappt (setzt
	// zeichneSeitenleiste). vorrang: Der Nutzer hat die Ebenen bei Platzmangel geöffnet, dafür klappt die Farbe ein.
	autoZu, vorrang bool

	liste   image.Rectangle // sichtbare Fläche der Liste beim letzten Zeichnen; der Zeiger ist das Ziel der Ereignisse
	zeilen  []ebenenZeileLage
	kaesten []ebenenKasten
	zeileH  int     // Zeilenhöhe in Pixeln beim letzten Zeichnen
	augeB   int     // Breite der Klickflächen von Auge und Schloss
	versatz int     // geblättert, in Pixeln
	rest    float32 // Radweg unter einem Pixel, der noch nicht geblättert ist (Touchpad, F-619)
	inhaltH int     // Höhe aller Einträge
	druck   ebenenDruck
	letzter struct {
		id   int
		zeit time.Duration
	}
	gezeigt  bool     // der Abschnitt stand beim letzten Zeichnen offen da (Tests)
	namen    []string // gezeigte Namen der Ebenen von oben nach unten, mit dem Bild (Tests)
	hinweisY int

	// zeigeGewaehlte: Die Liste blättert beim nächsten Zeichnen zur gewählten Ebene (Wahl per Tastatur oder auf der
	// Leinwand, ADR-0032 Nachtrag 1 Punkt 8); letzteAuswahl erkennt eine Wahl auf der Leinwand.
	zeigeGewaehlte bool
	letzteAuswahl  int
	// eingeklappt: Gruppenkästen, die ▾ zugeklappt hat (nicht gespeichert).
	eingeklappt map[int]bool
	// ueber: der Eintrag unter dem Zeiger; die Leinwand zeigt sein Objekt bzw. seine Mitglieder (Punkt 8).
	ueber    ebenenZeileLage
	ueberHat bool
	// zeiger: letzte Lage des Zeigers über der Liste; ueber wird nach jedem Aufbau daraus neu bestimmt (Kritik B-5).
	zeiger   image.Point
	zeigerDa bool
}

// ebenenDruck ist ein laufender Druck auf eine Zeile oder einen Gruppenkopf: Wählen, bei Bewegung Ziehen zum Umordnen.
type ebenenDruck struct {
	aktiv  bool
	id     int   // gedrückte Zeile (beim Kopf: das oberste Mitglied)
	ids    []int // was das Ziehen bewegt: die Zeile bzw. alle Mitglieder des Kastens
	block  bool  // Gruppenkopf: nur an Grenzen von Einheiten ablegen
	startY float32
	zieht  bool
	ziel   ebenenZiel // Stelle unter dem Zeiger, nur beim Ziehen
	// geprueft: aendert gilt für ziel beim Dokumentstand stand (ebenenZielSetzen).
	geprueft bool
	stand    uint64
	// aendert: Das Ablegen am Ziel änderte etwas; sonst keine Linie und kein Schritt (F-1284).
	aendert bool
}

// ebenenZiel ist eine Stelle, an der eine gezogene Zeile oder ein Block landen kann (ADR-0032 Nachtrag 3 Punkt 2):
// Einfügestelle slot in der Liste (0 = über der obersten Zeile), mit inGruppe die Gruppe, der eine einzelne Zeile dort
// angehört (0: keine), fang die Höhe, an der der Zeiger sie nimmt, linie die Lage der Einfügelinie (Fensterpixel; auf:
// keine Linie, die Zeile kommt auf eine eingeklappte Kopfzeile), kasten der Kasten, der beim Ablegen hervorgehoben ist.
type ebenenZiel struct {
	slot     int
	gruppe   int
	inGruppe bool
	fang     int
	linie    int
	auf      bool
	kasten   image.Rectangle
}

// knoepfe sind die Knöpfe des Abschnitts (Tastaturfokus, seitenKnoepfe.alle).
func (k *ebenenLeiste) alleKnoepfe() []*widget.Clickable {
	a := []*widget.Clickable{&k.kopf}
	for i := range k.knoepfe {
		a = append(a, &k.knoepfe[i])
	}
	return a
}

// ebenenName ist der Name einer Zeile: der eigene, sonst aus Art und Inhalt (ADR-0032 Punkt 2).
func (e *editor) ebenenName(z canvas.EbenenZeile) string {
	if z.Ebene.Name != "" {
		return z.Ebene.Name
	}
	switch v := z.Objekt.(type) {
	case document.Text:
		zeile, _, _ := strings.Cut(strings.TrimSpace(v.Inhalt), "\n")
		if utf8.RuneCountInString(zeile) > 24 {
			zeile = string([]rune(zeile)[:23]) + "…"
		}
		if v.Spitze != nil { // ein Text mit Spitze ist eine Sprechblase (ADR-0021 Nachtrag 13, F-624)
			return fmt.Sprintf(i18n.T("Speech bubble “%s”"), document.Zeichenbar(zeile))
		}
		return fmt.Sprintf(i18n.T("Text “%s”"), document.Zeichenbar(zeile))
	case document.Nummer:
		return fmt.Sprintf(i18n.T("Step %d"), v.Wert)
	case document.Stempel:
		return fmt.Sprintf(i18n.T("Stamp “%s”"), stempelName(v.Name))
	}
	return e.werkzeugName(z.Art)
}

// ebenenNameText ist der Name der Ebene in der Umbenennung (Ausgangspunkt des Felds).
func (e *editor) ebenenNameText() string {
	for _, z := range e.s.Ebenen() {
		if z.ID == e.ebenen.umbenennen {
			return e.ebenenName(z)
		}
	}
	return ""
}

// ebenenNameUnveraendert meldet, ob text der gezeigte Name ist: Enter ohne Änderung ist kein Fehler.
func (e *editor) ebenenNameUnveraendert(text string) bool {
	t := strings.TrimSpace(text)
	if t == "" { // leer heißt „Name aus dem Inhalt“: ohne eigenen Namen ist das keine Änderung (F-587)
		eb, ok := e.s.GewaehlteEbene()
		return ok && eb.Name == "" && e.ebenen.umbenennen == e.s.Auswahl
	}
	return t == e.ebenenNameText()
}

// schalteAusgeblendet blendet id aus bzw. ein und meldet beim Ausblenden, dass der Inhalt in der Arbeitsdatei bleibt
// (F-586: der Hinweis der Leiste ist nicht immer zu sehen).
func (e *editor) schalteAusgeblendet(id int) {
	if e.s.SchalteAusgeblendet(id) {
		e.meldeAusgeblendet(id)
	}
}

// meldeAusgeblendet sagt nach dem Ausblenden von id, dass der Inhalt in der Arbeitsdatei bleibt.
func (e *editor) meldeAusgeblendet(id int) {
	if o, ok := e.s.D.Objekt(id); ok && o.Ebenenwerte().Ausgeblendet {
		e.melde(i18n.T("Layer hidden. It stays in the working file; redact to remove content for good."), false)
	}
}

// schalteAusgeblendetGruppe ist schalteAusgeblendet über Menü und Strg+H: Ist die Gruppe von id gewählt, alle Mitglieder
// (ADR-0044 Punkt 4); Auge und Schloss der Liste bleiben zeilenweise.
func (e *editor) schalteAusgeblendetGruppe(id int) {
	if e.s.SchalteAusgeblendetGruppe(id) {
		e.meldeAusgeblendet(id)
	}
}

// ebenenFeldWert ist der Text der Felder des Abschnitts ohne Eingabe; ok ist falsch für fremde Felder.
func (e *editor) ebenenFeldWert(f *eingabe) (string, bool) {
	switch f {
	case &e.ebenen.name:
		return e.ebenenNameText(), true
	case &e.ebenen.deck:
		eb, ok := e.s.GewaehlteEbene()
		if !ok {
			return "–", true
		}
		return fmt.Sprintf(i18n.TK("status bar", "%d%%"), eb.Deckkraft()), true
	}
	return "", false
}

// umbenennenBeginnen öffnet das Namensfeld an der gewählten Ebene (F2, Doppelklick). Ist die Leiste nicht zu sehen,
// öffnet es sie (eingeklappt) bzw. meldet, dass das Fenster zu schmal ist.
func (e *editor) umbenennenBeginnen(gtx layout.Context) {
	if !e.s.KannEbene() || !e.seiteAn() {
		return
	}
	if !seitePasst(gtx) { // schmales Fenster: die Leiste als Überlagerung zeigen (ADR-0031 Nachtrag 17 Punkt 15 g, F-1323)
		e.seiteUeber = true
	}
	e.s.TextBestaetigen()
	if !e.s.KannEbene() { // eine leere Texteingabe war die Auswahl und ist weg (F-587)
		return
	}
	e.seiteZu, e.ebenen.zu = false, false
	k := &e.ebenen
	delete(k.eingeklappt, e.s.GruppeVon(e.s.Auswahl)) // sonst stünde das Feld an keiner Zeile (Kritik B-3)
	k.umbenennen, k.umbenennenFokus, k.zeigeGewaehlte, k.nameHatteFokus = e.s.Auswahl, true, true, false
	k.name.neu, k.name.text, k.name.fehler = true, "", false
}

// umbenennenEnde schließt das Namensfeld, wenn f es ist.
func (e *editor) umbenennenEnde(f *eingabe) {
	if f == &e.ebenen.name {
		e.ebenen.umbenennen, e.ebenen.umbenennenFokus, e.ebenen.nameHatteFokus = 0, false, false
	}
	if f == &e.seite.ff.name { // Name einer Palette (ADR-0021 Nachtrag 29)
		e.seite.ff.umbenennenEnde()
	}
}

// namensFeld meldet, ob f ein Namensfeld ist (Ebene, Palette): Es erscheint nur zum Umbenennen und endet mit ihm.
func (e *editor) namensFeld(f *eingabe) bool { return f == &e.ebenen.name || f == &e.seite.ff.name }

// ebenenAuswerten verarbeitet Knöpfe, Überschrift und Zeiger der Liste (aus seiteAuswerten).
func (e *editor) ebenenAuswerten(gtx layout.Context) {
	k := &e.ebenen
	an := e.seiteAn()
	if k.kopf.Clicked(gtx) && !e.hilfeOffen { // nichts hinter der Übersicht (F-1323)
		if k.autoZu { // bei Platzmangel: Ebenen öffnen, dafür die Farbe einklappen
			k.vorrang, k.zu = true, false
		} else {
			k.zu, k.vorrang = !k.zu, false
		}
	}
	for j := range k.knoepfe {
		if !k.knoepfe[j].Clicked(gtx) || !an {
			continue
		}
		switch j {
		case ebKnopfHoch:
			e.s.EbeneSchritt(1)
		case ebKnopfRunter:
			e.s.EbeneSchritt(-1)
		case ebKnopfDoppeln:
			e.doppeln()
		case ebKnopfLoeschen:
			e.s.Loeschen()
		}
		k.zeigeGewaehlte = true
	}
	if e.ebenen.umbenennen != 0 {
		if _, ok := e.s.D.Objekt(e.ebenen.umbenennen); !ok { // gelöscht oder zurückgenommen
			e.umbenennenEnde(&e.ebenen.name)
		}
	}
	for {
		// Der Bereich ist der Weg, den die Liste noch blättern kann: Gio reicht den Rest des Rads an die Leiste weiter,
		// wenn die Liste am Anschlag steht oder nichts zu blättern hat (F-612, KS-6).
		ev, ok := gtx.Event(pointer.Filter{Target: &k.liste,
			Kinds:   pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel | pointer.Scroll | pointer.Move | pointer.Enter | pointer.Leave,
			ScrollY: pointer.ScrollRange{Min: -k.versatz, Max: max(0, k.inhaltH-k.liste.Dy()-k.versatz)}})
		if !ok {
			break
		}
		pe, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		e.ebenenZeiger(gtx, pe, an)
	}
}

// ebenenZeiger verarbeitet ein Zeigerereignis der Liste (Fensterpixel).
func (e *editor) ebenenZeiger(gtx layout.Context, pe pointer.Event, an bool) {
	k := &e.ebenen
	p := pe.Position.Round()
	if pe.Kind == pointer.Press {
		// Jede Wahl aus der Liste (auch Auge, Schloss, Strg-Klick) blättert nicht weg vom Zeiger (Kritik P-1).
		defer func() { k.letzteAuswahl = e.s.Auswahl }()
	}
	k.zeiger, k.zeigerDa = p, pe.Kind != pointer.Leave && pe.Kind != pointer.Cancel
	switch pe.Kind {
	case pointer.Scroll:
		k.versatz, k.rest = rollRad(k.versatz, k.rest, pe.Scroll.Y, max(0, k.inhaltH-k.liste.Dy()))
	case pointer.Move, pointer.Enter: // Zeigen ↔ Zeile (ADR-0032 Nachtrag 1 Punkt 8)
		k.ueber, k.ueberHat = k.zeileBei(p)
		if k.ueberHat && k.ueber.art == eintragBild {
			k.ueberHat = false
		}
	case pointer.Leave:
		k.ueberHat = false
	case pointer.Press:
		if pe.Buttons == pointer.ButtonSecondary && an {
			e.ebenenKontext(p)
			return
		}
		if pe.Buttons != pointer.ButtonPrimary || !an {
			return
		}
		z, ok := k.zeileBei(p)
		if !ok || z.art == eintragBild {
			return // Bild: keine Aktionen
		}
		if z.art == eintragKopf {
			e.ebenenKopfDruck(gtx, z, p, pe.Position.Y)
			return
		}
		switch {
		case p.X < z.rahmen.Min.X+k.augeB:
			e.schalteAusgeblendet(z.id)
		case p.X >= z.rahmen.Max.X-k.augeB:
			e.s.SchalteGesperrt(z.id)
		case pe.Modifiers.Contain(key.ModShortcut) || pe.Modifiers.Contain(key.ModShift):
			// Strg: dazu oder heraus, Umschalt: Bereich ab dem Anker (ADR-0039 Nachtrag 4 Punkt 5); kein Ziehen,
			// kein Doppelklick.
			k.letzter.id, k.letzter.zeit = 0, 0
			e.s.WaehleEbeneMehr(z.id, pe.Modifiers.Contain(key.ModShortcut))
		default:
			doppel := k.letzter.id == z.id && pe.Time-k.letzter.zeit < doppelklickZeit // dieselbe Grenze wie auf der Leinwand
			k.letzter.id, k.letzter.zeit = z.id, pe.Time
			if !e.s.WaehleEbene(z.id) {
				return
			}
			k.letzteAuswahl = e.s.Auswahl // die Wahl kam aus der Liste: nicht blättern
			if doppel {
				e.umbenennenBeginnen(gtx)
				return
			}
			k.druck = ebenenDruck{aktiv: true, id: z.id, ids: []int{z.id}, startY: pe.Position.Y}
		}
	case pointer.Drag:
		if !k.druck.aktiv {
			return
		}
		if !k.druck.zieht && math.Abs(float64(pe.Position.Y-k.druck.startY)) >= float64(gtx.Dp(4)) {
			k.druck.zieht = true
		}
		if k.druck.zieht {
			// Am Rand der Liste blättert sie mit, damit auch ein weiter Weg in einer langen Liste geht (F-587).
			switch rand := gtx.Dp(8); {
			case p.Y < k.liste.Min.Y+rand:
				k.versatz = max(0, k.versatz-k.zeileH/3)
			case p.Y > k.liste.Max.Y-rand:
				k.versatz = max(0, min(k.inhaltH-k.liste.Dy(), k.versatz+k.zeileH/3))
			}
			e.ebenenZielSetzen(p.Y)
		}
	case pointer.Release:
		d := k.druck
		k.druck = ebenenDruck{}
		if !d.zieht || !an {
			return
		}
		if !d.block && len(d.ids) == 1 {
			e.s.OrdneEbeneIn(d.ids[0], d.ziel.slot, d.ziel.gruppe)
			return
		}
		e.s.OrdneEbenen(d.ids, d.ziel.slot)
	case pointer.Cancel:
		k.druck = ebenenDruck{}
	}
}

// ebenenZielSetzen bestimmt das Ziel des laufenden Zugs für den Zeiger bei y (Inhaltskoordinaten der Leiste) aus den
// zuletzt gezeichneten Zeilen. Ob das Ablegen etwas ändert, fragt es nur bei einem neuen Ziel (Kritik #424 K-6: die
// Frage kopiert die Objektliste). Eine einzelne Zeile bekommt die Gruppe des Ziels, auch 0 (heraus); ein Block behält
// seine.
func (e *editor) ebenenZielSetzen(y int) {
	d := &e.ebenen.druck
	z := zielBei(e.ebenen.ebenenZiele(*d), y)
	if z == d.ziel && d.geprueft && d.stand == e.s.D.Stand() { // auch Rückgängig im Zug zählt (Verify V-4)
		return
	}
	d.ziel, d.geprueft, d.stand = z, true, e.s.D.Stand()
	d.aendert = e.s.OrdnenAendert(d.ids, z.slot, z.gruppe, !d.block)
}

// ebenenZeileUnter meldet, ob p (Inhaltskoordinaten der Leiste) auf einem Eintrag der Ebenenliste liegt.
func (e *editor) ebenenZeileUnter(p image.Point) bool {
	_, ok := e.ebenen.zeileBei(p)
	return ok && e.ebenen.gezeigt && !e.bibl.offen
}

// ebenenKontext öffnet am Punkt p (Inhaltskoordinaten der Leiste) das Kontextmenü der Zeile darunter (ADR-0032
// Nachtrag 3 Punkt 1): eine Ebene wie auf der Leinwand, eine Kopfzeile für die ganze Gruppe, das Bild ohne Auswahl.
func (e *editor) ebenenKontext(p image.Point) {
	k := &e.ebenen
	z, ok := k.zeileBei(p)
	if !ok {
		return
	}
	k.druck, k.letzter.id, k.letzter.zeit = ebenenDruck{}, 0, 0
	var offen, objekt bool
	switch z.art {
	case eintragZeile:
		offen, objekt = e.s.KontextEbene(z.id), true
	case eintragKopf:
		offen, objekt = e.s.KontextGruppe(z.gruppe), true
	case eintragBild:
		offen = e.s.KontextBild()
	}
	if !offen {
		return
	}
	k.letzteAuswahl = e.s.Auswahl // die Wahl kam aus der Liste: nicht blättern
	e.kontextAmPunkt(p.Sub(image.Pt(0, e.seite.roll.rollen)), objekt, false)
}

// ebenenKopfDruck verarbeitet einen Druck auf die Kopfzeile eines Gruppenkastens (ADR-0032 Nachtrag 1 Punkt 5): Auge
// und Schloss schalten alle Mitglieder, das Dreieck klappt den Kasten ein, sonst wählt der Druck die ganze Gruppe und
// kann zum Ziehen des Blocks werden.
func (e *editor) ebenenKopfDruck(gtx layout.Context, z ebenenZeileLage, p image.Point, y float32) {
	k := &e.ebenen
	switch {
	case p.X < z.rahmen.Min.X+k.augeB:
		if e.s.SchalteGruppenEbene(z.gruppe, canvas.SchalterAusblenden) && len(z.ids) > 0 {
			e.meldeAusgeblendet(z.ids[0])
		}
	case p.X >= z.rahmen.Max.X-k.augeB:
		e.s.SchalteGruppenEbene(z.gruppe, canvas.SchalterSperren)
	case p.X < z.rahmen.Min.X+k.augeB+gtx.Dp(18):
		if k.eingeklappt == nil {
			k.eingeklappt = map[int]bool{}
		}
		k.eingeklappt[z.gruppe] = !k.eingeklappt[z.gruppe]
	default:
		k.letzter.id, k.letzter.zeit = 0, 0
		if !e.s.WaehleGruppe(z.gruppe) {
			return
		}
		k.letzteAuswahl = e.s.Auswahl
		k.druck = ebenenDruck{aktiv: true, id: e.s.Auswahl, ids: append([]int(nil), z.ids...), block: true, startY: y}
	}
}

// zeileBei liefert den gezeichneten Eintrag unter p.
func (k *ebenenLeiste) zeileBei(p image.Point) (ebenenZeileLage, bool) {
	if !p.In(k.liste) {
		return ebenenZeileLage{}, false
	}
	for _, z := range k.zeilen {
		if p.In(z.rahmen) {
			return z, true
		}
	}
	return ebenenZeileLage{}, false
}

// ebenenZiele zählt die Stellen auf, an denen der Zug d landen kann (ADR-0032 Nachtrag 3 Punkte 2 und 3), von oben:
// über jeder Zeile außerhalb von Kästen, über jedem Kasten und über dem Bild. Eine einzelne Zeile hat dazu im Inneren
// jedes offenen Kastens Stellen über jedem Mitglied und unter dem letzten (sie wird dort Mitglied) und auf jeder
// eingeklappten Kopfzeile (zuoberst in die Gruppe); über dem Kopf und unter dem Kasten liegt sie außerhalb. Ein Block
// (d.block) landet nur zwischen Einheiten, sonst zerrisse er eine Gruppe.
func (k *ebenenLeiste) ebenenZiele(d ebenenDruck) []ebenenZiel {
	kastenVon := func(z ebenenZeileLage) image.Rectangle {
		for _, ka := range k.kaesten {
			if ka.gruppe == z.gruppe && ka.rahmen.Min.Y <= z.rahmen.Min.Y && ka.rahmen.Max.Y >= z.rahmen.Max.Y {
				return ka.rahmen
			}
		}
		return z.rahmen
	}
	var ziele []ebenenZiel
	for i, z := range k.zeilen {
		switch {
		case z.art == eintragBild, z.art == eintragZeile && z.gruppe == 0:
			ziele = append(ziele, ebenenZiel{slot: z.slot, fang: z.rahmen.Min.Y, linie: z.rahmen.Min.Y})
		case z.art == eintragKopf:
			ka := kastenVon(z)
			ziele = append(ziele, ebenenZiel{slot: z.slot, fang: ka.Min.Y, linie: ka.Min.Y})
			if !d.block && k.eingeklappt[z.gruppe] { // auf die eingeklappte Kopfzeile: zuoberst in die Gruppe
				ziele = append(ziele, ebenenZiel{slot: z.slot, gruppe: z.gruppe, inGruppe: true, auf: true,
					fang: (z.rahmen.Min.Y + z.rahmen.Max.Y) / 2, linie: z.rahmen.Min.Y, kasten: ka})
			}
		case !d.block: // Mitglied im offenen Kasten
			ka := kastenVon(z)
			ziele = append(ziele, ebenenZiel{slot: z.slot, gruppe: z.gruppe, inGruppe: true, fang: z.rahmen.Min.Y,
				linie: z.rahmen.Min.Y, kasten: ka})
			if i+1 >= len(k.zeilen) || k.zeilen[i+1].art != eintragZeile || k.zeilen[i+1].gruppe != z.gruppe {
				// Unter dem letzten Mitglied, noch im Kasten: Das untere Viertel der Zeile fängt, die Linie steht im
				// Abstand zum Kastenrand.
				ziele = append(ziele, ebenenZiel{slot: z.slot + 1, gruppe: z.gruppe, inGruppe: true,
					fang: z.rahmen.Max.Y - z.rahmen.Dy()/4, linie: ka.Max.Y, kasten: ka})
			}
		}
	}
	return ziele
}

// zielBei ist das Ziel, dessen Fanghöhe y am nächsten liegt (bei Gleichstand das obere).
func zielBei(ziele []ebenenZiel, y int) ebenenZiel {
	var best ebenenZiel
	abstand := -1
	for _, z := range ziele {
		a := z.fang - y
		if a < 0 {
			a = -a
		}
		if abstand < 0 || a < abstand {
			best, abstand = z, a
		}
	}
	return best
}

// abschnittKopf zeichnet eine einklappbare Überschrift (Versalien, Dreieck) über die Breite und liefert ihre Höhe.
func (e *editor) abschnittKopf(gtx layout.Context, c *widget.Clickable, text string, zu bool, x, y, breite int) int {
	h := e.seiteText(gtx, strings.ToUpper(text), 12, farbeNebentext, image.Pt(x+gtx.Dp(14), y), breite-gtx.Dp(14), 1)
	m := image.Pt(x+gtx.Dp(5), y+h/2)
	var pf clip.Path
	pf.Begin(gtx.Ops)
	s := float32(gtx.Dp(4))
	mf := f32.Pt(float32(m.X), float32(m.Y))
	if zu { // ▸
		pf.MoveTo(mf.Add(f32.Pt(-s/2, -s)))
		pf.LineTo(mf.Add(f32.Pt(s/2+1, 0)))
		pf.LineTo(mf.Add(f32.Pt(-s/2, s)))
	} else { // ▾
		pf.MoveTo(mf.Add(f32.Pt(-s, -s/2)))
		pf.LineTo(mf.Add(f32.Pt(s, -s/2)))
		pf.LineTo(mf.Add(f32.Pt(0, s/2+1)))
	}
	pf.Close()
	paint.FillShape(gtx.Ops, farbeNebentext, clip.Outline{Path: pf.End()}.Op())
	e.knopfAn(gtx, c, image.Rect(x, y-gtx.Dp(2), x+breite, y+h+gtx.Dp(2)))
	return h
}

// ebenenMasse sind die Maße der Liste in Pixeln.
type ebenenMasse struct{ breite, zeile, abstand, kopf, einzug int }

// ebenenAufbau legt die Einträge der Liste an (ohne Gio, Lagen ab 0 in Listenkoordinaten): Ebenen von oben, zusammen-
// hängende Mitglieder einer Gruppe in einem Kasten mit Kopfzeile (eingeklappt nur der Kopf), zuletzt das Bild. Liefert
// Einträge, Kästen und die Höhe des Inhalts.
func ebenenAufbau(zeilen []canvas.EbenenZeile, eingeklappt map[int]bool, m ebenenMasse) ([]ebenenZeileLage,
	[]ebenenKasten, int) {
	var ein []ebenenZeileLage
	var ka []ebenenKasten
	y := 0
	for i := 0; i < len(zeilen); {
		g := zeilen[i].Gruppe
		if g == 0 {
			ein = append(ein, ebenenZeileLage{art: eintragZeile, id: zeilen[i].ID, slot: i,
				rahmen: image.Rect(0, y, m.breite, y+m.zeile)})
			y += m.zeile + m.abstand
			i++
			continue
		}
		j := i
		var ids []int
		for j < len(zeilen) && zeilen[j].Gruppe == g {
			ids = append(ids, zeilen[j].ID)
			j++
		}
		oben := y
		ein = append(ein, ebenenZeileLage{art: eintragKopf, gruppe: g, ids: ids, slot: i,
			rahmen: image.Rect(1, y+1, m.breite-1, y+1+m.kopf)})
		y += 1 + m.kopf + m.abstand
		if !eingeklappt[g] {
			for n := i; n < j; n++ {
				ein = append(ein, ebenenZeileLage{art: eintragZeile, id: zeilen[n].ID, gruppe: g, slot: n,
					rahmen: image.Rect(m.einzug, y, m.breite-m.abstand, y+m.zeile)})
				y += m.zeile + m.abstand
			}
		}
		ka = append(ka, ebenenKasten{gruppe: g, rahmen: image.Rect(0, oben, m.breite, y)})
		y += m.abstand
		i = j
	}
	y += m.abstand // das Bild etwas abgesetzt (Punkt 6)
	ein = append(ein, ebenenZeileLage{art: eintragBild, slot: len(zeilen), rahmen: image.Rect(0, y, m.breite, y+m.zeile)})
	y += m.zeile
	return ein, ka, y
}

// zeichneEbenen zeichnet den Abschnitt samt Trennlinie unter dem Inhalt darüber (endet bei y) und liefert sein Ende.
// Er hängt am unteren Rand der Leiste (unten), solange Platz ist: Wählt ein Klick in der Liste ein anderes Objekt, ändert
// sich der Inhalt darüber (Schrift, Strichstärke, Farbe), die Liste aber bleibt unter dem Zeiger stehen — sonst träfe
// der zweite Klick eines Doppelklicks oder ein Ziehen eine andere Zeile. Fehlt Platz, rückt er an y und die Liste
// schrumpft (mindestens eine Zeile, sie blättert).
func (e *editor) zeichneEbenen(gtx layout.Context, x, y, breite, spalte, unten int) int {
	_ = spalte
	k := &e.ebenen
	zu := k.zu || k.autoZu // vom Nutzer oder aus Platzmangel eingeklappt (Verify V23-2)
	k.gezeigt, k.namen, k.zeilen, k.kaesten = false, nil, nil, nil
	k.liste, k.deck.rahmen, k.name.rahmen = image.Rectangle{}, image.Rectangle{}, image.Rectangle{}
	k.knopfRahmen = [ebKnopfAnzahl]image.Rectangle{}
	fh := gtx.Dp(26)
	k.zeileH, k.augeB = gtx.Dp(ebeneZeileDp), gtx.Dp(ebeneAugeDp)
	zeilen := e.s.Ebenen()
	x0 := x - gtx.Dp(8) // Zeilen reichen etwas über den Innenrand hinaus (Muster v2)
	m := ebenenMasse{breite: breite + gtx.Dp(16), zeile: k.zeileH, abstand: gtx.Dp(ebeneAbstandDp),
		kopf: gtx.Dp(ebeneKopfDp), einzug: gtx.Dp(ebeneEinzugDp)}
	eintraege, kaesten, inhaltH := ebenenAufbau(zeilen, k.eingeklappt, m)
	k.inhaltH = inhaltH
	hinweisH := gtx.Dp(32) // zwei Zeilen Nebentext
	trennH, kopfH := gtx.Dp(28), gtx.Dp(30)
	listeH := max(k.zeileH, min(k.inhaltH, ebenenMaxZeilen*(k.zeileH+m.abstand)))
	rest := trennH + kopfH + gtx.Dp(8) + fh + gtx.Dp(8) + hinweisH // alles außer der Liste
	if zu {
		rest, listeH = trennH+gtx.Dp(28), 0
	}
	oben := unten - gtx.Dp(8) - rest - listeH
	if oben < y {
		oben = y
		if !zu {
			listeH = max(k.zeileH, unten-gtx.Dp(8)-rest-y)
		}
	}
	ly := oben + trennH/2
	paint.FillShape(gtx.Ops, farbeLinie, clip.Rect(image.Rect(x-gtx.Dp(8), ly, x+breite+gtx.Dp(8), ly+gtx.Dp(1))).Op())
	y = oben + trennH
	// Kopf: Überschrift links, Deckkraft der gewählten Ebene rechts in derselben Zeile (Punkt 4).
	feldB := gtx.Dp(70)
	labelB := e.feldTextBreite(gtx, i18n.T("Opacity"), 13)
	kopfB := breite
	if !zu {
		kopfB = breite - feldB - labelB - gtx.Dp(16)
	}
	h := e.abschnittKopf(gtx, &k.kopf, i18n.T("Layers"), zu, x, y, kopfB)
	if zu {
		return y + h + gtx.Dp(12)
	}
	k.gezeigt = true
	fy := y + h/2 - fh/2
	e.seiteText(gtx, i18n.T("Opacity"), 13, farbeNebentext, image.Pt(x+breite-feldB-gtx.Dp(8)-labelB, fy+gtx.Dp(5)), labelB, 1)
	k.deck.rahmen = image.Rect(x+breite-feldB, fy, x+breite, fy+fh)
	e.zeichneEingabe(gtx, &k.deck)
	y = fy + fh + gtx.Dp(8)

	k.liste = image.Rect(x0, y, x0+m.breite, y+listeH)
	// Wahl per Tastatur, Knopf oder auf der Leinwand: zur gewählten Zeile blättern (Punkt 8).
	if e.s.Auswahl != k.letzteAuswahl {
		k.letzteAuswahl, k.zeigeGewaehlte = e.s.Auswahl, e.s.Auswahl != 0
	}
	if k.zeigeGewaehlte {
		k.zeigeGewaehlte = false
		if r, ok := eintragZumZeigen(eintraege, zeilen); ok { // zur Hauptauswahl, nicht zur untersten gewählten (F-945)
			k.versatz = blaetternZuRahmen(k.versatz, r.Min.Y, r.Max.Y, k.liste.Dy())
		}
	}
	k.versatz = max(0, min(k.versatz, k.inhaltH-k.liste.Dy()))
	versatz := image.Pt(k.liste.Min.X, y-k.versatz)
	nachID := map[int]canvas.EbenenZeile{}
	for _, z := range zeilen {
		nachID[z.ID] = z
		k.namen = append(k.namen, e.ebenenName(z))
	}
	k.namen = append(k.namen, i18n.T("Image"))

	lc := clip.Rect(k.liste).Push(gtx.Ops)
	for _, ka := range kaesten {
		r := ka.rahmen.Add(versatz)
		k.kaesten = append(k.kaesten, ebenenKasten{gruppe: ka.gruppe, rahmen: r})
		f := gruppenFarbe(ka.gruppe)
		f.A = 0xB0
		paint.FillShape(gtx.Ops, f, clip.Stroke{Path: clip.Rect(r).Path(), Width: float32(gtx.Dp(1))}.Op())
	}
	for _, z := range eintraege {
		z.rahmen = z.rahmen.Add(versatz)
		k.zeilen = append(k.zeilen, z)
		if z.rahmen.Max.Y <= k.liste.Min.Y || z.rahmen.Min.Y >= k.liste.Max.Y {
			continue
		}
		switch z.art {
		case eintragZeile:
			ez := nachID[z.id]
			e.zeichneEbenenZeile(gtx, ez, e.ebenenName(ez), z.rahmen)
		case eintragKopf:
			e.zeichneGruppenKopf(gtx, z)
		case eintragBild:
			e.zeichneBildZeile(gtx, z.rahmen)
		}
	}
	if k.zeigerDa { // Zeigen nach dem Aufbau neu bestimmen: Rad, Umordnen, Einklappen verschieben die Zeilen (B-5)
		k.ueber, k.ueberHat = k.zeileBei(k.zeiger)
		if k.ueberHat && k.ueber.art == eintragBild {
			k.ueberHat = false
		}
	}
	// eingeklappt nur für Gruppen, die es in diesem Bild gibt (Kritik B-6: Kennungen werden wieder vergeben)
	for g := range k.eingeklappt {
		da := false
		for _, ka := range kaesten {
			da = da || ka.gruppe == g
		}
		if !da {
			delete(k.eingeklappt, g)
		}
	}
	if k.druck.zieht && k.zeigerDa {
		// Das Mitblättern am Rand verschiebt die Zeilen: Ziel aus der neuen Lage bestimmen (Kritik #424 K-3).
		e.ebenenZielSetzen(k.zeiger.Y)
	}
	if d := k.druck; d.zieht && d.aendert { // Einfügestelle; ohne Änderung keine (F-1284)
		if d.ziel.inGruppe && d.ziel.gruppe != 0 { // der Kasten, in den die Zeile kommt
			rahmen(gtx.Ops, d.ziel.kasten, gtx.Dp(2), farbeAkzent)
		}
		if !d.ziel.auf {
			ly := d.ziel.linie - m.abstand/2
			paint.FillShape(gtx.Ops, farbeAkzent, clip.Rect(image.Rect(k.liste.Min.X, ly-gtx.Dp(1), k.liste.Max.X, ly+gtx.Dp(1))).Op())
		}
	}
	// Ereignisfläche der Liste: unter den Feldern der Zeile (Namensfeld), weil vorher angemeldet.
	ec := clip.Rect(k.liste).Push(gtx.Ops)
	event.Op(gtx.Ops, &k.liste)
	ec.Pop()
	if e.ebenen.umbenennen != 0 {
		for _, z := range k.zeilen {
			if z.art == eintragZeile && z.id == e.ebenen.umbenennen {
				l := ebenenSpalten(gtx, z.rahmen, k.augeB)
				k.name.rahmen = image.Rect(l.name, z.rahmen.Min.Y+gtx.Dp(6), z.rahmen.Max.X-k.augeB, z.rahmen.Max.Y-gtx.Dp(6))
				e.zeichneEingabe(gtx, &k.name)
			}
		}
	}
	lc.Pop()
	y = k.liste.Max.Y + gtx.Dp(8)

	// Symbolknöpfe ↑ ↓ Doppeln Löschen, rechts die Zahl der Ebenen (Punkt 7)
	kann := []bool{e.s.KannEbeneSchritt(1), e.s.KannEbeneSchritt(-1), e.s.KannEbene(), e.s.KannLoeschen()}
	symbole := []icons.Symbol{icons.Hoch, icons.Runter, icons.Doppeln, icons.Loeschen}
	bx := x
	for j := 0; j < ebKnopfAnzahl; j++ {
		if j == ebKnopfDoppeln {
			bx += gtx.Dp(8)
		}
		r := image.Rect(bx, y, bx+gtx.Dp(32), y+fh)
		bx = r.Max.X + gtx.Dp(4)
		k.knopfRahmen[j] = r
		e.knopfFlaeche(gtx, &k.knoepfe[j], r, false, kann[j])
		vorn := farbeText
		if !kann[j] {
			vorn = farbeNebentext
		}
		s := gtx.Dp(18)
		zeichneSymbol(gtx, symbole[j], r.Min.Add(image.Pt((r.Dx()-s)/2, (r.Dy()-s)/2)), s, vorn, vorn)
		e.knopfAn(gtx, &k.knoepfe[j], r)
	}
	zahl := fmt.Sprintf(i18n.N("%d layer", "%d layers", len(zeilen)), len(zeilen))
	zb := e.feldTextBreite(gtx, zahl, 12)
	e.seiteText(gtx, zahl, 12, farbeNebentext, image.Pt(x+breite-zb, y+gtx.Dp(6)), zb, 1)
	y += fh + gtx.Dp(8)
	k.hinweisY = y
	y += e.seiteText(gtx, i18n.T("Redaction is part of the image (permanent)."), 12, farbeNebentext, image.Pt(x, y), breite, 2)
	return y
}

// eintragZumZeigen ist der Eintrag der Hauptauswahl, bei eingeklappter Gruppe ihre Kopfzeile.
func eintragZumZeigen(ein []ebenenZeileLage, zeilen []canvas.EbenenZeile) (image.Rectangle, bool) {
	i := zeileZumZeigen(zeilen)
	if i < 0 {
		return image.Rectangle{}, false
	}
	id := zeilen[i].ID
	for _, z := range ein {
		if z.art == eintragZeile && z.id == id {
			return z.rahmen, true
		}
	}
	for _, z := range ein {
		if z.art == eintragKopf && slices.Contains(z.ids, id) {
			return z.rahmen, true
		}
	}
	return image.Rectangle{}, false
}

// farbeAuswahlWeitere ist der Grund weiterer gewählter Zeilen: das Grün der Auswahl, halb durchscheinend.
var farbeAuswahlWeitere = color.NRGBA{R: farbeAuswahl.R, G: farbeAuswahl.G, B: farbeAuswahl.B, A: 0x70}

// gruppenFarben sind die Farben der Gruppenkästen, reihum nach der Kennung (deutlich auf dem dunklen Grund und neben
// dem Grün der Auswahl).
var gruppenFarben = []color.NRGBA{
	{R: 0xF2, G: 0x8C, B: 0x28, A: 0xFF}, {R: 0x4A, G: 0x9E, B: 0xF0, A: 0xFF}, {R: 0xD0, G: 0x5C, B: 0xE3, A: 0xFF},
	{R: 0xF2, G: 0xC9, B: 0x4C, A: 0xFF}, {R: 0xEF, G: 0x5B, B: 0x5B, A: 0xFF}, {R: 0x5F, G: 0xD3, B: 0xC4, A: 0xFF},
}

// gruppenFarbe ist die Farbe des Kastens der Gruppe g (g ≥ 1).
func gruppenFarbe(g int) color.NRGBA { return gruppenFarben[(g-1)%len(gruppenFarben)] }

// ebenenZeilenGrund ist der Grund einer gewählten Zeile: die Hauptauswahl kräftig, weitere gewählte schwächer, damit
// die Hauptauswahl erkennbar bleibt (F-945); false für nicht gewählte.
func ebenenZeilenGrund(z canvas.EbenenZeile) (color.NRGBA, bool) {
	switch {
	case z.Gewaehlt && z.Haupt:
		return farbeAuswahl, true
	case z.Gewaehlt:
		return farbeAuswahlWeitere, true
	}
	return color.NRGBA{}, false
}

// blaetternZu liefert den Versatz der Ebenenliste (Höhe hoehe, Zeilen zu zeileH), bei dem Zeile i ganz sichtbar ist:
// unverändert, wenn sie es schon ist, sonst so wenig wie möglich verschoben (F-974).
func blaetternZu(versatz, i, zeileH, hoehe int) int {
	return blaetternZuRahmen(versatz, i*zeileH, (i+1)*zeileH, hoehe)
}

// blaetternZuRahmen ist blaetternZu für einen Eintrag von oben bis unten (Inhaltskoordinaten, mit dem Versatz gezeichnet:
// oben − versatz ist die Lage in der Liste).
func blaetternZuRahmen(versatz, oben, unten, hoehe int) int {
	switch {
	case oben < versatz:
		return oben
	case unten > versatz+hoehe:
		return unten - hoehe
	}
	return versatz
}

// zeileZumZeigen ist die Zeile, zu der die Liste nach einer Wahl blättert: die der Hauptauswahl (-1: keine).
func zeileZumZeigen(zeilen []canvas.EbenenZeile) int {
	for i, z := range zeilen {
		if z.Haupt {
			return i
		}
	}
	return -1
}

// ebenenLage sind die Spalten einer Zeile im Fenster (Punkt 2).
type ebenenLage struct {
	vorschau image.Rectangle
	art      image.Point // links oben des Symbols der Art
	name     int         // linker Rand des Namens
}

// ebenenSpalten legt Auge (links, augeB), Vorschau, Symbol der Art und Namen einer Zeile r fest.
func ebenenSpalten(gtx layout.Context, r image.Rectangle, augeB int) ebenenLage {
	vb, vh := gtx.Dp(ebeneVorschauB), gtx.Dp(ebeneVorschauH)
	v := image.Rect(r.Min.X+augeB+gtx.Dp(2), r.Min.Y+(r.Dy()-vh)/2, r.Min.X+augeB+gtx.Dp(2)+vb, r.Min.Y+(r.Dy()+vh)/2)
	a := image.Pt(v.Max.X+gtx.Dp(8), r.Min.Y+(r.Dy()-gtx.Dp(ebeneArtDp))/2)
	return ebenenLage{vorschau: v, art: a, name: a.X + gtx.Dp(ebeneArtDp) + gtx.Dp(6)}
}

// karte zeichnet den Grund einer Zeile mit feiner Umrandung (Punkt 1); gewählt grün.
func karte(gtx layout.Context, r image.Rectangle, grund, rand color.NRGBA) {
	paint.FillShape(gtx.Ops, grund, clip.Rect(r).Op())
	paint.FillShape(gtx.Ops, rand, clip.Stroke{Path: clip.Rect(r).Path(), Width: float32(gtx.Dp(1))}.Op())
}

// ebenenMerkzeichen sind die Merkzeichen einer Zeile (Punkt 3): „fx“ bei Schatten, die Deckkraft unter 100 %.
func ebenenMerkzeichen(eb document.Ebene) string {
	var teile []string
	if eb.Schatten.An {
		teile = append(teile, "fx")
	}
	if d := eb.Deckkraft(); d < 100 {
		teile = append(teile, fmt.Sprintf(i18n.TK("status bar", "%d%%"), d))
	}
	return strings.Join(teile, "  ")
}

// zeichneEbenenZeile zeichnet eine Ebene als Karte: Auge, Vorschau, Symbol der Art, Name, Merkzeichen, Schloss.
func (e *editor) zeichneEbenenZeile(gtx layout.Context, z canvas.EbenenZeile, name string, r image.Rectangle) {
	k := &e.ebenen
	grund, rand := farbeKarte, farbeKarteRand
	if g, ok := ebenenZeilenGrund(z); ok {
		grund, rand = g, farbeGruenText
		if !z.Haupt {
			rand = farbeKarteRand
		}
	}
	karte(gtx, r, grund, rand)
	vorn, blass := farbeText, farbeNebentext
	if z.Ebene.Ausgeblendet {
		vorn = farbeNebentext
	}
	if z.Haupt && z.Gewaehlt {
		blass = farbeText
	}
	s := gtx.Dp(18)
	auge := icons.Sichtbar
	if z.Ebene.Ausgeblendet {
		auge = icons.Verborgen
	}
	zeichneSymbol(gtx, auge, image.Pt(r.Min.X+(k.augeB-s)/2+gtx.Dp(2), r.Min.Y+(r.Dy()-s)/2), s, vorn, vorn)
	l := ebenenSpalten(gtx, r, k.augeB)
	if z.Ebene.Ausgeblendet { // die ganze Zeile blass (Punkt 1)
		po := paint.PushOpacity(gtx.Ops, 0.45)
		e.zeichneVorschau(gtx, z.Objekt, l.vorschau)
		po.Pop()
	} else {
		e.zeichneVorschau(gtx, z.Objekt, l.vorschau)
	}
	zeichneSymbol(gtx, werkzeugSymbol(z.Art), l.art, gtx.Dp(ebeneArtDp), blass, blass)
	merk := ebenenMerkzeichen(z.Ebene)
	mb := 0
	if merk != "" {
		mb = e.feldTextBreite(gtx, merk, 11)
		e.seiteText(gtx, merk, 11, blass, image.Pt(r.Max.X-k.augeB-gtx.Dp(4)-mb, r.Min.Y+(r.Dy()-gtx.Dp(15))/2), mb, 1)
		mb += gtx.Dp(6)
	}
	if z.ID != k.umbenennen {
		e.seiteText(gtx, name, 13, vorn, image.Pt(l.name, r.Min.Y+(r.Dy()-gtx.Dp(17))/2),
			r.Max.X-k.augeB-l.name-gtx.Dp(4)-mb, 1)
	}
	schloss := farbeSchlossOffen
	if z.Ebene.Gesperrt {
		schloss = farbeText
	}
	zeichneSymbol(gtx, icons.Sperren, image.Pt(r.Max.X-k.augeB+(k.augeB-s)/2-gtx.Dp(2), r.Min.Y+(r.Dy()-s)/2), s, schloss, schloss)
}

// zeichneGruppenKopf zeichnet die Kopfzeile eines Gruppenkastens (Punkt 5): Auge und Schloss für alle Mitglieder,
// Dreieck, „Gruppe · N Objekte“ in der Farbe der Gruppe.
func (e *editor) zeichneGruppenKopf(gtx layout.Context, z ebenenZeileLage) {
	k := &e.ebenen
	r := z.rahmen
	paint.FillShape(gtx.Ops, farbeLinie, clip.Rect(r).Op())
	s := gtx.Dp(16)
	verborgen := e.s.GruppeAlleAn(z.gruppe, canvas.SchalterAusblenden)
	auge, vorn := icons.Sichtbar, farbeText
	if verborgen {
		auge, vorn = icons.Verborgen, farbeNebentext
	}
	zeichneSymbol(gtx, auge, image.Pt(r.Min.X+(k.augeB-s)/2+gtx.Dp(2), r.Min.Y+(r.Dy()-s)/2), s, vorn, vorn)
	f := gruppenFarbe(z.gruppe)
	// Dreieck: ▾ offen, ▸ eingeklappt
	m := f32.Pt(float32(r.Min.X+k.augeB+gtx.Dp(8)), float32(r.Min.Y+r.Dy()/2))
	d := float32(gtx.Dp(4))
	var pf clip.Path
	pf.Begin(gtx.Ops)
	if k.eingeklappt[z.gruppe] {
		pf.MoveTo(m.Add(f32.Pt(-d/2, -d)))
		pf.LineTo(m.Add(f32.Pt(d/2+1, 0)))
		pf.LineTo(m.Add(f32.Pt(-d/2, d)))
	} else {
		pf.MoveTo(m.Add(f32.Pt(-d, -d/2)))
		pf.LineTo(m.Add(f32.Pt(d, -d/2)))
		pf.LineTo(m.Add(f32.Pt(0, d/2+1)))
	}
	pf.Close()
	paint.FillShape(gtx.Ops, f, clip.Outline{Path: pf.End()}.Op())
	text := fmt.Sprintf(i18n.N("Group · %d object", "Group · %d objects", len(z.ids)), len(z.ids))
	tx := r.Min.X + k.augeB + gtx.Dp(18)
	e.seiteText(gtx, text, 12, f, image.Pt(tx, r.Min.Y+(r.Dy()-gtx.Dp(16))/2), r.Max.X-k.augeB-tx, 1)
	schloss := farbeSchlossOffen
	if e.s.GruppeAlleAn(z.gruppe, canvas.SchalterSperren) {
		schloss = farbeText
	}
	zeichneSymbol(gtx, icons.Sperren, image.Pt(r.Max.X-k.augeB+(k.augeB-s)/2-gtx.Dp(2), r.Min.Y+(r.Dy()-s)/2), s, schloss, schloss)
}

// zeichneBildZeile zeichnet die unterste Zeile: das Bild mit Zusatz „Hintergrund“ und geschlossenem Schloss, ohne
// Auge und ohne Aktionen (Punkt 6).
func (e *editor) zeichneBildZeile(gtx layout.Context, r image.Rectangle) {
	k := &e.ebenen
	karte(gtx, r, farbeKarte, farbeKarteRand)
	l := ebenenSpalten(gtx, r, k.augeB)
	v := l.vorschau
	paint.FillShape(gtx.Ops, color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}, clip.Rect(v).Op())
	if g := e.bildOp.Size(); g.X > 0 && g.Y > 0 {
		f := math.Min(float64(v.Dx())/float64(g.X), float64(v.Dy())/float64(g.Y))
		b := image.Pt(int(math.Round(float64(g.X)*f)), int(math.Round(float64(g.Y)*f)))
		ziel := image.Rectangle{Min: v.Min.Add(v.Size().Sub(b).Div(2))}
		ziel.Max = ziel.Min.Add(b)
		bildIn(gtx, e.bildOp, ziel, paint.FilterLinear)
	}
	paint.FillShape(gtx.Ops, farbeLinie, clip.Stroke{Path: clip.Rect(v).Path(), Width: float32(gtx.Dp(1))}.Op())
	zeichneSymbol(gtx, icons.GanzesBild, l.art, gtx.Dp(ebeneArtDp), farbeNebentext, farbeNebentext)
	name := i18n.T("Image")
	nb := e.feldTextBreite(gtx, name, 13)
	ty := r.Min.Y + (r.Dy()-gtx.Dp(17))/2
	e.seiteText(gtx, name, 13, farbeText, image.Pt(l.name, ty), r.Max.X-k.augeB-l.name, 1)
	zx := l.name + nb + gtx.Dp(8)
	if zx < r.Max.X-k.augeB {
		e.seiteText(gtx, i18n.T("Background"), 11, farbeNebentext, image.Pt(zx, ty+gtx.Dp(2)), r.Max.X-k.augeB-zx, 1)
	}
	s := gtx.Dp(18)
	zeichneSymbol(gtx, icons.Sperren, image.Pt(r.Max.X-k.augeB+(k.augeB-s)/2-gtx.Dp(2), r.Min.Y+(r.Dy()-s)/2), s,
		farbeText, farbeText)
}

// zeichneEbenenZeigen zeigt auf der Leinwand das Objekt der Zeile unter dem Zeiger, über einer Kopfzeile alle
// Mitglieder, mit dünnem orangem Rahmen (ADR-0032 Nachtrag 1 Punkt 8).
func (e *editor) zeichneEbenenZeigen(gtx layout.Context) {
	k := &e.ebenen
	if !k.ueberHat || !k.gezeigt || e.bibl.offen {
		return
	}
	ids := k.ueber.ids
	if k.ueber.art == eintragZeile {
		ids = []int{k.ueber.id}
	}
	fe := func(p document.Punkt) image.Point {
		q := e.s.Abb.ZuFenster(e.s.D.ZuAnsicht(p))
		return image.Pt(int(math.Round(q.X)), int(math.Round(q.Y)))
	}
	for _, id := range ids {
		o, ok := e.s.D.Objekt(id)
		if !ok {
			continue
		}
		if pts, ok := e.gedrehteEcken(o, float64(gtx.Dp(4))); ok { // gedreht wie das Objekt (F-1388)
			umrissLinie(gtx, pts, gtx.Dp(1), farbeAkzent)
			continue
		}
		for _, g := range auswahlRechtecke(e.s.D, o) {
			r := image.Rectangle{Min: fe(g.Min), Max: fe(g.Max)}.Canon().Inset(-gtx.Dp(4))
			rahmen(gtx.Ops, r, gtx.Dp(1), farbeAkzent)
		}
	}
}

// zeichneVorschau zeichnet o verkleinert und mittig in v auf hellem Grund, mit denselben Zeichenwegen wie die Leinwand
// (zeichneObjekt), ohne Stauchen und Zuschnitt: die Vorschau zeigt das ganze Objekt.
func (e *editor) zeichneVorschau(gtx layout.Context, o document.Objekt, v image.Rectangle) {
	paint.FillShape(gtx.Ops, color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}, clip.Rect(v).Op())
	defer func() {
		paint.FillShape(gtx.Ops, farbeLinie, clip.Stroke{Path: clip.Rect(v).Path(), Width: float32(gtx.Dp(1))}.Op())
	}()
	g := o.Grenzen()
	if t, ok := o.(document.Text); ok { // Sprechblase: samt Spitze
		g = t.Huelle()
	}
	if p, ok := o.(document.Pfeil); ok { // die Köpfe ragen über die Grenzen hinaus (ADR-0021 Nachtrag 19)
		g = g.Vereint(p.Form().Huelle(p.Strich.Breite))
	}
	gb, gh := g.Breite(), g.Hoehe()
	if !(gb > 0) || !(gh > 0) {
		return
	}
	innen := v.Inset(gtx.Dp(3))
	f := math.Min(float64(innen.Dx())/gb, float64(innen.Dy())/gh)
	f = math.Min(f, 4) // winzige Objekte nicht aufblähen
	ox := float64(innen.Min.X) + (float64(innen.Dx())-gb*f)/2 - g.Min.X*f
	oy := float64(innen.Min.Y) + (float64(innen.Dy())-gh*f)/2 - g.Min.Y*f
	// Dünne Striche verschwänden in der Verkleinerung: mindestens 1,5 Pixel der Vorschau (nur hier, nicht im Dokument).
	switch w := o.(type) {
	case document.Pfeil:
		w.Strich.Breite = math.Max(w.Strich.Breite, 1.5/f)
		o = w
	case document.Kasten:
		w.Strich.Breite = math.Max(w.Strich.Breite, 1.5/f)
		o = w
	case document.Lupe:
		w.Strich.Breite = math.Max(w.Strich.Breite, 1.5/f)
		o = w
	case document.Freihand: // Punkte bleiben dieselben (Zeiger), nur die Breite ändert sich (F-1042)
		w.Strich.Breite = math.Max(w.Strich.Breite, 1.5/f)
		o = w
	case document.Vieleck: // ebenso die Ecken (ADR-0065)
		w.Strich.Breite = math.Max(w.Strich.Breite, 1.5/f)
		o = w
	}
	c := clip.Rect(v).Push(gtx.Ops)
	t := op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(float32(f), float32(f))).
		Offset(f32.Pt(float32(ox), float32(oy)))).Push(gtx.Ops)
	an := func(p document.Punkt) f32.Point { return f32.Pt(float32(p.X), float32(p.Y)) }
	sicht := image.Rect(int(math.Floor(g.Min.X)), int(math.Floor(g.Min.Y)), int(math.Ceil(g.Max.X)), int(math.Ceil(g.Max.Y)))
	e.zeichneObjekt(gtx, o, an, sicht, true)
	t.Pop()
	c.Pop()
}

// gruppieren macht die gewählten zu einer Gruppe (Strg+G). Holt das die Mitglieder in der Stapelfolge zusammen, sagt
// es die Fußzeile in einem Satz (ADR-0044 Nachtrag 4 Punkt 1: dezent, aber sichtbar).
func (e *editor) gruppieren() {
	ok, umgestellt := e.s.GruppierenZusammen()
	if ok && umgestellt {
		e.melde(i18n.T("Grouped. The members now lie together under the topmost one; Ctrl+Z undoes it."), false)
	}
}
