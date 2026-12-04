// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

// F-1395: Setter der Leiste halten die Regel MinSichtbar wie Verschieben, Griffe und Drehen — ein Text am Bildrand
// verschwindet nicht durch einen kleineren Schriftgrad ganz aus dem sichtbaren Bild. Ein Objekt, das schon unsichtbar
// war (geladene Datei), bleibt setzbar.

import (
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

func randText(t *testing.T, s *Sitzung, x float64) int {
	t.Helper()
	id, err := s.D.Hinzufuegen(document.Text{Ort: document.Pt(x, 40), Inhalt: strings.Repeat("x", 16), Schriftgrad: 40})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestSetterHaltenSichtbar(t *testing.T) {
	s, _, _ := sitzung(t)
	id := randText(t, s, -150) // ragt von links ins Bild; mit Grad 8 läge es ganz links davor
	s.Auswahl = id
	if x, y := s.sichtbarIn(mussObjekt(t, s, id)); !x || !y {
		t.Fatal("Ausgang nicht sichtbar")
	}
	vor, zahl := s.D.Stand(), s.SetterAbgelehnt()
	if s.SetzeSchriftgrad(8) || s.D.Stand() != vor {
		t.Errorf("Schriftgrad 8 angenommen")
	}
	if s.SetterAbgelehnt() != zahl+1 || s.Abgelehnt() == AblehnungSichtbar { // gezählt, abgelehnt bleibt nicht stehen (K-6)
		t.Errorf("Ablehnung nicht gemerkt: %d, %v", s.SetterAbgelehnt()-zahl, s.Abgelehnt())
	}
	if !s.SetzeSchriftgrad(30) {
		t.Errorf("Schriftgrad 30 (bleibt sichtbar) abgelehnt")
	}

	// Mehrere: einer würde verschwinden → keiner ändert sich.
	b := randText(t, s, 20)
	s.Auswahl = id
	s.SchalteGewaehlt(b)
	if s.AnzahlGewaehlt() != 2 {
		t.Fatalf("%d gewählt", s.AnzahlGewaehlt())
	}
	vor, zahl = s.D.Stand(), s.SetterAbgelehnt()
	if s.SetzeSchriftgrad(8) || s.D.Stand() != vor || s.SetterAbgelehnt() != zahl+1 {
		t.Errorf("mehrere: angenommen oder ohne Ablehnung")
	}
	if !s.SetzeSchriftgrad(24) {
		t.Errorf("mehrere: Grad 24 abgelehnt")
	}
}

// Ein schon unsichtbarer Text (etwa aus einer Datei) bleibt setzbar: Die Regel verlangt nur, dass Sichtbares sichtbar
// bleibt (wie drehungSichtbar).
func TestSetterUnsichtbarBleibtSetzbar(t *testing.T) {
	s, _, _ := sitzung(t)
	id, err := s.D.Hinzufuegen(document.Text{Ort: document.Pt(-500, 40), Inhalt: "x", Schriftgrad: 20})
	if err != nil {
		t.Fatal(err)
	}
	s.Auswahl = id
	zahl := s.SetterAbgelehnt()
	if !s.SetzeSchriftgrad(10) || s.SetterAbgelehnt() != zahl {
		t.Error("unsichtbarer Text nicht setzbar")
	}
}

func mussObjekt(t *testing.T, s *Sitzung, id int) document.Objekt {
	t.Helper()
	o, ok := s.D.Objekt(id)
	if !ok {
		t.Fatal("Objekt fehlt")
	}
	return o
}

// In der Texteingabe gilt dasselbe für Stiländerungen der Leiste (Tippen selbst prüft nicht).
func TestSetterSichtbarInDerEingabe(t *testing.T) {
	s, _, _ := sitzung(t)
	id := randText(t, s, -150)
	s.Auswahl = id
	if !s.TextBearbeiten() {
		t.Fatal("keine Eingabe")
	}
	zahl := s.SetterAbgelehnt()
	s.SetzeSchriftgrad(8)
	if o := mussObjekt(t, s, id).(document.Text); o.Schriftgrad != 40 || s.SetterAbgelehnt() != zahl+1 {
		t.Errorf("Eingabe: Grad %v, Ablehnungen %d", o.Schriftgrad, s.SetterAbgelehnt()-zahl)
	}
	s.SetzeSchriftgrad(30)
	if o := mussObjekt(t, s, id).(document.Text); o.Schriftgrad != 30 {
		t.Errorf("Eingabe: Grad 30 nicht gesetzt (%v)", o.Schriftgrad)
	}
}
