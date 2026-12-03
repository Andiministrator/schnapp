// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image"
	"image/color"
	"math"
	"testing"

	"golang.org/x/image/font"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/raster16"
)

// gedreht90 ist das Bild b um 90° im Uhrzeigersinn um den Punkt (cx, cy) gedreht, Pixel für Pixel (cx und cy ganz):
// Das Pixel (x, y) landet bei (cx + cy − y − 1, cy − cx + x).
func gedreht90(b *image.NRGBA, cx, cy int) *image.NRGBA {
	aus := image.NewNRGBA(b.Rect)
	for i := range aus.Pix {
		aus.Pix[i] = 255
	}
	for y := b.Rect.Min.Y; y < b.Rect.Max.Y; y++ {
		for x := b.Rect.Min.X; x < b.Rect.Max.X; x++ {
			nx, ny := cx+cy-y-1, cy-cx+x
			if image.Pt(nx, ny).In(aus.Rect) {
				aus.SetNRGBA(nx, ny, b.NRGBAAt(x, y))
			}
		}
	}
	return aus
}

// drehAbweichung vergleicht zwei Bilder: größte Abweichung eines Farbwerts und Zahl der Werte über grenze.
func drehAbweichung(a, b *image.NRGBA, grenze int) (schlimmst, ueber int) {
	for i := range a.Pix {
		d := int(a.Pix[i]) - int(b.Pix[i])
		d = max(d, -d)
		schlimmst = max(schlimmst, d)
		if d > grenze {
			ueber++
		}
	}
	return
}

// ADR-0062 Punkt 3: Um 90° gedreht zeichnet der Renderer jede Art genau wie das ungedrehte Bild, Pixel für Pixel um
// 90° gedreht (Mitte auf ganzen Pixeln). Kasten, Ellipse, Stempel, Nummer-Kreis und Rand rechnen dieselbe Fläche, nur
// gedreht; nur Ziffern und Glyphen kommen gedreht aus den Umrissen statt aus der Glyphenmaske und dürfen an Kanten
// leicht abweichen.
func TestDrehung90WieGedrehtesBild(t *testing.T) {
	rot := document.Strich{Farbe: color.NRGBA{R: 210, G: 30, B: 30, A: 255}, Breite: 5}
	gestr := rot
	gestr.Art = document.StrichGestrichelt
	gelb := color.NRGBA{R: 255, G: 230, B: 120, A: 255}
	m := document.Pt(100, 100)
	r := func(b, h float64) document.Rechteck {
		return document.R(m.Minus(document.Pt(b/2, h/2)), m.Plus(document.Pt(b/2, h/2)))
	}
	for _, tc := range []struct {
		name   string
		o      document.Objekt
		grenze int // Abweichung je Farbwert, über der ein Wert zählt
		ueber  int // so viele Werte dürfen darüber liegen
	}{
		{"Kasten", document.Kasten{Bereich: r(120, 60), Strich: rot, Fuellung: gelb}, 2, 0},
		{"Kasten rund gestrichelt", document.Kasten{Bereich: r(120, 60), Strich: gestr, Eckradius: 15}, 2, 0},
		{"Kasten rund", document.Kasten{Bereich: r(120, 60), Strich: rot, Fuellung: gelb, Eckradius: 15}, 2, 0},
		{"Ellipse", document.Kasten{Bereich: r(130, 70), Strich: gestr, Fuellung: gelb, Form: document.FormEllipse}, 2, 0},
		{"Stempel", document.Stempel{Name: "star", Bereich: r(80, 80), Farbe: color.NRGBA{B: 200, A: 255},
			Grund: color.NRGBA{G: 160, A: 255}}, 2, 0},
		{"Nummer", document.Nummer{Mitte: m, Wert: 42, Radius: 30, Farbe: color.NRGBA{R: 200, A: 255},
			Rand: document.Rand{Farbe: color.NRGBA{A: 255}, Breite: 3}}, 20, 0},
	} {
		d := weissesDokument(t, 200, 200)
		hinzu(t, d, tc.o)
		soll := gedreht90(bild(t, d), 100, 100)
		d2 := weissesDokument(t, 200, 200)
		o, _ := document.MitDrehung(tc.o, 90)
		hinzu(t, d2, o)
		schlimmst, ueber := drehAbweichung(bild(t, d2), soll, tc.grenze)
		t.Logf("%s: %d Werte über %d, schlimmster %d", tc.name, ueber, tc.grenze, schlimmst)
		if ueber > tc.ueber {
			t.Errorf("%s: %d Werte über %d (erlaubt %d), schlimmster %d", tc.name, ueber, tc.grenze, tc.ueber, schlimmst)
		}
	}
}

