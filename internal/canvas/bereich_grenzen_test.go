// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

// Ränder des Werkzeugs Bereich (ADR-0063 Nachtrag 2, F-1406, F-1407, F-1409): pixelgenaues Schwärzen, Sperre, Rand der
// Leinwand, Griffe, Objektgrenze und keine Wiederholung derselben Handlung.

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

var bereichGrau = color.NRGBA{R: 0xEE, G: 0xEE, B: 0xEE, A: 0xFF}

// pruefeSchwarz verlangt schwarze Pixel an innen und unveränderte an aussen (Koordinaten des Ansichtsbilds).
func pruefeSchwarz(t *testing.T, s *Sitzung, innen, aussen []image.Point) {
	t.Helper()
	bild := s.D.Ansichtsbild()
	for _, p := range innen {
		if c := bild.NRGBAAt(p.X, p.Y); c != (color.NRGBA{A: 0xFF}) {
			t.Errorf("Pixel %v im Bereich %v, schwarz erwartet", p, c)
		}
	}
	for _, p := range aussen {
		if c := bild.NRGBAAt(p.X, p.Y); c != bereichGrau {
			t.Errorf("Pixel %v außerhalb %v, unverändert erwartet", p, c)
		}
	}
}

// [S] Schwärzen deckt jedes angeschnittene Pixel an allen vier Kanten (nach außen gerundet) und nichts daneben, auch
// in einem zugeschnittenen Dokument (Ansicht ≠ Original).
func TestBereichSchwaerzenPixelgenau(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(8.4, 8.6), document.Pt(51.3, 61.2)) // Pixel 8..52 × 8..62
	if g := s.BereichSchwaerzen(SchwaerzSchwarz); g != BereichGeht {
		t.Fatalf("Grund %v", g)
	}
	pruefeSchwarz(t, s,
		[]image.Point{{8, 8}, {51, 8}, {8, 61}, {51, 61}, {30, 8}, {8, 30}, {51, 30}, {30, 61}},
		[]image.Point{{7, 30}, {52, 30}, {30, 7}, {30, 62}, {7, 7}, {52, 62}})

	s = bereichSitzung(t, 100, 80)
	if err := s.D.SetzeZuschnitt(image.Rect(5, 5, 100, 80)); err != nil {
		t.Fatal(err)
	}
	ziehe(s, document.Pt(3.4, 3.6), document.Pt(46.3, 56.2)) // Ansicht 3..47 × 3..57
	if g := s.BereichSchwaerzen(SchwaerzSchwarz); g != BereichGeht {
		t.Fatalf("zugeschnitten: Grund %v", g)
	}
	pruefeSchwarz(t, s,
		[]image.Point{{3, 3}, {46, 3}, {3, 56}, {46, 56}},
		[]image.Point{{2, 30}, {47, 30}, {30, 2}, {30, 57}})
}

// Während Speichern oder Laden (das Bearbeiten ruht) schwärzt, schneidet und deckt nichts am Bereich, und der Grund ist
// die Sperre, nicht „kein Bereich“ (F-1409: die Oberfläche sagt es).
func TestBereichGesperrt(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(10, 10), document.Pt(50, 50))
	b, _ := s.Bereich()
	s.SetzeRuhe(true)
	st := s.D.Stand()
	if g := s.BereichSchwaerzen(SchwaerzSchwarz); g != BereichGesperrt {
		t.Errorf("Schwärzen: Grund %v", g)
	}
	if g := s.BereichAbdeckenGrund(); g != BereichGesperrt {
		t.Errorf("Abdecken: Grund %v", g)
	}
	if _, g := s.BereichAbdecken(b, ""); g != BereichGesperrt {
		t.Errorf("Abdecken direkt: Grund %v", g)
	}
	if s.KannBereichZuschneiden() || s.BereichZuschneiden() {
		t.Error("Zuschneiden trotz Sperre")
	}
	if s.D.Stand() != st || len(s.D.Objekte()) != 0 {
		t.Error("trotz Sperre geändert")
	}
	s.SetzeRuhe(false)
	if g := s.BereichSchwaerzenGrund(SchwaerzSchwarz); g != BereichGeht {
		t.Errorf("nach der Sperre: %v", g)
	}
}

