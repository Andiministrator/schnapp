// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"
)

var weiss = color.NRGBA{255, 255, 255, 255}

// ADR-0059 Punkt 1: Der Zuschnitt darf über das Original hinausreichen; die Abbildung setzt sich fort, der Rand trägt
// die Leinwandfarbe (Nullwert durchsichtig), das Original bleibt unverändert.
func TestRandAnsicht(t *testing.T) {
	d := neu(t, 40, 30)
	if d.HatRand() {
		t.Fatal("Rand ohne Zuschnitt")
	}
	if err := d.SetzeZuschnitt(image.Rect(-5, -3, 45, 30)); err != nil {
		t.Fatal(err)
	}
	if !d.HatRand() || d.Groesse() != image.Pt(50, 33) {
		t.Fatalf("Rand %v, Größe %v", d.HatRand(), d.Groesse())
	}
	if p := d.ZuAnsicht(Pt(0, 0)); p != Pt(5, 3) {
		t.Errorf("ZuAnsicht(0,0) = %v", p)
	}
	if p := d.ZuOriginal(Pt(0, 0)); p != Pt(-5, -3) {
		t.Errorf("ZuOriginal(0,0) = %v", p)
	}
	b := d.Ansichtsbild()
	if c := b.NRGBAAt(0, 0); c != (color.NRGBA{}) {
		t.Errorf("durchsichtiger Rand: %v", c)
	}
	if c := b.NRGBAAt(5+12, 3+7); c != (color.NRGBA{12, 7, 7, 255}) {
		t.Errorf("Bild im Rand verschoben: %v", c)
	}
	if err := d.SetzeLeinwand(weiss); err != nil {
		t.Fatal(err)
	}
	b = d.Ansichtsbild()
	for _, p := range []image.Point{{0, 0}, {4, 20}, {49, 32}, {45, 2}, {20, 2}} {
		if c := b.NRGBAAt(p.X, p.Y); c != weiss {
			t.Errorf("Rand bei %v: %v", p, c)
		}
	}
	if c := b.NRGBAAt(5, 3); c != (color.NRGBA{0, 0, 7, 255}) {
		t.Errorf("erstes Bildpixel: %v", c)
	}
	if o := d.Original(); o.Rect != image.Rect(0, 0, 40, 30) {
		t.Errorf("Original verändert: %v", o.Rect)
	}
}

// ADR-0059 Punkt 1: Grenzen des Rands — schneidet das Original, Ansicht höchstens so groß wie ein Original.
func TestRandGrenzen(t *testing.T) {
	d := neu(t, 40, 30)
	for name, z := range map[string]image.Rectangle{
		"trifft nicht":       image.Rect(40, 0, 60, 30),
		"berührt nur":        image.Rect(-10, -10, 0, 0),
		"zu weit links":      image.Rect(-MaxSeite-1, 0, 10, 10),
		"zu weit unten":      image.Rect(0, 0, 10, 30+MaxSeite+1),
		"Ansicht zu breit":   image.Rect(-MaxSeite, 0, 40, 30),
		"Ansicht zu groß":    image.Rect(-MaxSeite/2, -MaxSeite/2, MaxSeite/2, MaxSeite/2),
		"riesige Koordinate": image.Rect(-1<<62, 0, 10, 10),
	} {
		if err := d.SetzeZuschnitt(z); err == nil {
			t.Errorf("%s: %v angenommen", name, z)
		}
	}
	if d.KannRueckgaengig() {
		t.Error("abgelehnter Zuschnitt im Verlauf")
	}
	// Ein Zuschnitt neben dem Bild sagt, warum (nicht nur „ohne Pixel des Bilds“).
	if err := d.SetzeZuschnitt(image.Rect(40, 0, 60, 30)); err == nil || !strings.Contains(err.Error(), "trifft das Bild") {
		t.Errorf("neben dem Bild: %v", err)
	}
	// Die Begrenzung der Koordinaten meldet sich mit eigenem Text, bevor eine Größe gerechnet wird.
	if err := d.SetzeZuschnitt(image.Rect(-MaxSeite-1, 0, 10, 10)); err == nil || !strings.Contains(err.Error(), "zu weit") {
		t.Errorf("zu weit links: %v", err)
	}
	// Die Ansicht meldet sich vor der Vollansicht (deren Grenze die der Ansicht einschließt).
	if err := d.SetzeZuschnitt(image.Rect(-MaxSeite, 0, 40, 30)); err == nil || !strings.Contains(err.Error(), ": Ansicht ") {
		t.Errorf("Ansicht zu breit: %v", err)
	}
	// Genau an der Grenze: MaxSeite breit geht.
	if err := d.SetzeZuschnitt(image.Rect(-(MaxSeite - 40), 0, 40, 30)); err != nil {
		t.Errorf("Ansicht genau MaxSeite breit: %v", err)
	}
}

