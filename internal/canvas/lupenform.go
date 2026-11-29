// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import "github.com/Andiministrator/schnapp/internal/document"

// Form der Lupe (ADR-0050 Punkt 9) und des Spotlights (ADR-0053 Punkt 7): Die rechte Leiste zeigt die des gewählten
// Objekts, sonst die des Werkzeugs; Setzen ändert gewählte Objekte als einen Rückgängig-Schritt und merkt die Wahl für
// folgende, wie die Strichart.

// formObjekt ist das Objekt, dessen Form die Leiste zeigt (Lupe oder Spotlight): bei mehreren gewählten die
// Hauptauswahl oder das oberste gewählte mit Form, sonst das gewählte.
func (s *Sitzung) formObjekt() (document.Objekt, bool) {
	if s.stilMehrere() {
		return s.traeger(EigLupenform)
	}
	o, ok := s.D.Objekt(s.Auswahl)
	if !ok {
		return nil, false
	}
	_, hat := objektForm(o)
	return o, hat
}

// objektForm ist die Form von o, wenn es eine Lupe oder ein Spotlight ist.
func objektForm(o document.Objekt) (document.Lupenform, bool) {
	switch v := o.(type) {
	case document.Lupe:
		return v.Form, true
	case document.Kasten:
		if v.Aussen {
			return document.SpotlightForm(v), true
		}
	}
	return document.LupeRechteck, false
}

// mitForm liefert o mit der Form f (Lupe oder Spotlight; false: o hat keine solche Form).
func mitForm(o document.Objekt, f document.Lupenform) (document.Objekt, bool) {
	switch v := o.(type) {
	case document.Lupe:
		v.Form = f
		return v, true
	case document.Kasten:
		if v.Aussen {
			return document.MitSpotlightForm(v, f), true
		}
	}
	return o, false
}

// Lupenform liefert die Form, die die rechte Leiste zeigt.
func (s *Sitzung) Lupenform() document.Lupenform {
	if o, ok := s.formObjekt(); ok {
		if f, ok := objektForm(o); ok {
			return f
		}
	}
	return s.Stil.Lupenform
}

// SetzeLupenform setzt die Form f für folgende Lupen bzw. Spotlights und ändert gewählte als einen Rückgängig-Schritt.
// Liefert, ob sich das Dokument geändert hat; dieselbe Form ist kein Schritt.
func (s *Sitzung) SetzeLupenform(f document.Lupenform) bool {
	if s.Zieht() || s.gesperrt() || int(f) >= len(document.Lupenformen) {
		return false
	}
	if s.stilMehrere() {
		return s.setzeMehrere(func(o document.Objekt) (document.Objekt, bool) {
			return mitForm(o, f)
		}, func(w Werkzeug) {
			if formWerkzeug(w) {
				s.aendereStil(w, func(st *Stil) { st.Lupenform = f })
			}
		})
	}
	o, ok := s.formObjekt()
	if !ok {
		if formWerkzeug(s.Werkzeug) {
			s.aendereZielStil(func(st *Stil) { st.Lupenform = f })
		}
		return false
	}
	s.aendereZielStil(func(st *Stil) { st.Lupenform = f })
	if alt, _ := objektForm(o); alt == f {
		return false
	}
	neu, _ := mitForm(o, f)
	vor := s.D.Stand()
	ok = s.D.Ersetzen(neu) == nil
	s.merkeAenderung(vor)
	return ok
}
