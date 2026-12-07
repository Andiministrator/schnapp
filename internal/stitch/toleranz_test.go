// SPDX-License-Identifier: GPL-3.0-or-later

package stitch

// Toleranz und Ränder je Paar (F-1591, F-1592): Gegenproben der Sprint-16-Kritik (K-1 bis K-5) und Lücken, die die
// Mutanten KS1, KS6 und KS7 zeigten. Die Seiten haben 400 Zeilen hohe Bilder wie ein kleines Browserfenster.

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

const kHoehe = 400

// kSeite: eindeutige Zeilen; wo leer(y) gilt, ist die Zeile weiß (Leerraum der Seite).
func kSeite(h int, leer func(y int) bool) *image.RGBA {
	s := image.NewRGBA(image.Rect(0, 0, breite, h))
	for y := 0; y < h; y++ {
		for x := 0; x < breite; x++ {
			c := color.RGBA{uint8(y*7 + x), uint8(y*13 ^ x), uint8(y / 3), 255}
			if leer != nil && leer(y) {
				c = color.RGBA{255, 255, 255, 255}
			}
			s.SetRGBA(x, y, c)
		}
	}
	return s
}

// kAusschnitt: die Zeilen [off, off+h) der Seite als eigenes Bild.
func kAusschnitt(s *image.RGBA, off, h int) *image.RGBA {
	b := image.NewRGBA(image.Rect(0, 0, breite, h))
	for y := 0; y < h; y++ {
		copy(b.Pix[y*b.Stride:(y+1)*b.Stride], s.Pix[(off+y)*s.Stride:(off+y)*s.Stride+breite*4])
	}
	return b
}

// wieSeite prüft, dass das Ergebnis genau die Zeilen [0, bis) der Seite ist, in den Spalten [0, rechts).
func wieSeite(t *testing.T, got, s *image.RGBA, bis, rechts int) {
	t.Helper()
	if got.Rect.Dy() != bis || got.Rect.Dx() != breite {
		t.Fatalf("Ergebnis %v, erwartet %d×%d", got.Rect, breite, bis)
	}
	for y := 0; y < bis; y++ {
		a := got.Pix[y*got.Stride : y*got.Stride+rechts*4]
		b := s.Pix[y*s.Stride : y*s.Stride+rechts*4]
		if !bytes.Equal(a, b) {
			t.Fatalf("Zeile %d weicht von der Seite ab", y)
		}
	}
}

func haenge(t *testing.T, z *Zusammensetzer, b image.Image, erwartet, versatz int) {
	t.Helper()
	sch, err := z.Haenge(b, erwartet)
	if err != nil || sch.Versatz != versatz || sch.Neu != versatz || sch.Ende {
		t.Fatalf("%+v, %v; Versatz erwartet %d", sch, err, versatz)
	}
}

// K-1: Rollbalken im rechten Band; der Daumen wandert anders als der Inhalt.
func TestKritikRollbalken(t *testing.T) {
	s := kSeite(1200, nil)
	mit := func(off int) *image.RGBA {
		b := kAusschnitt(s, off, kHoehe)
		daumen := off * kHoehe / 1200
		for y := 0; y < kHoehe; y++ {
			c := color.RGBA{230, 230, 230, 255}
			if y >= daumen && y < daumen+kHoehe*kHoehe/1200 {
				c = color.RGBA{120, 120, 120, 255}
			}
			for x := breite - 6; x < breite; x++ {
				b.SetRGBA(x, y, c)
			}
		}
		return b
	}
	z := Neu(mit(0), Grenzen{})
	vorher := 0
	for _, off := range []int{60, 200, 380} {
		haenge(t, z, mit(off), 0, off-vorher)
		vorher = off
	}
	wieSeite(t, z.Bild(), s, 380+kHoehe, breite-6)
}

// K-2: Leerraum oben und unten im ersten Paar sieht wie Kopf und Fußzeile aus; der zweite, größere Schritt muss trotzdem
// passen, und das Ergebnis ist lückenlos die Seite.
func TestKritikLeerraumAlsRand(t *testing.T) {
	s := kSeite(1200, func(y int) bool { return y < 150 || (y >= 250 && y < 450) })
	z := Neu(kAusschnitt(s, 0, kHoehe), Grenzen{})
	haenge(t, z, kAusschnitt(s, 20, kHoehe), 0, 20)
	haenge(t, z, kAusschnitt(s, 220, kHoehe), 0, 200)
	wieSeite(t, z.Bild(), s, 220+kHoehe, breite)
	if z.Hoehe() != 220+kHoehe {
		t.Errorf("Hoehe %d", z.Hoehe())
	}
}

