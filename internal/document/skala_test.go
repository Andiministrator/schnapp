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
	if d.Skala() != 100 || d.AusgabeGroesse() != image.Pt(40, 30) {
		t.Fatalf("Nullwert %d %v", d.Skala(), d.AusgabeGroesse())
	}
	for _, p := range []int{9, 401, -50} {
		if err := d.SetzeSkala(p); err == nil {
			t.Errorf("Skala %d angenommen", p)
		}
	}
	if d.KannRueckgaengig() {
		t.Fatal("abgelehnte Skala ist ein Schritt")
	}
	if err := d.SetzeSkala(50); err != nil {
		t.Fatal(err)
	}
	if d.Skala() != 50 || d.AusgabeGroesse() != image.Pt(20, 15) {
		t.Errorf("50 %%: %d %v", d.Skala(), d.AusgabeGroesse())
	}
	stand := d.Stand()
	if err := d.SetzeSkala(50); err != nil || d.Stand() != stand {
		t.Errorf("gleiche Skala ist ein Schritt: %v", err)
	}
	a, err := d.Abzug()
	if err != nil || a.Skala() != 50 {
		t.Errorf("Abzug %v %v", a, err)
	}
	if err := d.Rueckgaengig(); err != nil || d.Skala() != 100 {
		t.Errorf("Rückgängig: %d %v", d.Skala(), err)
	}
	if err := d.Wiederholen(); err != nil || d.Skala() != 50 {
		t.Errorf("Wiederholen: %d %v", d.Skala(), err)
	}
	if err := d.SetzeSkala(100); err != nil || d.skala != 0 {
		t.Errorf("100 %% nicht als Nullwert: %d %v", d.skala, err)
	}
	// Während eines Zugs nicht.
	if _, err := d.Hinzufuegen(Kasten{Bereich: R(Pt(1, 1), Pt(5, 5))}); err != nil {
		t.Fatal(err)
	}
	if err := d.BeginneZug(d.Objekte()[0].Kennung()); err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeSkala(25); !errors.Is(err, ErrZugLaeuft) {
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
	} {
		if got := AusgabeGroesseVon(f.g, f.p); got != f.soll {
			t.Errorf("%v · %d %% = %v, erwartet %v", f.g, f.p, got, f.soll)
		}
	}
	// Über MaxPixel: auf die Grenze, Seitenverhältnis bleibt (ungefähr).
	g := image.Pt(16000, 9000)
	a := AusgabeGroesseVon(g, 400)
	if a.X > MaxSeite || a.Y > MaxSeite || a.X*a.Y > MaxPixel {
		t.Errorf("über den Grenzen: %v", a)
	}
	if r := float64(a.X) / float64(a.Y); r < 16.0/9-0.01 || r > 16.0/9+0.01 {
		t.Errorf("Seitenverhältnis %v", r)
	}
	if a.X*a.Y < MaxPixel*99/100 {
		t.Errorf("zu stark verkleinert: %v", a)
	}
}
