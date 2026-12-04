// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"testing"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// Nachlauf zum Verify #223 (ADR-0031 Nachtrag 22, F-1445 bis F-1447, F-1422).

// F-1445 (U2, U3): Ausgeklappt mit zugeklappter Gruppe rollt die Überschrift ins Bild, wenn die gezeigte Variante den
// Fokus bekommt oder das aktive Werkzeug wird; eine weggerollte Überschrift hat keinen Rahmen (U4).
func TestZugeklappteGruppeRolltInsBild(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 330))
	l.taste("V", 0)
	l.e.schalteWerkzeugnamen()
	l.setle()
	l.e.schalteGruppe(gruppeZuschneiden)
	l.setle()
	if !l.e.wl.zu[gruppeZuschneiden] || l.e.wl.rollMax <= 0 || l.e.wl.rollen != 0 {
		t.Fatalf("Voraussetzung: zu %v, rollMax %d, rollen %d", l.e.wl.zu[gruppeZuschneiden], l.e.wl.rollMax, l.e.wl.rollen)
	}
	if r := l.e.wl.kopfRahmen[gruppeZuschneiden]; !r.Empty() {
		t.Errorf("weggerollte Überschrift Zuschneiden mit Rahmen %v", r)
	}
	for g, r := range l.e.wl.kopfRahmen {
		if !r.Empty() && !l.inLeistenSicht(r) {
			t.Errorf("Überschrift %d außerhalb der Sicht mit Rahmen %v", g, r)
		}
	}
	if r := l.e.wl.zeileRahmen[canvas.WerkzeugZuschneiden]; !r.Empty() {
		t.Fatalf("Voraussetzung: gezeigte Variante Zuschneiden sichtbar %v", r)
	}
	// Fokus an der gezeigten Variante der zugeklappten Gruppe (der Knopf rechts in der Überschrift).
	l.fokusiere(&l.e.wl.zeile[canvas.WerkzeugZuschneiden])
	l.setle()
	if r := l.e.wl.zeileRahmen[canvas.WerkzeugZuschneiden]; !l.inLeistenSicht(r) {
		t.Errorf("Fokus an der gezeigten Variante: Rahmen %v, rollen %d", r, l.e.wl.rollen)
	}
	// Fokus an die Leinwand, mit dem Rad zurück nach oben; X macht Stauchen in der zugeklappten Gruppe aktiv.
	l.fokusiere(l.e)
	l.setle()
	l.radSchritte(image.Pt(40, 150), 20, -40)
	l.setle()
	if l.e.wl.rollen != 0 || !l.e.wl.zeileRahmen[canvas.WerkzeugStauchen].Empty() {
		t.Fatalf("Voraussetzung: Rad rollt nach oben (rollen %d)", l.e.wl.rollen)
	}
	l.taste("X", 0)
	if r := l.e.wl.zeileRahmen[canvas.WerkzeugStauchen]; !l.inLeistenSicht(r) {
		t.Errorf("X in zugeklappter Gruppe: Rahmen %v, rollen %d", r, l.e.wl.rollen)
	}
}

// F-1446: Schaltet die Tafel oder ein Import „Tool names“ ein, beginnt die Leiste oben und zeigt das aktive Werkzeug,
// auch wenn sie in dieser Sitzung schon ausgeklappt und weggerollt war.
func TestUebernehmenZeigtAktivesWerkzeug(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 330))
	l.taste("X", 0)
	l.e.schalteWerkzeugnamen()
	l.setle()
	l.radSchritte(image.Pt(40, 150), 20, -40)
	l.setle()
	if l.e.wl.rollen != 0 || l.inLeistenSicht(l.e.wl.zeileRahmen[canvas.WerkzeugStauchen]) {
		t.Fatalf("Voraussetzung: weggerollt (rollen %d)", l.e.wl.rollen)
	}
	v := settings.Voreinstellungen().Werkzeugleiste
	v.Namen = false
	l.e.werkzeugleisteUebernehmen(v)
	l.setle()
	v.Namen = true
	l.e.werkzeugleisteUebernehmen(v)
	l.setle()
	if r := l.e.wl.zeileRahmen[canvas.WerkzeugStauchen]; !l.inLeistenSicht(r) {
		t.Errorf("nach der Übernahme: Zeile Stauchen %v, rollen %d", r, l.e.wl.rollen)
	}
	// Bleiben die Namen, bleibt auch der Versatz (die Tafel speichert etwas anderes).
	l.radSchritte(image.Pt(40, 150), 20, -40)
	l.setle()
	l.e.werkzeugleisteUebernehmen(v)
	l.setle()
	if l.e.wl.rollen != 0 {
		t.Errorf("ohne Wechsel der Namen gerollt: %d", l.e.wl.rollen)
	}
}

