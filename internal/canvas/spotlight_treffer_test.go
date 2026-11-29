// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0053 Nachtrag 4 (F-1110): Spotlights kommen im Treffer nach allen übrigen Objekten (b); ist ihr heller Bereich
// ganz verborgen, greift sie der Rechtsklick im sichtbaren Bild und sie zählen zu den verborgenen Beschriftungen (a);
// ihr Rand lässt sich auf „Keine“ stellen (c).

func spotlight(r document.Rechteck) document.Kasten {
	return document.Kasten{Bereich: r, Aussen: true, Fuellung: SpotlightDunkel}
}

func TestSpotlightTrefferNachAllenAnderen(t *testing.T) {
	s, k, p := sitzung(t) // Kasten 10..50 gefüllt, Pfeil (100,50)–(180,50)
	sp, err := s.D.Hinzufuegen(spotlight(document.R(document.Pt(90, 30), document.Pt(190, 70))))
	if err != nil {
		t.Fatal(err)
	}
	obj := s.D.Objekte()
	for _, fall := range []struct {
		name string
		q    document.Punkt
		soll int
	}{
		{"Pfeil unter dem hellen Bereich", document.Pt(140, 50), p},
		{"heller Bereich ohne anderes", document.Pt(140, 35), sp},
		{"Kasten in der dunklen Fläche", document.Pt(30, 30), k},
	} {
		if id, ok := Treffer(obj, fall.q, 1); !ok || id != fall.soll {
			t.Errorf("%s: %d %v, Soll %d", fall.name, id, ok, fall.soll)
		}
	}
	if _, ok := Treffer(obj, document.Pt(70, 90), 1); ok {
		t.Error("dunkle Fläche ohne Objekt getroffen")
	}
	// Zwei Spotlights übereinander: das obere zuerst.
	sp2, _ := s.D.Hinzufuegen(spotlight(document.R(document.Pt(120, 32), document.Pt(160, 45))))
	if id, _ := Treffer(s.D.Objekte(), document.Pt(140, 35), 1); id != sp2 {
		t.Errorf("oberes Spotlight %d, Soll %d", id, sp2)
	}
	// Ein Linksklick im Werkzeug Auswählen folgt derselben Rangfolge.
	s.SetzeWerkzeug(WerkzeugAuswahl)
	klick(s, f(140, 50), false)
	if s.Auswahl != p {
		t.Errorf("Klick auf den Pfeil wählt %d, Soll %d", s.Auswahl, p)
	}
}

func TestSpotlightVerborgenerBereich(t *testing.T) {
	s, k, _ := sitzung(t)
	if err := s.D.SetzeZuschnitt(image.Rect(0, 0, 90, 100)); err != nil {
		t.Fatal(err)
	}
	vorher := s.VerborgeneObjekte()
	sp, _ := s.D.Hinzufuegen(spotlight(document.R(document.Pt(150, 20), document.Pt(190, 80))))
	if s.D.SpotlightBereichSichtbar(mustKasten(t, s, sp)) {
		t.Fatal("heller Bereich sichtbar")
	}
	if n := s.VerborgeneObjekte(); n != vorher+1 {
		t.Errorf("verborgen %d, Soll %d", n, vorher+1)
	}
	// Rechtsklick: im sichtbaren Bild auf freier Fläche das Spotlight, über einem Objekt das Objekt, außerhalb des
	// Zuschnitts nichts.
	if id, ok := s.trefferKontext(document.Pt(70, 80)); !ok || id != sp {
		t.Errorf("Rechtsklick frei %d %v, Soll %d", id, ok, sp)
	}
	if id, _ := s.trefferKontext(document.Pt(30, 30)); id != k {
		t.Errorf("Rechtsklick auf den Kasten %d, Soll %d", id, k)
	}
	if id, ok := s.trefferKontext(document.Pt(120, 90)); ok {
		t.Errorf("Rechtsklick außerhalb des Zuschnitts trifft %d", id)
	}
	// Über KontextBei (Fensterpunkt): das Kontextmenü gilt dem Spotlight.
	if offen, objekt := s.KontextBei(f(70, 80)); !offen || !objekt || s.Auswahl != sp {
		t.Errorf("KontextBei: offen %v, Objekt %v, Auswahl %d (Soll %d)", offen, objekt, s.Auswahl, sp)
	}
	s.waehleNur(0)
	// Linksklick: freie Fläche bleibt frei (Auswahlrahmen).
	if id, ok := s.treffer(document.Pt(70, 80)); ok {
		t.Errorf("Linksklick frei trifft %d", id)
	}
	// Sichtbarer heller Bereich: kein Griff über die ganze Fläche, nicht verborgen.
	sicht, _ := s.D.Hinzufuegen(spotlight(document.R(document.Pt(60, 10), document.Pt(80, 30))))
	if id, ok := s.trefferKontext(document.Pt(70, 80)); !ok || id != sp {
		t.Errorf("mit sichtbarem Spotlight %d %v, Soll %d", id, ok, sp)
	}
	if id, _ := s.trefferKontext(document.Pt(70, 20)); id != sicht {
		t.Errorf("heller Bereich %d, Soll %d", id, sicht)
	}
	if n := s.VerborgeneObjekte(); n != vorher+1 {
		t.Errorf("verborgen mit sichtbarem Spotlight %d, Soll %d", n, vorher+1)
	}
}

