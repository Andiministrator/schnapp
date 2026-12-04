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
// wird je Objekt (F-1390: ein Vergleich über alle zusammen ließ einen Fehler an einem kleinen Objekt im Rauschen der
// großen verschwinden) das Zeichnen ohne Fenster bei Zoom 100 % mit render.Bild bei 0°, 30°, 90° und −135°;
// Kantenpixel weichen durch die Glättung ab, ein ungedrehtes oder versetztes Objekt nicht. Bei 0° zeichnet der Editor
// die Ziffern der Nummer weiter über Gio (eigene Glättung und Lage); sie zählen dort nicht mit.
func TestEditorZeichnetGedrehtWieRenderer(t *testing.T) {
	i18n.Setze(nil)
	faelle := vergleichsFaelle()
	for _, w := range []float64{0, 30, 90, -135} {
		for _, f := range faelle {
			t.Run(fmt.Sprintf("%s/%v", f.name, w), func(t *testing.T) {
				o := f.o
				if w != 0 {
					g, ok := document.DreheUm(o, w)
					if !ok {
						t.Fatal("dreht nicht")
					}
					o = g
				}
				ohneZiffern := image.Rectangle{}
				if n, ok := o.(document.Nummer); ok && w == 0 {
					r := int(n.Radius * 0.75) // nur die Ziffern, der Kreis zählt mit
					c := image.Pt(int(n.Mitte.X), int(n.Mitte.Y))
					ohneZiffern = image.Rect(c.X-r, c.Y-r, c.X+r, c.Y+r)
				}
				gef, grob := vergleicheMitRenderer(t, o, nil, ohneZiffern)
				t.Logf("%d gefärbt, %d grob verschieden", gef, grob)
				if gef < 200 {
					t.Errorf("nur %d gefärbte Pixel: das Objekt liegt nicht im Bild", gef)
				}
				if grob > max(4, gef/500) {
					t.Errorf("%d gefärbte Pixel, %d grob verschieden (Soll höchstens 0,2 %%, mindestens 4)", gef, grob)
				}
			})
		}
	}
}

// Gedreht über zwei Nähten (Stauchen): Editor gegen Renderer je Objekt, über dem Grundrauschen der Nähte allein.
func TestEditorZeichnetGedrehtWieRendererNaht(t *testing.T) {
	i18n.Setze(nil)
	naehte := []document.Streifen{{Zeilen: false, Von: 150, Bis: 200}, {Zeilen: true, Von: 140, Bis: 170}}
	_, basis := vergleicheMitRenderer(t, nil, naehte, image.Rectangle{})
	for _, f := range vergleichsFaelle() {
		t.Run(f.name, func(t *testing.T) {
			g, ok := document.DreheUm(f.o, 30)
			if !ok {
				t.Fatal("dreht nicht")
			}
			gef, grob := vergleicheMitRenderer(t, g, naehte, image.Rectangle{})
			t.Logf("%d gefärbt, %d grob über dem Grund %d", gef, grob-basis, basis)
			if grob-basis > max(20, gef/100) {
				t.Errorf("%d gefärbte Pixel, %d grob verschieden über dem Grund", gef, grob-basis)
			}
		})
	}
}

// vergleichsFall ist ein Objekt für den Vergleich Editor gegen Renderer, ungedreht im Bild 340×320.
type vergleichsFall struct {
	name string
	o    document.Objekt
}

