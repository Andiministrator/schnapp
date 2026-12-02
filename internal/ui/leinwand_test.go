// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0059 Punkt 3: „Add margin“ und „Canvas: …“ stehen im Menü Bild; die Farbe ist ohne Rand grau. Ein durchsichtiger
// Rand bekommt Schachbretter (Punkt 4), ein deckender keine; „Speichern unter“ nennt einen Rand allein nicht als
// verborgen.
func TestMenueLeinwand(t *testing.T) {
	e := testEditor(t)
	eintrag := func(a aktion) (text string, an, gefunden bool) {
		for _, en := range e.menueEintraegeVon(menueBild) {
			if en.akt == a {
				return en.text, en.an, true
			}
		}
		return "", false, false
	}
	if _, an, ok := eintrag(aktRandErweitern); !ok || !an {
		t.Fatalf("„Add margin“ fehlt oder grau")
	}
	if text, an, ok := eintrag(aktLeinwand); !ok || an || text != "Canvas: transparent" {
		t.Fatalf("„Canvas“ ohne Rand: %q an %v gefunden %v", text, an, ok)
	}
	e.fuehreAus(layout.Context{}, aktLeinwand, true)
	if e.s.Geaendert() {
		t.Fatal("ohne Rand gewechselt")
	}
	e.fuehreAus(layout.Context{}, aktRandErweitern, true)
	if !e.s.D.HatRand() || !e.s.Geaendert() {
		t.Fatalf("Rand nicht angelegt: %v", e.s.D.Zuschnitt())
	}
	if len(e.randBretter) != 4 {
		t.Errorf("durchsichtiger Rand: %d Bretter", len(e.randBretter))
	}
	if zeigtNichtAlles(e.s.D) {
		t.Error("Rand allein gilt als verborgen")
	}
	e.fuehreAus(layout.Context{}, aktLeinwand, true)
	if e.s.D.Leinwand() != canvas.Leinwandfarben[1] || e.meldung.Text != "Canvas: white" {
		t.Errorf("Farbe %v, Meldung %q", e.s.D.Leinwand(), e.meldung.Text)
	}
	e.bildPruefen()
	if len(e.randBretter) != 0 {
		t.Errorf("deckender Rand: %d Bretter", len(e.randBretter))
	}
	if text, an, _ := eintrag(aktLeinwand); !an || text != "Canvas: white" {
		t.Errorf("Eintrag nach dem Wechsel: %q an %v", text, an)
	}
	if err := e.s.D.SetzeZuschnitt(image.Rect(5, 0, 50, 40)); err != nil {
		t.Fatal(err)
	}
	if !zeigtNichtAlles(e.s.D) {
		t.Error("weggeschnittene Seite nicht als verborgen erkannt")
	}
}

// randBretter liegen im Raster der Ansicht: ein Feld bei (0,0) hell, Bereiche mit negativem Anfang abgerundet.
func TestRandBretterRaster(t *testing.T) {
	bs := randBretter([]image.Rectangle{image.Rect(-12, 3, 5, 20), image.Rect(16, 0, 24, 8)}, image.Rect(-12, 0, 30, 30))
	if len(bs) != 2 {
		t.Fatal(len(bs))
	}
	// erstes: um ein Pixel gewachsen, links an der Fläche begrenzt → (-12,2)-(6,21)
	if bs[0].r != image.Rect(-12, 2, 6, 21) || bs[0].ursprung.X != -16 || bs[0].ursprung.Y != 0 ||
		bs[0].bild.Size() != image.Pt(3, 3) {
		t.Errorf("erstes Brett: %v %v %v", bs[0].r, bs[0].ursprung, bs[0].bild.Size())
	}
	// zweites: (15,0)-(25,9), Felder 1 bis 4 waagrecht, 0 bis 2 senkrecht
	if bs[1].r != image.Rect(15, 0, 25, 9) || bs[1].ursprung.X != 8 || bs[1].bild.Size() != image.Pt(3, 2) {
		t.Errorf("zweites Brett: %v %v %v", bs[1].r, bs[1].ursprung, bs[1].bild.Size())
	}
}

