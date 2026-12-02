// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

// Kästchen „Feste Breite“ der rechten Leiste (ADR-0021 Nachtrag 30 Punkt 5): Es gilt dem Text in der Eingabe, sonst
// dem gewählten, wie der Schalter „Spitze“ (spitzeText).

// FesteBreite liefert die feste Breite des gewählten Texts in Pixeln des Originals und ob er ein Textfeld ist.
func (s *Sitzung) FesteBreite() (float64, bool) {
	t, ok := s.spitzeText()
	if !ok || t.BreiteGrenze <= 0 {
		return 0, false
	}
	return t.BreiteGrenze, true
}

// KannFesteBreite meldet, ob das Kästchen wirkt.
func (s *Sitzung) KannFesteBreite() bool { return s.KannSpitze() }

// SchalteFesteBreite macht den gewählten Text zum Textfeld mit der Breite seines Blocks (längste Zeile, mindestens ein
// Schriftgrad) oder wieder zu freiem Text. Ein Rückgängig-Schritt; in der Texteingabe gehört es zur Eingabe. Liefert,
// ob sich das Dokument geändert hat.
func (s *Sitzung) SchalteFesteBreite() bool {
	t, ok := s.spitzeText()
	if !ok || s.Zieht() || s.gesperrt() {
		return false
	}
	if t.BreiteGrenze > 0 {
		t.BreiteGrenze = 0
	} else {
		t.BreiteGrenze = max(t.FeldBreite(), t.Schriftgrad)
	}
	if s.zug == zugText {
		_ = s.D.ZugSetze(t)
		return false
	}
	vor := s.D.Stand()
	ok = s.D.Ersetzen(t) == nil
	s.merkeAenderung(vor)
	return ok
}
