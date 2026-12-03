// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image"
	"image/color"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Andiministrator/schnapp/internal/document"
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
