// SPDX-License-Identifier: GPL-3.0-or-later

package ui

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

// ADR-0062 Nachtrag 6: Bei mehreren gewählten zeichnet der Editor den gemeinsamen Rahmen mit dem Drehgriff darüber;
// bei einem einzelnen Objekt keinen gemeinsamen Rahmen.
func TestRahmenMehrererGezeichnet(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 200, 200)))
	if err != nil {
		t.Fatal(err)
	}
	a, _ := d.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(40, 80), document.Pt(80, 110)),
		Fuellung: color.NRGBA{R: 200, A: 255}})
	b, _ := d.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(110, 120), document.Pt(150, 160)),
		Fuellung: color.NRGBA{B: 200, A: 255}})
	e := &editor{s: canvas.NeueSitzung(d), thema: material.NewTheme()}
	e.s.SetzeFenster(image.Pt(248, 248))
	e.s.WaehleEbene(a)
	if _, ok := e.s.RahmenMehrerer(); ok {
		t.Error("gemeinsamer Rahmen bei einem einzelnen Objekt")
	}
	e.s.WaehleAlle()
	if e.s.AnzahlGewaehlt() != 2 {
		t.Fatal("nicht beide gewählt")
	}
	_ = b
	bild := headlessBild(t, image.Pt(248, 248), func(gtx layout.Context) { e.zeichneAuswahl(gtx) })
	nahe := func(p document.Punkt, passt func(c color.RGBA) bool) bool {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if passt(bild.RGBAAt(int(math.Round(p.X))+dx, int(math.Round(p.Y))+dy)) {
					return true
				}
			}
		}
		return false
	}
	g, _, ok := e.s.Drehgriff()
	if !ok {
		t.Fatal("kein Drehgriff bei mehreren")
	}
	if !nahe(g, func(c color.RGBA) bool { return c.R == farbeText.R && c.G == farbeText.G && c.A == 255 }) {
		t.Errorf("kein Drehgriff gezeichnet bei %v", g)
	}
	fe := func(p document.Punkt) document.Punkt { return e.s.Abb.ZuFenster(e.s.D.ZuAnsicht(p)) }
	// Die linke untere Ecke des gemeinsamen Rahmens (4 px außen) liegt neben keinem der beiden Kästen.
	ecke := fe(document.Pt(40, 160)).Plus(document.Pt(-4, 4))
	if !nahe(ecke, func(c color.RGBA) bool { return c.A > 100 && c.G > c.R+30 }) {
		t.Errorf("kein gemeinsamer Rahmen an der Ecke %v", ecke)
	}
}
