// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"errors"
	"math"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Werkzeug Vieleck (ADR-0065 Punkt 3): Jeder Klick setzt eine Ecke (Ziehen statt Klicken setzt sie beim Loslassen).
// Die Form im Aufbau gehört der Sitzung, nicht dem Dokument: kein Rückgängig-Schritt, bis sie geschlossen ist; das
// Schließen (Doppelklick, Klick auf die erste Ecke, Enter, jeder bestätigende Weg über TextBestaetigen) ist genau einer.
// Esc verwirft, Rücktaste und Rückgängig nehmen die letzte Ecke weg (ADR-0065 Nachtrag 1).

// vieleckAufbau ist die Form im Aufbau: Ecken im Original, die Ecke des laufenden Drucks und der Zeiger (Gummilinie).
type vieleckAufbau struct {
	ecken    []document.Punkt
	druck    bool           // ein Druck läuft (zug == zugNeu): neu wird beim Loslassen eine Ecke
	neu      document.Punkt // Ecke des laufenden Drucks (Original)
	fenster  document.Punkt // Fensterpunkt des laufenden Drucks (Klick auf die erste Ecke)
	zeiger   document.Punkt // Fensterpunkt des Zeigers ohne Druck (Gummilinie)
	zeigerDa bool
}

// VieleckLaeuft meldet eine Form im Aufbau (mindestens eine Ecke oder ein laufender Druck).
func (s *Sitzung) VieleckLaeuft() bool { return len(s.vl.ecken) > 0 || s.vl.druck }

// VieleckEcken liefert die Zahl der gesetzten Ecken der Form im Aufbau (Fußzeile).
func (s *Sitzung) VieleckEcken() int { return len(s.vl.ecken) }

// vieleckPlatz ist die Zahl der Ecken, die ein neues Vieleck höchstens haben kann (MaxVieleckEcken, Gesamtgrenze mit
// den Freihand-Punkten).
func (s *Sitzung) vieleckPlatz() int { return min(document.MaxVieleckEcken, s.D.FreihandPlatz()) }

// vieleckEcke ist die Ecke zum Fensterpunkt p (Original): im sichtbaren Bild gehalten, mit Umschalt im 45°-Raster zur
// vorigen Ecke (in der Ansicht, entlang der Richtung gekürzt wie umschaltEnde), sonst eingerastet (Alt schaltet ab).
func (s *Sitzung) vieleckEcke(p document.Punkt) (document.Punkt, []Hilfslinie) {
	b := s.klemmeAnsicht(s.Abb.ZuAnsicht(p))
	if s.Umschalt && len(s.vl.ecken) > 0 {
		a := s.D.ZuAnsicht(s.vl.ecken[len(s.vl.ecken)-1])
		g := s.D.Groesse()
		e := Rasten45(a, b)
		d := e.Minus(a)
		t := math.Min(1, math.Min(platzAchse(d.X, a.X, float64(g.X)), platzAchse(d.Y, a.Y, float64(g.Y))))
		return s.D.ZuOriginal(s.klemmeAnsicht(a.Plus(d.Mal(max(0, t))))), nil
	}
	return s.rastePunkt(s.D.ZuOriginal(b), 0)
}

// vieleckDruck beginnt einen Druck mit dem Werkzeug Vieleck am Fensterpunkt p (beginneNeu): Die erste Ecke hebt eine
// Auswahl auf (die Griffe eines eben geschlossenen Vielecks stünden sonst über der neuen Form).
func (s *Sitzung) vieleckDruck(p document.Punkt) {
	if len(s.vl.ecken) == 0 {
		s.waehleNur(0)
	}
	s.zug, s.neuArt = zugNeu, WerkzeugVieleck
	s.vl.druck, s.vl.fenster = true, p
	s.vl.neu, _ = s.vieleckEcke(p)
}

// vieleckZiehen führt die Ecke des laufenden Drucks zum Fensterpunkt p (Ziehen statt Klicken).
func (s *Sitzung) vieleckZiehen(p document.Punkt) {
	s.vl.fenster = p
	s.vl.neu, s.linien = s.vieleckEcke(p)
}

// vieleckLoslassen setzt beim Loslassen die Ecke des Drucks; ein Klick auf die erste Ecke (FangWeite Fensterpixel)
// schließt die Form, sobald sie drei verschiedene Ecken hat.
func (s *Sitzung) vieleckLoslassen() {
	s.vl.druck = false
	if n := len(s.vl.ecken); n >= 3 {
		erste := s.Abb.ZuFenster(s.D.ZuAnsicht(s.vl.ecken[0]))
		if erste.Minus(s.vl.fenster).Laenge() <= FangWeite && document.VieleckFormGueltig(s.vl.ecken) {
			s.VieleckSchliessen()
			return
		}
	}
	if n := len(s.vl.ecken); n > 0 && s.vl.ecken[n-1] == s.vl.neu {
		return // dieselbe Ecke noch einmal (Doppelklick, Zittern): nur einmal
	}
	if len(s.vl.ecken) >= s.vieleckPlatz() {
		if len(s.vl.ecken) < document.MaxVieleckEcken {
			s.abgelehnt = AblehnungFreihand // die Gesamtgrenze der Punkte ist erreicht (ADR-0065 Punkt 1)
		}
		return
	}
	s.vl.ecken = append(s.vl.ecken, s.vl.neu)
}

