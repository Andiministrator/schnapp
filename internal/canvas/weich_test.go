// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0058 Punkt 1: Weichzeichnen ist ein Werkzeug wie Verpixeln — Rahmen, Pixel im Bereich geglättet, außerhalb
// nichts, kein Objekt, ein Rückgängig-Schritt, Hinweis in der Leiste; zu schmal wird geschwärzt und gemeldet.
func TestWeichzeichnenWerkzeug(t *testing.T) {
	s := verlaufSitzung(t)
	vorher := s.D.Original()
	if !s.SetzeWerkzeug(WerkzeugWeichzeichnen) {
		t.Fatal("Werkzeug")
	}
	if h := s.Seitenleiste().Hinweis; h != SeitenHinweisWeich {
		t.Errorf("Hinweis der Leiste %v, want SeitenHinweisWeich", h)
	}
	zieh(s, f(20, 20), f(80, 60))
	if _, ok := s.NimmErsetzt(); ok {
		t.Error("großer Bereich als zu schmal gemeldet")
	}
	if len(s.D.Objekte()) != 0 || !s.D.Geschwaerzt() || s.BildAenderung() != 1 {
		t.Error("Weichzeichnen ist keine Schwärzung ohne Objekt")
	}
	o := s.D.Original()
	geaendert := 0
	for y := 0; y < 100; y++ {
		for x := 0; x < 200; x++ {
			innen := x >= 20 && x < 80 && y >= 20 && y < 60
			anders := o.NRGBAAt(x, y) != vorher.NRGBAAt(x, y)
			if anders && !innen {
				t.Fatalf("Pixel (%d,%d) außerhalb geändert", x, y)
			}
			if anders {
				geaendert++
			}
		}
	}
	if geaendert < 60*40/2 { // der Verlauf mit x^y ist unruhig: geglättet ändert sich fast jedes Pixel
		t.Errorf("nur %d Pixel geändert", geaendert)
	}
	// Die Art im Verlauf ist Weichzeichnen mit σ nach WeichSigma, kein Mosaik.
	if l, ok := s.D.SchwaerzungenImVerlauf(); !ok || len(l) != 1 || l[0].Art != (document.Schwaerzung{Weich: WeichSigma(s.D, l[0].Bereich.Size())}) {
		t.Errorf("Schwärzungen im Verlauf: %+v", l)
	}
	if n := schritte(t, s); n != 1 {
		t.Errorf("%d Rückgängig-Schritte, want 1", n)
	}
	s = verlaufSitzung(t)
	s.SetzeWerkzeug(WerkzeugWeichzeichnen)
	zieh(s, f(100, 10), f(106, 90)) // 6 px breit: zu schmal, aber über MinObjekt
	if a, ok := s.NimmErsetzt(); !ok || a != SchwaerzWeich {
		t.Error("schmaler Bereich nicht als ersetzt gemeldet")
	}
	if c := s.D.Original().NRGBAAt(103, 50); c != Schwaerzfarbe {
		t.Errorf("schmaler Bereich nicht geschwärzt: %v", c)
	}
}

// ADR-0058 Punkt 3 mit Nachtrag 1: σ = max(6 · Faktor, kürzere Seite / 4), höchstens MaxWeich; Faktor nach der
// Größe des Originals.
func TestWeichSigma(t *testing.T) {
	klein, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 400, 300)))
	if err != nil {
		t.Fatal(err)
	}
	gross, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 3840, 2160)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []struct {
		d    *document.Dokument
		r    image.Rectangle
		want int
	}{
		{klein, image.Rect(0, 0, 100, 20), 6},
		{klein, image.Rect(0, 0, 100, 60), 15},
		{klein, image.Rect(0, 0, 400, 200), 50},
		{klein, image.Rect(0, 0, 400, 300), document.MaxWeich},
		{gross, image.Rect(0, 0, 100, 20), 12},
		{gross, image.Rect(0, 0, 3840, 2160), document.MaxWeich},
	} {
		if g := WeichSigma(f.d, f.r.Size()); g != f.want {
			t.Errorf("%v auf %v: σ %d, want %d", f.r, f.d.OriginalGroesse(), g, f.want)
		}
	}
	// F-1197: Ein Zuschnitt ändert die Pixeldichte nicht — auf einen kleinen Ausschnitt zugeschnitten bleibt der
	// Faktor des 4K-Originals (vorher halbierte sich σ).
	if err := gross.SetzeZuschnitt(image.Rect(100, 100, 700, 300)); err != nil {
		t.Fatal(err)
	}
	if g := WeichSigma(gross, image.Pt(100, 20)); g != 12 {
		t.Errorf("4K zugeschnitten: σ %d, want 12", g)
	}
}

