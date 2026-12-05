// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Bildgröße ändern (ADR-0059 Nachtrag 3 Punkt 5, Nachtrag 6): Der Dialog „Image size…“, die Liste der gängigen Größen
// und „Original size“ setzen die Ausgabeskala des Dokuments, je ein Rückgängig-Schritt. Der Editor zeigt weiter die
// Ansicht; die Leinwand ändert sich nicht, nur die Fußzeile nennt die Ausgabegröße.

// Groessenvorschlag ist ein Eintrag der Liste gängiger Größen (ADR-0059 Nachtrag 6 Punkt 6): eine Breite in Pixeln
// oder ganze Prozent (Breite 0).
type Groessenvorschlag struct {
	Breite  int
	Prozent int
}

// GaengigeGroessen sind die Vorschläge nach „Original size“: übliche Breiten für Anleitungen und Web, dazu 50 %
// (Aufnahmen mit Skalierung 200 % auf ihre logische Größe).
var GaengigeGroessen = []Groessenvorschlag{{Breite: 1920}, {Breite: 1280}, {Breite: 1024}, {Breite: 800}, {Prozent: 50}}

// SkalaVon ist die Skala, die der Vorschlag v auf dem Dokument ergibt (für eine Breite SkalaFuerBreite); ok = false,
// wenn es keine gültige gibt (außerhalb 10 bis 400 %).
func (s *Sitzung) SkalaVon(v Groessenvorschlag) (document.Skala, bool) {
	if v.Breite > 0 {
		return s.SkalaFuerBreite(v.Breite)
	}
	sk := document.SkalaProzent(v.Prozent)
	return sk, sk.Gueltig()
}

// SkalaFuerBreite ist die Skala, mit der die Ausgabe genau w Pixel breit wird (document.SkalaFuer an der Größe mit
// Bildeffekten); ok = false außerhalb der Grenzen.
func (s *Sitzung) SkalaFuerBreite(w int) (document.Skala, bool) {
	sk, ok := document.SkalaFuer(s.D.EffektGroesse(), w, false)
	return sk, ok && sk.Gueltig()
}

// KannSkalaSetzen meldet, ob SetzeSkala(sk) etwas ändern würde: gültig, anders als jetzt, kein Zug, kein Speichern.
func (s *Sitzung) KannSkalaSetzen(sk document.Skala) bool {
	return s.zug == keinZug && !s.gesperrt() && sk.Gueltig() && sk != s.D.Skala()
}

// KannSkalieren meldet, ob überhaupt eine Skala gesetzt werden kann (Menüeintrag „Image size…“, Liste): kein Zug,
// kein Speichern.
func (s *Sitzung) KannSkalieren() bool { return s.zug == keinZug && !s.gesperrt() }

// SetzeSkala setzt die Ausgabeskala als einen Rückgängig-Schritt. Zurück kommt, ob sich etwas geändert hat.
func (s *Sitzung) SetzeSkala(sk document.Skala) bool {
	s.RahmenUebernehmen() // ein offener Rahmen wird übernommen, nicht still verloren (ADR-0023 Nachtrag 24, Kritik K-3)
	if !s.KannSkalaSetzen(sk) {
		return false
	}
	vor := s.D.Stand()
	if s.D.SetzeSkala(sk) != nil {
		return false
	}
	s.merkeAenderung(vor)
	return true
}

// Ausgabe liefert Skala und Ausgabegröße des Dokuments (Meldung der Fußzeile).
func (s *Sitzung) Ausgabe() (document.Skala, image.Point) { return s.D.Skala(), s.D.AusgabeGroesse() }
