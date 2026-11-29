// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import "github.com/Andiministrator/schnapp/internal/document"

// Form der Sprechblase (ADR-0051 Punkt 6): Die rechte Leiste zeigt die der gewählten Sprechblase (bzw. des Texts in der
// Eingabe), sonst die des Werkzeugs; Setzen ändert sie als einen Rückgängig-Schritt (in der Texteingabe als Teil der
// Eingabe) und merkt die Wahl im Stil des Werkzeugs, wie die Strichart.

// blasenText ist die Sprechblase, deren Form die Leiste zeigt: bei mehreren gewählten die Hauptauswahl oder die oberste
// gewählte Sprechblase, sonst der Text in der Eingabe bzw. der gewählte, wenn er eine Spitze hat.
func (s *Sitzung) blasenText() (document.Text, bool) {
	if s.stilMehrere() {
		o, ok := s.traeger(EigBlasenform)
		t, ist := o.(document.Text)
		return t, ok && ist
	}
	t, ok := s.spitzeText()
	return t, ok && t.Spitze != nil
}

// Blasenform liefert die Form, die die rechte Leiste zeigt.
func (s *Sitzung) Blasenform() document.Blasenform {
	if t, ok := s.blasenText(); ok {
		return t.Blasenform
	}
	return s.Stil.Blasenform
}

// SetzeBlasenform setzt die Form f für folgende Sprechblasen und ändert gewählte Sprechblasen (mehrere als einen
// Schritt). Liefert, ob sich das Dokument geändert hat; dieselbe Form ist kein Schritt.
func (s *Sitzung) SetzeBlasenform(f document.Blasenform) bool {
	if s.Zieht() || s.gesperrt() || int(f) >= len(document.Blasenformen) {
		return false
	}
	if s.stilMehrere() {
		return s.setzeMehrere(func(o document.Objekt) (document.Objekt, bool) {
			t, ok := o.(document.Text)
			if !ok || t.Spitze == nil {
				return o, false
			}
			t.Blasenform = f
			return t, true
		}, func(w Werkzeug) {
			if textWerkzeug(w) {
				s.aendereStil(w, func(st *Stil) { st.Blasenform = f })
			}
		})
	}
	t, ok := s.blasenText()
	if !ok {
		if textWerkzeug(s.Werkzeug) {
			s.aendereZielStil(func(st *Stil) { st.Blasenform = f })
		}
		return false
	}
	s.aendereZielStil(func(st *Stil) { st.Blasenform = f })
	if t.Blasenform == f {
		return false
	}
	t.Blasenform = f
	if s.zug == zugText { // in der Texteingabe Teil der Eingabe, wie SchalteSpitze
		_ = s.D.ZugSetze(t)
		return false
	}
	vor := s.D.Stand()
	ok = s.D.Ersetzen(t) == nil
	s.merkeAenderung(vor)
	return ok
}
