// SPDX-License-Identifier: GPL-3.0-or-later

package stitch

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

const (
	breite    = 160
	fenster   = 120 // Höhe der Einzelbilder
	kopfZeil  = 10
	fussZeil  = 8
	leiste    = 20 // feste Seitenleiste links (= Band 0 bei 160 px)
	seitenLen = 600
)

// seite ist der lange Inhalt: jede Zeile eindeutig, außer periode > 0 (Zeile y gleich Zeile y%periode).
func seite(periode int) *image.RGBA {
	s := image.NewRGBA(image.Rect(0, 0, breite, seitenLen))
	for y := 0; y < seitenLen; y++ {
		q := y
		if periode > 0 {
			q = y % periode
		}
		for x := 0; x < breite; x++ {
			s.SetRGBA(x, y, color.RGBA{uint8(q*7 + x), uint8(q*13 ^ x), uint8(q / 3), 255})
		}
	}
	return s
}

// bild zeigt die Seite ab Zeile off im Bereich zwischen Kopf und Fußzeile; mit raender gibt es Kopf (rot), Fußzeile
// (blau) und Seitenleiste (grau), sonst nur den Inhalt.
func bild(s *image.RGBA, off int, raender bool) *image.RGBA {
	b := image.NewRGBA(image.Rect(0, 0, breite, fenster))
	k, f := 0, 0
	if raender {
		k, f = kopfZeil, fussZeil
	}
	for y := 0; y < fenster; y++ {
		for x := 0; x < breite; x++ {
			switch {
			case y < k:
				b.SetRGBA(x, y, color.RGBA{200, 0, 0, 255})
			case y >= fenster-f:
				b.SetRGBA(x, y, color.RGBA{0, 0, 200, 255})
			case raender && x < leiste:
				// Feste Seitenleiste mit Verlauf: in jedem Bild gleich, aber zeilenweise verschieden — passt nur, wenn
				// unbewegte Bänder aus dem Abgleich fallen.
				b.SetRGBA(x, y, color.RGBA{uint8(y * 2), 90, uint8(x), 255})
			default:
				b.SetRGBA(x, y, s.RGBAAt(x, off+y-k))
			}
		}
	}
	return b
}

// erwartet baut das richtige Gesamtbild: Kopf, Inhalt bis zum letzten Versatz, Fußzeile.
func erwartet(s *image.RGBA, letzterOff int, raender bool) *image.RGBA {
	k, f := 0, 0
	if raender {
		k, f = kopfZeil, fussZeil
	}
	koerper := letzterOff + fenster - k - f
	out := image.NewRGBA(image.Rect(0, 0, breite, k+koerper+f))
	for y := 0; y < out.Rect.Dy(); y++ {
		for x := 0; x < breite; x++ {
			switch {
			case y < k:
				out.SetRGBA(x, y, color.RGBA{200, 0, 0, 255})
			case y >= k+koerper:
				out.SetRGBA(x, y, color.RGBA{0, 0, 200, 255})
			case raender && x < leiste:
				// Die Leiste wiederholt sich mit jedem angehängten Stück; gleichesBild vergleicht sie nicht.
			default:
				out.SetRGBA(x, y, s.RGBAAt(x, y-k))
			}
		}
	}
	return out
}

func gleichesBild(t *testing.T, got, want *image.RGBA) {
	t.Helper()
	vergleiche(t, got, want, 0)
}

// vergleiche prüft Größe und alle Zeilen ab Spalte ab (Spalten davor: Seitenleiste, nicht verglichen).
func vergleiche(t *testing.T, got, want *image.RGBA, ab int) {
	t.Helper()
	if got.Rect != want.Rect {
		t.Fatalf("Größe %v, erwartet %v", got.Rect, want.Rect)
	}
	for y := 0; y < want.Rect.Dy(); y++ {
		a := got.Pix[y*got.Stride+ab*4 : y*got.Stride+breite*4]
		b := want.Pix[y*want.Stride+ab*4 : y*want.Stride+breite*4]
		if !bytes.Equal(a, b) {
			t.Fatalf("Zeile %d weicht ab", y)
		}
	}
}

