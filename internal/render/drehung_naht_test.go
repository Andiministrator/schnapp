// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/fonts"
	"github.com/Andiministrator/schnapp/internal/fonts/fonttest"
	"github.com/Andiministrator/schnapp/internal/raster16"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
)

// Gedrehter Text über vielen Nähten (F-1375, Kritik #324 B-1): Vorher füllte der Renderer die ganze Zeile je Bereich
// ihrer gedrehten Hülle (bei 45° fast das ganze Bild); über 2401 Bereichen dauerte ein Text im Budget 23 s statt 0,6 s.
// Jetzt füllt er jede Glyphe nur in den Bereichen, die ihre gedrehte Hülle berührt, und der Trockenlauf zählt jeden
// weiteren Bereich je Glyphe.

// nahtGitter legt ein Dokument seite×seite mit Streifen der Breite luecke alle periode Pixel in beiden Achsen an.
func nahtGitter(t *testing.T, seite, periode, luecke int, objekte ...document.Objekt) *document.Dokument {
	t.Helper()
	d := weissesDokument(t, seite, seite)
	for _, o := range objekte {
		hinzu(t, d, o)
	}
	var st []document.Streifen
	for a := periode; a+luecke < seite-periode; a += periode {
		st = append(st, document.Streifen{Zeilen: true, Von: a, Bis: a + luecke}, document.Streifen{Von: a, Bis: a + luecke})
	}
	if err := d.SetzeAnsicht(image.Rect(0, 0, seite, seite), st); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestGedrehterTextFuelltNurBeruehrteBereiche(t *testing.T) {
	const zeilen, je = 5, 120
	inhalt := strings.TrimSuffix(strings.Repeat(strings.Repeat("@", je)+"\n", zeilen), "\n")
	tx := document.Text{Ort: document.Pt(150, 560), Inhalt: inhalt, Schriftgrad: 8, Farbe: color.NRGBA{A: 255},
		Drehung: 45}
	d := nahtGitter(t, 1200, 60, 10, tx)
	a := zaehle(t, d) // Zählnahtstelle glyphen: je Glyphe und Bereich
	n := zeilen * je
	if a.glyphen == 0 {
		t.Fatal("keine Glyphe gefüllt")
	}
	// Eine Glyphe im Grad 8 ist kleiner als ein Bereich (50 px): höchstens vier Bereiche je Glyphe.
	if a.glyphen > 4*n {
		t.Errorf("%d Füllungen für %d Glyphen: mehr als vier Bereiche je Glyphe (ganze Zeile je Bereich?)", a.glyphen, n)
	}
	// Der Trockenlauf zählt die weiteren Bereiche: gedreht mehr als ungedreht derselbe Text.
	tx0 := tx
	tx0.Drehung = 0
	d0 := nahtGitter(t, 1200, 60, 10, tx0)
	g, g0 := trockenlauf(d, false), trockenlauf(d0, false)
	if !(g.glyph > glyphKosten(n, 8)) {
		t.Errorf("Glyphkosten gedreht %.3g zählen keine weiteren Bereiche (Grundkosten %.3g)", g.glyph, glyphKosten(n, 8))
	}
	if !(g.kanten > g0.kanten) {
		t.Errorf("Aufrufe gedreht %.3g nicht über ungedreht %.3g", g.kanten, g0.kanten)
	}
}

// Die Zählung der Bereiche gilt für jede Glyphe der Zeile, nicht nur für die erste.
func TestGlyphBereichKostenJeGlyphe(t *testing.T) {
	tx := document.Text{Ort: document.Pt(150, 560), Inhalt: "@", Schriftgrad: 8, Farbe: color.NRGBA{A: 255}, Drehung: 45}
	lang := tx
	lang.Inhalt = strings.Repeat("@", 200)
	k1 := trockenlauf(nahtGitter(t, 1200, 20, 10, tx), false)
	k2 := trockenlauf(nahtGitter(t, 1200, 20, 10, lang), false)
	if !(k2.kanten-k1.kanten > 50*aufrufGewicht) {
		t.Errorf("200 Glyphen über engen Nähten zählen nur %.3g mehr Aufrufe als eine", k2.kanten-k1.kanten)
	}
	if utf8.RuneCountInString(lang.Inhalt) != 200 {
		t.Fatal("Inhalt")
	}
}

// Der Schatten eines gedrehten Objekts fällt in Bildrichtung (ADR-0062 Punkt 2, Kritik #324 B-5): Ein quadratischer
// Kasten um 90° gedreht hat dieselbe Gestalt wie ungedreht, also auch dasselbe Bild samt Schatten. Drehte der Schatten
// mit, läge er um 90° versetzt.
func TestGedrehterSchattenInBildrichtung(t *testing.T) {
	k := document.Kasten{Bereich: document.R(document.Pt(60, 60), document.Pt(120, 120)),
		Fuellung: color.NRGBA{R: 40, G: 120, B: 200, A: 255}}
	k.Ebene.Schatten = document.StandardSchatten(1)
	k.Ebene.Schatten.An = true
	gedreht := k
	gedreht.Drehung = 90
	d0, d90 := weissesDokument(t, 200, 200), weissesDokument(t, 200, 200)
	hinzu(t, d0, k)
	hinzu(t, d90, gedreht)
	a, b := bild(t, d0), bild(t, d90)
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			t.Fatalf("90° gedreht weicht ab bei Byte %d (%d gegen %d): der Schatten dreht mit", i, b.Pix[i], a.Pix[i])
		}
	}
}

