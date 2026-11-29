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
	if diff := Aufwand(rund) - Aufwand(eckig); diff < musterGewicht*float64(document.BlasenPunkte(tx))*0.9 {
		t.Errorf("Aufwand der Ellipsen-Blase nur %.0f höher (%d Punkte)", diff, document.BlasenPunkte(tx))
	}
}
