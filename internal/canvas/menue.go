// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"errors"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Aktionen des Menüs ohne eigenes Werkzeug (ADR-0026).

// sichtbareStreifen teilt die Stauch-Streifen in die, die den Zuschnitt schneiden (dort hat Herausnehmen sichtbar
// gewirkt), und die übrigen.
func (s *Sitzung) sichtbareStreifen() (drin, sonst []document.Streifen) {
	z := s.D.Zuschnitt()
	for _, st := range s.D.Streifen() {
		lo, hi := z.Min.X, z.Max.X
		if st.Zeilen {
			lo, hi = z.Min.Y, z.Max.Y
		}
		if st.Bis > lo && st.Von < hi {
			drin = append(drin, st)
		} else {
			sonst = append(sonst, st)
		}
	}
	return drin, sonst
}

// KannZurueckholen meldet, ob HoleGestauchtesZurueck etwas ändern würde (Menüeintrag an oder grau).
func (s *Sitzung) KannZurueckholen() bool {
	drin, _ := s.sichtbareStreifen()
	return s.zug == keinZug && !s.gesperrt() && len(drin) > 0
}

// HoleGestauchtesZurueck hebt alle Stauch-Streifen im Zuschnitt in einem Rückgängig-Schritt auf, mit und ohne
// Naht; der Zuschnitt bleibt (ADR-0026 Punkt 4). Das ist die Entsprechung zum Doppelklick mit X für alle Nähte.
func (s *Sitzung) HoleGestauchtesZurueck() bool {
	if !s.KannZurueckholen() {
		return false
	}
	s.VieleckUebernehmen() // ADR-0065 Nachtrag 2 Punkt 1 (Verify V-1)
	_, sonst := s.sichtbareStreifen()
	vor, verborgen := s.D.Stand(), s.vorAnsicht()
	if err := s.D.SetzeStreifen(sonst); err != nil {
		if errors.Is(err, document.ErrBildGroesse) {
			s.ansichtMeldung = AnsichtZuGross // mit Rand an der Grenze (F-1218)
		}
		return false
	}
	s.merkeAenderung(vor)
	s.ansichtGeaendert(verborgen)
	return true
}

// KannKanteWechseln meldet, ob WechsleKante etwas tut (Menüeintrag „Seam style“ an oder grau): nur, wenn das Dokument
// eine Naht hat (ADR-0023 Nachtrag 7, F-426: sonst gälte ein nur angesehenes Bild nach einem Formwechsel als geändert),
// nicht während eines Zugs und nicht während des Speicherns.
func (s *Sitzung) KannKanteWechseln() bool {
	return s.zug == keinZug && !s.gesperrt() && len(s.D.Naehte()) > 0
}

// WechsleKante setzt die Form der Stauch-Kante reihum auf die nächste (tear → wave → zigzag → tear) als einen
// Rückgängig-Schritt (ADR-0023 Nachtrag 6). Die Form gilt für das ganze Dokument; ohne Naht tut es nichts
// (KannKanteWechseln). Zurück kommen die neue Form und ob sie gesetzt wurde.
func (s *Sitzung) WechsleKante() (document.Kante, bool) {
	if !s.KannKanteWechseln() {
		return s.D.Kante(), false
	}
	s.VieleckUebernehmen() // ADR-0065 Nachtrag 2 Punkt 1 (Verify V-1)
	vor := s.D.Stand()
	if s.D.SetzeKante(s.D.Kante().Naechste()) != nil {
		return s.D.Kante(), false
	}
	s.merkeAenderung(vor)
	return s.D.Kante(), true
}

// SetzeKante setzt die Form der Stauch-Kante auf k (rechte Leiste, ADR-0031 Nachtrag 3) als einen Rückgängig-Schritt,
// unter denselben Bedingungen wie WechsleKante. Ist k schon gesetzt, ändert sich nichts (kein leerer Schritt). Zurück
// kommt, ob sich das Dokument geändert hat.
func (s *Sitzung) SetzeKante(k document.Kante) bool {
	s.RahmenUebernehmen() // ein offener Rahmen wird übernommen, nicht still verloren (ADR-0023 Nachtrag 24, Kritik K-3)
	if !s.KannKanteWechseln() || s.D.Kante() == k {
		return false
	}
	vor := s.D.Stand()
	if s.D.SetzeKante(k) != nil {
		return false
	}
	s.merkeAenderung(vor)
	return true
}

// KannLoeschen meldet, ob Loeschen ein Objekt entfernen würde (Menüeintrag „Löschen“).
func (s *Sitzung) KannLoeschen() bool { return s.zug == keinZug && s.Auswahl != 0 && !s.gesperrt() }

// KannTextBearbeiten meldet, ob Enter bzw. der Menüeintrag „Text bearbeiten“ eine Eingabe am ausgewählten Text beginnt.
func (s *Sitzung) KannTextBearbeiten() bool {
	if s.zug != keinZug || s.Auswahl == 0 || s.gesperrt() {
		return false
	}
	o, ok := s.D.Objekt(s.Auswahl)
	// ausgeblendet oder gesperrt: kein Tippen (ADR-0032, F-587); ganz im Stauch-Streifen: kein blindes Tippen (F-740)
	return ok && isText(o) && o.Ebenenwerte().Bearbeitbar() && !s.textVerborgen(o)
}
