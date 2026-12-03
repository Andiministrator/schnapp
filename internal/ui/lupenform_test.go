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

// ADR-0050 Punkte 3 und 4: Der Editor zeichnet Rahmen und Inhalt einer Lupe mit Form wie der Renderer — höchstens 0,5 %
// der Pixel grob verschieden (Kantenglättung am Rand der Form).
func TestEditorZeichnetLupenformWieRenderer(t *testing.T) {
	i18n.Setze(nil)
	for _, form := range []document.Lupenform{document.LupeAbgerundet, document.LupeEllipse} {
		for _, art := range []document.Strichart{document.StrichVoll, document.StrichGepunktet} {
			bild := image.NewNRGBA(image.Rect(0, 0, 240, 160))
			draw.Draw(bild, bild.Bounds(), image.NewUniform(color.NRGBA{255, 255, 255, 255}), image.Point{}, draw.Src)
			for y := 10; y < 50; y++ { // Streifenmuster in der Quelle, damit der Inhalt zählt
				for x := 10; x < 60; x++ {
					if (x/4)%2 == 0 {
						bild.SetNRGBA(x, y, color.NRGBA{20, 40, 200, 255})
					}
				}
			}
			d, err := document.Neu(bild)
			if err != nil {
				t.Fatal(err)
			}
			l := document.Lupe{Quelle: document.R(document.Pt(10, 10), document.Pt(60, 50)),
				Ziel: document.R(document.Pt(100, 20), document.Pt(200, 100)), Form: form,
				Strich: document.Strich{Farbe: color.NRGBA{R: 200, G: 20, B: 20, A: 255}, Breite: 5, Art: art}}
			if _, err := d.Hinzufuegen(l); err != nil {
				t.Fatal(err)
			}
			e := &editor{s: canvas.NeueSitzung(d)}
			soll, err := render.Bild(d)
			if err != nil {
				t.Fatal(err)
			}
			ist := headlessBild(t, image.Pt(240, 160), func(gtx layout.Context) {
				paint.NewImageOp(e.s.Leinwandbild()).Add(gtx.Ops)
				paint.PaintOp{}.Add(gtx.Ops)
				e.zeichneObjekte(gtx)
			})
			gefaerbt, grob := 0, 0
			for y := 0; y < 160; y++ {
				for x := 0; x < 240; x++ {
					a, b := ist.RGBAAt(x, y), soll.NRGBAAt(x, y)
					if b.G < 128 {
						gefaerbt++
					}
					if absInt(int(a.R)-int(b.R)) > 100 || absInt(int(a.G)-int(b.G)) > 100 || absInt(int(a.B)-int(b.B)) > 100 {
						grob++
						if grob <= 10 {
							t.Logf("grob bei %d,%d: Editor %v, Renderer %v", x, y, a, b)
						}
					}
				}
			}
			t.Logf("%s/%s: %d gefärbte Pixel, %d grob verschieden", form.Name(), art.Name(), gefaerbt, grob)
			if gefaerbt < 2000 || grob > gefaerbt/200 {
				t.Errorf("%s/%s: %d gefärbte Pixel, %d grob verschieden (Soll höchstens 0,5 %%)", form.Name(), art.Name(), gefaerbt, grob)
			}
		}
	}
}

// ADR-0050 Punkt 9: Beim Werkzeug Lupe und bei gewählter Lupe zeigt die Leiste drei Knöpfe; ein Klick ändert die gewählte
// Lupe als einen Rückgängig-Schritt, die Statuszeile nennt die Form; bei anderen Objekten fehlt der Abschnitt.
func TestLupenformLeiste(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	mehrOptionenAn(l.e.s) // die seltenen Zeilen zeigen (ADR-0031 Nachtrag 18)
	l.setle()
	if !l.e.lupenform.rahmen[0].Empty() {
		t.Fatal("Form beim gewählten Text sichtbar")
	}
	l.e.s.Auswahl = 0
	l.taste("M", 0)
	l.setle()
	if l.e.lupenform.rahmen[2].Empty() {
		t.Fatal("Werkzeug Lupe ohne Knöpfe der Form")
	}
	id, err := l.e.s.D.Hinzufuegen(document.Lupe{Quelle: document.R(document.Pt(1, 1), document.Pt(5, 4)),
		Ziel: document.R(document.Pt(20, 10), document.Pt(28, 16)), Strich: document.Strich{Farbe: canvas.Beschriftungsfarben[0], Breite: 2}})
	if err != nil {
		t.Fatal(err)
	}
	l.e.s.Auswahl = id
	l.setle()
	r := l.e.lupenform.rahmen[2]
	vor := l.e.s.D.Stand()
	l.klick(r.Min.Add(r.Max).Div(2))
	o, _ := l.e.s.D.Objekt(id)
	if o.(document.Lupe).Form != document.LupeEllipse || l.e.s.D.Stand() == vor {
		t.Errorf("Klick auf Ellipse: Form %v", o.(document.Lupe).Form)
	}
	l.setle()
	if got := l.e.hinweis(); got != "Shape: Ellipse" {
		t.Errorf("Statuszeile %q", got)
	}
	if len(l.e.lupenform.alle()) != 3 {
		t.Error("Knöpfe fehlen in der Fokusfahrt")
	}
}
