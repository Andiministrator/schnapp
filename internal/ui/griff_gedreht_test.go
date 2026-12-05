// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// F-1396: Griffquadrate am gedrehten Objekt stehen mitgedreht — Mitte am Griff, Seite 2h, erste Kante in Richtung des
// Winkels.

import (
	"image"
	"image/color"
	"math"
	"testing"

	"gioui.org/layout"
	"gioui.org/widget/material"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

func TestGriffEckenGedreht(t *testing.T) {
	m, h := image.Pt(100, 50), 5
	for _, w := range []float64{30, 90, -45} {
		pts := griffEcken(m, h, w)
		if len(pts) != 4 {
			t.Fatalf("%d Ecken", len(pts))
		}
		var sx, sy float64
		for i, p := range pts {
			sx, sy = sx+p.X, sy+p.Y
			if l := p.Minus(pts[(i+1)%4]).Laenge(); math.Abs(l-2*float64(h)) > 1e-9 {
				t.Errorf("%v°: Seite %d = %v", w, i, l)
			}
		}
		if math.Abs(sx/4-100) > 1e-9 || math.Abs(sy/4-50) > 1e-9 {
			t.Errorf("%v°: Mitte (%v, %v)", w, sx/4, sy/4)
		}
		k := pts[1].Minus(pts[0])
		if got := math.Atan2(k.Y, k.X) * 180 / math.Pi; math.Abs(got-w) > 1e-9 {
			t.Errorf("%v°: erste Kante zeigt %v°", w, got)
		}
	}
}

// Gezeichnet: Am um 45° gedrehten Kasten ist jedes Griffquadrat eine Raute — ein Punkt auf der Achse jenseits der
// Mitte ist Griff, die Ecke des achsparallelen Quadrats nicht (Sichtprobe drehen-324 Foto 02).
func TestGriffQuadrateGedrehtGezeichnet(t *testing.T) {
	bild := image.NewNRGBA(image.Rect(0, 0, 200, 200))
	d, err := document.Neu(bild)
	if err != nil {
		t.Fatal(err)
	}
	k := document.Kasten{Bereich: document.R(document.Pt(50, 50), document.Pt(150, 150)), Strich: document.Strich{Breite: 2,
		Farbe: color.NRGBA{A: 255}}}
	g, _ := document.MitDrehung(k, 45)
	id, err := d.Hinzufuegen(g)
	if err != nil {
		t.Fatal(err)
	}
	e := &editor{s: canvas.NeueSitzung(d), thema: material.NewTheme()}
	e.s.SetzeFenster(image.Pt(248, 248))
	e.s.WaehleEbene(id)
	o, _ := e.s.D.Objekt(id)
	aus := headlessBild(t, image.Pt(248, 248), func(gtx layout.Context) { e.zeichneAuswahl(gtx) })
	weiss := func(x, y float64) bool {
		// Toleranz 2 je Kanal: llvmpipe (CI-Runner ohne GPU) mischt eine Stufe anders als eine GPU (F-1489).
		c := aus.RGBAAt(int(math.Round(x)), int(math.Round(y)))
		nah := func(a, b uint8) bool { return a+2 >= b && b+2 >= a }
		return nah(c.R, farbeText.R) && nah(c.G, farbeText.G) && nah(c.B, farbeText.B) && c.A == 255
	}
	geprueft := 0
	for _, gr := range canvas.Griffe(o) {
		m := e.s.Abb.ZuFenster(e.s.D.ZuAnsicht(gr.Ort))
		if !weiss(m.X, m.Y) {
			t.Errorf("Griff %d: Mitte nicht weiß", gr.Art)
		}
		if weiss(m.X+4, m.Y+4) || weiss(m.X-4, m.Y-4) {
			t.Errorf("Griff %d: Ecke des achsparallelen Quadrats gezeichnet", gr.Art)
		}
		if !weiss(m.X+3.5, m.Y) || !weiss(m.X, m.Y-3.5) {
			t.Errorf("Griff %d: Spitze der Raute fehlt", gr.Art)
		}
		geprueft++
	}
	if geprueft < 4 {
		t.Errorf("nur %d Griffe geprüft", geprueft)
	}
}