// Schwärzen meldet der Leinwand neue Pixel (BildAenderung), sonst zeigte sie das Ungeschwärzte weiter.
func TestBereichSchwaerzenMeldetBild(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(10, 10), document.Pt(50, 50))
	vor := s.BildAenderung()
	s.BereichSchwaerzen(SchwaerzMosaik)
	if s.BildAenderung() == vor {
		t.Error("keine Bildänderung gemeldet")
	}
}

// Ein Bereich ganz im Rand der Leinwand: nichts zu schwärzen, nichts zuzuschneiden; reicht er ins Bild, geht beides.
func TestBereichImRand(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	if err := s.D.SetzeZuschnitt(image.Rect(-30, 0, 100, 80)); err != nil { // 30 px Rand links
		t.Fatal(err)
	}
	ziehe(s, document.Pt(2, 2), document.Pt(25, 60))
	if !s.BereichSteht() {
		t.Fatal("kein Bereich im Rand")
	}
	if g := s.BereichSchwaerzenGrund(SchwaerzSchwarz); g != BereichOhneBild {
		t.Errorf("Schwärzen im Rand: %v", g)
	}
	if s.KannBereichZuschneiden() {
		t.Error("Zuschneiden im Rand angeboten")
	}
	s.BereichVerwerfen()
	ziehe(s, document.Pt(20, 2), document.Pt(50, 60))
	if g := s.BereichSchwaerzenGrund(SchwaerzSchwarz); g != BereichGeht || !s.KannBereichZuschneiden() {
		t.Errorf("ins Bild reichend: %v, Zuschneiden %v", g, s.KannBereichZuschneiden())
	}
}

// Die Form wechselt nicht mitten im Zug.
func TestBereichFormNichtImZug(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	s.Druecken(document.Pt(10, 10), TastePrimaer)
	s.Ziehen(document.Pt(40, 40))
	if s.SetzeBereichForm(BereichEllipse) || s.BereichFormJetzt() != BereichRechteck {
		t.Error("Form im Zug gewechselt")
	}
	s.Loslassen(document.Pt(40, 40))
	if b, _ := s.Bereich(); b.Form != BereichRechteck {
		t.Errorf("Form %v", b.Form)
	}
}

// Jeder der acht Griffe zieht genau seine Kanten.
func TestBereichAlleGriffe(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	d := document.Pt(5, 7)
	for _, f := range []struct {
		name string
		p    document.Punkt
		soll document.Rechteck
	}{
		{"NW", document.Pt(20, 20), rechteck(25, 27, 60, 50)},
		{"N", document.Pt(40, 20), rechteck(20, 27, 60, 50)},
		{"NO", document.Pt(60, 20), rechteck(20, 27, 65, 50)},
		{"O", document.Pt(60, 35), rechteck(20, 20, 65, 50)},
		{"SO", document.Pt(60, 50), rechteck(20, 20, 65, 57)},
		{"S", document.Pt(40, 50), rechteck(20, 20, 60, 57)},
		{"SW", document.Pt(20, 50), rechteck(25, 20, 60, 57)},
		{"W", document.Pt(20, 35), rechteck(25, 20, 60, 50)},
	} {
		s.BereichVerwerfen()
		ziehe(s, document.Pt(20, 20), document.Pt(60, 50))
		ziehe(s, f.p, f.p.Plus(d))
		if b, _ := s.Bereich(); b.Rahmen != f.soll {
			t.Errorf("Griff %s: %+v, Soll %+v", f.name, b.Rahmen, f.soll)
		}
	}
}

