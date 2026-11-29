// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"image"
	"image/color"
	"math"
	"testing"
)

// Formen der Sprechblase (ADR-0051).

func TestBlasenformNamen(t *testing.T) {
	for _, f := range Blasenformen {
		if g, ok := BlasenformAus(f.Name()); !ok || g != f {
			t.Errorf("%v: %q liest sich als %v %v", f, f.Name(), g, ok)
		}
	}
	if f, ok := BlasenformAus("thought"); ok || f != BlaseEckig || Blasenform(9).Name() != "rectangle" {
		t.Error("unbekannte Form")
	}
	tx := Text{Ort: Pt(10, 10), Inhalt: "Hallo", Schriftgrad: 20, Blasenform: Blasenform(len(Blasenformen))}
	if tx.pruefe() == nil {
		t.Error("unbekannte Form gilt als gültig")
	}
}

// Der Körper schließt die Tinte (Schild ohne Innenabstand) ein, der Text bleibt am Ort; ohne Spitze gilt die Form
// nicht (ADR-0051 Punkte 1 und 2).
func TestBlasenKoerperUmschliesstText(t *testing.T) {
	for _, inhalt := range []string{"Hallo", "Hallo Welt\nzweite Zeile\ndritte", "i"} {
		tx := Text{Ort: Pt(50, 60), Inhalt: inhalt, Schriftgrad: 20}
		schild := tx.Grenzen()
		d := TextInnenabstand * tx.Schriftgrad
		tinte := Rechteck{Min: schild.Min.Plus(Pt(d, d)), Max: schild.Max.Minus(Pt(d, d))}
		sp := Pt(schild.Min.X-60, schild.Max.Y+60)
		for _, f := range Blasenformen {
			tx.Blasenform, tx.Spitze = f, nil
			if tx.Grenzen() != schild {
				t.Errorf("%v ohne Spitze: Grenzen %v statt Schild %v", f, tx.Grenzen(), schild)
			}
			tx.Spitze = &sp
			k := Blasenkoerper(tx)
			for _, ecke := range []Punkt{tinte.Min, Pt(tinte.Max.X, tinte.Min.Y), tinte.Max, Pt(tinte.Min.X, tinte.Max.Y)} {
				if !imVieleck(k, ecke) {
					t.Errorf("%v %q: Ecke der Tinte %v nicht im Körper", f, inhalt, ecke)
				}
			}
			if g := tx.Grenzen(); g.Vereint(schild) != g {
				t.Errorf("%v: Grenzen %v umfassen das Schild %v nicht", f, g, schild)
			}
			if f == BlaseEckig || f == BlaseAbgerundet {
				if tx.Grenzen() != schild {
					t.Errorf("%v: Grenzen %v statt Schild", f, tx.Grenzen())
				}
			}
		}
	}
}