// K-3: ein einzelnes geändertes Pixel (Textmarke, Hover) im bewegten Bereich.
func TestKritikBlinkendesPixel(t *testing.T) {
	s := kSeite(1200, nil)
	z := Neu(kAusschnitt(s, 0, kHoehe), Grenzen{})
	n := kAusschnitt(s, 100, kHoehe)
	n.SetRGBA(83, 150, color.RGBA{0, 0, 0, 255})
	haenge(t, z, n, 0, 100)
}

// K-4: Ein fester Kopf erscheint erst ab dem zweiten Schritt (Leiste einer Webseite nach dem Anrollen). Er erscheint
// nicht im Ergebnis, der Inhalt bleibt lückenlos.
func TestKritikKopfErscheintSpaeter(t *testing.T) {
	s := kSeite(1200, nil)
	z := Neu(kAusschnitt(s, 0, kHoehe), Grenzen{})
	haenge(t, z, kAusschnitt(s, 50, kHoehe), 0, 50)
	n := kAusschnitt(s, 200, kHoehe)
	for y := 0; y < 40; y++ {
		for x := 0; x < breite; x++ {
			n.SetRGBA(x, y, color.RGBA{200, 0, 0, 255})
		}
	}
	haenge(t, z, n, 0, 150)
	wieSeite(t, z.Bild(), s, 200+kHoehe, breite)
}

// Gegenstück zu K-4 unten: Eine Fußzeile erscheint ab dem zweiten Bild und bleibt; sie steht einmal am Ende des
// Ergebnisses, nicht in jedem angehängten Stück.
func TestFusszeileErscheintSpaeter(t *testing.T) {
	s := kSeite(1200, nil)
	const fuss = 30
	mit := func(off int) *image.RGBA {
		b := kAusschnitt(s, off, kHoehe)
		for y := kHoehe - fuss; y < kHoehe; y++ {
			for x := 0; x < breite; x++ {
				b.SetRGBA(x, y, color.RGBA{0, 0, 200, 255})
			}
		}
		return b
	}
	z := Neu(kAusschnitt(s, 0, kHoehe), Grenzen{})
	haenge(t, z, mit(100), 0, 100)
	haenge(t, z, mit(250), 0, 150)
	haenge(t, z, mit(380), 0, 130)
	got := z.Bild()
	if got.Rect.Dy() != 380+kHoehe {
		t.Fatalf("Höhe %d, erwartet %d", got.Rect.Dy(), 380+kHoehe)
	}
	blau := 0
	for y := 0; y < got.Rect.Dy(); y++ {
		if got.RGBAAt(50, y) == (color.RGBA{0, 0, 200, 255}) {
			blau++
		}
	}
	if blau != fuss {
		t.Errorf("%d Zeilen Fußzeile im Ergebnis, erwartet %d", blau, fuss)
	}
	wieSeite(t, got.SubImage(image.Rect(0, 0, breite, 380+kHoehe-fuss)).(*image.RGBA), s, 380+kHoehe-fuss, breite)
}

// K-5: Haenge hält das übergebene Bild nicht fest (der Aufrufer verwendet seinen Puffer wieder), und der nächste
// Abgleich nimmt die Hashes des angehängten Bilds.
func TestKritikHaengeKopiert(t *testing.T) {
	s := kSeite(1200, nil)
	z := Neu(kAusschnitt(s, 0, kHoehe), Grenzen{})
	n := kAusschnitt(s, 100, kHoehe)
	haenge(t, z, n, 0, 100)
	vor := z.Bild()
	for i := range n.Pix {
		n.Pix[i] = 9
	}
	if !bytes.Equal(vor.Pix, z.Bild().Pix) {
		t.Fatal("Ergebnis ändert sich mit dem Puffer des Aufrufers")
	}
	haenge(t, z, kAusschnitt(s, 180, kHoehe), 0, 80)
}

