// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"testing"
)

// Gedankenblase (ADR-0051 Nachtrag 3, Karte #408).

// streckenKreuzen meldet, ob sich die Strecken ab und cd echt schneiden (nicht nur an Endpunkten berühren).
func streckenKreuzen(a, b, c, d Punkt) bool {
	kreuz := func(o, p, q Punkt) float64 { return (p.X-o.X)*(q.Y-o.Y) - (p.Y-o.Y)*(q.X-o.X) }
	d1, d2 := kreuz(c, d, a), kreuz(c, d, b)
	d3, d4 := kreuz(a, b, c), kreuz(a, b, d)
	return ((d1 > 0 && d2 < 0) || (d1 < 0 && d2 > 0)) && ((d3 > 0 && d4 < 0) || (d3 < 0 && d4 > 0))
}

// Für viele Schilder (schmal, hoch, winzig, riesig): der Umriss ist ein einfaches Vieleck im Uhrzeigersinn, schließt
// die Tinte ein, sein Rahmen ist Grenzen, die Punktzahl bleibt gedeckelt, und die konvexen Teile decken genau seine
// Fläche (Stichproben).
func TestWolkeUmriss(t *testing.T) {
	zufall := rand.New(rand.NewPCG(4, 8))
	faelle := []struct{ b, h, grad float64 }{{60, 25, 20}, {400, 25, 20}, {30, 200, 20}, {5, 5, 20}, {10, 26, 20},
		{3000, 40, 30}, {8000, 8000, 1000}, {1, 1, 0.5},
		{886.0049055542659, 676.8145664003478, 4.5}} // der letzte braucht einen Wachstumsschritt der Ellipse (WK1)
	for range 40 {
		faelle = append(faelle, struct{ b, h, grad float64 }{10 + zufall.Float64()*600, 10 + zufall.Float64()*300,
			4 + zufall.Float64()*60})
	}
	for _, f := range faelle {
		g := Rechteck{Min: Pt(100, 50), Max: Pt(100+f.b, 50+f.h)}
		w := rechneWolke(g, f.grad)
		u := w.umriss
		n := len(u)
		if n > 4*wolkeViertelMax*wolkeBogenMax || n < 16 {
			t.Errorf("%v: %d Punkte", f, n)
		}
		if flaeche(u) <= 0 { // flaeche ist im Uhrzeigersinn auf dem Bildschirm positiv (wie die Ellipse)
			if e := EllipsenUmriss(g); flaeche(e) > 0 {
				t.Errorf("%v: Umlaufsinn verkehrt", f)
			}
		}
		for i := range n {
			for j := i + 2; j < n; j++ {
				if i == 0 && j == n-1 {
					continue
				}
				if streckenKreuzen(u[i], u[(i+1)%n], u[j], u[(j+1)%n]) {
					t.Fatalf("%v: Umriss schneidet sich (Kanten %d und %d)", f, i, j)
				}
			}
		}
		d := TextInnenabstand * f.grad
		for _, e := range []Punkt{g.Min.Plus(Pt(d, d)), Pt(g.Max.X-d, g.Min.Y+d), g.Max.Minus(Pt(d, d)), Pt(g.Min.X+d, g.Max.Y-d)} {
			if !imVieleck(u, e) || !imVieleck(w.teile[0], e) { // auch im Vieleck der Bogenmitten (Nachtrag 3 Punkt 2)
				t.Errorf("%v: Ecke der Tinte %v nicht in der Wolke bzw. im Vieleck der Mitten", f, e)
			}
		}
		// Seitenverhältnis gedeckelt (wolkeFlach, wolkeSchmal): lange Zeile nicht als Wurst, ein Zeichen nicht als Turm.
		if f.b == 400 && f.h == 25 && w.rahmen.Hoehe() < 0.3*w.rahmen.Breite() {
			t.Errorf("%v: zu flach %v", f, w.rahmen)
		}
		if f.b == 10 && f.h == 26 && w.rahmen.Breite() < 0.8*w.rahmen.Hoehe() {
			t.Errorf("%v: zu schmal %v", f, w.rahmen)
		}
		r := Rechteck{Min: u[0], Max: u[0]}
		for _, p := range u {
			r = r.Vereint(Rechteck{Min: p, Max: p})
		}
		if r != w.rahmen {
			t.Errorf("%v: Rahmen %v statt %v", f, w.rahmen, r)
		}
		for _, teil := range w.teile {
			if !konvex(teil) {
				t.Fatalf("%v: Teil nicht konvex: %v", f, teil)
			}
		}
		for range 400 {
			p := Pt(r.Min.X+zufall.Float64()*r.Breite(), r.Min.Y+zufall.Float64()*r.Hoehe())
			if abstandZumUmriss(u, p) < 1e-6*math.Max(1, f.grad) {
				continue
			}
			inTeil := false
			for _, teil := range w.teile {
				if imVieleck(teil, p) {
					inTeil = true
					break
				}
			}
			if inTeil != imVieleck(u, p) {
				t.Fatalf("%v: %v im Umriss %v, in den Teilen %v", f, p, imVieleck(u, p), inTeil)
			}
		}
	}
}

