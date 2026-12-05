// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"image"
	"image/color"
	"testing"
)

var testEffekte = Bildeffekte{Rahmen: 4, RahmenFarbe: color.NRGBA{R: 10, A: 255}, Ecken: 12,
	Schatten: Schatten{An: true, Winkel: 135, Laenge: 6, Weich: 8, Farbe: color.NRGBA{A: 128}}}

func effektDok(t *testing.T) *Dokument {
	t.Helper()
	d, err := Neu(image.NewNRGBA(image.Rect(0, 0, 100, 60)))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// ADR-0060 Punkt 1: SetzeBildeffekte ist ein Rückgängig-Schritt, gleich Wirkendes ist keiner.
func TestSetzeBildeffekteRueckgaengig(t *testing.T) {
	d := effektDok(t)
	if err := d.SetzeBildeffekte(testEffekte); err != nil {
		t.Fatal(err)
	}
	if d.Bildeffekte() != testEffekte {
		t.Fatalf("gesetzt %+v", d.Bildeffekte())
	}
	vorher := len(d.verlauf.erledigt)
	_ = d.SetzeBildeffekte(testEffekte)
	if len(d.verlauf.erledigt) != vorher {
		t.Error("gleiche Effekte sind ein Schritt")
	}
	if err := d.Rueckgaengig(); err != nil {
		t.Fatal(err)
	}
	if !d.Bildeffekte().Leer() {
		t.Errorf("nach Rückgängig %+v", d.Bildeffekte())
	}
	if err := d.Wiederholen(); err != nil || d.Bildeffekte() != testEffekte {
		t.Errorf("nach Wiederholen %+v, %v", d.Bildeffekte(), err)
	}
}

// Die gespeicherte Form: ohne Breite keine Farbe, ein ausgeschalteter Schatten ist der Nullwert, der Winkel normiert.
func TestBildeffekteNorm(t *testing.T) {
	d := effektDok(t)
	e := Bildeffekte{RahmenFarbe: color.NRGBA{R: 1, A: 255}, Schatten: Schatten{Winkel: 30, Laenge: 3}}
	if err := d.SetzeBildeffekte(e); err != nil {
		t.Fatal(err)
	}
	if d.KannRueckgaengig() || d.Bildeffekte() != (Bildeffekte{}) {
		t.Errorf("leere Effekte gespeichert als %+v", d.Bildeffekte())
	}
	if err := d.SetzeBildeffekte(Bildeffekte{Schatten: Schatten{An: true, Winkel: -90, Farbe: color.NRGBA{A: 1}}}); err != nil {
		t.Fatal(err)
	}
	if w := d.Bildeffekte().Schatten.Winkel; w != 270 {
		t.Errorf("Winkel %v", w)
	}
	// Ein ganz durchsichtiger Schatten wird der Nullwert (sonst stünde s:bildschatten ohne Version 8 in der Datei).
	if err := d.SetzeBildeffekte(Bildeffekte{Schatten: Schatten{An: true, Laenge: 2}}); err != nil {
		t.Fatal(err)
	}
	if d.Bildeffekte() != (Bildeffekte{}) {
		t.Errorf("durchsichtiger Schatten gespeichert als %+v", d.Bildeffekte())
	}
}

// Grenzen (ADR-0060 Punkt 1).
func TestBildeffekteGrenzen(t *testing.T) {
	d := effektDok(t)
	for _, e := range []Bildeffekte{{Rahmen: -1}, {Rahmen: MaxRahmen + 1}, {Ecken: -1}, {Ecken: MaxEcken + 1},
		{Schatten: Schatten{An: true, Laenge: MaxSchattenLaenge + 1}}, {Schatten: Schatten{An: true, Weich: -1}}} {
		if err := d.SetzeBildeffekte(e); err == nil {
			t.Errorf("%+v angenommen", e)
		}
	}
	for _, e := range []Bildeffekte{{Rahmen: MaxRahmen, RahmenFarbe: color.NRGBA{A: 1}}, {Ecken: MaxEcken}} {
		if err := d.SetzeBildeffekte(e); err != nil {
			t.Errorf("%+v: %v", e, err)
		}
	}
}

// ADR-0060 Punkt 3a: Rahmen und Schatten vergrößern das Bild, Ecken allein nicht; die Ansicht liegt am Versatz.
func TestEffektRahmen(t *testing.T) {
	g := image.Pt(100, 60)
	if r := EffektRahmenVon(g, Bildeffekte{Ecken: 20}); r != image.Rect(0, 0, 100, 60) {
		t.Errorf("nur Ecken %v", r)
	}
	if r := EffektRahmenVon(g, Bildeffekte{Rahmen: 4}); r != image.Rect(-4, -4, 104, 64) {
		t.Errorf("Rahmen %v", r)
	}
	// Schatten 135°, Länge 6: Versatz (4, 4); Radius ⌈12⌉+1 = 13.
	s := Schatten{An: true, Winkel: 135, Laenge: 6, Weich: 8, Farbe: color.NRGBA{A: 1}}
	if v := SchattenVersatz(s); v != image.Pt(4, 4) {
		t.Errorf("Versatz %v", v)
	}
	if r := EffektRahmenVon(g, Bildeffekte{Schatten: s}); r != image.Rect(-9, -9, 117, 77) {
		t.Errorf("Schatten %v", r)
	}
	// Ein durchsichtiger Schatten zählt nicht.
	s.Farbe.A = 0
	if r := EffektRahmenVon(g, Bildeffekte{Schatten: s}); r != image.Rect(0, 0, 100, 60) {
		t.Errorf("durchsichtiger Schatten %v", r)
	}
	d := effektDok(t)
	if err := d.SetzeBildeffekte(testEffekte); err != nil {
		t.Fatal(err)
	}
	if v := d.EffektVersatz(); v != image.Pt(13, 13) {
		t.Errorf("EffektVersatz %v", v)
	}
	if gr := d.EffektGroesse(); gr != image.Pt(134, 94) { // Kontur −4…104, Schatten (0…108) ± 13: −13…121
		t.Errorf("EffektGroesse %v", gr)
	}
	if d.AusgabeGroesse() != d.EffektGroesse() || d.AusgabeFaktor() != 1 {
		t.Errorf("Ausgabe %v, Faktor %v", d.AusgabeGroesse(), d.AusgabeFaktor())
	}
	if err := d.SetzeSkala(SkalaProzent(50)); err != nil {
		t.Fatal(err)
	}
	if a := d.AusgabeGroesse(); a != AusgabeGroesseVon(d.EffektGroesse(), SkalaProzent(50)) {
		t.Errorf("mit Skala %v", a)
	}
}

// ADR-0060 Punkt 4: Die Grenzen gelten auch bei 100 %, wenn Effekte die Ansicht darüber heben.
func TestAusgabeGroesseBegrenztBeiHundert(t *testing.T) {
	if a := AusgabeGroesseVon(image.Pt(MaxSeite+10, 100), SkalaProzent(100)); a.X > MaxSeite {
		t.Errorf("über MaxSeite: %v", a)
	}
	if a := AusgabeGroesseVon(image.Pt(200, 100), SkalaProzent(100)); a != image.Pt(200, 100) {
		t.Errorf("unverändert erwartet: %v", a)
	}
}

// ADR-0060 Punkt 2: Radien wie border-radius, begrenzt auf die halbe kürzere Seite.
func TestEckRadien(t *testing.T) {
	g := image.Pt(100, 60)
	for _, f := range []struct {
		e             Bildeffekte
		aussen, innen int
	}{
		{Bildeffekte{Ecken: 12}, 12, 12},
		{Bildeffekte{Rahmen: 4, Ecken: 12}, 12, 8},
		{Bildeffekte{Rahmen: 20, Ecken: 12}, 12, 0},
		{Bildeffekte{Ecken: 1000}, 30, 30},
		{Bildeffekte{Rahmen: 10, Ecken: 1000}, 40, 30},
	} {
		a, i := EckRadien(g, f.e)
		if a != f.aussen || i != f.innen {
			t.Errorf("%+v: %d/%d, soll %d/%d", f.e, a, i, f.aussen, f.innen)
		}
	}
}

// RundDeckung: außerhalb 0, innen und an geraden Kanten 1, in der Ecke dazwischen und symmetrisch.
func TestRundDeckung(t *testing.T) {
	r := image.Rect(0, 0, 40, 20)
	if RundDeckung(r, 8, -1, 5) != 0 || RundDeckung(r, 8, 40, 5) != 0 || RundDeckung(r, 8, 5, 20) != 0 {
		t.Error("außerhalb nicht 0")
	}
	if RundDeckung(r, 8, 20, 0) != 1 || RundDeckung(r, 8, 0, 10) != 1 || RundDeckung(r, 0, 0, 0) != 1 {
		t.Error("gerade Kante oder eckig nicht 1")
	}
	if c := RundDeckung(r, 8, 0, 0); c != 0 {
		t.Errorf("äußerste Ecke %v", c)
	}
	c := RundDeckung(r, 8, 1, 3)
	if c <= 0 || c >= 1 {
		t.Errorf("Rundung %v", c)
	}
	for _, p := range [][2]int{{38, 3}, {1, 16}, {38, 16}} {
		if RundDeckung(r, 8, p[0], p[1]) != c {
			t.Errorf("nicht symmetrisch bei %v", p)
		}
	}
	if RundDeckung(r, 8, 7, 7) != 1 {
		t.Error("innerer Eckpunkt nicht ganz drin")
	}
}

// Abzug und SetzeAngaben tragen die Effekte (ADR-0060 Punkt 8).
func TestBildeffekteAbzugUndAngaben(t *testing.T) {
	d := effektDok(t)
	if err := d.SetzeBildeffekte(testEffekte); err != nil {
		t.Fatal(err)
	}
	a, err := d.Abzug()
	if err != nil || a.Bildeffekte() != testEffekte {
		t.Fatalf("Abzug %+v, %v", a.Bildeffekte(), err)
	}
	e := effektDok(t)
	if err := e.SetzeAngaben(nil, e.Zuschnitt(), nil, e.Kante(), color.NRGBA{}, Skala{}, testEffekte); err != nil {
		t.Fatal(err)
	}
	if e.Bildeffekte() != testEffekte {
		t.Errorf("SetzeAngaben %+v", e.Bildeffekte())
	}
	if err := e.Rueckgaengig(); err != nil || !e.Bildeffekte().Leer() {
		t.Errorf("Rückgängig %+v, %v", e.Bildeffekte(), err)
	}
	if err := e.SetzeAngaben(nil, e.Zuschnitt(), nil, e.Kante(), color.NRGBA{}, Skala{}, Bildeffekte{Ecken: -1}); err == nil {
		t.Error("ungültige Effekte angenommen")
	}
}

// Leer und MitRahmen: ein sichtbarer Schatten allein ist ein Effekt, ein Rahmen ohne Deckkraft ist keiner.
func TestBildeffekteLeerUndMitRahmen(t *testing.T) {
	if (Bildeffekte{Schatten: Schatten{An: true, Farbe: color.NRGBA{A: 1}}}).Leer() {
		t.Error("Schatten allein gilt als leer")
	}
	if !(Bildeffekte{Schatten: Schatten{An: true}}).Leer() {
		t.Error("durchsichtiger Schatten gilt als Effekt")
	}
	if (Bildeffekte{Rahmen: 3}).MitRahmen() || !(Bildeffekte{Rahmen: 3, RahmenFarbe: color.NRGBA{A: 1}}).MitRahmen() {
		t.Error("MitRahmen prüft die Deckkraft nicht")
	}
}

// K-4 (Kritik 88ed9135): Die Voreinstellung des Schattens bleibt bei jedem Faktor in den Grenzen (ab Faktor 13 lag
// Weich 16·f über MaxSchattenWeich, der Schalter tat still nichts).
func TestStandardBildschattenGrenzen(t *testing.T) {
	for _, f := range []float64{1, 2, 12, 13, 15, 30, 1000} {
		s := StandardBildschatten(f)
		if err := PruefeBildeffekte(Bildeffekte{Schatten: s}); err != nil {
			t.Errorf("Faktor %v: %+v: %v", f, s, err)
		}
	}
	if s := StandardBildschatten(2); s.Laenge != 12 || s.Weich != 32 {
		t.Errorf("Faktor 2: %+v", s)
	}
}

// SchattenVersatz rundet (nicht abschneiden): 0°, Länge 2,6 ist (−2,6; 0) → (−3, 0); 200°, Länge 2,7 ist
// (2,54; −0,92) → (3, −1), abgeschnitten wäre es (2, 0).
func TestSchattenVersatzRundet(t *testing.T) {
	if v := SchattenVersatz(Schatten{Winkel: 0, Laenge: 2.6}); v != image.Pt(-3, 0) {
		t.Errorf("0°: %v", v)
	}
	if v := SchattenVersatz(Schatten{Winkel: 200, Laenge: 2.7}); v != image.Pt(3, -1) {
		t.Errorf("200°: %v", v)
	}
}

// Die Abkürzung von RundDeckung (ADR-0060 Nachtrag 3) ändert kein Ergebnis: Vergleich mit dem Abtasten aller 64
// Punkte über viele Radien und alle Pixel um die Ecken.
func TestRundDeckungAbkuerzungGleich(t *testing.T) {
	voll := func(r image.Rectangle, rad, x, y int) float64 {
		if !(image.Point{x, y}).In(r) {
			return 0
		}
		cx, cy := float64(r.Min.X+rad), float64(r.Min.Y+rad)
		if x >= r.Max.X-rad {
			cx = float64(r.Max.X - rad)
		}
		if y >= r.Max.Y-rad {
			cy = float64(r.Max.Y - rad)
		}
		if !(x < r.Min.X+rad || x >= r.Max.X-rad) || !(y < r.Min.Y+rad || y >= r.Max.Y-rad) {
			return 1
		}
		rr, n := float64(rad)*float64(rad), 0
		for j := range 8 {
			py := float64(y) + (float64(j)+0.5)/8 - cy
			for i := range 8 {
				px := float64(x) + (float64(i)+0.5)/8 - cx
				if px*px+py*py <= rr {
					n++
				}
			}
		}
		return float64(n) / 64
	}
	for _, rad := range []int{1, 2, 3, 5, 8, 13, 40, 97, 250} {
		r := image.Rect(-7, 3, 2*rad+11, 2*rad+20)
		for y := r.Min.Y - 1; y <= r.Max.Y; y++ {
			for x := r.Min.X - 1; x <= r.Max.X; x++ {
				if a, b := RundDeckung(r, rad, x, y), voll(r, rad, x, y); a != b {
					t.Fatalf("Radius %d bei %d,%d: %v, abgetastet %v", rad, x, y, a, b)
				}
			}
		}
	}
}