// ADR-0059 Punkt 2: Leinwandfarbe als Rückgängig-Schritt; dieselbe Farbe ist kein Schritt, jedes Alpha 0 ist eine.
func TestSetzeLeinwand(t *testing.T) {
	d := neu(t, 20, 20)
	if err := d.SetzeLeinwand(color.NRGBA{9, 9, 9, 0}); err != nil || d.KannRueckgaengig() {
		t.Fatalf("durchsichtig ist schon gesetzt: %v, Schritt %v", err, d.KannRueckgaengig())
	}
	if err := d.SetzeLeinwand(weiss); err != nil || d.Leinwand() != weiss {
		t.Fatal(err)
	}
	if err := d.SetzeLeinwand(weiss); err != nil {
		t.Fatal(err)
	}
	if err := d.Rueckgaengig(); err != nil || d.Leinwand() != (color.NRGBA{}) || d.KannRueckgaengig() {
		t.Errorf("Rückgängig: %v, %v", err, d.Leinwand())
	}
	if err := d.Wiederholen(); err != nil || d.Leinwand() != weiss {
		t.Errorf("Wiederholen: %v, %v", err, d.Leinwand())
	}
	id, err := d.Hinzufuegen(Kasten{Bereich: R(Pt(1, 1), Pt(5, 5)), Strich: rot})
	if err != nil {
		t.Fatal(err)
	}
	if err := d.BeginneZug(id); err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeLeinwand(color.NRGBA{A: 255}); err != ErrZugLaeuft {
		t.Errorf("im Zug: %v", err)
	}
}

// ADR-0059 Punkt 3: MitRand erweitert nur Seiten am Rand des Originals oder mit Rand; eine weggeschnittene bleibt.
func TestMitRand(t *testing.T) {
	d := neu(t, 40, 30)
	if z, ok := d.MitRand(4); !ok || z != image.Rect(-4, -4, 44, 34) {
		t.Errorf("ganzes Bild: %v %v", z, ok)
	}
	if err := d.SetzeZuschnitt(image.Rect(5, -2, 40, 25)); err != nil {
		t.Fatal(err)
	}
	// links weggeschnitten, oben schon Rand, rechts am Rand, unten weggeschnitten
	if z, ok := d.MitRand(4); !ok || z != image.Rect(5, -6, 44, 25) {
		t.Errorf("gemischt: %v %v", z, ok)
	}
	if err := d.SetzeZuschnitt(image.Rect(1, 1, 39, 29)); err != nil {
		t.Fatal(err)
	}
	if _, ok := d.MitRand(4); ok {
		t.Error("alle Seiten weggeschnitten, trotzdem Rand")
	}
	d2 := neu(t, 40, 30)
	if _, ok := d2.MitRand(0); ok {
		t.Error("Schritt 0 angenommen")
	}
	if _, ok := d2.MitRand(MaxSeite / 2); ok {
		t.Error("über MaxSeite angenommen")
	}
}