// konvex meldet, ob das Vieleck v konvex ist (alle Kreuzprodukte gleichen Vorzeichens, Nullen erlaubt).
func konvex(v []Punkt) bool {
	pos, neg := false, false
	for i := range v {
		a, b, c := v[i], v[(i+1)%len(v)], v[(i+2)%len(v)]
		k := (b.X-a.X)*(c.Y-b.Y) - (b.Y-a.Y)*(c.X-b.X)
		scale := math.Max(1, b.Minus(a).Laenge()*c.Minus(b).Laenge())
		switch {
		case k > 1e-9*scale:
			pos = true
		case k < -1e-9*scale:
			neg = true
		}
	}
	return !(pos && neg)
}

// Die Kreise der Spitze: weit weg drei, kleiner werdend, der letzte mit der Mitte auf der Spitze, frei vom Körper und
// voneinander; näher zwei, einer, im Körper keiner; kein Dreieck, aber SpitzeGezeichnet (ADR-0051 Nachtrag 3 Punkt 3).
func TestGedankenKreise(t *testing.T) {
	tx := Text{Ort: Pt(200, 200), Inhalt: "Hallo Welt\nzweite", Schriftgrad: 20, Blasenform: BlaseWolke}
	sch := tx.schild()
	m := sch.Min.Plus(sch.Max).Mal(0.5)
	for w := 0.0; w < 2*math.Pi; w += math.Pi / 5 {
		sp := m.Plus(Pt(math.Cos(w)*300, math.Sin(w)*300))
		tx.Spitze = &sp
		if _, _, _, ok := tx.Spitzendreieck(); ok {
			t.Fatal("Gedankenblase mit Dreieck")
		}
		kreise, umrisse := tx.Gedankenkreise()
		if len(kreise) != 3 || len(umrisse) != 3 || !tx.SpitzeGezeichnet() {
			t.Fatalf("Winkel %.2f: %d Kreise", w, len(kreise))
		}
		// Weit weg (300 px bei Grad 20) wachsen die Radien aufs Doppelte: 0,45 · 20 · 2 = 18.
		if math.Abs(kreise[0].Radius-18) > 1e-9 {
			t.Errorf("größter Kreis %.2f statt 18", kreise[0].Radius)
		}
		if kreise[2].Mitte != sp {
			t.Errorf("letzter Kreis nicht auf der Spitze: %v", kreise[2].Mitte)
		}
		u := Blasenkoerper(tx)
		for i, k := range kreise {
			if i > 0 && !(k.Radius < kreise[i-1].Radius) {
				t.Errorf("Radien wachsen: %v", kreise)
			}
			if i > 0 && k.Mitte.Minus(kreise[i-1].Mitte).Laenge() < k.Radius+kreise[i-1].Radius {
				t.Errorf("Kreise überlappen: %v", kreise)
			}
			if imVieleck(u, k.Mitte) || abstandZumUmriss(u, k.Mitte) < k.Radius {
				t.Errorf("Kreis %d berührt den Körper", i)
			}
			if tx.Huelle().Vereint(k.Rahmen()) != tx.Huelle() {
				t.Errorf("Hülle %v ohne Kreis %v", tx.Huelle(), k.Rahmen())
			}
			if !tx.ImGedankenkreis(k.Mitte, 0) {
				t.Error("Treffer im Kreis")
			}
		}
		if n := BlasenPunkte(tx); n != len(u)+len(umrisse[0])+len(umrisse[1])+len(umrisse[2]) {
			t.Errorf("BlasenPunkte %d", n)
		}
	}
	// Jeder Kreis hält zum ganzen Umriss mindestens eine halbe Lücke (0,075 Grad = 1,5 px), in jeder Richtung und
	// jedem Abstand, auch wo der Strahl in einer Fuge austritt.
	for w := 0.0; w < 2*math.Pi; w += math.Pi / 90 {
		for _, l := range []float64{60, 75, 90, 120, 200} {
			sp := m.Plus(Pt(math.Cos(w)*l*1.6, math.Sin(w)*l))
			tx.Spitze = &sp
			u := Blasenkoerper(tx)
			kreise, _ := tx.Gedankenkreise()
			for _, k := range kreise {
				if a := abstandZumUmriss(u, k.Mitte); a < k.Radius+1.5-1e-9 {
					t.Fatalf("Winkel %.3f, Weg %.0f: Kreis %v nur %.2f vom Umriss", w, l, k, a)
				}
			}
		}
	}
	g := tx.Grenzen()
	rechts := Pt(g.Max.X, (g.Min.Y+g.Max.Y)/2)
	for _, fall := range []struct {
		abstand float64
		soll    int
	}{{1.2 * 20, 2}, {0.5 * 20, 1}, {0.2 * 20, 0}} {
		sp := rechts.Plus(Pt(fall.abstand, 0))
		tx.Spitze = &sp
		if k, _ := tx.Gedankenkreise(); len(k) != fall.soll {
			t.Errorf("Abstand %.0f: %d Kreise statt %d", fall.abstand, len(k), fall.soll)
		}
	}
	tx.Spitze = &m
	if k, _ := tx.Gedankenkreise(); len(k) != 0 || tx.SpitzeGezeichnet() {
		t.Error("Kreise trotz Spitze im Körper")
	}
	// Andere Formen haben keine Kreise.
	tx.Blasenform = BlaseEllipse
	sp := m.Plus(Pt(0, 300))
	tx.Spitze = &sp
	if k, _ := tx.Gedankenkreise(); k != nil {
		t.Error("Ellipse mit Kreisen")
	}
}

