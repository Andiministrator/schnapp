// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"testing"
)

// ADR-0059 Nachtrag 3 Punkt 5: Stufen in beide Richtungen, Zwischenwerte springen auf die nächste Stufe, an den Enden
// nichts.
func TestNaechsteSkala(t *testing.T) {
	for _, f := range []struct {
		p, dir, soll int
		ok           bool
	}{
		{100, -1, 75, true}, {100, 1, 150, true}, {25, -1, 25, false}, {400, 1, 400, false},
		{80, -1, 75, true}, {80, 1, 100, true}, {10, 1, 25, true}, {10, -1, 10, false},
		{33, 1, 50, true}, {67, -1, 50, true},
	} {
		if p, ok := NaechsteSkala(f.p, f.dir); p != f.soll || ok != f.ok {
			t.Errorf("NaechsteSkala(%d, %d) = %d %v, erwartet %d %v", f.p, f.dir, p, ok, f.soll, f.ok)
		}
	}
}

// Skaliere ist je ein Rückgängig-Schritt, macht die Sitzung ungesichert, ändert die Ansicht nicht; die Fußzeile nennt
// die Ausgabegröße nur bei einer anderen Skala.
func TestSkaliere(t *testing.T) {
	s, _, _ := sitzung(t)
	if s.KannSkalieren(0) {
		t.Error("„Original size“ bei 100 % an")
	}
	if feldBild(s).Ausgabe != (image.Point{}) {
		t.Error("Ausgabe im Feld bei 100 %")
	}
	if !s.Skaliere(-1) || s.D.Skala() != 75 || !s.Ungesichert() || s.D.Groesse() != image.Pt(200, 100) {
		t.Fatalf("kleiner: %d %v", s.D.Skala(), s.D.Groesse())
	}
	if a := feldBild(s).Ausgabe; a != image.Pt(150, 75) {
		t.Errorf("Feld Ausgabe %v", a)
	}
	if !s.Skaliere(-1) || !s.Skaliere(-1) || !s.Skaliere(-1) || !s.Skaliere(-1) || s.D.Skala() != 25 {
		t.Fatalf("bis 25: %d", s.D.Skala())
	}
	if s.KannSkalieren(-1) || s.Skaliere(-1) {
		t.Error("unter 25 %")
	}
	if !s.Skaliere(0) || s.D.Skala() != 100 {
		t.Errorf("Original: %d", s.D.Skala())
	}
	if !s.Rueckgaengig() || s.D.Skala() != 25 {
		t.Errorf("Rückgängig: %d", s.D.Skala())
	}
	if p, a := s.Ausgabe(); p != 25 || a != image.Pt(50, 25) {
		t.Errorf("Ausgabe %d %v", p, a)
	}
	// Während eines Zugs grau (wie „Add margin“).
	s.Druecken(f(30, 30), TastePrimaer)
	if !s.Zieht() || s.KannSkalieren(1) || s.Skaliere(1) {
		t.Errorf("im Zug skaliert: zieht %v", s.Zieht())
	}
	s.Loslassen(f(30, 30))
	for range 9 {
		s.Skaliere(1)
	}
	if s.D.Skala() != 400 || s.KannSkalieren(1) {
		t.Errorf("bis 400: %d", s.D.Skala())
	}
}

func feldBild(s *Sitzung) FussFeld {
	for _, f := range s.FussFelder(nil) {
		if f.Art == FeldBild {
			return f
		}
	}
	return FussFeld{}
}

// Wie bei der Kantenform: Eine Skalierung nach einem gescheiterten Speichern hebt die Verwerfen-Marke auf, sonst
// verlöre das nächste Schließen die neue Skala still.
func TestSkaliereHebtVerwerfenMarkeAuf(t *testing.T) {
	s, _, _ := sitzung(t)
	s.verwerfen, s.verwerfenBei = true, s.D.Stand()
	if !s.Skaliere(-1) || s.verwerfen {
		t.Errorf("Verwerfen-Marke nach dem Skalieren: %v", s.verwerfen)
	}
}
