// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"

	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/widget/material"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/render"
)

// drehObjekte sind je Art ein Objekt für den Vergleich Editor gegen Renderer, gedreht um w.
func drehObjekte(w float64) []document.Objekt {
	st := document.Strich{Farbe: color.NRGBA{R: 200, B: 40, A: 255}, Breite: 5}
	sp := document.Pt(250, 300)
	os := []document.Objekt{
		document.Kasten{Bereich: document.R(document.Pt(20, 20), document.Pt(120, 70)), Strich: st,
			Fuellung: color.NRGBA{G: 90, B: 160, A: 255}},
		document.Kasten{Bereich: document.R(document.Pt(150, 20), document.Pt(260, 80)), Strich: st, Eckradius: 14},
		document.Kasten{Bereich: document.R(document.Pt(290, 20), document.Pt(390, 90)), Strich: st,
			Form: document.FormEllipse, Fuellung: color.NRGBA{R: 240, G: 200, A: 255}},
		document.Kasten{Bereich: document.R(document.Pt(20, 110), document.Pt(120, 160)),
			Strich: document.Strich{Farbe: color.NRGBA{B: 200, A: 255}, Breite: 4, Art: document.StrichGestrichelt}},
		document.Text{Ort: document.Pt(160, 120), Inhalt: "Hallo Welt", Schriftgrad: 22,
			Farbe: color.NRGBA{R: 20, G: 20, B: 20, A: 255}, Hintergrund: color.NRGBA{R: 250, G: 210, B: 60, A: 255},
			Rand: document.Rand{Farbe: color.NRGBA{B: 220, G: 60, A: 255}, Breite: 4}},
		document.Text{Ort: document.Pt(280, 200), Inhalt: "Blase", Schriftgrad: 20, Farbe: color.NRGBA{A: 255},
			Hintergrund: color.NRGBA{R: 120, G: 220, B: 120, A: 255}, Spitze: &sp},
		document.Nummer{Mitte: document.Pt(60, 250), Radius: 34, Wert: 47, Farbe: color.NRGBA{R: 220, A: 255}},
		document.Stempel{Name: "check", Bereich: document.R(document.Pt(120, 200), document.Pt(180, 260)),
			Farbe: color.NRGBA{R: 255, G: 255, B: 255, A: 255}, Grund: color.NRGBA{G: 150, B: 60, A: 255}},
	}
	for i, o := range os {
		if g, ok := document.MitDrehung(o, w); ok {
			os[i] = g
		}
	}
	return os
}

