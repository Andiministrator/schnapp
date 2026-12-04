// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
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

// Gedreht und ganzes Ziel ungültig: stetig entlang der Geraden, dann je Achse — kein Sprung quer zur Zugrichtung an der
// Grenze des ganzen Ziels (F-1401, Verify #324 Teil c V-1).
func schraegerBalken() document.Objekt {
	k := document.Kasten{Bereich: document.R(document.Pt(-95, 0), document.Pt(105, 10)), Fuellung: color.NRGBA{R: 200, A: 255}}
	g, _ := document.MitDrehung(k, -45)
	return g
}

func TestVerschiebenGedrehtStetig(t *testing.T) {
	s, id := drehSitzung(t, schraegerBalken())
	o := objektVon(t, s, id)
	var vor document.Punkt
	groesster, bei := 0.0, 0
	for k := 0; k <= 200; k++ {
		d := document.Pt(float64(-k), float64(k))
		e := s.begrenzeVerschieben(o, d)
		if k > 0 {
			if j := e.Minus(vor).Laenge(); j > groesster {
				groesster, bei = j, k
			}
		}
		if !s.D.ObjektSichtbar(Verschiebe(o, e)) {
			t.Fatalf("k=%d: Lage %v nicht sichtbar", k, e)
		}
		vor = e
	}
	t.Logf("größter Sprung zwischen zwei Nachbarschritten (1 px Zeigerweg je Achse): %.2f px bei k=%d", groesster, bei)
	if groesster > 5 {
		t.Errorf("Sprung %.2f px bei k=%d", groesster, bei)
	}
}

// Mehrere gewählt, darunter ein gedrehtes: die je Achse gemischte Verschiebung hält auch das gedrehte sichtbar (F-1402,
// Verify #324 Teil c V-2).
func TestMehrereVerschiebenGedrehtSichtbar(t *testing.T) {
	s, id := drehSitzung(t, schraegerBalken())
	b := document.Kasten{Bereich: document.R(document.Pt(385, 200), document.Pt(395, 220)), Fuellung: color.NRGBA{B: 200, A: 255}}
	idB, err := s.D.Hinzufuegen(b)
	if err != nil {
		t.Fatal(err)
	}
	if !s.WaehleAlle() {
		t.Fatal("WaehleAlle")
	}
	s.SetzeAlt(true) // kein Einrasten
	if !s.beginneMehrere(id) {
		t.Fatal("beginneMehrere")
	}
	a0 := objektVon(t, s, id)
	d := document.Pt(60, -60)
	t.Logf("A allein: begrenzt %v; B allein: begrenzt %v", s.begrenzeVerschieben(a0, d), s.begrenzeVerschieben(objektVon(t, s, idB), d))
	s.start = document.Pt(200, 200)
	s.zieheMehrere(s.start.Plus(d.Mal(s.Abb.Zoom)))
	a1 := objektVon(t, s, id)
	t.Logf("Zoom %v; A-Grenzen vorher %v nachher %v", s.Abb.Zoom, a0.Grenzen(), a1.Grenzen())
	if !s.D.ObjektSichtbar(a1) {
		t.Errorf("gedrehter Balken nach dem gemeinsamen Verschieben nicht mehr im sichtbaren Bild")
	}
}

// Auch am Griff kein Sprung, wenn das ganze Ziel ungültig wird (F-1401; vorher schon an einzelnen Stellen 150–210 px).
// Ausgenommen ist der Sprung ans gültige ganze Ziel: dort folgt das Objekt dem Zeiger (F-1399).
func TestGriffGedrehtStetig(t *testing.T) {
	s, id := drehSitzung(t, schraegerBalken())
	o := objektVon(t, s, id)
	for _, gr := range Griffe(o) {
		for _, r := range []document.Punkt{{X: -1, Y: 1}, {X: 1, Y: -1}, {X: -1, Y: -1}, {X: 1, Y: 1}, {X: -1}, {X: 1}, {Y: 1}, {Y: -1},
			{X: 2, Y: -1}, {X: 1, Y: -2}, {X: -2, Y: 1}, {X: -1, Y: 2}, {X: 2, Y: 1}, {X: -1, Y: -2}} {
			var vor document.Rechteck
			groesster, bei := 0.0, 0
			for k := 0; k <= 300; k++ {
				q := gr.Ort.Plus(r.Mal(float64(k)))
				g := s.begrenzeGriff(o, gr.Art, q).Grenzen()
				roh := s.zieheGriff(o, gr.Art, q).Grenzen()
				amZeiger := g.Min.Minus(roh.Min).Laenge()+g.Max.Minus(roh.Max).Laenge() < 1e-6
				// Ein Sprung ans gültige ganze Ziel folgt dem Zeiger (F-1399) und zählt nicht.
				if k > 0 && !amZeiger {
					j := g.Min.Minus(vor.Min).Laenge() + g.Max.Minus(vor.Max).Laenge()
					if j > groesster {
						groesster, bei = j, k
					}
				}
				vor = g
			}
			if groesster > 10 {
				t.Errorf("Griff %v Richtung %v: Sprung der Grenzen %.2f px bei k=%d", gr.Art, r, groesster, bei)
			}
		}
	}
}

// Über einen breiten gestauchten Streifen hinweg: Start und Ziel sichtbar, die Lagen dazwischen ganz im Streifen. Das
// gültige ganze Ziel gilt (F-1399, das Objekt folgt dem Zeiger über den Streifen); ohne Streifen sind Bild und Objekt
// konvex, dann ist jede Lage zwischen zwei sichtbaren sichtbar.
func TestVerschiebenGedrehtUeberStreifen(t *testing.T) {
	k := document.Kasten{Bereich: document.R(document.Pt(90, 140), document.Pt(110, 160)), Fuellung: color.NRGBA{R: 200, A: 255}}
	g, _ := document.MitDrehung(k, 30)
	s, id := drehSitzung(t, g)
	if err := s.D.SetzeAnsicht(image.Rect(0, 0, 400, 300), []document.Streifen{{Von: 150, Bis: 250}}); err != nil {
		t.Fatal(err)
	}
	o := objektVon(t, s, id)
	d := document.Pt(200, 0)
	if !s.D.ObjektSichtbar(Verschiebe(o, d)) || s.D.ObjektSichtbar(Verschiebe(o, document.Pt(100, 0))) {
		t.Fatal("Vorbedingung: Ziel sichtbar, Mitte im Streifen")
	}
	if e := s.begrenzeVerschieben(o, d); e.Minus(d).Laenge() > 1e-6 {
		t.Errorf("gültiges Ziel hinter dem Streifen gekürzt: %v statt %v", e, d)
	}
}
