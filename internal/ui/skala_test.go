// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"testing"

	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0059 Nachtrag 6 Punkte 5 und 6: Im Menü Bild stehen „Image size…“ und „Original size“ (bei 100 % grau); die
// Liste der gängigen Größen setzt die Skala, die Fußzeile meldet Prozent und Ausgabegröße, das Feld Bild nennt die
// Ausgabe, die Leinwand bleibt (kein neues Bild).
func TestMenueSkala(t *testing.T) {
	e := testEditor(t) // 40 × 30
	an := func(a aktion) bool {
		for _, en := range e.menueEintraegeVon(menueBild) {
			if en.akt == a {
				return en.an
			}
		}
		t.Fatalf("Eintrag %v fehlt im Menü Bild", a)
		return false
	}
	if !an(aktBildgroesse) || !an(aktRandDialog) || an(aktOriginalgroesse) {
		t.Fatalf("Ausgangslage: Bildgröße %v Rand %v Original %v", an(aktBildgroesse), an(aktRandDialog),
			an(aktOriginalgroesse))
	}
	g := e.s.D.Groesse()
	stand := e.s.BildAenderung()
	liste := e.bildgroesseListe()
	var fuenfzig menueEintrag
	for _, en := range liste {
		if en.text == "50%" {
			fuenfzig = en
		}
	}
	if fuenfzig.tu == nil || !fuenfzig.an {
		t.Fatalf("50 %% fehlt oder grau: %+v", liste)
	}
	fuenfzig.tu(layout.Context{})
	a := e.s.D.AusgabeGroesse()
	if e.s.D.Skala() != document.SkalaProzent(50) || e.meldung.Text != skalaMeldung(document.SkalaProzent(50), a) ||
		!e.s.Geaendert() {
		t.Fatalf("50 %%: %v %q", e.s.D.Skala(), e.meldung.Text)
	}
	if e.s.D.Groesse() != g || e.s.BildAenderung() != stand {
		t.Error("die Leinwand hat sich geändert")
	}
	if !an(aktOriginalgroesse) {
		t.Error("„Original size“ bei 50 % grau")
	}
	if txt := fussText(feldBildVon(e)); txt != "Image 40 × 30 → 20 × 15" {
		t.Errorf("Feld Bild %q", txt)
	}
	// Breiten über 400 % (40 px → 800 px sind 2000 %) sind grau und erklären sich.
	for _, en := range e.bildgroesseListe() {
		if en.text == "800 px wide" && (en.an || en.erklaerung == "") {
			t.Errorf("800 px: an %v, Erklärung %q", en.an, en.erklaerung)
		}
	}
	e.meldung.Text = ""
	e.fuehreAus(layout.Context{}, aktOriginalgroesse, true)
	if e.meldung.Text != skalaMeldung(document.Skala{}, e.s.D.AusgabeGroesse()) {
		t.Errorf("Meldung nach Originalgröße %q", e.meldung.Text)
	}
	if !e.s.D.Skala().Eins() || an(aktOriginalgroesse) {
		t.Errorf("Original: %v", e.s.D.Skala())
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
	if err := e.s.D.SetzeSkala(document.SkalaProzent(50)); err != nil {
		t.Fatal(err)
	}
	if f := druckFaktor(e.s.D); f != 0.5 {
		t.Errorf("50 %%: %v", f)
	}
}