// Text um 90° gedreht: Schild, Rand und Unterstrich wie das gedrehte Bild, die Glyphen aus den Umrissen bis auf
// Kantenpixel ebenso (die Mitte des Schilds wird durch Verschieben des Orts auf ganze Pixel gelegt). Gezeichnet wird
// mit Glyphen: eine leere Glyphenfüllung fiele hier über die ganze Fläche der Buchstaben auf.
func TestTextDrehung90WieGedrehtesBild(t *testing.T) {
	tx := document.Text{Ort: document.Pt(60, 80), Inhalt: "Agh 08", Schriftgrad: 28, Farbe: color.NRGBA{A: 255},
		Hintergrund: color.NRGBA{R: 255, G: 230, B: 120, A: 255}, Unterstrichen: true,
		Rand: document.Rand{Farbe: color.NRGBA{B: 200, A: 255}, Breite: 2}}
	tx.Drehung = 90
	c := document.DrehungVon(tx).Mitte
	tx.Ort = tx.Ort.Plus(document.Pt(math.Round(c.X)-c.X, math.Round(c.Y)-c.Y))
	c = document.DrehungVon(tx).Mitte
	if c.X != math.Round(c.X) || c.Y != math.Round(c.Y) {
		t.Fatalf("Mitte %v nicht ganz", c)
	}
	ohne := tx
	ohne.Drehung = 0
	d := weissesDokument(t, 260, 260)
	hinzu(t, d, ohne)
	ungedreht := bild(t, d)
	soll := gedreht90(ungedreht, int(c.X), int(c.Y))
	d2 := weissesDokument(t, 260, 260)
	hinzu(t, d2, tx)
	ist := bild(t, d2)
	schlimmst, ueber := drehAbweichung(ist, soll, 32)
	dunkel := 0
	for i := 0; i < len(ist.Pix); i += 4 {
		if ist.Pix[i] < 60 && ist.Pix[i+1] < 60 && ist.Pix[i+2] < 60 {
			dunkel++
		}
	}
	t.Logf("%d Werte über 32, schlimmster %d, %d dunkle Pixel", ueber, schlimmst, dunkel)
	if ueber > 5 || dunkel < 300 {
		t.Errorf("Text 90°: %d Werte über 32, schlimmster %d, %d dunkle Pixel (Glyphen)", ueber, schlimmst, dunkel)
	}
}

// glyphUmrisse liefert die Umrisse so, wie die Glyphenmaske sie zeigt: gefüllt ergeben sie dieselben Pixel bis auf
// Kantenglättung (ein Ersatz-Kästchen für fehlende Zeichen eingeschlossen).
func TestGlyphUmrisseWieMaske(t *testing.T) {
	tx := document.Text{Ort: document.Pt(10, 10), Inhalt: "Wo@ß", Schriftgrad: 40, Farbe: color.NRGBA{A: 255}}
	glyphUmrisseWieMaske(t, tx)
	// Testschrift mit Paarunterschneidung (A,V) = −0,12 em: die Umrisse rücken wie die Maske zusammen.
	ladeTestkern(t)
	glyphUmrisseWieMaske(t, document.Text{Ort: document.Pt(10, 10), Inhalt: "AVAV", Schriftgrad: 40,
		Farbe: color.NRGBA{A: 255}, Schrift: "Schnapp Testkern"})
}

func glyphUmrisseWieMaske(t *testing.T, tx document.Text) {
	t.Helper()
	d := weissesDokument(t, 200, 80)
	hinzu(t, d, tx)
	soll := bild(t, d)
	z := zeichner{bild: image.NewNRGBA(soll.Rect), rand: soll.Rect, d: d, faces: map[faceSchluessel]font.Face{},
		auf: &aufwand{}, ras: &raster16.Rasterizer{}}
	defer z.schliessen()
	for i := range z.bild.Pix {
		z.bild.Pix[i] = 255
	}
	sch := tx.Schriftdatei()
	face, err := z.schrift(sch, tx.Schriftgrad)
	if err != nil {
		t.Fatal(err)
	}
	zeile := tx.Zeilen()[0]
	polys := glyphUmrisse(face, sch, zeile.Text, zeile.X, zeile.Grundlinie, tx.Schriftgrad)
	z.gerichtet, z.ohneZaehlen = true, true
	z.fuelle(polys, nil, tx.Farbe)
	schlimmst, ueber := drehAbweichung(z.bild, soll, 40)
	if ueber > 20 {
		t.Errorf("Umrisse gegen Maske: %d Werte über 40, schlimmster %d", ueber, schlimmst)
	}
	t.Logf("schlimmste Abweichung %d", schlimmst)
}

