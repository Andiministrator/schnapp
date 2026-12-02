// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"reflect"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0023 Nachtrag 23 (Karte #422): Der gezogene Rahmen des Zuschneidens bleibt offen und lässt sich an seinen
// Griffen nachziehen; erst Enter übernimmt ihn als einen Schritt, Rückgängig holt ihn zurück.
func TestZuschnittOffenEnter(t *testing.T) {
	s := verlaufSitzung(t)
	s.SetzeWerkzeug(WerkzeugZuschneiden)
	ziehOffen(s, fv(s, 20, 10), fv(s, 120, 60))
	if s.D.Zuschnitt() != image.Rect(0, 0, 200, 100) || s.Geaendert() {
		t.Fatalf("schon beim Loslassen zugeschnitten: %v", s.D.Zuschnitt())
	}
	if !s.RahmenOffen() {
		t.Fatal("kein offener Rahmen")
	}
	if a, b, ok := s.ZuschnittRahmen(); !ok || a != fv(s, 20, 10) || b != fv(s, 120, 60) {
		t.Errorf("gezeigter Rahmen %v %v %v", a, b, ok)
	}
	// Rechte Kante des offenen Rahmens nach innen: der Rahmen ändert sich, der Zuschnitt noch nicht.
	ziehOffen(s, fv(s, 120, 35), fv(s, 100, 35))
	if s.D.Zuschnitt() != image.Rect(0, 0, 200, 100) {
		t.Fatalf("Griff hat zugeschnitten: %v", s.D.Zuschnitt())
	}
	if a, b, ok := s.ZuschnittRahmen(); !ok || a != fv(s, 20, 10) || b != fv(s, 100, 60) {
		t.Errorf("nachgezogener Rahmen %v %v", a, b)
	}
	if !s.Enter(false) {
		t.Fatal("Enter ohne Wirkung")
	}
	if z := s.D.Zuschnitt(); z != image.Rect(20, 10, 100, 60) {
		t.Fatalf("Zuschnitt %v, Soll (20,10)-(100,60)", z)
	}
	if s.RahmenOffen() {
		t.Error("Rahmen nach Enter noch offen")
	}
	if n := schritte(t, s); n != 1 {
		t.Errorf("%d Schritte, Soll 1", n)
	}
}

// Ein Klick (Druck ohne Ziehen) lässt den offenen Rahmen stehen; der Doppelklick übernimmt ihn, statt den Zuschnitt
// aufzuheben. Ohne offenen Rahmen bleibt Doppelklick „Ganzes Bild“.
func TestZuschnittOffenDoppelklick(t *testing.T) {
	s := verlaufSitzung(t)
	s.SetzeWerkzeug(WerkzeugZuschneiden)
	ziehOffen(s, fv(s, 20, 10), fv(s, 120, 60))
	p := fv(s, 70, 35)
	s.Druecken(p, TastePrimaer)
	s.Loslassen(p)
	ziehOffen(s, p, p.Plus(document.Pt(4, 4))) // Ziehen über der Schwelle, unter der Mindestgröße: ebenso
	if !s.RahmenOffen() {
		t.Fatal("Klick hat den Rahmen verworfen")
	}
	s.Doppelklick(p)
	s.Loslassen(p)
	if z := s.D.Zuschnitt(); z != image.Rect(20, 10, 120, 60) {
		t.Fatalf("Zuschnitt nach Doppelklick %v", z)
	}
	q := fv(s, 30, 30)
	s.Doppelklick(q)
	s.Loslassen(q)
	if z := s.D.Zuschnitt(); z != image.Rect(0, 0, 200, 100) {
		t.Errorf("Doppelklick ohne offenen Rahmen: Zuschnitt %v, Soll ganz", z)
	}
}

