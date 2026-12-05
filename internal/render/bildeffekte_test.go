// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

var (
	effektBlau  = color.NRGBA{R: 20, G: 60, B: 200, A: 255}
	effektRot   = color.NRGBA{R: 200, A: 255}
	effektGrund = color.NRGBA{R: 240, G: 240, B: 240, A: 255}
)

// effektDok ist ein einfarbiges, deckendes 60×40-Bild mit den Effekten e.
func effektDok(t *testing.T, e document.Bildeffekte) *document.Dokument {
	t.Helper()
	b := image.NewNRGBA(image.Rect(0, 0, 60, 40))
	for i := 0; i < len(b.Pix); i += 4 {
		b.Pix[i], b.Pix[i+1], b.Pix[i+2], b.Pix[i+3] = effektGrund.R, effektGrund.G, effektGrund.B, effektGrund.A
	}
	d, err := document.Neu(b)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeBildeffekte(e); err != nil {
		t.Fatal(err)
	}
	return d
}

func bildVon(t *testing.T, d *document.Dokument) *image.NRGBA {
	t.Helper()
	b, err := Bild(d)
	if err != nil {
		t.Fatal(err)
	}
	if b.Bounds() != (image.Rectangle{Max: d.AusgabeGroesse()}) {
		t.Fatalf("Fläche %v, Ausgabe %v", b.Bounds(), d.AusgabeGroesse())
	}
	return b
}

// ADR-0060 Punkt 2: Der Rahmen liegt außen, die Ansicht bleibt unverändert am Versatz.
func TestBildRahmen(t *testing.T) {
	d := effektDok(t, document.Bildeffekte{Rahmen: 5, RahmenFarbe: effektRot})
	b := bildVon(t, d)
	if b.Bounds().Size() != image.Pt(70, 50) {
		t.Fatalf("Größe %v", b.Bounds().Size())
	}
	for _, p := range []image.Point{{0, 0}, {4, 25}, {69, 49}, {30, 4}, {65, 45}} {
		if c := b.NRGBAAt(p.X, p.Y); c != effektRot {
			t.Errorf("Rahmen bei %v: %v", p, c)
		}
	}
	for _, p := range []image.Point{{5, 5}, {64, 44}, {35, 25}} {
		if c := b.NRGBAAt(p.X, p.Y); c != effektGrund {
			t.Errorf("Bild bei %v: %v", p, c)
		}
	}
}

// Ecken allein ändern die Größe nicht, die Ecke wird durchsichtig, die Mitte der Kante bleibt.
func TestBildEcken(t *testing.T) {
	d := effektDok(t, document.Bildeffekte{Ecken: 10})
	b := bildVon(t, d)
	if b.Bounds().Size() != d.Groesse() {
		t.Fatalf("Größe %v", b.Bounds().Size())
	}
	for _, p := range []image.Point{{0, 0}, {59, 0}, {0, 39}, {59, 39}} {
		if c := b.NRGBAAt(p.X, p.Y); c.A != 0 {
			t.Errorf("Ecke %v: %v", p, c)
		}
	}
	if c := b.NRGBAAt(1, 4); c.A == 0 || c.A == 255 || c.R != effektGrund.R {
		t.Errorf("Kante der Rundung %v", c)
	}
	if c := b.NRGBAAt(30, 0); c != effektGrund {
		t.Errorf("gerade Kante %v", c)
	}
}

// Mit Rahmen hat die äußere Kontur den Radius, die innere Radius − Rahmen; an der inneren Kante decken Bild und
// Rahmen zusammen das Pixel ganz (getrennte Anteile, keine Fuge).
func TestBildEckenMitRahmen(t *testing.T) {
	d := effektDok(t, document.Bildeffekte{Rahmen: 4, RahmenFarbe: effektBlau, Ecken: 12})
	b := bildVon(t, d)
	if c := b.NRGBAAt(0, 0); c.A != 0 {
		t.Errorf("äußere Ecke %v", c)
	}
	// Ansicht (1, 3) liegt bei (5, 7): innere Rundung mit Radius 8 — Bild teilweise, Rest Rahmen, zusammen deckend.
	c := b.NRGBAAt(5, 7)
	if c.A != 255 || c.B == effektGrund.B || c.B == effektBlau.B {
		t.Errorf("Fuge an der inneren Kante %v", c)
	}
	if c := b.NRGBAAt(4+8, 4+8); c != effektGrund {
		t.Errorf("innen hinter der Rundung %v", c)
	}
}

