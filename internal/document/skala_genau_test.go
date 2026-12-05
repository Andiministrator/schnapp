// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"image"
	"image/color"
	"math/rand/v2"
	"testing"
)

// ADR-0059 Nachtrag 6 Punkt 2: Für ganze Prozent rechnet die Ausgabe in Millionsteln dieselbe Zahl wie vorher
// ((g·p + 50) / 100).
func TestSkalaGanzeProzentWieVorher(t *testing.T) {
	for p := MinSkala; p <= MaxSkala; p++ {
		for _, g := range []int{1, 2, 3, 7, 64, 99, 101, 1000, 2879, 3840, 32767} {
			alt := max(1, (g*p+50)/100)
			if n := skaliereAchse(g, SkalaProzent(p).Millionstel()); n != alt {
				t.Fatalf("g %d, %d %%: %d statt %d", g, p, n, alt)
			}
		}
	}
}

// Text und SkalaAusText sind Umkehrungen; Nullen am Ende fallen weg, 100 % ist der Nullwert.
func TestSkalaText(t *testing.T) {
	for _, f := range []struct {
		m    int
		text string
	}{{1_000_000, "100"}, {500_000, "50"}, {625_000, "62.5"}, {666_500, "66.65"}, {100_001, "10.0001"},
		{4_000_000, "400"}, {123_450, "12.345"}} {
		s := SkalaMillionstel(f.m)
		if s.Text() != f.text {
			t.Errorf("%d: Text %q, erwartet %q", f.m, s.Text(), f.text)
		}
		z, ok := SkalaAusText(f.text, false)
		if !ok || z != s {
			t.Errorf("%q: gelesen %v %v", f.text, z, ok)
		}
	}
	if !SkalaMillionstel(1_000_000).Eins() || SkalaMillionstel(1_000_000) != (Skala{}) {
		t.Error("100 % ist nicht der Nullwert")
	}
	for _, kaputt := range []string{"", ".5", "5.", "-5", "+5", "5e1", "1.23456", "12,5", " 5", "5 ", "0x10",
		"1234567"} {
		if _, ok := SkalaAusText(kaputt, false); ok {
			t.Errorf("%q angenommen", kaputt)
		}
	}
	if _, ok := SkalaAusText("62.5", true); ok {
		t.Error("Nachkommastellen trotz ganz angenommen")
	}
	if s, ok := SkalaAusText("50", true); !ok || s != SkalaProzent(50) {
		t.Errorf("ganz 50: %v %v", s, ok)
	}
}

// SkalaFuer trifft jede Breite bzw. Höhe genau, die andere Achse folgt dem Seitenverhältnis, und unter den passenden
// Werten gilt einer mit den wenigsten Nachkommastellen (zufällige Größen, fester Samen).
func TestSkalaFuerTrifftGenau(t *testing.T) {
	r := rand.New(rand.NewPCG(4, 75))
	for range 3000 {
		g := image.Pt(1+r.IntN(MaxSeite), 1+r.IntN(MaxSeite))
		if r.IntN(3) == 0 {
			g = image.Pt(1+r.IntN(5000), 1+r.IntN(5000))
		}
		senkrecht := r.IntN(2) == 0
		l, a := g.X, g.Y
		if senkrecht {
			l, a = g.Y, g.X
		}
		w := 1 + r.IntN(min(MaxSeite, 4*l))
		s, ok := SkalaFuer(g, w, senkrecht)
		unten, oben := skaliereAchse(l, MinSkala*skalaProzent), skaliereAchse(l, MaxSkala*skalaProzent)
		if !ok {
			if w >= unten && w <= oben {
				t.Fatalf("%v → %d (senkrecht %v): keine Skala, obwohl %d bis %d erlaubt", g, w, senkrecht, unten, oben)
			}
			continue
		}
		if !s.Gueltig() {
			t.Fatalf("%v → %d: ungültige Skala %s", g, w, s.Text())
		}
		m := s.Millionstel()
		// Wenigste Nachkommastellen (Kritik B-7): keine erlaubte Skala mit weniger Stellen trifft beide Achsen.
		for schritt := skalaProzent; schritt > 1 && m%schritt != 0; schritt /= 10 {
			for k := MinSkala * skalaProzent / schritt; k*schritt <= MaxSkala*skalaProzent; k++ {
				if skaliereAchse(l, k*schritt) == w && skaliereAchse(a, k*schritt) == max(1, (w*a*2+l)/(2*l)) {
					t.Fatalf("%v → %d: %s %%, aber %d Millionstel hat weniger Stellen", g, w, s.Text(), k*schritt)
				}
			}
		}
		if got := skaliereAchse(l, m); got != w {
			t.Fatalf("%v → %d (senkrecht %v): %s %% gibt %d", g, w, senkrecht, s.Text(), got)
		}
		soll := max(1, (w*a*2+l)/(2*l))
		if got := skaliereAchse(a, m); got != soll {
			t.Fatalf("%v → %d (senkrecht %v): andere Achse %d statt %d (%s %%)", g, w, senkrecht, got, soll, s.Text())
		}
	}
}