// VieleckZeiger setzt den Zeigerort der Gummilinie (Fensterpunkt; nil: Zeiger nicht über der Leinwand).
func (s *Sitzung) VieleckZeiger(p *document.Punkt) {
	if p == nil {
		s.vl.zeigerDa = false
		return
	}
	s.vl.zeiger, s.vl.zeigerDa = *p, true
}

// VieleckEntwurf liefert die Form im Aufbau zum Zeichnen: die gesetzten Ecken, dazu die Ecke des laufenden Drucks bzw.
// der Zeigerort (Gummilinie), mit dem Stil des Werkzeugs. erste ist die Zahl der gesetzten Ecken (der Rest ist die
// Gummilinie). ok ist false ohne Form im Aufbau.
func (s *Sitzung) VieleckEntwurf() (v document.Vieleck, gesetzt int, ok bool) {
	if !s.VieleckLaeuft() || s.Werkzeug != WerkzeugVieleck {
		return document.Vieleck{}, 0, false
	}
	pts := append([]document.Punkt(nil), s.vl.ecken...)
	switch {
	case s.vl.druck:
		pts = append(pts, s.vl.neu)
	case s.vl.zeigerDa && s.imBild(s.vl.zeiger):
		q, _ := s.vieleckEcke(s.vl.zeiger)
		pts = append(pts, q)
	}
	v = document.Vieleck{Strich: s.Stil.strich(), Fuellung: s.Stil.Fuellung, Ecken: &pts}
	return s.mitStilSchatten(v).(document.Vieleck), len(s.vl.ecken), true
}

// VieleckSchliessen schließt die Form im Aufbau als ein Rückgängig-Schritt und wählt sie aus (Doppelklick, Enter, Klick
// auf die erste Ecke). Ohne drei verschiedene Ecken abseits einer Geraden geschieht nichts (false). Ist ihr Rahmen in der Ansicht kleiner
// als MinObjekt Fensterpixel, wird sie verworfen wie ein zu kleiner Kasten.
func (s *Sitzung) VieleckSchliessen() bool {
	if s.gesperrt() || s.vl.druck || !document.VieleckFormGueltig(s.vl.ecken) {
		return false
	}
	pts := document.VieleckOhneDoppel(s.vl.ecken)
	s.vl = vieleckAufbau{zeiger: s.vl.zeiger, zeigerDa: s.vl.zeigerDa}
	h := document.VieleckHuelle(pts)
	a, b := s.Abb.ZuFenster(s.D.ZuAnsicht(h.Min)), s.Abb.ZuFenster(s.D.ZuAnsicht(h.Max))
	if math.Abs(b.X-a.X) < MinObjekt && math.Abs(b.Y-a.Y) < MinObjekt {
		return true // zu klein: verworfen, die Form ist trotzdem beendet
	}
	v := s.mitStilSchatten(document.NeuesVieleck(pts, s.Stil.strich(), s.Stil.Fuellung))
	if !s.D.ObjektSichtbar(v) {
		return true // ganz im Verborgenen (Zuschnitt, Streifen): nicht anlegen (ADR-0065 Nachtrag 2, F-1467)
	}
	vor := s.D.Stand()
	id, err := s.D.Hinzufuegen(v)
	s.merkeAenderung(vor)
	switch {
	case errors.Is(err, document.ErrFreihandVoll):
		s.abgelehnt = AblehnungFreihand
	case err == nil:
		s.waehleNur(id)
	}
	return true
}

// VieleckUebernehmen beendet eine Form im Aufbau auf einem bestätigenden Weg (TextBestaetigen: Werkzeugwechsel,
// Speichern, Kopieren): mit drei verschiedenen Ecken wird sie geschlossen, sonst verworfen. Liefert, ob eine lief.
func (s *Sitzung) VieleckUebernehmen() bool {
	if !s.VieleckLaeuft() || s.vl.druck || s.gesperrt() {
		return false
	}
	if !s.VieleckSchliessen() {
		s.VieleckVerwerfen()
	}
	return true
}

// VieleckVerwerfen verwirft die Form im Aufbau (Esc).
func (s *Sitzung) VieleckVerwerfen() bool {
	if !s.VieleckLaeuft() || s.gesperrt() {
		return false
	}
	if s.vl.druck && s.zug == zugNeu {
		s.zug = keinZug
	}
	s.vl = vieleckAufbau{zeiger: s.vl.zeiger, zeigerDa: s.vl.zeigerDa}
	return true
}

// VieleckZurueck nimmt die letzte Ecke der Form im Aufbau weg (Rücktaste, Rückgängig); ohne Ecken endet der Aufbau.
func (s *Sitzung) VieleckZurueck() bool {
	if len(s.vl.ecken) == 0 || s.vl.druck || s.gesperrt() {
		return false
	}
	s.vl.ecken = s.vl.ecken[:len(s.vl.ecken)-1]
	return true
}
