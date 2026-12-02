// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// TestFarbzielArt: Die Farbziele heißen nach dem Objekt der Farbwahl, sonst nach dem Werkzeug; verschiedene gewählte
// und Werkzeuge ohne Farbe haben keine Art (ADR-0021 Nachtrag 29 Punkt 2).
func TestFarbzielArt(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 300, 100)))
	if err != nil {
		t.Fatal(err)
	}
	s := NeueSitzung(d)
	s.SetzeFenster(image.Pt(348, 148))
	plus := func(o document.Objekt) int {
		t.Helper()
		id, err := s.D.Hinzufuegen(o)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	s.SetzeWerkzeug(WerkzeugEllipse)
	if w, ok := s.FarbzielArt(); !ok || w != WerkzeugEllipse {
		t.Errorf("Werkzeug Ellipse: %v %v", w, ok)
	}
	s.SetzeWerkzeug(WerkzeugSchwaerzen)
	if _, ok := s.FarbzielArt(); ok {
		t.Error("Schwärzen hat eine Art")
	}
	s.SetzeWerkzeug(WerkzeugAuswahl)
	if _, ok := s.FarbzielArt(); ok {
		t.Error("Auswählen ohne Objekt hat eine Art")
	}
	rot := color.NRGBA{R: 255, A: 255}
	k := plus(document.Kasten{Bereich: document.R(document.Pt(10, 10), document.Pt(30, 30)), Strich: document.Strich{Farbe: rot, Breite: 2}})
	n := plus(document.Nummer{Mitte: document.Pt(60, 50), Wert: 1, Radius: 8, Farbe: rot})
	k2 := plus(document.Kasten{Bereich: document.R(document.Pt(100, 10), document.Pt(130, 30)), Strich: document.Strich{Farbe: rot, Breite: 2}})
	s.Auswahl = k
	if w, ok := s.FarbzielArt(); !ok || w != WerkzeugKasten {
		t.Errorf("Kasten gewählt: %v %v", w, ok)
	}
	s.SchalteGewaehlt(n)
	if _, ok := s.FarbzielArt(); ok {
		t.Error("Kasten und Nummer gewählt: gemeinsame Art")
	}
	s.SchalteGewaehlt(n)
	s.SchalteGewaehlt(k2)
	if s.AnzahlGewaehlt() != 2 {
		t.Fatalf("Vorbedingung: %d gewählt", s.AnzahlGewaehlt())
	}
	if w, ok := s.FarbzielArt(); !ok || w != WerkzeugKasten {
		t.Errorf("zwei Kästen gewählt: %v %v", w, ok)
	}
}