// KS6: Auch vor dem ersten Paar gibt Bild eine Kopie heraus.
func TestBildVorDemErstenPaarIstKopie(t *testing.T) {
	s := kSeite(1200, nil)
	z := Neu(kAusschnitt(s, 0, kHoehe), Grenzen{})
	b := z.Bild()
	for i := range b.Pix {
		b.Pix[i] = 1
	}
	wieSeite(t, z.Bild(), s, kHoehe, breite)
}

// KS7: Der Hash deckt das ganze Band. Hier ist die erste Spalte jedes Bands auf der ganzen Seite gleich; nur der Rest
// unterscheidet die Zeilen.
func TestHashUeberDasGanzeBand(t *testing.T) {
	s := kSeite(1200, nil)
	for y := 0; y < 1200; y++ {
		for x := 0; x < breite; x += breite / Baender {
			s.SetRGBA(x, y, color.RGBA{50, 50, 50, 255})
		}
	}
	z := Neu(kAusschnitt(s, 0, kHoehe), Grenzen{})
	haenge(t, z, kAusschnitt(s, 120, kHoehe), 0, 120)
	wieSeite(t, z.Bild(), s, 120+kHoehe, breite)
}

// KS1: Bewegt sich auf leerer Seite nur ein schmaler Streifen, wäre der Bereich zwischen den gleichen Rändern kleiner
// als die Überlappung samt Rollweite; die Ränder geben so viel Platz frei.
func TestSchmalerStreifenAufLeererSeite(t *testing.T) {
	s := kSeite(1200, func(y int) bool { return y < 300 || y >= 310 })
	z := Neu(kAusschnitt(s, 100, kHoehe), Grenzen{})
	haenge(t, z, kAusschnitt(s, 120, kHoehe), 20, 20)
	wieSeite(t, z.Bild(), kAusschnitt(s, 100, 20+kHoehe), 20+kHoehe, breite)
}

// Eine blinkende Textmarke (ein Band, wenige Zeilen) auf einer Seite, die nicht mehr rollt, ist das Ende.
func TestEndeTrotzTextmarke(t *testing.T) {
	s := kSeite(1200, nil)
	z := Neu(kAusschnitt(s, 0, kHoehe), Grenzen{})
	haenge(t, z, kAusschnitt(s, 100, kHoehe), 0, 100)
	n := kAusschnitt(s, 100, kHoehe)
	for y := 200; y < 216; y++ {
		for x := 61; x < 63; x++ {
			n.SetRGBA(x, y, color.RGBA{0, 0, 0, 255})
		}
	}
	h := z.Hoehe()
	sch, err := z.Haenge(n, 0)
	if err != nil || !sch.Ende || sch.Neu != 0 || z.Hoehe() != h {
		t.Fatalf("%+v, %v, Höhe %d statt %d", sch, err, z.Hoehe(), h)
	}
}

// Widerlegungsbedingung von F-1591: Die Toleranz lässt bei einem Wiederholmuster keinen falschen Versatz zu, auch wenn
// ein Pixel abweicht und der Rollbalken mitläuft.
func TestWiederholungMitToleranz(t *testing.T) {
	s := seite(16)
	stoeren := func(b *image.RGBA) *image.RGBA {
		b.SetRGBA(90, 60, color.RGBA{0, 0, 0, 255})
		for y := 0; y < fenster; y++ {
			b.SetRGBA(breite-1, y, color.RGBA{uint8(y), 0, 0, 255})
		}
		return b
	}
	for _, f := range []struct{ erwartet, versatz int }{{0, 8}, {38, 40}, {26, 24}} {
		z := Neu(bild(s, 0, false), Grenzen{})
		sch, err := z.Haenge(stoeren(bild(s, 40, false)), f.erwartet)
		if err != nil || sch.Versatz != f.versatz {
			t.Errorf("Vermutung %d: %+v, %v (erwartet %d)", f.erwartet, sch, err, f.versatz)
		}
	}
	// Ein Versatz, der zu keinem Vielfachen der Periode passt, findet nichts — die Toleranz erfindet keine Überlappung.
	z := Neu(bild(s, 0, false), Grenzen{})
	if _, err := z.Haenge(bild(s, 3, false), 0); err != nil {
		t.Fatalf("kleiner Versatz: %v", err)
	}
	n := bild(seite(0), 500, false)
	if _, err := z.Haenge(n, 0); !errors.Is(err, ErrKeineUeberlappung) {
		t.Fatalf("fremder Inhalt: %v", err)
	}
}

