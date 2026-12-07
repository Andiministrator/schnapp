// SPDX-License-Identifier: GPL-3.0-or-later

package stitch

// Karte #520: Hover-Zeile unter dem Zeiger (F-1620), Wiederholmuster in der Mehrheit der Bänder (F-1621), Leerraum
// nahe einer zu großen Vermutung am Seitenende (F-1623). Gegenproben der Sitzungs-QA (Kritik K-B3, K-B5) und ein Fall
// aus der Zufallsprobe alt gegen neu.

import (
	"image"
	"image/color"
	"testing"
)

// hover hebt die Zeilen [von, bis) über die ganze Breite hervor (Zeile unter dem Zeiger in einer Liste).
func hover(b *image.RGBA, von, bis int) *image.RGBA {
	for y := von; y < bis; y++ {
		for x := 0; x < breite; x++ {
			c := b.RGBAAt(x, y)
			c.B ^= 0x80
			b.SetRGBA(x, y, c)
		}
	}
	return b
}

// K-B3, F-1620: Liste mit Hover-Zeile unter dem Zeiger (Bereichsmitte, 20 Zeilen hoch, ganze Breite). Mit den Zeilen
// unter dem Zeiger als Ausblendung findet jeder Versatz, mit und ohne Vermutung; ohne Ausblendung brechen die kleinen
// ab (die Hover-Zeile teilt die Überlappung).
func TestHoverZeileUnterDemZeiger(t *testing.T) {
	const h = 300
	s := kSeite(900, nil)
	for _, d := range []int{30, 60, 90, 110, 150} {
		for _, erw := range []int{0, d} {
			z := Neu(hover(kAusschnitt(s, 0, h), 150, 170), Grenzen{})
			z.Ausblenden(150-37, 150+37)
			sch, err := z.Haenge(hover(kAusschnitt(s, d, h), 150, 170), erw)
			if err != nil || sch.Versatz != d {
				t.Errorf("Versatz %d, Vermutung %d: %+v, %v", d, erw, sch, err)
			}
		}
	}
	z := Neu(hover(kAusschnitt(s, 0, h), 150, 170), Grenzen{})
	if sch, err := z.Haenge(hover(kAusschnitt(s, 30, h), 150, 170), 0); err == nil && sch.Versatz == 30 {
		t.Errorf("ohne Ausblendung gefunden (%+v) — der Test prüft die Ausblendung nicht mehr", sch)
	}
}

// Die Ausblendung erfindet keine Überlappung: Fremder Inhalt bleibt ohne Treffer, auch wenn die Zeilen unter dem
// Zeiger in beiden Bildern gleich hervorgehoben sind.
func TestAusblendungErfindetNichts(t *testing.T) {
	const h = 300
	s := kSeite(1200, nil)
	z := Neu(hover(kAusschnitt(s, 0, h), 150, 170), Grenzen{})
	z.Ausblenden(113, 187)
	if sch, err := z.Haenge(hover(kAusschnitt(s, 600, h), 150, 170), 0); err == nil {
		t.Fatalf("fremder Inhalt: %+v", sch)
	}
}

// Bewegt sich nur Inhalt unter dem Zeiger (Rest der Seite Leerraum), rollt die Seite noch: kein Seitenende.
func TestNurUnterDemZeigerBewegtIstKeinEnde(t *testing.T) {
	const h = 300
	s := kSeite(900, func(y int) bool { return y < 130 || y >= 200 })
	z := Neu(kAusschnitt(s, 0, h), Grenzen{})
	z.Ausblenden(113, 187)
	if sch, err := z.Haenge(kAusschnitt(s, 20, h), 20); err == nil && sch.Ende {
		t.Fatalf("Seitenende gemeldet: %+v", sch)
	}
}

// Ausblenden klemmt an das Bild; ein leerer oder verkehrter Bereich blendet nichts aus.
func TestAusblendenKlemmt(t *testing.T) {
	z := Neu(kAusschnitt(kSeite(400, nil), 0, 100), Grenzen{})
	for _, f := range []struct{ von, bis, wv, wb int }{
		{-5, 20, 0, 20}, {90, 140, 90, 100}, {50, 50, 0, 0}, {60, 40, 0, 0}, {120, 140, 0, 0},
	} {
		z.Ausblenden(f.von, f.bis)
		if z.ausVon != f.wv || z.ausBis != f.wb {
			t.Errorf("Ausblenden(%d, %d) = [%d, %d), erwartet [%d, %d)", f.von, f.bis, z.ausVon, z.ausBis, f.wv, f.wb)
		}
	}
}

