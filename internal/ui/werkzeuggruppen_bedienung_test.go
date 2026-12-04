// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"testing"

	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/canvas"
)

// Bedienung der Werkzeugleiste nach der Kritik an Karte #223 (ADR-0031 Nachtrag 21 Punkte 3 bis 5).

// sichtbar meldet, ob r ganz zwischen Menüzeile und Umschalter der Leiste liegt.
func (l *menueLauf) inLeistenSicht(r image.Rectangle) bool {
	return !r.Empty() && r.Min.Y >= menuezeileDp && r.Max.Y <= l.e.wl.umschalterRahmen.Min.Y
}

// Punkt 3 (F-1434): Ausgeklappt im niedrigen Fenster rollt ein Werkzeugwechsel (auch per Kürzel) die Zeile des aktiven
// Werkzeugs ins Bild, ebenso das Ausklappen; Tab erreicht weggerollte Zeilen und rollt sie ins Bild.
func TestAusgeklapptAktivesWerkzeugImBild(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 330))
	l.taste("X", 0) // Stauchen, ganz unten in der Leiste
	l.e.schalteWerkzeugnamen()
	l.setle()
	if l.e.wl.rollMax <= 0 {
		t.Fatalf("kein Rollen bei 330 dp (rollMax %d)", l.e.wl.rollMax)
	}
	if r := l.e.wl.zeileRahmen[canvas.WerkzeugStauchen]; !l.inLeistenSicht(r) {
		t.Errorf("nach dem Ausklappen: Zeile Stauchen %v, rollen %d", r, l.e.wl.rollen)
	}
	l.taste("V", 0)
	if r := l.e.wl.zeileRahmen[canvas.WerkzeugAuswahl]; !l.inLeistenSicht(r) {
		t.Errorf("V: Zeile Auswählen %v, rollen %d", r, l.e.wl.rollen)
	}
	if !l.e.wl.zeileRahmen[canvas.WerkzeugStauchen].Empty() {
		t.Errorf("weggerollte Zeile mit Rahmen %v", l.e.wl.zeileRahmen[canvas.WerkzeugStauchen])
	}
	l.taste("X", 0)
	if r := l.e.wl.zeileRahmen[canvas.WerkzeugStauchen]; !l.inLeistenSicht(r) {
		t.Errorf("X: Zeile Stauchen %v, rollen %d", r, l.e.wl.rollen)
	}
	// Das Rad rollt weg; solange das Werkzeug bleibt, rollt nichts zurück.
	l.radSchritte(image.Pt(40, 150), 20, -40)
	if l.e.wl.rollen != 0 {
		t.Fatalf("Rad nach oben: rollen %d", l.e.wl.rollen)
	}
	l.setle()
	if l.e.wl.rollen != 0 {
		t.Errorf("das Bild danach rollt zurück: %d", l.e.wl.rollen)
	}
	// Tab läuft von der ersten Zeile bis zur weggerollten letzten (Stauchen); jede Zeile mit Fokus liegt im Bild.
	l.fokusiere(&l.e.wl.zeile[canvas.WerkzeugAuswahl])
	l.setle()
	for n := 0; !l.fokus(&l.e.wl.zeile[canvas.WerkzeugStauchen]); n++ {
		if n > 40 {
			t.Fatalf("Tab erreicht die Zeile Stauchen nicht (rollen %d)", l.e.wl.rollen)
		}
		l.tabTaste(0)
		for w := range l.e.wl.zeile {
			if l.fokus(&l.e.wl.zeile[w]) && !l.inLeistenSicht(l.e.wl.zeileRahmen[w]) {
				t.Errorf("Tab: Zeile %d mit Fokus nicht im Bild (%v, rollen %d)", w, l.e.wl.zeileRahmen[w], l.e.wl.rollen)
			}
		}
		for g := range l.e.wl.kopf {
			if l.fokus(&l.e.wl.kopf[g]) && !l.inLeistenSicht(l.e.wl.kopfRahmen[g]) {
				t.Errorf("Tab: Überschrift %d mit Fokus nicht im Bild (%v)", g, l.e.wl.kopfRahmen[g])
			}
		}
	}
	if l.e.wl.rollen == 0 || l.e.s.Werkzeug != canvas.WerkzeugStauchen { // Tab wählt nichts
		t.Errorf("Tab bis unten: rollen %d, Werkzeug %v", l.e.wl.rollen, l.e.s.Werkzeug)
	}
}

