// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

// Kritik an den Orchestrator-Commits vom 04.12. (F-1395, F-1397): Setter-Wege außerhalb von ersetze, Werkzeugstil bei
// Ablehnung, Abschnitte schmaler als MinSichtbar, Leistung.

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/document"
)

// A: Stempelgröße − geht an ersetze vorbei.
func TestSetterWegeStempelGroesse(t *testing.T) {
	s, _, _ := sitzung(t)
	id, err := s.D.Hinzufuegen(document.Stempel{Name: "check", Bereich: document.R(document.Pt(-34, 30), document.Pt(14, 78)),
		Farbe: color.NRGBA{A: 255}, Grund: color.NRGBA{R: 255, A: 255}})
	if err != nil {
		t.Fatal(err)
	}
	s.waehleNur(id)
	if x, y := s.sichtbarIn(mussObjekt(t, s, id)); !x || !y {
		t.Fatal("Ausgang nicht sichtbar")
	}
	zahl := s.SetterAbgelehnt()
	for i := 0; i < 5; i++ {
		s.StempelGroessenStufe(-1)
		o := mussObjekt(t, s, id)
		x, y := s.sichtbarIn(o)
		t.Logf("Stufe %d: Bereich %v sichtbar %v %v, Ablehnungen %d", i+1, o.Grenzen(), x, y, s.SetterAbgelehnt()-zahl)
	}
	if x, y := s.sichtbarIn(mussObjekt(t, s, id)); !x || !y {
		t.Errorf("BEFUND: Stempel durch Größe − unsichtbar: %v", mussObjekt(t, s, id).Grenzen())
	}
}

// B: Strichregler (Zug) am Pfeil: Kopf schrumpft aus dem Bild; SetzeBreite lehnt ab.
func TestSetterWegeBreiteZugPfeil(t *testing.T) {
	s, _, _ := sitzung(t)
	p := document.GeraderPfeil(document.Pt(-12, 20), document.Pt(-12, 80), rot)
	p.Strich.Breite = 12
	id, err := s.D.Hinzufuegen(p)
	if err != nil {
		t.Fatal(err)
	}
	s.waehleNur(id)
	x, y := s.sichtbarIn(mussObjekt(t, s, id))
	t.Logf("Ausgang Gestalt %v sichtbar %v %v", gestalt(mussObjekt(t, s, id)), x, y)
	if !x || !y {
		t.Fatal("Ausgang nicht sichtbar")
	}
	zahl := s.SetterAbgelehnt()
	ok := s.SetzeBreite(1)
	t.Logf("SetzeBreite(1) = %v, Ablehnungen %d", ok, s.SetterAbgelehnt()-zahl)
	if !s.BeginneBreiteZug() {
		t.Fatal("kein Zug")
	}
	s.BreiteZugSetze(1)
	s.BeendeBreiteZug()
	o := mussObjekt(t, s, id)
	x, y = s.sichtbarIn(o)
	t.Logf("nach Zug: Gestalt %v sichtbar %v %v Breite %v", gestalt(o), x, y, o.(document.Pfeil).Strich.Breite)
	if !x || !y {
		t.Errorf("BEFUND: Pfeil durch Regler unsichtbar")
	}
}

// D: feste Breite in der Eingabe (rechtsbündig / zentriert).
func TestSetterWegeFesteBreiteEingabe(t *testing.T) {
	for _, a := range []document.Ausrichtung{0, 1, 2} {
		s, _, _ := sitzung(t)
		id, _ := s.D.Hinzufuegen(document.Text{Ort: document.Pt(-300, 40), Inhalt: "xxxxxxxx xxxxxxxx xxxxxxxx", Schriftgrad: 40,
			BreiteGrenze: 0, Ausrichtung: a})
		s.waehleNur(id)
		x, y := s.sichtbarIn(mussObjekt(t, s, id))
		t.Logf("Ausr %v Ausgang %v: %v %v", a, mussObjekt(t, s, id).Grenzen(), x, y)
		s.TextBearbeiten()
		s.SchalteFesteBreite()
		o := mussObjekt(t, s, id)
		x2, y2 := s.sichtbarIn(o)
		t.Logf("  fest: %v breite %v: %v %v", o.Grenzen(), o.(document.Text).BreiteGrenze, x2, y2)
		if x && y && (!x2 || !y2) {
			t.Errorf("BEFUND: feste Breite in der Eingabe macht unsichtbar (Ausrichtung %v)", a)
		}
	}
}

