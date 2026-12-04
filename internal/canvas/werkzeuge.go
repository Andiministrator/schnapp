// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Werkzeug ist das aktive Werkzeug des Editors (ADR-0021).
type Werkzeug int

const (
	WerkzeugAuswahl       Werkzeug = iota // auswählen, verschieben, Griffe
	WerkzeugPfeil                         // Ziehen vom Anfang zur Spitze
	WerkzeugKasten                        // Ziehen von Ecke zu Ecke
	WerkzeugText                          // Klick setzt ein Textfeld
	WerkzeugNummer                        // Klick setzt eine Schritt-Nummer
	WerkzeugSchwaerzen                    // Rahmen ziehen: Pixel schwarz überschreiben (ADR-0022)
	WerkzeugVerpixeln                     // Rahmen ziehen: Mosaik ohne Bezug zum Inhalt (ADR-0022 Nachtrag 1)
	WerkzeugZuschneiden                   // Rahmen ziehen: sichtbarer Ausschnitt (ADR-0023)
	WerkzeugStauchen                      // Band ziehen: Zeilen oder Spalten herausnehmen (ADR-0023)
	WerkzeugLupe                          // Quelle aufziehen, das Ziel erscheint vergrößert daneben (ADR-0033)
	WerkzeugSprechblase                   // Spitze setzen, zum Ort des Texts ziehen, tippen (ADR-0021 Nachtrag 13)
	WerkzeugEllipse                       // Ziehen von Ecke zu Ecke, Umschalt = Kreis (ADR-0047)
	WerkzeugTextmarker                    // Ziehen wie der Pfeil, multiplizierend, Umschalt = waagerecht (ADR-0048)
	WerkzeugFreihand                      // freier Strich, beim Loslassen geglättet, Umschalt = gerade (ADR-0049)
	WerkzeugStempel                       // Druck setzt einen Stempel, Ziehen verschiebt ihn (ADR-0052)
	WerkzeugSpotlight                     // Ziehen wie der Kasten, außen abgedunkelt; Umschalt = Quadrat bzw. Kreis (ADR-0053)
	WerkzeugWeichzeichnen                 // Rahmen ziehen: Pixel weichzeichnen, endgültig, nicht sicher (ADR-0058)
	WerkzeugBereich                       // Bereich wählen (Rechteck, Ellipse), dann damit handeln (ADR-0063, bereich.go)
	WerkzeugLinie                         // Ziehen wie der Pfeil, ohne Spitzen; Umschalt = 45° (ADR-0031 Nachträge 19 und 20)
	WerkzeugVieleck                       // Klicks setzen Ecken einer geschlossenen Form (ADR-0065, vieleck.go)
)

// Werte des Verpixelns (ADR-0022 Nachtrag 1), Größen in Pixeln des Originals. Die Blockgröße ist nur noch Optik: Die
// Blockfarben hängen nicht vom Inhalt ab.
const (
	VerpixelnBlock  = 12
	VerpixelnMosaik = 24
)

// SchwaerzArt ist die Art, in der ein Rahmen unkenntlich gemacht wird (ADR-0022, ADR-0058).
type SchwaerzArt int

const (
	SchwaerzSchwarz SchwaerzArt = iota // deckend schwarz füllen
	SchwaerzMosaik                     // Mosaik ohne Bezug zum Inhalt (ADR-0022 Nachtrag 1)
	SchwaerzWeich                      // weichzeichnen (ADR-0058)
)

// schwaerzArt liefert die Art des Werkzeugs w (Schwärzen, wenn w keines der drei ist).
func schwaerzArt(w Werkzeug) SchwaerzArt {
	switch w {
	case WerkzeugVerpixeln:
		return SchwaerzMosaik
	case WerkzeugWeichzeichnen:
		return SchwaerzWeich
	}
	return SchwaerzSchwarz
}

// Weichzeichnen (ADR-0058 Punkt 3): σ = max(WeichGrund · Faktor, kürzere Seite / WeichTeiler), höchstens
// document.MaxWeich, in Pixeln des Originals.
const (
	WeichGrund  = 6
	WeichTeiler = 4
)

// WeichSigma liefert σ für einen Rahmen, der in der Ansicht von d die Größe g hat (ADR-0058 Punkt 3, Nachtrag 1): Der
// Faktor folgt der Pixeldichte des Originals, nicht dem Zuschnitt (F-1197), die kürzere Seite dem, was man sieht —
// ein verborgener Streifen im Rahmen zählt nicht mit (F-1198).
func WeichSigma(d *document.Dokument, g image.Point) int {
	return min(document.MaxWeich, max(WeichGrund*document.KantenFaktor(d.OriginalGroesse()), min(g.X, g.Y)/WeichTeiler))
}

// Schwaerzfarbe füllt beim Schwärzen.
var Schwaerzfarbe = color.NRGBA{A: 0xFF}

// schwaerzt meldet, ob w ein Werkzeug ist, das Pixel überschreibt statt ein Objekt anzulegen.
func schwaerzt(w Werkzeug) bool {
	return w == WerkzeugSchwaerzen || w == WerkzeugVerpixeln || w == WerkzeugWeichzeichnen
}

// MinObjekt ist die Mindestgröße eines neuen Pfeils (Länge) oder Kastens (jede Seite) in Fensterpixeln: Kleiner
// bleibt beim Loslassen nichts liegen — ein versehentlicher Klick legt kein leeres Objekt an (ADR-0021).
const MinObjekt = 6.0

// Beschriftungsfarben sind die Farben der ersten Fassung (ADR-0021 Punkt 4): kräftig genug, dass weiße Schrift
// darauf lesbar bleibt. Die erste ist die Voreinstellung.
var Beschriftungsfarben = []color.NRGBA{
	{R: 0xD9, G: 0x3A, B: 0x33, A: 0xFF}, // Rot
	{R: 0x2F, G: 0x6F, B: 0xDB, A: 0xFF}, // Blau
	{R: 0x2E, G: 0x8B, B: 0x57, A: 0xFF}, // Grün
	{R: 0x1E, G: 0x21, B: 0x24, A: 0xFF}, // Dunkelgrau (grau-900)
}

// StandardFarbfelder sind die eigenen Farbfelder, solange es keine colors.ini gibt (ADR-0021 Nachtrag 24, Karte #364):
// die Beschriftungsfarben, dazu Weiß, Gelb und Orange.
var StandardFarbfelder = append(append([]color.NRGBA(nil), Beschriftungsfarben...),
	color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}, // Weiß
	color.NRGBA{R: 0xF2, G: 0xC2, B: 0x30, A: 0xFF}, // Gelb
	color.NRGBA{R: 0xF5, G: 0x8A, B: 0x1F, A: 0xFF}, // Orange
)

// Weiss ist die Schriftfarbe auf Text-Schildern (Nummern zeichnen Renderer und Export ohnehin weiß).
var Weiss = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}

// Farben und Breite des Textmarkers (ADR-0048 Punkte 5 und 6): deckend, durchsichtig wirkt er durch das Multiplizieren.
var (
	TextmarkerGelb  = color.NRGBA{R: 0xFF, G: 0xE6, B: 0x28, A: 0xFF}
	TextmarkerGruen = color.NRGBA{R: 0x7C, G: 0xFC, B: 0x6B, A: 0xFF}
	TextmarkerRosa  = color.NRGBA{R: 0xFF, G: 0x8A, B: 0xD8, A: 0xFF}
)

// TextmarkerBreite ist der Strich eines neuen Textmarkers bei Faktor 1 (ADR-0048 Punkt 5).
const TextmarkerBreite = 20.0