// F-1198: Über einer Naht zählt für σ nur, was man sieht; der Bereich im Original reicht über den Streifen, die Art
// nimmt die kürzere Seite der Ansicht. Ein Rahmen genau MinBlock breit wird noch weichgezeichnet (F-1201).
func TestSchwaerzBereichWeichUeberNaht(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 400, 300)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeStreifen([]document.Streifen{{Zeilen: true, Von: 100, Bis: 200}}); err != nil {
		t.Fatal(err)
	}
	px, sw, ersatz, ok := SchwaerzBereich(d, document.R(document.Pt(50, 80), document.Pt(350, 120)), SchwaerzWeich)
	if !ok || ersatz || px != image.Rect(50, 80, 350, 220) || sw.Weich != 40/WeichTeiler {
		t.Errorf("über der Naht: %v %+v ersatz %v", px, sw, ersatz)
	}
	_, sw, ersatz, _ = SchwaerzBereich(d, document.R(document.Pt(10, 10), document.Pt(10+document.MinBlock, 50)), SchwaerzWeich)
	if ersatz || sw.Weich == 0 {
		t.Errorf("genau MinBlock breit: %+v ersatz %v", sw, ersatz)
	}
}

// SchwaerzBereich wählt je Art die Schwärzung; Weichzeichnen nie mit Block oder Farbe.
func TestSchwaerzBereichArten(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 200, 100)))
	if err != nil {
		t.Fatal(err)
	}
	r := document.R(document.Pt(10, 10), document.Pt(70, 50))
	for art, want := range map[SchwaerzArt]document.Schwaerzung{
		SchwaerzSchwarz: {Farbe: Schwaerzfarbe},
		SchwaerzMosaik:  {Block: VerpixelnBlock, Mosaik: VerpixelnMosaik},
		SchwaerzWeich:   {Weich: 40 / WeichTeiler},
	} {
		_, sw, ersatz, ok := SchwaerzBereich(d, r, art)
		if !ok || ersatz || sw != want {
			t.Errorf("Art %d: %+v ersatz %v ok %v, want %+v", art, sw, ersatz, ok, want)
		}
	}
	if _, sw, ersatz, _ := SchwaerzBereich(d, document.R(document.Pt(10, 10), document.Pt(15, 50)), SchwaerzWeich); !ersatz ||
		sw != (document.Schwaerzung{Farbe: Schwaerzfarbe}) {
		t.Errorf("schmal: %+v ersatz %v", sw, ersatz)
	}
}

// F-1210 (Sitzungskritik Q-5): Die Mindestgröße gilt am Sichtbaren — ein in der Ansicht 5 Pixel schmaler Rahmen über
// einem verborgenen Spaltenstreifen ist im Original breiter, wird aber geschwärzt.
func TestSchwaerzBereichWeichMindestAmSichtbaren(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 200, 100)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeStreifen([]document.Streifen{{Zeilen: false, Von: 50, Bis: 90}}); err != nil {
		t.Fatal(err)
	}
	px, sw, ersatz, ok := SchwaerzBereich(d, document.R(document.Pt(48, 10), document.Pt(53, 60)), SchwaerzWeich)
	if !ok || px.Dx() < document.MinBlock || !ersatz || sw.Weich != 0 {
		t.Errorf("schmal über der Naht: %v %+v ersatz %v", px, sw, ersatz)
	}
}

// F-1215 (Kritik 0cdf621 R-3): Auch das Mosaik misst die Mindestgröße am Sichtbaren — derselbe schmale Rahmen über der
// Naht wird geschwärzt.
func TestSchwaerzBereichMosaikMindestAmSichtbaren(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 200, 100)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeStreifen([]document.Streifen{{Zeilen: false, Von: 50, Bis: 90}}); err != nil {
		t.Fatal(err)
	}
	_, sw, ersatz, ok := SchwaerzBereich(d, document.R(document.Pt(48, 10), document.Pt(53, 60)), SchwaerzMosaik)
	if !ok || !ersatz || sw.Block != 0 {
		t.Errorf("Mosaik schmal über der Naht: %+v ersatz %v", sw, ersatz)
	}
}
