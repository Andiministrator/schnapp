// SPDX-License-Identifier: GPL-3.0-or-later

package stitch

// F-1626 (Verify #520 V-4): Eine feste, gemusterte Leiste rechts, in der ein Block hervorgehoben wird (Scrollspy), zählt
// als bewegt; beim wahren Versatz weicht sie in jeder Zeile ab (zwei Bänder), bei einem kurzen Versatz am Seitenende
// passt sie, wenn er ein Vielfaches ihrer Periode ist. Dieser kurze Versatz hat 11 Fehlzeilen in 40 Zeilen — innerhalb
// der Toleranz der großen Überlappung — und gewann über die Bandfehler gegen den fehlerfreien wahren.

import (
	"image"
	"image/color"
	"math/rand/v2"
	"testing"
)

// leisteBild legt über die Bänder 6 und 7 (rechtes Viertel) eine am Bildschirm feste Leiste mit Periode 20 Zeilen und
// einen hervorgehobenen Block [hl, hl+30).
func leisteBild(b *image.RGBA, hl int) { leisteBildMit(b, 20, hl, 30) }

// leisteBildMit: Leiste wie leisteBild mit Periode per und hervorgehobenem Block [hl, hl+hh).
func leisteBildMit(b *image.RGBA, per, hl, hh int) {
	for y := 0; y < b.Rect.Dy(); y++ {
		for x := breite * 6 / Baender; x < breite; x++ {
			c := color.RGBA{uint8(40 + y%per*9), 90, uint8(x), 255}
			if y >= hl && y < hl+hh {
				c = color.RGBA{250, 200, 0, 255}
			}
			b.SetRGBA(x, y, c)
		}
	}
}

func TestLeisteBandfehlerGegenFehlzeilen(t *testing.T) {
	const h, wahr = 500, 250
	// Seite: eindeutige Zeilen, Leerraum [250, 250+leer) und ab 460 (unten im ersten Bild, oben im zweiten): Der kurze
	// Versatz 460 hat 40-leer Fehlzeilen — 11 wie im Befund, und 3 (auch wenige zählen gegen den fehlerfreien).
	for _, leer := range []int{29, 37} {
		s := kSeite(h+wahr, func(y int) bool { return y >= 250 && y < 250+leer || y >= 460 && y < 500 })
		p, n := kAusschnitt(s, 0, h), kAusschnitt(s, wahr, h)
		leisteBild(p, 100)
		leisteBild(n, 300)
		for _, erw := range []int{0, wahr} {
			z := Neu(p, Grenzen{})
			sch, err := z.Haenge(n, erw)
			if err != nil || sch.Versatz != wahr {
				t.Errorf("%d Fehlzeilen, Vermutung %d: Versatz %d, %v; erwartet %d (ein kurzer Versatz am Ende mit Fehlzeilen darf nicht über die Bänder gewinnen)",
					40-leer, erw, sch.Versatz, err, wahr)
			}
		}
	}
}

// F-1632 (Verify #522 V-2): dieselbe Leiste, aber die kurze Überlappung trägt Inhalt statt Leerraum — die Zeilen
// [460, 460+leer) wiederholen [250, 250+leer), danach weichen sie ab. Der kurze Versatz 460 passt mit Fehlzeilen und
// ohne Bandfehler (Periode der Leiste), der wahre ist fehlerfrei. Vorher gewann der kurze über die Bänder, bei jeder
// Vermutung.
func TestLeisteMitInhaltGegenVermutung(t *testing.T) {
	const h, wahr = 500, 250
	for _, leer := range []int{29, 37} {
		s := kSeite(h+wahr, func(y int) bool { return y >= 250 && y < 250+leer || y >= 460 && y < 500 })
		for y := 0; y < 40; y++ {
			for x := 0; x < breite; x++ {
				c := s.RGBAAt(x, 460+y)
				c.R, c.G, c.B = uint8(17*y+x), uint8(31*y), uint8(x*3)
				s.SetRGBA(x, 460+y, c)
				if y < leer {
					s.SetRGBA(x, 250+y, c)
				}
			}
		}
		p, n := kAusschnitt(s, 0, h), kAusschnitt(s, wahr, h)
		leisteBild(p, 100)
		leisteBild(n, 300)
		for _, erw := range []int{0, wahr, 300, 400, 460, 470} {
			z := Neu(p, Grenzen{})
			sch, err := z.Haenge(n, erw)
			if err != nil || sch.Versatz != wahr {
				t.Errorf("%d Fehlzeilen, Vermutung %d: Versatz %d, %v; erwartet %d", 40-leer, erw, sch.Versatz, err, wahr)
			}
		}
	}
}