// Stil sind die Eigenschaften neuer Objekte, Größen in Pixeln des Originals.
type Stil struct {
	// Farbe ist der Vordergrund, Fuellung die Fläche von Kasten und Text-Schild (Deckkraft 0: keine), beide aus dem
	// Paar des zuletzt gewählten Werkzeugs mit Farbe (ADR-0021 Nachtrag 11, farbpaar.go).
	Farbe       color.NRGBA
	Fuellung    color.NRGBA
	Breite      float64 // Strich von Pfeil und Kasten
	Eckradius   float64 // Kasten
	Schriftgrad float64 // Text
	Radius      float64 // Nummer
	// Schrift, Stil und Ausrichtung neuer Texte (ADR-0021 Nachtrag 10); leere Schrift ist Go.
	Schrift         string
	Fett, Kursiv    bool
	Unterstrichen   bool
	Durchgestrichen bool
	Ausrichtung     document.Ausrichtung
	// Spitzenarten neuer Pfeile je Ende (ADR-0021 Nachträge 19 und 20); Nullwerte: Dreieck bei B, keine bei A.
	KopfEnde   document.Kopfart
	KopfAnfang document.Anfangskopf
	// Strichart neuer Pfeile, Kästen und Lupen (ADR-0021 Nachtrag 25); je Werkzeug wie alle Felder (ADR-0041).
	Strichart document.Strichart
	// Schatten neuer Objekte (ADR-0021 Nachtrag 26), je Werkzeug (ADR-0041); aus, mit der Voreinstellung als Werten.
	Schatten document.Schatten
	// Freihand: der Textmarker zieht einen freien Strich statt einer Strecke (ADR-0049 Punkt 5).
	Freihand bool
	// Lupenform neuer Lupen (ADR-0050 Punkt 9).
	Lupenform document.Lupenform
	// Blasenform neuer Texte und Sprechblasen (ADR-0051 Punkt 6); wirkt nur mit Spitze.
	Blasenform document.Blasenform
	// Zeichen und Kantenlänge neuer Stempel (ADR-0052 Punkt 7).
	Stempel        string
	Stempelgroesse float64
	// MehrOptionen zeigt in der rechten Leiste die seltenen Einstellungen des Werkzeugs (ADR-0031 Nachtrag 18); nur
	// Bedienung, kein Teil eines Objekts.
	MehrOptionen bool
	// Rand neuer Pfeile, Linien, Freihand-Striche, Texte und Nummern (ADR-0021 Nachtrag 31 Punkt 7): aus (Deckkraft 0)
	// mit der gemerkten Farbe, Breite 0 = automatisch.
	Rand document.Rand
}

// StandardStil ist die Voreinstellung (ADR-0021 Punkt 4, Strich seit Nachtrag 16).
func StandardStil() Stil {
	sch := document.StandardSchatten(1)
	sch.An = false // aus, mit der Voreinstellung als Werten (ADR-0021 Nachtrag 26)
	return Stil{Farbe: Beschriftungsfarben[0], Breite: 6, Eckradius: 0, Schriftgrad: 20, Radius: 14, Schatten: sch,
		Stempel: StandardStempel, Stempelgroesse: StandardStempelgroesse, Rand: StandardRand}
}

// StilFuer ist die Voreinstellung für ein Bild der Größe g (ADR-0021 Nachtrag 7): Strich, Schriftgrad und
// Nummernradius wachsen mit demselben ganzzahligen Faktor wie die Stauch-Kante (document.KantenFaktor: kurze Seite /
// 1080), damit Beschriftungen auf 4K- und HiDPI-Aufnahmen nicht dünn und klein wirken.
func StilFuer(g image.Point) Stil { return StilMitFaktor(document.KantenFaktor(g)) }

// StilMitFaktor ist die Voreinstellung mal dem ganzzahligen Faktor f (mindestens 1). NeueSitzung nimmt den Faktor des
// Dokuments (document.Dokument.KantenFaktor), der wie bei der Kante durch die aktuelle Ansicht gedeckelt ist: ein
// 4K-Original, auf 300×80 zugeschnitten, beginnt mit Faktor 1 (Sitzungs-QA B-6).
func StilMitFaktor(faktor int) Stil {
	st := StandardStil()
	f := float64(max(1, faktor))
	st.Breite *= f
	st.Schriftgrad *= f
	st.Radius *= f
	st.Stempelgroesse *= f
	st.Schatten.Laenge *= f
	st.Schatten.Weich *= f
	return st
}

// StrichStufen sind die Strichstärken der rechten Leiste in Pixeln des Originals (− und + gehen von Stufe zu Stufe).
var StrichStufen = []float64{1, 2, 3, 4, 6, 8, 12, 16, 24, 32}

func (st Stil) strich() document.Strich {
	return document.Strich{Farbe: st.Farbe, Breite: st.Breite, Art: st.Strichart}
}

// NeuerTextmarker ist ein gerader Textmarker von a nach b mit dem Strich st und der Kennung id: ein Pfeil ohne Köpfe,
// der multiplizierend gemischt wird (ADR-0048 Punkt 2).
func NeuerTextmarker(a, b document.Punkt, st document.Strich, id int) document.Pfeil {
	pf := document.GeraderPfeil(a, b, st)
	pf.Ende, pf.Anfang = document.KopfKeine, 0
	pf.Mischung = document.MischMultiplizieren
	pf.ID = id
	return pf
}

// Rasten45 liefert b so gedreht um a, dass die Richtung a→b ein Vielfaches von 45° ist; die Länge bleibt.
func Rasten45(a, b document.Punkt) document.Punkt {
	d := b.Minus(a)
	l := d.Laenge()
	if l == 0 {
		return b
	}
	w := math.Round(math.Atan2(d.Y, d.X)/(math.Pi/4)) * (math.Pi / 4)
	return a.Plus(document.Pt(l*math.Cos(w), l*math.Sin(w)))
}

// Quadrat liefert die Ecke gegenüber a eines Quadrats in Richtung b; die Seite ist die größere der beiden Strecken.
func Quadrat(a, b document.Punkt) document.Punkt {
	d := b.Minus(a)
	s := math.Max(math.Abs(d.X), math.Abs(d.Y))
	return a.Plus(document.Pt(math.Copysign(s, d.X), math.Copysign(s, d.Y)))
}

// Umgefaerbt liefert o mit dem Vordergrund c: Strich bei Pfeil und Kasten, Schrift beim Text, Kreis bei der Nummer
// (ADR-0021 Nachtrag 11; das Schild des Texts ist die Füllung, UmgefaerbtIn).
func Umgefaerbt(o document.Objekt, c color.NRGBA) document.Objekt {
	return UmgefaerbtIn(o, FeldVordergrund, c)
}

// --- Werkzeug und Farbe ---