func mustKasten(t *testing.T, s *Sitzung, id int) document.Kasten {
	t.Helper()
	o, ok := s.D.Objekt(id)
	k, ist := o.(document.Kasten)
	if !ok || !ist {
		t.Fatalf("kein Kasten %d", id)
	}
	return k
}

func TestSpotlightRandKeine(t *testing.T) {
	s, _, p := sitzung(t)
	rand := document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 3}
	a := spotlight(document.R(document.Pt(60, 10), document.Pt(90, 40)))
	a.Strich = rand
	b := spotlight(document.R(document.Pt(120, 60), document.Pt(150, 90)))
	b.Strich = rand
	ia, _ := s.D.Hinzufuegen(a)
	ib, _ := s.D.Hinzufuegen(b)
	s.SetzeWerkzeug(WerkzeugAuswahl)

	s.waehleNur(p) // Pfeil: Farbe ohne „Keine“
	s.SetzeFeld(FeldVordergrund)
	if s.KeineMoeglich() || s.KeineFarbe() {
		t.Error("„Keine“ für die Farbe eines Pfeils")
	}
	s.waehleNur(ia)
	s.SetzeFeld(FeldVordergrund)
	if !s.KeineMoeglich() || !s.KeineFarbe() {
		t.Fatal("„Keine“ für den Rand eines Spotlights fehlt")
	}
	if k := mustKasten(t, s, ia); k.Strich.Farbe.A != 0 || k.Strich.Farbe.R != 200 || k.Fuellung != SpotlightDunkel {
		t.Errorf("Rand %+v, Füllung %+v", k.Strich, k.Fuellung)
	}
	// Mehrere: nur wenn alle Träger der Farbe Spotlights sind.
	s.setzeAuswahl(ib, []int{ia, p})
	s.SetzeFeld(FeldVordergrund)
	if s.KeineMoeglich() {
		t.Error("„Keine“ mit einem Pfeil in der Auswahl")
	}
	s.setzeAuswahl(ib, []int{ia})
	s.SetzeFeld(FeldVordergrund)
	if !s.KeineMoeglich() || !s.KeineFarbe() {
		t.Fatal("„Keine“ für zwei Spotlights")
	}
	if k := mustKasten(t, s, ib); k.Strich.Farbe.A != 0 {
		t.Errorf("zweites Spotlight %+v", k.Strich)
	}
	// Ohne Objekt: das Werkzeug Spotlight.
	s.SetzeWerkzeug(WerkzeugSpotlight)
	s.SetzeFeld(FeldVordergrund)
	if !s.KeineMoeglich() {
		t.Error("„Keine“ im Werkzeug Spotlight")
	}
	s.SetzeWerkzeug(WerkzeugKasten)
	s.SetzeFeld(FeldVordergrund)
	if s.KeineMoeglich() {
		t.Error("„Keine“ für die Farbe des Kastens")
	}
	// Die Füllung bleibt wie bisher.
	s.SetzeFeld(FeldFuellung)
	if !s.KeineMoeglich() {
		t.Error("„Keine“ für die Füllung des Kastens fehlt")
	}
}
