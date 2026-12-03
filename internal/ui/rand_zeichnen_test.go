// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/widget/material"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/render"
)

// ADR-0021 Nachtrag 31 Punkt 9 (a): Der Editor zeichnet den Rand aus denselben Teilen wie der Renderer — Pfeil
// (gebogen, gestrichelt), Linie, Freihand, Text mit und ohne Füllung, Sprechblase, Nummer. Verglichen wird jeder Kanal;
// höchstens 0,2 % der gefärbten Pixel dürfen grob abweichen (Kantenglättung von Gio).
func TestEditorZeichnetRandWieRenderer(t *testing.T) {
	i18n.Setze(nil)
	bild := image.NewNRGBA(image.Rect(0, 0, 320, 220))
	draw.Draw(bild, bild.Bounds(), image.NewUniform(color.NRGBA{255, 255, 255, 255}), image.Point{}, draw.Src)
	d, err := document.Neu(bild)
	if err != nil {
		t.Fatal(err)
	}
	rand := document.Rand{Farbe: color.NRGBA{B: 220, G: 60, A: 255}}
	halb := document.Rand{Farbe: color.NRGBA{R: 30, G: 160, A: 140}, Breite: 5}
	st := document.Strich{Farbe: color.NRGBA{R: 230, G: 230, A: 255}, Breite: 6}
	gestr := st
	gestr.Art = document.StrichGestrichelt
	pf := document.Pfeil{A: document.Pt(20, 30), B: document.Pt(290, 40), K: document.Pt(150, 5), Strich: gestr}.
		MitKoepfen(document.KopfPunkt, document.KopfDreieck)
	pf.Rand = halb
	linie := document.GeraderPfeil(document.Pt(20, 70), document.Pt(140, 90), st).MitKoepfen(document.KopfKeine, document.KopfKeine)
	linie.Rand = rand
	fh := document.NeuerFreihand([]document.Punkt{document.Pt(170, 70), document.Pt(220, 100), document.Pt(260, 60),
		document.Pt(300, 95)}, st)
	fh.Rand = rand
	voll := document.Text{Ort: document.Pt(20, 130), Inhalt: "Rand", Schriftgrad: 22, Farbe: color.NRGBA{A: 255},
		Hintergrund: color.NRGBA{R: 255, G: 240, A: 255}, Rand: rand}
	leer := voll
	leer.Ort = document.Pt(110, 130)
	leer.Hintergrund = color.NRGBA{}
	spitze := document.Pt(190, 210)
	blase := voll
	blase.Ort = document.Pt(200, 130)
	blase.Spitze = &spitze
	blase.Rand = halb
	nr := document.Nummer{Mitte: document.Pt(290, 180), Wert: 3, Radius: 16, Farbe: color.NRGBA{R: 200, A: 255}, Rand: rand}
	for _, o := range []document.Objekt{pf, linie, fh, voll, leer, blase, nr} {
		if _, err := d.Hinzufuegen(o); err != nil {
			t.Fatal(err)
		}
	}
	e := &editor{s: canvas.NeueSitzung(d), thema: material.NewTheme()}
	soll, err := render.Bild(d)
	if err != nil {
		t.Fatal(err)
	}
	ist := headlessBild(t, image.Pt(320, 220), func(gtx layout.Context) {
		paint.NewImageOp(e.s.Leinwandbild()).Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		e.zeichneObjekte(gtx)
	})
	randPixel, grob := 0, 0
	for y := 0; y < 220; y++ {
		for x := 0; x < 320; x++ {
			if document.Pt(float64(x)+0.5, float64(y)+0.5).Minus(nr.Mitte).Laenge() < nr.Radius-2 {
				continue // Ziffern: Gios Schrift gegen die des Renderers, hier nicht verglichen
			}
			a, b := ist.RGBAAt(x, y), soll.NRGBAAt(x, y)
			if b.B > 150 && b.R < 60 || b.G > 120 && b.R < 60 && b.B < 60 {
				randPixel++ // in einer der Randfarben
			}
			if absInt(int(a.R)-int(b.R)) > 100 || absInt(int(a.G)-int(b.G)) > 100 || absInt(int(a.B)-int(b.B)) > 100 {
				grob++
				if grob <= 10 {
					t.Logf("grob bei %d,%d: Editor %v, Renderer %v", x, y, a, b)
				}
			}
		}
	}
	t.Logf("%d Randpixel, %d grob verschieden", randPixel, grob)
	if randPixel < 800 || grob > randPixel/500 {
		t.Errorf("%d Randpixel, %d grob verschieden (Soll höchstens 0,2 %%)", randPixel, grob)
	}
}
