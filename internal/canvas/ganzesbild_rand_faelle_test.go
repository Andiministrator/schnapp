// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Sitzungs-Kritik 05.12.2026 abends zu F-1483 (SK-3, Fälle a bis d). Sollwerte nach ADR-0059 Nachtrag 5:
// Wer durch „Ganzes Bild“ oder Zuschneiden eine Beschriftung im Rand verliert, bekommt den Weg zurück genannt.

func randKasten(t *testing.T, s *Sitzung, x0, y0, x1, y1 float64) int {
	t.Helper()
	id, err := s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(x0, y0), document.Pt(x1, y1)),
		Fuellung: color.NRGBA{A: 255}})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// SK-4: „Ganzes Bild“ holt eine weggeschnittene Beschriftung zurück und verbirgt zugleich eine im Rand. Die Zahl der
// verborgenen bleibt gleich (1 → 1); gemeldet werden muss trotzdem.
func TestGanzesBildTauschtVerborgeneImRand(t *testing.T) {
	s, _, _ := sitzung(t)                                                   // 200×100, Kasten 10..50, Pfeil 100..180
	if err := s.D.SetzeZuschnitt(image.Rect(60, 0, 200, 100)); err != nil { // Kasten weggeschnitten
		t.Fatal(err)
	}
	if !s.ErweitereRand() { // Rand oben, rechts, unten (links ist Zuschnitt)
		t.Fatal("Rand nicht erweitert")
	}
	if z := s.D.Zuschnitt(); z.Max.X <= 200 || z.Min.X != 60 {
		t.Fatalf("Vorlauf: Zuschnitt %v", z)
	}
	randKasten(t, s, 202, 40, 208, 48) // im rechten Rand
	if n := s.VerborgeneObjekte(); n != 1 {
		t.Fatalf("Vorlauf: %d verborgen, erwartet 1", n)
	}
	s.NimmAnsichtMeldung()
	if !s.HebeZuschnittAuf() {
		t.Fatal("Ganzes Bild ging nicht")
	}
	if n := s.VerborgeneObjekte(); n != 1 {
		t.Fatalf("%d verborgen, erwartet 1 (die im Rand)", n)
	}
	if m := s.NimmAnsichtMeldung(); m != AnsichtRandVerborgen {
		t.Errorf("Meldung %v, erwartet AnsichtRandVerborgen (%v): eine Beschriftung im Rand ist neu verborgen", m, AnsichtRandVerborgen)
	}
}

// SK-5: Zuschneiden nimmt den Rand samt Beschriftung weg. Die Meldung AnsichtVerborgen verspricht die Rückkehr, „wenn
// Zuschnitt oder Stauchung entfallen“ — nach „Ganzes Bild“ ist sie aber weiter verborgen. Soll: schon das Zuschneiden
// meldet AnsichtRandVerborgen.
func TestZuschneidenNimmtRandMitBeschriftungWeg(t *testing.T) {
	s, _, _ := sitzung(t)
	if !s.ErweitereRand() {
		t.Fatal("Rand nicht erweitert")
	}
	rand := -s.D.Zuschnitt().Min.X
	randKasten(t, s, -9, 40, -2, 48) // im linken Rand
	s.NimmAnsichtMeldung()
	g := s.D.Groesse()
	s.zuschneidenAnwenden(document.R(document.Pt(float64(rand), 0), document.Pt(float64(g.X), float64(g.Y)))) // linken Rand weg
	if n := s.VerborgeneObjekte(); n != 1 {
		t.Fatalf("Vorlauf: %d verborgen nach dem Zuschneiden (Zuschnitt %v)", n, s.D.Zuschnitt())
	}
	m := s.NimmAnsichtMeldung()
	if !s.HebeZuschnittAuf() {
		t.Fatal("Ganzes Bild ging nicht")
	}
	if n := s.VerborgeneObjekte(); n != 1 {
		t.Fatalf("nach Ganzes Bild %d verborgen, erwartet 1", n)
	}
	if m != AnsichtRandVerborgen {
		t.Errorf("Zuschneiden meldete %v; die Beschriftung kehrt mit „Ganzes Bild“ nicht zurück, Soll AnsichtRandVerborgen (%v)",
			m, AnsichtRandVerborgen)
	}
	if m2 := s.NimmAnsichtMeldung(); m2 != AnsichtKeine {
		t.Errorf("Ganzes Bild danach meldet %v, erwartet keine Meldung (nichts neu verborgen)", m2)
	}
}

// SK-6: Der Rand war zwei Schritte breit, die Beschriftung liegt im äußeren. Nach „Ganzes Bild“ holt ein „Rand
// hinzufügen“ sie nicht zurück; die Meldung verspricht es. Soll hier: nach so vielen Schritten wie vorher (2) ist sie
// wieder sichtbar — und der Test hält fest, dass einer nicht reicht (Meldetext anpassen oder Rand in alter Breite).
func TestRandMehrmalsHolt(t *testing.T) {
	s, _, _ := sitzung(t)
	if !s.ErweitereRand() || !s.ErweitereRand() {
		t.Fatal("Rand nicht zweimal erweitert")
	}
	z := s.D.Zuschnitt()
	randKasten(t, s, float64(z.Min.X)+1, 40, float64(z.Min.X)+6, 48) // ganz außen links
	if !s.HebeZuschnittAuf() {
		t.Fatal("Ganzes Bild ging nicht")
	}
	if m := s.NimmAnsichtMeldung(); m != AnsichtRandVerborgen {
		t.Fatalf("Meldung %v", m)
	}
	// Ein Schritt reicht nicht (der Rand war zwei breit): die Meldung sagt „bei Bedarf mehrmals“; nach zwei ist sie da.
	if !s.ErweitereRand() || s.VerborgeneObjekte() != 1 {
		t.Fatalf("nach einem Schritt: %d verborgen, erwartet 1", s.VerborgeneObjekte())
	}
	if !s.ErweitereRand() {
		t.Fatal("zweites Rand hinzufügen ging nicht")
	}
	if n := s.VerborgeneObjekte(); n != 0 {
		t.Errorf("nach zwei Schritten noch %d verborgen (Zuschnitt %v, vorher %v)", n, s.D.Zuschnitt(), z)
	}
}

// SK-7: Die Zahl in der Meldung ist die aller verborgenen, nicht die der Beschriftungen im Rand.
func TestRandMeldungZaehltNurRand(t *testing.T) {
	s, _, _ := sitzung(t)
	if err := s.D.SetzeAnsicht(image.Rect(0, 0, 200, 100), []document.Streifen{{Von: 90, Bis: 190}}); err != nil { // Pfeil im Streifen
		t.Fatal(err)
	}
	if n := s.VerborgeneObjekte(); n != 1 {
		t.Fatalf("Vorlauf: %d verborgen im Streifen", n)
	}
	if !s.ErweitereRand() {
		t.Fatal("Rand nicht erweitert")
	}
	randKasten(t, s, -9, 40, -2, 48)
	if !s.HebeZuschnittAuf() {
		t.Fatal("Ganzes Bild ging nicht")
	}
	if m := s.NimmAnsichtMeldung(); m != AnsichtRandVerborgen {
		t.Fatalf("Meldung %v", m)
	}
	// Der Editor setzt RandVerborgenNeu() in „%d annotations in the margin are now hidden“ ein.
	if n := s.RandVerborgenNeu(); n != 1 {
		t.Errorf("die Meldung nennt %d Beschriftungen „im Rand“, dort liegt 1 (die andere steckt im Streifen)", n)
	}
}