// Punkt 3: Einklappen und wieder Ausklappen beginnt oben und zeigt dann das aktive Werkzeug, nicht den alten Versatz.
func TestAusklappenBeginntOben(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 330))
	l.taste("M", 0) // Lupe: unter der Sicht, aber nicht ganz unten
	l.e.schalteWerkzeugnamen()
	l.setle()
	erst := l.e.wl.rollen
	if erst <= 0 || erst >= l.e.wl.rollMax {
		t.Fatalf("Voraussetzung: Lupe zeigen rollt %d von %d", erst, l.e.wl.rollMax)
	}
	l.radSchritte(image.Pt(40, 150), 40, 40)
	if l.e.wl.rollen != l.e.wl.rollMax || l.e.wl.rollen == erst {
		t.Fatalf("Rad nach unten: %d von %d (vorher %d)", l.e.wl.rollen, l.e.wl.rollMax, erst)
	}
	l.e.schalteWerkzeugnamen()
	l.setle()
	l.e.schalteWerkzeugnamen()
	l.setle()
	if l.e.wl.rollen != erst {
		t.Errorf("wieder ausgeklappt: rollen %d, beim ersten Mal %d", l.e.wl.rollen, erst)
	}
}

// Punkt 4 (F-1435): Ein Rechtsklick auf einen anderen Gruppenknopf bei offener Liste der Varianten oder offenem
// Kontextmenü öffnet dessen Varianten sofort; auf den Knopf der eigenen Liste schließt er nur.
func TestZweiterRechtsklickWechseltVarianten(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 800))
	l.rechtsklick(mittenPunkt(l.e.wl.knopfRahmen[gruppeForm]))
	if !l.e.menue.offen || l.e.wl.variante != gruppeForm {
		t.Fatalf("erster Rechtsklick: offen %v, Gruppe %d", l.e.menue.offen, l.e.wl.variante)
	}
	l.rechtsklick(mittenPunkt(l.e.wl.knopfRahmen[gruppeLinie]))
	if !l.e.menue.offen || l.e.menue.welches != listeVarianten || l.e.wl.variante != gruppeLinie {
		t.Errorf("Rechtsklick auf Linie/Pfeil: offen %v, Liste %d, Gruppe %d", l.e.menue.offen, l.e.menue.welches,
			l.e.wl.variante)
	}
	if en := l.e.menueEintraege(); len(en) != 3 || en[0].werkzeug != canvas.WerkzeugPfeil {
		t.Errorf("Varianten %+v", en)
	}
	l.rechtsklick(mittenPunkt(l.e.wl.knopfRahmen[gruppeLinie]))
	if l.e.menue.offen {
		t.Error("Rechtsklick auf den Knopf der eigenen Liste schließt nicht")
	}
	// Aus „Image size …“ heraus gehört der Knopf Zuschneiden zur eigenen Liste.
	l.rechtsklick(mittenPunkt(l.e.wl.knopfRahmen[gruppeZuschneiden]))
	l.listenKlick(t, func(en menueEintrag) bool { return en.tu != nil })
	l.rechtsklick(mittenPunkt(l.e.wl.knopfRahmen[gruppeZuschneiden]))
	if l.e.menue.offen {
		t.Errorf("Rechtsklick auf Zuschneiden aus „Image size …“: offen, Liste %d", l.e.menue.welches)
	}
	// Kontextmenü der Leinwand, dann Rechtsklick auf einen Gruppenknopf.
	l.rechtsklick(image.Pt(500, 400))
	if !l.e.menue.offen || l.e.menue.welches != listeKontext {
		t.Fatalf("Kontextmenü: offen %v, Liste %d", l.e.menue.offen, l.e.menue.welches)
	}
	l.rechtsklick(mittenPunkt(l.e.wl.knopfRahmen[gruppeLupe]))
	if !l.e.menue.offen || l.e.menue.welches != listeVarianten || l.e.wl.variante != gruppeLupe {
		t.Errorf("nach dem Kontextmenü: offen %v, Liste %d, Gruppe %d", l.e.menue.offen, l.e.menue.welches,
			l.e.wl.variante)
	}
	// Ein Linksklick auf einen anderen Knopf schließt nur (wie bisher).
	l.klick(mittenPunkt(l.e.wl.knopfRahmen[gruppeForm]))
	if l.e.menue.offen || l.e.s.Werkzeug == canvas.WerkzeugKasten {
		t.Errorf("Linksklick bei offener Liste: offen %v, Werkzeug %v", l.e.menue.offen, l.e.s.Werkzeug)
	}
	// Nummer hat keine Varianten: ein Rechtsklick dort schließt nur.
	l.rechtsklick(mittenPunkt(l.e.wl.knopfRahmen[gruppeForm]))
	l.rechtsklick(mittenPunkt(l.e.wl.knopfRahmen[gruppeNummer]))
	if l.e.menue.offen {
		t.Errorf("Rechtsklick auf die Nummer bei offener Liste: Liste %d offen", l.e.menue.welches)
	}
}