// Auch die Ziffern einer gedrehten Nummer zählen die weiteren Bereiche (F-1375).
func TestGedrehteNummerZaehltBereiche(t *testing.T) {
	n := document.Nummer{Mitte: document.Pt(600, 600), Radius: 60, Wert: 88, Farbe: color.NRGBA{R: 200, A: 255},
		Drehung: 30}
	a := trockenlauf(nahtGitter(t, 1200, 20, 10, n), false)
	if grund := glyphKosten(2, n.Radius*1.2); !(a.glyph > grund) {
		t.Errorf("Glyphkosten %.3g: die weiteren Bereiche der Ziffern fehlen (Grundkosten %.3g)", a.glyph, grund)
	}
}

// Gestapelte Glyphen ohne Vorschub (F-1382, Verify #324 V-1): Zeichen wie kombinierende Marken stehen alle an einer
// Stelle. Die Schätzung verteilte die Zeichen gleichmäßig über den Vorschub der Zeile; lag nur das Zeilenende in einer
// engen Nahtzone, zählte sie fast nichts, gefüllt wurde jede Marke in jedem Bereich. Jetzt kommt die Lage je Glyphe aus
// dem Vorschub der Schrift: Die gezählten weiteren Bereiche decken die echten Füllungen.
func TestGlyphBereichKostenGestapelt(t *testing.T) {
	sf, err := sfnt.Parse(fonttest.NullVorschubRoh(t, 'W'))
	if err != nil {
		t.Fatal(err)
	}
	sch := &fonts.Schrift{Familie: "Nullvorschub", Font: sf}
	d := weissesDokument(t, 600, 600)
	var st []document.Streifen
	for a := 238; a < 362; a += 2 {
		st = append(st, document.Streifen{Zeilen: true, Von: a, Bis: a + 1}, document.Streifen{Von: a, Bis: a + 1})
	}
	if err := d.SetzeAnsicht(image.Rect(0, 0, 600, 600), st); err != nil {
		t.Fatal(err)
	}
	const grad = 40.0
	text := strings.Repeat("A", 60) + strings.Repeat("W", 300)
	z := zeichner{bild: image.NewNRGBA(image.Rectangle{Max: d.Groesse()}), rand: image.Rectangle{Max: d.Groesse()}, d: d,
		faces: map[faceSchluessel]font.Face{}, auf: &aufwand{}, ras: &raster16.Rasterizer{}}
	defer z.schliessen()
	face, err := z.schrift(sch, grad)
	if err != nil {
		t.Fatal(err)
	}
	// Zeilenende (wo alle W stehen) mitten im Nahtgitter, der Anfang weit links außerhalb.
	breite := zeilenBreite(face, sch, text, grad)
	x, gl := 300-breite, 300.0
	dr := document.NeueDrehung(1, document.Pt(x+breite/2, gl))
	oben, unten, seitlich := sch.Huelle()
	zeile := document.Rechteck{Min: document.Pt(x-seitlich*grad, gl-oben*grad), Max: document.Pt(x+breite+seitlich*grad, gl+unten*grad)}
	spalten, reihen := z.gedrehteBaender(dr.Huelle(zeile))
	z.glyphBereichKosten(sch, text, x, gl, grad, dr, spalten, reihen)
	geschaetzt := int(math.Round(z.auf.kanten / aufrufGewicht))
	z.glyphenGedreht(face, sch, text, x, gl, grad, dr, color.NRGBA{A: 255}, spalten, reihen)
	n := utf8.RuneCountInString(text)
	t.Logf("geschätzt %d weitere Bereiche, gefüllt %d für %d Glyphen", geschaetzt, z.auf.glyphen, n)
	if z.auf.glyphen < 1000 {
		t.Fatalf("Vorbedingung: nur %d Füllungen, die Marken liegen nicht im Gitter", z.auf.glyphen)
	}
	if geschaetzt < z.auf.glyphen-n {
		t.Errorf("geschätzt %d weitere Bereiche, gefüllt %d für %d Glyphen: die Schätzung unterläuft", geschaetzt,
			z.auf.glyphen, n)
	}
}

