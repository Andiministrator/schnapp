// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0059 Nachtrag 6 Punkt 5: Breite, Höhe, Hundertstel und Regler setzen die Skala; außerhalb der Grenzen bleibt sie.
func TestBildgroesseEntwurf(t *testing.T) {
	b := Bildgroesse{Grund: image.Pt(2880, 1800)}
	if !b.MitBreite(1920) || b.Ausgabe() != image.Pt(1920, 1200) || b.Skala.Text() != "66.67" {
		t.Fatalf("1920 breit: %v %s", b.Ausgabe(), b.Skala.Text())
	}
	if !b.MitHoehe(900) || b.Ausgabe() != image.Pt(1440, 900) || b.Skala != document.SkalaProzent(50) {
		t.Fatalf("900 hoch: %v %s", b.Ausgabe(), b.Skala.Text())
	}
	vor := b.Skala
	if b.MitBreite(287) || b.MitBreite(11521) || b.MitHundertstel(999) || b.MitHundertstel(40001) || b.Skala != vor {
		t.Errorf("außerhalb der Grenzen angenommen: %s", b.Skala.Text())
	}
	if !b.MitHundertstel(6665) || b.Hundertstel() != 6665 || b.Skala.Text() != "66.65" {
		t.Errorf("Hundertstel %d %s", b.Hundertstel(), b.Skala.Text())
	}
	b.MitReglerLage(0)
	if b.Skala != document.SkalaProzent(document.MinSkala) || b.ReglerLage() != 0 {
		t.Errorf("Regler links %s", b.Skala.Text())
	}
	b.MitReglerLage(1)
	if b.Skala != document.SkalaProzent(document.MaxSkala) || b.ReglerLage() != 1 {
		t.Errorf("Regler rechts %s", b.Skala.Text())
	}
	b.MitReglerLage((Bildgroesse{}).ReglerLage())
	if !b.Skala.Eins() {
		t.Errorf("Regler in der Mitte von 100 %%: %s", b.Skala.Text())
	}
	if _, ganz := b.Skala.Ganz(); !ganz {
		t.Error("Regler setzt keine ganzen Prozent")
	}
	// Begrenzt: 32768 breit auf 400 % passt nicht; die Ausgabe nennt die Grenze.
	g := Bildgroesse{Grund: image.Pt(30000, 100), Skala: document.SkalaProzent(400)}
	if !g.Begrenzt() || g.Ausgabe().X > document.MaxSeite {
		t.Errorf("Begrenzt %v %v", g.Begrenzt(), g.Ausgabe())
	}
	if (Bildgroesse{Grund: image.Pt(30, 20), Skala: document.SkalaProzent(400)}).Begrenzt() {
		t.Error("kleines Bild begrenzt")
	}
}