// Die Spitze sitzt auf dem Umriss: Basispunkte auf dem Körper, Fläche = Körper + Dreieck (kein Selbstschnitt), Treffer
// auf Spitze und Mitte; Spitze im Körper oder zu nah: kein Dreieck, Sprechblase ist der Körper (ADR-0051 Punkt 3).
func TestBlasenSpitzeAufUmriss(t *testing.T) {
	for _, f := range []Blasenform{BlaseAbgerundet, BlasePille, BlaseEllipse} {
		tx := Text{Ort: Pt(100, 100), Inhalt: "Hallo Welt\nzweite", Schriftgrad: 20, Blasenform: f}
		ohne := tx.Grenzen()
		for w := 0.0; w < 2*math.Pi; w += math.Pi / 7 {
			m := Pt((ohne.Min.X+ohne.Max.X)/2, (ohne.Min.Y+ohne.Max.Y)/2)
			sp := m.Plus(Pt(math.Cos(w)*200, math.Sin(w)*200))
			tx.Spitze = &sp
			k := Blasenkoerper(tx)
			a, s, b, ok := tx.Spitzendreieck()
			if !ok || s != sp {
				t.Fatalf("%v Winkel %.2f: kein Dreieck", f, w)
			}
			for _, p := range []Punkt{a, b} {
				if abstandZumUmriss(k, p) > 1e-6 {
					t.Errorf("%v: Basispunkt %v nicht auf dem Umriss", f, p)
				}
			}
			if l := b.Minus(a).Laenge(); l > SpitzeBasis*tx.Schriftgrad+1e-6 || l < 0.5*SpitzeBasis*tx.Schriftgrad {
				t.Errorf("%v: Basis %.2f", f, l)
			}
			v := Sprechblase(tx)
			dreieck := math.Abs((b.X-a.X)*(s.Y-a.Y)-(b.Y-a.Y)*(s.X-a.X)) / 2
			// Das Dreieck ersetzt den Bogen zwischen den Basispunkten: es fehlt nur die schmale Kappe zwischen Sehne und
			// Bogen (höchstens 1 % des Körpers, die engste Rundung ist die Ecke der abgerundeten Form); mehr wiche auf einen Selbstschnitt hin.
			if got, soll := flaeche(v), flaeche(k)+dreieck; got > soll+1e-6 || got < soll-0.01*flaeche(k) {
				t.Errorf("%v Winkel %.2f: Fläche %.2f, Soll knapp unter %.2f", f, w, got, soll)
			}
			if !tx.Enthaelt(sp) || !tx.Enthaelt(m) || !tx.Huelle().Enthaelt(sp) {
				t.Errorf("%v: Treffer oder Hülle", f)
			}
		}
		// Spitze im Körper (nicht in der Mitte, weit vom Rand): kein Dreieck, der Umriss ist der Körper.
		m := Pt((ohne.Min.X+ohne.Max.X)/2+10, (ohne.Min.Y+ohne.Max.Y)/2+3)
		tx.Spitze = &m
		if _, _, _, ok := tx.Spitzendreieck(); ok {
			t.Errorf("%v: Dreieck trotz Spitze im Körper", f)
		}
		if v, k := Sprechblase(tx), Blasenkoerper(tx); len(v) != len(k) {
			t.Errorf("%v: ohne Dreieck %d statt %d Punkte", f, len(v), len(k))
		}
		// Knapp außerhalb, aber näher als SpitzeAbstand: kein Dreieck.
		g := tx.Grenzen()
		nah := Pt(g.Max.X+0.1*tx.Schriftgrad, (g.Min.Y+g.Max.Y)/2)
		tx.Spitze = &nah
		if _, _, _, ok := tx.Spitzendreieck(); ok {
			t.Errorf("%v: Dreieck trotz Spitze näher als SpitzeAbstand", f)
		}
	}
}

// Die eckige Form rechnet wie bisher: gleiche Punkte wie ohne Angabe (ADR-0051 Punkt 3).
func TestBlaseEckigUnveraendert(t *testing.T) {
	sp := Pt(-40, 120)
	tx := Text{Ort: Pt(10, 10), Inhalt: "Hallo", Schriftgrad: 20, Spitze: &sp}
	v := Sprechblase(tx)
	if len(v) != 7 || v[0] != tx.Grenzen().Min {
		t.Errorf("eckig: %v", v)
	}
}

// Die Umrisse haben ihre Form: Ecken des Rahmens liegen außerhalb, der Radius der abgerundeten ist BlasenRundung Grad.
func TestBlasenUmrissForm(t *testing.T) {
	sp := Pt(-100, 300)
	tx := Text{Ort: Pt(50, 60), Inhalt: "Hallo Welt\nzweite", Schriftgrad: 20, Spitze: &sp}
	for _, f := range []Blasenform{BlaseAbgerundet, BlasePille, BlaseEllipse} {
		tx.Blasenform = f
		g, k := tx.Grenzen(), Blasenkoerper(tx)
		if imVieleck(k, g.Min.Plus(Pt(0.5, 0.5))) || imVieleck(k, g.Max.Minus(Pt(0.5, 0.5))) {
			t.Errorf("%v: Ecke des Rahmens im Körper", f)
		}
	}
	// Radius 15 (0,75 · 20): (3,3) von der Ecke liegt außerhalb, (5,5) innerhalb (Grenze bei r·(1−1/√2) ≈ 4,4).
	tx.Blasenform = BlaseAbgerundet
	g, k := tx.Grenzen(), Blasenkoerper(tx)
	if imVieleck(k, g.Min.Plus(Pt(3, 3))) || !imVieleck(k, g.Min.Plus(Pt(5, 5))) {
		t.Error("Radius der abgerundeten Blase nicht 0,75 Schriftgrad")
	}
}