// Fester Kopf, feste Fußzeile und feste Seitenleiste erscheinen einmal, der Inhalt lückenlos; Versatz je Schritt.
func TestZusammensetzenMitRaendern(t *testing.T) {
	s := seite(0)
	offs := []int{0, 30, 75, 140, 141}
	z := Neu(bild(s, 0, true), Grenzen{})
	for i := 1; i < len(offs); i++ {
		sch, err := z.Haenge(bild(s, offs[i], true), 0)
		if err != nil {
			t.Fatalf("Schritt %d: %v", i, err)
		}
		if want := offs[i] - offs[i-1]; sch.Versatz != want || sch.Neu != want || sch.Ende {
			t.Fatalf("Schritt %d: %+v, Versatz erwartet %d", i, sch, want)
		}
	}
	// Kopf und Fußzeile über die volle Breite, Inhalt rechts der Leiste.
	got, want := z.Bild(), erwartet(s, offs[len(offs)-1], true)
	vergleiche(t, got, want, leiste)
	for _, y := range []int{0, kopfZeil - 1, got.Rect.Dy() - fussZeil, got.Rect.Dy() - 1} {
		if got.RGBAAt(0, y) != want.RGBAAt(0, y) {
			t.Errorf("Kopf/Fuß in Zeile %d: %v", y, got.RGBAAt(0, y))
		}
	}
	if z.Hoehe() != z.Bild().Rect.Dy() {
		t.Errorf("Hoehe %d, Bild %d", z.Hoehe(), z.Bild().Rect.Dy())
	}
}

// Ohne Ränder: alle Bänder bewegen sich, Kopf und Fuß sind 0.
func TestZusammensetzenOhneRaender(t *testing.T) {
	s := seite(0)
	z := Neu(bild(s, 0, false), Grenzen{})
	for _, off := range []int{50, 100, 180} {
		if _, err := z.Haenge(bild(s, off, false), 0); err != nil {
			t.Fatal(err)
		}
	}
	gleichesBild(t, z.Bild(), erwartet(s, 180, false))
}

// Ein gleiches Bild heißt Ende: nichts angehängt, Höhe bleibt.
func TestEnde(t *testing.T) {
	s := seite(0)
	z := Neu(bild(s, 0, true), Grenzen{})
	if _, err := z.Haenge(bild(s, 40, true), 0); err != nil {
		t.Fatal(err)
	}
	h := z.Hoehe()
	sch, err := z.Haenge(bild(s, 40, true), 0)
	if err != nil || !sch.Ende || sch.Neu != 0 || z.Hoehe() != h {
		t.Fatalf("%+v, %v, Höhe %d statt %d", sch, err, z.Hoehe(), h)
	}
	// Ende schon beim ersten Paar: Ergebnis ist das erste Bild.
	z = Neu(bild(s, 0, true), Grenzen{})
	if sch, err := z.Haenge(bild(s, 0, true), 0); err != nil || !sch.Ende {
		t.Fatalf("%+v, %v", sch, err)
	}
	gleichesBild(t, z.Bild(), bild(s, 0, true))
}

// Zu weit gerollt: keine Überlappung, das bisherige Ergebnis bleibt unverändert.
func TestKeineUeberlappung(t *testing.T) {
	s := seite(0)
	z := Neu(bild(s, 0, true), Grenzen{})
	if _, err := z.Haenge(bild(s, 30, true), 0); err != nil {
		t.Fatal(err)
	}
	vorher := z.Bild()
	// Bereich zwischen Kopf und Fuß: 102 Zeilen; 102-24 = 78 ist der größte erlaubte Versatz.
	if _, err := z.Haenge(bild(s, 30+79, true), 0); !errors.Is(err, ErrKeineUeberlappung) {
		t.Fatalf("Fehler %v", err)
	}
	gleichesBild(t, z.Bild(), vorher)
	// Genau an der Grenze geht es noch.
	if sch, err := z.Haenge(bild(s, 30+78, true), 0); err != nil || sch.Versatz != 78 {
		t.Fatalf("%+v, %v", sch, err)
	}
}

// Sich wiederholender Inhalt: ohne Vermutung der kleinste Versatz, mit Vermutung der ihr nächste.
func TestWiederholungMitVermutung(t *testing.T) {
	s := seite(16)
	z := Neu(bild(s, 0, false), Grenzen{})
	sch, err := z.Haenge(bild(s, 40, false), 0)
	if err != nil || sch.Versatz != 8 {
		t.Fatalf("ohne Vermutung: %+v, %v (erwartet 8)", sch, err)
	}
	z = Neu(bild(s, 0, false), Grenzen{})
	sch, err = z.Haenge(bild(s, 40, false), 38)
	if err != nil || sch.Versatz != 40 {
		t.Fatalf("mit Vermutung 38: %+v, %v (erwartet 40)", sch, err)
	}
}

