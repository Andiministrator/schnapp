// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0051 Punkt 4: Liegt die Spitze im Körper einer runden Blase, füllt der Renderer den Körper, nicht das Rechteck:
// die Ecke des Rahmens bleibt Bild.
func TestBlasenformOhneDreieckKoerper(t *testing.T) {
	d := musterDokument(t, 200, 120)
	orig := d.Original()
	rot := color.NRGBA{R: 255, A: 255}
	tx := document.Text{Ort: document.Pt(40, 30), Inhalt: "Hallo", Schriftgrad: 20, Farbe: color.NRGBA{A: 255},
		Hintergrund: rot, Blasenform: document.BlaseEllipse}
	g0 := tx.Grenzen()
	innen := g0.Min.Plus(g0.Max).Mal(0.5).Plus(document.Pt(5, 0))
	tx.Spitze = &innen
	hinzu(t, d, tx)
	b := bild(t, d)
	g := tx.Grenzen()
	ecke := g.Min.Plus(document.Pt(1, 1))
	if got, want := b.NRGBAAt(int(ecke.X), int(ecke.Y)), orig.NRGBAAt(int(ecke.X), int(ecke.Y)); got != want {
		t.Errorf("Ecke des Rahmens %v, Soll Bild %v", got, want)
	}
	m := g.Min.Plus(g.Max).Mal(0.5)
	if got := b.NRGBAAt(int(m.X), int(g.Min.Y)+3); got != rot {
		t.Errorf("oben in der Ellipse %v, Soll Füllung", got)
	}
}

// F-1070 (Kritik #321 K-2): Viele riesige Ellipsen-Blasen neben dem Bild, die Spitze im Bild: Der Körper ist gedeckelt
// (höchstens 512 Punkte) und gemerkt, der Trockenlauf zählt seine Punkte; Pruefe bleibt schnell.
func TestBlasenformRiesigeEllipsenSchnell(t *testing.T) {
	d := weissesDokument(t, 1000, 800)
	inhalt := strings.Repeat(" \n", 40) + " "
	for i := range 1000 {
		sp := document.Pt(500, 400)
		hinzu(t, d, document.Text{Ort: document.Pt(2e4+float64(i), 2e4), Inhalt: inhalt, Schriftgrad: 4096,
			Hintergrund: color.NRGBA{R: 255, A: 255}, Spitze: &sp, Blasenform: document.BlaseEllipse})
	}
	o := d.Objekte()[0].(document.Text)
	if n := document.BlasenPunkte(o); n == 0 || n > 512 {
		t.Fatalf("%d Punkte im Körper", n)
	}
	if a, b := document.Sprechblase(o), document.Sprechblase(o); &a[0] != &b[0] {
		t.Error("Körper nicht gemerkt")
	}
	t0 := time.Now()
	if err := Pruefe(d); err != nil {
		t.Errorf("Pruefe: %v", err)
	}
	if dt := time.Since(t0); ellipseZeitPruefen && dt > 3*time.Second {
		t.Errorf("Pruefe von 1000 riesigen Ellipsen-Blasen: %v", dt)
	}
}

// F-1070: Der Trockenlauf zählt die Punkte des Körpers einer runden Blase (wie die einer Ellipse).
func TestBlasenformAufwandZaehltPunkte(t *testing.T) {
	sp := document.Pt(10, 190)
	tx := document.Text{Ort: document.Pt(100, 40), Inhalt: "Hallo", Schriftgrad: 20, Hintergrund: color.NRGBA{R: 255, A: 255},
		Spitze: &sp}
	eckig := weissesDokument(t, 300, 200)
	hinzu(t, eckig, tx)
	tx.Blasenform = document.BlaseEllipse
	rund := weissesDokument(t, 300, 200)
	hinzu(t, rund, tx)
	// Beide Summanden zählen: die Punkte des Körpers (F-1070) und seine Sichtbarkeit je Abschnitt (F-1075). Die
	// Sichtbarkeit allein ist etwa so groß wie die Punkte; die Schranke über die Summe sieht, wenn einer fehlt (BF39).
	punkte, sicht := document.BlasenPunkte(tx), rund.BlasenSichtAufwand(tx)
	if diff := Aufwand(rund) - Aufwand(eckig); diff < musterGewicht*float64(punkte+sicht)*0.9 {
		t.Errorf("Aufwand der Ellipsen-Blase nur %.0f höher (%d Punkte, Sichtbarkeit %d)", diff, punkte, sicht)
	}
}

// F-1075 (Verify V-1): Viele Ellipsen-Blasen, das Bild in der leeren Ecke des Körperrahmens, dazu 40 Nähte je Achse:
// Die Sichtbarkeit des Körpers kostet Abschnitte · Punkte statt Stücke · Punkte, und der Trockenlauf zählt sie.
func TestBlasenformSichtbarkeitVieleNaehte(t *testing.T) {
	d := weissesDokument(t, 300, 300)
	var st []document.Streifen
	for i := range 40 {
		v := 20 + 6*i
		st = append(st, document.Streifen{Von: v, Bis: v + 2}, document.Streifen{Zeilen: true, Von: v, Bis: v + 2})
	}
	if err := d.SetzeStreifen(st); err != nil {
		t.Fatal(err)
	}
	sp := document.Pt(150, 150)
	vorlage := document.Text{Inhalt: "Hallo", Schriftgrad: 2000, Hintergrund: color.NRGBA{R: 255, A: 255}, Spitze: &sp,
		Blasenform: document.BlaseEllipse}
	// Die rechte untere Ecke des Körperrahmens auf die rechte untere Ecke des Bilds legen: Das Bild liegt dann in der
	// leeren Ecke des Rahmens, außerhalb der Ellipse.
	g := vorlage.Grenzen()
	vorlage.Ort = document.Pt(300-g.Max.X, 300-g.Max.Y)
	for range 300 {
		hinzu(t, d, vorlage)
	}
	o := d.Objekte()[0].(document.Text)
	if schrift, _ := d.TextSichtbar(o); schrift {
		t.Fatalf("Voraussetzung: Körper %v nicht im Bild 300×300", o.Grenzen())
	}
	if d.BlasenSichtAufwand(o) < document.BlasenPunkte(o)*40 {
		t.Errorf("Sichtaufwand %d bei %d Punkten und 41 Abschnitten", d.BlasenSichtAufwand(o), document.BlasenPunkte(o))
	}
	// Der Trockenlauf zählt die Sichtprüfung (Punkte mal Abschnitte) zusätzlich zu den Punkten; Vergleich mit dem
	// Dokument ohne Blase.
	ohne := weissesDokument(t, 300, 300)
	if err := ohne.SetzeStreifen(st); err != nil {
		t.Fatal(err)
	}
	hinzu(t, ohne, vorlage)
	mit := weissesDokument(t, 300, 300)
	if err := mit.SetzeStreifen(st); err != nil {
		t.Fatal(err)
	}
	// mit: dieselben Nähte ohne Blase (die eckige trüge Glyphenkosten, die die runde hier nicht hat).
	if diff, soll := Aufwand(ohne)-Aufwand(mit), musterGewicht*float64(d.BlasenSichtAufwand(o)); diff < soll {
		t.Errorf("Aufwand der runden Blase nur %.3g höher, Soll mindestens %.3g", diff, soll)
	}
	t0 := time.Now()
	for _, x := range d.Objekte() {
		d.TextSichtbar(x.(document.Text))
	}
	if dt := time.Since(t0); ellipseZeitPruefen && dt > 500*time.Millisecond {
		t.Errorf("300 × TextSichtbar mit 40 Nähten je Achse: %v", dt)
	}
}
