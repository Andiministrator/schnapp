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

// ADR-0051 Punkt 4: Der Editor zeichnet Sprechblasen mit Form wie der Renderer — mit Dreieck, ohne Dreieck (Spitze im
// Körper) und ohne Füllung (Schenkel); höchstens 0,5 % der gefärbten Pixel grob verschieden.
func TestEditorZeichnetBlasenformWieRenderer(t *testing.T) {
	i18n.Setze(nil)
	for _, form := range []document.Blasenform{document.BlaseAbgerundet, document.BlasePille, document.BlaseEllipse,
		document.BlaseWolke} { // Wolke: Körper und Kreise der Spitze, ohne Füllung deren Umrisse (ADR-0051 Nachtrag 3)
		bild := image.NewNRGBA(image.Rect(0, 0, 320, 200))
		draw.Draw(bild, bild.Bounds(), image.NewUniform(color.NRGBA{255, 255, 255, 255}), image.Point{}, draw.Src)
		d, err := document.Neu(bild)
		if err != nil {
			t.Fatal(err)
		}
		rot := color.NRGBA{R: 200, G: 20, B: 20, A: 255}
		spitze, innen := document.Pt(20, 180), document.Pt(250, 50)
		for _, o := range []document.Text{
			{Ort: document.Pt(60, 30), Inhalt: "Hallo Welt\nzweite", Schriftgrad: 20, Farbe: color.NRGBA{A: 255},
				Hintergrund: rot, Spitze: &spitze, Blasenform: form},
			{Ort: document.Pt(220, 40), Inhalt: "Innen", Schriftgrad: 16, Farbe: color.NRGBA{A: 255}, Hintergrund: rot,
				Spitze: &innen, Blasenform: form},
			{Ort: document.Pt(200, 130), Inhalt: "Leer", Schriftgrad: 16, Farbe: rot,
				Spitze: &spitze, Blasenform: form},
		} {
			if _, err := d.Hinzufuegen(o); err != nil {
				t.Fatal(err)
			}
		}
		e := &editor{s: canvas.NeueSitzung(d)}
		soll, err := render.Bild(d)
		if err != nil {
			t.Fatal(err)
		}
		ist := headlessBild(t, image.Pt(320, 200), func(gtx layout.Context) {
			paint.NewImageOp(e.s.Leinwandbild()).Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			e.zeichneObjekte(gtx)
		})
		gefaerbt, grob := 0, 0
		for y := 0; y < 200; y++ {
			for x := 0; x < 320; x++ {
				a, b := ist.RGBAAt(x, y), soll.NRGBAAt(x, y)
				if b.G < 128 {
					gefaerbt++
				}
				if absInt(int(a.G)-int(b.G)) > 100 {
					grob++
					if grob <= 5 {
						t.Logf("grob bei %d,%d: Editor %v, Renderer %v", x, y, a, b)
					}
				}
			}
		}
		t.Logf("%s: %d gefärbte Pixel, %d grob verschieden", form.Name(), gefaerbt, grob)
		if gefaerbt < 3000 || grob > gefaerbt/200 {
			t.Errorf("%s: %d gefärbte Pixel, %d grob verschieden", form.Name(), gefaerbt, grob)
		}
	}
}

// ADR-0051 Punkt 6: Bei gewählter Sprechblase vier Knöpfe unter „Spitze“, ein Klick ändert die Form; bei einem Text ohne
// Spitze fehlt der Abschnitt.
func TestBlasenformLeiste(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	sp := document.Pt(5, 60)
	id, err := l.e.s.D.Hinzufuegen(document.Text{Ort: document.Pt(30, 10), Inhalt: "Hi", Schriftgrad: 12,
		Farbe: color.NRGBA{A: 255}, Hintergrund: color.NRGBA{R: 255, A: 255}})
	if err != nil {
		t.Fatal(err)
	}
	l.e.s.Auswahl = id
	l.setle()
	if !l.e.blasenform.rahmen[0].Empty() {
		t.Fatal("Form beim Text ohne Spitze sichtbar")
	}
	o, _ := l.e.s.D.Objekt(id)
	tx := o.(document.Text)
	tx.Spitze = &sp
	if err := l.e.s.D.Ersetzen(tx); err != nil {
		t.Fatal(err)
	}
	l.setle()
	r := l.e.blasenform.rahmen[2]
	if r.Empty() {
		t.Fatal("Sprechblase ohne Knöpfe der Form")
	}
	l.klick(r.Min.Add(r.Max).Div(2))
	o, _ = l.e.s.D.Objekt(id)
	if o.(document.Text).Blasenform != document.BlasePille {
		t.Errorf("Klick auf Pille: %v", o.(document.Text).Blasenform)
	}
	l.setle()
	if got := l.e.hinweis(); got != "Shape: Pill" {
		t.Errorf("Statuszeile %q", got)
	}
	if len(l.e.blasenform.alle()) != len(document.Blasenformen) {
		t.Error("Knöpfe fehlen in der Fokusfahrt")
	}
	// Fünfter Knopf: Gedankenblase (ADR-0051 Nachtrag 3).
	r = l.e.blasenform.rahmen[4]
	l.klick(r.Min.Add(r.Max).Div(2))
	o, _ = l.e.s.D.Objekt(id)
	if o.(document.Text).Blasenform != document.BlaseWolke {
		t.Errorf("Klick auf Wolke: %v", o.(document.Text).Blasenform)
	}
	l.setle()
	if got := l.e.hinweis(); got != "Shape: Thought (cloud)" {
		t.Errorf("Statuszeile %q", got)
	}
}