// vergleichsFaelle sind je Art und Besonderheit ein Objekt (Kritik F-1390): Blasenformen mit und ohne Füllung,
// Ränder, Textfeld mit Umbruch, Unter- und Durchstrich, Ellipse und runder Kasten gemustert, flache Kästen, Deckkraft,
// Schatten, Stempel mit und ohne Plakette, Nummer mit Rand.
func vergleichsFaelle() []vergleichsFall {
	st := document.Strich{Farbe: color.NRGBA{R: 200, B: 40, A: 255}, Breite: 6}
	sp := document.Pt(60, 250)
	schwarz := color.NRGBA{A: 255}
	gelb := color.NRGBA{R: 250, G: 210, B: 60, A: 255}
	rand := document.Rand{Farbe: color.NRGBA{B: 220, G: 60, A: 255}, Breite: 5}
	blase := func(f document.Blasenform, hg color.NRGBA) document.Text {
		s := sp
		return document.Text{Ort: document.Pt(130, 120), Inhalt: "Blase hier", Schriftgrad: 24, Farbe: schwarz,
			Hintergrund: hg, Spitze: &s, Blasenform: f}
	}
	mitRand := func(t document.Text) document.Text { t.Rand = rand; return t }
	kasten := document.Kasten{Bereich: document.R(document.Pt(80, 100), document.Pt(260, 200)), Strich: st, Fuellung: gelb}
	halb, schatten := kasten, kasten
	halb.Transparenz = 50
	schatten.Schatten = document.StandardSchatten(1)
	schatten.Schatten.An = true
	return []vergleichsFall{
		{"kasten", kasten},
		{"kasten-gestrichelt", document.Kasten{Bereich: document.R(document.Pt(80, 100), document.Pt(260, 200)),
			Strich: document.Strich{Farbe: color.NRGBA{B: 200, A: 255}, Breite: 4, Art: document.StrichGestrichelt}}},
		{"rund-voll", document.Kasten{Bereich: document.R(document.Pt(80, 100), document.Pt(260, 200)), Eckradius: 30,
			Strich: st, Fuellung: gelb}},
		{"rund-gepunktet", document.Kasten{Bereich: document.R(document.Pt(80, 100), document.Pt(260, 200)), Eckradius: 20,
			Strich: document.Strich{Farbe: schwarz, Breite: 6, Art: document.StrichGepunktet}, Fuellung: gelb}},
		{"ellipse", document.Kasten{Bereich: document.R(document.Pt(80, 100), document.Pt(260, 200)), Form: document.FormEllipse,
			Strich: st, Fuellung: gelb}},
		{"ellipse-gestrichelt", document.Kasten{Bereich: document.R(document.Pt(80, 100), document.Pt(260, 200)),
			Form: document.FormEllipse, Strich: document.Strich{Farbe: schwarz, Breite: 6, Art: document.StrichGestrichelt}}},
		{"kasten-flach", document.Kasten{Bereich: document.R(document.Pt(80, 150), document.Pt(260, 150)), Strich: st}},
		{"ellipse-flach", document.Kasten{Bereich: document.R(document.Pt(80, 150), document.Pt(260, 150)), Strich: st,
			Form: document.FormEllipse}},
		{"kasten-halb", halb},
		{"kasten-schatten", schatten},
		{"text-rand", mitRand(document.Text{Ort: document.Pt(100, 140), Inhalt: "Hallo Welt", Schriftgrad: 28,
			Farbe: color.NRGBA{R: 20, G: 20, B: 20, A: 255}, Hintergrund: gelb})},
		{"text-rand-ohne-grund", mitRand(document.Text{Ort: document.Pt(100, 120), Inhalt: "Rand", Schriftgrad: 40,
			Farbe: schwarz})},
		{"text-unterstrichen", document.Text{Ort: document.Pt(100, 100), Inhalt: "Eins zwei\ndrei", Schriftgrad: 26,
			Farbe: schwarz, Unterstrichen: true, Durchgestrichen: true, Ausrichtung: document.AusrichtungMitte}},
		{"text-feld", document.Text{Ort: document.Pt(100, 80), Inhalt: "Ein langer Text mit Umbruch darin", Schriftgrad: 22,
			Farbe: schwarz, Hintergrund: gelb, BreiteGrenze: 130, Ausrichtung: document.AusrichtungRechts}},
		{"blase", blase(document.BlaseEckig, gelb)},
		{"blase-ohne-fuellung", blase(document.BlaseEckig, color.NRGBA{})},
		{"blase-rund", blase(document.BlaseAbgerundet, gelb)},
		{"blase-pille", blase(document.BlasePille, gelb)},
		{"blase-ellipse", blase(document.BlaseEllipse, gelb)},
		{"wolke", blase(document.BlaseWolke, gelb)},
		{"wolke-ohne-fuellung", blase(document.BlaseWolke, color.NRGBA{})},
		{"blase-rand", mitRand(blase(document.BlaseEckig, gelb))},
		{"blase-ellipse-rand", mitRand(blase(document.BlaseEllipse, gelb))},
		{"nummer", document.Nummer{Mitte: document.Pt(160, 160), Radius: 40, Wert: 47, Farbe: color.NRGBA{R: 220, A: 255}}},
		{"nummer-rand", document.Nummer{Mitte: document.Pt(160, 160), Radius: 40, Wert: 8, Farbe: color.NRGBA{R: 220, A: 255},
			Rand: rand}},
		{"stempel-plakette", document.Stempel{Name: "check", Bereich: document.R(document.Pt(100, 100), document.Pt(220, 220)),
			Farbe: color.NRGBA{R: 255, G: 255, B: 255, A: 255}, Grund: color.NRGBA{G: 150, B: 60, A: 255}}},
		{"stempel-ohne-plakette", document.Stempel{Name: "warning", Bereich: document.R(document.Pt(100, 100),
			document.Pt(220, 220)), Farbe: schwarz}},
	}
}

