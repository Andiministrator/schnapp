// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// F-1483 (Entscheidung Andi 05.12.2026: (b)): „Ganzes Bild“ nimmt den Rand weg; liegen dort Beschriftungen, nennt die
// Meldung den Weg zurück („Rand hinzufügen“) statt des Zuschnitts. Ohne Rand bleibt die gewohnte Meldung.
func TestGanzesBildMeldetBeschriftungImRand(t *testing.T) {
	s, _, _ := sitzung(t) // 200×100
	if !s.ErweitereRand() {
		t.Fatal("Rand nicht erweitert")
	}
	if _, err := s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(-9, 40), document.Pt(-2, 48)),
		Fuellung: color.NRGBA{A: 255}}); err != nil {
		t.Fatal(err)
	}
	if !s.HebeZuschnittAuf() {
		t.Fatal("Ganzes Bild ging nicht")
	}
	if m := s.NimmAnsichtMeldung(); m != AnsichtRandVerborgen {
		t.Errorf("Meldung %v, erwartet AnsichtRandVerborgen", m)
	}
	if n := s.VerborgeneObjekte(); n != 1 {
		t.Errorf("%d verborgen, erwartet 1", n)
	}
	// Rand ohne Beschriftung darin: keine Meldung.
	s2, _, _ := sitzung(t)
	if !s2.ErweitereRand() || !s2.HebeZuschnittAuf() {
		t.Fatal("Vorlauf ohne Beschriftung")
	}
	if m := s2.NimmAnsichtMeldung(); m != AnsichtKeine {
		t.Errorf("ohne Beschriftung im Rand: Meldung %v", m)
	}
}