// Die wenigsten Nachkommastellen: 2880 → 1920 ist 66,67 %, nicht 66,6667 %; 200 → 100 ist 50 %; 1366 → 1920 ist
// 140,55 %, weil 140,56 % die Höhe auf 1080 statt 1079 höbe.
func TestSkalaFuerWenigeStellen(t *testing.T) {
	for _, f := range []struct {
		g    image.Point
		w    int
		text string
	}{{image.Pt(2880, 1800), 1920, "66.67"}, {image.Pt(200, 100), 100, "50"}, {image.Pt(3840, 2160), 1920, "50"},
		{image.Pt(1366, 768), 1920, "140.55"}} {
		s, ok := SkalaFuer(f.g, f.w, false)
		if !ok || s.Text() != f.text {
			t.Errorf("%v → %d: %q %v, erwartet %q", f.g, f.w, s.Text(), ok, f.text)
		}
	}
	if _, ok := SkalaFuer(image.Pt(0, 5), 3, false); ok {
		t.Error("leere Größe")
	}
	if _, ok := SkalaFuer(image.Pt(5, 5), 0, false); ok {
		t.Error("Breite 0")
	}
}

// Eine Skala mit Nachkommastellen ist ein Schritt wie jede andere und gilt in Abzug und SetzeAngaben.
func TestSkalaGenauImDokument(t *testing.T) {
	d, err := Neu(image.NewNRGBA(image.Rect(0, 0, 2880, 1800)))
	if err != nil {
		t.Fatal(err)
	}
	s, _ := SkalaFuer(d.Groesse(), 1920, false)
	if err := d.SetzeSkala(s); err != nil {
		t.Fatal(err)
	}
	if a := d.AusgabeGroesse(); a != image.Pt(1920, 1200) {
		t.Errorf("Ausgabe %v", a)
	}
	if a, err := d.Abzug(); err != nil || a.Skala() != s {
		t.Errorf("Abzug %v", a.Skala())
	}
	if err := d.SetzeSkala(SkalaMillionstel(99_999)); err == nil {
		t.Error("9,9999 % angenommen")
	}
	if err := d.SetzeSkala(SkalaMillionstel(4_000_001)); err == nil {
		t.Error("400,0001 % angenommen")
	}
}

// Die kleinste und die größte erlaubte Breite werden getroffen, auch wenn 10 % bzw. 400 % die andere Achse verfehlen
// (Kritik B-3: 7053×7316 → 705 px wich auf 9,99 % aus).
func TestSkalaFuerGrenzbreiten(t *testing.T) {
	for _, g := range []image.Point{{7053, 7316}, {2263, 4928}, {1034, 3480}, {40, 30}, {3, 7}} {
		for _, p := range []int{MinSkala, MaxSkala} {
			w := skaliereAchse(g.X, p*skalaProzent)
			s, ok := SkalaFuer(g, w, false)
			if !ok || !s.Gueltig() || skaliereAchse(g.X, s.Millionstel()) != w {
				t.Errorf("%v → %d (%d %%): %s %v", g, w, p, s.Text(), ok)
			}
		}
	}
}

// Null und Negatives sind nie 100 % (Kritik B-5).
func TestSkalaNullUngueltig(t *testing.T) {
	for _, s := range []Skala{SkalaProzent(0), SkalaMillionstel(0), SkalaMillionstel(-5)} {
		if s.Gueltig() || s.Eins() {
			t.Errorf("%v gültig %v, eins %v", s, s.Gueltig(), s.Eins())
		}
	}
	for _, txt := range []string{"0", "000", "0.0"} {
		if s, ok := SkalaAusText(txt, false); ok && s.Gueltig() {
			t.Errorf("%q gilt als %s", txt, s.Text())
		}
	}
}

// SetzeRand ist ein Rückgängig-Schritt für Zuschnitt und Farbe zusammen (ADR-0059 Nachtrag 6 Punkt 7, Mutant SK70).
func TestSetzeRandEinSchritt(t *testing.T) {
	d, err := Neu(image.NewNRGBA(image.Rect(0, 0, 40, 30)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeRand(image.Rect(-5, -5, 45, 35), color.NRGBA{R: 255, G: 255, B: 255, A: 255}); err != nil {
		t.Fatal(err)
	}
	if err := d.Rueckgaengig(); err != nil {
		t.Fatal(err)
	}
	if d.HatRand() || d.Leinwand().A != 0 || d.KannRueckgaengig() {
		t.Errorf("nach einem Rückgängig: Rand %v, Farbe %v, weiter %v", d.HatRand(), d.Leinwand(), d.KannRueckgaengig())
	}
}
