// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// F-817 (ADR-0031 Nachtrag 12), seit Nachtrag 17 Punkt 8 an der Vorschau der Farbe: Bei eingeklappter Leiste steht
// unten in der Werkzeugleiste eine Vorschau; ein Klick zeigt den Farbwähler der rechten Leiste — aufgeklappt, mit
// Vorrang vor den Ebenen und ins Bild gerollt. Ist das Fenster zu schmal, liegt die Leiste als Überlagerung über der
// Leinwand (F-1308).

import (
	"image"
	"testing"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/canvas"
)

// klickFarbpaar klappt die rechte Leiste ein (dann steht die Vorschau links) und klickt auf die Vorschau.
func (l *menueLauf) klickFarbpaar() {
	l.t.Helper()
	l.e.seiteZu = true
	l.setle()
	if l.e.farbKnopfRahmen.Empty() {
		l.t.Fatal("keine Vorschau der Farbe in der Werkzeugleiste")
	}
	l.klick(mittenPunkt(l.e.farbKnopfRahmen))
	l.setle()
}

func TestFarbpaarKlickZeigtFarbwaehler(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.seite.fk.auf = false // zugeklappt wie beim Start: der Klick klappt den Wähler auf (ADR-0031 Nachtrag 17)
	l.setle()
	if !l.e.farbKnopfRahmen.Empty() {
		t.Fatalf("Vorschau links %v bei offener Leiste", l.e.farbKnopfRahmen)
	}
	l.klickFarbpaar()
	if l.e.menue.offen || l.e.seiteZu || !l.e.seite.farbeGezeigt || !l.e.seite.fk.auf {
		t.Errorf("Liste %v, Leiste zu %v, Farbe gezeigt %v, Wähler auf %v", l.e.menue.offen, l.e.seiteZu,
			l.e.seite.farbeGezeigt, l.e.seite.fk.auf)
	}
	if !l.e.farbKnopfRahmen.Empty() {
		t.Error("Vorschau links bleibt bei offener Leiste")
	}
	// Ohne Farbe (Schwärzen) keine Vorschau.
	l.e.s.Auswahl = 0
	l.e.s.SetzeWerkzeug(canvas.WerkzeugSchwaerzen)
	l.e.seiteZu = true
	l.setle()
	if !l.e.farbKnopfRahmen.Empty() {
		t.Error("Vorschau beim Schwärzen")
	}
}

func TestFarbpaarKlickKlapptAuf(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.seite.farbeZu = true
	l.setle()
	if l.e.seite.farbeGezeigt {
		t.Fatal("Vorbedingung: Abschnitt Farbe eingeklappt")
	}
	l.klickFarbpaar()
	if l.e.seite.farbeZu || !l.e.seite.farbeGezeigt || l.e.menue.offen || l.e.seiteZu {
		t.Errorf("eingeklappter Abschnitt: zu %v, gezeigt %v, Liste %v, Leiste zu %v", l.e.seite.farbeZu,
			l.e.seite.farbeGezeigt, l.e.menue.offen, l.e.seiteZu)
	}
}

// Ebenen mit Vorrang (Platzmangel, ein Klick auf „Ebenen“): Der Klick aufs Farbpaar gibt der Farbe den Vorrang zurück.
func TestFarbpaarKlickNimmtEbenenVorrang(t *testing.T) {
	l, _ := ebenenLauf(t)
	l.fenst = image.Pt(1200, 560)
	l.setle()
	l.e.ebenen.vorrang = true
	l.setle()
	if l.e.seite.farbeGezeigt {
		t.Fatal("bei dieser Höhe kein Platzmangel — Aufbau des Tests stimmt nicht (F-1491)")
	}
	l.klickFarbpaar()
	if !l.e.seite.farbeGezeigt || l.e.ebenen.vorrang {
		t.Errorf("Farbe gezeigt %v, Ebenen-Vorrang %v", l.e.seite.farbeGezeigt, l.e.ebenen.vorrang)
	}
}