// Raender und VollRaender liegen genau außerhalb des Originals, auch mit Streifen.
func TestRaender(t *testing.T) {
	d := neu(t, 40, 30)
	if r := d.Raender(); r != nil {
		t.Errorf("ohne Rand: %v", r)
	}
	if err := d.SetzeStreifen([]Streifen{{Zeilen: false, Von: 10, Bis: 20}}); err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeZuschnitt(image.Rect(-3, -2, 45, 30)); err != nil {
		t.Fatal(err)
	}
	// Ansicht: 48 − 10 = 38 breit, 32 hoch; links 3, rechts 5, oben 2, unten 0
	soll := []image.Rectangle{image.Rect(0, 0, 3, 32), image.Rect(33, 0, 38, 32), image.Rect(3, 0, 33, 2)}
	if r := d.Raender(); !slices.Equal(r, soll) {
		t.Errorf("Raender %v, soll %v", r, soll)
	}
	if err := d.SetzeLeinwand(weiss); err != nil {
		t.Fatal(err)
	}
	b := d.Ansichtsbild()
	for y := 0; y < b.Rect.Dy(); y++ {
		for x := 0; x < b.Rect.Dx(); x++ {
			imRand := false
			for _, r := range soll {
				imRand = imRand || image.Pt(x, y).In(r)
			}
			if c := b.NRGBAAt(x, y); (c == weiss) != imRand {
				t.Fatalf("(%d,%d): %v, im Rand %v", x, y, c, imRand)
			}
		}
	}
	// Vollansicht: der Zuschnitt schneidet nichts ab, sie ist die Ansicht selbst.
	if d.VollGroesse() != d.Groesse() || d.VollVersatz() != (image.Point{}) || !slices.Equal(d.VollRaender(), soll) {
		t.Errorf("Vollansicht %v %v %v", d.VollGroesse(), d.VollVersatz(), d.VollRaender())
	}
}

// ADR-0059 Punkt 3: Die Vollansicht (Zuschneiden) zeigt Original und Zuschnitt; die Ansicht liegt bei VollVersatz.
func TestVollansichtMitRand(t *testing.T) {
	d := neu(t, 40, 30)
	if err := d.SetzeZuschnitt(image.Rect(10, -6, 50, 20)); err != nil { // links geschnitten, oben und rechts Rand
		t.Fatal(err)
	}
	if g := d.VollGroesse(); g != image.Pt(50, 36) {
		t.Errorf("VollGroesse %v", g)
	}
	if v := d.VollVersatz(); v != image.Pt(10, 0) {
		t.Errorf("VollVersatz %v", v)
	}
	if p := d.VollZuOriginal(Pt(0, 0)); p != Pt(0, -6) {
		t.Errorf("VollZuOriginal %v", p)
	}
	soll := []image.Rectangle{image.Rect(40, 0, 50, 36), image.Rect(0, 0, 40, 6)}
	if r := d.VollRaender(); !slices.Equal(r, soll) {
		t.Errorf("VollRaender %v", r)
	}
	if r := d.LeinwandRahmen(); r != image.Rect(0, -6, 50, 30) {
		t.Errorf("LeinwandRahmen %v", r)
	}
}

// ADR-0059 Punkt 5: Schwärzen bleibt am Original, auch wenn der Bereich in den Rand reicht.
func TestSchwaerzenImRand(t *testing.T) {
	d := neu(t, 40, 30)
	if err := d.SetzeZuschnitt(image.Rect(-10, -10, 50, 40)); err != nil {
		t.Fatal(err)
	}
	r, err := d.PruefeSchwaerzung(image.Rect(-8, -8, 12, 12), Schwaerzung{Farbe: color.NRGBA{A: 255}})
	if err != nil || r != image.Rect(0, 0, 12, 12) {
		t.Errorf("Bereich %v, %v", r, err)
	}
	if err := d.Schwaerzen(image.Rect(-8, -8, 12, 12), Schwaerzung{Farbe: color.NRGBA{A: 255}}); err != nil {
		t.Fatal(err)
	}
	b := d.Ansichtsbild()
	if c := b.NRGBAAt(5, 5); c != (color.NRGBA{}) {
		t.Errorf("Rand geschwärzt: %v", c)
	}
	if c := b.NRGBAAt(15, 15); c != (color.NRGBA{A: 255}) {
		t.Errorf("Bild nicht geschwärzt: %v", c)
	}
}

// ADR-0059 Punkt 5: Die Lupe zeigt im Rand die Leinwandfarbe, bei durchsichtiger nichts.
func TestLupeImRand(t *testing.T) {
	d := neu(t, 40, 30)
	if err := d.SetzeZuschnitt(image.Rect(-10, 0, 40, 30)); err != nil {
		t.Fatal(err)
	}
	l := Lupe{Quelle: R(Pt(-8, 2), Pt(2, 12)), Ziel: R(Pt(10, 2), Pt(30, 22)), Strich: rot}
	if px := d.LupenQuelle(l).ansichtspixel(0, 3); px != nil {
		t.Errorf("durchsichtiger Rand: %v", px)
	}
	if err := d.SetzeLeinwand(weiss); err != nil {
		t.Fatal(err)
	}
	q := d.LupenQuelle(l)
	if px := q.ansichtspixel(0, 3); !slices.Equal(px, []byte{255, 255, 255, 255}) {
		t.Errorf("weißer Rand: %v", px)
	}
	if px := q.ansichtspixel(11, 3); !slices.Equal(px, []byte{1, 3, 7, 255}) {
		t.Errorf("Bild: %v", px)
	}
}

