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
	if s.NimmVerpixelnErsetzt() {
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
	if l, ok := s.D.SchwaerzungenImVerlauf(); !ok || len(l) != 1 || l[0].Art != (document.Schwaerzung{Weich: WeichSigma(s.D, l[0].Bereich)}) {
		t.Errorf("Schwärzungen im Verlauf: %+v", l)
	}
	if n := schritte(t, s); n != 1 {
		t.Errorf("%d Rückgängig-Schritte, want 1", n)
	}
	s = verlaufSitzung(t)
	s.SetzeWerkzeug(WerkzeugWeichzeichnen)
	zieh(s, f(100, 10), f(106, 90)) // 6 px breit: zu schmal, aber über MinObjekt
	if !s.NimmVerpixelnErsetzt() {
		t.Error("schmaler Bereich nicht als ersetzt gemeldet")
	}
	if c := s.D.Original().NRGBAAt(103, 50); c != Schwaerzfarbe {
		t.Errorf("schmaler Bereich nicht geschwärzt: %v", c)
	}
}

// ADR-0058 Punkt 3: σ = max(6 · Faktor, kürzere Seite / 6), höchstens MaxWeich; Faktor nach der Bildgröße.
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
		{klein, image.Rect(0, 0, 100, 60), 10},
		{klein, image.Rect(0, 0, 400, 300), 50},
		{gross, image.Rect(0, 0, 100, 20), 12},
		{gross, image.Rect(0, 0, 3840, 2160), document.MaxWeich},
	} {
		if g := WeichSigma(f.d, f.r); g != f.want {
			t.Errorf("%v auf %v: σ %d, want %d", f.r, f.d.OriginalGroesse(), g, f.want)
		}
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
		SchwaerzWeich:   {Weich: WeichGrund},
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
