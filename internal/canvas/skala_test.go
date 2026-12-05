// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// SetzeSkala ist je ein Rückgängig-Schritt, macht die Sitzung ungesichert, ändert die Ansicht nicht; die Fußzeile nennt
// die Ausgabegröße nur bei einer anderen Skala (ADR-0059 Nachtrag 3 Punkt 5, Nachtrag 6).
func TestSetzeSkala(t *testing.T) {
	s, _, _ := sitzung(t)
	if s.KannSkalaSetzen(document.Skala{}) {
		t.Error("„Original size“ bei 100 % an")
	}
	if feldBild(s).Ausgabe != (image.Point{}) {
		t.Error("Ausgabe im Feld bei 100 %")
	}
	if !s.SetzeSkala(document.SkalaProzent(75)) || s.D.Skala() != document.SkalaProzent(75) || !s.Ungesichert() ||
		s.D.Groesse() != image.Pt(200, 100) {
		t.Fatalf("75 %%: %v %v", s.D.Skala(), s.D.Groesse())
	}
	if a := feldBild(s).Ausgabe; a != image.Pt(150, 75) {
		t.Errorf("Feld Ausgabe %v", a)
	}
	if s.SetzeSkala(document.SkalaProzent(75)) {
		t.Error("dieselbe Skala noch einmal ist ein Schritt")
	}
	for _, p := range []int{9, 401} {
		if s.KannSkalaSetzen(document.SkalaProzent(p)) || s.SetzeSkala(document.SkalaProzent(p)) {
			t.Errorf("%d %% angenommen", p)
		}
	}
	if !s.SetzeSkala(document.Skala{}) || !s.D.Skala().Eins() {
		t.Errorf("Original: %v", s.D.Skala())
	}
	if !s.Rueckgaengig() || s.D.Skala() != document.SkalaProzent(75) {
		t.Errorf("Rückgängig: %v", s.D.Skala())
	}
	if p, a := s.Ausgabe(); p != document.SkalaProzent(75) || a != image.Pt(150, 75) {
		t.Errorf("Ausgabe %v %v", p, a)
	}
	// Während eines Zugs grau (wie „Add margin“).
	s.Druecken(f(30, 30), TastePrimaer)
	if !s.Zieht() || s.KannSkalieren() || s.SetzeSkala(document.SkalaProzent(50)) {
		t.Errorf("im Zug skaliert: zieht %v", s.Zieht())
	}
	s.Loslassen(f(30, 30))
}

// Gängige Größen (ADR-0059 Nachtrag 6 Punkt 6): Eine Breite trifft die Ausgabe genau; außerhalb 10 bis 400 % gibt es
// keine Skala.
func TestSkalaVonVorschlag(t *testing.T) {
	s, _, _ := sitzung(t) // 200 × 100
	for _, f := range []struct {
		v      Groessenvorschlag
		ok     bool
		breite int
	}{
		{Groessenvorschlag{Breite: 800}, true, 800},
		{Groessenvorschlag{Breite: 1024}, false, 0}, // 512 %
		{Groessenvorschlag{Breite: 150}, true, 150},
		{Groessenvorschlag{Breite: 19}, false, 0}, // 9,5 %
		{Groessenvorschlag{Prozent: 50}, true, 100},
	} {
		sk, ok := s.SkalaVon(f.v)
		if ok != f.ok {
			t.Errorf("%+v: ok %v", f.v, ok)
			continue
		}
		if ok && document.AusgabeGroesseVon(s.D.EffektGroesse(), sk).X != f.breite {
			t.Errorf("%+v: Breite %d", f.v, document.AusgabeGroesseVon(s.D.EffektGroesse(), sk).X)
		}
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
	if !s.SetzeSkala(document.SkalaProzent(50)) || s.verwerfen {
		t.Errorf("Verwerfen-Marke nach dem Skalieren: %v", s.verwerfen)
	}
}