// SetzeWerkzeug wechselt das Werkzeug. Eine Texteingabe wird vorher bestätigt; während eines Mauszugs geht es nicht.
func (s *Sitzung) SetzeWerkzeug(w Werkzeug) bool {
	if s.Zieht() || s.gesperrt() {
		return false
	}
	s.TextBestaetigen()
	s.pipette = false
	s.tb = textBereich{} // ein Werkzeugwechsel beendet den Bereichsmodus (ADR-0035)
	if w != s.Werkzeug {
		s.ber = bereichZustand{} // und verwirft einen Bereich (ADR-0063 Punkt 2)
	}
	switch {
	case ohneGriffe(w):
		s.waehleNur(0) // F-174: sonst zöge ein Zug nahe einem Griff den Griff statt den Rahmen
	case w != s.Werkzeug && w != WerkzeugAuswahl:
		// Ein anderes Werkzeug hebt jede Auswahl auf, die rechte Leiste zeigt dann das Werkzeug (ADR-0039 Nachtrag 3,
		// Andi 27.11.2026); zu Auswählen (V, Esc, Ebenenliste, Strg+A) bleibt sie.
		s.waehleNur(0)
	case w != s.Werkzeug:
		s.mf.mehr, s.mf.gen = nil, s.mf.gen+1 // ein Wechsel zu Auswählen hebt die weiteren gewählten auf, die Hauptauswahl bleibt (ADR-0039 Punkt 6)
	}
	if w != s.Werkzeug {
		s.effektFeld = FeldVordergrund // ebenso das Farbziel der Bildeffekte (ADR-0060 Nachtrag 8 Punkt 3, Kritik B-1)
	}
	if s.feld == FeldSchatten && w != s.Werkzeug {
		// Das Feld Schatten wählt man bewusst am Farbfeld der Leiste; mit einem anderen Werkzeug färbte die Farbwahl
		// sonst unerwartet den Schatten statt der Beschriftung (Sichtprobe #363).
		s.feld, s.hsvGemerkt = FeldVordergrund, false
	}
	vorher := s.zuschnittModus()
	s.Werkzeug = w
	s.wechsleStil(w)
	if s.zuschnittModus() != vorher {
		// Vollansicht an oder aus (ADR-0023 Nachtrag 5): anderes Bild; die Ansichtskoordinaten bleiben, neu eingepasst
		// wird nur, wenn der Nutzer nicht selbst gezoomt oder verschoben hat.
		s.bildAenderung++
		if s.eingepasst {
			s.Abb = s.einpassAbb()
		}
	}
	return true
}

// SetzeFarbe setzt die Farbe c im aktiven Feld (AktivesFeld) für folgende Objekte und färbt das Objekt um, auf das die
// Farbwahl wirkt (ein Rückgängig-Schritt); während der Texteingabe gehört das Umfärben zur Eingabe. Das Paar des
// Werkzeugs, das dieses Objekt zeichnet, übernimmt die Farbe. Liefert, ob sich das Dokument geändert hat.
func (s *Sitzung) SetzeFarbe(c color.NRGBA) bool {
	if s.Zieht() || s.gesperrt() { // während des Speicherns auch keine neue Farbe (F-280): Bearbeiten ruht ganz
		return false
	}
	if f, ok := s.effektFeldAktiv(); ok { // Rahmen oder Schlagschatten der Bildeffekte (ADR-0060 Nachtrag 7 Punkt 3)
		return s.setzeEffekte(mitEffektFarbe(s.D.Bildeffekte(), f, c))
	}
	s.feldAufgeben()
	f := s.AktivesFeld()
	if s.stilMehrere() { // alle gewählten mit diesem Feld (ADR-0039 Nachtrag 4)
		return s.setzeMehrere(func(o document.Objekt) (document.Objekt, bool) {
			return UmgefaerbtIn(o, f, c), traegtFeld(o, f)
		}, func(w Werkzeug) { s.merkePaarFarbe(w, f, c) })
	}
	s.merkePaarFarbe(s.zielWerkzeug(), f, c)
	o, ok := s.farbObjekt()
	if !ok {
		return false
	}
	neu := UmgefaerbtIn(o, f, c)
	if s.zug == zugText {
		_ = s.zugSetzeText(neu)
		return false
	}
	if document.Gleich(neu, o) {
		return false
	}
	vor := s.D.Stand()
	ok = s.ersetze(neu) == nil
	s.merkeAenderung(vor)
	return ok
}

// strichObjekt liefert das gewählte Objekt, wenn es einen Strich hat (Pfeil, Kasten).
func (s *Sitzung) strichObjekt() (document.Objekt, bool) {
	if s.stilMehrere() { // die Hauptauswahl oder das oberste gewählte mit Strich (ADR-0039 Nachtrag 4 Punkt 4)
		return s.traeger(EigBreite)
	}
	o, ok := s.D.Objekt(s.Auswahl)
	if !ok {
		return nil, false
	}
	switch o.(type) {
	case document.Pfeil, document.Kasten, document.Lupe, document.Freihand, document.Vieleck:
		return o, true
	}
	return nil, false
}

// Breite ist die Strichstärke, die die rechte Leiste zeigt: die des gewählten Pfeils oder Kastens, sonst die des
// Werkzeugs.
func (s *Sitzung) Breite() float64 {
	s.stileAngleichen()
	o, _ := s.strichObjekt()
	switch v := o.(type) {
	case document.Pfeil:
		return v.Strich.Breite
	case document.Kasten:
		return v.Strich.Breite
	case document.Lupe:
		return v.Strich.Breite
	case document.Freihand:
		return v.Strich.Breite
	case document.Vieleck:
		return v.Strich.Breite
	}
	return s.Stil.Breite
}

// SetzeBreite setzt die Strichstärke b (Pixel des Originals) für folgende Pfeile und Kästen und ändert ein gewähltes
// solches Objekt als einen Rückgängig-Schritt, wie SetzeFarbe (ADR-0021 Nachtrag 7). Liefert, ob sich das Dokument
// geändert hat; dieselbe Stärke ist kein Schritt.
func (s *Sitzung) SetzeBreite(b float64) bool {
	if s.Zieht() || s.gesperrt() || !(b > 0) || b > document.MaxGroesse {
		return false
	}
	if s.stilMehrere() {
		return s.setzeMehrere(func(o document.Objekt) (document.Objekt, bool) { return mitBreite(o, b), traegtStrich(o) },
			func(w Werkzeug) { s.aendereStil(w, func(st *Stil) { st.Breite = b }) })
	}
	s.aendereZielStil(func(st *Stil) { st.Breite = b })
	o, ok := s.strichObjekt()
	if !ok {
		return false
	}
	neu := mitBreite(o, b)
	if document.Gleich(neu, o) {
		return false
	}
	vor := s.D.Stand()
	ok = s.ersetze(neu) == nil
	s.merkeAenderung(vor)
	return ok
}

// BreiteStufe geht von der wirksamen Breite zur nächsten Stufe aus StrichStufen (dir > 0: dicker, sonst dünner); eine
// Breite zwischen zwei Stufen geht zur nächsten in der Richtung. Liefert die neue Breite und ob es eine gab.
func (s *Sitzung) BreiteStufe(dir int) (float64, bool) {
	jetzt := s.Breite()
	if dir > 0 {
		for _, b := range StrichStufen {
			if b > jetzt {
				return b, true
			}
		}
		return jetzt, false
	}
	for i := len(StrichStufen) - 1; i >= 0; i-- {
		if StrichStufen[i] < jetzt {
			return StrichStufen[i], true
		}
	}
	return jetzt, false
}

// mitBreite liefert Pfeil oder Kasten o mit der Strichstärke b; andere Objekte unverändert.
func mitBreite(o document.Objekt, b float64) document.Objekt {
	switch v := o.(type) {
	case document.Vieleck:
		v.Strich.Breite = b
		return v
	case document.Freihand:
		v.Strich.Breite = b
		return v
	case document.Pfeil:
		v.Strich.Breite = b
		return v
	case document.Kasten:
		v.Strich.Breite = b
		return v
	case document.Lupe:
		v.Strich.Breite = b
		return v
	}
	return o
}

// --- Anlegen ---

