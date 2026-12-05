// SPDX-License-Identifier: GPL-3.0-or-later

package palette

import (
	"image"
	"image/color"
	"testing"
	"time"
)

// streifen ist ein Bild mit n senkrechten Streifen in den Farben f.
func streifen(f []color.NRGBA, breite, hoehe int) *image.NRGBA {
	b := image.NewNRGBA(image.Rect(0, 0, breite, hoehe))
	for y := range hoehe {
		for x := range breite {
			b.SetNRGBA(x, y, f[x*len(f)/breite])
		}
	}
	return b
}

func hat(p color.Palette, c color.NRGBA) bool {
	for _, q := range p {
		if q == c {
			return true
		}
	}
	return false
}

// Wenige Farben bleiben genau; die Zahl begrenzt; durchsichtige Pixel belegen einen Platz.
func TestBerechneGenauUndGrenze(t *testing.T) {
	rot, gruen, blau := color.NRGBA{R: 255, A: 255}, color.NRGBA{G: 200, A: 255}, color.NRGBA{B: 180, A: 255}
	b := streifen([]color.NRGBA{rot, gruen, blau}, 30, 10)
	p := Berechne(b, Wahl{Farben: 256})
	if len(p) != 3 || !hat(p, rot) || !hat(p, gruen) || !hat(p, blau) {
		t.Fatalf("drei Farben: %v", p)
	}
	if p := Berechne(b, Wahl{Farben: 2}); len(p) != 2 {
		t.Errorf("zwei Farben: %v", p)
	}
	if p := Berechne(b, Wahl{Farben: 0}); len(p) != MinFarben {
		t.Errorf("0 wird %d, Soll %d", len(p), MinFarben)
	}
	b.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 100}) // unter 50 %: durchsichtig
	p = Berechne(b, Wahl{Farben: 3})
	if len(p) != 3 || p[0] != Durchsichtig {
		t.Errorf("mit Durchsichtigem: %v", p)
	}
}

// Median-Cut über einen Verlauf: n verschiedene Farben, über den Bereich verteilt.
func TestBerechneVerlauf(t *testing.T) {
	b := image.NewNRGBA(image.Rect(0, 0, 256, 4))
	for x := range 256 {
		for y := range 4 {
			b.SetNRGBA(x, y, color.NRGBA{R: uint8(x), G: uint8(255 - x), B: 128, A: 255})
		}
	}
	p := Berechne(b, Wahl{Farben: 16})
	if len(p) != 16 {
		t.Fatalf("%d Farben, Soll 16", len(p))
	}
	lo, hi := uint8(255), uint8(0)
	for _, c := range p {
		r := c.(color.NRGBA).R
		lo, hi = min(lo, r), max(hi, r)
	}
	if lo > 16 || hi < 239 {
		t.Errorf("Verlauf nicht abgedeckt: Rot %d bis %d", lo, hi)
	}
	// Gleiches Bild, gleiche Palette.
	q := Berechne(b, Wahl{Farben: 16})
	for i := range p {
		if p[i] != q[i] {
			t.Fatalf("nicht gleichbleibend: %v / %v", p, q)
		}
	}
}

// Festhalten und Streichen (ADR-0067 Punkt 2): Festgehaltenes steht immer drin und zählt mit, Gestrichenes fällt aus
// dem Median-Cut, Festhalten geht vor.
func TestFestUndWeg(t *testing.T) {
	rot, gruen, blau := color.NRGBA{R: 255, A: 255}, color.NRGBA{G: 200, A: 255}, color.NRGBA{B: 180, A: 255}
	b := streifen([]color.NRGBA{rot, gruen, blau}, 30, 10)
	gelb := color.NRGBA{R: 250, G: 240, A: 255}
	p := Berechne(b, Wahl{Farben: 3, Fest: []color.NRGBA{gelb}})
	if len(p) != 3 || p[0] != gelb {
		t.Errorf("fest: %v", p)
	}
	p = Berechne(b, Wahl{Farben: 256, Weg: []color.NRGBA{{G: 203, A: 255}}}) // nahe genug an Grün
	if len(p) != 2 || hat(p, gruen) {
		t.Errorf("gestrichen: %v", p)
	}
	p = Berechne(b, Wahl{Farben: 256, Weg: []color.NRGBA{{G: 190, A: 255}}}) // zu weit weg
	if len(p) != 3 {
		t.Errorf("weit weg gestrichen: %v", p)
	}
	p = Berechne(b, Wahl{Farben: 256, Fest: []color.NRGBA{gruen}, Weg: []color.NRGBA{gruen}})
	if !hat(p, gruen) {
		t.Errorf("Festhalten geht vor: %v", p)
	}
	p = Berechne(b, Wahl{Farben: 256, Weg: []color.NRGBA{rot, gruen, blau}})
	if len(p) != 1 {
		t.Errorf("alles gestrichen: %v", p)
	}
}

