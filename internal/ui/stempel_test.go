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
	"github.com/Andiministrator/schnapp/internal/icons"
	"github.com/Andiministrator/schnapp/internal/render"
)

// ADR-0052 Punkt 2: Der Editor zeichnet Stempel wie der Renderer (mit und ohne Plakette, Warnung als Dreieck);
// höchstens 0,5 % der gefärbten Pixel grob verschieden.
func TestEditorZeichnetStempelWieRenderer(t *testing.T) {
	i18n.Setze(nil)
	bild := image.NewNRGBA(image.Rect(0, 0, 400, 140))
	draw.Draw(bild, bild.Bounds(), image.NewUniform(color.NRGBA{255, 255, 255, 255}), image.Point{}, draw.Src)
	d, err := document.Neu(bild)
	if err != nil {
		t.Fatal(err)
	}
	for i, z := range icons.Stempel {
		vorn, grund := canvas.StempelFarben(z.Name)
		if i%2 == 1 {
			grund = color.NRGBA{}
			vorn.A = 128 // durchscheinend: Überlappungen decken einmal wie im Renderer (F-1096)
		}
		x := float64(i%6)*64 + 8
		y := float64(i/6)*66 + 6
		if _, err := d.Hinzufuegen(document.Stempel{Name: z.Name, Bereich: document.R(document.Pt(x, y), document.Pt(x+56, y+56)),
			Farbe: vorn, Grund: grund}); err != nil {
			t.Fatal(err)
		}
	}
	e := &editor{s: canvas.NeueSitzung(d)}
	soll, err := render.Bild(d)
	if err != nil {
		t.Fatal(err)
	}
	ist := headlessBild(t, image.Pt(400, 140), func(gtx layout.Context) {
		paint.NewImageOp(e.s.Leinwandbild()).Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		e.zeichneObjekte(gtx)
	})
	gefaerbt, grob := 0, 0
	for y := 0; y < 140; y++ {
		for x := 0; x < 400; x++ {
			a, b := ist.RGBAAt(x, y), soll.NRGBAAt(x, y)
			if b != (color.NRGBA{255, 255, 255, 255}) {
				gefaerbt++
			}
			if absInt(int(a.R)-int(b.R)) > 100 || absInt(int(a.G)-int(b.G)) > 100 || absInt(int(a.B)-int(b.B)) > 100 {
				grob++
			}
		}
	}
	if gefaerbt < 5000 || grob > gefaerbt/200 {
		t.Errorf("%d gefärbte Pixel, %d grob verschieden", gefaerbt, grob)
	}
}

// ADR-0052 Punkt 7: Beim Werkzeug Stempel zeigt die Leiste zwölf Kacheln; ein Klick wählt das Zeichen, mit gewähltem
// Stempel ändert er ihn; „+“ vergrößert; die Statuszeile nennt das Zeichen.
func TestStempelLeiste(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	id, err := l.e.s.D.Hinzufuegen(document.Stempel{Name: "check", Bereich: document.R(document.Pt(30, 30), document.Pt(78, 78))})
	if err != nil {
		t.Fatal(err)
	}
	l.e.s.Auswahl = id
	l.setle()
	r := l.e.stempelL.rahmen[1] // Kreuz
	if r.Empty() || l.e.stempelL.rahmen[11].Empty() {
		t.Fatal("Kacheln fehlen")
	}
	l.klick(r.Min.Add(r.Max).Div(2))
	l.setle()
	o, _ := l.e.s.D.Objekt(id)
	if o.(document.Stempel).Name != "cross" {
		t.Errorf("Klick auf Kreuz: %q", o.(document.Stempel).Name)
	}
	if got := l.e.hinweis(); got != "Stamp: Cross" {
		t.Errorf("Statuszeile %q", got)
	}
	g := l.e.stempelL.gRahmen[1]
	l.klick(g.Min.Add(g.Max).Div(2))
	o, _ = l.e.s.D.Objekt(id)
	if b := o.(document.Stempel).Bereich; b.Breite() != 56 {
		t.Errorf("„+“: Breite %v, Soll 56", b.Breite())
	}
	if len(l.e.stempelL.alle()) != 14 {
		t.Error("Kacheln und Größe fehlen in der Fokusfahrt")
	}
}

// ADR-0052 Punkt 6: Die Taste S wählt das Werkzeug Stempel, sein Symbol ist „stamp“, die Leiste zeigt die Kacheln.
func TestTasteSStempel(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.taste("S", 0)
	if l.e.s.Werkzeug != canvas.WerkzeugStempel || werkzeugSymbol(canvas.WerkzeugStempel).Name != "stamp" {
		t.Fatalf("Werkzeug %v", l.e.s.Werkzeug)
	}
	l.setle()
	if l.e.stempelL.rahmen[0].Empty() {
		t.Error("keine Kacheln beim Werkzeug Stempel")
	}
}

// F-1099: Die Leiste zeigt bei verschieden großen gewählten Stempeln „Mixed“, sonst die Größe.
func TestStempelGroesseText(t *testing.T) {
	i18n.Setze(nil)
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	// Klein und oben links, damit beide im (kleinen) Bild des Laufs sichtbar sind und WaehleAlle sie erfasst.
	l.e.s.D.Hinzufuegen(document.Stempel{Name: "check", Bereich: document.R(document.Pt(2, 2), document.Pt(20, 20))})
	l.e.s.D.Hinzufuegen(document.Stempel{Name: "check", Bereich: document.R(document.Pt(22, 2), document.Pt(38, 18))})
	l.e.s.SetzeWerkzeug(canvas.WerkzeugAuswahl)
	l.e.s.WaehleAlle()
	if got := stempelGroesseText(l.e.s.Stempelgroesse()); got != "Mixed" {
		t.Errorf("verschiedene Größen: %q", got)
	}
	if got := stempelGroesseText(47.6); got != "48 px" {
		t.Errorf("47,6: %q", got)
	}
}
