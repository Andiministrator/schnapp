// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"
	"math"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Rand an Pfeil, Linie, Freihand, Text, Sprechblase und Nummer (ADR-0021 Nachtrag 31 Punkt 7): eine Zeile „Rand“ im
// Kopf der Farbe mit Kästchen und Farbfeld (Feld FeldRand), unter „▸“ die Breite (Regler 1 bis MaxRand mal Faktor und
// „Auto“). Farbe und Breite merkt das Werkzeug (Stil.Rand); aus ist die Voreinstellung, das Einschalten nimmt die
// gemerkte Farbe, zuerst Weiß. Mehrere gewählte: wie jede Eigenschaft für alle Träger in einem Schritt.

// StandardRand ist der Rand eines Werkzeugs, bevor er je eingeschaltet wurde: aus, mit Weiß als Farbe (Punkt 7).
var StandardRand = document.Rand{Farbe: color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF}}

// randWerkzeug meldet, ob Objekte des Werkzeugs w einen Rand tragen (Textmarker nicht, Punkt 1).
func randWerkzeug(w Werkzeug) bool {
	switch paarSchluessel(w) {
	case WerkzeugPfeil, WerkzeugLinie, WerkzeugFreihand, WerkzeugText, WerkzeugNummer:
		return true
	}
	return false
}

// traegtRand meldet, ob o einen Rand trägt.
func traegtRand(o document.Objekt) bool { _, ok := document.RandVon(o); return ok }

// randObjekt ist das Objekt, dessen Rand die Leiste zeigt: bei mehreren gewählten die Hauptauswahl bzw. der oberste
// Träger, sonst der Text in der Eingabe bzw. das gewählte Objekt, wenn es einen Rand tragen kann.
func (s *Sitzung) randObjekt() (document.Objekt, bool) {
	if s.stilMehrere() {
		return s.traeger(EigRandFarbe)
	}
	o, ok := s.D.Objekt(s.stilObjektID())
	if !ok || !traegtRand(o) {
		return nil, false
	}
	return o, true
}

// RandTraeger meldet, ob es einen Rand einzustellen gibt: am gewählten Objekt bzw. an einem der gewählten, sonst am
// Werkzeug. Ein gewähltes Objekt ohne Rand (Kasten, Textmarker) hat keinen, auch wenn das Werkzeug einen hätte.
func (s *Sitzung) RandTraeger() bool {
	if s.stilMehrere() {
		_, ok := s.traeger(EigRandFarbe)
		return ok
	}
	if o, ok := s.D.Objekt(s.stilObjektID()); ok {
		return traegtRand(o)
	}
	return randWerkzeug(s.Werkzeug)
}

// Rand ist der Rand, den die Leiste zeigt (Breite 0: automatisch).
func (s *Sitzung) Rand() document.Rand {
	s.stileAngleichen()
	if o, ok := s.randObjekt(); ok {
		r, _ := document.RandVon(o)
		return r
	}
	return s.Stil.Rand
}

// RandBreiteWirksam ist die Breite, mit der der gezeigte Rand gezeichnet wird bzw. würde: die gesetzte, sonst die
// automatische des Objekts bzw. eines neuen Objekts des Werkzeugs.
func (s *Sitzung) RandBreiteWirksam() float64 {
	r := s.Rand()
	if r.Breite > 0 {
		return r.Breite
	}
	if o, ok := s.randObjekt(); ok {
		return document.RandAuto(o)
	}
	return randAutoStil(paarSchluessel(s.paarWerkzeug()), s.Stil)
}

// randAutoStil ist die automatische Breite eines neuen Objekts des Werkzeugs w mit dem Stil st (document.RandAuto).
func randAutoStil(w Werkzeug, st Stil) float64 {
	switch w {
	case WerkzeugText:
		return document.RandAuto(document.Text{Schriftgrad: st.Schriftgrad})
	case WerkzeugNummer:
		return document.RandAuto(document.Nummer{Radius: st.Radius})
	}
	return document.RandAuto(document.Pfeil{Strich: document.Strich{Breite: st.Breite}})
}

// RandMax ist die größte Breite des Reglers: MaxRand mal Faktor des Bilds (Punkt 2).
func (s *Sitzung) RandMax() float64 { return document.MaxRand * s.faktor() }

// randGueltig bringt eine Breite in die Grenzen der Leiste: 0 bleibt automatisch, sonst ganze Pixel von 1 bis RandMax.
func (s *Sitzung) randGueltig(b float64) float64 {
	if !(b > 0) {
		return 0
	}
	return math.Max(1, math.Min(s.RandMax(), math.Round(b)))
}

// RandAusRegler ist die Breite zur Lage f (0 links, 1 rechts) eines Reglers von 1 bis max, auf ganze Pixel gerundet.
func RandAusRegler(f, max float64) float64 {
	f = math.Max(0, math.Min(1, f))
	return math.Max(1, math.Min(max, math.Round(1+f*(max-1))))
}

// RandReglerLage ist die Lage (0 bis 1) der Breite b am Regler von 1 bis max.
func RandReglerLage(b, max float64) float64 {
	if !(max > 1) || !(b > 1) {
		return 0
	}
	return math.Min(1, (b-1)/(max-1))
}

// randStartFarbe ist die Farbe, mit der ein Rand ohne eigene Farbe beim Einschalten beginnt: die gemerkte des
// Werkzeugs w, ist sie der Nullwert (etwa border = #00000000 in tools.ini), Weiß (Kritik #429 K-8, F-1348).
func (s *Sitzung) randStartFarbe(w Werkzeug) color.NRGBA {
	c := s.stilVon(w).Rand.Farbe
	if c == (color.NRGBA{}) {
		c = StandardRand.Farbe
	}
	return c
}