// beginneNeu startet mit einem Zeichenwerkzeug an q (Original). Pfeil und Kasten entstehen erst beim Ziehen über die
// Schwelle, Nummer und Text sofort.
func (s *Sitzung) beginneNeu(q document.Punkt) {
	s.neuArt, s.neuID, s.freiRoh = s.Werkzeug, 0, nil
	// Klick auf einen vorhandenen Text bearbeitet ihn auch bei vollem Dokument (kein neues Objekt nötig).
	if s.Werkzeug == WerkzeugText || s.Werkzeug == WerkzeugSprechblase {
		if id, ok := s.treffer(q); ok {
			if o, _ := s.D.Objekt(id); isText(o) {
				s.waehleNur(id)
				s.TextBearbeiten() // bei verborgener Schrift nur Auswahl und Meldung (F-740)
				return
			}
		}
	}
	if a := s.Voll(); a != AblehnungKeine {
		s.abgelehnt = a // sichtbare Meldung statt stillem Scheitern (F-154)
		return
	}
	switch s.Werkzeug {
	case WerkzeugPfeil, WerkzeugKasten, WerkzeugEllipse, WerkzeugSpotlight, WerkzeugLupe, WerkzeugSprechblase, WerkzeugTextmarker,
		WerkzeugFreihand, WerkzeugLinie:
		s.zug = zugNeu
	case WerkzeugSchwaerzen, WerkzeugVerpixeln, WerkzeugWeichzeichnen, WerkzeugZuschneiden, WerkzeugStauchen:
		s.zug, s.rahmen = zugNeu, false
	case WerkzeugVieleck: // ein Druck setzt beim Loslassen eine Ecke (ADR-0065 Punkt 3, vieleck.go)
		s.vieleckDruck(s.start)
	case WerkzeugStempel: // wie die Nummer: sofort da, Ziehen verschiebt (ADR-0052 Punkt 6)
		st := s.mitStilSchatten(neuerStempel(s.Stil, q)).(document.Stempel)
		id, err := s.D.BeginneNeuenZug(st)
		if err != nil {
			return
		}
		st.ID = id
		s.zug, s.neuID, s.startObj = zugNeu, id, st
	case WerkzeugNummer:
		n := document.Nummer{Mitte: q, Wert: s.D.NaechsteNummer(), Radius: s.Stil.Radius, Farbe: s.Stil.Farbe}
		n = s.mitStilSchatten(n).(document.Nummer)
		id, err := s.D.BeginneNeuenZug(n)
		if err != nil {
			return
		}
		n.ID = id
		s.zug, s.neuID, s.startObj = zugNeu, id, n
	case WerkzeugText:
		t := document.Text{Ort: q, Schriftgrad: s.Stil.Schriftgrad, Farbe: s.Stil.Farbe, Hintergrund: s.Stil.Fuellung}
		s.Stil.aufText(&t)
		id, err := s.D.BeginneNeuenZug(s.mitStilSchatten(t))
		if err != nil {
			return
		}
		s.zug, s.textID, s.textNeu, s.spitzeStandard = zugText, id, true, false
		s.textZieht = true // Ziehen bis zum Loslassen macht ein Textfeld daraus (ADR-0021 Nachtrag 30 Punkt 2)
		s.waehleNur(id)
	}
}

func isText(o document.Objekt) bool { _, ok := o.(document.Text); return ok }

// Ablehnung nennt den Grund, aus dem ein Zeichenwerkzeug nichts anlegt (F-154).
type Ablehnung int

const (
	AblehnungKeine   Ablehnung = iota
	AblehnungObjekte           // das Dokument hat document.MaxObjekte Objekte
	AblehnungNummer            // die nächste Nummer wäre größer als document.MaxNummer
	// AblehnungTextVerborgen: Der angeklickte Text liegt ganz in einem Stauch-Streifen, nur das Dreieck seiner Sprechblase
	// ist zu sehen; er wird nicht zum Bearbeiten geöffnet (F-740).
	AblehnungTextVerborgen
	// AblehnungSichtbar: Ausrichten oder Verteilen hätte ein Objekt aus dem sichtbaren Bild geschoben (ADR-0039 Punkt 3).
	AblehnungSichtbar
	// AblehnungFreihand: Für einen ganzen Freihand-Strich (MaxFreihandPunkte) ist unter document.MaxFreihandGesamt kein
	// Platz mehr (F-1051).
	AblehnungFreihand
)

// Voll meldet, warum das aktive Zeichenwerkzeug jetzt kein neues Objekt anlegen kann (AblehnungKeine, wenn es geht).
// Die Statusleiste verspricht damit keine Nummer, die nicht kommt.
func (s *Sitzung) Voll() Ablehnung {
	switch {
	case s.Werkzeug == WerkzeugAuswahl, rahmenWerkzeug(s.Werkzeug):
		return AblehnungKeine // Schwärzen, Zuschneiden und Stauchen legen kein Objekt an
	case len(s.D.Objekte()) >= document.MaxObjekte:
		return AblehnungObjekte
	case s.Werkzeug == WerkzeugNummer && s.D.NaechsteNummer() > document.MaxNummer:
		return AblehnungNummer
	case (s.Werkzeug == WerkzeugFreihand || s.Werkzeug == WerkzeugTextmarker && s.TextmarkerFrei()) &&
		s.D.FreihandPlatz() < document.MaxFreihandPunkte:
		return AblehnungFreihand
	case s.Werkzeug == WerkzeugVieleck && !s.VieleckLaeuft() && s.D.FreihandPlatz() < 3: // Gesamtgrenze mit Freihand (ADR-0065 Punkt 1)
		return AblehnungFreihand
	}
	return AblehnungKeine
}

// Abgelehnt liefert den Grund, aus dem der letzte Druck kein Objekt angelegt hat (AblehnungKeine sonst). Die
// Oberfläche zeigt dazu eine Meldung.
func (s *Sitzung) Abgelehnt() Ablehnung { return s.abgelehnt }

// zieheNeu setzt das neue Objekt auf den Fensterpunkt p. Der Endpunkt bleibt im sichtbaren Bild (F-150).
func (s *Sitzung) zieheNeu(p document.Punkt) {
	if s.neuArt == WerkzeugVieleck { // die Ecke des Drucks folgt dem Zeiger (ADR-0065 Punkt 3)
		s.vieleckZiehen(p)
		return
	}
	a := s.original(s.start)
	b := s.original(s.Abb.ZuFenster(s.klemmeAnsicht(s.Abb.ZuAnsicht(p))))
	var o document.Objekt
	s.linien = nil
	switch s.neuArt {
	case WerkzeugPfeil, WerkzeugLinie:
		if s.Umschalt {
			b = s.umschaltEnde(WerkzeugPfeil, p)
		} else {
			b, s.linien = s.rastePunkt(b, s.neuID) // Umschalt hat Vorrang: 45° und Quadrat bleiben genau
		}
		pf := document.GeraderPfeil(a, b, s.Stil.strich())
		pf.Ende, pf.Anfang = s.Stil.KopfEnde, s.Stil.KopfAnfang
		if s.neuArt == WerkzeugLinie { // die Linie ist ein Pfeil ohne Spitzen (ADR-0031 Nachtrag 19 Punkt 4)
			pf = pf.MitKoepfen(document.KopfKeine, document.KopfKeine)
		}
		pf.ID = s.neuID
		o = pf
	case WerkzeugFreihand: // ADR-0049 Punkte 3 und 4
		o = s.zieheFrei(a, b, p, false)
	case WerkzeugTextmarker: // ein Pfeil ohne Köpfe, multiplizierend (ADR-0048 Punkte 2 und 4)
		if s.Stil.Freihand { // freier Textmarker (ADR-0049 Punkt 5)
			o = s.zieheFrei(a, b, p, true)
			break
		}
		if s.Umschalt {
			b = s.umschaltEnde(WerkzeugTextmarker, p)
		} else {
			b, s.linien = s.rastePunkt(b, s.neuID)
		}
		o = NeuerTextmarker(a, b, s.Stil.strich(), s.neuID)
	case WerkzeugKasten, WerkzeugEllipse, WerkzeugSpotlight:
		if s.Umschalt { // Quadrat bzw. Kreis (ADR-0047 Punkt 4, ADR-0053 Punkt 7)
			b = s.umschaltEnde(WerkzeugKasten, p)
		} else {
			b, s.linien = s.rastePunkt(b, s.neuID)
		}
		k := document.Kasten{ID: s.neuID, Bereich: document.R(a, b), Strich: s.Stil.strich(), Fuellung: s.Stil.Fuellung,
			Eckradius: s.Stil.Eckradius}
		if s.Werkzeug == WerkzeugEllipse {
			k.Form = document.FormEllipse
		}
		if s.Werkzeug == WerkzeugSpotlight { // Füllung außen, Form aus der Leiste (ADR-0053 Punkte 1 und 7)
			k.Aussen = true
			k = document.MitSpotlightForm(k, s.Stil.Lupenform)
		}
		o = k
	case WerkzeugLupe: // Aufziehen wählt die Quelle wie einen Kasten, das Ziel liegt daneben (ADR-0033 Punkt 8)
		if !s.Umschalt {
			b, s.linien = s.rastePunkt(b, s.neuID)
		} else {
			b = s.umschaltEnde(WerkzeugKasten, p) // Quadrat, ohne Einrasten
		}
		l := s.neueLupe(document.R(a, b))
		l.ID = s.neuID
		o = l
	case WerkzeugSprechblase: // Druckpunkt = Spitze, Zeigerort = Ort des Texts (ADR-0021 Nachtrag 13 Punkt 5)
		b2, l1 := s.rastePunkt(a, s.neuID)
		t := s.neueBlase(b2, b)
		g := t.Grenzen()
		d, l2 := s.rasteRechteck(g, document.Punkt{}, s.neuID)
		t.Ort = t.Ort.Plus(d)
		s.linien = append(l1, l2...)
		t.ID = s.neuID
		o = t
	case WerkzeugNummer, WerkzeugStempel:
		d, linien := s.rasteRechteck(s.startObj.Grenzen(), b.Minus(a), s.neuID)
		s.linien = linien
		o = Verschiebe(s.startObj, d)
	case WerkzeugSchwaerzen, WerkzeugVerpixeln, WerkzeugWeichzeichnen, WerkzeugZuschneiden, WerkzeugStauchen:
		s.rahmen = true
		s.rahmenA = s.klemmeAnsicht(s.Abb.ZuAnsicht(s.start))
		s.rahmenB = s.klemmeAnsicht(s.Abb.ZuAnsicht(p))
		return
	default:
		return
	}
	o = s.mitStilSchatten(o) // ADR-0021 Nachtrag 26
	if s.neuID == 0 {
		id, err := s.D.BeginneNeuenZug(o)
		if err == nil {
			s.neuID = id
		}
		return
	}
	_ = s.D.ZugSetze(o)
}