// An der Grenze der Objekte deckt nichts mehr ab, und der Grund sagt es vorab (Ausschneiden prüft ihn vor dem Kopieren).
func TestBereichAbdeckenGrenze(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	objs := make([]document.Objekt, document.MaxObjekte)
	for i := range objs {
		objs[i] = document.Kasten{Bereich: rechteck(1, 1, 2, 2), Fuellung: color.NRGBA{A: 0xFF}}
	}
	if _, err := s.D.HinzufuegenMehrere(objs); err != nil {
		t.Fatal(err)
	}
	ziehe(s, document.Pt(10, 10), document.Pt(50, 50))
	b, _ := s.Bereich()
	if g := s.BereichAbdeckenGrund(); g != BereichVoll {
		t.Errorf("Grund %v, BereichVoll erwartet", g)
	}
	if _, g := s.BereichAbdecken(b, ""); g != BereichVoll || len(s.D.Objekte()) != document.MaxObjekte {
		t.Errorf("Abdecken: %v, %d Objekte", g, len(s.D.Objekte()))
	}
}

// F-1406: Dieselbe Handlung am selben Bereich bei unverändertem Stand geschieht nicht zweimal (Tastenwiederholung);
// eine andere Art, ein geänderter Bereich oder Rückgängig geben sie frei.
func TestBereichKeineWiederholung(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(10, 10), document.Pt(50, 50))
	b, _ := s.Bereich()
	if _, g := s.BereichAbdecken(b, ""); g != BereichGeht {
		t.Fatalf("erstes Abdecken: %v", g)
	}
	if g := s.BereichAbdeckenGrund(); g != BereichSchonGetan {
		t.Errorf("Grund nach dem Abdecken %v", g)
	}
	if _, g := s.BereichAbdecken(b, ""); g != BereichSchonGetan || len(s.D.Objekte()) != 1 {
		t.Errorf("zweites Abdecken: %v, %d Objekte", g, len(s.D.Objekte()))
	}
	s.Rueckgaengig()
	if _, g := s.BereichAbdecken(b, ""); g != BereichGeht || len(s.D.Objekte()) != 1 {
		t.Errorf("nach Rückgängig: %v, %d Objekte", g, len(s.D.Objekte()))
	}
	ziehe(s, document.Pt(30, 30), document.Pt(35, 32)) // verschieben
	b2, _ := s.Bereich()
	if b2.Gleich(b) {
		t.Fatal("nicht verschoben")
	}
	if _, g := s.BereichAbdecken(b2, ""); g != BereichGeht || len(s.D.Objekte()) != 2 {
		t.Errorf("verschobener Bereich: %v, %d Objekte", g, len(s.D.Objekte()))
	}

	for _, art := range []SchwaerzArt{SchwaerzSchwarz, SchwaerzMosaik, SchwaerzWeich} {
		s := bereichSitzung(t, 100, 80)
		ziehe(s, document.Pt(10, 10), document.Pt(50, 50))
		if g := s.BereichSchwaerzen(art); g != BereichGeht {
			t.Fatalf("Art %v: %v", art, g)
		}
		st := s.D.Stand()
		if g := s.BereichSchwaerzen(art); g != BereichSchonGetan || s.D.Stand() != st {
			t.Errorf("Art %v zweimal: %v, Stand geändert %v", art, g, s.D.Stand() != st)
		}
		if g := s.BereichSchwaerzenGrund(art); g != BereichSchonGetan {
			t.Errorf("Art %v: Grund %v", art, g)
		}
		anders := SchwaerzArt((int(art) + 1) % 3)
		if g := s.BereichSchwaerzenGrund(anders); g != BereichGeht {
			t.Errorf("andere Art %v nach %v: %v", anders, art, g)
		}
		s.Rueckgaengig()
		if g := s.BereichSchwaerzen(art); g != BereichGeht {
			t.Errorf("Art %v nach Rückgängig: %v", art, g)
		}
	}
}