// RandBreiteStufe setzt die Breite eine Stufe (dir: −1 oder +1 Pixel) von der wirksamen aus, nie unter 1 Pixel: −
// bei 1 px schaltete sonst auf automatisch und machte den Rand breiter (Kritik #429 K-2, F-1342).
func (s *Sitzung) RandBreiteStufe(dir int) bool {
	return s.SetzeRandBreite(math.Max(1, s.RandBreiteWirksam()+float64(dir)))
}

// mitStilRand gibt einem neuen Objekt den Rand des Werkzeugs, wenn er an ist (sonst bleibt der Nullwert, damit Objekte
// ohne Rand nach Speichern und Laden gleich bleiben); ein Textmarker nimmt keinen.
func (s *Sitzung) mitStilRand(o document.Objekt) document.Objekt {
	if !s.Stil.Rand.An() {
		return o
	}
	n, _ := document.MitRand(o, s.Stil.Rand)
	return n
}

// mitRandBreite liefert o mit der Breite b seines Rands (Farbe bleibt); false, wenn o keinen Rand trägt.
func mitRandBreite(o document.Objekt, b float64) (document.Objekt, bool) {
	r, ok := document.RandVon(o)
	if !ok {
		return o, false
	}
	r.Breite = b
	return document.MitRand(o, r)
}

// SetzeRandBreite setzt die Breite des Rands (0: automatisch) für folgende Objekte und ändert ein gewähltes als einen
// Rückgängig-Schritt (in der Texteingabe als Teil der Eingabe), bei mehreren alle Träger. Liefert, ob sich das
// Dokument geändert hat.
func (s *Sitzung) SetzeRandBreite(b float64) bool {
	if s.Zieht() || s.gesperrt() || !s.RandTraeger() {
		return false
	}
	b = s.randGueltig(b)
	if s.stilMehrere() { // nur eingeschaltete Ränder: eine Breite am ausgeschalteten wäre ein Schritt ohne Wirkung (F-1348)
		return s.setzeMehrere(func(o document.Objekt) (document.Objekt, bool) {
			if r, ok := document.RandVon(o); !ok || !r.An() {
				return o, false
			}
			return mitRandBreite(o, b)
		},
			func(w Werkzeug) { s.aendereStil(w, func(st *Stil) { st.Rand.Breite = b }) })
	}
	s.aendereZielStil(func(st *Stil) { st.Rand.Breite = b })
	o, ok := s.randObjekt()
	if r, an := document.RandVon(o); !ok || !an || !r.An() {
		return false // am Werkzeug gemerkt; am Objekt nur mit eingeschaltetem Rand (F-1348)
	}
	neu, _ := mitRandBreite(o, b)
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

// SchalteRandAuto schaltet zwischen automatischer und gesetzter Breite; gesetzt beginnt mit der wirksamen Breite.
func (s *Sitzung) SchalteRandAuto() bool {
	if s.Rand().Breite > 0 {
		return s.SetzeRandBreite(0)
	}
	return s.SetzeRandBreite(s.RandBreiteWirksam())
}

// BeginneRandZug beginnt das Ziehen am Regler der Randbreite: wie am Regler der Strichstärke ändert sich das gewählte
// Objekt bis zum Loslassen mit und wird ein Rückgängig-Schritt (BeendeBreiteZug, BrecheBreiteZugAb beenden ihn). In der
// Texteingabe gehört der Zug zur Eingabe wie beim Schatten.
func (s *Sitzung) BeginneRandZug() bool {
	if s.Zieht() || s.gesperrt() || !s.RandTraeger() {
		return false
	}
	s.breiteZug, s.breiteZugObj, s.schattenZugText = true, false, nil
	if s.stilMehrere() {
		if !s.beginneMehrZug(traegtRand) {
			s.breiteZug = false
			return false
		}
		s.breiteZugObj, s.breiteZugVor = true, s.D.Stand()
		return true
	}
	s.merkeZugStil(s.stilZiel())
	if s.zug == zugText {
		if o, ok := s.D.Objekt(s.textID); ok {
			s.schattenZugText = o // der Text vor dem Ziehen, für den Abbruch
		}
		return true
	}
	if o, ok := s.randObjekt(); ok && s.D.BeginneZug(o.Kennung()) == nil {
		s.breiteZugObj, s.breiteZugVor = true, s.D.Stand()
	}
	return true
}

// RandZugSetze setzt während des Ziehens die Breite b für folgende Objekte und das gewählte bzw. alle gewählten.
func (s *Sitzung) RandZugSetze(b float64) {
	if !s.breiteZug {
		return
	}
	b = s.randGueltig(b)
	if s.mehrZug != nil {
		s.mehrZugSetze(func(o document.Objekt) document.Objekt { n, _ := mitRandBreite(o, b); return n },
			func(w Werkzeug) { s.aendereStil(w, func(st *Stil) { st.Rand.Breite = b }) })
		return
	}
	s.aendereZielStil(func(st *Stil) { st.Rand.Breite = b })
	if s.schattenZugText != nil {
		if o, ok := s.D.Objekt(s.textID); ok {
			n, _ := mitRandBreite(o, b)
			_ = s.D.ZugSetze(n)
		}
		return
	}
	if s.breiteZugObj {
		if o, ok := s.D.Objekt(s.Auswahl); ok {
			n, _ := mitRandBreite(o, b)
			_ = s.D.ZugSetze(n)
		}
	}
}