// Sichtbarkeit (Klasse F-1069): Zuschnitt in die Lücke zwischen zwei Bögen (außerhalb der Wolke, innerhalb ihres
// Rahmens) zeigt nichts; nur ein Kreis der Spitze sichtbar meldet dreieck ohne schrift.
func TestWolkeSichtbar(t *testing.T) {
	for _, inhalt := range []string{"GEHEIM", "i", "zwei\nZeilen GEHEIM"} {
		d, err := Neu(image.NewNRGBA(image.Rect(0, 0, 800, 600)))
		if err != nil {
			t.Fatal(err)
		}
		sp := Pt(700, 550)
		tx := Text{Ort: Pt(100, 100), Inhalt: inhalt, Schriftgrad: 20, Hintergrund: color.NRGBA{R: 255, A: 255},
			Spitze: &sp, Blasenform: BlaseWolke}
		g := tx.Grenzen()
		if err := d.SetzeZuschnitt(image.Rect(int(math.Ceil(g.Max.X))-3, int(math.Ceil(g.Max.Y))-3, 800, 600)); err != nil {
			t.Fatal(err)
		}
		if schrift, dreieck := d.TextSichtbar(tx); schrift || !dreieck {
			t.Errorf("%q Ecke des Rahmens: schrift %v, Kreise %v", inhalt, schrift, dreieck)
		}
		// Jedes Pixel ganz außerhalb der Wolke (auch in den Fugen zwischen zwei Bögen übereinander, wo ein senkrechter
		// Streifen zwei Teile schneidet) und abseits der Tinte: ein Zuschnitt genau darauf zeigt nichts.
		u := Blasenkoerper(tx)
		sch := tx.schild()
		aussen, innen := 0, 0
		for iy := int(g.Min.Y); iy < int(g.Max.Y); iy++ {
			for ix := int(g.Min.X); ix < int(g.Max.X); ix++ {
				mitte := Pt(float64(ix)+0.5, float64(iy)+0.5)
				nah := abstandZumUmriss(u, mitte) < 0.72
				if nah || (Rechteck{Min: sch.Min.Minus(Pt(2, 2)), Max: sch.Max.Plus(Pt(2, 2))}).Enthaelt(mitte) {
					continue
				}
				if err := d.SetzeZuschnitt(image.Rect(ix, iy, ix+1, iy+1)); err != nil {
					t.Fatal(err)
				}
				schrift, _ := d.TextSichtbar(tx)
				if drin := imVieleck(u, mitte); schrift != drin {
					t.Fatalf("%q: Pixel %d,%d in der Wolke %v, sichtbar %v", inhalt, ix, iy, drin, schrift)
				} else if drin {
					innen++
				} else {
					aussen++
				}
			}
		}
		if aussen < 100 || innen < 100 {
			t.Fatalf("%q: nur %d Pixel außen, %d innen geprüft", inhalt, aussen, innen)
		}
		if err := d.SetzeZuschnitt(image.Rect(0, 0, 800, 600)); err != nil {
			t.Fatal(err)
		}
		if n := d.BlasenSichtAufwand(tx); n < len(u)+3*len(u)/wolkeBogenMax {
			t.Errorf("Aufwand %d zählt die Teile nicht", n)
		}
	}
}