// ADR-0062 Punkt 3: Der Editor zeichnet gedrehte Objekte aus denselben gedrehten Teilen wie der Renderer. Verglichen
// wird das Zeichnen ohne Fenster bei Zoom 100 % mit render.Bild bei 0°, 30° und 90°; Kantenpixel weichen durch die
// Glättung ab, ein ungedrehtes oder versetztes Objekt nicht. Bei 0° zeichnet der Editor die Ziffern der Nummer weiter
// über Gio (eigene Glättung und Lage); die Nummer zählt dort nicht mit.
func TestEditorZeichnetGedrehtWieRenderer(t *testing.T) {
	i18n.Setze(nil)
	for _, w := range []float64{0, 30, 90} {
		t.Run(fmt.Sprint(w), func(t *testing.T) {
			bild := image.NewNRGBA(image.Rect(0, 0, 420, 320))
			draw.Draw(bild, bild.Bounds(), image.NewUniform(color.NRGBA{255, 255, 255, 255}), image.Point{}, draw.Src)
			d, err := document.Neu(bild)
			if err != nil {
				t.Fatal(err)
			}
			for _, o := range drehObjekte(w) {
				if _, err := d.Hinzufuegen(o); err != nil {
					t.Fatal(err)
				}
			}
			e := &editor{s: canvas.NeueSitzung(d), thema: material.NewTheme()}
			soll, err := render.Bild(d)
			if err != nil {
				t.Fatal(err)
			}
			ist := headlessBild(t, image.Pt(420, 320), func(gtx layout.Context) {
				paint.NewImageOp(e.s.Leinwandbild()).Add(gtx.Ops)
				paint.PaintOp{}.Add(gtx.Ops)
				e.zeichneObjekte(gtx)
			})
			gefaerbt, grob := 0, 0
			for y := 0; y < 320; y++ {
				for x := 0; x < 420; x++ {
					if dx, dy := x-60, y-250; w == 0 && dx*dx+dy*dy <= 36*36 {
						continue // ungedreht setzt der Editor die Ziffern über Gio (eigene Glättung), nicht Teil des Vergleichs
					}
					a, b := ist.RGBAAt(x, y), soll.NRGBAAt(x, y)
					if b.R < 200 || b.G < 200 || b.B < 200 {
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
			t.Logf("%v°: %d gefärbte Pixel, %d grob verschieden", w, gefaerbt, grob)
			if gefaerbt < 5000 || grob > gefaerbt/200 {
				t.Errorf("%v°: %d gefärbte Pixel, %d grob verschieden (Soll höchstens 0,5 %%)", w, gefaerbt, grob)
			}
		})
	}
}

// Gegenprobe: ein gedrehtes Objekt, das der Editor ungedreht zeichnete, fiele beim Vergleich auf.
func TestGedrehtUngedrehtWaereSichtbar(t *testing.T) {
	bild := image.NewNRGBA(image.Rect(0, 0, 200, 200))
	draw.Draw(bild, bild.Bounds(), image.NewUniform(color.NRGBA{255, 255, 255, 255}), image.Point{}, draw.Src)
	d, err := document.Neu(bild)
	if err != nil {
		t.Fatal(err)
	}
	k := document.Kasten{Bereich: document.R(document.Pt(40, 80), document.Pt(160, 120)), Fuellung: color.NRGBA{A: 255}}
	g, _ := document.MitDrehung(k, 90)
	if _, err := d.Hinzufuegen(g); err != nil {
		t.Fatal(err)
	}
	e := &editor{s: canvas.NeueSitzung(d)}
	ist := headlessBild(t, image.Pt(200, 200), func(gtx layout.Context) { e.zeichneObjekte(gtx) })
	// gedreht steht der Balken senkrecht: (100, 50) gefüllt, (50, 100) leer
	if ist.RGBAAt(100, 50).A < 200 || ist.RGBAAt(50, 100).A > 50 {
		t.Errorf("gedrehter Kasten: bei (100,50) %v, bei (50,100) %v", ist.RGBAAt(100, 50), ist.RGBAAt(50, 100))
	}
}

// Auswahlrahmen und Drehgriff eines gedrehten Objekts (ADR-0062 Punkt 5): der Rahmen läuft gedreht (an der Mitte der
// gedrehten Kante grün, in der Ecke der Hülle nicht), der Drehgriff steht als heller Kreis über der gedrehten
// Oberkante.
func TestEditorZeichnetGedrehtenRahmenUndDrehgriff(t *testing.T) {
	l, k := drehLauf(t)
	l.e.s.SetzeDrehgriffAbstand(26)
	if !l.e.s.Drehe(45) {
		t.Fatal("Drehe")
	}
	b := headlessBild(t, image.Pt(1200, 900), func(gtx layout.Context) { l.e.zeichneAuswahl(gtx) })
	o, _ := l.e.s.D.Objekt(k)
	ecken, ok := canvas.AuswahlUmriss(o)
	if !ok {
		t.Fatal("kein Umriss")
	}
	fe := func(p document.Punkt) document.Punkt { return l.e.s.Abb.ZuFenster(l.e.s.D.ZuAnsicht(p)) }
	// Mitte der gedrehten Kante zwischen Ecke 0 und 1, 2 px nach außen (Rahmen steht 2 dp ab)
	a, c := fe(ecken[0]), fe(ecken[1])
	m := a.Plus(c).Mal(0.5)
	mitte := fe(document.Pt((ecken[0].X+ecken[2].X)/2, (ecken[0].Y+ecken[2].Y)/2))
	aussen := m.Plus(einheit(m.Minus(mitte)).Mal(2))
	gruen := 0
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if p := b.RGBAAt(int(aussen.X)+dx, int(aussen.Y)+dy); p.G > p.R+40 {
				gruen++
			}
		}
	}
	if gruen == 0 {
		t.Errorf("kein Rahmen an der gedrehten Kante bei %v", aussen)
	}
	h := o.Grenzen()
	hull := fe(h.Min)
	if p := b.RGBAAt(int(hull.X)-2, int(hull.Y)-2); p.A > 0 {
		t.Errorf("Rahmen in der Ecke der Hülle: %v", p)
	}
	g, _, ok := l.e.s.Drehgriff()
	if !ok {
		t.Fatal("kein Drehgriff")
	}
	if p := b.RGBAAt(int(math.Round(g.X)), int(math.Round(g.Y))); p.R != farbeText.R || p.G != farbeText.G || p.B != farbeText.B {
		t.Errorf("Drehgriff bei %v: %v", g, p)
	}
}

// Der Drehzeiger verbirgt den Systemzeiger; der Editor zeichnet ihn selbst (ADR-0062 Nachtrag 4).
func TestDrehzeigerOhneSystemzeiger(t *testing.T) {
	if systemZeiger(canvas.ZeigerDrehen) != pointer.CursorNone {
		t.Error("Drehzeiger: Systemzeiger nicht verborgen")
	}
}