// E: Werkzeugstil bei Ablehnung: einzeln ändert, mehrere nicht?
func TestSetterWegeStilBeiAblehnung(t *testing.T) {
	s, _, _ := sitzung(t)
	id := randText(t, s, -150)
	s.waehleNur(id)
	s.SetzeSchriftgrad(8)
	t.Logf("einzeln abgelehnt: Stil Text Grad = %v", s.stilVon(WerkzeugText).Schriftgrad)
	einzeln := s.stilVon(WerkzeugText).Schriftgrad
	s2, _, _ := sitzung(t)
	a := randText(t, s2, -150)
	b := randText(t, s2, 20)
	s2.waehleNur(a)
	s2.SchalteGewaehlt(b)
	s2.SetzeSchriftgrad(8)
	mehr := s2.stilVon(WerkzeugText).Schriftgrad
	t.Logf("mehrere abgelehnt: Stil Text Grad = %v", mehr)
	if einzeln != mehr {
		t.Errorf("BEFUND: Werkzeugstil nach Ablehnung einzeln %v, mehrere %v", einzeln, mehr)
	}
}

func kritikNahtSitzung(t *testing.T, prozent int) *Sitzung {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 1000, 600)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeStreifen([]document.Streifen{{Von: 100, Bis: 200}, {Von: 250, Bis: 400}}); err != nil {
		t.Fatal(err)
	}
	_ = d.VergissVerlauf()
	s := NeueSitzung(d)
	s.SetzeFenster(image.Pt(1200, 800))
	s.SetzeZoom(prozent)
	t.Logf("Zoom %v Faktor %v Groesse %v", s.Abb.Zoom, d.KantenFaktor(), d.Groesse())
	return s
}

// F1: grosses gedrehtes Objekt mitten im Bild über schmalen Abschnitten bei kleinem Zoom.
func TestSetterWegeNahtSchmal(t *testing.T) {
	s := kritikNahtSitzung(t, 12)
	k := document.Kasten{Bereich: document.R(document.Pt(125, 200), document.Pt(325, 400))}
	g, _ := document.MitDrehung(k, 30)
	hx, hy := s.gestaltSichtbar(gestalt(g))
	x, y := s.sichtbarIn(g)
	t.Logf("gedreht: Hülle %v %v, sichtbarIn %v %v, ObjektSichtbar %v", hx, hy, x, y, s.D.ObjektSichtbar(g))
	ux, uy := s.sichtbarIn(k)
	t.Logf("ungedreht: %v %v", ux, uy)
	if !x || !y {
		t.Errorf("BEFUND: gedrehtes Objekt mitten im Bild gilt als unsichtbar")
		// Folge: lässt sich ganz aus dem Bild schieben
		d := s.begrenzeVerschieben(g, document.Pt(0, -5000))
		t.Logf("Verschieben um -5000 in y: %v", d)
	}
}

