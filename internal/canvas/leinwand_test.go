// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0059 Punkt 3: „Add margin“ erweitert um ein Zehntel der kürzeren Seite (mindestens RandMin), ein Schritt.
func TestErweitereRand(t *testing.T) {
	s, _, _ := sitzung(t)
	if s.KannLeinwandWechseln() {
		t.Error("Leinwandfarbe ohne Rand wählbar")
	}
	if RandSchritt(s.D) != 10 { // 200×100: 100/10
		t.Fatalf("RandSchritt %d", RandSchritt(s.D))
	}
	stand := s.BildAenderung()
	if !s.KannRandErweitern() || !s.ErweitereRand() {
		t.Fatal("Rand nicht erweitert")
	}
	if z := s.D.Zuschnitt(); z != image.Rect(-10, -10, 210, 110) {
		t.Errorf("Zuschnitt %v", z)
	}
	if s.BildAenderung() == stand || s.D.Groesse() != image.Pt(220, 120) {
		t.Errorf("Bild nicht neu: %d, Größe %v", s.BildAenderung(), s.D.Groesse())
	}
	if !s.Rueckgaengig() || s.D.HatRand() {
		t.Errorf("Rückgängig: %v", s.D.Zuschnitt())
	}
	// Kleines Bild: mindestens RandMin.
	d, _ := document.Neu(image.NewNRGBA(image.Rect(0, 0, 30, 20)))
	if RandSchritt(d) != RandMin {
		t.Errorf("RandSchritt kleines Bild %d", RandSchritt(d))
	}
}

// Eine weggeschnittene Seite bekommt keinen Rand; sind alle weggeschnitten, ist „Add margin“ grau.
func TestErweitereRandLaesstZuschnitt(t *testing.T) {
	s, _, _ := sitzung(t)
	if err := s.D.SetzeZuschnitt(image.Rect(20, 0, 200, 100)); err != nil {
		t.Fatal(err)
	}
	if !s.ErweitereRand() {
		t.Fatal("Rand nicht erweitert")
	}
	if z := s.D.Zuschnitt(); z != image.Rect(20, -10, 210, 110) {
		t.Errorf("Zuschnitt %v", z)
	}
	if err := s.D.SetzeZuschnitt(image.Rect(1, 1, 199, 99)); err != nil {
		t.Fatal(err)
	}
	if s.KannRandErweitern() || s.ErweitereRand() {
		t.Error("Rand trotz ringsum weggeschnittener Seiten")
	}
}

// An der Grenze der Ansicht kürzt „Add margin“ den Schritt, statt nichts zu tun.
func TestErweitereRandAnDerGrenze(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, document.MaxSeite-6, 40)))
	if err != nil {
		t.Fatal(err)
	}
	s := NeueSitzung(d)
	s.SetzeFenster(image.Pt(800, 600))
	if !s.ErweitereRand() {
		t.Fatal("Rand nicht erweitert")
	}
	if z := s.D.Zuschnitt(); z.Dx() != document.MaxSeite || z.Min.X != -3 {
		t.Errorf("Zuschnitt %v", z)
	}
	if s.KannRandErweitern() {
		t.Error("über der Grenze noch erweiterbar")
	}
}

// ADR-0059 Punkt 3: „Canvas“ reihum durchsichtig → weiß → schwarz; Rückgängig baut das Bild neu.
func TestWechsleLeinwand(t *testing.T) {
	s, _, _ := sitzung(t)
	if _, ok := s.WechsleLeinwand(); ok {
		t.Error("ohne Rand gewechselt")
	}
	s.ErweitereRand()
	for i, soll := range []color.NRGBA{Leinwandfarben[1], Leinwandfarben[2], Leinwandfarben[0]} {
		stand := s.BildAenderung()
		if c, ok := s.WechsleLeinwand(); !ok || c != soll || s.D.Leinwand() != soll {
			t.Errorf("Schritt %d: %v %v", i, c, ok)
		}
		if s.BildAenderung() == stand {
			t.Errorf("Schritt %d: Bild nicht neu", i)
		}
	}
	stand := s.BildAenderung()
	if !s.Rueckgaengig() || s.D.Leinwand() != Leinwandfarben[2] || s.BildAenderung() == stand {
		t.Errorf("Rückgängig: %v, Bild %d", s.D.Leinwand(), s.BildAenderung())
	}
	if NaechsteLeinwand(color.NRGBA{1, 2, 3, 255}) != Leinwandfarben[0] {
		t.Error("fremde Farbe führt nicht auf die erste")
	}
}