// F-1080 (Kritik #408 K-2): Ein winziger Schriftgrad lässt die Bogenmitten zusammenfallen; die Wolke bleibt endlich
// (Rechteck des Schilds), Grenzen, Sichtbarkeit und Treffer widersprechen sich nicht.
func TestWolkeEntartet(t *testing.T) {
	for _, grad := range []float64{1e-17, 1e-12, 1e-300} {
		w := rechneWolke(Rechteck{Min: Pt(200.3, 150.7), Max: Pt(200.3, 150.7)}, grad)
		for _, p := range append(w.umriss, w.rahmen.Min, w.rahmen.Max) {
			if !endlich(p.X, p.Y) {
				t.Fatalf("Grad %g: %v nicht endlich", grad, p)
			}
		}
		sp := Pt(260, 190)
		tx := Text{Ort: Pt(200.3, 150.7), Inhalt: "x", Schriftgrad: grad, Spitze: &sp, Blasenform: BlaseWolke}
		// Alle Ausgänge endlich (F-1087): Grenzen, Hülle, Körper, Kreise, Punktzahl, Aufwand, Treffer.
		g, h := tx.Grenzen(), tx.Huelle()
		if !endlich(g.Min.X, g.Min.Y, g.Max.X, g.Max.Y, h.Min.X, h.Min.Y, h.Max.X, h.Max.Y) {
			t.Fatalf("Grad %g: Grenzen %v, Hülle %v", grad, g, h)
		}
		for _, p := range Blasenkoerper(tx) {
			if !endlich(p.X, p.Y) {
				t.Fatalf("Grad %g: Körper %v", grad, p)
			}
		}
		kreise, umrisse := tx.Gedankenkreise()
		for i, k := range kreise {
			if !endlich(k.Mitte.X, k.Mitte.Y, k.Radius) {
				t.Fatalf("Grad %g: Kreis %v", grad, k)
			}
			for _, p := range umrisse[i] {
				if !endlich(p.X, p.Y) {
					t.Fatalf("Grad %g: Kreisumriss %v", grad, p)
				}
			}
		}
		if n := BlasenPunkte(tx); n < 4 || n > 4000 {
			t.Errorf("Grad %g: %d Punkte", grad, n)
		}
		_ = tx.ImKoerper(sp, 1)
		_ = tx.ImGedankenkreis(sp, 1)
		d, err := Neu(image.NewNRGBA(image.Rect(0, 0, 400, 300)))
		if err != nil {
			t.Fatal(err)
		}
		if schrift, _ := d.TextSichtbar(tx); schrift && !d.ObjektSichtbar(tx) {
			t.Errorf("Grad %g: Schrift sichtbar, Objekt nicht", grad)
		}
		if n := d.BlasenSichtAufwand(tx); n < 0 || n > 1e6 {
			t.Errorf("Grad %g: Aufwand %d", grad, n)
		}
	}
	// F-1086: Weit draußen, aber gesund (nahe MaxKoordinate), bleibt es eine Wolke, kein Rechteck.
	for _, x := range []float64{999950, -999990} {
		w := rechneWolke(Rechteck{Min: Pt(x, 100), Max: Pt(x+80, 130)}, 20)
		if len(w.umriss) <= 4 {
			t.Errorf("x %g: Wolke zum Rechteck entartet (%d Punkte)", x, len(w.umriss))
		}
	}
}

// F-1081: Die Radien wachsen erst ab 2,5 Schriftgraden Weg mit (Umriss als Quadrat, Weg ab seinem Rand gemessen).
func TestGedankenKreiseMitwachsen(t *testing.T) {
	u := []Punkt{Pt(-10, -10), Pt(10, -10), Pt(10, 10), Pt(-10, 10)}
	for _, fall := range []struct{ weg, radius float64 }{{24, 4.5}, {25, 4.5}, {37.5, 6.75}, {80, 9}} {
		k := gedankenKreise(u, Pt(0, 0), Pt(10+fall.weg, 0), 10)
		if len(k) != 3 || math.Abs(k[0].Radius-fall.radius) > 1e-9 {
			t.Errorf("Weg %.1f: Kreise %v, größter Radius soll %.2f sein", fall.weg, k, fall.radius)
		}
	}
}
