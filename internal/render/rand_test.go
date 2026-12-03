// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

var (
	randRot = color.NRGBA{R: 255, A: 255}
	schwarz = color.NRGBA{A: 255}
)

// ADR-0021 Nachtrag 31 Punkt 2: Eine Linie mit Rand trägt außen um den Strich die Randfarbe, so breit wie der Rand;
// der Strich selbst bleibt in seiner Farbe, außerhalb bleibt das Bild.
func TestRandUmLinie(t *testing.T) {
	d := weissesDokument(t, 120, 60)
	p := document.GeraderPfeil(document.Pt(20, 30), document.Pt(100, 30), document.Strich{Farbe: schwarz, Breite: 6})
	p = p.MitKoepfen(document.KopfKeine, document.KopfKeine)
	p.Rand = document.Rand{Farbe: randRot} // automatisch: 6/3 = 2 px
	hinzu(t, d, p)
	b := bild(t, d)
	if c := b.NRGBAAt(60, 30); c != schwarz {
		t.Errorf("Strichmitte %v, will schwarz", c)
	}
	if c := b.NRGBAAt(60, 34); c != randRot { // Strich bis y=33, Rand bis 35
		t.Errorf("Rand unter dem Strich %v, will rot", c)
	}
	if c := b.NRGBAAt(60, 37); c != weiss {
		t.Errorf("außerhalb des Rands %v", c)
	}
	if c := b.NRGBAAt(16, 30); c != randRot { // runde Kappe: der Rand reicht hw+b = 5 vor den Anfang
		t.Errorf("Rand vor dem Anfang %v, will rot", c)
	}
}

// Punkt 2: Der Rand am Pfeil umgibt auch den Kopf; halbdurchsichtig deckt er jedes Pixel höchstens einmal (eine
// Deckung, kein Pixel doppelt), auch wo die gewachsenen Teile überlappen.
func TestRandUmPfeilEineDeckung(t *testing.T) {
	d := weissesDokument(t, 160, 80)
	halb := color.NRGBA{B: 255, A: 128}
	p := document.GeraderPfeil(document.Pt(20, 40), document.Pt(130, 40), document.Strich{Farbe: schwarz, Breite: 6})
	p.Rand = document.Rand{Farbe: halb, Breite: 4}
	hinzu(t, d, p)
	b := bild(t, d)
	// Spitze bei x=130; der Rand reicht 4 px darüber hinaus.
	if c := b.NRGBAAt(132, 40); c == weiss {
		t.Errorf("kein Rand vor der Spitze: %v", c)
	}
	if c := b.NRGBAAt(136, 40); c != weiss {
		t.Errorf("Rand zu weit vor der Spitze: %v", c)
	}
	// Alle voll gedeckten Randpixel haben dieselbe Farbe: die halbe Deckung einmal über Weiß.
	einmal := b.NRGBAAt(60, 45) // Strich bis 43, Rand bis 47
	if einmal == weiss || einmal == schwarz {
		t.Fatalf("Rand am Schaft %v", einmal)
	}
	// Unter dem Kopfansatz liegen Rand des Schafts und des Kopfs übereinander: dieselbe Farbe.
	for y := 20; y < 60; y++ {
		for x := 20; x < 140; x++ {
			c := b.NRGBAAt(x, y)
			if c.B == 255 && c.R < einmal.R { // nur Rand über Weiß, ohne Schwarz der Kante
				t.Fatalf("Pixel (%d,%d) %v dunkler als einmal gedeckt %v: doppelt", x, y, c, einmal)
			}
		}
	}
}

// Punkt 2 und 3: Der Rand am Text-Schild liegt außen um das Schild; ohne Füllung ist er ein Rahmen um das leere
// Schild, das Innere bleibt frei.
func TestRandUmTextSchild(t *testing.T) {
	for _, gefuellt := range []bool{true, false} {
		d := weissesDokument(t, 200, 100)
		tx := document.Text{Ort: document.Pt(40, 40), Inhalt: "Ab", Schriftgrad: 24, Farbe: schwarz,
			Rand: document.Rand{Farbe: randRot, Breite: 4}}
		if gefuellt {
			tx.Hintergrund = color.NRGBA{G: 255, A: 255}
		}
		hinzu(t, d, tx)
		b := bild(t, d)
		g := tx.Grenzen()
		mx := int((g.Min.X + g.Max.X) / 2)
		oben := int(g.Min.Y) - 2 // im Rand über dem Schild
		if gefuellt {
			if c := b.NRGBAAt(mx, oben); c != randRot {
				t.Errorf("gefüllt: über dem Schild %v, will rot", c)
			}
			if c := b.NRGBAAt(int(g.Min.X)+1, int(g.Min.Y)+1); c != tx.Hintergrund {
				t.Errorf("gefüllt: im Schild %v, will die Füllung", c)
			}
			if c := b.NRGBAAt(mx, int(g.Min.Y)-6); c != weiss {
				t.Errorf("gefüllt: außerhalb %v", c)
			}
			continue
		}
		// Ohne Füllung: Ring um den Umriss, je 2 px innen und außen.
		if c := b.NRGBAAt(mx, int(g.Min.Y)-1); c != randRot {
			t.Errorf("leer: am Umriss außen %v, will rot", c)
		}
		if c := b.NRGBAAt(int(g.Min.X)+4, int(g.Min.Y)+4); c != weiss {
			t.Errorf("leer: im Schild %v, will frei", c)
		}
		if c := b.NRGBAAt(mx, int(g.Min.Y)-4); c != weiss {
			t.Errorf("leer: außerhalb %v", c)
		}
	}
}