// In niedrigen Fenstern rollt die Leiste den Abschnitt Farbe ins Bild.
func TestFarbpaarKlickRolltFarbwaehlerInsBild(t *testing.T) {
	l, kasten := ebenenLauf(t)
	// Der Kasten (drei Zeilen im Kopf); der Text der Vorrichtung hat seit dem Rand vier (ADR-0021 Nachtrag 31), dann
	// passen Kopf und Fläche bei 320 und 340 nicht mehr zusammen ins Bild.
	l.e.s.Auswahl = kasten
	geprueft := false
	for h := 320; h <= 600; h += 20 {
		l.fenst = image.Pt(1200, h)
		l.rolle(-1 << 20) // ganz nach oben
		vorn := l.e.seite.fk.zeilRahmen[0]
		if vorn.Empty() || l.imSichtfeld(vorn) {
			continue // Farbwähler schon zu sehen, nichts zu rollen
		}
		geprueft = true
		l.klickFarbpaar()
		if !l.imSichtfeld(l.e.seite.fk.zeilRahmen[0]) || !l.imSichtfeld(l.e.seite.fw.flaeche) {
			t.Errorf("Höhe %d: Kopf der Farbe %v / Fläche %v nach dem Klick nicht im Bild (Versatz %d, Sicht %v)", h,
				l.e.seite.fk.zeilRahmen[0], l.e.seite.fw.flaeche, l.e.seite.roll.rollen, l.e.seite.roll.sicht)
		}
		if !l.e.seite.roll.ziel.Empty() {
			t.Errorf("Höhe %d: Rollziel nicht verbraucht", h)
		}
	}
	if !geprueft {
		t.Fatal("keine Fensterhöhe, in der der Farbwähler oben weggerollt ist")
	}
}

// F-1308: Zu schmales Fenster — die Vorschau öffnet die Leiste als Überlagerung über der Leinwand (die Leinwand bleibt
// so breit), mit offenem Farbabschnitt; Esc schließt sie, ein Klick daneben schließt sie, ohne auf der Leinwand zu
// wirken; Enter an der Vorschau öffnet sie ebenfalls. Wird das Fenster breit, gilt wieder die angedockte Leiste.
func TestFarbpaarKlickSchmalUeberlagerung(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(700, 800))
	if seitePasst(l.gtx()) {
		t.Fatal("Vorbedingung: Fenster zu breit für den Fall")
	}
	breit := l.e.leinwandFlaeche(l.gtx())
	if l.e.farbKnopfRahmen.Empty() || l.e.seite.farbeGezeigt {
		t.Fatalf("schmal: Vorschau %v, Farbe gezeigt %v", l.e.farbKnopfRahmen, l.e.seite.farbeGezeigt)
	}
	l.klick(mittenPunkt(l.e.farbKnopfRahmen))
	l.setle()
	if !l.e.seiteUeber || !l.e.seite.farbeGezeigt || l.e.menue.offen || l.e.leinwandFlaeche(l.gtx()) != breit {
		t.Fatalf("Überlagerung %v, Farbe gezeigt %v, Liste %v, Leinwand %v (vorher %v)", l.e.seiteUeber,
			l.e.seite.farbeGezeigt, l.e.menue.offen, l.e.leinwandFlaeche(l.gtx()), breit)
	}
	// Ein Klick in die Leiste wirkt dort (Zeile Füllung) und schließt nicht.
	l.klick(mittenPunkt(zeileRahmen(&l.e.seite, canvas.FeldFuellung)))
	l.setle()
	if !l.e.seiteUeber || l.e.s.AktivesFeld() != canvas.FeldFuellung {
		t.Errorf("Klick in die Leiste: Überlagerung %v, Feld %v", l.e.seiteUeber, l.e.s.AktivesFeld())
	}
	l.taste(key.NameEscape, 0)
	l.setle()
	if l.e.seiteUeber || l.e.seite.farbeGezeigt {
		t.Errorf("Esc: Überlagerung %v, Farbe gezeigt %v", l.e.seiteUeber, l.e.seite.farbeGezeigt)
	}
	l.fokusiere(&l.e.knoepfe.farbe)
	l.taste(key.NameReturn, 0)
	l.setle()
	if !l.e.seiteUeber {
		t.Fatal("Enter an der Vorschau öffnet die Überlagerung nicht")
	}
	// Klick daneben auf die Leinwand: schließt, die Auswahl bleibt (der Klick wählt nichts ab).
	auswahl, stand := l.e.s.Auswahl, l.e.s.D.Stand()
	l.klick(image.Pt(breit.Min.X+20, breit.Max.Y-20))
	l.setle()
	if l.e.seiteUeber || l.e.s.Auswahl != auswahl || l.e.s.D.Stand() != stand {
		t.Errorf("Klick daneben: Überlagerung %v, Auswahl %d (vorher %d)", l.e.seiteUeber, l.e.s.Auswahl, auswahl)
	}
	// Breites Fenster: die Überlagerung endet, die Leiste steht angedockt (seiteZu galt nicht).
	l.klick(mittenPunkt(l.e.farbKnopfRahmen))
	l.setle()
	l.fenst = image.Pt(1200, 800)
	l.setle()
	if l.e.seiteUeber || !l.e.seiteAngedockt(l.gtx()) {
		t.Errorf("breit: Überlagerung %v, angedockt %v", l.e.seiteUeber, l.e.seiteAngedockt(l.gtx()))
	}
}
