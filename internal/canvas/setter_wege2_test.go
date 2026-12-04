// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// C: Schnellstil in der Texteingabe.
func TestSetterWege2SchnellstilEingabe(t *testing.T) {
	var klein Schnellstil
	for _, st := range EingebauteSchnellstile(SchnellText) {
		t.Logf("Stil %q Grad %v", st.Kennung, st.Schriftgrad)
		if klein.Schriftgrad == 0 || st.Schriftgrad < klein.Schriftgrad {
			klein = st
		}
	}
	neu := func() (*Sitzung, int) {
		s, _, _ := sitzung(t)
		id, _ := s.D.Hinzufuegen(document.Text{Ort: document.Pt(-560, 20), Inhalt: strings.Repeat("x", 16), Schriftgrad: 72})
		s.waehleNur(id)
		x, y := s.sichtbarIn(mussObjekt(t, s, id))
		t.Logf("Ausgang %v: %v %v", mussObjekt(t, s, id).Grenzen(), x, y)
		if !x || !y {
			t.Fatal("Ausgang nicht sichtbar")
		}
		return s, id
	}
	s, id := neu()
	zahl := s.SetterAbgelehnt()
	ok := s.WendeSchnellstilAn(klein)
	o := mussObjekt(t, s, id)
	x, y := s.sichtbarIn(o)
	t.Logf("ohne Eingabe: ok=%v Grad %v sichtbar %v %v Ablehnungen %d", ok, o.(document.Text).Schriftgrad, x, y, s.SetterAbgelehnt()-zahl)

	s, id = neu()
	zahl = s.SetterAbgelehnt()
	if !s.TextBearbeiten() {
		t.Fatal("keine Eingabe")
	}
	s.WendeSchnellstilAn(klein)
	o = mussObjekt(t, s, id)
	x, y = s.sichtbarIn(o)
	t.Logf("in Eingabe: Grad %v Grenzen %v sichtbar %v %v Ablehnungen %d", o.(document.Text).Schriftgrad, o.Grenzen(), x, y, s.SetterAbgelehnt()-zahl)
	if !x || !y {
		t.Errorf("BEFUND: Schnellstil in der Eingabe macht den Text unsichtbar")
	}
	s.TextBestaetigen()
	o = mussObjekt(t, s, id)
	x, y = s.sichtbarIn(o)
	t.Logf("nach Bestätigen: Grenzen %v sichtbar %v %v", o.Grenzen(), x, y)
}

// F2b: kleines gedrehtes Objekt, Ziel auf der Naht: gedreht bleibt hängen?
func TestSetterWege2NahtKleinSprung(t *testing.T) {
	s := kritikNahtSitzung(t, 25)
	k := document.Kasten{Bereich: document.R(document.Pt(492, 292), document.Pt(508, 308))}
	g, _ := document.MitDrehung(k, 45)
	for _, dx := range []float64{-60, -80, -85, -90, -100, -150, -200, -240, -275} {
		dg := s.begrenzeVerschieben(g, document.Pt(dx, 0))
		du := s.begrenzeVerschieben(k, document.Pt(dx, 0))
		t.Logf("Ziel dx=%v: gedreht %v, ungedreht %v", dx, dg.X, du.X)
	}
}

// I: veraltete Ablehnung nach abgelehntem Setter: Druck im Bereichsmodus der Texterkennung setzt sie nicht zurück.
func TestSetterWege2VeralteteAblehnung(t *testing.T) {
	s, _, _ := sitzung(t)
	id := randText(t, s, -150)
	s.waehleNur(id)
	s.SetzeSchriftgrad(8)
	if s.Abgelehnt() == AblehnungSichtbar { // nur gezählt, nicht stehen gelassen (Kritik K-6)
		t.Errorf("Ablehnung des Setters bleibt in Abgelehnt stehen")
	}
	if !s.BeginneTextBereich() {
		t.Fatal("kein Bereichsmodus")
	}
	s.Druecken(f(30, 30), TastePrimaer)
	t.Logf("nach Druck im Bereichsmodus: %v (Sichtbar=%v)", s.Abgelehnt(), s.Abgelehnt() == AblehnungSichtbar)
	if s.Abgelehnt() == AblehnungSichtbar {
		t.Errorf("BEFUND: Ablehnung des Setters steht nach einem Druck im Bereichsmodus noch an (editor.go meldeAbgelehnt meldet sie erneut)")
	}
	s2, _, _ := sitzung(t)
	id = randText(t, s2, -150)
	s2.waehleNur(id)
	s2.SetzeSchriftgrad(8)
	s2.SetzeRuhe(true)
	s2.Druecken(f(30, 30), TastePrimaer)
	if s2.Abgelehnt() == AblehnungSichtbar {
		t.Errorf("BEFUND: ebenso bei ruhender Sitzung (Laden einer anderen Aufnahme)")
	}
}
