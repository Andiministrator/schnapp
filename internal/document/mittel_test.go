// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"image"
	"image/color"
	"testing"
)

// streifenBild ist 80×80: links von x=40 Blau, rechts Grün, die Zeilen 30..50 und Spalten 30..50 (der Streifen) rot
// oder, mit rot=false, gelb. So unterscheiden sich zwei Bilder nur im verborgenen Streifen.
func streifenBild(rot bool, zeilen bool) *image.NRGBA {
	b := image.NewNRGBA(image.Rect(0, 0, 80, 80))
	for y := 0; y < 80; y++ {
		for x := 0; x < 80; x++ {
			c := color.NRGBA{0x20, 0x40, 0xC0, 0xFF}
			if x >= 50 {
				c = color.NRGBA{0x20, 0xC0, 0x40, 0xFF}
			}
			k := x
			if zeilen {
				k = y
			}
			if k >= 30 && k < 50 {
				c = color.NRGBA{0xFF, 0xFF, 0, 0xFF}
				if rot {
					c = color.NRGBA{0xFF, 0, 0, 0xFF}
				}
			}
			b.SetNRGBA(x, y, c)
		}
	}
	return b
}

// F-1213 (Kritik 0cdf621 R-1): Mosaik und Blockmittel nehmen ihr Mittel nur aus dem Sichtbaren, für Zeilen- wie für
// Spaltenstreifen. Ohne Zufall (Verschiebung 0) ist jede sichtbare Blockfarbe genau das Mittel der sichtbaren Pixel;
// zwei Bilder, die sich nur im Streifen unterscheiden, ergeben außerhalb dasselbe (auch beim reinen Blockmittel,
// F-1216).
func TestMittelNurAusSichtbarem(t *testing.T) {
	alt := zufall
	defer func() { zufall = alt }()
	zufall = func(n int) int { return n / 2 } // Verschiebung 0
	r := image.Rect(10, 10, 70, 70)
	for _, zeilen := range []bool{true, false} {
		for _, art := range []Schwaerzung{{Block: 12, Mosaik: 24}, {Block: 12}} {
			ergebnis := func(rot bool) *image.NRGBA {
				d, err := Neu(streifenBild(rot, zeilen))
				if err != nil {
					t.Fatal(err)
				}
				if err := d.SetzeStreifen([]Streifen{{Zeilen: zeilen, Von: 30, Bis: 50}}); err != nil {
					t.Fatal(err)
				}
				if err := d.Schwaerzen(r, art); err != nil {
					t.Fatal(err)
				}
				return d.Original()
			}
			a, b := ergebnis(false), ergebnis(true)
			for y := 10; y < 70; y++ {
				for x := 10; x < 70; x++ {
					k := x
					if zeilen {
						k = y
					}
					if k >= 30 && k < 50 {
						continue
					}
					if a.NRGBAAt(x, y) != b.NRGBAAt(x, y) {
						t.Fatalf("Zeilen %v, %+v: (%d,%d) hängt vom verborgenen Streifen ab", zeilen, art, x, y)
					}
				}
			}
			if art.Mosaik == 0 {
				continue
			}
			// Sollwert: sichtbar sind die Spalten bzw. Zeilen 10..30 und 50..70; blau links von 50, grün ab 50.
			var soll color.NRGBA
			if zeilen { // sichtbar: Zeilen 10..30 und 50..70, je Zeile 40 blau (10..50) und 20 grün (50..70)
				soll = color.NRGBA{0x20, uint8((0x40*40 + 0xC0*20) / 60), uint8((0xC0*40 + 0x40*20) / 60), 0xFF}
			} else { // sichtbar: Spalten 10..30 blau und 50..70 grün, gleich viele
				soll = color.NRGBA{0x20, (0x40 + 0xC0) / 2, (0xC0 + 0x40) / 2, 0xFF}
			}
			if c := a.NRGBAAt(15, 15); c != soll {
				t.Errorf("Zeilen %v: Mosaikfarbe %v, Mittel des Sichtbaren %v", zeilen, c, soll)
			}
		}
	}
}

// F-1214 (Kritik 0cdf621 R-2): Liegt der Bereich ganz in einem Streifen, nimmt das Mosaik das Mittel des Bereichs (es
// überschreibt nur Verborgenes mit Verborgenem).
func TestMittelGanzImStreifen(t *testing.T) {
	d, err := Neu(streifenBild(true, true))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeStreifen([]Streifen{{Zeilen: true, Von: 30, Bis: 50}}); err != nil {
		t.Fatal(err)
	}
	if c := d.mittelSichtbar(image.Rect(10, 32, 70, 48)); c != (color.NRGBA{0xFF, 0, 0, 0xFF}) {
		t.Errorf("Mittel ganz im Streifen %v, want Rot", c)
	}
}