// TextmarkerFrei meldet, ob das Werkzeug Textmarker einen freien Strich zieht (ADR-0049 Punkt 5).
func (s *Sitzung) TextmarkerFrei() bool { return s.stilVon(WerkzeugTextmarker).Freihand }

// SchalteTextmarkerFrei schaltet zwischen freiem und geradem Textmarker. Es gilt für folgende Textmarker (Stil des
// Werkzeugs), nicht für vorhandene; während eines Zugs geschieht nichts.
func (s *Sitzung) SchalteTextmarkerFrei() bool {
	if s.Zieht() || s.gesperrt() {
		return false
	}
	s.aendereStil(WerkzeugTextmarker, func(st *Stil) { st.Freihand = !st.Freihand })
	return true
}

// Aufnehmen eines freien Strichs (ADR-0049 Punkt 3), Maße in Fensterpixeln.
const (
	freiAbstand  = 2   // ein neuer Punkt erst ab diesem Abstand zum letzten
	freiToleranz = 0.5 // Vereinfachen beim Loslassen
)

// zieheFrei liefert den Freihand-Strich des laufenden Zugs: a ist der Anfang, b der Zeigerpunkt (Original, im Bild
// gehalten), p der Fensterpunkt. Mit Umschalt eine gerade Strecke von a nach b, beim Textmarker (mult) waagerecht.
func (s *Sitzung) zieheFrei(a, b, p document.Punkt, mult bool) document.Objekt {
	if len(s.freiRoh) == 0 {
		s.freiRoh = []document.Punkt{a}
	}
	pts := s.freiRoh
	switch {
	case s.Umschalt && mult:
		pts = []document.Punkt{a, s.umschaltEnde(WerkzeugTextmarker, p)}
	case s.Umschalt:
		pts = []document.Punkt{a, b}
	default:
		if b.Minus(s.freiRoh[len(s.freiRoh)-1]).Laenge()*s.Abb.Zoom >= freiAbstand {
			if len(s.freiRoh) >= document.MaxFreihandPunkte {
				s.freiRoh = rohVerdichtet(s.freiRoh, freiToleranz/4/s.Abb.Zoom)
			}
			s.freiRoh = append(s.freiRoh, b)
		}
		pts = s.freiRoh
		if letzter := pts[len(pts)-1]; b != letzter { // der Zeiger selbst gehört immer dazu, auch näher als freiAbstand
			pts = append(slices.Clip(pts), b)
		} else if len(pts) == 1 {
			pts = []document.Punkt{a, a}
		}
	}
	f := document.NeuerFreihand(pts, s.Stil.strich())
	f.ID = s.neuID
	if mult {
		f.Mischung = document.MischMultiplizieren
	}
	return f
}

// rohVerdichtet bringt die rohen Punkte eines sehr langen Zugs auf höchstens MaxFreihandPunkte/2: vereinfachen mit der
// Toleranz tol (Original), die sich verdoppelt, bis es reicht. Die Form bleibt überall gleich gut erhalten; gleichmäßiges
// Ausdünnen nahm dem Anfang bei jeder Runde wieder die Hälfte (F-1037). Weil jede Runde mindestens halbiert, bleibt der
// Aufwand je Ereignis im Mittel klein.
func rohVerdichtet(roh []document.Punkt, tol float64) []document.Punkt {
	for {
		v := document.Vereinfacht(roh, tol)
		if len(v) <= document.MaxFreihandPunkte/2 {
			return v
		}
		tol *= 2
	}
}

// umschaltEnde liefert den Endpunkt (Original) eines Pfeils oder Kastens mit gedrückter Umschalttaste. Gerastet wird in
// der Ansicht (nach Zuschnitt und Stauchen), nicht im Original: Der Endpunkt liegt so nie in einem herausgeschnittenen
// Streifen (F-157, ADR-0021 Nachtrag 1). Am Bildrand wird nicht je Achse geklemmt, sondern entlang der Richtung
// gekürzt (F-156): Der Pfeil bleibt auf 45°, der Kasten ein Quadrat mit der Seite, die der Platz zulässt.
func (s *Sitzung) umschaltEnde(art Werkzeug, p document.Punkt) document.Punkt {
	g := s.D.Groesse()
	w, h := float64(g.X), float64(g.Y)
	a := s.klemmeAnsicht(s.Abb.ZuAnsicht(s.start))
	b := s.klemmeAnsicht(s.Abb.ZuAnsicht(p))
	var e document.Punkt
	if art == WerkzeugTextmarker { // waagerecht: das Ende auf der Höhe des Anfangs (ADR-0048 Punkt 4)
		return s.D.ZuOriginal(document.Pt(b.X, a.Y))
	}
	if art == WerkzeugPfeil {
		e = Rasten45(a, b)
		d := e.Minus(a)
		t := math.Min(1, math.Min(platzAchse(d.X, a.X, w), platzAchse(d.Y, a.Y, h)))
		e = a.Plus(d.Mal(t))
	} else {
		e = Quadrat(a, b)
		d := e.Minus(a)
		if d.X == 0 || d.Y == 0 {
			return s.D.ZuOriginal(a)
		}
		seite := math.Min(math.Abs(d.X), math.Abs(d.Y))
		seite = math.Min(seite, math.Min(platzAchse(d.X, a.X, w)*math.Abs(d.X), platzAchse(d.Y, a.Y, h)*math.Abs(d.Y)))
		e = a.Plus(document.Pt(math.Copysign(seite, d.X), math.Copysign(seite, d.Y)))
	}
	return s.D.ZuOriginal(s.klemmeAnsicht(e))
}