// ADR-0060 Punkt 3: Der Schatten liegt versetzt unter dem Bild, außerhalb der Kontur, und vergrößert das Bild.
func TestBildSchatten(t *testing.T) {
	s := document.Schatten{An: true, Winkel: 135, Laenge: 6, Weich: 0, Farbe: color.NRGBA{A: 200}}
	d := effektDok(t, document.Bildeffekte{Schatten: s})
	b := bildVon(t, d)
	// Versatz (4, 4), Radius 1: Schatten 3…65 × 3…45, mit dem Bild 0…65 × 0…45.
	if b.Bounds().Size() != image.Pt(65, 45) || d.EffektVersatz() != (image.Point{}) {
		t.Fatalf("Größe %v, Versatz %v", b.Bounds().Size(), d.EffektVersatz())
	}
	// Unten rechts neben dem Bild: harter Schatten; oben links davor nichts.
	if c := b.NRGBAAt(62, 42); c != s.Farbe {
		t.Errorf("Schatten %v", c)
	}
	if c := b.NRGBAAt(63, 2); c.A != 0 {
		t.Errorf("über dem Schatten %v", c)
	}
	if c := b.NRGBAAt(30, 20); c != effektGrund {
		t.Errorf("Bild %v", c)
	}
	// Weich: läuft aus.
	s.Weich = 10
	d2 := effektDok(t, document.Bildeffekte{Schatten: s})
	b = bildVon(t, d2)
	o := d2.EffektVersatz()
	nah, fern := b.NRGBAAt(o.X+64, o.Y+20), b.NRGBAAt(o.X+70, o.Y+20)
	if nah.A <= fern.A || fern.A == 0 && nah.A == 0 {
		t.Errorf("weicher Schatten läuft nicht aus: nah %v, fern %v", nah, fern)
	}
}

// Ohne Effekte liefert Bild dasselbe wie Ansicht; mit Effekten ist Ansicht unverändert (ADR-0060 Punkt 5).
func TestAnsichtOhneEffekte(t *testing.T) {
	d := effektDok(t, document.Bildeffekte{Rahmen: 3, RahmenFarbe: effektRot, Ecken: 5})
	a, err := Ansicht(d)
	if err != nil {
		t.Fatal(err)
	}
	if a.Bounds().Size() != d.Groesse() || a.NRGBAAt(0, 0) != effektGrund {
		t.Errorf("Ansicht %v, Ecke %v", a.Bounds(), a.NRGBAAt(0, 0))
	}
}

// Reihenfolge (ADR-0060 Punkt 4): erst Effekte, dann Skala — der Rahmen wächst mit.
func TestBildEffekteVorSkala(t *testing.T) {
	d := effektDok(t, document.Bildeffekte{Rahmen: 5, RahmenFarbe: effektRot})
	if err := d.SetzeSkala(document.SkalaProzent(200)); err != nil {
		t.Fatal(err)
	}
	b := bildVon(t, d)
	if b.Bounds().Size() != image.Pt(140, 100) {
		t.Fatalf("Größe %v", b.Bounds().Size())
	}
	if b.NRGBAAt(9, 50) != effektRot || b.NRGBAAt(10, 50) != effektGrund {
		t.Errorf("Rahmen nicht 10 Pixel breit: %v %v", b.NRGBAAt(9, 50), b.NRGBAAt(10, 50))
	}
}

