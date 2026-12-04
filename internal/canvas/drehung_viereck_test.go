// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"
	"math"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// F-1393: Sichtbar ist ein gedrehtes Objekt nur mit seinem gedrehten Viereck, nicht schon mit der achsparallelen
// Hülle. Ein Balken 45° ragt mit einem Ende ins Bild 400×300; um −90° gedreht schnitte nur noch die Hülle das Bild.
// Drehen lehnt ab; Verschieben und Griffe halten ihn im Bild.
func TestDrehenViereckStattHuelle(t *testing.T) {
	k := document.Kasten{Bereich: document.R(document.Pt(280, 320), document.Pt(580, 340)), Fuellung: color.NRGBA{R: 200, A: 255}}
	g, _ := document.MitDrehung(k, 45)
	s, id := drehSitzung(t, g)
	if !s.D.ObjektSichtbar(g) {
		t.Fatal("Ausgang nicht im Bild")
	}
	vor := s.D.Stand()
	if s.Drehe(-90) || s.Abgelehnt() != AblehnungSichtbar || s.D.Stand() != vor {
		t.Errorf("Drehe(−90) aus dem Bild: Ablehnung %v", s.Abgelehnt())
	}
	if s.SetzeDrehungText("-45") || s.Abgelehnt() != AblehnungSichtbar {
		t.Errorf("Feld −45° aus dem Bild: Ablehnung %v", s.Abgelehnt())
	}
	o := objektVon(t, s, id)
	for _, d := range []document.Punkt{{X: 120}, {Y: 120}, {X: 120, Y: 120}, {X: 60, Y: -40}, {X: 300, Y: 300}} {
		e := s.begrenzeVerschieben(o, d)
		if n := Verschiebe(o, e); !s.D.ObjektSichtbar(n) {
			t.Errorf("Verschieben um %v (begrenzt %v): Viereck nicht mehr im Bild", d, e)
		}
	}
	for _, gr := range Griffe(o) {
		n := s.begrenzeGriff(o, gr.Art, gr.Ort.Plus(document.Pt(250, 250)))
		if !s.D.ObjektSichtbar(n) {
			t.Errorf("Griff %d: Viereck nicht mehr im Bild", gr.Art)
		}
	}
	// Eine Raute an der oberen rechten Bildecke: nach rechts oben verschoben schnitte die Hülle das Bild noch, die Raute
	// nicht mehr (die Ecke der Hülle ist leer).
	raute, _ := document.MitDrehung(document.Kasten{Bereich: document.R(document.Pt(370, -60), document.Pt(470, 40)),
		Fuellung: color.NRGBA{R: 200, A: 255}}, 45)
	if !s.D.ObjektSichtbar(raute) {
		t.Fatal("Raute am Anfang nicht im Bild")
	}
	if e := s.begrenzeVerschieben(raute, document.Pt(30, -30)); !s.D.ObjektSichtbar(Verschiebe(raute, e)) {
		t.Errorf("Raute um %v verschoben: nicht mehr im Bild", e)
	}
	// Mehrere: dieselbe Regel für jedes (gedrehtUm über drehungSichtbar).
	if _, ok := s.gedrehtUm([]document.Objekt{o}, -90, document.Pt(430, 330)); ok {
		t.Error("gedrehtUm nimmt das Drehen aus dem Bild an")
	}
}

// F-1394 (a): Am Drehgriff bleibt die Spitze einer Sprechblase im sichtbaren Bild (spitzeImBild im Drehzug).
func TestDrehgriffSpitzeImBild(t *testing.T) {
	sp := document.Pt(5, 150)
	tx := document.Text{Ort: document.Pt(150, 120), Inhalt: "Blase", Schriftgrad: 20, Farbe: color.NRGBA{A: 255},
		Hintergrund: color.NRGBA{G: 200, A: 255}, Spitze: &sp}
	s, id := drehSitzung(t, tx)
	g, _, ok := s.Drehgriff()
	if !ok {
		t.Fatal("kein Drehgriff")
	}
	m, _ := document.DrehMitte(objektVon(t, s, id))
	mf := f(m.X, m.Y)
	s.Druecken(g, TastePrimaer)
	for _, w := range []float64{30, 60, 90} { // von oben im Uhrzeigersinn: die Spitze wandert nach oben aus dem Bild
		r := w * math.Pi / 180
		s.Ziehen(mf.Plus(document.Pt(math.Sin(r), -math.Cos(r)).Mal(80)))
		p := *objektVon(t, s, id).(document.Text).Spitze
		if p.X < 0 || p.Y < 0 || p.X > 400 || p.Y > 300 {
			t.Errorf("%v°: Spitze %v außerhalb des Bilds", w, p)
		}
	}
	s.Loslassen(mf.Plus(document.Pt(80, 0)))
}

// F-1394 (b): Läge der Drehgriff rechts außerhalb der Leinwand (Kasten um 90° gedreht am rechten Rand), steht er
// gegenüber links.
func TestDrehgriffWeichtSeitlichAus(t *testing.T) {
	k := document.Kasten{Bereich: document.R(document.Pt(360, 100), document.Pt(398, 170)), Fuellung: color.NRGBA{R: 200, A: 255},
		Strich: document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 4}}
	g0, _ := document.MitDrehung(k, 90)
	s, _ := drehSitzung(t, g0)
	g, fuss, ok := s.Drehgriff()
	if !ok {
		t.Fatal("kein Drehgriff")
	}
	if g.X > 448 || g.X >= fuss.X {
		t.Errorf("Drehgriff %v (Fuß %v) weicht nicht nach links aus", g, fuss)
	}
	if !fast(fuss, f(379-37, 135)) {
		t.Errorf("Fuß %v, Soll an der gedrehten Unterkante %v", fuss, f(379-37, 135))
	}
}
