// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Kritik A des Sprint-Abschlusses 14 (F-1481) zu c05e0515 (ADR-0062 Nachtrag 13, F-1479): „Der Drehgriff erscheint für alle
// Objekte nur im Werkzeug Auswählen.“ Über einen Rechtsklick auf ein Mitglied einer Gruppe sind mit einem
// Zeichenwerkzeug mehrere gewählt (ADR-0031 Nachtrag 22, F-1444). Sollwert: auch dann kein Drehgriff, und ein Klick an
// seiner Stelle setzt mit dem Werkzeug Nummer eine Nummer, statt die Gruppe zu drehen.
//
// Aufruf: go test ./internal/canvas -run TestDrehgriffGruppeNichtImZeichenwerkzeug -v
func TestDrehgriffGruppeNichtImZeichenwerkzeug(t *testing.T) {
	s := dreiKaesten(t)
	s.setzeAuswahl(2, []int{1, 2})
	if !s.Gruppieren() {
		t.Fatal("Gruppieren")
	}
	if !s.SetzeWerkzeug(WerkzeugNummer) {
		t.Fatal("Werkzeug")
	}
	if n := s.AnzahlGewaehlt(); n != 0 {
		t.Fatalf("nach dem Werkzeugwechsel %d gewählt", n)
	}
	o, _ := s.D.Objekt(1)
	g := o.Grenzen()
	mitte := s.Abb.ZuFenster(s.D.ZuAnsicht(document.Pt((g.Min.X+g.Max.X)/2, (g.Min.Y+g.Max.Y)/2)))
	if offen, objekt := s.KontextBei(mitte); !offen || !objekt {
		t.Fatalf("Rechtsklick auf das Gruppenmitglied: offen=%v objekt=%v", offen, objekt)
	}
	if s.Werkzeug != WerkzeugNummer || s.AnzahlGewaehlt() != 2 {
		t.Fatalf("Vorbedingung: Werkzeug %v, %d gewählt (erwartet Nummer und 2)", s.Werkzeug, s.AnzahlGewaehlt())
	}
	griff, _, ok := s.Drehgriff()
	if !ok {
		return // Sollzustand
	}
	t.Errorf("Drehgriff an der Gruppe im Werkzeug Nummer bei %v", griff)
	vor1, _ := s.D.Objekt(1)
	n := len(s.D.Objekte())
	s.Druecken(griff, TastePrimaer)
	s.Ziehen(griff.Plus(document.Pt(30, 20)))
	s.Loslassen(griff.Plus(document.Pt(30, 20)))
	nach1, _ := s.D.Objekt(1)
	if len(s.D.Objekte()) != n+1 {
		t.Errorf("Druck an der Stelle des Drehgriffs setzt keine Nummer (%d → %d Objekte)", n, len(s.D.Objekte()))
	}
	if !document.Gleich(vor1, nach1) {
		t.Errorf("der Druck hat die Gruppe gedreht: %v → %v", vor1.Grenzen(), nach1.Grenzen())
	}
}