// platzAchse liefert, wie oft die Schrittweite d von a aus bis zum Rand [0, max] passt (+Inf bei d = 0).
func platzAchse(d, a, max float64) float64 {
	switch {
	case d > 0:
		return (max - a) / d
	case d < 0:
		return a / -d
	}
	return math.Inf(1)
}

// beendeNeu übernimmt das neue Objekt als einen Schritt in den Verlauf und wählt es aus — Pfeil und Kasten nur, wenn
// sie die Mindestgröße erreichen.
func (s *Sitzung) beendeNeu() {
	switch {
	case schwaerzt(s.neuArt):
		s.schwaerzeRahmen()
		return
	case s.neuArt == WerkzeugZuschneiden:
		s.zuschneideRahmen()
		return
	case s.neuArt == WerkzeugStauchen:
		s.staucheRahmen()
		return
	}
	if s.neuArt == WerkzeugSprechblase {
		s.beendeBlase()
		return
	}
	if s.neuArt == WerkzeugVieleck {
		s.vieleckLoslassen()
		return
	}
	if s.neuID == 0 {
		return // Klick ohne Ziehen: kein Pfeil, kein Kasten
	}
	o, _ := s.D.Objekt(s.neuID)
	min := MinObjekt / s.Abb.Zoom
	gross := true
	switch v := o.(type) {
	case document.Pfeil:
		gross = v.B.Minus(v.A).Laenge() >= min
	case document.Kasten:
		gross = v.Bereich.Breite() >= min && v.Bereich.Hoehe() >= min
	case document.Lupe:
		gross = v.Quelle.Breite() >= min && v.Quelle.Hoehe() >= min
	case document.Freihand: // erst prüfen, dann glätten (ADR-0049 Punkt 3)
		gross = v.Laenge() >= min
		if gross {
			if pts := document.FreihandAusZug(v.Punkte(), freiToleranz/s.Abb.Zoom); len(pts) >= 2 {
				_ = s.D.ZugSetze(v.MitPunkten(pts))
			}
		}
	}
	if !gross {
		_ = s.D.BrecheZugAb()
		return
	}
	if s.D.BeendeZug() == nil {
		s.waehleNur(s.neuID)
	}
}

// --- Schwärzen (ADR-0022) ---

// Rahmen liefert den gerade gezogenen Rahmen (Schwärzen, Verpixeln, Zuschneiden) in Fensterpunkten, beim Stauchen das
// Band über die ganze Breite bzw. Höhe des Bilds (ok = false, wenn keiner gezogen wird).
func (s *Sitzung) Rahmen() (a, b document.Punkt, ok bool) {
	ra, rb, art := s.rahmenA, s.rahmenB, s.neuArt
	if (s.zug != zugNeu && s.zug != zugZuschnitt) || !s.rahmen {
		o, offen := s.offenGilt() // ein offener Rahmen bleibt sichtbar (ADR-0023 Nachtrag 23)
		if !offen {
			return document.Punkt{}, document.Punkt{}, false
		}
		ra, rb, art = o.a, o.b, o.art
	}
	if art == WerkzeugStauchen {
		ra, rb = s.bandRahmen(ra, rb)
	}
	return s.Abb.ZuFenster(ra), s.Abb.ZuFenster(rb), true
}

// schwaerzeRahmen überschreibt beim Loslassen die Pixel im Rahmen. Der Rahmen gilt in der Ansicht und wird nach außen
// auf ganze Ansichtspixel gerundet und ins Original umgerechnet; ein verborgener Stauch-Streifen mitten darin wird
// mitgeschwärzt, einer hinter seinem Rand nicht (F-223). Unter der Mindestgröße passiert nichts.
func (s *Sitzung) schwaerzeRahmen() {
	if !s.rahmen {
		return
	}
	s.rahmen = false
	r := document.R(s.rahmenA, s.rahmenB)
	grenze := MinObjekt / s.Abb.Zoom
	if r.Breite() < grenze || r.Hoehe() < grenze {
		s.rahmenZuKlein = r.Breite() > 0 || r.Hoehe() > 0 // ein bloßer Klick meldet nichts; nicht still ignorieren: bei Zoom 0,1 sind das 60 Originalpixel (F-227)
		return
	}
	// Nach außen auf ganze Ansichtspixel, auf die Ansicht begrenzt (ADR-0023 Punkt 8), dann je Achse wie beim
	// Zuschneiden ins Original: vom ersten bis hinter das letzte Pixel. So endet der Rahmen an einer Naht oder an der
	// Kante der Ansicht vor dem verborgenen Streifen dahinter (F-223); ein Streifen mitten im Rahmen wird mitgeschwärzt.
	px, sw, ersatz, ok := SchwaerzBereich(s.D, r, schwaerzArt(s.neuArt))
	if !ok {
		return
	}
	if ersatz {
		s.ersatzArt = schwaerzArt(s.neuArt)
	}
	if s.D.Schwaerzen(px, sw) == nil {
		s.bildAenderung++
	}
}

// SchwaerzBereich rechnet einen Rahmen r der Ansicht in den Bereich des Originals und die Art der Schwärzung um, wie
// sie Editor und Kommandozeile (ADR-0030 Nachtrag 10) gleich anwenden: nach außen auf ganze Ansichtspixel, auf die
// Ansicht begrenzt (ADR-0023 Punkt 8), dann je Achse wie beim Zuschneiden ins Original — vom ersten bis hinter das
// letzte Pixel. So endet der Rahmen an einer Naht oder an der Kante der Ansicht vor dem verborgenen Streifen dahinter
// (F-223); ein Streifen mitten im Rahmen wird mitgeschwärzt. art wählt Schwärzen, Mosaik oder Weichzeichnen; ist der
// Bereich für Mosaik oder Weichzeichnen zu schmal, wird geschwärzt und ersatz gemeldet (ADR-0022 Punkt 2, ADR-0058
// Punkt 4). ok ist false, wenn nichts von r im Bild liegt (auch: ganz im Rand, ADR-0059).
func SchwaerzBereich(d *document.Dokument, r document.Rechteck, art SchwaerzArt) (px image.Rectangle,
	sw document.Schwaerzung, ersatz, ok bool) {
	g := d.Groesse()
	k := func(v float64, m int) int { return max(0, min(m, int(v))) }
	ganz := image.Rect(k(math.Floor(r.Min.X), g.X), k(math.Floor(r.Min.Y), g.Y), k(math.Ceil(r.Max.X), g.X),
		k(math.Ceil(r.Max.Y), g.Y))
	// Mindestgröße und Stärke messen am Bildanteil der Ansicht: Im Rand gibt es nichts zu verbergen, und ein Rahmen über
	// die Bildkante wäre sonst im Dokument still abgelehnt worden (ADR-0059 Punkt 5, F-1217). Den Bereich im Original
	// rechnet der ganze Rahmen, aufs Original begrenzt: Beginnt er im Rand vor einer Naht an der Bildkante, gehört der
	// verborgene Streifen dahinter dazu und wird mitgeschwärzt (F-223, ADR-0059 Nachtrag 2, F-1225).
	a := ganz.Intersect(d.BildInAnsicht())
	if a.Empty() {
		return image.Rectangle{}, sw, false, false
	}
	x0, x1 := originalBereich(d, ganz.Min.X, ganz.Max.X, false)
	y0, y1 := originalBereich(d, ganz.Min.Y, ganz.Max.Y, true)
	px = image.Rect(x0, y0, x1, y1).Intersect(image.Rectangle{Max: d.OriginalGroesse()})
	sw = document.Schwaerzung{Farbe: Schwaerzfarbe}
	// Mindestgröße am Sichtbaren (F-1210, F-1215): über einem verborgenen Streifen ist der Bereich im Original breiter
	// als das, was man sieht.
	kurz := min(a.Dx(), a.Dy())
	switch art {
	case SchwaerzWeich:
		if kurz >= document.MinBlock {
			sw = document.Schwaerzung{Weich: WeichSigma(d, a.Size())}
		} else {
			ersatz = true // zu schmal zum Weichzeichnen: schwärzen (ADR-0058 Punkt 4)
		}
	case SchwaerzMosaik:
		switch {
		case kurz >= VerpixelnBlock:
			sw = document.Schwaerzung{Block: VerpixelnBlock, Mosaik: VerpixelnMosaik}
		case kurz >= document.MinBlock:
			sw = document.Schwaerzung{Block: document.MinBlock, Mosaik: VerpixelnMosaik}
		default:
			ersatz = true // zu schmal zum Verpixeln: schwärzen (ADR-0022 Punkt 2)
		}
	}
	return px, sw, ersatz, true
}

