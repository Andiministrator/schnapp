// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import "github.com/Andiministrator/schnapp/internal/document"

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

// SchalteFesteBreite macht den gewählten Text zum Textfeld mit der Breite seines Blocks (startBreite) oder wieder zu
// freiem Text. Ein Rückgängig-Schritt; in der Texteingabe gehört es zur Eingabe. Liefert,
// ob sich das Dokument geändert hat.
func (s *Sitzung) SchalteFesteBreite() bool {
	t, ok := s.spitzeText()
	if !ok || s.Zieht() || s.gesperrt() {
		return false
	}
	if t.BreiteGrenze > 0 {
		t.BreiteGrenze = 0
	} else {
		t.BreiteGrenze = s.startBreite(t)
	}
	if s.zug == zugText {
		_ = s.zugSetzeText(t) // gedreht bleibt die Ecke des Schilds schon in der Eingabe stehen (F-1398)
		return false
	}
	vor := s.D.Stand()
	ok = s.ersetze(t) == nil
	s.merkeAenderung(vor)
	return ok
}

// FeldStartGrade ist die Breite eines Textfelds in Schriftgraden, die das Kästchen einem leeren oder kurzen Text gibt
// (F-1298, ADR-0021 Nachtrag 30 Punkt 11).
const FeldStartGrade = 10

// startBreite ist die Breite, die das Kästchen „Fixed width“ setzt: die längste Zeile, mindestens FeldStartGrade
// Schriftgrade, aber nicht über den rechten Rand des sichtbaren Bilds hinaus; nie unter einem Schriftgrad.
func (s *Sitzung) startBreite(t document.Text) float64 {
	b := max(t.FeldBreite(), FeldStartGrade*t.Schriftgrad)
	if t.FeldBreite() < b { // nur die Verbreiterung wird begrenzt, ein langer Text behält seine Breite
		f := s.Bildflaeche()
		rand := s.D.ZuOriginal(document.Pt(float64(f.Max.X), s.D.ZuAnsicht(t.Ort).Y)).X - t.Ort.X
		b = max(t.FeldBreite(), min(b, rand))
	}
	return max(b, t.Schriftgrad)
}
