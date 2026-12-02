// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import "image"

// Bildgröße ändern (ADR-0059 Nachtrag 3 Punkt 5): Menü Bild → „Scale down“, „Scale up“ und „Original size“ setzen die
// Ausgabeskala des Dokuments, je ein Rückgängig-Schritt. Der Editor zeigt weiter die Ansicht; die Leinwand ändert sich
// nicht, nur die Fußzeile nennt die Ausgabegröße.

// SkalaStufen sind die Stufen von „Scale down“/„Scale up“ in Prozent, aufsteigend. 33 und 67 % geben Aufnahmen mit
// Skalierung 300 % bzw. 150 % ihre logische Größe.
var SkalaStufen = []int{25, 33, 50, 67, 75, 100, 150, 200, 300, 400}

// NaechsteSkala ist die Stufe nach p in Richtung dir (+1 größer, -1 kleiner); ein Wert zwischen zwei Stufen (aus einer
// Datei) springt auf die nächste in dieser Richtung. ok = false am Ende der Stufen.
func NaechsteSkala(p, dir int) (int, bool) {
	if dir > 0 {
		for _, s := range SkalaStufen {
			if s > p {
				return s, true
			}
		}
		return p, false
	}
	for i := len(SkalaStufen) - 1; i >= 0; i-- {
		if SkalaStufen[i] < p {
			return SkalaStufen[i], true
		}
	}
	return p, false
}

// KannSkalieren meldet, ob Skaliere(dir) etwas ändern würde (Menüeintrag an oder grau): eine Stufe in der Richtung,
// kein Zug, kein Speichern. dir = 0 ist „Original size“: an, solange die Skala nicht 100 % ist.
func (s *Sitzung) KannSkalieren(dir int) bool {
	if s.zug != keinZug || s.gesperrt() {
		return false
	}
	if dir == 0 {
		return s.D.Skala() != 100
	}
	_, ok := NaechsteSkala(s.D.Skala(), dir)
	return ok
}

// Skaliere setzt die Ausgabeskala eine Stufe größer (dir > 0), kleiner (dir < 0) oder zurück auf 100 % (dir = 0) als
// einen Rückgängig-Schritt. Zurück kommt, ob sich etwas geändert hat.
func (s *Sitzung) Skaliere(dir int) bool {
	s.RahmenUebernehmen() // ein offener Rahmen wird übernommen, nicht still verloren (ADR-0023 Nachtrag 24, Kritik K-3)
	if !s.KannSkalieren(dir) {
		return false
	}
	p := 100
	if dir != 0 {
		p, _ = NaechsteSkala(s.D.Skala(), dir)
	}
	vor := s.D.Stand()
	if s.D.SetzeSkala(p) != nil {
		return false
	}
	s.merkeAenderung(vor)
	return true
}

// Ausgabe liefert Skala und Ausgabegröße des Dokuments (Meldung der Fußzeile).
func (s *Sitzung) Ausgabe() (int, image.Point) { return s.D.Skala(), s.D.AusgabeGroesse() }