// Kosten (ADR-0062 Punkt 3): Ein gedrehter Text kostet im Trockenlauf dieselben Glyphen wie ungedreht; ein gedrehter
// Kasten zählt seine Füllung über die Hülle.
func TestDrehungKosten(t *testing.T) {
	tx := document.Text{Ort: document.Pt(40, 40), Inhalt: "eins\nzwei\ndrei", Schriftgrad: 20, Farbe: color.NRGBA{A: 255}}
	d := weissesDokument(t, 300, 300)
	hinzu(t, d, tx)
	a := trockenlauf(d, false)
	tx.Drehung = 30
	d2 := weissesDokument(t, 300, 300)
	hinzu(t, d2, tx)
	b := trockenlauf(d2, false)
	if a.glyph != b.glyph || a.glyph == 0 {
		t.Errorf("Glyphkosten %v gedreht, %v ungedreht", b.glyph, a.glyph)
	}
	k := document.Kasten{Bereich: document.R(document.Pt(50, 50), document.Pt(250, 100)), Fuellung: color.NRGBA{A: 255}}
	d3 := weissesDokument(t, 300, 300)
	hinzu(t, d3, k)
	k.Drehung = 45
	d4 := weissesDokument(t, 300, 300)
	hinzu(t, d4, k)
	if f3, f4 := trockenlauf(d3, false).flaeche, trockenlauf(d4, false).flaeche; f4 <= f3 {
		t.Errorf("Füllkosten gedreht %v nicht über ungedreht %v (Hülle)", f4, f3)
	}
	if err := Pruefe(d4); err != nil {
		t.Error(err)
	}
}

// Ganz außerhalb der Ansicht: Eine gedrehte Zeile, deren gedrehte Hülle den Zuschnitt nicht berührt, kostet nichts.
func TestDrehungZeileVerborgenKostetNichts(t *testing.T) {
	tx := document.Text{Ort: document.Pt(40, 40), Inhalt: "eins", Schriftgrad: 20, Farbe: color.NRGBA{A: 255}, Drehung: 90}
	d := weissesDokument(t, 300, 300)
	hinzu(t, d, tx)
	if err := d.SetzeZuschnitt(image.Rect(200, 200, 300, 300)); err != nil {
		t.Fatal(err)
	}
	if g := trockenlauf(d, false).glyph; g != 0 {
		t.Errorf("verborgene gedrehte Zeile kostet %v", g)
	}
}

// Von zwei gedrehten Zeilen reicht nur die erste in den Zuschnitt: nur sie kostet Glyphen (die Zeilen entscheiden je
// für sich über ihre gedrehte Hülle, nicht das ganze Objekt).
func TestDrehungNurSichtbareZeileKostet(t *testing.T) {
	tx := document.Text{Ort: document.Pt(100, 100), Inhalt: "eeee\neeee", Schriftgrad: 20, Farbe: color.NRGBA{A: 255},
		Drehung: 90}
	d := weissesDokument(t, 300, 300)
	hinzu(t, d, tx)
	alle := trockenlauf(d, false).glyph
	z := tx.Zeilen()[0]
	m := document.DrehungVon(tx).Gedreht(document.Pt(z.X+z.Vorschub/2, z.Grundlinie-0.4*tx.Schriftgrad))
	if err := d.SetzeZuschnitt(image.Rect(int(m.X)-2, int(m.Y)-2, int(m.X)+2, int(m.Y)+2)); err != nil {
		t.Fatal(err)
	}
	if g := trockenlauf(d, false).glyph; g <= 0 || g >= alle {
		t.Errorf("eine sichtbare Zeile kostet %v, beide %v", g, alle)
	}
}

// Gedrehte Objekte über einer Naht: je Bereich gezeichnet und beschnitten wie ungedrehte. Ein um 90° gedrehter Kasten,
// der über einen Spaltenstreifen reicht, zeigt links und rechts der Naht dieselben Pixel wie der ungedrehte hochkant
// gelegte Kasten über derselben Naht.
func TestDrehungUeberNaht(t *testing.T) {
	rot := document.Strich{Farbe: color.NRGBA{R: 210, A: 255}, Breite: 4}
	gelb := color.NRGBA{R: 255, G: 230, B: 120, A: 255}
	gedreht := document.Kasten{Bereich: document.R(document.Pt(50, 120), document.Pt(250, 180)), Strich: rot,
		Fuellung: gelb, Drehung: 90} // Mitte (150, 150): hochkant 120..180 × 50..250
	hochkant := document.Kasten{Bereich: document.R(document.Pt(120, 50), document.Pt(180, 250)), Strich: rot,
		Fuellung: gelb}
	ellGedreht := document.Kasten{Bereich: document.R(document.Pt(50, 120), document.Pt(250, 180)),
		Strich: document.Strich{Farbe: rot.Farbe, Breite: 4, Art: document.StrichGestrichelt}, Form: document.FormEllipse,
		Drehung: 90}
	ellHochkant := ellGedreht
	ellHochkant.Bereich, ellHochkant.Drehung = hochkant.Bereich, 0
	rundGedreht := gedreht
	rundGedreht.Eckradius = 20
	rundHochkant := hochkant
	rundHochkant.Eckradius = 20
	pruefeNaht(t, gedreht, hochkant)
	pruefeNaht(t, ellGedreht, ellHochkant)
	pruefeNaht(t, rundGedreht, rundHochkant)
}

