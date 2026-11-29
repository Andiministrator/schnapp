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

// ADR-0053 Punkt 3: Der Editor zeichnet das Spotlight mit derselben Fläche wie der Renderer — außen abgedunkelt, innen
// unberührt, abgerundet und als Ellipse, mit Rand, auch über einer Naht; höchstens 0,5 % der Pixel grob verschieden.
func TestEditorZeichnetSpotlightWieRenderer(t *testing.T) {
	i18n.Setze(nil)
	for _, naht := range []bool{false, true} {
		bild := image.NewNRGBA(image.Rect(0, 0, 260, 160))
		draw.Draw(bild, bild.Bounds(), image.NewUniform(color.NRGBA{255, 255, 255, 255}), image.Point{}, draw.Src)
		d, err := document.Neu(bild)
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range []document.Objekt{
			document.Kasten{Bereich: document.R(document.Pt(20, 20), document.Pt(100, 80)), Aussen: true,
				Fuellung: color.NRGBA{A: 128}, Eckradius: 12},
			document.Kasten{Bereich: document.R(document.Pt(160, 50), document.Pt(240, 140)), Aussen: true,
				Fuellung: color.NRGBA{B: 120, A: 100}, Form: document.FormEllipse,
				Strich: document.Strich{Farbe: color.NRGBA{R: 220, A: 255}, Breite: 4}},
		} {
			if _, err := d.Hinzufuegen(o); err != nil {
				t.Fatal(err)
			}
		}
		if naht {
			if err := d.SetzeStreifen([]document.Streifen{{Von: 120, Bis: 140}}); err != nil {
				t.Fatal(err)
			}
		}
		e := &editor{s: canvas.NeueSitzung(d)}
		soll, err := render.Bild(d)
		if err != nil {
			t.Fatal(err)
		}
		gr := soll.Bounds().Size()
		ist := headlessBild(t, gr, func(gtx layout.Context) {
			paint.NewImageOp(e.s.Leinwandbild()).Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			e.zeichneObjekte(gtx)
		})
		grob := 0
		for y := 0; y < gr.Y; y++ {
			for x := 0; x < gr.X; x++ {
				if naht && x >= 120-int(document.KantenBandHalb) && x < 120+int(document.KantenBandHalb) {
					continue
				}
				a, b := ist.RGBAAt(x, y), soll.NRGBAAt(x, y)
				if absInt(int(a.R)-int(b.R)) > 40 || absInt(int(a.G)-int(b.G)) > 40 || absInt(int(a.B)-int(b.B)) > 40 {
					grob++
					if grob <= 10 {
						t.Logf("Naht %v: grob bei %d,%d: Editor %v, Renderer %v", naht, x, y, a, b)
					}
				}
			}
		}
		if grob > gr.X*gr.Y/200 {
			t.Errorf("Naht %v: %d Pixel grob verschieden", naht, grob)
		}
		// Stichprobe: außerhalb beider abgedunkelt; im hellen Bereich des ersten wirkt nur das zweite (ADR-0053 Punkt 6).
		if c, s := ist.RGBAAt(60, 50), soll.NRGBAAt(60, 50); c.R > 200 || c.B < 180 || absInt(int(c.R)-int(s.R)) > 3 {
			t.Errorf("Naht %v: im ersten %v, Renderer %v", naht, c, s)
		}
		if c := ist.RGBAAt(5, 150); c.R > 140 {
			t.Errorf("Naht %v: außen %v", naht, c)
		}
	}
}

// Taste L wählt das Werkzeug Spotlight; die Leiste zeigt „Shape“ wie bei der Lupe (ADR-0053 Punkt 7).
func TestTasteLWaehltSpotlight(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.s.Auswahl = 0
	l.taste("L", 0)
	if l.e.s.Werkzeug != canvas.WerkzeugSpotlight {
		t.Fatalf("Werkzeug %v", l.e.s.Werkzeug)
	}
	if l.e.lupenform.rahmen[0].Empty() {
		t.Error("kein Abschnitt „Shape“ beim Spotlight")
	}
	if l.e.werkzeugName(canvas.WerkzeugSpotlight) != "Spotlight" {
		t.Errorf("Name %q", l.e.werkzeugName(canvas.WerkzeugSpotlight))
	}
}
