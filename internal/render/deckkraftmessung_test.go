// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"errors"
	"image"
	"image/color"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/document"
)

// budgetFuellen legt auf ein deckendes Bild der Größe g so viele Objekte aus neu, wie Pruefe gerade noch annimmt
// (F-1473, Messaufbau der Kritik #437 N-1).
func budgetFuellen(t testing.TB, g image.Point, neu func() document.Objekt) (*document.Dokument, int) {
	t.Helper()
	d, err := document.Neu(deckendesBild(g.X, g.Y))
	if err != nil {
		t.Fatal(err)
	}
	for n := 0; ; n++ {
		id, err := d.Hinzufuegen(neu())
		if err != nil {
			t.Fatal(err)
		}
		if err := Pruefe(d); err != nil {
			if !errors.Is(err, ErrZuAufwendig) {
				t.Fatal(err)
			}
			if err := d.Entfernen(id); err != nil {
				t.Fatal(err)
			}
			return d, n
		}
	}
}

// TestDeckkraftMessung misst die Renderzeit an der Budgetgrenze mit und ohne Gruppendeckkraft bzw. Mischung (F-1473).
// Das Zeitversprechen ist rund 21 s (ADR-0020 Nachträge 3, 12, 13, 15). Gemessen am 05.12.2026, 4000×3000, je die
// größte Zahl, die Pruefe annimmt (vor F-1473 / danach mit 16 Kernen / danach mit GOMAXPROCS=4 / danach mit 1):
//   - Kästen deckend (208): 11,2 / 5,7 / 5,3 / 7,4 s
//   - Kästen 50 % (138): 48,8 / 7,4 / 8,3 / 20,1 s
//   - Zickzack-Vielecke 1024 Ecken ohne Strich deckend (347): 27 bis 45 / 17,4 / 17,8 / 26,8 s
//   - dieselben mit 50 % (198): 26,5 / 14,7 / 17,1 / 37,1 s
//   - Textmarker bildgroß (207): 17,6 / 10,7 / 14,3 / 40,4 s
//   - Lupen mit bildgroßem Ziel (Kritik #441 K-1, F-1476; vor / 16 / 4 / 2 / 1 Kern): deckend (207) 70,9 / 11,7 / 16,5
//     / 27,0 / 49,5 s, zweifach (166) 54,0 / 10,6 / 13,7 / 23,0 / 40,0 s, mit 50 % (138) 49,6 / 10,9 / 14,9 / 24,3 /
//     44,8 s
//
// Unter 4 Kernen reißen Vielecke, Textmarker und Lupen das Versprechen weiter (F-1475; mit 2 Kernen 23 bis 28 s).
// SCHNAPP_MESSUNG_FALL wählt Fälle nach einem Teil ihres Namens.
func TestDeckkraftMessung(t *testing.T) {
	if os.Getenv("SCHNAPP_MESSUNG") == "" {
		t.Skip("Messung: SCHNAPP_MESSUNG=1 setzen")
	}
	g := image.Pt(4000, 3000)
	gx, gy := float64(g.X), float64(g.Y)
	kasten := func(tr uint8) func() document.Objekt {
		return func() document.Objekt {
			k := document.Kasten{
				Bereich:  document.R(document.Pt(1, 1), document.Pt(gx-1, gy-1)),
				Strich:   document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 6},
				Fuellung: color.NRGBA{G: 120, B: 200, A: 255},
			}
			return document.MitEbene(k, document.Ebene{Transparenz: tr})
		}
	}
	zickzack := make([]document.Punkt, 1024)
	for i := range zickzack {
		y := 1.0
		if i%2 == 1 {
			y = gy - 1
		}
		zickzack[i] = document.Pt(1+(gx-2)*float64(i)/1023, y)
	}
	vieleck := func(tr uint8) func() document.Objekt {
		return func() document.Objekt {
			v := document.NeuesVieleck(zickzack, document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 0},
				color.NRGBA{G: 120, B: 200, A: 255})
			return document.MitEbene(v, document.Ebene{Transparenz: tr})
		}
	}
	textmarker := func() document.Objekt {
		p := document.GeraderPfeil(document.Pt(1, gy/2), document.Pt(gx-1, gy/2),
			document.Strich{Farbe: color.NRGBA{R: 255, G: 230, A: 255}, Breite: gy - 2})
		p.Ende = document.KopfKeine
		return document.MitEbene(p, document.Ebene{Mischung: document.MischMultiplizieren})
	}
	lupe := func(quelle document.Rechteck, tr uint8) func() document.Objekt { // Ziel bildgroß (Kritik #441 K-1, F-1476)
		return func() document.Objekt {
			l := document.Lupe{Quelle: quelle, Ziel: document.R(document.Pt(1, 1), document.Pt(gx-1, gy-1)),
				Strich: document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 6}}
			return document.MitEbene(l, document.Ebene{Transparenz: tr})
		}
	}
	for _, f := range []struct {
		name string
		neu  func() document.Objekt
	}{
		{"Kästen deckend", kasten(0)},
		{"Kästen 50 %", kasten(50)},
		{"Vielecke deckend", vieleck(0)},
		{"Vielecke 50 %", vieleck(50)},
		{"Textmarker bildgroß", textmarker},
		{"Lupe deckend", lupe(document.R(document.Pt(1000, 1000), document.Pt(1250, 1187)), 0)},
		{"Lupe zweifach", lupe(document.R(document.Pt(1000, 750), document.Pt(3000, 2250)), 0)},
		{"Lupe 50 %", lupe(document.R(document.Pt(1000, 1000), document.Pt(1250, 1187)), 50)},
	} {
		if w := os.Getenv("SCHNAPP_MESSUNG_FALL"); w != "" && !strings.Contains(f.name, w) {
			continue
		}
		d, n := budgetFuellen(t, g, f.neu)
		t0 := time.Now()
		if _, err := Bild(d); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: %d Stück, Aufwand %.3g, %v", f.name, n, Aufwand(d), time.Since(t0))
	}
}
