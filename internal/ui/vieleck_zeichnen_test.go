// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	"gioui.org/layout"
	"gioui.org/op/paint"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/render"
)

// ADR-0065 Punkt 2: Der Editor zeichnet das Vieleck aus denselben Teilen wie der Renderer — Füllung nach der
// Windungszahl, eckiger Strich mit Gehrung und Abschrägung, voll und gemustert, auch über einer Naht. Verglichen wird
// das Zeichnen ohne Fenster bei Zoom 100 % mit render.Bild; Kantenpixel weichen durch die Glättung leicht ab.
func TestEditorZeichnetVieleckWieRenderer(t *testing.T) {
	i18n.Setze(nil)
	for _, fall := range []struct {
		name string
		art  document.Strichart
		naht bool
	}{{"voll", document.StrichVoll, false}, {"gestrichelt", document.StrichGestrichelt, false},
		{"gepunktet", document.StrichGepunktet, false}, {"voll über Naht", document.StrichVoll, true}} {
		bild := image.NewNRGBA(image.Rect(0, 0, 240, 160))
		draw.Draw(bild, bild.Bounds(), image.NewUniform(color.NRGBA{255, 255, 255, 255}), image.Point{}, draw.Src)
		d, err := document.Neu(bild)
		if err != nil {
			t.Fatal(err)
		}
		st := document.Strich{Farbe: color.NRGBA{R: 200, B: 40, A: 255}, Breite: 6, Art: fall.art}
		for _, o := range []document.Objekt{
			// Stern: Seiten kreuzen sich, spitze Ecken werden abgeschrägt.
			document.NeuesVieleck([]document.Punkt{document.Pt(60, 10), document.Pt(90, 140), document.Pt(10, 50),
				document.Pt(110, 50), document.Pt(30, 140)}, st, color.NRGBA{G: 160, B: 200, A: 255}),
			// mit einspringender Ecke, ohne Füllung
			document.NeuesVieleck([]document.Punkt{document.Pt(130, 20), document.Pt(225, 25), document.Pt(180, 80),
				document.Pt(220, 145), document.Pt(135, 140)}, st, color.NRGBA{}),
		} {
			if _, err := d.Hinzufuegen(o); err != nil {
				t.Fatal(err)
			}
		}
		if fall.naht {
			if err := d.SetzeStreifen([]document.Streifen{{Zeilen: true, Von: 70, Bis: 90}}); err != nil {
				t.Fatal(err)
			}
		}
		e := &editor{s: canvas.NeueSitzung(d)}
		soll, err := render.Bild(d)
		if err != nil {
			t.Fatal(err)
		}
		g := d.Groesse()
		ist := headlessBild(t, g, func(gtx layout.Context) {
			paint.NewImageOp(e.s.Leinwandbild()).Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			e.zeichneObjekte(gtx)
		})
		gefaerbt, grob := 0, 0
		for y := 0; y < g.Y; y++ {
			for x := 0; x < g.X; x++ {
				if fall.naht && y >= 70-20 && y <= 70+20 {
					continue // Kante der Naht (Fasersaum, Schatten): zeichnet der Editor getrennt (zeichneNaehte)
				}
				a, b := ist.RGBAAt(x, y), soll.NRGBAAt(x, y)
				if b.R < 220 {
					gefaerbt++
				}
				if absInt(int(a.R)-int(b.R)) > 100 || absInt(int(a.G)-int(b.G)) > 100 {
					grob++
					if grob <= 10 {
						t.Logf("%s: grob bei %d,%d: Editor %v, Renderer %v", fall.name, x, y, a, b)
					}
				}
			}
		}
		t.Logf("%s: %d gefärbte Pixel, %d grob verschieden", fall.name, gefaerbt, grob)
		if gefaerbt < 2000 || grob > gefaerbt/500 {
			t.Errorf("%s: %d gefärbte Pixel, %d grob verschieden (Soll höchstens 0,2 %%)", fall.name, gefaerbt, grob)
		}
	}
}
