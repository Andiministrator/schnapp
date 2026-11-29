// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0053: Ein Spotlight dunkelt außerhalb seines Umrisses das ganze Bild ab und lässt innen alles, wie es ist.

var spotHalb = color.NRGBA{A: 128}

func spotGrau(t *testing.T, c color.NRGBA, wo string) {
	t.Helper()
	if c.R < 120 || c.R > 135 {
		t.Errorf("%s: %v, soll halb abgedunkelt", wo, c)
	}
}

func TestSpotlightDunkeltAussenAb(t *testing.T) {
	for _, fall := range []struct {
		name string
		k    document.Kasten
	}{
		{"rechteck", document.Kasten{Bereich: document.R(document.Pt(100, 60), document.Pt(200, 140))}},
		{"abgerundet", document.Kasten{Bereich: document.R(document.Pt(100, 60), document.Pt(200, 140)), Eckradius: 16}},
		{"ellipse", document.Kasten{Bereich: document.R(document.Pt(100, 60), document.Pt(200, 140)), Form: document.FormEllipse}},
	} {
		k := fall.k
		k.Aussen, k.Fuellung = true, spotHalb
		d := weissesDokument(t, 300, 200)
		hinzu(t, d, k)
		b := bild(t, d)
		if c := b.NRGBAAt(150, 100); c != (color.NRGBA{255, 255, 255, 255}) {
			t.Errorf("%s: Mitte %v, soll unberührt", fall.name, c)
		}
		for _, p := range [][2]int{{0, 0}, {299, 199}, {50, 100}, {250, 100}, {150, 30}, {150, 170}} {
			spotGrau(t, b.NRGBAAt(p[0], p[1]), fall.name)
		}
		ecke := b.NRGBAAt(102, 62) // innen am Rechteck, außerhalb der Rundung bzw. des Ovals
		if fall.name == "rechteck" {
			if ecke.R != 255 {
				t.Errorf("rechteck: Ecke innen %v", ecke)
			}
		} else {
			spotGrau(t, ecke, fall.name+" Ecke")
		}
	}
}

// Der helle Bereich folgt dem Bild über eine Naht: Liegt er rechts von einem Streifen, rückt er mit nach links; links
// und rechts der Naht ist der Rest abgedunkelt (ADR-0053 Punkt 3).
func TestSpotlightUeberNaht(t *testing.T) {
	d := weissesDokument(t, 400, 200)
	hinzu(t, d, document.Kasten{Bereich: document.R(document.Pt(250, 60), document.Pt(350, 140)), Aussen: true, Fuellung: spotHalb})
	if err := d.SetzeStreifen([]document.Streifen{{Von: 100, Bis: 200}}); err != nil {
		t.Fatal(err)
	}
	b := bild(t, d)
	if b.Bounds().Dx() != 300 {
		t.Fatalf("Breite %d", b.Bounds().Dx())
	}
	if c := b.NRGBAAt(200, 100); c.R != 255 { // Original x 300
		t.Errorf("Mitte des hellen Bereichs nach der Naht %v", c)
	}
	spotGrau(t, b.NRGBAAt(50, 100), "links der Naht")
	spotGrau(t, b.NRGBAAt(280, 100), "rechts vom Bereich")
}

// Ein Spotlight, dessen heller Bereich ganz außerhalb des Zuschnitts liegt, dunkelt das ganze sichtbare Bild ab
// (Reichweite = ganze Ebene, ADR-0053 Punkt 4); der Rand wird gezeichnet wie beim Kasten.
func TestSpotlightBereichAusserhalbUndRand(t *testing.T) {
	d := weissesDokument(t, 300, 200)
	hinzu(t, d, document.Kasten{Bereich: document.R(document.Pt(250, 150), document.Pt(290, 190)), Aussen: true,
		Fuellung: spotHalb, Strich: document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 4}})
	if err := d.SetzeZuschnitt(image.Rect(0, 0, 200, 120)); err != nil {
		t.Fatal(err)
	}
	b := bild(t, d)
	spotGrau(t, b.NRGBAAt(100, 60), "Mitte des Zuschnitts")
	d2 := weissesDokument(t, 300, 200)
	hinzu(t, d2, document.Kasten{Bereich: document.R(document.Pt(100, 60), document.Pt(200, 140)), Aussen: true,
		Fuellung: spotHalb, Strich: document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 4}})
	b2 := bild(t, d2)
	if c := b2.NRGBAAt(100, 100); c.R != 200 || c.G != 0 {
		t.Errorf("Rand %v", c)
	}
	if c := b2.NRGBAAt(150, 100); c.R != 255 {
		t.Errorf("innen %v", c)
	}
}

// Mit Deckkraft der Ebene unter 100 % entsteht das Spotlight in einem Zwischenbild über das ganze Bild, nicht nur um
// den Bereich (ADR-0053 Punkt 4): Auch die Ecken des Bilds sind abgedunkelt, halb so stark.
func TestSpotlightMitDeckkraftUeberallAbgedunkelt(t *testing.T) {
	d := weissesDokument(t, 300, 200)
	k := document.Kasten{Bereich: document.R(document.Pt(100, 60), document.Pt(200, 140)), Aussen: true,
		Fuellung: color.NRGBA{A: 255}}
	k.Ebene = k.Ebene.MitDeckkraft(50)
	hinzu(t, d, k)
	b := bild(t, d)
	for _, p := range [][2]int{{0, 0}, {299, 199}, {10, 190}, {290, 5}} {
		spotGrau(t, b.NRGBAAt(p[0], p[1]), "Ecke")
	}
	if c := b.NRGBAAt(150, 100); c.R != 255 {
		t.Errorf("innen %v", c)
	}
}

// ADR-0053 Nachtrag 1 (F-1104): Ein Schatten an einem Spotlight wirkt nicht — das Bild gleicht dem ohne Schatten,
// ohne hellen Saum am Bildrand.
func TestSpotlightOhneSchatten(t *testing.T) {
	mk := func(schatten bool) *image.NRGBA {
		d := weissesDokument(t, 300, 200)
		k := document.Kasten{Bereich: document.R(document.Pt(100, 60), document.Pt(200, 140)), Aussen: true, Fuellung: spotHalb}
		if schatten {
			k.Ebene.Schatten = document.StandardSchatten(1)
		}
		hinzu(t, d, k)
		return bild(t, d)
	}
	a, b := mk(false), mk(true)
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			t.Fatalf("Byte %d: ohne Schatten %d, mit %d", i, a.Pix[i], b.Pix[i])
		}
	}
}
