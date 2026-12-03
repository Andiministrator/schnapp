// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/canvas"
)

// Farbpaar in Werkzeugleiste und rechter Leiste, Tauschen per Knopf, Menü und Strg+Umschalt+X (ADR-0021 Nachtrag 11).

// TestFarbpaarRechteLeiste: Die Zeilen im Kopf der Farbe wählen das Feld, das Kästchen macht die Füllung durchsichtig
// (ADR-0031 Nachtrag 17), ⇄ tauscht.
func TestFarbpaarRechteLeiste(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 900))
	k := &l.e.seite
	if zeileRahmen(k, canvas.FeldVordergrund).Empty() || zeileRahmen(k, canvas.FeldFuellung).Empty() || k.fk.tauschRahmen.Empty() {
		t.Fatalf("Zeilen %v, ⇄ %v", k.fk.zeilRahmen, k.fk.tauschRahmen)
	}
	l.klick(mittenPunkt(k.ff.rahmen[1])) // Füllung (Voreinstellung der Vorrichtung) auf Blau
	if l.text().Hintergrund != canvas.Beschriftungsfarben[1] {
		t.Fatalf("Schild %v", l.text().Hintergrund)
	}
	l.klick(mittenPunkt(hakenRahmen(k, canvas.FeldFuellung)))
	if a := l.text().Hintergrund.A; a != 0 {
		t.Errorf("Kästchen der Füllung: Deckkraft %d", a)
	}
	l.setle()
	l.klick(mittenPunkt(zeileRahmen(k, canvas.FeldVordergrund)))
	l.setle()
	l.klick(mittenPunkt(k.ff.rahmen[2]))
	if tx := l.text(); tx.Farbe != canvas.Beschriftungsfarben[2] || tx.Hintergrund.A != 0 {
		t.Errorf("Vordergrund: Schrift %v, Schild %v", tx.Farbe, tx.Hintergrund)
	}
	// Die Schrift hat kein Kästchen: sie kann nicht „keine“ sein (Punkt 3).
	if !hakenRahmen(k, canvas.FeldVordergrund).Empty() {
		t.Error("Kästchen an der Schrift")
	}
	l.klick(mittenPunkt(hakenRahmen(k, canvas.FeldFuellung))) // Füllung wieder an, mit der gemerkten Deckkraft
	l.setle()
	l.klick(mittenPunkt(zeileRahmen(k, canvas.FeldFuellung)))
	if l.e.s.AktivesFeld() != canvas.FeldFuellung {
		t.Errorf("Feld %v", l.e.s.AktivesFeld())
	}
	vor := l.e.s.D.Stand()
	l.klick(mittenPunkt(k.fk.tauschRahmen))
	if tx := l.text(); tx.Hintergrund != canvas.Beschriftungsfarben[2] || schritteSeit(l, vor) != 1 {
		t.Errorf("⇄: Schild %v", tx.Hintergrund)
	}
}

// TestFarbenTauschenTasteUndMenue: Strg+Umschalt+X tauscht; X allein bleibt Stauchen; der Menüeintrag ist ohne
// Füllung grau.
func TestFarbenTauschenTasteUndMenue(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.s.SetzeFarbe(color.NRGBA{G: 200, A: 255}) // Schild grün
	alt := l.text()
	l.taste("X", key.ModShortcut|key.ModShift)
	if tx := l.text(); tx.Farbe != alt.Hintergrund || tx.Hintergrund != alt.Farbe {
		t.Errorf("Strg+Umschalt+X: Schrift %v, Schild %v", tx.Farbe, tx.Hintergrund)
	}
	if l.e.s.Werkzeug == canvas.WerkzeugStauchen {
		t.Error("Strg+Umschalt+X wählte Stauchen")
	}
	an := func() bool {
		for _, en := range l.e.menueEintraegeVon(menueBearbeiten) {
			if en.akt == aktFarbenTauschen {
				return en.an
			}
		}
		t.Fatal("kein Eintrag „Farben tauschen“ im Menü Bearbeiten")
		return false
	}
	if !an() {
		t.Error("Eintrag grau, obwohl der Text eine Füllung hat")
	}
	l.e.s.Auswahl = 0
	l.e.s.SetzeWerkzeug(canvas.WerkzeugNummer) // Füllung und Rand tauschen, nur mit eingeschaltetem Rand (F-1341)
	if an() {
		t.Error("Eintrag an bei der Nummer ohne Rand")
	}
	l.e.s.SchalteFarbziel(canvas.FeldRand)
	if !an() {
		t.Error("Eintrag grau bei der Nummer mit Rand")
	}
	l.e.s.SetzeWerkzeug(canvas.WerkzeugTextmarker)
	if an() {
		t.Error("Eintrag an beim Textmarker (ohne Füllung und Rand)")
	}
}

// TestZiehenAufKeinerFuellung: Ein Zug in der Farbfläche macht eine ganz durchsichtige Füllung deckend (ADR-0021
// Nachtrag 11 Punkt 7); der Deckkraft-Regler setzt sie wie bisher.
func TestZiehenAufKeinerFuellung(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	fw := &l.e.seite.fw
	if l.text().Hintergrund.A != 0 || l.e.s.AktivesFeld() != canvas.FeldFuellung {
		t.Fatalf("Vorbedingung: Schild %v, Feld %v", l.text().Hintergrund, l.e.s.AktivesFeld())
	}
	l.ziehe(lageIn(fw.flaeche, 0.5, 0.5), lageIn(fw.flaeche, 0.9, 0.1))
	if a := l.text().Hintergrund.A; a != 255 {
		t.Errorf("nach der Farbfläche: Deckkraft %d", a)
	}
	l.ziehe(lageIn(fw.deck, 0.5, 0.5), image.Pt(fw.deck.Min.X-50, fw.deck.Min.Y))
	if a := l.text().Hintergrund.A; a != 0 {
		t.Errorf("Deckkraft-Regler links: %d", a)
	}
}
