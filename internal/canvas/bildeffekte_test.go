// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0060 Punkt 10: Schalten ist je ein Rückgängig-Schritt mit den Voreinstellungen mal Faktor des Originals;
// Ausschalten setzt den Nullwert. Die Fußzeile nennt die Ausgabegröße, Einpassen umfasst die Effekte.
func TestSchalteBildeffekt(t *testing.T) {
	s, _, _ := sitzung(t)
	ohne := s.Abb
	for _, w := range []Bildeffekt{EffektRahmen, EffektEcken, EffektSchatten} {
		if s.BildeffektAn(w) {
			t.Fatalf("%v vorher an", w)
		}
		if an, ok := s.SchalteBildeffekt(w); !an || !ok || !s.BildeffektAn(w) {
			t.Fatalf("%v: an %v ok %v", w, an, ok)
		}
	}
	e := s.D.Bildeffekte()
	soll := document.Bildeffekte{Rahmen: document.StandardRahmen, RahmenFarbe: document.StandardRahmenFarbe,
		Ecken: document.StandardEcken, Schatten: document.StandardBildschatten(1)}
	if e != soll {
		t.Errorf("Effekte %+v, soll %+v", e, soll)
	}
	if !s.Ungesichert() || s.D.Groesse() != image.Pt(200, 100) {
		t.Error("ungesichert erwartet, Ansicht unverändert")
	}
	if a := feldBild(s).Ausgabe; a != s.D.AusgabeGroesse() || a == s.D.Groesse() {
		t.Errorf("Feld Bild Ausgabe %v", a)
	}
	// Eingepasst wird mit den Effekten: kleinerer Zoom als ohne.
	s.SetzeFenster(image.Pt(248, 148))
	if !(s.Abb.Zoom < ohne.Zoom) {
		t.Errorf("Zoom mit Effekten %v, ohne %v", s.Abb.Zoom, ohne.Zoom)
	}
	if an, ok := s.SchalteBildeffekt(EffektRahmen); an || !ok || s.D.Bildeffekte().Rahmen != 0 ||
		s.D.Bildeffekte().RahmenFarbe != (color.NRGBA{}) {
		t.Errorf("Rahmen aus: %+v", s.D.Bildeffekte())
	}
	for range 3 {
		if err := s.D.Rueckgaengig(); err != nil {
			t.Fatal(err)
		}
	}
	if s.BildeffektAn(EffektEcken) || !s.BildeffektAn(EffektRahmen) {
		t.Errorf("nach dreimal Rückgängig %+v", s.D.Bildeffekte())
	}
}

// Die Voreinstellungen wachsen mit dem Faktor des Originals (4K: 2).
func TestBildeffektFaktor(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 3840, 2160)))
	if err != nil {
		t.Fatal(err)
	}
	s := NeueSitzung(d)
	s.SchalteBildeffekt(EffektRahmen)
	s.SchalteBildeffekt(EffektEcken)
	s.SchalteBildeffekt(EffektSchatten)
	e := d.Bildeffekte()
	if e.Rahmen != 2*document.StandardRahmen || e.Ecken != 2*document.StandardEcken ||
		e.Schatten != document.StandardBildschatten(2) {
		t.Errorf("Faktor 2: %+v", e)
	}
}

// Während eines Zugs geht nichts (wie alle Menüaktionen am Dokument).
func TestBildeffektImZug(t *testing.T) {
	s, k, _ := sitzung(t)
	s.Druecken(document.Pt(30+24, 30+24), TastePrimaer)
	s.Ziehen(document.Pt(40+24, 40+24))
	if !s.Zieht() {
		t.Fatalf("kein Zug auf Objekt %d", k)
	}
	if s.KannBildeffekt() {
		t.Error("im Zug an")
	}
	if _, ok := s.SchalteBildeffekt(EffektRahmen); ok || s.BildeffektAn(EffektRahmen) {
		t.Error("im Zug geschaltet")
	}
	s.Loslassen(document.Pt(40+24, 40+24))
	if !s.KannBildeffekt() {
		t.Error("nach dem Zug grau")
	}
}

// Beim Zuschneiden umfasst EffektFlaeche nur die Bildfläche (Vollansicht), sonst den Effektrahmen.
func TestEffektFlaeche(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SchalteBildeffekt(EffektRahmen)
	if f := s.EffektFlaeche(); f != image.Rect(-4, -4, 204, 104) {
		t.Errorf("Effektfläche %v", f)
	}
	s.SetzeWerkzeug(WerkzeugZuschneiden)
	if f := s.EffektFlaeche(); f != s.Bildflaeche() {
		t.Errorf("beim Zuschneiden %v, Bildfläche %v", f, s.Bildflaeche())
	}
}
