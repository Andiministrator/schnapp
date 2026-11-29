// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// F-172: Ein Klick rechts außen auf die Schrift trifft. Zehn „W“ im Grad 40 sind rund 390 Pixel breit, die alte
// Schätzung (0,6 em je Zeichen) endete bei 240.
func TestTrefferTextRechtsAussen(t *testing.T) {
	tx := document.Text{ID: 1, Ort: document.Pt(10, 10), Inhalt: "WWWWWWWWWW", Schriftgrad: 40}
	ink := document.Reichweite(tx)
	p := document.Pt(ink.Max.X-3, 10+40*0.6)
	if p.X < 10+300 {
		t.Fatalf("Voraussetzung: Tinte reicht nur bis %v", ink.Max.X)
	}
	if id, ok := Treffer([]document.Objekt{tx}, p, 0); !ok || id != 1 {
		t.Errorf("Klick auf die letzte Glyphe bei %v trifft nicht", p)
	}
	if _, ok := Treffer([]document.Objekt{tx}, document.Pt(ink.Max.X+60, 30), 0); ok {
		t.Error("Klick weit rechts neben dem Text trifft")
	}
}

// F-172: Die Ziffern einer fünfstelligen Nummer ragen über den Kreis hinaus und zählen als Treffer.
func TestTrefferNummerZiffernAusserhalbKreis(t *testing.T) {
	n := document.Nummer{ID: 1, Mitte: document.Pt(100, 100), Wert: 88888, Radius: 6}
	ink, ok := document.NummerTinte(n)
	if !ok || ink.Max.X <= 106+1 {
		t.Fatalf("Voraussetzung: Ziffern %v ragen nicht über den Kreis", ink)
	}
	p := document.Pt(ink.Max.X-1.5, 100)
	if _, ok := Treffer([]document.Objekt{n}, p, 0); !ok {
		t.Errorf("Klick auf die letzte Ziffer bei %v trifft nicht", p)
	}
}

// ADR-0051 Nachtrag 3: Die Kreise der Spitze einer Gedankenblase treffen, die Lücke zwischen ihnen nicht.
func TestTrefferGedankenkreise(t *testing.T) {
	sp := document.Pt(400, 300)
	tx := document.Text{ID: 1, Ort: document.Pt(10, 10), Inhalt: "Hallo", Schriftgrad: 20, Spitze: &sp,
		Blasenform: document.BlaseWolke}
	kreise, _ := tx.Gedankenkreise()
	if len(kreise) != 3 {
		t.Fatalf("%d Kreise", len(kreise))
	}
	for _, k := range kreise {
		if _, ok := Treffer([]document.Objekt{tx}, k.Mitte.Plus(document.Pt(k.Radius*0.9, 0)), 0); !ok {
			t.Errorf("Kreis %v trifft nicht", k)
		}
	}
	luecke := kreise[0].Mitte.Plus(kreise[1].Mitte).Mal(0.5)
	if _, ok := Treffer([]document.Objekt{tx}, luecke, 0); ok {
		t.Error("Lücke zwischen den Kreisen trifft")
	}
}

// F-1071 (Kritik #321 K-3): Bei einer runden Blase trifft die leere Ecke des Körperrahmens nicht, der Körper, das
// Dreieck und die Spitze treffen; die eckige trifft wie bisher im ganzen Rahmen.
func TestTrefferRundeBlase(t *testing.T) {
	sp := document.Pt(-200, 300)
	for _, f := range document.Blasenformen {
		tx := document.Text{ID: 1, Ort: document.Pt(10, 10), Inhalt: "Hallo Welt\nzweite", Schriftgrad: 20, Spitze: &sp,
			Blasenform: f}
		g := tx.Grenzen()
		ecke := g.Min.Plus(document.Pt(1, 1))
		_, ok := Treffer([]document.Objekt{tx}, ecke, 0)
		if want := f == document.BlaseEckig; ok != want {
			t.Errorf("%v: Ecke trifft %v, erwartet %v", f, ok, want)
		}
		for _, p := range []document.Punkt{g.Min.Plus(g.Max).Mal(0.5), sp} {
			if _, ok := Treffer([]document.Objekt{tx}, p, 0); !ok {
				t.Errorf("%v: %v trifft nicht", f, p)
			}
		}
	}
}