// ADR-0059 Punkt 5: Die Pipette liest im Rand die Leinwandfarbe; durchsichtig bleibt ohne Wirkung.
func TestPipetteImRand(t *testing.T) {
	s, _, _ := sitzung(t)
	s.ErweitereRand()
	s.SetzeWerkzeug(WerkzeugKasten)
	vorher := s.AktuelleFarbe()
	s.SchaltePipette()
	s.Druecken(s.Abb.ZuFenster(document.Pt(3, 3)), TastePrimaer)
	if s.AktuelleFarbe() != vorher || s.PipetteLaeuft() {
		t.Errorf("durchsichtiger Rand: %v, Pipette %v", s.AktuelleFarbe(), s.PipetteLaeuft())
	}
	s.WechsleLeinwand() // weiß
	s.SchaltePipette()
	s.Druecken(s.Abb.ZuFenster(document.Pt(3, 3)), TastePrimaer)
	if c := s.AktuelleFarbe(); c != Leinwandfarben[1] {
		t.Errorf("weißer Rand: %v", c)
	}
}

// ADR-0059 Punkt 3: Beim Zuschneiden zeigt die Vollansicht den Rand; ein Griff verkleinert ihn, zieht aber nicht über
// die Vollansicht hinaus. „Ganzes Bild“ nimmt ihn zurück.
func TestZuschneidenMitRand(t *testing.T) {
	s, _, _ := sitzung(t)
	s.ErweitereRand() // (-10,-10)-(210,110)
	s.SetzeWerkzeug(WerkzeugZuschneiden)
	if f := s.Bildflaeche(); f != image.Rect(0, 0, 220, 120) {
		t.Fatalf("Bildfläche %v", f)
	}
	if r := s.Raender(); len(r) != 4 {
		t.Errorf("Raender %v", r)
	}
	kante := s.Abb.ZuFenster(document.Pt(220, 60))
	s.Druecken(kante, TastePrimaer)
	ziel := s.Abb.ZuFenster(document.Pt(215, 60))
	s.Ziehen(ziel)
	s.Loslassen(ziel)
	if z := s.D.Zuschnitt(); z != image.Rect(-10, -10, 205, 110) {
		t.Errorf("Rand verkleinert: %v", z)
	}
	// Über die Vollansicht hinaus: geklemmt, kein neuer Rand.
	kante = s.Abb.ZuFenster(document.Pt(215, 60))
	s.Druecken(kante, TastePrimaer)
	ziel = s.Abb.ZuFenster(document.Pt(400, 60))
	s.Ziehen(ziel)
	s.Loslassen(ziel)
	if z := s.D.Zuschnitt(); z.Max.X > 210 {
		t.Errorf("über die Vollansicht gezogen: %v", z)
	}
	// Links ins Bild geschnitten, oben Rand: Die Bereiche des Rands liegen um VollVersatz verschoben.
	if err := s.D.SetzeZuschnitt(image.Rect(10, -6, 200, 100)); err != nil {
		t.Fatal(err)
	}
	if v := s.D.VollVersatz(); v != image.Pt(10, 0) {
		t.Fatalf("VollVersatz %v", v)
	}
	if r := s.Raender(); len(r) != 1 || r[0] != image.Rect(-10, 0, 190, 6) {
		t.Errorf("Raender beim Zuschneiden %v", r)
	}
	s.SetzeWerkzeug(WerkzeugAuswahl)
	if r := s.Raender(); len(r) != 1 || r[0] != image.Rect(0, 0, 190, 6) {
		t.Errorf("Raender der Ansicht %v", r)
	}
	s.SetzeWerkzeug(WerkzeugZuschneiden)
	if !s.HebeZuschnittAuf() || s.D.HatRand() || s.D.Zuschnitt() != image.Rect(0, 0, 200, 100) {
		t.Errorf("Ganzes Bild: %v", s.D.Zuschnitt())
	}
}