// Punkt 2: Rand der Schritt-Nummer ist ein Kreis um Radius + Breite; automatisch Durchmesser/16.
func TestRandUmNummer(t *testing.T) {
	d := weissesDokument(t, 100, 100)
	n := document.Nummer{Mitte: document.Pt(50, 50), Wert: 1, Radius: 16, Farbe: schwarz, Rand: document.Rand{Farbe: randRot}}
	if got := document.RandBreite(n); got != 2 {
		t.Fatalf("automatische Breite %v, will 2", got)
	}
	hinzu(t, d, n)
	b := bild(t, d)
	if c := b.NRGBAAt(50, 50-17); c != randRot {
		t.Errorf("Rand über dem Kreis %v, will rot", c)
	}
	if c := b.NRGBAAt(50, 50-20); c != weiss {
		t.Errorf("außerhalb %v", c)
	}
}

// Punkt 1: Textmarker tragen keinen Rand, auch wenn das Feld gesetzt ist; ein Kasten hat keinen.
func TestRandNichtAmTextmarker(t *testing.T) {
	d := weissesDokument(t, 120, 60)
	p := document.GeraderPfeil(document.Pt(20, 30), document.Pt(100, 30), document.Strich{Farbe: color.NRGBA{R: 255, G: 255, A: 255}, Breite: 10})
	p = p.MitKoepfen(document.KopfKeine, document.KopfKeine)
	p.Ebene.Mischung = document.MischMultiplizieren
	p.Rand = document.Rand{Farbe: randRot, Breite: 4}
	if !ZerlegeRand(p, false).Leer() {
		t.Fatal("Textmarker mit Rand-Teilen")
	}
	hinzu(t, d, p)
	b := bild(t, d)
	if c := b.NRGBAAt(60, 37); c != weiss {
		t.Errorf("Textmarker zeichnet einen Rand: %v", c)
	}
}

// Punkt 4 und 5: Der Trockenlauf zählt die Teile des Rands, und eine Stauch-Naht beschneidet den Rand wie das Objekt.
func TestRandTrockenlaufZaehlt(t *testing.T) {
	d := weissesDokument(t, 200, 200)
	pts := make([]document.Punkt, 400)
	for i := range pts {
		pts[i] = document.Pt(float64(10+i%2*180), float64(10+i*180/400))
	}
	f := document.NeuerFreihand(pts, document.Strich{Farbe: schwarz, Breite: 6, Art: document.StrichGestrichelt})
	hinzu(t, d, f)
	ohne := Aufwand(d)
	f2 := f
	f2.Rand = document.Rand{Farbe: randRot, Breite: 3}
	d2 := weissesDokument(t, 200, 200)
	hinzu(t, d2, f2)
	mit := Aufwand(d2)
	if !(mit > ohne*1.5) {
		t.Errorf("Aufwand mit Rand %v, ohne %v: Teile des Rands nicht gezählt", mit, ohne)
	}
}

// Punkt 3: Der Rand liegt unter der ganzen Gestalt, nicht nur außen — unter einer durchscheinenden Füllung scheint er
// durch (bewusste Grenze).
func TestRandUnterDurchscheinenderFuellung(t *testing.T) {
	d := weissesDokument(t, 200, 100)
	tx := document.Text{Ort: document.Pt(40, 40), Inhalt: "Ab", Schriftgrad: 24, Farbe: schwarz,
		Hintergrund: color.NRGBA{G: 255, A: 128}, Rand: document.Rand{Farbe: randRot, Breite: 4}}
	hinzu(t, d, tx)
	b := bild(t, d)
	g := tx.Grenzen()
	c := b.NRGBAAt(int(g.Min.X)+1, int(g.Min.Y)+1) // im Schild, ohne Glyphe
	if c.R < 100 || c.G < 100 || c.B > 10 {
		t.Errorf("im Schild %v: Rand scheint nicht durch die halbe Füllung", c)
	}
}

// Punkt 2 und 4: Mit Gruppendeckkraft entsteht das Objekt in einem Zwischenbild in der Größe seines Umrisses; der Rand
// reicht über die Gestalt hinaus und darf dort nicht abgeschnitten werden (ebenenRahmen wächst um die Randbreite).
func TestRandMitDeckkraft(t *testing.T) {
	d := weissesDokument(t, 160, 80)
	p := document.GeraderPfeil(document.Pt(20, 40), document.Pt(140, 40), document.Strich{Farbe: schwarz, Breite: 4})
	p = p.MitKoepfen(document.KopfKeine, document.KopfKeine)
	p.Ebene = p.Ebene.MitDeckkraft(50)
	p.Rand = document.Rand{Farbe: randRot, Breite: 12}
	hinzu(t, d, p)
	b := bild(t, d)
	if c := b.NRGBAAt(80, 40-2-10); c.G > 200 { // 10 px über dem Strich, noch im Rand (bis 14)
		t.Errorf("Rand mit Deckkraft abgeschnitten: %v", c)
	}
}
