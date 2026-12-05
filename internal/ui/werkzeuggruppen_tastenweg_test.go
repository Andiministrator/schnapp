// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"testing"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

// Tastenweg der Varianten und Fensterhöhe der ausgeklappten Leiste (ADR-0031 Nachtrag 22 Punkte 7 und 8, F-1455 bis
// F-1458).

// F-1456: Steht die rechte Leiste als Überlagerung, schließt Umschalt+F10 am Gruppenknopf wie der Rechtsklick nur sie;
// der Fokus bleibt am Knopf, das nächste Umschalt+F10 öffnet die Varianten.
func TestUmschaltF10MitUeberlagerung(t *testing.T) {
	l := wlLauf(t, image.Pt(700, 600))
	k := l.e.gruppenKnopf(gruppeForm)
	l.e.seiteUeber = true
	l.fokusiere(k)
	l.setle()
	if !l.e.seiteUeber || !l.fokus(k) {
		t.Fatalf("Voraussetzung: Überlagerung %v, Fokus %v", l.e.seiteUeber, l.fokus(k))
	}
	l.taste(key.NameF10, key.ModShift)
	if l.e.menue.offen || l.e.seiteUeber {
		t.Errorf("Umschalt+F10 über der Überlagerung: offen %v (Liste %d), Überlagerung %v", l.e.menue.offen,
			l.e.menue.welches, l.e.seiteUeber)
	}
	if !l.fokus(k) {
		t.Error("Fokus nicht mehr am Knopf")
	}
	l.taste(key.NameF10, key.ModShift)
	if !l.e.menue.offen || l.e.menue.welches != listeVarianten || l.e.wl.variante != gruppeForm {
		t.Errorf("zweites Umschalt+F10: offen %v, Liste %d", l.e.menue.offen, l.e.menue.welches)
	}
}

// F-1457: „Image size …“ aus den per Taste geöffneten Varianten öffnet die Unterliste im Tastenmodus: erster Eintrag
// mit Fokus, Enter wirkt sofort, Esc gibt den Fokus an den Knopf zurück.
func TestBildgroessePerTaste(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 800))
	k := l.e.gruppenKnopf(gruppeZuschneiden)
	oeffne := func() {
		t.Helper()
		l.fokusiere(k)
		l.setle()
		l.taste(key.NameF10, key.ModShift)
		l.taste(key.NameDownArrow, 0)
		l.taste(key.NameDownArrow, 0)
		l.taste(key.NameReturn, 0)
		m := &l.e.menue
		if !m.offen || m.welches != listeBildgroesse || !m.perTasteOffen || m.cursor < 0 {
			t.Fatalf("Unterliste: offen %v, Liste %d, perTaste %v, cursor %d", m.offen, m.welches, m.perTasteOffen, m.cursor)
		}
		if !l.fokus(&m.eintraege[m.cursor]) {
			t.Errorf("Fokus nicht am Eintrag %d", m.cursor)
		}
	}
	oeffne()
	l.taste(key.NameEscape, 0)
	if l.e.menue.offen || !l.fokus(k) {
		t.Errorf("Esc: offen %v, Fokus am Knopf %v", l.e.menue.offen, l.fokus(k))
	}
	oeffne()
	// Pfeil hinab bis „50%“ (ADR-0059 Nachtrag 6 Punkt 6; Breiten sind bei diesem kleinen Bild grau mit Erklärung).
	for range len(l.e.menueEintraege()) {
		if l.e.menueEintraege()[l.e.menue.cursor].text == "50%" {
			break
		}
		l.taste(key.NameDownArrow, 0)
	}
	l.taste(key.NameReturn, 0)
	if l.e.menue.offen || l.e.s.D.Skala() != document.SkalaProzent(50) {
		t.Errorf("Enter auf „50%%“: offen %v, Skala %v", l.e.menue.offen, l.e.s.D.Skala())
	}
}

// F-1458: Ausgeklappt sind die Gruppenknöpfe nicht gezeichnet und nehmen keinen Fokus; Umschalt+F10 öffnet dort also nie
// Varianten.
func TestAusgeklapptKeinGruppenknopfMitFokus(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 800))
	l.e.schalteWerkzeugnamen()
	l.setle()
	k := l.e.gruppenKnopf(gruppeLupe)
	l.fokusiere(k)
	l.setle()
	if l.fokus(k) {
		t.Fatal("ausgeklappt: Gruppenknopf mit Fokus")
	}
	l.taste(key.NameF10, key.ModShift)
	if l.e.menue.offen && l.e.menue.welches == listeVarianten {
		t.Error("ausgeklappt: Umschalt+F10 öffnet Varianten")
	}
}

// F-1455: Ändert sich die Höhe des Fensters bei ausgeklappter Leiste, rollt das aktive Werkzeug ins Bild; das Rad
// ändert die Höhe nicht und kämpft deshalb nicht dagegen.
func TestFensterhoeheRolltZumAktiven(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 800))
	l.taste("X", 0)
	l.e.schalteWerkzeugnamen()
	l.setle()
	if l.e.wl.rollMax != 0 {
		t.Fatalf("Voraussetzung: 800 hoch ohne Rollen (rollMax %d)", l.e.wl.rollMax)
	}
	l.fenst = image.Pt(1200, 330)
	l.setle()
	if r := l.e.wl.zeileRahmen[canvas.WerkzeugStauchen]; l.e.wl.rollMax <= 0 || !l.inLeistenSicht(r) {
		t.Errorf("niedriger: Zeile Stauchen %v, rollen %d von %d", r, l.e.wl.rollen, l.e.wl.rollMax)
	}
	l.radSchritte(image.Pt(40, 150), 20, -40)
	l.setle()
	if l.e.wl.rollen != 0 {
		t.Errorf("das Rad kämpft gegen das Zeigen: rollen %d", l.e.wl.rollen)
	}
	l.fenst = image.Pt(1200, 360)
	l.setle()
	if r := l.e.wl.zeileRahmen[canvas.WerkzeugStauchen]; !l.inLeistenSicht(r) {
		t.Errorf("wieder höher: Zeile Stauchen %v, rollen %d", r, l.e.wl.rollen)
	}
}