// ADR-0059 Punkt 6: Abzug und SetzeAngaben tragen die Leinwandfarbe.
func TestLeinwandAbzugUndAngaben(t *testing.T) {
	d := neu(t, 40, 30)
	if err := d.SetzeZuschnitt(image.Rect(-4, -4, 44, 34)); err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeLeinwand(weiss); err != nil {
		t.Fatal(err)
	}
	a, err := d.Abzug()
	if err != nil || a.Leinwand() != weiss || a.Zuschnitt() != d.Zuschnitt() {
		t.Fatalf("Abzug %v %v", a.Leinwand(), err)
	}
	e := neu(t, 40, 30)
	schwarz := color.NRGBA{A: 255}
	if err := e.SetzeAngaben(nil, image.Rect(-2, 0, 40, 30), nil, KanteWelle, schwarz, Skala{}, Bildeffekte{}); err != nil {
		t.Fatal(err)
	}
	if e.Leinwand() != schwarz || e.Zuschnitt() != image.Rect(-2, 0, 40, 30) {
		t.Errorf("SetzeAngaben: %v %v", e.Leinwand(), e.Zuschnitt())
	}
	if err := e.Rueckgaengig(); err != nil || e.Leinwand() != (color.NRGBA{}) || e.HatRand() {
		t.Errorf("Rückgängig: %v %v", e.Leinwand(), err)
	}
}

// Kritik K-3 (F-1219): Streifen dürfen mit Rand nicht das ganze Original herausnehmen; BildInAnsicht ist der
// Bildanteil der Ansicht.
func TestRandOhneBildAbgelehnt(t *testing.T) {
	d := neu(t, 40, 30)
	if err := d.SetzeZuschnitt(image.Rect(-10, -5, 50, 30)); err != nil {
		t.Fatal(err)
	}
	if b := d.BildInAnsicht(); b != image.Rect(10, 5, 50, 35) {
		t.Errorf("BildInAnsicht %v", b)
	}
	for name, st := range map[string][]Streifen{
		"alle Spalten": {{Von: 0, Bis: 40}},
		"alle Zeilen":  {{Zeilen: true, Von: 0, Bis: 30}},
		"zwei Stücke":  {{Von: 0, Bis: 20}, {Von: 20, Bis: 40}},
	} {
		if err := d.SetzeStreifen(st); err == nil || !strings.Contains(err.Error(), "ohne Pixel des Bilds") {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := d.SetzeStreifen([]Streifen{{Von: 0, Bis: 39}}); err != nil {
		t.Errorf("eine Spalte bleibt: %v", err)
	}
	if b := d.BildInAnsicht(); b != image.Rect(10, 5, 11, 35) {
		t.Errorf("BildInAnsicht mit Streifen %v", b)
	}
}

// Prüfung 0d0ac9e V-3/V-5 (F-1227, F-1229): BildInAnsicht mit Rand unten und rechts; die Vollansicht über eine Ecke
// bleibt in den Grenzen eines Originals.
func TestBildInAnsichtUndVollansichtGrenze(t *testing.T) {
	d := neu(t, 40, 30)
	if err := d.SetzeZuschnitt(image.Rect(5, 2, 47, 39)); err != nil { // rechts 7, unten 9 Rand
		t.Fatal(err)
	}
	if b := d.BildInAnsicht(); b != image.Rect(0, 0, 35, 28) {
		t.Errorf("BildInAnsicht %v", b)
	}
	e := neu(t, 16384, 4)
	// Ansicht 16384×16384 (gültig), Vollansicht 32767×16384 — zu groß
	if err := e.SetzeZuschnitt(image.Rect(16383, 0, 32767, 16384)); err == nil || !strings.Contains(err.Error(), "Vollansicht") {
		t.Errorf("Vollansicht über die Ecke: %v", err)
	}
}