// Zuordnung ohne Dithering: nächste Farbe, durchsichtig bleibt durchsichtig; mit Dithering mischt ein Grau zwischen
// Schwarz und Weiß beide, im Mittel stimmt die Helligkeit.
func TestReduziere(t *testing.T) {
	schwarz, weiss := color.NRGBA{A: 255}, color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	pal := color.Palette{Durchsichtig, schwarz, weiss}
	b := image.NewNRGBA(image.Rect(10, 10, 74, 74)) // nicht bei 0 beginnend
	for y := 10; y < 74; y++ {
		for x := 10; x < 74; x++ {
			b.SetNRGBA(x, y, color.NRGBA{R: 100, G: 100, B: 100, A: 255})
		}
	}
	b.SetNRGBA(10, 10, color.NRGBA{A: 20})
	r := Reduziere(b, pal, false, nil)
	if r.ColorIndexAt(0, 0) != 0 || r.ColorIndexAt(5, 5) != 1 {
		t.Errorf("ohne Dithering: %d %d", r.ColorIndexAt(0, 0), r.ColorIndexAt(5, 5))
	}
	puls := 0
	r = Reduziere(b, pal, true, func() { puls++ })
	weisse := 0
	for y := range 64 {
		for x := range 64 {
			if r.ColorIndexAt(x, y) == 2 {
				weisse++
			}
		}
	}
	// 100/255 ≈ 39 % weiß
	if anteil := float64(weisse) / (64*64 - 1); anteil < 0.34 || anteil > 0.44 {
		t.Errorf("Dithering: %.2f weiß", anteil)
	}
	if puls != 64 {
		t.Errorf("Puls %d, Soll je Zeile", puls)
	}
	if r.ColorIndexAt(0, 0) != 0 {
		t.Error("durchsichtig mit Dithering nicht durchsichtig")
	}
	// Eine einzelne Zeile: nur der Fehler nach rechts verteilt; ohne ihn bliebe alles schwarz.
	z := image.NewNRGBA(image.Rect(0, 0, 100, 1))
	for x := range 100 {
		z.SetNRGBA(x, 0, color.NRGBA{R: 100, G: 100, B: 100, A: 255})
	}
	r = Reduziere(z, color.Palette{schwarz, weiss}, true, nil)
	weisse = 0
	for x := range 100 {
		if r.ColorIndexAt(x, 0) == 1 {
			weisse++
		}
	}
	if weisse < 30 || weisse > 46 { // 100/255 ≈ 39 %, am Anfang der Zeile baut sich der Fehler erst auf
		t.Errorf("Dithering in einer Zeile: %d von 100 weiß", weisse)
	}
	// Ohne durchsichtige Farbe gehen durchsichtige Pixel an die nächste zu Schwarz.
	r = Reduziere(b, color.Palette{weiss, schwarz}, false, nil)
	if r.ColorIndexAt(0, 0) != 1 {
		t.Errorf("ohne Durchsichtig: %d", r.ColorIndexAt(0, 0))
	}
}

// Zeit: ein 4K-Bild mit vielen Farben (Verlauf) in 256 Farben, mit und ohne Dithering, in Sekunden (ADR-0067 Folgen).
func TestReduziereZeit(t *testing.T) {
	if testing.Short() {
		t.Skip("lang")
	}
	b := image.NewNRGBA(image.Rect(0, 0, 3840, 2160))
	for y := range 2160 {
		for x := range 3840 {
			b.SetNRGBA(x, y, color.NRGBA{R: uint8(x), G: uint8(y), B: uint8(x ^ y), A: 255})
		}
	}
	for _, d := range []bool{false, true} {
		start := time.Now()
		p := Berechne(b, Wahl{Farben: 256})
		Reduziere(b, p, d, nil)
		if dauer := time.Since(start); dauer > 15*time.Second {
			t.Errorf("Dithering %v: %v", d, dauer)
		} else {
			t.Logf("Dithering %v: %v", d, dauer)
		}
	}
}