// F-1447: Steht die rechte Leiste als Überlagerung, schließt ein Rechtsklick auf einen Gruppenknopf nur sie — ohne und
// mit offener Liste öffnet er keine Varianten.
func TestRechtsklickGruppenknopfMitUeberlagerung(t *testing.T) {
	l := wlLauf(t, image.Pt(700, 600))
	l.taste("A", 0)
	p := mittenPunkt(l.e.wl.knopfRahmen[gruppeForm])
	for _, liste := range []bool{false, true} {
		l.e.seiteUeber = true
		l.setle()
		if liste {
			l.e.menueOeffne(listeZoom, false)
			l.setle()
		}
		l.rechtsklick(p)
		if l.e.menue.offen && l.e.menue.welches == listeVarianten {
			t.Errorf("Liste %v: Rechtsklick öffnet die Varianten über der Überlagerung", liste)
		}
		if l.e.menue.offen {
			l.e.menueSchliesse(l.gtx(), false)
			l.setle()
		}
		if !liste && l.e.seiteUeber {
			t.Error("ohne Liste: Überlagerung bleibt")
		}
		l.e.seiteUeber = false
		l.setle()
	}
	// Gegenprobe: ohne Überlagerung öffnet derselbe Rechtsklick die Varianten.
	l.rechtsklick(p)
	if !l.e.menue.offen || l.e.menue.welches != listeVarianten || l.e.wl.variante != gruppeForm {
		t.Errorf("ohne Überlagerung: offen %v, Liste %d", l.e.menue.offen, l.e.menue.welches)
	}
}

// F-1445 (U1): Während des Speicherns öffnet auch ein Rechtsklick aus einer offenen Liste keine Varianten.
func TestZweiterRechtsklickWaehrendDesSpeicherns(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 800))
	v := neuerSperrSpeicher()
	l.e.speichern = v.speichern
	l.e.wecker = canvas.NeuerWecker(func() {}, weckTakt, weckGrenze)
	defer l.e.wecker.Ende()
	l.e.s.SetzeWerkzeug(canvas.WerkzeugKasten)
	l.zug(image.Pt(22, 18), image.Pt(34, 27))
	l.taste("S", key.ModShortcut)
	if !l.e.s.SpeichernLaeuft() {
		t.Fatal("Speichern läuft nicht")
	}
	l.e.menueOeffne(listeZoom, false)
	l.setle()
	if !l.e.menue.offen {
		t.Fatal("Voraussetzung: Liste Zoom offen")
	}
	l.rechtsklick(mittenPunkt(l.e.wl.knopfRahmen[gruppeLupe]))
	if l.e.menue.offen && l.e.menue.welches == listeVarianten {
		t.Error("Rechtsklick aus der offenen Liste öffnet die Varianten während des Speicherns")
	}
	close(v.frei)
	l.warteBis(t, "Speichern", func() bool { return !l.e.s.SpeichernLaeuft() })
}

// F-1422: Umschalt+F10 an einem Gruppenknopf mit Fokus öffnet dessen Varianten (per Taste, erster Eintrag mit Fokus);
// Esc gibt den Fokus an den Knopf zurück. Ohne Varianten (Nummer) bleibt es beim Kontextmenü. Ausgeklappt nimmt kein
// Gruppenknopf den Fokus (TestAusgeklapptKeinGruppenknopfMitFokus, F-1458).
func TestVariantenPerTaste(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 800))
	k := l.e.gruppenKnopf(gruppeLupe)
	l.fokusiere(k)
	l.setle()
	l.taste(key.NameF10, key.ModShift)
	if !l.e.menue.offen || l.e.menue.welches != listeVarianten || l.e.wl.variante != gruppeLupe || !l.e.menue.perTasteOffen {
		t.Fatalf("Umschalt+F10 am Knopf Lupe: offen %v, Liste %d, Gruppe %d", l.e.menue.offen, l.e.menue.welches,
			l.e.wl.variante)
	}
	l.taste(key.NameDownArrow, 0)
	l.taste(key.NameReturn, 0)
	if l.e.menue.offen || l.e.s.Werkzeug != canvas.WerkzeugSpotlight {
		t.Errorf("Pfeil ↓, Enter: offen %v, Werkzeug %v", l.e.menue.offen, l.e.s.Werkzeug)
	}
	l.fokusiere(k)
	l.taste(key.NameF10, key.ModShift)
	l.taste(key.NameEscape, 0)
	if l.e.menue.offen || !l.fokus(k) {
		t.Errorf("Esc: offen %v, Fokus am Knopf %v", l.e.menue.offen, l.fokus(k))
	}
	// Der Weg der Sichtprobe: Tab von der Leinwand bis zum Knopf, dann Umschalt+F10.
	l.fokusiere(l.e)
	l.setle()
	n := 0
	for ; !l.fokus(k) && n < 80; n++ {
		l.tabTaste(0)
	}
	if n == 80 {
		t.Fatal("Tab erreicht den Knopf Lupe nicht")
	}
	l.taste(key.NameF10, key.ModShift)
	if !l.e.menue.offen || l.e.menue.welches != listeVarianten {
		t.Errorf("nach Tab: offen %v, Liste %d", l.e.menue.offen, l.e.menue.welches)
	}
	l.taste(key.NameEscape, 0)
	// Nummer hat keine Varianten: Umschalt+F10 öffnet das Kontextmenü wie sonst.
	l.fokusiere(l.e.gruppenKnopf(gruppeNummer))
	l.taste(key.NameF10, key.ModShift)
	if !l.e.menue.offen || l.e.menue.welches != listeKontext {
		t.Errorf("Umschalt+F10 an der Nummer: offen %v, Liste %d", l.e.menue.offen, l.e.menue.welches)
	}
}
