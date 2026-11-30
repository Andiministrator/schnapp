// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"testing"

	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/canvas"
)

// ADR-0060 Punkt 10: „Border“, „Rounded corners“ und „Drop shadow“ stehen als Schalter im Menü Bild; jeder Schalter
// meldet in der Fußzeile, setzt den Haken und ändert die Vorschau der Leinwand (Punkt 9), nicht das Leinwandbild.
func TestMenueBildeffekte(t *testing.T) {
	e := testEditor(t)
	eintrag := func(a aktion) menueEintrag {
		for _, en := range e.menueEintraegeVon(menueBild) {
			if en.akt == a {
				return en
			}
		}
		t.Fatalf("Eintrag %v fehlt im Menü Bild", a)
		return menueEintrag{}
	}
	stand := e.s.BildAenderung()
	e.effektPruefen()
	if e.effekt.da || e.effekt.innen != 0 {
		t.Fatal("Vorschau ohne Effekte")
	}
	for _, f := range []struct {
		akt   aktion
		w     canvas.Bildeffekt
		an    string
		rand  bool
		innen bool
	}{
		{aktBildRahmen, canvas.EffektRahmen, "Border on", true, false},
		{aktBildEcken, canvas.EffektEcken, "Rounded corners on", true, false}, // Rahmen 4 < Ecken 12: innen 8
		{aktBildSchatten, canvas.EffektSchatten, "Drop shadow on", true, false},
	} {
		if en := eintrag(f.akt); !en.an || en.aktiv {
			t.Fatalf("%v vorher: an %v aktiv %v", f.akt, en.an, en.aktiv)
		}
		e.fuehreAus(layout.Context{}, f.akt, true)
		if !e.s.BildeffektAn(f.w) || !eintrag(f.akt).aktiv || e.meldung.Text != f.an || !e.s.Geaendert() {
			t.Errorf("%v: an %v, Meldung %q", f.akt, e.s.BildeffektAn(f.w), e.meldung.Text)
		}
		e.effektPruefen()
		if e.effekt.da != f.rand {
			t.Errorf("%v: Vorschau da %v", f.akt, e.effekt.da)
		}
	}
	if len(e.effekt.bretter) != 1 || e.effekt.bretter[0].r != e.s.D.EffektRahmen() {
		t.Errorf("Schachbrett %+v, Effektfläche %v", e.effekt.bretter, e.s.D.EffektRahmen())
	}
	if e.effekt.innen != 8 {
		t.Errorf("innerer Radius %d", e.effekt.innen)
	}
	if e.s.BildAenderung() != stand {
		t.Error("das Leinwandbild hat sich geändert")
	}
	if txt := fussText(feldBildVon(e)); txt == "Image 40 × 30" {
		t.Errorf("Feld Bild nennt die Ausgabe mit Effekten nicht: %q", txt)
	}
	// Ausschalten und Rückgängig.
	e.fuehreAus(layout.Context{}, aktBildSchatten, true)
	if e.s.BildeffektAn(canvas.EffektSchatten) || e.meldung.Text != "Drop shadow off" {
		t.Errorf("Schatten aus: %q", e.meldung.Text)
	}
	if err := e.s.D.Rueckgaengig(); err != nil || !e.s.BildeffektAn(canvas.EffektSchatten) {
		t.Errorf("Rückgängig: %v", err)
	}
	// Beim Zuschneiden keine Vorschau.
	e.s.SetzeWerkzeug(canvas.WerkzeugZuschneiden)
	e.effektPruefen()
	if e.effekt.da || e.effekt.innen != 0 || len(e.effekt.bretter) != 0 {
		t.Error("Vorschau beim Zuschneiden")
	}
}
