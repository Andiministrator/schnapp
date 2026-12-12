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
	// Die Punkte der Teile zählen wie die einer Ellipse (musterGewicht je Punkt), zusätzlich zur Füllung.
	punkte := 0
	for _, t := range ZerlegeRand(f2, false).AlleTeile() {
		punkte += len(t)
	}
	if mit-ohne < musterGewicht*float64(punkte) {
		t.Errorf("Aufwand mit Rand %v, ohne %v: die %d Punkte des Rands nicht gezählt", mit, ohne, punkte)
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
	c := b.NRGBAAt(int(g.Max.X)-6, int(g.Max.Y)-6) // im Schild unter der Grundlinie, ohne Glyphe, außerhalb des Rings (4)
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

// Punkt 2: Das freie Ende eines Pfeils mit Kopf ist rund um hw + b gewachsen (die Kappe), und ein gestrichelter Strich
// wächst auch an den geraden Enden seiner Striche um b.
func TestRandEndenGewachsen(t *testing.T) {
	d := weissesDokument(t, 160, 80)
	p := document.GeraderPfeil(document.Pt(30, 20), document.Pt(130, 20), document.Strich{Farbe: schwarz, Breite: 6})
	p.Rand = document.Rand{Farbe: randRot, Breite: 4}
	hinzu(t, d, p)
	g := document.GeraderPfeil(document.Pt(30, 60), document.Pt(130, 60),
		document.Strich{Farbe: schwarz, Breite: 6, Art: document.StrichGestrichelt}).MitKoepfen(document.KopfKeine, document.KopfKeine)
	g.Rand = document.Rand{Farbe: randRot, Breite: 4}
	hinzu(t, d, g)
	b := bild(t, d)
	if c := b.NRGBAAt(24, 20); c != randRot { // 6 vor dem Anfang: in der gewachsenen Kappe (hw + b = 7)
		t.Errorf("freies Ende des Pfeils %v, will rot", c)
	}
	if c := b.NRGBAAt(27, 60); c != randRot { // 3 vor dem geraden Ende des ersten Strichs (b = 4)
		t.Errorf("Ende des ersten Strichs %v, will rot", c)
	}
	if c := b.NRGBAAt(24, 60); c != weiss {
		t.Errorf("vor dem Rand des Strichs %v, will weiß", c)
	}
}

// Punkt 5: Der Rand einer Linie wird in jedem Bereich gezeichnet, den er berührt, auch wo die Linie selbst den
// Bereich nicht erreicht. Seit F-1742 zeichnet der Renderer Pfeil und Linie über einer Naht flach in der Ansicht; die
// Bereichssuche (Suche mit hw + b) prüft TestRandFreihandUeberNaht.
func TestRandUeberNaht(t *testing.T) {
	d := weissesDokument(t, 120, 120)
	if err := d.SetzeStreifen([]document.Streifen{{Zeilen: true, Von: 52, Bis: 55}}); err != nil {
		t.Fatal(err)
	}
	p := document.GeraderPfeil(document.Pt(20, 50), document.Pt(100, 50), document.Strich{Farbe: schwarz, Breite: 6})
	p = p.MitKoepfen(document.KopfKeine, document.KopfKeine)
	p.Rand = document.Rand{Farbe: randRot, Breite: 16}
	hinzu(t, d, p)
	b := bild(t, d)
	// Original y = 66 liegt im Bereich unter der Naht, 16 Pixel unter der Linie (Rand bis 69); in der Ansicht 3 höher.
	if c := b.NRGBAAt(60, 63); c.R < 200 || c.G > 80 {
		t.Errorf("Rand unter der Naht %v, will rot", c)
	}
}

// Wie TestRandUeberNaht, aber mit einem Freihandstrich: Pfeil und Linie zeichnet der Renderer über einer Naht seit
// F-1742 flach in der Ansicht, nur noch der Freihandstrich läuft über die Bereichssuche mit Suche = hw + b + 1
// (Mutant rand/RA2 überlebte so im Lauf 48977538649).
func TestRandFreihandUeberNaht(t *testing.T) {
	d := weissesDokument(t, 120, 120)
	if err := d.SetzeStreifen([]document.Streifen{{Zeilen: true, Von: 52, Bis: 55}}); err != nil {
		t.Fatal(err)
	}
	f := document.NeuerFreihand([]document.Punkt{document.Pt(20, 50), document.Pt(100, 50)},
		document.Strich{Farbe: schwarz, Breite: 6})
	f.Rand = document.Rand{Farbe: randRot, Breite: 16}
	hinzu(t, d, f)
	b := bild(t, d)
	// Original y = 66 liegt im Bereich unter der Naht, 16 Pixel unter der Linie (Rand bis 69); in der Ansicht 3 höher.
	if c := b.NRGBAAt(60, 63); c.R < 200 || c.G > 80 {
		t.Errorf("Rand unter der Naht %v, will rot", c)
	}
}

// Punkt 2: Ein gepunkteter Strich wächst je Punkt zur Scheibe vom Radius hw + b.
func TestRandGepunktet(t *testing.T) {
	d := weissesDokument(t, 160, 80)
	g := document.GeraderPfeil(document.Pt(30, 40), document.Pt(130, 40),
		document.Strich{Farbe: schwarz, Breite: 6, Art: document.StrichGepunktet}).MitKoepfen(document.KopfKeine, document.KopfKeine)
	g.Rand = document.Rand{Farbe: randRot, Breite: 4}
	hinzu(t, d, g)
	b := bild(t, d)
	if c := b.NRGBAAt(30, 35); c != randRot { // 4,5 über der Mitte des ersten Punkts: im Rand (bis 7), nicht im Punkt (3)
		t.Errorf("Rand um den ersten Punkt %v, will rot", c)
	}
}

// F-1343 (Kritik #429 K-3): Der Rand eines gemusterten Strichs läuft wie der Strich über die Bereichssuche; über vielen
// Nähten kopiert nicht jeder Bereich alle Teile. Gemessen am Aufwand des Trockenlaufs: mit Rand höchstens ein kleines
// Vielfaches des Strichs ohne Rand (vor der Behebung wuchs er mit Teilen mal Bereichen).
func TestRandMusterUeberNaehtenBudget(t *testing.T) {
	d := weissesDokument(t, 1600, 1200)
	var st []document.Streifen
	for i := 0; i < 30; i++ {
		v := 20 + i*50
		st = append(st, document.Streifen{Von: v, Bis: v + 2}, document.Streifen{Zeilen: true, Von: v * 3 / 4, Bis: v*3/4 + 2})
	}
	if err := d.SetzeStreifen(st); err != nil {
		t.Fatal(err)
	}
	pts := make([]document.Punkt, 600)
	for i := range pts {
		pts[i] = document.Pt(float64(10+i%2*1550), float64(10+i*1150/600))
	}
	f := document.NeuerFreihand(pts, document.Strich{Farbe: schwarz, Breite: 1, Art: document.StrichGestrichelt})
	hinzu(t, d, f)
	ohne := Aufwand(d)
	f.Rand = document.Rand{Farbe: randRot, Breite: 16}
	d2 := weissesDokument(t, 1600, 1200)
	if err := d2.SetzeStreifen(st); err != nil {
		t.Fatal(err)
	}
	hinzu(t, d2, f)
	mit := Aufwand(d2)
	t.Logf("Aufwand ohne Rand %.3g, mit Rand %.3g (%.1f-fach)", ohne, mit, mit/ohne)
	if mit > 2.5*ohne { // gemessen 1,4-fach; über jeStueck mit allen Teilen 3,9-fach
		t.Errorf("Aufwand mit Rand %.3g, ohne %.3g: der Rand kopiert alle Teile in jeden Bereich", mit, ohne)
	}
}