// Leerraum als Fußzeile im ersten Paar, dann ein Schritt über mehr als die übrige Bildhöhe: Das Ende des Körpers liegt
// jenseits des neuen Bilds, die Zeilen dazwischen kommen aus dem letzten Bild. Die Überlappung des zweiten Schritts ist
// ganz leer und damit nur mit Vermutung eindeutig (die Rollweite des Portals); die Ränder geben dafür Platz frei.
func TestLeerraumGroesserAlsDerSchritt(t *testing.T) {
	s := kSeite(1200, func(y int) bool { return y < 150 || (y >= 250 && y < 450) })
	z := Neu(kAusschnitt(s, 0, kHoehe), Grenzen{})
	haenge(t, z, kAusschnitt(s, 20, kHoehe), 0, 20)
	haenge(t, z, kAusschnitt(s, 320, kHoehe), 300, 300)
	wieSeite(t, z.Bild(), s, 320+kHoehe, breite)
}

// Leerraum allein ist keine Überlappung: Zu weit gerollt, treffen nur zwei leere Abschnitte aufeinander — kurz (unter
// MinUeberlappung, aber über die Hälfte einer kleinen Überlappung) oder lang (über MinUeberlappung, aber unter der Hälfte
// der Überlappung).
func TestLeerraumAlleinIstKeineUeberlappung(t *testing.T) {
	for _, f := range []struct {
		name         string
		leer         func(y int) bool
		zweitesStart int
	}{
		{"kurz", func(y int) bool { return y >= 375 && y < 395 || y >= 505 && y < 525 }, 500},
		{"lang", func(y int) bool { return y >= 300 && y < 330 || y >= 550 && y < 580 }, 500},
	} {
		s := kSeite(1200, f.leer)
		z := Neu(kAusschnitt(s, 0, kHoehe), Grenzen{})
		if sch, err := z.Haenge(kAusschnitt(s, f.zweitesStart, kHoehe), 0); !errors.Is(err, ErrKeineUeberlappung) {
			t.Errorf("%s: %+v, %v", f.name, sch, err)
		}
	}
}

// Text mit Leerzeilen: Bei einem falschen Versatz passen viele Zeilen, aber verstreut (nur Leerzeile auf Leerzeile). Es
// zählt die zusammenhängende Folge; die Vermutung neben einem solchen Versatz verführt nicht.
func TestVerstreuteTrefferZaehlenNicht(t *testing.T) {
	s := kSeite(1200, func(y int) bool { return y%10 < 6 })
	z := Neu(kAusschnitt(s, 0, kHoehe), Grenzen{})
	// Bei 47 (und 27) liegen die Leerzeilen deckungsgleich: 60 % der Zeilen passen, aber nie mehr als sechs am Stück.
	haenge(t, z, kAusschnitt(s, 37, kHoehe), 45, 37)
}

// Schmale Inhaltsspalte zwischen festen Leisten (fünf von acht Bändern fest, mit zeilenweise verschiedenem Inhalt):
// Nur die bewegten Bänder stimmen ab.
func TestSchmaleInhaltsspalte(t *testing.T) {
	s := kSeite(1200, nil)
	mit := func(off int) *image.RGBA {
		b := kAusschnitt(s, off, kHoehe)
		for y := 0; y < kHoehe; y++ {
			for x := 0; x < 5*breite/Baender; x++ {
				b.SetRGBA(x, y, color.RGBA{uint8(y * 3), uint8(x), 77, 255})
			}
		}
		return b
	}
	z := Neu(mit(0), Grenzen{})
	haenge(t, z, mit(90), 0, 90)
	haenge(t, z, mit(250), 0, 160)
}

