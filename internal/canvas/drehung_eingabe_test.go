// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"
	"math"
	"math/rand"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Ein gedrehter Balken „/“ schneidet die obere linke Bildecke; entlang seiner Achse verschoben bleibt er sichtbar. Ein
// als Ganzes gültiges Ziel wird nicht je Achse gekürzt (F-1399, Kritik #324 Teil c B-2).
func TestVerschiebenGedrehtGanzesZiel(t *testing.T) {
	k := document.Kasten{Bereich: document.R(document.Pt(-95, 0), document.Pt(105, 10)), Fuellung: color.NRGBA{R: 200, A: 255}}
	g, _ := document.MitDrehung(k, -45)
	s, id := drehSitzung(t, g)
	o := objektVon(t, s, id)
	if !s.D.ObjektSichtbar(o) {
		t.Fatal("Ausgang nicht sichtbar")
	}
	d := document.Pt(-60, 60)
	ziel := Verschiebe(o, d)
	if !s.drehungSichtbar(o, ziel) || !s.D.ObjektSichtbar(ziel) {
		t.Fatal("Ziel nicht gültig, Test falsch gebaut")
	}
	e := s.begrenzeVerschieben(o, d)
	t.Logf("gewollt %v, bekommen %v", d, e)
	if math.Abs(e.X-d.X) > 1e-6 || math.Abs(e.Y-d.Y) > 1e-6 {
		t.Errorf("gültige Verschiebung %v gekürzt auf %v", d, e)
	}
}

// „Fixed width“ in der Eingabe eines gedrehten Texts hält die Ecke des Schilds schon beim Schalten und Tippen, nicht erst
// beim Bestätigen (F-1398, Kritik #324 Teil c B-1).
func TestFesteBreiteInGedrehterEingabe(t *testing.T) {
	tx := document.Text{Ort: document.Pt(150, 120), Inhalt: "ab", Schriftgrad: 20, Farbe: color.NRGBA{A: 255},
		Hintergrund: color.NRGBA{R: 255, G: 255, A: 255}}
	g, _ := document.MitDrehung(tx, 30)
	s, id := drehSitzung(t, g)
	vor := document.SchildEcke(objektVon(t, s, id).(document.Text))
	if !s.TextBearbeiten() {
		t.Fatal("TextBearbeiten")
	}
	s.SchalteFesteBreite()
	n, ok := s.TextObjekt()
	if !ok {
		t.Fatal("keine Eingabe mehr")
	}
	if n.BreiteGrenze == 0 {
		t.Fatal("feste Breite nicht gesetzt")
	}
	if d := document.SchildEcke(n).Minus(vor).Laenge(); d > 1e-6 {
		t.Errorf("feste Breite in der Eingabe: Ecke wandert um %.3f px", d)
	}
	s.Tippe("c")
	n, _ = s.TextObjekt()
	if d := document.SchildEcke(n).Minus(vor).Laenge(); d > 1e-6 {
		t.Errorf("nach Tippen: Ecke wandert um %.3f px", d)
	}
	s.TextBestaetigen()
	n = objektVon(t, s, id).(document.Text)
	if d := document.SchildEcke(n).Minus(vor).Laenge(); d > 1e-6 {
		t.Errorf("nach Bestätigen: Ecke wandert um %.3f px", d)
	}
}

// Auch ein Griffziel, das als Ganzes gültig ist, wird gedreht nicht je Achse gekürzt (F-1399): gesucht über schräge
// Kästen an den Bildrändern und Griffzüge in alle Richtungen; jeder Fall mit gültigem Ziel muss es unverändert bekommen.
func TestGriffGedrehtGanzesZiel(t *testing.T) {
	r := rand.New(rand.NewSource(1399))
	geprueft := 0
	for i := 0; i < 400; i++ {
		w, h := 40+r.Float64()*200, 6+r.Float64()*40
		x, y := -w/2+r.Float64()*(400), -h/2+r.Float64()*(300)
		if r.Intn(2) == 0 {
			x = -w*0.6 + r.Float64()*w*0.4 // nahe am linken Rand
		}
		k := document.Kasten{Bereich: document.R(document.Pt(x, y), document.Pt(x+w, y+h)), Fuellung: color.NRGBA{R: 200, A: 255}}
		g, ok := document.MitDrehung(k, -80+r.Float64()*160)
		if !ok {
			continue
		}
		s, id := drehSitzung(t, g)
		o := objektVon(t, s, id)
		if !s.D.ObjektSichtbar(o) {
			continue
		}
		for _, gr := range Griffe(o) {
			q := gr.Ort.Plus(document.Pt(-80+r.Float64()*160, -80+r.Float64()*160))
			ziel := s.zieheGriff(o, gr.Art, q)
			if !s.drehungSichtbar(o, ziel) {
				continue
			}
			geprueft++
			e := s.begrenzeGriff(o, gr.Art, q)
			a, b := e.Grenzen(), ziel.Grenzen()
			if a.Min.Minus(b.Min).Laenge() > 1e-6 || a.Max.Minus(b.Max).Laenge() > 1e-6 {
				t.Fatalf("Fall %d, Griff %v: gültiges Ziel %v gekürzt auf %v", i, gr.Art, b, a)
			}
		}
	}
	if geprueft < 200 {
		t.Fatalf("nur %d gültige Griffziele geprüft", geprueft)
	}
}