func pruefeNaht(t *testing.T, gedreht, hochkant document.Objekt) {
	t.Helper()
	var bilder [2]*image.NRGBA
	for i, o := range []document.Objekt{gedreht, hochkant} {
		d := weissesDokument(t, 300, 300)
		hinzu(t, d, o)
		if err := d.SetzeAnsicht(image.Rect(0, 0, 300, 300), []document.Streifen{{Zeilen: true, Von: 140, Bis: 170},
			{Von: 130, Bis: 150}}); err != nil {
			t.Fatal(err)
		}
		bilder[i] = bild(t, d)
	}
	if schlimmst, ueber := drehAbweichung(bilder[0], bilder[1], 2); ueber > 0 {
		t.Errorf("über der Naht: %d Werte verschieden, schlimmster %d", ueber, schlimmst)
	}
}

// Sprechblasen um 90° gedreht wie das gedrehte Bild: runde Blase mit naher Spitze (nur der Körper, kein Dreieck),
// Gedankenblase ohne Füllung (Kreise als Ringe), eckige Blase. Die Spitze des gedrehten Texts ist die mitgedrehte des
// ungedrehten (die Spitze dreht nur beim Drehen in der Oberfläche mit, hier von Hand).
func TestBlasenDrehung90WieGedrehtesBild(t *testing.T) {
	schwarz := color.NRGBA{A: 255}
	gelb := color.NRGBA{R: 255, G: 230, B: 120, A: 255}
	for _, tc := range []struct {
		name   string
		tx     document.Text
		spitze document.Punkt // relativ zum Ort
	}{
		{"rund ohne Dreieck", document.Text{Inhalt: "Ok", Schriftgrad: 24, Farbe: schwarz, Hintergrund: gelb,
			Blasenform: document.BlaseEllipse}, document.Pt(30, 26)},
		{"Gedankenblase", document.Text{Inhalt: "Hm", Schriftgrad: 24, Farbe: schwarz, Blasenform: document.BlaseWolke},
			document.Pt(140, 120)},
		{"eckig", document.Text{Inhalt: "Ja", Schriftgrad: 24, Farbe: schwarz, Hintergrund: gelb}, document.Pt(150, 110)},
	} {
		tx := tc.tx
		tx.Ort = document.Pt(60, 60)
		sp := tx.Ort.Plus(tc.spitze)
		tx.Spitze = &sp
		tx.Drehung = 90
		c := document.DrehungVon(tx).Mitte
		v := document.Pt(math.Round(c.X)-c.X, math.Round(c.Y)-c.Y)
		tx.Ort, sp = tx.Ort.Plus(v), sp.Plus(v)
		tx.Spitze = &sp
		c = document.DrehungVon(tx).Mitte
		ohne := tx
		ohne.Drehung = 0
		d := weissesDokument(t, 300, 300)
		hinzu(t, d, ohne)
		soll := gedreht90(bild(t, d), int(c.X), int(c.Y))
		gsp := document.NeueDrehung(90, c).Gedreht(sp)
		tx.Spitze = &gsp
		d2 := weissesDokument(t, 300, 300)
		hinzu(t, d2, tx)
		schlimmst, ueber := drehAbweichung(bild(t, d2), soll, 32)
		t.Logf("%s: %d Werte über 32, schlimmster %d", tc.name, ueber, schlimmst)
		if ueber > 5 {
			t.Errorf("%s: %d Werte über 32, schlimmster %d", tc.name, ueber, schlimmst)
		}
	}
}

// Eine Zeile, die nur gedreht in den Zuschnitt reicht, kostet Glyphen (die Hülle der gedrehten Zeile entscheidet).
func TestDrehungZeileNurGedrehtSichtbar(t *testing.T) {
	tx := document.Text{Ort: document.Pt(20, 140), Inhalt: "eeeeeeeeeeeeeeee", Schriftgrad: 20, Farbe: color.NRGBA{A: 255},
		Drehung: 90}
	c := document.DrehungVon(tx).Mitte
	d := weissesDokument(t, 300, 300)
	hinzu(t, d, tx)
	if err := d.SetzeZuschnitt(image.Rect(int(c.X)-3, int(c.Y)-80, int(c.X)+3, int(c.Y)-60)); err != nil {
		t.Fatal(err)
	}
	if g := trockenlauf(d, false).glyph; g == 0 {
		t.Error("gedreht sichtbare Zeile kostet nichts")
	}
}