// Großer fester Kopf (mehr als die Hälfte der Überlappung): Nur ohne ihn im Abgleich passt der Versatz.
func TestGrosserFesterKopf(t *testing.T) {
	s := kSeite(1200, nil)
	const kopf = 150
	mit := func(off int) *image.RGBA {
		b := kAusschnitt(s, off, kHoehe)
		for y := 0; y < kopf; y++ {
			for x := 0; x < breite; x++ {
				b.SetRGBA(x, y, color.RGBA{200, uint8(y), 0, 255})
			}
		}
		return b
	}
	z := Neu(mit(0), Grenzen{})
	haenge(t, z, mit(200), 0, 200)
	got := z.Bild()
	if got.Rect.Dy() != 200+kHoehe || got.RGBAAt(5, kopf-1) != (color.RGBA{200, kopf - 1, 0, 255}) {
		t.Fatalf("Ergebnis %v, Zeile %d: %v", got.Rect, kopf-1, got.RGBAAt(5, kopf-1))
	}
	wieSeite(t, got.SubImage(image.Rect(0, kopf, breite, got.Rect.Dy())).(*image.RGBA), kAusschnitt(s, kopf, 600-kopf),
		600-kopf, breite)
}

// Die Fußzeile des Ergebnisses kommt aus einer eigenen Kopie, nicht aus dem Puffer des Aufrufers (K-5 mit Fußzeile).
func TestFusszeileAusKopie(t *testing.T) {
	s := kSeite(1200, nil)
	mit := func(off int) *image.RGBA {
		b := kAusschnitt(s, off, kHoehe)
		for y := kHoehe - 20; y < kHoehe; y++ {
			for x := 0; x < breite; x++ {
				b.SetRGBA(x, y, color.RGBA{0, 0, 200, 255})
			}
		}
		return b
	}
	z := Neu(mit(0), Grenzen{})
	n := mit(100)
	haenge(t, z, n, 0, 100)
	vor := z.Bild()
	for i := range n.Pix {
		n.Pix[i] = 9
	}
	if !bytes.Equal(vor.Pix, z.Bild().Pix) {
		t.Fatal("Fußzeile ändert sich mit dem Puffer des Aufrufers")
	}
}

// Zwei große Leerabschnitte: Bei kleinen Versätzen trifft über 260 Zeilen Leerraum auf Leerraum (mehr als die halbe
// Überlappung), aber mit Brüchen; der richtige Versatz passt mit kürzerer Folge, dafür ohne eine Fehlzeile.
func TestWenigsteFehlzeilenStattLaengsterFolge(t *testing.T) {
	s := kSeite(1200, func(y int) bool { return y >= 120 && y < 390 || y >= 420 && y < 700 })
	z := Neu(kAusschnitt(s, 0, kHoehe), Grenzen{})
	haenge(t, z, kAusschnitt(s, 300, kHoehe), 0, 300)
	wieSeite(t, z.Bild(), s, 300+kHoehe, breite)
}

// mitKopf: Ausschnitt der Seite mit festem Kopf (k Zeilen, je Zeile verschieden, in jedem Bild gleich).
func mitKopf(s *image.RGBA, off, h, k int) *image.RGBA {
	b := image.NewRGBA(image.Rect(0, 0, breite, h))
	for y := 0; y < h; y++ {
		for x := 0; x < breite; x++ {
			if y < k {
				b.SetRGBA(x, y, color.RGBA{200, uint8(y * 5), uint8(x), 255})
			} else {
				b.SetRGBA(x, y, s.RGBAAt(x, off+y))
			}
		}
	}
	return b
}

// Kritik K-B1: Leerraum sah im ersten Paar wie eine Fußzeile aus, der zweite Schritt ist größer; die Zeilen bis zum
// Kopf des neuen Bilds kommen aus dem letzten Bild, nicht der feste Kopf in den Körper.
func TestKopfNichtImKoerperBeiSchrumpfenderFusszeile(t *testing.T) {
	const h, k = 200, 30
	s := kSeite(600, func(y int) bool { return y >= 100 && y < 240 })
	for _, erw := range []int{0, 100} {
		z := Neu(mitKopf(s, 0, h, k), Grenzen{})
		haenge(t, z, mitKopf(s, 40, h, k), 0, 40)
		haenge(t, z, mitKopf(s, 140, h, k), erw, 100)
		got := z.Bild()
		if got.Rect.Dy() != 340 {
			t.Fatalf("Höhe %d", got.Rect.Dy())
		}
		wieSeite(t, got.SubImage(image.Rect(0, k, breite, 340)).(*image.RGBA), kAusschnitt(s, k, 340-k), 340-k, breite)
	}
}