// Esc verwirft den offenen Rahmen und bleibt beim Werkzeug; erst ein zweites Esc verlässt es. Rückgängig mit offenem
// Rahmen nimmt nur ihn weg, nicht den Schritt davor.
func TestZuschnittOffenVerwerfen(t *testing.T) {
	s := verlaufSitzung(t)
	s.SetzeWerkzeug(WerkzeugZuschneiden)
	zieh(s, fv(s, 20, 10), fv(s, 120, 60)) // übernommen
	ziehOffen(s, fv(s, 40, 20), fv(s, 80, 50))
	s.Esc()
	if s.RahmenOffen() || s.Werkzeug != WerkzeugZuschneiden || s.D.Zuschnitt() != image.Rect(20, 10, 120, 60) {
		t.Fatalf("nach Esc: offen %v, Werkzeug %v, Zuschnitt %v", s.RahmenOffen(), s.Werkzeug, s.D.Zuschnitt())
	}
	if _, _, ok := s.Rahmen(); ok {
		t.Error("verworfener Rahmen noch gezeigt")
	}
	ziehOffen(s, fv(s, 40, 20), fv(s, 80, 50))
	if !s.Rueckgaengig() || s.RahmenOffen() || s.D.Zuschnitt() != image.Rect(20, 10, 120, 60) {
		t.Fatalf("Rückgängig mit offenem Rahmen: offen %v, Zuschnitt %v", s.RahmenOffen(), s.D.Zuschnitt())
	}
	if !s.Rueckgaengig() || s.D.Zuschnitt() != image.Rect(0, 0, 200, 100) {
		t.Errorf("zweites Rückgängig: Zuschnitt %v", s.D.Zuschnitt())
	}
	// Wiederholen ändert den Stand: ein offener Rahmen gilt danach nicht mehr.
	ziehOffen(s, fv(s, 40, 20), fv(s, 80, 50))
	if !s.Wiederholen() || s.RahmenOffen() || s.D.Zuschnitt() != image.Rect(20, 10, 120, 60) {
		t.Fatalf("Wiederholen mit offenem Rahmen: offen %v, Zuschnitt %v", s.RahmenOffen(), s.D.Zuschnitt())
	}
	s.Esc()
	if s.Werkzeug != WerkzeugAuswahl {
		t.Errorf("Esc ohne offenen Rahmen: Werkzeug %v", s.Werkzeug)
	}
}

// Werkzeugwechsel und alles, was eine Eingabe bestätigt (Speichern, Export, Wechsel der Aufnahme über
// TextBestaetigen), übernehmen den offenen Rahmen (Andi, 02.12.2026: nur Esc bricht ab).
func TestZuschnittOffenUebernehmenBeiWechsel(t *testing.T) {
	s := verlaufSitzung(t)
	s.SetzeWerkzeug(WerkzeugZuschneiden)
	ziehOffen(s, fv(s, 30, 20), fv(s, 170, 80))
	s.SetzeWerkzeug(WerkzeugPfeil)
	if z := s.D.Zuschnitt(); z != image.Rect(30, 20, 170, 80) {
		t.Fatalf("Werkzeugwechsel: Zuschnitt %v", z)
	}
	s.SetzeWerkzeug(WerkzeugStauchen)
	vor := s.D.Stand()
	ziehOffen(s, fv(s, 50, 25), fv(s, 51, 40))
	if s.D.Stand() != vor || !s.RahmenOffen() {
		t.Fatal("Band schon beim Loslassen herausgenommen oder nicht offen")
	}
	if !s.TextBestaetigen() || s.D.Stand() == vor || s.RahmenOffen() {
		t.Errorf("TextBestaetigen: Streifen %v, Zuschnitt %v", s.D.Streifen(), s.D.Zuschnitt())
	}
}

// Stauchen: das Band bleibt offen und sichtbar, ein neues Band ersetzt es (ein Klick nicht), Enter nimmt es heraus.
func TestStauchenOffen(t *testing.T) {
	s := verlaufSitzung(t)
	s.SetzeWerkzeug(WerkzeugStauchen)
	ziehOffen(s, f(30, 24.3), f(35, 43.6))
	if len(s.D.Streifen()) != 0 || !s.RahmenOffen() {
		t.Fatalf("Streifen %v, offen %v", s.D.Streifen(), s.RahmenOffen())
	}
	if a, b, ok := s.Rahmen(); !ok || a != f(0, 24) || b != f(200, 44) {
		t.Errorf("offenes Band %v %v %v", a, b, ok)
	}
	ziehOffen(s, f(30, 60), f(35, 70))
	s.Druecken(f(50, 50), TastePrimaer) // Klick: das Band bleibt
	s.Loslassen(f(50, 50))
	if !s.Enter(false) {
		t.Fatal("Enter ohne Wirkung")
	}
	if st := s.D.Streifen(); !reflect.DeepEqual(st, []document.Streifen{{Zeilen: true, Von: 60, Bis: 70}}) {
		t.Errorf("Streifen %v, Soll nur das zweite Band", st)
	}
	if n := schritte(t, s); n != 1 {
		t.Errorf("%d Schritte, Soll 1", n)
	}
}