// K-B5, F-1621: Fünf von acht Bändern tragen ein Wiederholmuster (Periode 20, etwa Zebrastreifen leerer
// Tabellenspalten), drei Bänder eindeutigen Text. Beim falschen Versatz (Vielfache der Periode) passt die Mehrheit,
// die übrigen drei Bänder weichen ab; der wahre Versatz 70 gewinnt, ohne und mit irreführender Vermutung.
// Mit sechs Bändern Muster weichen beim falschen Versatz nur zwei ab — genau BaenderMehr, noch merklich.
func TestMehrheitWiederholmuster(t *testing.T) {
	const h = 200
	for _, muster := range []int{100, 120} { // Spalten [0, muster) periodisch: fünf, dann sechs Bänder
		s := image.NewRGBA(image.Rect(0, 0, breite, 600))
		for y := 0; y < 600; y++ {
			for x := 0; x < breite; x++ {
				q := y
				if x < muster {
					q = y % 20
				}
				s.SetRGBA(x, y, color.RGBA{uint8(q*7 + x), uint8(q*13 ^ x), uint8(q / 3), 255})
			}
		}
		for _, erw := range []int{0, 60, 70} {
			z := Neu(kAusschnitt(s, 0, h), Grenzen{})
			if sch, err := z.Haenge(kAusschnitt(s, 70, h), erw); err != nil || sch.Versatz != 70 {
				t.Errorf("Muster bis %d, Vermutung %d: %+v, %v (wahr 70)", muster, erw, sch, err)
			}
		}
	}
}

// Ein Rollbalken (ein Band weicht in jeder Zeile ab, auch beim wahren Versatz) macht den wahren Versatz nicht
// schlechter als einen, dessen Überlappung nur Leerraum trifft (der hat kein abweichendes Band). Fall aus der Suche
// gegen die Schwelle eins (Text bis 20, Leerraum bis 40, zwei Zeilen Text, dann leer).
func TestRollbalkenIstKeinBandfehler(t *testing.T) {
	const h = 300
	s := kSeite(1000, func(y int) bool { return y >= 20 && y < 40 || y >= 42 })
	balken := func(b *image.RGBA, v int) *image.RGBA {
		for y := 0; y < h; y++ {
			b.SetRGBA(breite-1, y, color.RGBA{uint8(y + v), 1, 0, 255})
		}
		return b
	}
	for _, erw := range []int{0, 31} {
		z := Neu(balken(kAusschnitt(s, 0, h), 0), Grenzen{})
		if sch, err := z.Haenge(balken(kAusschnitt(s, 31, h), 9), erw); err != nil || sch.Versatz != 31 {
			t.Errorf("Vermutung %d: %+v, %v (wahr 31)", erw, sch, err)
		}
	}
}

// Eine abweichende Zeile unter dem Zeiger bricht die Folge nicht, zählt aber als Fehlzeile: Sonst gewönne ein falscher
// Versatz, dessen Abweichungen zufällig unter dem Zeiger liegen. Fall aus der Suche (Seite wie oben, Hover-Zeile).
func TestFehlzeileUnterDemZeigerZaehlt(t *testing.T) {
	const h = 300
	s := kSeite(1000, func(y int) bool { return y >= 20 && y < 40 || y >= 42 })
	for _, d := range []int{171, 178} {
		z := Neu(hover(kAusschnitt(s, 0, h), 150, 170), Grenzen{})
		z.Ausblenden(113, 187)
		if sch, err := z.Haenge(hover(kAusschnitt(s, d, h), 150, 170), d); err != nil || sch.Versatz != d {
			t.Errorf("wahr %d: %+v, %v", d, sch, err)
		}
	}
}

// F-1623: Seitenende, die Vermutung ist zu groß. Bei einem Versatz nahe der Vermutung trifft eine kurze Überlappung
// nur Leerraum auf Leerraum; sie sagt nichts über den Versatz und gewinnt nicht über die Vermutung gegen den wahren mit
// Inhalt. Fall aus der Zufallsprobe (Text bis 40, Leerraum bis 60, zwei Zeilen Text, dann leer).
func TestLeerraumNaheZuGrosserVermutung(t *testing.T) {
	const h = 300
	s := kSeite(1000, func(y int) bool { return y >= 40 && y < 60 || y >= 62 })
	for _, d := range []int{30, 40, 60} {
		for _, erw := range []int{h, h + 100} {
			z := Neu(kAusschnitt(s, 0, h), Grenzen{})
			if sch, err := z.Haenge(kAusschnitt(s, d, h), erw); err != nil || sch.Versatz != d {
				t.Errorf("wahr %d, Vermutung %d: %+v, %v", d, erw, sch, err)
			}
		}
	}
}

