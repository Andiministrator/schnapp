// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import "github.com/Andiministrator/schnapp/internal/document"

// KannEigenschaftenSetzen meldet, ob die Angaben zum Bild jetzt gesetzt werden können (Tafel „Properties…“, ADR-0077
// Punkt 4): kein Zug, kein Speichern oder Laden.
func (s *Sitzung) KannEigenschaftenSetzen() bool { return s.zug == keinZug && !s.gesperrt() }

// SetzeEigenschaften setzt die Angaben zum Bild als einen Rückgängig-Schritt (bereinigt, ADR-0077 Punkt 1). Zurück
// kommt, ob sich das Dokument geändert hat; false auch, wenn es gerade nicht geht oder die Angaben zu lang sind.
func (s *Sitzung) SetzeEigenschaften(e document.Eigenschaften) bool {
	if !s.KannEigenschaftenSetzen() {
		return false
	}
	vor := s.D.Stand()
	if s.D.SetzeEigenschaften(e) != nil {
		return false
	}
	s.merkeAenderung(vor)
	return s.D.Stand() != vor
}
