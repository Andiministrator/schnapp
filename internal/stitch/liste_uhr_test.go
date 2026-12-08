// SPDX-License-Identifier: GPL-3.0-or-later

package stitch

// F-1633 (Verify #523 V-2, Karte #528): Liste mit Rollbalken und einer Uhr am linken Rand, Vermutung genau der wahre
// Versatz. Die Szene hält die akzeptierte Grenze fest, damit sie nicht nur unter tmp/ liegt (Kritik 08.12. K-11).

import (
	"image"
	"image/color"
	"testing"
)

func TestF1633GrenzeBekannt(t *testing.T) {
	const h, wahr, raster = 500, 203, 20
	bild := func(off, daumen, zeit int) *image.RGBA {
		b := image.NewRGBA(image.Rect(0, 0, breite, h))
		for sy := 0; sy < h; sy++ {
			y := off + sy
			for x := 0; x < breite; x++ {
				c := color.RGBA{252, 252, 252, 255}
				if y%raster == raster-1 {
					c = color.RGBA{205, 205, 205, 255}
				} else if k := y % raster; k >= 2 && k < raster-2 && x < breite/4 {
					c = color.RGBA{uint8(y*7 + x), uint8(y*13 ^ x), uint8(y / 3), 255}
				}
				if x >= breite-6 { // Rollbalken, Daumen 100 Zeilen
					c = color.RGBA{238, 238, 238, 255}
					if sy >= daumen && sy < daumen+100 {
						c = color.RGBA{110, 110, 110, 255}
					}
				}
				if sy >= 310 && sy < 324 && x < 60 { // Uhr
					c = color.RGBA{uint8(zeit*50 + x), uint8(sy * 9), 30, 255}
				}
				b.SetRGBA(x, sy, c)
			}
		}
		return b
	}
	z := Neu(bild(0, 0, 1), Grenzen{})
	z.Ausblenden(h/2-40, h/2+40)
	sch, err := z.Haenge(bild(wahr, 30, 2), wahr)
	// Bekannte Grenze, akzeptiert (F-1633, ADR-0073 Nachtrag 10): Der im Raster um 40 verschobene Versatz gilt als
	// fehlerfrei und gewinnt. Liefert eine Änderung hier den wahren Versatz, ist das ein Gewinn: Test und Nachtrag
	// anpassen, aber nur mit der Probe alt gegen neu über alle Generatoren (knowledge/topics/scroll-aufnahme.md).
	if err != nil || sch.Versatz != wahr-40 {
		t.Errorf("Versatz %d, %v; festgehalten ist %d (wahr %d)", sch.Versatz, err, wahr-40, wahr)
	}
}