// Ist die Überlappung bei beiden Versätzen nur Leerraum, entscheidet weiter die Vermutung (die Bilder sagen nichts).
func TestNurLeerraumFolgtDerVermutung(t *testing.T) {
	const h = 300
	s := kSeite(1200, func(y int) bool { return y >= 100 })
	for _, erw := range []int{40, 60} {
		z := Neu(kAusschnitt(s, 0, h), Grenzen{})
		if sch, err := z.Haenge(kAusschnitt(s, erw, h), erw); err != nil || sch.Versatz != erw {
			t.Errorf("Vermutung %d: %+v, %v", erw, sch, err)
		}
	}
}

// Kritik K-B6, nach der Leerraum-Regel: Ist die kurze Überlappung nicht nur Leerraum (ein Stück Text darin),
// entscheidet bei gleicher Güte weiter die Wertung — die längere Folge des wahren Versatzes mit drei gestörten Zeilen
// schlägt den Versatz mit weniger Fehlzeilen. Fall aus der Suche gegen „Wertung nur nach Fehlzeilen“ (ST28).
func TestWertungBeiGleicherGuete(t *testing.T) {
	const h = 300
	s := kSeite(1200, func(y int) bool { return y >= 20 && y < 300 })
	n := kAusschnitt(s, 24, h)
	for y := 120; y < 123; y++ {
		for x := 0; x < breite; x++ {
			n.SetRGBA(x, y, color.RGBA{1, 2, 3, 255})
		}
	}
	z := Neu(kAusschnitt(s, 0, h), Grenzen{})
	haenge(t, z, n, 0, 24)
}

// vSeite: Seite, in der f je Zeile die Textbreite in Pixeln liefert (0 = Leerraum); Text mit eindeutigen Zeilen.
func vSeite(hoehe int, f func(y int) int) *image.RGBA {
	s := kSeite(hoehe, nil)
	for y := 0; y < hoehe; y++ {
		for x := f(y); x < breite; x++ {
			s.SetRGBA(x, y, color.RGBA{255, 255, 255, 255})
		}
	}
	return s
}

// vBalken: Rollbalken rechts, sechs Pixel, Daumen in [von, bis).
func vBalken(b *image.RGBA, von, bis int) *image.RGBA {
	for y := 0; y < b.Rect.Dy(); y++ {
		c := color.RGBA{240, 240, 240, 255}
		if y >= von && y < bis {
			c = color.RGBA{120, 120, 120, 255}
		}
		for x := breite - 6; x < breite; x++ {
			b.SetRGBA(x, y, c)
		}
	}
	return b
}

// Verify #520 V-1: Leerraum heißt „alle passenden Zeilen gleich in der Mehrheit der bewegten Bänder“. Eine kurze
// Überschrift oder Trennlinie in drei Bändern (A1, A3) und die Kante eines Rollbalken-Daumens (A2) machen eine
// Überlappung aus Leerraum nicht zu Inhalt; die genau richtige Vermutung entscheidet weiter.
func TestLeerraumMitKurzerZeileOderDaumen(t *testing.T) {
	const h = 300
	a1 := vSeite(1000, func(y int) int {
		switch {
		case y < 60:
			return breite
		case y >= 300 && y < 312:
			return 60
		}
		return 0
	})
	a3 := vSeite(1000, func(y int) int {
		switch {
		case y < 60:
			return breite
		case y == 300:
			return 60
		}
		return 0
	})
	a2 := vSeite(1000, func(y int) int {
		if y < 60 {
			return breite
		}
		return 0
	})
	for _, f := range []struct {
		name     string
		p, n     *image.RGBA
		erw      int
		von, bis int
	}{
		{"A1 kurze Überschrift", kAusschnitt(a1, 0, h), kAusschnitt(a1, 200, h), 200, 0, 0},
		{"A1 Zeiger bekannt", kAusschnitt(a1, 0, h), kAusschnitt(a1, 200, h), 200, 113, 187},
		{"A3 eine Zeile", kAusschnitt(a3, 0, h), kAusschnitt(a3, 200, h), 200, 0, 0},
		{"A2 Rollbalken", vBalken(kAusschnitt(a2, 0, h), 60, 150), vBalken(kAusschnitt(a2, 200, h), 120, 210), 200, 0, 0},
	} {
		z := Neu(f.p, Grenzen{})
		z.Ausblenden(f.von, f.bis)
		if sch, err := z.Haenge(f.n, f.erw); err != nil || sch.Versatz != 200 {
			t.Errorf("%s: %+v, %v (wahr 200)", f.name, sch, err)
		}
	}
}
