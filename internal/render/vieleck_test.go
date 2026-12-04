// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image/color"
	"math"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0065 Punkt 2: Das Vieleck füllt nach der Windungszahl und zeichnet einen eckigen Strich mit Gehrung bis zum
// Grenzwert 4, darüber abgeschrägt; die Teile des Strichs überlappen nicht.

func vieleckTeileFlaeche(teile [][]document.Punkt) float64 {
	f := 0.0
	for _, t := range teile {
		f += math.Abs(document.VieleckFlaeche(t))
	}
	return f
}

// Ein Quadrat der Seite L mit Strich w deckt genau (L+w)² − (L−w)² = 4Lw: Die Teile überlappen nicht und schließen
// lückenlos, die Ecken sind spitz (Gehrung).
func TestVieleckStrichTeileDeckenGenau(t *testing.T) {
	l, w := 100.0, 10.0
	q := []document.Punkt{document.Pt(0, 0), document.Pt(l, 0), document.Pt(l, l), document.Pt(0, l)}
	for _, pts := range [][]document.Punkt{q, {q[3], q[2], q[1], q[0]}} { // beide Umlaufrichtungen
		sz := ZerlegeVieleck(pts, document.Strich{Breite: w})
		if f := vieleckTeileFlaeche(sz.Teile); math.Abs(f-4*l*w) > 1e-6 {
			t.Errorf("Fläche der Teile %v, Soll %v", f, 4*l*w)
		}
	}
}

// An einer spitzen Ecke (Gehrung länger als 4 halbe Breiten) wird abgeschrägt: Die Fläche ist kleiner als mit Gehrung,
// und kein Teil reicht weiter als 4 halbe Breiten über die Ecke.
func TestVieleckSpitzeEckeAbgeschraegt(t *testing.T) {
	hw := 5.0
	pts := []document.Punkt{document.Pt(0, 0), document.Pt(200, 10), document.Pt(0, 20)} // Ecke bei (200,10) sehr spitz
	sz := ZerlegeVieleck(pts, document.Strich{Breite: 2 * hw})
	for _, teil := range sz.Teile {
		for _, p := range teil {
			if d := p.Minus(document.Pt(200, 10)).Laenge(); p.X > 200 && d > document.VieleckGehrungsGrenze*hw+1e-9 {
				t.Errorf("Punkt %v reicht %v über die spitze Ecke", p, d)
			}
		}
	}
	g := document.NeuesVieleck(pts, document.Strich{Breite: 2 * hw}, color.NRGBA{}).Grenzen()
	if g.Max.X > 200+hw+1e-9 {
		t.Errorf("Grenzen %v reichen über die Abschrägung", g)
	}
}

// Eine Ecke mit mäßigem Winkel bekommt die Gehrung: Die Spitze liegt im Bild gedeckt.
func TestVieleckGehrungGezeichnet(t *testing.T) {
	d := weissesDokument(t, 200, 200)
	v := document.NeuesVieleck([]document.Punkt{document.Pt(40, 40), document.Pt(160, 40), document.Pt(40, 160)},
		document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 10}, color.NRGBA{})
	hinzu(t, d, v)
	b := bild(t, d)
	// Ecke (40,40) mit 90°: Gehrung bis (35,35); Pixel (36,36) gedeckt.
	if c := b.NRGBAAt(36, 36); c.R > 60 {
		t.Errorf("Gehrung an der rechten Ecke fehlt: %v", c)
	}
	if c := b.NRGBAAt(60, 60); c.R != 255 {
		t.Errorf("ohne Füllung ist das Innere gefüllt: %v", c)
	}
	g := v.Grenzen()
	if g.Min.X != 35 || g.Min.Y != 35 {
		t.Errorf("Grenzen %v, Soll ab (35,35)", g)
	}
}

// Die Füllung gilt nach der Windungszahl: Im Stern aus fünf Ecken (Seiten kreuzen sich) ist auch die Mitte gefüllt.
func TestVieleckFuelltNachWindungszahl(t *testing.T) {
	d := weissesDokument(t, 200, 200)
	var pts []document.Punkt
	for i := range 5 {
		w := -math.Pi/2 + float64(i)*4*math.Pi/5
		pts = append(pts, document.Pt(100+80*math.Cos(w), 100+80*math.Sin(w)))
	}
	hinzu(t, d, document.NeuesVieleck(pts, document.Strich{}, color.NRGBA{R: 220, A: 255}))
	b := bild(t, d)
	if c := b.NRGBAAt(100, 100); c.R != 220 || c.G != 0 {
		t.Errorf("Mitte des Sterns %v", c)
	}
	if c := b.NRGBAAt(100, 185); c.G != 255 {
		t.Errorf("außerhalb gefüllt %v", c)
	}
}

// Gemustert hat der Strich Lücken; die Ecken sind gedeckt (halber Strich bzw. Punkt an jeder Ecke).
func TestVieleckGemustertHatLuecken(t *testing.T) {
	for _, art := range []document.Strichart{document.StrichGestrichelt, document.StrichGepunktet} {
		d := weissesDokument(t, 300, 220)
		hinzu(t, d, document.NeuesVieleck([]document.Punkt{document.Pt(20, 20), document.Pt(280, 20), document.Pt(280, 200),
			document.Pt(20, 200)}, document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 4, Art: art}, color.NRGBA{}))
		b := bild(t, d)
		weiss := 0
		for x := 22; x < 278; x++ {
			if b.NRGBAAt(x, 20).R > 200 {
				weiss++
			}
		}
		if weiss < 50 {
			t.Errorf("%s: nur %d helle Pixel auf der oberen Seite: keine Lücken", art.Name(), weiss)
		}
		if c := b.NRGBAAt(20, 20); c.R > 100 {
			t.Errorf("%s: Ecke nicht gedeckt: %v", art.Name(), c)
		}
	}
}

// Halbdurchsichtig deckt der Strich jedes Pixel höchstens einmal, voll und gemustert.
func TestVieleckStrichDecktEinmal(t *testing.T) {
	for _, art := range []document.Strichart{document.StrichVoll, document.StrichGestrichelt, document.StrichGepunktet} {
		d := weissesDokument(t, 300, 220)
		hinzu(t, d, document.NeuesVieleck([]document.Punkt{document.Pt(30, 30), document.Pt(270, 50), document.Pt(150, 120),
			document.Pt(250, 200), document.Pt(40, 190)}, document.Strich{Farbe: halbSchwarz, Breite: 12, Art: art}, color.NRGBA{}))
		b := bild(t, d)
		if g := dunkelstesPixel(b); g < 125 {
			t.Errorf("%s: dunkelstes Pixel %d: doppelt gedeckt", art.Name(), g)
		}
	}
}
