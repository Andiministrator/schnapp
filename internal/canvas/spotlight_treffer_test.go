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
	if !s.VerborgenesSpotlight() {
		t.Error("VerborgenesSpotlight nach dem Rechtsklick falsch")
	}
	s.waehleNur(0)
	// K-3: Die obere und linke Kante des sichtbaren Bilds gehören dazu (halboffen), die rechte nicht.
	for _, fall := range []struct {
		q    document.Punkt
		soll bool
	}{{document.Pt(0, 80), true}, {document.Pt(70, 0), true}, {document.Pt(89.5, 80), true}, {document.Pt(90, 80), false}} {
		if id, ok := s.trefferKontext(fall.q); ok != fall.soll || ok && id != sp {
			t.Errorf("Kante %v: %d %v, Soll %v", fall.q, id, ok, fall.soll)
		}
	}
	// Linksklick, Zeiger und Doppelklick: freie Fläche bleibt frei (Auswahlrahmen, K-4).
	if id, ok := s.treffer(document.Pt(70, 80)); ok {
		t.Errorf("Linksklick frei trifft %d", id)
	}
	s.SetzeWerkzeug(WerkzeugAuswahl)
	klick(s, f(70, 80), false)
	if s.Auswahl != 0 {
		t.Errorf("Linksklick frei wählt %d", s.Auswahl)
	}
	frei := f(70, 80)
	if z := s.Zeiger(&frei); z != ZeigerStandard {
		t.Errorf("Zeiger über freier Fläche %v", z)
	}
	s.Druecken(f(70, 80), TastePrimaer)
	s.Ziehen(f(75, 85))
	if s.zug != zugRahmen {
		t.Errorf("Ziehen auf freier Fläche: Zug %v, Soll Auswahlrahmen", s.zug)
	}
	s.Loslassen(f(80, 90))
	s.waehleNur(0)
	s.SetzeWerkzeug(WerkzeugText) // Klick auf freie Fläche legt einen neuen Text an, wählt nicht das Spotlight
	klick(s, f(70, 80), false)
	if s.Auswahl == sp {
		t.Error("Textwerkzeug greift das verborgene Spotlight")
	}
	s.TextAbbrechen()
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(0)
	klick(s, f(70, 80), false)
	klick(s, f(70, 80), false) // Doppelklick
	if s.Auswahl == sp {
		t.Error("Doppelklick greift das verborgene Spotlight")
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
	// Verify V-2: Ein verborgenes Spotlight über einem sichtbaren greift der Rechtsklick nicht dort, wo er das
	// sichtbare trifft.
	oben, _ := s.D.Hinzufuegen(spotlight(document.R(document.Pt(150, 20), document.Pt(190, 80))))
	if id, _ := s.trefferKontext(document.Pt(70, 20)); id != sicht {
		t.Errorf("heller Bereich unter verborgenem Spotlight %d, Soll %d", id, sicht)
	}
	if id, _ := s.trefferKontext(document.Pt(70, 80)); id != oben {
		t.Errorf("freie Fläche %d, Soll das oberste verborgene %d", id, oben)
	}
	if s.waehleNur(sicht); s.VerborgenesSpotlight() {
		t.Error("sichtbares Spotlight gilt als verborgen")
	}
	if s.waehleNur(k); s.VerborgenesSpotlight() {
		t.Error("Kasten gilt als verborgenes Spotlight")
	}
	versteckt, _ := s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(150, 20), document.Pt(190, 80)),
		Fuellung: SpotlightDunkel})
	if s.waehleNur(versteckt); s.VerborgenesSpotlight() {
		t.Error("verborgener Kasten gilt als verborgenes Spotlight")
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
	// Das Werkzeug merkt es auch bei mehreren (unten geprüft): vorher wieder deckend stellen.
	s.aendereStil(WerkzeugSpotlight, func(st *Stil) { st.Farbe.A = 255 })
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
	if st := s.stilVon(WerkzeugSpotlight); st.Farbe.A != 0 { // das Werkzeug merkt „Keine“ (tools.ini, K-5)
		t.Errorf("Werkzeugstil %+v", st.Farbe)
	}
	// Sperre: während des Speicherns und im Zug wirkt „Keine“ nicht.
	b2 := mustKasten(t, s, ib)
	b2.Strich.Farbe.A = 255
	if err := s.D.Ersetzen(b2); err != nil {
		t.Fatal(err)
	}
	s.waehleNur(ib)
	s.SetzeFeld(FeldVordergrund)
	if _, err := s.SpeichernJetzt(); err != nil {
		t.Fatal(err)
	}
	if s.KeineFarbe() || mustKasten(t, s, ib).Strich.Farbe.A == 0 {
		t.Error("„Keine“ während des Speicherns")
	}
	s.SpeichernEnde(false, nil)
	s.setzeAuswahl(ib, []int{ia})
	s.SetzeFeld(FeldVordergrund)
	s.Druecken(f(135, 75), TastePrimaer)
	s.Ziehen(f(140, 80))
	if !s.Zieht() || s.KeineFarbe() {
		t.Error("„Keine“ im Zug")
	}
	s.Loslassen(f(140, 80))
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