// ADR-0059 Punkt 4: Die Leinwand zeigt einen durchsichtigen Rand als Schachbrett, einen weißen weiß, das Bild daneben
// unverändert (Zeichnen über Gio headless).
func TestEditorZeichnetRand(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(400, 300))
	e := l.e
	b := image.NewNRGBA(image.Rect(0, 0, 40, 30))
	for i := range b.Pix {
		b.Pix[i] = 0xff
		if i%4 == 1 || i%4 == 2 {
			b.Pix[i] = 0 // rot
		}
	}
	d, err := document.Neu(b)
	if err != nil {
		t.Fatal(err)
	}
	e.s = canvas.NeueSitzung(d)
	e.s.SetzeFenster(image.Pt(200, 150))
	e.fuehreAus(layout.Context{}, aktRandErweitern, true) // 8 px ringsum: Ansicht 56×46
	e.bildPruefen()
	punkt := func(x, y float64) image.Point {
		p := e.s.Abb.ZuFenster(document.Pt(x, y))
		return image.Pt(int(p.X), int(p.Y))
	}
	zeichne := func() *image.RGBA {
		return headlessBild(t, image.Pt(200, 150), func(gtx layout.Context) { e.leinwand(gtx) })
	}
	bild := zeichne()
	rand, innen := punkt(2, 2), punkt(28, 23)
	gleich := func(p color.RGBA, c color.NRGBA) bool { return p.R == c.R && p.G == c.G && p.B == c.B && p.A == c.A }
	if p := bild.RGBAAt(rand.X, rand.Y); !gleich(p, schachHell) && !gleich(p, schachDunkel) {
		t.Errorf("durchsichtiger Rand: %v, Soll Schachbrett", p)
	}
	if p := bild.RGBAAt(innen.X, innen.Y); p.R != 255 || p.G != 0 {
		t.Errorf("Bild: %v", p)
	}
	e.fuehreAus(layout.Context{}, aktLeinwand, true)
	e.bildPruefen()
	bild = zeichne()
	if p := bild.RGBAAt(rand.X, rand.Y); p.R != 255 || p.G != 255 || p.B != 255 {
		t.Errorf("weißer Rand: %v", p)
	}
	// Eine Ellipse ganz im Rand wird gezeichnet (Sichtbarkeit an der Leinwand, nicht am Original). Sie hält mehr als
	// den Saum von 1 px (EllipseSichtbar) Abstand zum Original, sonst gälte sie auch am Original gemessen als sichtbar.
	if _, err := e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(-8, 2), document.Pt(-3, 20)),
		Fuellung: color.NRGBA{B: 255, A: 255}, Form: document.FormEllipse}); err != nil {
		t.Fatal(err)
	}
	bild = zeichne()
	if q := punkt(2.5, 19); bild.RGBAAt(q.X, q.Y).B != 255 || bild.RGBAAt(q.X, q.Y).R != 0 {
		t.Errorf("Ellipse im Rand: %v", bild.RGBAAt(q.X, q.Y))
	}
	// Ein Spotlight dunkelt auch den Rand ab (ADR-0059 Punkt 5).
	if _, err := e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(10, 10), document.Pt(20, 20)),
		Aussen: true, Fuellung: color.NRGBA{A: 128}}); err != nil {
		t.Fatal(err)
	}
	bild = zeichne()
	if p := bild.RGBAAt(rand.X, rand.Y); p.R < 100 || p.R > 160 {
		t.Errorf("Spotlight im Rand: %v, Soll rund halbes Grau", p)
	}
}

// Prüfung 0d0ac9e V-2/V-5 (F-1226, F-1229): Das Menü „Gestauchtes zurückholen“ zeigt „zu groß“ sofort, und ein
// Zuschnitt ganz im Rand meldet sich in der Fußzeile.
func TestLeinwandMeldungenErscheinen(t *testing.T) {
	e := testEditor(t)
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, document.MaxSeite, 16)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeAnsicht(image.Rect(-2000, 0, document.MaxSeite+2000, 16),
		[]document.Streifen{{Von: 1000, Bis: 11000}}); err != nil {
		t.Fatal(err)
	}
	e.s = canvas.NeueSitzung(d)
	e.s.SetzeFenster(image.Pt(800, 600))
	e.fuehreAus(layout.Context{}, aktZurueckholen, true)
	if e.meldung.Text != "The image would become too large; remove some margin first." {
		t.Errorf("Zurückholen: Meldung %q", e.meldung.Text)
	}
	f := testEditor(t)
	f.s.SetzeFenster(image.Pt(400, 300))
	for range 3 {
		f.fuehreAus(layout.Context{}, aktRandErweitern, true) // 40×30: dreimal Rand 8, zusammen 24
	}
	f.s.SetzeWerkzeug(canvas.WerkzeugZuschneiden)
	// Zoom höchstens 1: Der Rahmen hält mehr als Toleranz (6 px) Abstand zu den Griffen am Rand.
	a, b := f.s.Abb.ZuFenster(document.Pt(8, 30)), f.s.Abb.ZuFenster(document.Pt(18, 50))
	f.s.Druecken(a, canvas.TastePrimaer)
	f.s.Ziehen(b)
	f.s.Loslassen(b)
	f.s.Enter(false) // ADR-0023 Nachtrag 23
	f.meldeAnsicht()
	if f.meldung.Text != "The crop must include part of the image." {
		t.Errorf("Zuschnitt im Rand: Meldung %q, Zuschnitt %v", f.meldung.Text, f.s.D.Zuschnitt())
	}
}
