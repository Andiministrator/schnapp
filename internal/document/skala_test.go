// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"errors"
	"image"
	"testing"
)

// ADR-0059 Nachtrag 3 Punkt 1: SetzeSkala ist ein Rückgängig-Schritt, 100 % ist der Nullwert, außerhalb 10 bis 400
// ein Fehler; Abzug trägt die Skala mit.
func TestSetzeSkala(t *testing.T) {
	d := neu(t, 40, 30)
	if d.Skala() != SkalaProzent(100) || d.AusgabeGroesse() != image.Pt(40, 30) {
		t.Fatalf("Nullwert %d %v", d.Skala(), d.AusgabeGroesse())
	}
	for _, p := range []int{9, 401, -50} {
		if err := d.SetzeSkala(SkalaProzent(p)); err == nil {
			t.Errorf("Skala %d angenommen", p)
		}
	}
	if d.KannRueckgaengig() {
		t.Fatal("abgelehnte Skala ist ein Schritt")
	}
	if err := d.SetzeSkala(SkalaProzent(50)); err != nil {
		t.Fatal(err)
	}
	if d.Skala() != SkalaProzent(50) || d.AusgabeGroesse() != image.Pt(20, 15) {
		t.Errorf("50 %%: %d %v", d.Skala(), d.AusgabeGroesse())
	}
	stand := d.Stand()
	if err := d.SetzeSkala(SkalaProzent(50)); err != nil || d.Stand() != stand {
		t.Errorf("gleiche Skala ist ein Schritt: %v", err)
	}
	a, err := d.Abzug()
	if err != nil || a.Skala() != SkalaProzent(50) {
		t.Errorf("Abzug %v %v", a, err)
	}
	if err := d.Rueckgaengig(); err != nil || d.Skala() != SkalaProzent(100) {
		t.Errorf("Rückgängig: %d %v", d.Skala(), err)
	}
	if err := d.Wiederholen(); err != nil || d.Skala() != SkalaProzent(50) {
		t.Errorf("Wiederholen: %d %v", d.Skala(), err)
	}
	if err := d.SetzeSkala(SkalaProzent(100)); err != nil || !d.skala.Eins() {
		t.Errorf("100 %% nicht als Nullwert: %d %v", d.skala, err)
	}
	// Während eines Zugs nicht.
	if _, err := d.Hinzufuegen(Kasten{Bereich: R(Pt(1, 1), Pt(5, 5))}); err != nil {
		t.Fatal(err)
	}
	if err := d.BeginneZug(d.Objekte()[0].Kennung()); err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeSkala(SkalaProzent(25)); !errors.Is(err, ErrZugLaeuft) {
		t.Errorf("im Zug: %v", err)
	}
}

