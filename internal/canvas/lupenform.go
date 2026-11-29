// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import "github.com/Andiministrator/schnapp/internal/document"

// Form der Lupe (ADR-0050 Punkt 9): Die rechte Leiste zeigt die der gewählten Lupe, sonst die des Werkzeugs; Setzen
// ändert eine gewählte Lupe als einen Rückgängig-Schritt und merkt die Wahl für folgende Lupen, wie die Strichart.

// lupenObjekt ist die Lupe, deren Form die Leiste zeigt: bei mehreren gewählten die Hauptauswahl oder die oberste
// gewählte Lupe, sonst die gewählte Lupe.
func (s *Sitzung) lupenObjekt() (document.Lupe, bool) {
	if s.stilMehrere() {
		o, ok := s.traeger(EigLupenform)
		l, ist := o.(document.Lupe)
		return l, ok && ist
	}
	o, ok := s.D.Objekt(s.Auswahl)
	if !ok {
		return document.Lupe{}, false
	}
	l, ist := o.(document.Lupe)
	return l, ist
}

// Lupenform liefert die Form, die die rechte Leiste zeigt.
func (s *Sitzung) Lupenform() document.Lupenform {
	if l, ok := s.lupenObjekt(); ok {
		return l.Form
	}
	return s.Stil.Lupenform
}

// SetzeLupenform setzt die Form f für folgende Lupen und ändert gewählte Lupen als einen Rückgängig-Schritt. Liefert,
// ob sich das Dokument geändert hat; dieselbe Form ist kein Schritt.
func (s *Sitzung) SetzeLupenform(f document.Lupenform) bool {
	if s.Zieht() || s.gesperrt() || int(f) >= len(document.Lupenformen) {
		return false
	}
	if s.stilMehrere() {
		return s.setzeMehrere(func(o document.Objekt) (document.Objekt, bool) {
			l, ok := o.(document.Lupe)
			l.Form = f
			return l, ok
		}, func(w Werkzeug) {
			if w == WerkzeugLupe {
				s.aendereStil(w, func(st *Stil) { st.Lupenform = f })
			}
		})
	}
	l, ok := s.lupenObjekt()
	if !ok {
		if s.Werkzeug == WerkzeugLupe {
			s.aendereZielStil(func(st *Stil) { st.Lupenform = f })
		}
		return false
	}
	s.aendereZielStil(func(st *Stil) { st.Lupenform = f })
	if l.Form == f {
		return false
	}
	l.Form = f
	vor := s.D.Stand()
	ok = s.D.Ersetzen(l) == nil
	s.merkeAenderung(vor)
	return ok
}