// F2: kleines gedrehtes Objekt bleibt an der Naht hängen, ungedreht nicht.
func TestSetterWegeNahtKlein(t *testing.T) {
	s := kritikNahtSitzung(t, 25)
	k := document.Kasten{Bereich: document.R(document.Pt(492, 292), document.Pt(508, 308))}
	g, _ := document.MitDrehung(k, 45)
	x, y := s.sichtbarIn(g)
	t.Logf("Ausgang gedreht sichtbar %v %v", x, y)
	ziel := document.Pt(-275, 0) // Mitte nach x = 225, mitten im Abschnitt [200, 250)
	dg := s.begrenzeVerschieben(g, ziel)
	du := s.begrenzeVerschieben(k, ziel)
	zx, zy := s.sichtbarIn(Verschiebe(g, ziel))
	t.Logf("gedreht d=%v, ungedreht d=%v, Ziel gedreht sichtbar %v %v", dg, du, zx, zy)
	if dg.X > du.X+1 {
		t.Errorf("BEFUND: gedreht bleibt bei %v hängen, ungedreht kommt bis %v", dg.X, du.X)
	}
}

// G: Leistung über vielen Abschnitten.
func TestSetterWegeLeistung(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 8000, 8000)))
	if err != nil {
		t.Fatal(err)
	}
	var st []document.Streifen
	for i := 0; i < 30; i++ {
		st = append(st, document.Streifen{Von: 200 + i*250, Bis: 300 + i*250}, document.Streifen{Zeilen: true, Von: 200 + i*250, Bis: 300 + i*250})
	}
	if err := d.SetzeStreifen(st); err != nil {
		t.Fatal(err)
	}
	s := NeueSitzung(d)
	s.SetzeFenster(image.Pt(1200, 800))
	t.Logf("Zoom %v", s.Abb.Zoom)
	k := document.Kasten{Bereich: document.R(document.Pt(500, 500), document.Pt(7500, 7500))}
	g, _ := document.MitDrehung(k, 30)
	a := time.Now()
	x, y := s.sichtbarIn(g)
	t.Logf("sichtbarIn %v %v: %v", x, y, time.Since(a))
	a = time.Now()
	dd := s.begrenzeVerschieben(g, document.Pt(-20000, -20000))
	t.Logf("begrenzeVerschieben %v: %v", dd, time.Since(a))
}

// H: Leinwandrand: gedrehtes Objekt im Rand.
func TestSetterWegeRand(t *testing.T) {
	s, _, _ := sitzung(t)
	if err := s.D.SetzeZuschnitt(image.Rect(-100, -100, 300, 200)); err != nil {
		t.Fatal(err)
	}
	s.SetzeFenster(image.Pt(600, 500))
	t.Logf("Groesse %v Zoom %v", s.D.Groesse(), s.Abb.Zoom)
	k := document.Kasten{Bereich: document.R(document.Pt(-80, -80), document.Pt(-40, -40))}
	g, _ := document.MitDrehung(k, 45)
	ux, uy := s.sichtbarIn(k)
	x, y := s.sichtbarIn(g)
	t.Logf("im Rand: ungedreht %v %v, gedreht %v %v", ux, uy, x, y)
	if ux && uy && (!x || !y) {
		t.Errorf("BEFUND: gedreht im Leinwandrand unsichtbar")
	}
}

// Derselbe Regler bei zwei gewählten Pfeilen (Zug über mehrere): hält am letzten sichtbaren Wert.
func TestSetterWegeBreiteZugMehrere(t *testing.T) {
	s, _, _ := sitzung(t)
	var ids []int
	for _, x := range []float64{-12, -14} {
		p := document.GeraderPfeil(document.Pt(x, 20), document.Pt(x, 80), rot)
		p.Strich.Breite = 12
		id, err := s.D.Hinzufuegen(p)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	s.waehleNur(ids[0])
	s.SchalteGewaehlt(ids[1])
	if s.AnzahlGewaehlt() != 2 {
		t.Fatalf("%d gewählt", s.AnzahlGewaehlt())
	}
	if !s.BeginneBreiteZug() {
		t.Fatal("kein Zug")
	}
	s.BreiteZugSetze(1)
	s.BeendeBreiteZug()
	for _, id := range ids {
		if x, y := s.sichtbarIn(mussObjekt(t, s, id)); !x || !y {
			t.Errorf("Pfeil %d durch Regler über mehrere unsichtbar", id)
		}
	}
}