// NimmErsetzt meldet einmal, dass der letzte Rahmen zu schmal zum Verpixeln bzw. Weichzeichnen war und geschwärzt
// wurde, mit der Art, die gewollt war (die Art des Zugs, nicht das Werkzeug beim Abholen, F-1204); danach ist die
// Marke gelöscht (sonst zeigte jedes weitere Loslassen die Meldung erneut, F-170).
func (s *Sitzung) NimmErsetzt() (SchwaerzArt, bool) {
	a := s.ersatzArt
	s.ersatzArt = SchwaerzSchwarz
	return a, a != SchwaerzSchwarz
}

// NimmRahmenZuKlein meldet einmal, dass der letzte Schwärzungs- oder Verpixelungsrahmen unter der Mindestgröße lag und
// nichts getan hat; danach ist die Marke gelöscht (F-227).
func (s *Sitzung) NimmRahmenZuKlein() bool {
	e := s.rahmenZuKlein
	s.rahmenZuKlein = false
	return e
}

// BildAenderung zählt die Änderungen am Ansichtsbild (Schwärzen, Zuschneiden, Stauchen, ADR-0023); die Oberfläche
// baut ihr Bild neu, wenn sich der Wert ändert.
func (s *Sitzung) BildAenderung() uint64 { return s.bildAenderung }

// --- Texteingabe ---

// KopierenErlaubt meldet, ob Strg+C das Bild in die Zwischenablage legen darf: nicht während einer Texteingabe, dort
// bleibt die Taste dem Text vorbehalten (Karte #39).
func (s *Sitzung) KopierenErlaubt() bool { return !s.TextLaeuft() }

// TextLaeuft meldet eine laufende Texteingabe.
func (s *Sitzung) TextLaeuft() bool { return s.zug == zugText }

// TextObjekt liefert den Text, der gerade eingegeben wird (für die Einfügemarke).
func (s *Sitzung) TextObjekt() (document.Text, bool) {
	if s.zug != zugText {
		return document.Text{}, false
	}
	o, ok := s.D.Objekt(s.textID)
	t, ist := o.(document.Text)
	return t, ok && ist
}

// TextBearbeiten beginnt die Eingabe am ausgewählten Text (Doppelklick, Enter).
func (s *Sitzung) TextBearbeiten() bool {
	if s.zug != keinZug || s.gesperrt() {
		return false
	}
	o, ok := s.D.Objekt(s.Auswahl)
	if !ok || !isText(o) || !o.Ebenenwerte().Bearbeitbar() {
		return false
	}
	// Liegen Schrift und Schild ganz in einem Stauch-Streifen (nur das Dreieck einer Sprechblase ist zu sehen), beginnt
	// keine Eingabe: Man tippte blind, und der Text erschiene erst, wenn das Schild aus dem Streifen wächst (F-740,
	// ADR-0023 Nachtrag 13). Die Auswahl bleibt, die Statusleiste sagt warum (Abgelehnt).
	if s.textVerborgen(o) {
		s.abgelehnt = AblehnungTextVerborgen
		return false
	}
	if s.D.BeginneZug(s.Auswahl) != nil {
		return false
	}
	s.zug, s.textID, s.textNeu, s.spitzeStandard, s.textVor = zugText, s.Auswahl, false, false, o
	s.textZieht = false // nur der eben gesetzte Text wird beim Halten zum Feld (F-1300)
	return true
}

// textVerborgen meldet, ob von Text o weder Glyphen noch Schild in der Ansicht liegen (document.TextSichtbar).
func (s *Sitzung) textVerborgen(o document.Objekt) bool {
	t, ok := o.(document.Text)
	if !ok {
		return false
	}
	schrift, _ := s.D.TextSichtbar(t)
	return !schrift
}

// Tippe hängt Text an (Steuerzeichen fallen weg, Zeilen beginnt TextZeilenumbruch). Über der Höchstlänge bleibt der
// Text unverändert.
func (s *Sitzung) Tippe(text string) bool {
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, text)
	return s.aendereText(func(alt string) string { return alt + text })
}

// TextZeilenumbruch beginnt eine neue Zeile (Umschalt+Enter).
func (s *Sitzung) TextZeilenumbruch() bool {
	return s.aendereText(func(alt string) string { return alt + "\n" })
}

// TextZurueck löscht das letzte Zeichen (Rücktaste).
func (s *Sitzung) TextZurueck() bool {
	return s.aendereText(func(alt string) string {
		_, n := utf8.DecodeLastRuneInString(alt)
		return alt[:len(alt)-n]
	})
}

func (s *Sitzung) aendereText(f func(string) string) bool {
	t, ok := s.TextObjekt()
	if !ok || s.gesperrt() {
		return false
	}
	neu := f(t.Inhalt)
	if neu == t.Inhalt {
		return false
	}
	t.Inhalt = neu
	return s.zugSetzeText(t) == nil
}

// TextBestaetigen beendet die Eingabe (Enter, Klick daneben, Werkzeugwechsel, Speichern, Schließen). Ein leerer Text
// (auch nur Leerraum) wird nicht angelegt; ein vorhandener, leer bestätigter Text wird entfernt — je ein Schritt.
//
// Ein offener Rahmen des Zuschneidens oder Stauchens wird dabei übernommen (ADR-0023 Nachtrag 23): Alles, was eine
// Eingabe beendet, beendet auch ihn; nur Esc verwirft ihn.
func (s *Sitzung) TextBestaetigen() bool {
	v := s.VieleckUebernehmen() // ebenso eine Form im Aufbau des Werkzeugs Vieleck (ADR-0065 Punkt 3)
	r := s.RahmenUebernehmen()
	return s.textBestaetigen() || r || v
}

// textBestaetigen ist TextBestaetigen ohne den offenen Rahmen (ein Druck auf die Leinwand zieht ihn nach).
func (s *Sitzung) textBestaetigen() bool {
	t, ok := s.TextObjekt()
	if !ok || s.gesperrt() {
		return false
	}
	s.zug = keinZug
	vor := s.D.Stand()
	defer s.merkeAenderung(vor)
	if strings.TrimSpace(t.Inhalt) != "" {
		if s.textNeu && s.spitzeStandard && t.Spitze != nil && !t.SpitzeGezeichnet() {
			// Die Standard-Spitze galt dem leeren Text; der Körper (vor allem die Wolke der Gedankenblase) ist mit dem
			// Inhalt über sie gewachsen: für den fertigen Text neu rechnen (ADR-0051 Nachtrag 3 Punkt 7).
			sp := s.StandardSpitze(t)
			t.Spitze = &sp
			_ = s.D.ZugSetze(t)
		}
		s.spitzeStandard = false
		if !s.textNeu && s.textVor != nil {
			// Netz: Alle Setter der Eingabe halten die Ecke über zugSetzeText schon beim Ändern (Teil c); ein künftiger
			// Setter, der daran vorbeigeht, landet hier trotzdem an der Ecke von vor der Eingabe (F-1385, F-1398).
			if n := document.MitFesterEcke(s.textVor, t); !document.Gleich(n, t) {
				_ = s.D.ZugSetze(n)
			}
		}
		if s.D.BeendeZug() == nil {
			s.waehleHaupt(s.textID) // Text der Hauptauswahl: die weiteren bleiben gewählt
		}
		return true
	}
	_ = s.D.BrecheZugAb()
	if !s.textNeu {
		_ = s.D.Entfernen(s.textID)
	}
	s.waehleNur(0)
	return true
}