// Effektrand (Editor, ADR-0060 Punkt 9) gleicht dem Renderer außerhalb der Ansicht bei deckendem Bild.
func TestEffektrandWieRenderer(t *testing.T) {
	e := document.Bildeffekte{Rahmen: 3, RahmenFarbe: color.NRGBA{G: 120, A: 255}, Ecken: 9,
		Schatten: document.Schatten{An: true, Winkel: 120, Laenge: 5, Weich: 6, Farbe: color.NRGBA{A: 140}}}
	d := effektDok(t, e)
	b := bildVon(t, d)
	rand := Effektrand(d.Groesse(), e)
	if rand.Rect != d.EffektRahmen() {
		t.Fatalf("Fläche %v, soll %v", rand.Rect, d.EffektRahmen())
	}
	o := d.EffektVersatz()
	ansicht := image.Rectangle{Max: d.Groesse()}
	for y := rand.Rect.Min.Y; y < rand.Rect.Max.Y; y++ {
		for x := rand.Rect.Min.X; x < rand.Rect.Max.X; x++ {
			if (image.Point{x, y}).In(ansicht) {
				continue
			}
			r, s := rand.NRGBAAt(x, y), b.NRGBAAt(x+o.X, y+o.Y)
			for _, dd := range []int{int(r.A) - int(s.A), int(r.G) - int(s.G)} {
				if dd > 2 || dd < -2 {
					t.Fatalf("bei %d,%d: Editor %v, Renderer %v", x, y, r, s)
				}
			}
		}
	}
	if Effektrand(d.Groesse(), document.Bildeffekte{Ecken: 5}) != nil {
		t.Error("nur Ecken: kein Rand erwartet")
	}
}

// Budget (ADR-0060 Punkt 11): Effekte kosten, der Schatten mehr.
func TestEffektKosten(t *testing.T) {
	ohne := Aufwand(effektDok(t, document.Bildeffekte{}))
	ecken := Aufwand(effektDok(t, document.Bildeffekte{Ecken: 4}))
	schatten := Aufwand(effektDok(t, document.Bildeffekte{Schatten: document.Schatten{An: true, Laenge: 2, Weich: 2,
		Farbe: color.NRGBA{A: 9}}}))
	if !(ohne < ecken && ecken < schatten) {
		t.Errorf("Aufwand ohne %v, Ecken %v, Schatten %v", ohne, ecken, schatten)
	}
	if want := fuellGewicht * 60 * 40; ecken-ohne != want {
		t.Errorf("Ecken kosten %v, soll %v", ecken-ohne, want)
	}
}

// Kosten mit Sollwerten (Kritik 88ed9135, Mutanten KM1 und KM20): Der Schatten zählt die ganze Effektfläche, das
// Skalieren rechnet von der Effektgröße aus.
func TestEffektKostenSollwerte(t *testing.T) {
	s := document.Schatten{An: true, Winkel: 180, Laenge: 10, Farbe: color.NRGBA{A: 255}}
	d := effektDok(t, document.Bildeffekte{Rahmen: 2, RahmenFarbe: effektRot, Schatten: s})
	ohne := Aufwand(effektDok(t, document.Bildeffekte{}))
	// Kontur 64×44; Effektfläche: Kontur ∪ (Kontur + (10, 0)) ± 1 = 75×46.
	if r := d.EffektRahmen(); r.Size() != image.Pt(75, 46) {
		t.Fatalf("Effektfläche %v", r)
	}
	soll := fuellGewicht*64*44 + fuellGewicht*schattenGewicht*75*46
	if got := Aufwand(d) - ohne; got != soll {
		t.Errorf("Effekte kosten %v, soll %v", got, soll)
	}
	// Mit 50 %: Skalieren von 75×46 auf 38×23 (Catmull-Rom).
	if err := d.SetzeSkala(document.SkalaProzent(50)); err != nil {
		t.Fatal(err)
	}
	a := d.AusgabeGroesse()
	if a != image.Pt(38, 23) {
		t.Fatalf("Ausgabe %v", a)
	}
	if got := skalierKosten(d); got != skalierGewicht*(75*46+38*23) {
		t.Errorf("Skalieren kostet %v", got)
	}
}
