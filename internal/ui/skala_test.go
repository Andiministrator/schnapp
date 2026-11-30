// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"testing"

	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/canvas"
)

// ADR-0059 Nachtrag 3 Punkt 5: „Scale down“, „Scale up“ und „Original size“ stehen im Menü Bild; „Original size“ ist
// bei 100 % grau. Jede Änderung meldet Prozent und Ausgabegröße in der Fußzeile, das Feld Bild nennt die Ausgabe,
// die Leinwand bleibt (kein neues Bild).
func TestMenueSkala(t *testing.T) {
	e := testEditor(t)
	an := func(a aktion) bool {
		for _, en := range e.menueEintraegeVon(menueBild) {
			if en.akt == a {
				return en.an
			}
		}
		t.Fatalf("Eintrag %v fehlt im Menü Bild", a)
		return false
	}
	if !an(aktKleiner) || !an(aktGroesser) || an(aktOriginalgroesse) {
		t.Fatalf("Ausgangslage: kleiner %v größer %v original %v", an(aktKleiner), an(aktGroesser), an(aktOriginalgroesse))
	}
	g := e.s.D.Groesse()
	stand := e.s.BildAenderung()
	e.fuehreAus(layout.Context{}, aktKleiner, true)
	a := e.s.D.AusgabeGroesse()
	if e.s.D.Skala() != 75 || e.meldung.Text != skalaMeldung(75, a) || !e.s.Geaendert() {
		t.Fatalf("kleiner: %d %q", e.s.D.Skala(), e.meldung.Text)
	}
	if e.s.D.Groesse() != g || e.s.BildAenderung() != stand {
		t.Error("die Leinwand hat sich geändert")
	}
	if !an(aktOriginalgroesse) {
		t.Error("„Original size“ bei 75 % grau")
	}
	if txt := fussText(feldBildVon(e)); txt != "Image 40 × 30 → 30 × 23" {
		t.Errorf("Feld Bild %q", txt)
	}
	e.fuehreAus(layout.Context{}, aktGroesser, true)
	e.fuehreAus(layout.Context{}, aktGroesser, true)
	e.fuehreAus(layout.Context{}, aktGroesser, true)
	if e.s.D.Skala() != 200 {
		t.Errorf("größer: %d", e.s.D.Skala())
	}
	e.fuehreAus(layout.Context{}, aktOriginalgroesse, true)
	if e.s.D.Skala() != 100 || an(aktOriginalgroesse) {
		t.Errorf("Original: %d", e.s.D.Skala())
	}
}

func feldBildVon(e *editor) canvas.FussFeld {
	for _, f := range e.s.FussFelder(nil) {
		if f.Art == canvas.FeldBild {
			return f
		}
	}
	return canvas.FussFeld{}
}

// Drucken: Die Auflösung wächst mit der Skala, die Seite bleibt (ADR-0059 Nachtrag 3 Punkt 3).
func TestDruckFaktorMitSkala(t *testing.T) {
	e := testEditor(t)
	if f := druckFaktor(e.s.D); f != 1 {
		t.Errorf("100 %%: %v", f)
	}
	if err := e.s.D.SetzeSkala(50); err != nil {
		t.Fatal(err)
	}
	if f := druckFaktor(e.s.D); f != 0.5 {
		t.Errorf("50 %%: %v", f)
	}
}