// vergleicheMitRenderer zeichnet o (nil: keins) auf weißem Grund 340×320, mit den Nähten naehte, einmal im Editor ohne
// Fenster und einmal mit render.Bild; gefaerbt zählt die Pixel, die der Renderer färbt, grob die, in denen ein Kanal um
// mehr als 100 abweicht. Pixel in aus zählen nicht.
func vergleicheMitRenderer(t *testing.T, o document.Objekt, naehte []document.Streifen, aus image.Rectangle) (gefaerbt, grob int) {
	t.Helper()
	bild := image.NewNRGBA(image.Rect(0, 0, 340, 320))
	draw.Draw(bild, bild.Bounds(), image.NewUniform(color.NRGBA{255, 255, 255, 255}), image.Point{}, draw.Src)
	d, err := document.Neu(bild)
	if err != nil {
		t.Fatal(err)
	}
	if o != nil {
		if _, err := d.Hinzufuegen(o); err != nil {
			t.Fatal(err)
		}
	}
	if naehte != nil {
		if err := d.SetzeStreifen(naehte); err != nil {
			t.Fatal(err)
		}
	}
	e := &editor{s: canvas.NeueSitzung(d), thema: material.NewTheme()}
	soll, err := render.Bild(d)
	if err != nil {
		t.Fatal(err)
	}
	b := soll.Bounds()
	ist := headlessBild(t, b.Size(), func(gtx layout.Context) {
		paint.NewImageOp(e.s.Leinwandbild()).Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		e.zeichneObjekte(gtx)
	})
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			if image.Pt(x, y).In(aus) || soll.NRGBAAt(x, y).A < 255 { // durchsichtig (Spalt einer Naht): der Editor zeigt dort sein Schachbrett nicht
				continue
			}
			a, s := ist.RGBAAt(x, y), soll.NRGBAAt(x, y)
			if s.R < 200 || s.G < 200 || s.B < 200 {
				gefaerbt++
			}
			if absInt(int(a.R)-int(s.R)) > 100 || absInt(int(a.G)-int(s.G)) > 100 || absInt(int(a.B)-int(s.B)) > 100 {
				grob++
				if grob <= 4 {
					t.Logf("grob bei %d,%d: Editor %v, Renderer %v", x, y, a, s)
				}
			}
		}
	}
	return gefaerbt, grob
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