// Punkt 5 (F-1436): Langer Druck öffnet nur, solange der Zeiger auf dem Knopf steht.
func TestLangerDruckNurAufDemKnopf(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 800))
	p := mittenPunkt(l.e.wl.knopfRahmen[gruppeForm])
	weg := image.Pt(500, 400)
	l.maus(pointer.Move, p, 0)
	l.setle()
	l.maus(pointer.Press, p, pointer.ButtonPrimary)
	l.setle()
	l.jetzt = l.jetzt.Add(variantenDruckZeit / 4)
	l.maus(pointer.Move, weg, pointer.ButtonPrimary)
	l.setle()
	l.jetzt = l.jetzt.Add(2 * variantenDruckZeit)
	l.setle()
	if l.e.menue.offen {
		t.Error("langer Druck öffnet, obwohl der Zeiger den Knopf verlassen hat")
	}
	// Gedrückt zurück auf den Knopf: jetzt öffnet die Liste.
	l.maus(pointer.Move, p, pointer.ButtonPrimary)
	l.setle()
	if !l.e.menue.offen || l.e.wl.variante != gruppeForm {
		t.Errorf("zurück auf dem Knopf: offen %v", l.e.menue.offen)
	}
	l.maus(pointer.Release, p, 0)
	l.setle()
	if l.e.s.Werkzeug != canvas.WerkzeugAuswahl {
		t.Errorf("Loslassen nach geöffneter Liste wählt %v", l.e.s.Werkzeug)
	}
}

// Hinter Bibliothek, Tafel und Übersicht und in der ausgeklappten Leiste gibt es keinen Gruppenknopf unter dem Zeiger:
// Die Lagen stammen dann von früher (Punkt 4).
func TestGruppenKnopfBeiNurSichtbar(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 800))
	p := mittenPunkt(l.e.wl.knopfRahmen[gruppeForm])
	if g, ok := l.e.gruppenKnopfBei(p); !ok || g != gruppeForm {
		t.Fatalf("Kontrolle: %d %v", g, ok)
	}
	if _, ok := l.e.gruppenKnopfBei(mittenPunkt(l.e.wl.knopfRahmen[gruppeNummer])); ok {
		t.Error("Nummer ohne Varianten gilt als Gruppenknopf")
	}
	for _, f := range []func(bool){
		func(b bool) { l.e.bibl.offen = b }, func(b bool) { l.e.einst.offen = b },
		func(b bool) { l.e.hilfeOffen = b }, func(b bool) { l.e.wl.namen = b },
	} {
		f(true)
		if _, ok := l.e.gruppenKnopfBei(p); ok {
			t.Error("Gruppenknopf hinter Ansicht/Tafel/Übersicht bzw. ausgeklappt")
		}
		f(false)
	}
}