// TextAbbrechen verwirft die Eingabe (Esc): Ein neuer Text verschwindet, ein vorhandener bleibt wie vorher.
func (s *Sitzung) TextAbbrechen() bool {
	if s.zug != zugText || s.gesperrt() {
		return false
	}
	s.zug = keinZug
	_ = s.D.BrecheZugAb()
	if s.textNeu {
		s.waehleNur(0)
	}
	return true
}

// --- Tasten mit Stufen ---

// Esc wirkt in Stufen (ADR-0021 Punkt 2): Texteingabe verwerfen, laufendes Ziehen abbrechen, Auswahl aufheben, zurück
// zum Werkzeug Auswählen. Während des Speicherns wirkt Esc nicht (F-280).
func (s *Sitzung) Esc() {
	if s.gesperrt() {
		return
	}
	switch {
	case s.farbZug: // laufendes Ziehen im Farbwähler abbrechen (ADR-0021 Punkt 2, Sitzungs-QA A-4)
		s.BrecheFarbZugAb()
	case s.breiteZug: // ebenso am Regler der Strichstärke (Karte #352)
		s.BrecheBreiteZugAb()
	case s.tb.an: // Bereichsmodus „Text aus dem Bild kopieren“ abbrechen, auch mitten im Zug (ADR-0035)
		s.BeendeTextBereich()
	case s.pipette:
		s.pipette = false
	case s.zug == zugText:
		s.TextAbbrechen()
	case s.zug != keinZug:
		s.Abbrechen()
	case s.VieleckLaeuft(): // Form im Aufbau verwerfen, das Werkzeug bleibt (ADR-0065 Punkt 3)
		s.VieleckVerwerfen()
	case s.RahmenOffen(): // offenen Rahmen des Zuschneidens oder Stauchens verwerfen (ADR-0023 Nachtrag 23)
		s.RahmenVerwerfen()
	case s.ber.steht: // Bereich verwerfen, das Werkzeug bleibt (ADR-0063 Punkt 2)
		s.BereichVerwerfen()
	case s.Auswahl != 0:
		s.waehleNur(0) // die weiteren enden mit (F-895)
	default:
		s.SetzeWerkzeug(WerkzeugAuswahl) // über den gemeinsamen Weg: Vollansicht aus, Bild neu, Einpassen (KA-1)
	}
}

// Enter bestätigt die Texteingabe (mit umschalt: neue Zeile) oder beginnt sie am ausgewählten Text.
func (s *Sitzung) Enter(umschalt bool) bool {
	if s.gesperrt() {
		return false
	}
	if s.tb.an { // Bereichsmodus: Enter nimmt das ganze sichtbare Bild (ADR-0035 Punkt 5)
		return s.TextBereichGanz()
	}
	if s.zug == keinZug && s.VieleckLaeuft() { // Enter schließt die Form im Aufbau (ADR-0065 Punkt 3)
		return s.VieleckSchliessen()
	}
	if s.zug == keinZug && s.RahmenUebernehmen() { // ADR-0023 Nachtrag 23
		return true
	}
	if s.zug == zugText {
		if umschalt {
			return s.TextZeilenumbruch()
		}
		return s.TextBestaetigen()
	}
	return s.TextBearbeiten()
}

// Doppelklick am Fensterpunkt p: Mit dem Werkzeug Auswählen bearbeitet er den getroffenen Text; mit Zuschneiden hebt er
// den Zuschnitt auf, mit Stauchen entfernt er die Naht unter dem Zeiger (ADR-0023). Sonst und daneben wirkt er wie
// ein Druck der linken Taste (der erste Klick hat dann schon gewirkt, ADR-0021).
func (s *Sitzung) Doppelklick(p document.Punkt) {
	if s.gesperrt() {
		return
	}
	if s.leertaste && s.zug != zugText {
		s.druecken(p, TastePrimaer, true) // Leertaste gehalten: verschiebt die Ansicht wie jeder Druck (F-906)
		return
	}
	if s.textBereichDruck(p, TastePrimaer) { // im Bereichsmodus beginnt auch der zweite Druck nur einen Zug
		return
	}
	if s.Werkzeug == WerkzeugVieleck && s.zug == keinZug && s.VieleckLaeuft() {
		// Doppelklick schließt die Form; seine Ecke hat der erste Klick schon gesetzt, sie zählt einmal (ADR-0065 Punkt 3).
		s.abgelehnt = AblehnungKeine
		s.VieleckSchliessen()
		return
	}
	s.abgelehnt, s.ersatzArt, s.rahmenZuKlein, s.ansichtMeldung = AblehnungKeine, SchwaerzSchwarz, false, AnsichtKeine
	if s.zug == keinZug && s.RahmenUebernehmen() { // Doppelklick übernimmt den offenen Rahmen (ADR-0023 Nachtrag 23)
		return
	}
	s.TextBestaetigen()
	switch {
	case s.Werkzeug == WerkzeugZuschneiden && s.HebeZuschnittAuf():
		return
	case s.Werkzeug == WerkzeugStauchen && s.EntferneNaht(p):
		return
	}
	if s.Werkzeug == WerkzeugAuswahl && s.zug == keinZug && !s.D.ZugLaeuft() {
		if id, ok := s.treffer(s.original(p)); ok {
			if o, _ := s.D.Objekt(id); isText(o) {
				s.waehleNur(id)
				s.TextBearbeiten()
				return
			}
		}
	}
	s.druecken(p, TastePrimaer, false) // hier nie Verschieben: aus der Texteingabe heraus ist die Leertaste Text (F-914)
}

// zieheTextfeld macht den eben gesetzten Text zum Textfeld (ADR-0021 Nachtrag 30 Punkt 2), solange die Taste vom
// Setzen gehalten wird: Ort ist die linke obere Ecke des gezogenen Rahmens, die feste Breite seine Breite (mindestens
// ein Schriftgrad); die gezogene Höhe zählt nicht. Unter MinObjekt Fensterpixeln Breite bleibt er freier Text an der
// Druckstelle.
func (s *Sitzung) zieheTextfeld(p document.Punkt) {
	o, ok := s.D.Objekt(s.textID)
	t, ist := o.(document.Text)
	if !ok || !ist || (!s.bewegt && p.Minus(s.start).Laenge() < Ziehschwelle) {
		return
	}
	s.bewegt = true
	a, b := s.klemmeAnsicht(s.Abb.ZuAnsicht(s.start)), s.klemmeAnsicht(s.Abb.ZuAnsicht(p))
	t.Ort, t.BreiteGrenze = s.original(s.start), 0
	if math.Abs(s.Abb.ZuFenster(b).X-s.Abb.ZuFenster(a).X) >= MinObjekt {
		lo := s.D.ZuOriginal(document.Pt(math.Min(a.X, b.X), math.Min(a.Y, b.Y)))
		ro := s.D.ZuOriginal(document.Pt(math.Max(a.X, b.X), math.Min(a.Y, b.Y)))
		t.Ort, t.BreiteGrenze = lo, max(ro.X-lo.X, t.Schriftgrad)
	}
	_ = s.D.ZugSetze(t)
}