// Andere Größe wird abgelehnt.
func TestGroesse(t *testing.T) {
	s := seite(0)
	z := Neu(bild(s, 0, true), Grenzen{})
	if _, err := z.Haenge(image.NewRGBA(image.Rect(0, 0, breite, fenster+1)), 0); !errors.Is(err, ErrGroesse) {
		t.Fatalf("Höhe: %v", err)
	}
	if _, err := z.Haenge(image.NewRGBA(image.Rect(0, 0, breite-1, fenster)), 0); !errors.Is(err, ErrGroesse) {
		t.Fatalf("Breite: %v", err)
	}
}

// Grenzen für Höhe und Pixel: über der Grenze ErrZuGross, das Ergebnis bleibt; genau an der Grenze geht es.
func TestGrenzen(t *testing.T) {
	s := seite(0)
	for _, g := range []Grenzen{{Hoehe: fenster + 30}, {Pixel: (fenster + 30) * breite}} {
		z := Neu(bild(s, 0, true), g)
		if _, err := z.Haenge(bild(s, 30, true), 0); err != nil {
			t.Fatalf("%+v genau an der Grenze: %v", g, err)
		}
		vorher := z.Bild()
		if _, err := z.Haenge(bild(s, 31, true), 0); !errors.Is(err, ErrZuGross) {
			t.Fatalf("%+v: %v", g, err)
		}
		gleichesBild(t, z.Bild(), vorher)
	}
}

// Neu kopiert: späteres Ändern des Ausgangsbilds wirkt nicht; Bild vor dem ersten Anhängen ist das erste Bild.
func TestNeuKopiert(t *testing.T) {
	s := seite(0)
	b := bild(s, 0, true)
	z := Neu(b, Grenzen{})
	b.SetRGBA(5, 5, color.RGBA{1, 2, 3, 4})
	gleichesBild(t, z.Bild(), bild(s, 0, true))
	if z.Hoehe() != fenster {
		t.Errorf("Hoehe %d", z.Hoehe())
	}
}

// Ein Bild mit Ursprung ungleich 0,0 (SubImage) wird richtig gelesen.
func TestUrsprung(t *testing.T) {
	s := seite(0)
	gross := image.NewRGBA(image.Rect(0, 0, breite+10, fenster+10))
	b := bild(s, 30, false)
	for y := 0; y < fenster; y++ {
		copy(gross.Pix[(y+10)*gross.Stride+40:], b.Pix[y*b.Stride:y*b.Stride+breite*4])
	}
	z := Neu(bild(s, 0, false), Grenzen{})
	sch, err := z.Haenge(gross.SubImage(image.Rect(10, 10, 10+breite, 10+fenster)), 0)
	if err != nil || sch.Versatz != 30 {
		t.Fatalf("%+v, %v", sch, err)
	}
}

// Die Fußzeile kommt aus dem letzten Bild (etwa „Seite zu Ende“), und eine im letzten Bild geänderte Fußzeile stört
// den Abgleich nicht: die Ränder gelten fest ab dem ersten Paar.
func TestFusszeileAusLetztemBild(t *testing.T) {
	s := seite(0)
	z := Neu(bild(s, 0, true), Grenzen{})
	if _, err := z.Haenge(bild(s, 40, true), 0); err != nil {
		t.Fatal(err)
	}
	letztes := bild(s, 90, true)
	for y := fenster - fussZeil; y < fenster; y++ {
		for x := 0; x < breite; x++ {
			letztes.SetRGBA(x, y, color.RGBA{0, 180, 0, 255})
		}
	}
	sch, err := z.Haenge(letztes, 0)
	if err != nil || sch.Versatz != 50 {
		t.Fatalf("%+v, %v", sch, err)
	}
	got := z.Bild()
	if c := got.RGBAAt(30, got.Rect.Dy()-1); c != (color.RGBA{0, 180, 0, 255}) {
		t.Errorf("Fußzeile %v, erwartet die des letzten Bilds", c)
	}
	if c := got.RGBAAt(30, 0); c != (color.RGBA{200, 0, 0, 255}) {
		t.Errorf("Kopf %v", c)
	}
}