// Rand je Seite (ADR-0059 Nachtrag 6 Punkt 7): vorbelegt mit dem jetzigen Rand, eine weggeschnittene Seite ist nicht
// frei und bleibt; ein Schritt für Zuschnitt und Farbe, Rückgängig nimmt beides zurück.
func TestRandJeSeite(t *testing.T) {
	s, _, _ := sitzung(t) // 200 × 100
	j := s.RandJetzt()
	if j.Breite != [Seiten]int{} || j.Frei != [Seiten]bool{true, true, true, true} || j.Farbe.A != 0 {
		t.Fatalf("Ausgangslage %+v", j)
	}
	r := [Seiten]int{10, 20, 30, 40}
	if s.RandGroesse(r) != image.Pt(260, 140) || !s.RandMoeglich(r) {
		t.Fatalf("Größe %v", s.RandGroesse(r))
	}
	weiss := color.NRGBA{255, 255, 255, 255}
	if !s.SetzeRand(r, weiss) {
		t.Fatal("SetzeRand")
	}
	if z := s.D.Zuschnitt(); z != image.Rect(-40, -10, 220, 130) || s.D.Leinwand() != weiss || s.D.Groesse() != image.Pt(260, 140) {
		t.Fatalf("Zuschnitt %v, Farbe %v", z, s.D.Leinwand())
	}
	if j := s.RandJetzt(); j.Breite != r || j.Farbe != weiss {
		t.Errorf("RandJetzt %+v", j)
	}
	if s.SetzeRand(r, weiss) {
		t.Error("derselbe Rand ist ein Schritt")
	}
	if !s.Rueckgaengig() || s.D.HatRand() || s.D.Leinwand().A != 0 {
		t.Errorf("Rückgängig: Rand %v, Farbe %v", s.D.HatRand(), s.D.Leinwand())
	}
	if s.D.KannRueckgaengig() {
		t.Error("SetzeRand war mehr als ein Schritt")
	}
	// Nur die Farbe: kein neuer Zuschnitt, aber ein Schritt.
	if !s.SetzeRand([Seiten]int{}, weiss) || s.D.HatRand() || s.D.Leinwand() != weiss {
		t.Error("nur Farbe")
	}
	// Weggeschnittene Seite: links und oben ins Bild geschnitten.
	if err := s.D.SetzeZuschnitt(image.Rect(50, 20, 200, 100)); err != nil {
		t.Fatal(err)
	}
	j = s.RandJetzt()
	if j.Frei != [Seiten]bool{false, true, true, false} {
		t.Fatalf("frei %v", j.Frei)
	}
	if !s.SetzeRand([Seiten]int{99, 5, 6, 99}, weiss) || s.D.Zuschnitt() != image.Rect(50, 20, 205, 106) {
		t.Errorf("Zuschnitt mit weggeschnittenen Seiten %v", s.D.Zuschnitt())
	}
	// Grenzen: zu groß, negativ.
	if s.RandMoeglich([Seiten]int{0, document.MaxSeite, 0, 0}) || s.RandMoeglich([Seiten]int{0, -1, 0, 0}) {
		t.Error("Rand außerhalb der Grenzen möglich")
	}
	if s.SetzeRand([Seiten]int{0, document.MaxSeite, 0, 0}, weiss) {
		t.Error("zu großer Rand gesetzt")
	}
}

// Ein kleinerer Rand, der Beschriftungen verbirgt, meldet das wie „Ganzes Bild“ (F-1483).
func TestRandKleinerMeldetVerborgenes(t *testing.T) {
	s, _, _ := sitzung(t)
	if !s.SetzeRand([Seiten]int{0, 0, 0, 60}, color.NRGBA{}) {
		t.Fatal("Rand")
	}
	if _, err := s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(-50, 10), document.Pt(-20, 40)),
		Fuellung: color.NRGBA{A: 255}}); err != nil {
		t.Fatal(err)
	}
	if !s.SetzeRand([Seiten]int{}, color.NRGBA{}) {
		t.Fatal("Rand weg")
	}
	if m := s.NimmAnsichtMeldung(); m != AnsichtRandVerborgen || s.RandVerborgenNeu() != 1 {
		t.Errorf("Meldung %v, %d", m, s.RandVerborgenNeu())
	}
}

// Während eines Zugs oder ohne freie Seite geht der Dialog nicht.
func TestKannRandSetzen(t *testing.T) {
	s, _, _ := sitzung(t)
	if !s.KannRandSetzen() {
		t.Fatal("Ausgangslage")
	}
	s.Druecken(f(30, 30), TastePrimaer)
	if s.KannRandSetzen() || s.SetzeRand([Seiten]int{1, 1, 1, 1}, color.NRGBA{}) {
		t.Error("im Zug")
	}
	s.Loslassen(f(30, 30))
	if err := s.D.SetzeZuschnitt(image.Rect(10, 10, 190, 90)); err != nil {
		t.Fatal(err)
	}
	if s.KannRandSetzen() {
		t.Error("alle Seiten weggeschnitten")
	}
}
