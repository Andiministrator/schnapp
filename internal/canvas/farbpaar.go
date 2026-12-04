// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

// Zwei Farben je Beschriftung (ADR-0021 Nachtrag 11): Vordergrund (Linie von Pfeil und Kasten, Schrift des Texts,
// Kreis der Nummer) und Füllung (Fläche des Kastens, Schild des Texts). Jedes Zeichenwerkzeug mit Farbe merkt sich
// sein eigenes Paar als Teil seines Stils (ADR-0041, werkzeugstil.go); das Paar des zuletzt gewählten solchen
// Werkzeugs steht in Stil.Farbe und Stil.Fuellung. Farbwähler, Farbfelder, Hex, Deckkraft und Pipette wirken auf das aktive Feld.

import (
	"image/color"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Farbfeld ist eine der beiden Farben einer Beschriftung.
type Farbfeld int

const (
	FeldVordergrund  Farbfeld = iota // Linie, Schrift, Kreis der Nummer
	FeldFuellung                     // Fläche des Kastens, Schild des Texts; Deckkraft 0 ist „keine“
	FeldSchatten                     // Schatten der Ebene (ADR-0021 Nachtrag 26 Punkt 7), nur wenn er an ist
	FeldRahmen                       // Rahmen der Bildeffekte (ADR-0060 Nachtrag 7 Punkt 3), kein Feld eines Objekts
	FeldBildschatten                 // Schlagschatten der Bildeffekte, ebenso
	FeldRand                         // Rand von Pfeil, Freihand, Text und Nummer (ADR-0021 Nachtrag 31); Deckkraft 0 ist aus
)

// istEffektFeld meldet, ob f ein Farbziel der Bildeffekte ist (kein Feld eines Objekts oder Werkzeugs).
func istEffektFeld(f Farbfeld) bool { return f == FeldRahmen || f == FeldBildschatten }

type farbpaar struct{ vorn, fuellung color.NRGBA }

// standardPaar ist die Voreinstellung je Werkzeug: Rot, beim Text weiße Schrift auf rotem Schild (ein neuer Text
// sieht aus wie vor Nachtrag 11), der Kasten ohne Füllung.
func standardPaar(w Werkzeug) farbpaar {
	w = paarSchluessel(w)
	rot := Beschriftungsfarben[0]
	if w == WerkzeugText {
		return farbpaar{vorn: Weiss, fuellung: rot}
	}
	if w == WerkzeugTextmarker {
		return farbpaar{vorn: TextmarkerGelb}
	}
	if w == WerkzeugSpotlight { // ohne Rand, Schwarz mit 50 % Deckkraft außen (ADR-0053 Punkt 2)
		return farbpaar{fuellung: SpotlightDunkel}
	}
	if w == WerkzeugStempel { // Standardfarben des Standardzeichens (ADR-0052 Punkt 7)
		return stempelFarben[StandardStempel]
	}
	return farbpaar{vorn: rot}
}

// StandardPaar ist die Voreinstellung von Vordergrund und Füllung des Werkzeugs w, wie ein neuer Editor sie beginnt
// (für die Kommandozeile, ADR-0030 Nachtrag 10).
func StandardPaar(w Werkzeug) (vorn, fuellung color.NRGBA) {
	p := standardPaar(w)
	return p.vorn, p.fuellung
}

// fuellWerkzeug meldet, ob ein Werkzeug eine Füllung zeichnet (Kasten, Ellipse, Text).
func fuellWerkzeug(w Werkzeug) bool {
	return w == WerkzeugKasten || w == WerkzeugEllipse || w == WerkzeugText || w == WerkzeugSprechblase ||
		w == WerkzeugStempel || w == WerkzeugSpotlight || w == WerkzeugVieleck
}

// SpotlightDunkel ist die Voreinstellung des Abdunkelns: Schwarz mit 50 % Deckkraft (ADR-0053 Punkt 2).
var SpotlightDunkel = color.NRGBA{A: 128}

// hatFuellung meldet, ob o eine Füllung hat (Kasten, Text).
func hatFuellung(o document.Objekt) bool {
	switch o.(type) {
	case document.Kasten, document.Text, document.Stempel, document.Vieleck:
		return true
	}
	return false
}

// objektFarbe ist die Farbe des Felds f an o (false: o hat dieses Feld nicht).
func objektFarbe(o document.Objekt, f Farbfeld) (color.NRGBA, bool) {
	if istEffektFeld(f) {
		return color.NRGBA{}, false
	}
	if f == FeldSchatten {
		return o.Ebenenwerte().Schatten.Farbe, true
	}
	if f == FeldRand {
		r, ok := document.RandVon(o)
		return r.Farbe, ok
	}
	switch v := o.(type) {
	case document.Pfeil:
		if f == FeldVordergrund {
			return v.Strich.Farbe, true
		}
	case document.Freihand:
		if f == FeldVordergrund {
			return v.Strich.Farbe, true
		}
	case document.Kasten:
		if f == FeldFuellung {
			return v.Fuellung, true
		}
		return v.Strich.Farbe, true
	case document.Vieleck: // wie der Kasten (ADR-0065 Punkt 5)
		if f == FeldFuellung {
			return v.Fuellung, true
		}
		return v.Strich.Farbe, true
	case document.Text:
		if f == FeldFuellung {
			return v.Hintergrund, true
		}
		return v.Farbe, true
	case document.Nummer:
		if f == FeldVordergrund {
			return v.Farbe, true
		}
	case document.Stempel: // Zeichen und Plakette (ADR-0052 Punkt 7)
		if f == FeldFuellung {
			return v.Grund, true
		}
		return v.Farbe, true
	case document.Lupe: // nur Vordergrund: Rahmen und Linie (ADR-0033 Punkt 8)
		if f == FeldVordergrund {
			return v.Strich.Farbe, true
		}
	}
	return color.NRGBA{}, false
}

// UmgefaerbtIn liefert o mit der Farbe c im Feld f; hat o dieses Feld nicht, bleibt o, wie es ist.
func UmgefaerbtIn(o document.Objekt, f Farbfeld, c color.NRGBA) document.Objekt {
	if istEffektFeld(f) {
		return o
	}
	if f == FeldSchatten {
		sch := o.Ebenenwerte().Schatten
		sch.Farbe = c
		return mitSchatten(o, sch)
	}
	if f == FeldRand {
		r, _ := document.RandVon(o)
		r.Farbe = c
		n, _ := document.MitRand(o, r)
		return n
	}
	switch v := o.(type) {
	case document.Pfeil:
		if f == FeldVordergrund {
			v.Strich.Farbe = c
		}
		return v
	case document.Freihand:
		if f == FeldVordergrund {
			v.Strich.Farbe = c
		}
		return v
	case document.Kasten:
		if f == FeldFuellung {
			v.Fuellung = c
		} else {
			v.Strich.Farbe = c
		}
		return v
	case document.Vieleck:
		if f == FeldFuellung {
			v.Fuellung = c
		} else {
			v.Strich.Farbe = c
		}
		return v
	case document.Text:
		if f == FeldFuellung {
			v.Hintergrund = c
		} else {
			v.Farbe = c
		}
		return v
	case document.Nummer:
		if f == FeldVordergrund {
			v.Farbe = c
		}
		return v
	case document.Stempel:
		if f == FeldFuellung {
			v.Grund = c
		} else {
			v.Farbe = c
		}
		return v
	case document.Lupe:
		if f == FeldVordergrund {
			v.Strich.Farbe = c
		}
		return v
	}
	return o
}

// Getauscht liefert o mit vertauschtem Vordergrund und Füllung (Kasten, Text), bei Pfeil, Freihand und Nummer Füllung
// (das Objekt selbst) und Rand (ADR-0021 Nachtrag 31 Punkt 7); sonst o selbst.
func Getauscht(o document.Objekt) document.Objekt {
	switch v := o.(type) {
	case document.Pfeil:
		if !v.Multipliziert() && v.Rand.An() {
			v.Strich.Farbe, v.Rand.Farbe = v.Rand.Farbe, v.Strich.Farbe
		}
		return v
	case document.Freihand:
		if !v.Multipliziert() && v.Rand.An() {
			v.Strich.Farbe, v.Rand.Farbe = v.Rand.Farbe, v.Strich.Farbe
		}
		return v
	case document.Nummer:
		if v.Rand.An() {
			v.Farbe, v.Rand.Farbe = v.Rand.Farbe, v.Farbe
		}
		return v
	case document.Kasten:
		v.Strich.Farbe, v.Fuellung = v.Fuellung, v.Strich.Farbe
		return v
	case document.Vieleck:
		v.Fuellung, v.Strich.Farbe = v.Strich.Farbe, v.Fuellung
		return v
	case document.Text:
		v.Farbe, v.Hintergrund = v.Hintergrund, v.Farbe
		return v
	case document.Stempel:
		v.Farbe, v.Grund = v.Grund, v.Farbe
		return v
	}
	return o
}

// paarWerkzeug ist das Werkzeug, dessen Paar in Stil steht (Voreinstellung Pfeil).
func (s *Sitzung) paarWerkzeug() Werkzeug {
	if farbWerkzeug(s.paarW) {
		return s.paarW
	}
	return WerkzeugPfeil
}

// paar liefert das gemerkte Paar des Werkzeugs w (aus seinem Stil, ADR-0041).
func (s *Sitzung) paar(w Werkzeug) farbpaar {
	st := s.stilVon(w)
	return farbpaar{vorn: st.Farbe, fuellung: st.Fuellung}
}

// merkePaarFarbe setzt die Farbe c im Feld f des Stils von w (ohne Füllung beim Pfeil und der Nummer); das Feld
// Schatten färbt den Schatten des Werkzeugs (seit ADR-0041 je Werkzeug).
func (s *Sitzung) merkePaarFarbe(w Werkzeug, f Farbfeld, c color.NRGBA) {
	if f == FeldFuellung && !fuellWerkzeug(paarSchluessel(w)) || f == FeldRand && !randWerkzeug(w) {
		return
	}
	s.aendereStil(w, func(st *Stil) {
		switch f {
		case FeldRand:
			st.Rand.Farbe = c
		case FeldSchatten:
			st.Schatten.Farbe = c
		case FeldFuellung:
			st.Fuellung = c
		default:
			st.Farbe = c
		}
	})
}

// farbObjekt ist das Objekt, auf das die Farbwahl wirkt: der Text in der Eingabe, sonst das gewählte Objekt mit Farbe.
func (s *Sitzung) farbObjekt() (document.Objekt, bool) {
	id := s.Auswahl
	if s.zug == zugText {
		id = s.textID
	}
	o, ok := s.D.Objekt(id)
	if !ok {
		return nil, false
	}
	if _, ok := objektFarbe(o, FeldVordergrund); !ok {
		return nil, false
	}
	return o, true
}

// zielWerkzeug ist das Werkzeug, dessen Paar eine neue Farbe übernimmt: das des Objekts, auf das die Farbwahl wirkt
// (ein umgefärbter Kasten färbt auch die nächsten Kästen), sonst das des Paars in Stil.
func (s *Sitzung) zielWerkzeug() Werkzeug {
	if o, ok := s.farbObjekt(); ok {
		if w, ok := s.werkzeugVon(o); ok {
			return w
		}
	}
	return s.paarWerkzeug()
}

// Fuellbar meldet, ob das, worauf die Farbwahl wirkt, eine Füllung hat: das Objekt, sonst das gewählte Werkzeug.
// Ein Werkzeug ohne Farbe (Auswählen ohne Objekt, Schwärzen, Zuschneiden, Stauchen) hat keine Füllung, obwohl Stil
// das Paar des zuletzt benutzten Farbwerkzeugs trägt: Tauschen und „Keine“ wirkten sonst unsichtbar darauf
// (ADR-0021 Nachtrag 11 Punkt 9, Kritik B-4). Einzige Quelle für Feld Füllung, „Keine“ und Tauschen.
func (s *Sitzung) Fuellbar() bool {
	if s.stilMehrere() { // eines der gewählten hat eine Füllung (ADR-0039 Nachtrag 4)
		_, ok := s.traeger(EigFuellung)
		return ok
	}
	if o, ok := s.farbObjekt(); ok {
		return hatFuellung(o)
	}
	return fuellWerkzeug(s.Werkzeug)
}

// feldZiel ist, wofür das Feld Schatten gilt: bei mehreren gewählten die Hauptauswahl (der Träger des gezeigten
// Schattens wechselt mit Schnellstil, Rückgängig oder „alle ein“, die Auswahl nicht, F-952), sonst das Objekt des
// gezeigten Schattens (schattenZiel).
func (s *Sitzung) feldZiel() int {
	if s.stilMehrere() {
		// Negativ: ein Ziel „mehrere mit dieser Hauptauswahl“, das nie mit dem Ziel eines einzelnen Objekts (positiv)
		// oder des Werkzeugs (0) zusammenfällt — sonst kehrte das Feld nach Texteingabe oder Einzelauswahl ohne Klick
		// zurück (F-970).
		return -s.Auswahl
	}
	return s.schattenZiel()
}

// feldAufgeben gibt das Feld Schatten auf, wenn mit einem anderen Ziel gefärbt wird als dem, für das es gewählt wurde:
// Sonst kehrte es beim ursprünglichen Ziel ohne Klick zurück (Verify V-1 #363b, Rest F-855).
func (s *Sitzung) feldAufgeben() {
	if s.feld == FeldSchatten && s.feldZiel() != s.feldSchattenID {
		s.feld, s.hsvGemerkt = FeldVordergrund, false
	}
}

// AktivesFeld ist das Feld, auf das die Farbwahl wirkt; ohne Füllung immer der Vordergrund.
func (s *Sitzung) AktivesFeld() Farbfeld {
	if f, ok := s.effektFeldAktiv(); ok { // Farbe der Bildeffekte (ADR-0060 Nachtrag 7 Punkt 3)
		return f
	}
	if s.feld == FeldFuellung && s.Fuellbar() {
		return FeldFuellung
	}
	if s.feld == FeldSchatten && s.Schatten().An && s.feldZiel() == s.feldSchattenID {
		return FeldSchatten
	}
	if s.feld == FeldRand && s.RandTraeger() { // wie die Füllung auch ausgeschaltet (ADR-0021 Nachtrag 31)
		return FeldRand
	}
	return FeldVordergrund
}

// SetzeFeld macht f zum aktiven Feld (Klick auf eines der beiden Felder). Die Füllung geht nur, wenn es eine gibt;
// während eines Farbzugs bleibt das Feld. Liefert, ob f jetzt aktiv ist.
func (s *Sitzung) SetzeFeld(f Farbfeld) bool {
	if istEffektFeld(f) {
		return s.setzeEffektFeld(f)
	}
	if s.farbZug || (f == FeldFuellung && !s.Fuellbar()) || (f == FeldSchatten && !s.Schatten().An) ||
		(f == FeldRand && !s.RandTraeger()) {
		return false
	}
	if f == FeldSchatten {
		s.feldSchattenID = s.feldZiel()
	}
	if s.effektFeld != FeldVordergrund { // ein Feld des Werkzeugs gibt das Farbziel der Bildeffekte auf (Kritik B-1)
		s.effektFeld, s.hsvGemerkt = FeldVordergrund, false
	}
	if s.feld != f {
		s.feld, s.hsvGemerkt = f, false
	}
	return true
}

// Farbe ist die Farbe des Felds f: die des Objekts, auf das die Farbwahl wirkt, sonst die des Paars in Stil.
func (s *Sitzung) Farbe(f Farbfeld) color.NRGBA {
	switch f { // Bildeffekte: am Dokument, nicht an einem Objekt oder Werkzeug
	case FeldRahmen:
		return s.D.Bildeffekte().RahmenFarbe
	case FeldBildschatten:
		return s.D.Bildeffekte().Schatten.Farbe
	}
	if s.stilMehrere() { // die Hauptauswahl oder das oberste gewählte mit diesem Feld (ADR-0039 Nachtrag 4 Punkt 4)
		if o, ok := s.traeger(feldEigenschaft(f)); ok {
			c, _ := objektFarbe(o, f)
			return c
		}
	}
	if o, ok := s.farbObjekt(); ok {
		if c, ok := objektFarbe(o, f); ok {
			return c
		}
	}
	switch f {
	case FeldFuellung:
		return s.Stil.Fuellung
	case FeldSchatten:
		return s.Stil.Schatten.Farbe
	case FeldRand:
		return s.Stil.Rand.Farbe
	}
	return s.Stil.Farbe
}

// KeineFuellung setzt die aktive Füllung auf „keine“ (Deckkraft 0, Farbton bleibt). Ohne aktive Füllung geschieht
// nichts. Liefert, ob die Füllung jetzt keine ist.
func (s *Sitzung) KeineFuellung() bool {
	if s.Zieht() || s.gesperrt() || s.AktivesFeld() != FeldFuellung {
		return false
	}
	if s.stilMehrere() { // je Objekt nur die Deckkraft, der Farbton bleibt (F-948); der gemerkte auch, wie einzeln (F-1145)
		s.setzeMehrere(func(o document.Objekt) (document.Objekt, bool) {
			c, ok := objektFarbe(o, FeldFuellung)
			c.A = 0
			return UmgefaerbtIn(o, FeldFuellung, c), ok
		}, func(w Werkzeug) {
			s.aendereStil(w, func(st *Stil) { st.Fuellung.A = 0 })
		})
		return true
	}
	c := s.Farbe(FeldFuellung)
	c.A = 0
	s.SetzeFarbe(c)
	return true
}

// KeineMoeglich meldet, ob „Keine“ für das aktive Feld bereitsteht: bei der Füllung, und beim Feld Farbe eines
// Spotlights — sein Rand ist wahlfrei, ohne Rand ist die Voreinstellung (ADR-0053 Nachtrag 4 Punkt 3, F-1110 c).
func (s *Sitzung) KeineMoeglich() bool {
	switch s.AktivesFeld() {
	case FeldFuellung:
		return s.Fuellbar()
	case FeldVordergrund:
		return s.randWahlfrei()
	}
	return false
}

// randWahlfrei meldet, ob die Farbe (Feld Vordergrund) nur Spotlights gilt: bei mehreren gewählten alle Träger der
// Farbe, sonst das Objekt der Farbwahl, ohne Objekt das Werkzeug.
func (s *Sitzung) randWahlfrei() bool {
	if s.stilMehrere() {
		n := 0
		for _, id := range s.Gewaehlt() {
			o, ok := s.D.Objekt(id)
			if !ok {
				continue
			}
			if _, traegt := objektFarbe(o, FeldVordergrund); !traegt {
				continue
			}
			if !istSpotlight(o) {
				return false
			}
			n++
		}
		return n > 0
	}
	if o, ok := s.farbObjekt(); ok {
		return istSpotlight(o)
	}
	return s.Werkzeug == WerkzeugSpotlight
}

// KeineFarbe setzt das aktive Feld auf „keine“ (Deckkraft 0, Farbton bleibt), wenn KeineMoeglich. Liefert, ob es
// jetzt keine ist.
func (s *Sitzung) KeineFarbe() bool {
	if s.Zieht() || s.gesperrt() || !s.KeineMoeglich() {
		return false
	}
	if s.AktivesFeld() == FeldFuellung {
		return s.KeineFuellung()
	}
	if s.stilMehrere() { // nur Spotlights (randWahlfrei), je Objekt nur die Deckkraft; der gemerkte Farbton bleibt
		// wie beim einzelnen (Verify #411 V-1)
		s.setzeMehrere(func(o document.Objekt) (document.Objekt, bool) {
			c, ok := objektFarbe(o, FeldVordergrund)
			c.A = 0
			return UmgefaerbtIn(o, FeldVordergrund, c), ok
		}, func(w Werkzeug) {
			s.aendereStil(w, func(st *Stil) { st.Farbe.A = 0 })
		})
		return true
	}
	c := s.Farbe(FeldVordergrund)
	c.A = 0
	s.SetzeFarbe(c)
	return true
}

// KannTauschen meldet, ob Farben tauschen wirkt (Knopf, Menü): nur mit Füllung bzw. bei Pfeil, Freihand und Nummer mit
// Rand (ADR-0021 Nachtrag 31 Punkt 7) und wenn Bearbeiten nicht ruht.
func (s *Sitzung) KannTauschen() bool {
	return !s.Zieht() && !s.gesperrt() && (s.Fuellbar() || s.randTauschbar())
}

// randTauschbar meldet, ob ⇄ Füllung und Rand tauscht: bei Pfeil, Linie, Freihand und Nummer (nicht beim Text: dort
// bleibt es Schrift und Füllung), am Objekt, bei mehreren an einem der gewählten, sonst am Werkzeug.
func (s *Sitzung) randTauschbar() bool {
	if s.stilMehrere() {
		for _, o := range s.gewaehlteObjekte() {
			if randGetauscht(o) {
				return true
			}
		}
		return false
	}
	if o, ok := s.farbObjekt(); ok {
		return randGetauscht(o)
	}
	w := paarSchluessel(s.Werkzeug)
	return randWerkzeug(w) && w != WerkzeugText && s.Stil.Rand.An()
}

// randGetauscht meldet, ob Getauscht an o Füllung und Rand tauscht: nur mit eingeschaltetem Rand — sonst würde der
// Strich durchsichtig und der Rand nähme seine Farbe (Kritik #429 K-1, F-1341).
func randGetauscht(o document.Objekt) bool {
	switch o.(type) {
	case document.Pfeil, document.Freihand, document.Nummer:
		r, ok := document.RandVon(o)
		return ok && r.An()
	}
	return false
}

// TauscheFarben tauscht Vordergrund und Füllung (ADR-0021 Nachtrag 11 Punkt 5): am Objekt, auf das die Farbwahl
// wirkt (ein Rückgängig-Schritt; in der Texteingabe gehört der Tausch zur Eingabe), sonst im Paar des Werkzeugs.
// Liefert, ob getauscht wurde.
func (s *Sitzung) TauscheFarben() bool {
	if !s.KannTauschen() {
		return false
	}
	s.hsvGemerkt = false
	if s.stilMehrere() { // alle gewählten mit Füllung (ADR-0039 Nachtrag 4); das Werkzeug merkt den Tausch nicht
		s.setzeMehrere(func(o document.Objekt) (document.Objekt, bool) {
			return Getauscht(o), hatFuellung(o) || randGetauscht(o)
		}, nil)
		return true
	}
	o, ok := s.farbObjekt()
	if !ok {
		if s.Fuellbar() {
			s.Stil.Farbe, s.Stil.Fuellung = s.Stil.Fuellung, s.Stil.Farbe
		} else if s.Stil.Rand.An() {
			s.Stil.Farbe, s.Stil.Rand.Farbe = s.Stil.Rand.Farbe, s.Stil.Farbe
		}
		return true
	}
	neu := Getauscht(o)
	if s.zug == zugText {
		return s.zugSetzeText(neu) == nil
	}
	if document.Gleich(neu, o) {
		return true // gleiche Farben: nichts zu tauschen, kein Schritt
	}
	vor := s.D.Stand()
	ok = s.ersetze(neu) == nil
	s.merkeAenderung(vor)
	return ok
}

// FarbzielArt ist das Werkzeug, nach dem die Farbziele heißen (ADR-0021 Nachtrag 29 Punkt 2): das des Objekts, auf
// das die Farbwahl wirkt, bei mehreren gewählten deren gemeinsames, sonst das gewählte Farbwerkzeug. false: keine
// gemeinsame Art (verschiedene gewählte, Werkzeug ohne Farbe); dann gelten die allgemeinen Namen.
func (s *Sitzung) FarbzielArt() (Werkzeug, bool) {
	if s.stilMehrere() {
		var w Werkzeug
		gefunden := false
		for _, o := range s.gewaehlteObjekte() {
			ow, ok := s.werkzeugVon(o)
			if !ok {
				continue
			}
			if gefunden && ow != w {
				return 0, false
			}
			w, gefunden = ow, true
		}
		return w, gefunden
	}
	if o, ok := s.farbObjekt(); ok {
		return s.werkzeugVon(o)
	}
	if farbWerkzeug(s.Werkzeug) {
		return s.Werkzeug, true
	}
	return 0, false
}
