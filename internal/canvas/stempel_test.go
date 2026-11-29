// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"math"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// ADR-0052 Punkt 6: Ein Klick setzt den Stempel mittig in der Größe des Stils, Ziehen verschiebt ihn, ein
// Rückgängig-Schritt entfernt ihn; Treffer im ganzen Bereich.
func TestStempelSetzen(t *testing.T) {
	s := blasenSitzung(t)
	s.SchalteEinrasten()
	s.SetzeWerkzeug(WerkzeugStempel)
	s.Druecken(f(100, 100), TastePrimaer)
	s.Ziehen(f(120, 110))
	s.Loslassen(f(130, 120))
	st, ok := letztes(t, s).(document.Stempel)
	if !ok {
		t.Fatalf("kein Stempel: %T", letztes(t, s))
	}
	want := document.R(document.Pt(106, 96), document.Pt(154, 144)) // Mitte (130, 120), 48 px
	if st.Bereich != want || st.Name != "check" {
		t.Errorf("Stempel %q in %v, Soll check in %v", st.Name, st.Bereich, want)
	}
	if v, g := StempelFarben("check"); st.Farbe != v || st.Grund != g {
		t.Errorf("Farben %v/%v, Soll die des Zeichens", st.Farbe, st.Grund)
	}
	if id, ok := Treffer(s.D.Objekte(), document.Pt(108, 98), 0); !ok || id != st.ID {
		t.Error("Ecke des Bereichs trifft nicht")
	}
	if !s.Rueckgaengig() || len(s.D.Objekte()) != 0 {
		t.Error("ein Rückgängig entfernt den Stempel nicht")
	}
}

// ADR-0052 Punkt 7: Ein Zeichen wählen setzt Zeichen und Standardfarben des Werkzeugs und ändert gewählte Stempel in
// einem Schritt; die Größenstufe wirkt um die Mitte; ein unbekanntes Zeichen wird abgelehnt.
func TestStempelZeichenUndGroesse(t *testing.T) {
	s := blasenSitzung(t)
	a, _ := s.D.Hinzufuegen(document.Stempel{Name: "check", Bereich: document.R(document.Pt(10, 10), document.Pt(58, 58))})
	b, _ := s.D.Hinzufuegen(document.Stempel{Name: "info", Bereich: document.R(document.Pt(100, 10), document.Pt(148, 58))})
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.WaehleAlle()
	vor := s.D.Stand()
	if !s.SetzeStempelzeichen("warning") {
		t.Fatal("Zeichen nicht gesetzt")
	}
	vorn, grund := StempelFarben("warning")
	for _, id := range []int{a, b} {
		o, _ := s.D.Objekt(id)
		if v := o.(document.Stempel); v.Name != "warning" || v.Farbe != vorn || v.Grund != grund {
			t.Errorf("Stempel %d: %+v", id, v)
		}
	}
	if s.stilVon(WerkzeugStempel).Stempel != "warning" || s.stilVon(WerkzeugStempel).Fuellung != grund {
		t.Error("Stil des Werkzeugs nicht gemerkt")
	}
	s.Rueckgaengig()
	if s.D.Stand() != vor {
		t.Error("Zeichenwechsel ist nicht ein Schritt")
	}
	if s.SetzeStempelzeichen("rocket") {
		t.Error("unbekanntes Zeichen angenommen")
	}
	s.WaehleAlle()
	if !s.StempelGroessenStufe(1) {
		t.Fatal("Größenstufe wirkt nicht")
	}
	o, _ := s.D.Objekt(a)
	if r := o.(document.Stempel).Bereich; r != document.R(document.Pt(6, 6), document.Pt(62, 62)) {
		t.Errorf("Größe +8 um die Mitte: %v", r)
	}
	if g := s.stilVon(WerkzeugStempel).Stempelgroesse; g != 56 {
		t.Errorf("Stilgröße %v, Soll 56", g)
	}
}

// ADR-0052 Punkt 6: Eckgriffe halten das Seitenverhältnis, die gegenüberliegende Ecke bleibt, mindestens MinStempel.
func TestStempelGriffe(t *testing.T) {
	v := document.Stempel{Name: "star", Bereich: document.R(document.Pt(100, 100), document.Pt(160, 130))}
	if g := Griffe(v); len(g) != 4 || g[2].Ort != document.Pt(160, 130) {
		t.Fatalf("Griffe %v", g)
	}
	n := ZieheGriff(v, GriffSO, document.Pt(190, 140)).(document.Stempel)
	if n.Bereich != document.R(document.Pt(100, 100), document.Pt(190, 145)) { // Faktor 1,5 nach x
		t.Errorf("SO gezogen: %v", n.Bereich)
	}
	n = ZieheGriff(v, GriffNW, document.Pt(159, 129)).(document.Stempel)
	if math.Abs(n.Bereich.Hoehe()-document.MinStempel) > 1e-9 || n.Bereich.Max != document.Pt(160, 130) {
		t.Errorf("NW fast auf die Gegenecke: %v", n.Bereich)
	}
}

// tools.ini: Zeichen und Größe des Stempels über Sitzungen (ADR-0052 Punkt 7); ein unbekanntes Zeichen bleibt beim
// Standard.
func TestStempelWerkzeugStil(t *testing.T) {
	s := blasenSitzung(t)
	s.SetzeWerkzeug(WerkzeugStempel)
	s.SetzeStempelzeichen("heart")
	s.StempelGroessenStufe(-1)
	var gefunden *settings.WerkzeugStil
	for _, e := range s.WerkzeugStile() {
		if e.Art == settings.ArtStempel {
			e := e
			gefunden = &e
		}
	}
	if gefunden == nil || gefunden.Stempel != "heart" || gefunden.Stempelgroesse != 40 {
		t.Fatalf("tools.ini-Stil %+v", gefunden)
	}
	t2 := blasenSitzung(t)
	t2.SetzeWerkzeugStile([]settings.WerkzeugStil{*gefunden})
	if st := t2.stilVon(WerkzeugStempel); st.Stempel != "heart" || st.Stempelgroesse != 40 {
		t.Errorf("geladen %q %v", st.Stempel, st.Stempelgroesse)
	}
	gefunden.Stempel = "rocket"
	t3 := blasenSitzung(t)
	t3.SetzeWerkzeugStile([]settings.WerkzeugStil{*gefunden})
	if st := t3.stilVon(WerkzeugStempel); st.Stempel != StandardStempel {
		t.Errorf("unbekanntes Zeichen übernommen: %q", st.Stempel)
	}
}

// Die Stempelgröße wächst wie Strich und Schrift mit dem Faktor des Bilds (ADR-0052 Punkt 6: 48 px mal Faktor).
func TestStempelgroesseMitFaktor(t *testing.T) {
	if g := StilMitFaktor(2).Stempelgroesse; g != 96 {
		t.Errorf("Faktor 2: %v, Soll 96", g)
	}
}