// Pixel gedrehter Glyphen an der Naht (Verify #324 V-2): je Glyphe nur in den berührten Bereichen, jeder auf seinen
// Bereich beschnitten, ergibt dasselbe Bild wie die ganze Zeile je Bereich der Zeilenhülle (der alte Weg über
// fuelleJeStueck). Deckende Farbe, Text ohne überlappende Glyphen.
func TestGlyphenGedrehtWieZeileJeBereich(t *testing.T) {
	d := nahtGitter(t, 400, 30, 6)
	sch := fonts.Laden(fonts.Go, fonts.Normal)
	const grad = 22.0
	text := "NAHT HIER NAHT" // ohne überlappende Glyphen: dort mischt je Glyphe anders als je Zeile (Kanten doppelt)
	neu := func() zeichner {
		z := zeichner{bild: image.NewNRGBA(image.Rectangle{Max: d.Groesse()}), rand: image.Rectangle{Max: d.Groesse()}, d: d,
			faces: map[faceSchluessel]font.Face{}, auf: &aufwand{}, ras: &raster16.Rasterizer{}}
		for i := range z.bild.Pix {
			z.bild.Pix[i] = 255
		}
		return z
	}
	for _, w := range []float64{13, 45, -30, 90} {
		a, b := neu(), neu()
		face, err := a.schrift(sch, grad)
		if err != nil {
			t.Fatal(err)
		}
		x, gl := 80.0, 200.0
		dr := document.NeueDrehung(w, document.Pt(200, 190))
		oben, unten, seitlich := sch.Huelle()
		breite := zeilenBreite(face, sch, text, grad)
		zeile := document.Rechteck{Min: document.Pt(x-seitlich*grad, gl-oben*grad), Max: document.Pt(x+breite+seitlich*grad, gl+unten*grad)}
		spalten, reihen := a.gedrehteBaender(dr.Huelle(zeile))
		schwarz := color.NRGBA{A: 255}
		a.glyphenGedreht(face, sch, text, x, gl, grad, dr, schwarz, spalten, reihen)
		b.fuelleJeStueck(dr.Vielecke(glyphUmrisse(face, sch, text, x, gl, grad)), schwarz, true, true)
		// Toleranz 1: der Rasterer rechnet je Glyphe auf einem anderen Rahmen als je Zeile (Rundung an einer Kante bei
		// 90°); ein fehlender Bereich oder ein fehlender Beschnitt weicht um ganze Deckung ab.
		abw := 0
		for i := range a.bild.Pix {
			if d := int(a.bild.Pix[i]) - int(b.bild.Pix[i]); d > 1 || d < -1 {
				abw++
			}
		}
		if abw > 0 {
			t.Errorf("%v°: %d Bytes weichen um mehr als 1 vom Weg je Zeile ab", w, abw)
		}
		a.schliessen()
		b.schliessen()
	}
}