// Feste Fälle des Zufallsgenerators (zufallsprobe_test.go, Zufallsquelle je Fall wie in der Probe von Karte #522),
// an denen die Regeln um die Bandfehler hängen: Bandfehler je passender Zeile, nicht je Zeile der Überlappung (VM3 des
// Verify #520), Spielraum der Fehlquote, und der Schutz gilt nur einem fehlerfreien Versatz (sonst gewinnt bei einem
// Hover, der über das Zeigerband ragt, der falsche).
func TestBandregelnZufallsfaelle(t *testing.T) {
	for _, f := range []struct {
		saat uint64
		nr   int
	}{{1, 6604}, {1, 15367}, {1, 18875}, {1, 7182}, {2, 887}, {2, 1119}, {2, 1659}, {3, 1275},
		// F-1632 (Karte #523): Vermutung über dem wahren Versatz, ein falscher nahe der Vermutung mit Fehlzeilen; die
		// Regel gilt jedem fehlerfreien Besten, nicht nur einem mehr als doppelt so langen.
		{1, 12783}, {1, 16433}, {1, 5072}} {
		fams := []string{"gemischt", "text", "leer", "muster", "hover"}
		r := rand.New(rand.NewPCG(f.saat, uint64(f.nr)*7919+3))
		pf := mache(r, fams[f.nr%len(fams)])
		z := Neu(pf.p, Grenzen{})
		z.Ausblenden(pf.zeigerVon, pf.zeigerBis)
		sch, err := z.Haenge(pf.n, pf.erw)
		if err != nil || !richtig(pf, sch.Versatz) {
			t.Errorf("Saat %d Fall %d (%s, h=%d, wahr %d, Vermutung %d): Versatz %d, %v", f.saat, f.nr, pf.familie, pf.h,
				pf.d, pf.erw, sch.Versatz, err)
		}
	}
}

// Verify #522 V-1: Dichte Liste (Raster 15 Zeilen, Trennlinie je Eintrag, Text im linken Drittel), der Eintrag unter
// dem Zeiger ist hervorgehoben und wandert mit dem Inhalt. Beim winzigen Versatz 124 mod 15 = 4 liegen Linien und
// Hervorhebungen aufeinander: fehlerfrei, aber Bandfehler im Text; der wahre hat die Zeilen der Hervorhebung als
// Fehlzeilen und keine Bandfehler. Der Schutz des fehlerfreien gilt darum nur einem Versatz aus Leerraum, nicht einem
// mit Inhalt (gefunden per Suche über Höhe und Versatz gegen den Mutanten ST43).
func TestListeHervorgehobenerEintrag(t *testing.T) {
	const h, wahr, raster = 228, 124, 15
	s := image.NewRGBA(image.Rect(0, 0, breite, h+wahr))
	for y := 0; y < s.Rect.Dy(); y++ {
		for x := 0; x < breite; x++ {
			c := color.RGBA{252, 252, 252, 255}
			if y%raster == raster-1 {
				c = color.RGBA{205, 205, 205, 255}
			} else if k := y % raster; k >= 2 && k < raster-2 && x < breite/3 {
				c = color.RGBA{uint8(y*7 + x), uint8(y*13 ^ x), uint8(y / 3), 255}
			}
			s.SetRGBA(x, y, c)
		}
	}
	bild := func(off int) *image.RGBA {
		b := kAusschnitt(s, off, h)
		a := (off+h/2)/raster*raster - off // Eintrag unter der Bildmitte
		for y := max(0, a); y < min(h, a+raster); y++ {
			for x := 0; x < breite; x++ {
				c := b.RGBAAt(x, y)
				c.R, c.G = c.R^0x80, c.G^0x40
				b.SetRGBA(x, y, c)
			}
		}
		return b
	}
	z := Neu(bild(0), Grenzen{})
	z.Ausblenden(h/2-40, h/2+40)
	sch, err := z.Haenge(bild(wahr), 0)
	if err != nil || sch.Versatz != wahr {
		t.Errorf("Versatz %d, %v; erwartet %d (nicht %d mod Raster)", sch.Versatz, err, wahr, wahr%raster)
	}
}

// Fall der Zufallssuche gegen den Mutanten ST46 (Karte #522): Der Schutz gilt einem Kandidaten mit Fehlzeilen, nicht
// einem fehlerfreien — sonst bleibt ein fehlerfreier falscher Bester stehen, wo der wahre (ebenfalls fehlerfrei, aus
// Leerraum am Seitenende) über die Bänder gewinnen muss.
func TestLeisteFehlerfreierKandidat(t *testing.T) {
	const h, wahr = 265, 224
	s := kSeite(h+wahr, func(y int) bool { return y >= 233 && y < 256 || y >= 222 && y < 294 || y >= h+wahr-11 })
	p, n := kAusschnitt(s, 0, h), kAusschnitt(s, wahr, h)
	leisteBildMit(p, 32, 163, 14)
	leisteBildMit(n, 32, 75, 14)
	sch, err := Neu(p, Grenzen{}).Haenge(n, 0)
	if err != nil || sch.Versatz != wahr {
		t.Errorf("Versatz %d, %v; erwartet %d", sch.Versatz, err, wahr)
	}
}