// Kritik K-B4: Am Seitenende rollt der letzte Schritt weniger als vermutet; der fehlerfreie Versatz schlägt die der
// Vermutung näheren, die nur über Leerraum zur Hälfte passen.
func TestVermutungAmSeitenende(t *testing.T) {
	const h = 300
	s := kSeite(340, func(y int) bool { return y >= 150 && y < 300 })
	for _, erw := range []int{0, 60, 150} {
		z := Neu(kAusschnitt(s, 0, h), Grenzen{})
		if sch, err := z.Haenge(kAusschnitt(s, 40, h), erw); err != nil || sch.Versatz != 40 {
			t.Errorf("Vermutung %d: %+v, %v (wahr 40)", erw, sch, err)
		}
	}
}

// Kritik K-B6: Eine kurze Überlappung, die zufällig nur Leerraum trifft, schlägt nicht den wahren Versatz mit einer
// gestörten Zeile.
func TestKurzeUeberlappungSchlaegtNichtDenWahren(t *testing.T) {
	const h = 300
	s := kSeite(900, func(y int) bool { return y >= 100 && y < 140 || y >= 260 && y < 300 })
	z := Neu(kAusschnitt(s, 0, h), Grenzen{})
	n := kAusschnitt(s, 100, h)
	for y := 120; y < 125; y++ { // fünf gestörte Zeilen: 2,5 % der Überlappung, noch „gleich gut“
		for x := 0; x < breite; x++ {
			n.SetRGBA(x, y, color.RGBA{1, 2, 3, 255})
		}
	}
	haenge(t, z, n, 0, 100)
}

// Zu weit gerollt auf einer Seite mit Leerzeilen: Verstreute Treffer (Leerzeile auf Leerzeile, 60 % der Zeilen) sind
// keine Überlappung; es zählt die zusammenhängende Folge.
func TestVerstreuteTrefferSindKeineUeberlappung(t *testing.T) {
	s := kSeite(1200, func(y int) bool { return y%10 < 6 })
	z := Neu(kAusschnitt(s, 0, kHoehe), Grenzen{})
	if sch, err := z.Haenge(kAusschnitt(s, 700, kHoehe), 0); !errors.Is(err, ErrKeineUeberlappung) {
		t.Fatalf("%+v, %v", sch, err)
	}
}

// Verify V-1: Wiederholmuster mit spät erscheinendem Kopf — alle Phasen-Versätze verlieren gleich viele Zeilen, also
// entscheidet die Vermutung, nicht die kleinere Überlappung.
func TestWiederholmusterMitSpaetemKopf(t *testing.T) {
	s := seite(16)
	for _, kopf := range []int{8, 20} {
		n := bild(s, 40, false)
		for y := 0; y < kopf; y++ {
			for x := 0; x < breite; x++ {
				n.SetRGBA(x, y, color.RGBA{200, 0, 0, 255})
			}
		}
		z := Neu(bild(s, 0, false), Grenzen{})
		if sch, err := z.Haenge(n, 38); err != nil || sch.Versatz != 40 {
			t.Errorf("Kopf %d: %+v, %v (erwartet 40)", kopf, sch, err)
		}
	}
}

// Verify V-2: großer Schritt über Leerraum mit spät erscheinendem Kopf — der wahre Versatz hat absolut die wenigsten
// Fehlzeilen, auch wenn sie relativ zu seiner kleinen Überlappung viele sind.
func TestGrosserSchrittMitSpaetemKopf(t *testing.T) {
	s := kSeite(1200, func(y int) bool { return y >= 120 && y < 390 || y >= 420 && y < 700 })
	for _, erw := range []int{0, 300} {
		n := kAusschnitt(s, 300, kHoehe)
		for y := 0; y < 40; y++ {
			for x := 0; x < breite; x++ {
				n.SetRGBA(x, y, color.RGBA{200, 0, 0, 255})
			}
		}
		z := Neu(kAusschnitt(s, 0, kHoehe), Grenzen{})
		if sch, err := z.Haenge(n, erw); err != nil || sch.Versatz != 300 {
			t.Errorf("Vermutung %d: %+v, %v (erwartet 300)", erw, sch, err)
		}
	}
}