// F-1069: Sichtbarkeit einer runden Blase nach dem Körper, nicht nach dem Rahmen; F-1070: Geometrie gemerkt und
// gedeckelt.
func TestBlasenSichtbarKoerperUndMerker(t *testing.T) {
	d, err := Neu(image.NewNRGBA(image.Rect(0, 0, 400, 300)))
	if err != nil {
		t.Fatal(err)
	}
	sp := Pt(40, 250)
	tx := Text{Ort: Pt(100, 100), Inhalt: "GEHEIM", Schriftgrad: 20, Hintergrund: color.NRGBA{R: 255, A: 255}, Spitze: &sp,
		Blasenform: BlaseEllipse}
	g := tx.Grenzen()
	// Nur die Ecke rechts unten (außerhalb der Ellipse) bleibt sichtbar.
	if err := d.SetzeZuschnitt(image.Rect(int(math.Ceil(g.Max.X))-3, int(math.Ceil(g.Max.Y))-3, 400, 300)); err != nil {
		t.Fatal(err)
	}
	if schrift, _ := d.TextSichtbar(tx); schrift {
		t.Error("Ecke des Rahmens gilt als sichtbar")
	}
	// Ein Streifen durch die Mitte des Körpers bleibt sichtbar: kein Eckpunkt des Vielecks und keine Ecke des Stücks
	// liegt im anderen, aber Kanten kreuzen das Innere.
	m := g.Min.Plus(g.Max).Mal(0.5)
	if err := d.SetzeZuschnitt(image.Rect(int(m.X)-1, 0, int(m.X)+1, 300)); err != nil {
		t.Fatal(err)
	}
	if schrift, _ := d.TextSichtbar(tx); !schrift {
		t.Error("schmaler Streifen durch den Körper gilt als unsichtbar")
	}
	// Ausdehnung im Streifen: Balken quer durch; Dreieck, das den Streifen nur an einer Ecke berührt (V-2: keine Fläche).
	if lo, hi, ok := ausdehnungInStreifen([]Punkt{Pt(0, 4.5), Pt(10, 4.5), Pt(10, 5.5), Pt(0, 5.5)}, 4, 6); !ok || lo != 4.5 || hi != 5.5 {
		t.Errorf("Balken: %v %v %v", lo, hi, ok)
	}
	if _, _, ok := ausdehnungInStreifen([]Punkt{Pt(0, 0), Pt(3, 0), Pt(0, 3)}, 3, 5); ok {
		t.Error("Berührung an einer Ecke gilt als Schnitt")
	}
	if lo, hi, ok := ausdehnungInStreifen([]Punkt{Pt(0, 0), Pt(10, 0), Pt(0, 10)}, 4, 6); !ok || lo != 0 || hi != 6 {
		t.Errorf("schräge Kante: %v %v %v", lo, hi, ok)
	}
	// Merker: zweimal dieselbe Geometrie; Ellipse höchstens 4 · blasenViertelMax Punkte, auch riesig.
	if a, b := Sprechblase(tx), Sprechblase(tx); &a[0] != &b[0] {
		t.Error("Geometrie nicht gemerkt")
	}
	riesig := tx
	riesig.Schriftgrad = 4096
	if n := BlasenPunkte(riesig); n == 0 || n > 512 { // 4 · 128, nicht über die Konstante (sonst prüft der Test sich selbst)
		t.Errorf("%d Punkte", n)
	}
}