// AusgabeGroesseVon rundet je Achse, hält mindestens 1 Pixel und verkleinert über den Grenzen unter Erhalt des
// Seitenverhältnisses.
func TestAusgabeGroesseVon(t *testing.T) {
	for _, f := range []struct {
		g    image.Point
		p    int
		soll image.Point
	}{
		{image.Pt(1920, 1080), 50, image.Pt(960, 540)},
		{image.Pt(1920, 1080), 33, image.Pt(634, 356)},
		{image.Pt(1920, 1080), 67, image.Pt(1286, 724)},
		{image.Pt(3, 3), 10, image.Pt(1, 1)},
		{image.Pt(101, 3), 50, image.Pt(51, 2)}, // 50,5 rundet auf, 1,5 ebenso
		{image.Pt(1, 1), 400, image.Pt(4, 4)},
		{image.Pt(100, 100), 100, image.Pt(100, 100)},
		{image.Pt(MaxSeite, 10), 200, image.Pt(MaxSeite, 10)},
		{image.Pt(50, 50), 29, image.Pt(15, 15)}, // 14,5: Halbe aufwärts, ganzzahlig (F-1233)
		{image.Pt(150, 2), 33, image.Pt(50, 1)},  // 49,5 → 50; 0,66 → 1
	} {
		if got := AusgabeGroesseVon(f.g, SkalaProzent(f.p)); got != f.soll {
			t.Errorf("%v · %d %% = %v, erwartet %v", f.g, f.p, got, f.soll)
		}
	}
	// Über MaxPixel: auf die Grenze, Seitenverhältnis bleibt (ungefähr).
	g := image.Pt(16000, 9000)
	a := AusgabeGroesseVon(g, SkalaProzent(400))
	if a.X > MaxSeite || a.Y > MaxSeite || a.X*a.Y > MaxPixel {
		t.Errorf("über den Grenzen: %v", a)
	}
	if r := float64(a.X) / float64(a.Y); r < 16.0/9-0.01 || r > 16.0/9+0.01 {
		t.Errorf("Seitenverhältnis %v", r)
	}
	if a.X*a.Y < MaxPixel*99/100 {
		t.Errorf("zu stark verkleinert: %v", a)
	}
	// Knapp unter der Grenze gerechnet, nach dem Runden darüber (F-1233): auch dann höchstens MaxPixel.
	for _, f := range []struct {
		g image.Point
		p int
	}{{image.Pt(24879, 10577), 101}, {image.Pt(8471, 31063), 101}} {
		if a := AusgabeGroesseVon(f.g, SkalaProzent(f.p)); a.X*a.Y > MaxPixel || a.X > MaxSeite || a.Y > MaxSeite || a.X*a.Y < MaxPixel*99/100 {
			t.Errorf("%v · %d %%: %v (Fläche %d)", f.g, f.p, a, a.X*a.Y)
		}
	}
	// Alle Skalen und viele Größen: nie über den Grenzen, mindestens 1 Pixel.
	for p := MinSkala; p <= MaxSkala; p += 7 {
		for _, g := range []image.Point{{1, 1}, {7, 3}, {1920, 1080}, {MaxSeite, 1}, {MaxSeite, MaxPixel / MaxSeite}} {
			a := AusgabeGroesseVon(g, SkalaProzent(p))
			if a.X < 1 || a.Y < 1 || a.X > MaxSeite || a.Y > MaxSeite || a.X*a.Y > MaxPixel {
				t.Errorf("%v · %d %%: %v", g, p, a)
			}
		}
	}
}

// AusgabeFaktor ist die wirksame Skala in der Breite (PDF und Drucken rechnen damit die Auflösung).
func TestAusgabeFaktor(t *testing.T) {
	d := neu(t, 200, 100)
	if d.AusgabeFaktor() != 1 {
		t.Errorf("100 %%: %v", d.AusgabeFaktor())
	}
	if err := d.SetzeSkala(SkalaProzent(25)); err != nil {
		t.Fatal(err)
	}
	if d.AusgabeFaktor() != 0.25 {
		t.Errorf("25 %%: %v", d.AusgabeFaktor())
	}
}

// SetzeAngaben setzt die Skala, prüft sie und nimmt sie mit Rückgängig zurück (Rettungskopie).
func TestSetzeAngabenSkala(t *testing.T) {
	d := neu(t, 40, 30)
	if err := d.SetzeAngaben(nil, d.Zuschnitt(), nil, d.Kante(), d.Leinwand(), SkalaProzent(500), Bildeffekte{}); err == nil {
		t.Error("Skala 500 angenommen")
	}
	if err := d.SetzeAngaben(nil, d.Zuschnitt(), nil, d.Kante(), d.Leinwand(), SkalaProzent(67), Bildeffekte{}); err != nil || d.Skala() != SkalaProzent(67) {
		t.Fatalf("Skala %d, %v", d.Skala(), err)
	}
	if err := d.Rueckgaengig(); err != nil || d.Skala() != SkalaProzent(100) {
		t.Errorf("Rückgängig: %d %v", d.Skala(), err)
	}
}
