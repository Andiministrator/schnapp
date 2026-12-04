// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// bereichSitzung ist eine Sitzung mit Zoom 1 ohne Versatz (Fensterpunkt = Ansichtspunkt) und dem Werkzeug Bereich auf
// einem Bild w × h: hellgrauer Grund, darin ein dunkles Feld (20..40, 20..40) als „Inhalt“.
func bereichSitzung(t *testing.T, w, h int) *Sitzung {
	t.Helper()
	b := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.NRGBA{R: 0xEE, G: 0xEE, B: 0xEE, A: 0xFF}
			if x >= 20 && x < 40 && y >= 20 && y < 40 {
				c = color.NRGBA{R: uint8(x * 3), G: uint8(y * 5), B: 0x10, A: 0xFF}
			}
			b.SetNRGBA(x, y, c)
		}
	}
	d, err := document.Neu(b)
	if err != nil {
		t.Fatal(err)
	}
	s := NeueSitzung(d)
	s.Abb = Abbildung{Zoom: 1}
	s.eingepasst = false
	s.SetzeWerkzeug(WerkzeugBereich)
	return s
}

// Ein Zug zieht einen Bereich auf, ohne das Dokument anzufassen; er ist kein Schritt und kein Objekt (ADR-0063 Punkt 2).
func TestBereichAufziehen(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	vor := s.D.Stand()
	s.Druecken(document.Pt(10, 12), TastePrimaer)
	s.Ziehen(document.Pt(30, 30))
	if _, ok := s.Bereich(); ok {
		t.Error("während des Zugs wirken Handlungen schon auf den Bereich")
	}
	if _, _, _, ok := s.BereichZeigen(); !ok || s.BereichGriffe() {
		t.Error("während des Aufziehens: gezeigt ohne Griffe erwartet")
	}
	s.Ziehen(document.Pt(50, 42))
	s.Loslassen(document.Pt(50, 42))
	b, ok := s.Bereich()
	if !ok || b.Rahmen != rechteck(10, 12, 50, 42) || b.Form != BereichRechteck {
		t.Fatalf("Bereich %+v %v", b, ok)
	}
	if !s.BereichGriffe() {
		t.Error("ein stehender Bereich zeigt Griffe")
	}
	if i := s.Seitenleiste(); !i.Bereich || i.Farbe {
		t.Errorf("Leiste: Bereich %v, Farbe %v", i.Bereich, i.Farbe)
	}
	if s.D.Stand() != vor || len(s.D.Objekte()) != 0 || s.D.KannRueckgaengig() {
		t.Error("der Bereich hat das Dokument geändert")
	}
	if px, ok := s.BereichPixel(); !ok || px != image.Rect(10, 12, 50, 42) {
		t.Errorf("Pixel %v %v", px, ok)
	}
}

// Umschalt macht ein Quadrat bzw. einen Kreis, am Bildrand so groß, wie Platz ist; die Form kommt aus der Leiste.
func TestBereichUmschaltUndForm(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	if !s.SetzeBereichForm(BereichEllipse) || s.BereichFormJetzt() != BereichEllipse {
		t.Fatal("Form nicht gesetzt")
	}
	s.Umschalt = true
	ziehe(s, document.Pt(60, 50), document.Pt(95, 60))
	b, ok := s.Bereich()
	// Quadrat in Richtung des Zeigers: Seite 35, nach unten nur 30 Platz → 30.
	if !ok || b.Form != BereichEllipse || b.Rahmen != rechteck(60, 50, 90, 80) {
		t.Errorf("Kreis %+v %v, erwartet 60,50–90,80", b, ok)
	}
	s.Umschalt = false
	s.SetzeBereichForm(BereichRechteck)
	if b, _ := s.Bereich(); b.Form != BereichRechteck {
		t.Error("ein stehender Bereich nimmt die Form der Leiste an")
	}
	if s.SetzeBereichForm(BereichForm(7)) {
		t.Error("unbekannte Form angenommen")
	}
}

// Klick daneben, Esc, ein anderes Werkzeug verwerfen den Bereich; ein Klick hinein lässt ihn stehen; unter MinObjekt
// verfällt er; ein abgebrochener Zug stellt den alten her.
func TestBereichVerwerfen(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(10, 10), document.Pt(40, 40))
	ziehe(s, document.Pt(20, 20), document.Pt(20, 20)) // Klick hinein
	if !s.BereichSteht() {
		t.Fatal("Klick in den Bereich hat ihn verworfen")
	}
	ziehe(s, document.Pt(70, 70), document.Pt(70.5, 70)) // Klick daneben im Bild
	if s.BereichSteht() {
		t.Error("Klick daneben lässt ihn stehen")
	}
	ziehe(s, document.Pt(10, 10), document.Pt(40, 40))
	ziehe(s, document.Pt(150, 150), document.Pt(150, 150)) // Klick neben das Bild
	if s.BereichSteht() {
		t.Error("Klick neben das Bild lässt ihn stehen")
	}
	ziehe(s, document.Pt(10, 10), document.Pt(40, 40))
	s.Esc()
	if s.BereichSteht() || s.Werkzeug != WerkzeugBereich {
		t.Errorf("Esc: steht %v, Werkzeug %v", s.BereichSteht(), s.Werkzeug)
	}
	ziehe(s, document.Pt(10, 10), document.Pt(40, 40))
	s.SetzeWerkzeug(WerkzeugBereich) // dasselbe Werkzeug: bleibt
	if !s.BereichSteht() {
		t.Error("dasselbe Werkzeug verwirft")
	}
	s.SetzeWerkzeug(WerkzeugKasten)
	s.SetzeWerkzeug(WerkzeugBereich)
	if s.BereichSteht() {
		t.Error("Werkzeugwechsel lässt ihn stehen")
	}
	ziehe(s, document.Pt(10, 10), document.Pt(14, 40)) // 4 px breit < MinObjekt
	if s.BereichSteht() {
		t.Error("zu schmaler Bereich steht")
	}
	ziehe(s, document.Pt(10, 10), document.Pt(40, 40))
	s.Druecken(document.Pt(60, 60), TastePrimaer)
	s.Ziehen(document.Pt(80, 70))
	s.Abbrechen()
	if b, ok := s.Bereich(); !ok || b.Rahmen != rechteck(10, 10, 40, 40) {
		t.Errorf("nach Abbruch %+v %v", b, ok)
	}
}

// Griffe ändern Kanten, Ziehen im Bereich verschiebt ihn und hält ihn im Bild; der Zeiger zeigt beides.
func TestBereichGriffUndVerschieben(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(10, 10), document.Pt(40, 40))
	p := document.Pt(40, 25)
	if z := s.Zeiger(&p); z != ZeigerOW {
		t.Errorf("Zeiger am Griff O %v", z)
	}
	ziehe(s, document.Pt(41, 26), document.Pt(60, 26)) // Griff O, 1 px daneben
	if b, _ := s.Bereich(); b.Rahmen != rechteck(10, 10, 60, 40) {
		t.Errorf("Griff O: %+v", b.Rahmen)
	}
	ziehe(s, document.Pt(9, 9), document.Pt(5, 2)) // Griff NW
	if b, _ := s.Bereich(); b.Rahmen != rechteck(5, 2, 60, 40) {
		t.Errorf("Griff NW: %+v", b.Rahmen)
	}
	m := document.Pt(30, 20)
	if z := s.Zeiger(&m); z != ZeigerVerschieben {
		t.Errorf("Zeiger im Bereich %v", z)
	}
	ziehe(s, document.Pt(30, 20), document.Pt(130, 90)) // weit über den Rand: bleibt im Bild
	if b, _ := s.Bereich(); b.Rahmen != rechteck(45, 42, 100, 80) {
		t.Errorf("verschoben %+v, erwartet 45,42–100,80", b.Rahmen)
	}
	if s.D.KannRueckgaengig() {
		t.Error("Griff oder Verschieben ist ein Schritt geworden")
	}
}

// Schwärzen, Verpixeln, Weichzeichnen wirken auf den Rechteck-Bereich wie die Werkzeuge (ein Schritt, endgültig); die
// Ellipse lehnt es in Teil a ab, ohne etwas zu ändern.
func TestBereichSchwaerzen(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(18, 18), document.Pt(42, 42))
	vor := s.D.Stand()
	if g := s.BereichSchwaerzen(SchwaerzSchwarz); g != BereichGeht {
		t.Fatalf("Grund %v", g)
	}
	if s.D.Stand() == vor || !s.D.VerlaufMitSchwaerzung() {
		t.Fatal("nicht geschwärzt")
	}
	bild := s.D.Ansichtsbild()
	if c := bild.NRGBAAt(30, 30); c != (color.NRGBA{A: 0xFF}) {
		t.Errorf("Pixel im Bereich %v, schwarz erwartet", c)
	}
	if c := bild.NRGBAAt(50, 50); c.R != 0xEE {
		t.Errorf("Pixel außerhalb %v geändert", c)
	}
	if !s.BereichSteht() {
		t.Error("der Bereich bleibt nach dem Schwärzen stehen")
	}
	s.Rueckgaengig()
	if s.D.KannRueckgaengig() || s.D.Ansichtsbild().NRGBAAt(30, 30).A != 0xFF || s.D.Ansichtsbild().NRGBAAt(30, 30).R == 0 {
		t.Error("nicht ein Schritt")
	}
	s.SetzeBereichForm(BereichEllipse)
	if g := s.BereichSchwaerzenGrund(SchwaerzSchwarz); g != BereichNurRechteck {
		t.Errorf("Ellipse: Grund %v", g)
	}
	st := s.D.Stand()
	if g := s.BereichSchwaerzen(SchwaerzMosaik); g != BereichNurRechteck || s.D.Stand() != st {
		t.Errorf("Ellipse geschwärzt: %v", g)
	}
	s.BereichVerwerfen()
	if g := s.BereichSchwaerzen(SchwaerzSchwarz); g != BereichFehlt {
		t.Errorf("ohne Bereich: %v", g)
	}
}

// Zu schmal zum Verpixeln: geschwärzt, gemeldet mit der gewollten Art.
func TestBereichSchwaerzenErsatz(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(10, 10), document.Pt(16, 60)) // 6 px breit: über MinObjekt, unter MinBlock
	if g := s.BereichSchwaerzen(SchwaerzMosaik); g != BereichGeht {
		t.Fatalf("Grund %v", g)
	}
	if a, ok := s.NimmErsetzt(); !ok || a != SchwaerzMosaik {
		t.Errorf("Ersatz %v %v", a, ok)
	}
}

// Zuschneiden nimmt den umgebenden Rahmen (auch der Ellipse), ein Schritt; danach steht kein Bereich mehr.
func TestBereichZuschneiden(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	s.SetzeBereichForm(BereichEllipse)
	ziehe(s, document.Pt(10, 20), document.Pt(60, 50))
	if !s.KannBereichZuschneiden() || !s.BereichZuschneiden() {
		t.Fatal("nicht zugeschnitten")
	}
	if z := s.D.Zuschnitt(); z != image.Rect(10, 20, 60, 50) {
		t.Errorf("Zuschnitt %v", z)
	}
	if s.BereichSteht() {
		t.Error("Bereich steht nach dem Zuschneiden noch")
	}
	s.Rueckgaengig()
	if z := s.D.Zuschnitt(); z != image.Rect(0, 0, 100, 80) {
		t.Errorf("nach Rückgängig %v", z)
	}
	ziehe(s, document.Pt(0, 0), document.Pt(100, 80)) // die ganze Ansicht: nichts zu tun
	if s.KannBereichZuschneiden() {
		t.Error("Zuschneiden auf die ganze Ansicht angeboten")
	}
}

// Ein Rückgängig, das die Ansicht ändert, verwirft den Bereich (er steht in Ansichtskoordinaten).
func TestBereichEndetMitAnsicht(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(10, 20), document.Pt(60, 50))
	s.BereichZuschneiden()
	ziehe(s, document.Pt(5, 5), document.Pt(30, 20))
	if !s.BereichSteht() {
		t.Fatal("kein Bereich")
	}
	s.Rueckgaengig()
	if s.BereichSteht() {
		t.Error("nach Rückgängig des Zuschnitts steht der Bereich noch")
	}
}

// Löschen legt eine Abdeckung an: Kasten bzw. Ellipse ohne Rand in der häufigsten Randfarbe; das Original bleibt, ein
// Schritt (ADR-0063 Punkt 3a).
func TestBereichAbdecken(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(15.4, 15.6), document.Pt(45.2, 44.5))
	b, _ := s.Bereich()
	orig := s.D.Original().Pix[0:4]
	vor := s.D.Stand()
	id, g := s.BereichAbdecken(b, "Erased")
	if g != BereichGeht || id == 0 {
		t.Fatalf("Grund %v id %d", g, id)
	}
	o, _ := s.D.Objekt(id)
	k, ok := o.(document.Kasten)
	if !ok {
		t.Fatalf("Objekt %T", o)
	}
	if k.Bereich != rechteck(15, 15, 46, 45) || k.Form != document.FormRechteck || k.Aussen {
		t.Errorf("Kasten %+v", k.Bereich)
	}
	if k.Fuellung != (color.NRGBA{R: 0xEE, G: 0xEE, B: 0xEE, A: 0xFF}) || k.Strich.Breite != 0 || k.Strich.Farbe.A != 0 {
		t.Errorf("Füllung %v, Strich %+v", k.Fuellung, k.Strich)
	}
	if k.Name != "Erased" {
		t.Errorf("Name %q", k.Name)
	}
	if s.D.Original().Pix[0] != orig[0] || s.D.VerlaufMitSchwaerzung() {
		t.Error("das Original wurde angefasst")
	}
	s.Rueckgaengig()
	if s.D.Stand() != vor || len(s.D.Objekte()) != 0 {
		t.Error("nicht ein Schritt")
	}
	s.SetzeBereichForm(BereichEllipse)
	b, _ = s.Bereich()
	id, _ = s.BereichAbdecken(b, "")
	o, _ = s.D.Objekt(id)
	if k := o.(document.Kasten); k.Form != document.FormEllipse || k.Bereich != b.Rahmen {
		t.Errorf("Ellipse %+v %v", k.Bereich, k.Form)
	}
}

// Die Abdeckung steht im Original: über einem Zuschnitt um dessen Versatz verschoben.
func TestBereichAbdeckenImZuschnitt(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(10, 10), document.Pt(90, 70))
	s.BereichZuschneiden()
	ziehe(s, document.Pt(5, 5), document.Pt(25, 25))
	b, _ := s.Bereich()
	id, _ := s.BereichAbdecken(b, "")
	o, _ := s.D.Objekt(id)
	if k := o.(document.Kasten); k.Bereich != rechteck(15, 15, 35, 35) {
		t.Errorf("Kasten %+v, erwartet 15,15–35,35", k.Bereich)
	}
}

// RandFarbe: häufigste Farbe am Rand, ohne durchsichtige; keine → Weiß; Gleichstand → kleinerer Wert.
func TestRandFarbe(t *testing.T) {
	bild := image.NewNRGBA(image.Rect(0, 0, 10, 10))
	rot := color.NRGBA{R: 0xFF, A: 0xFF}
	blau := color.NRGBA{B: 0xFF, A: 0xFF}
	for x := range 10 {
		for y := range 10 {
			bild.SetNRGBA(x, y, blau)
		}
	}
	for x := 2; x < 8; x++ {
		bild.SetNRGBA(x, 2, rot) // obere Kante des Bereichs 2..8 rot, der Rest blau
	}
	bild.SetNRGBA(5, 5, rot)
	b := Bereich{Rahmen: rechteck(2, 2, 8, 8)}
	if c := RandFarbe(bild, b); c != blau {
		t.Errorf("Mehrheit: %v", c)
	}
	for x := 2; x < 8; x++ {
		bild.SetNRGBA(x, 7, rot)
		bild.SetNRGBA(x, 3, rot) // Inneres zählt nicht
	}
	// Rand: oben 6 rot, unten 6 rot, links und rechts je 4 blau → rot gewinnt.
	if c := RandFarbe(bild, b); c != rot {
		t.Errorf("Rand ohne Inneres: %v", c)
	}
	leer := image.NewNRGBA(image.Rect(0, 0, 10, 10)) // ganz durchsichtig (Rand der Leinwand)
	// Flacher Bereich (zwei Zeilen): unten 6 rot, oben 3 rot und 3 blau → rot; ohne die untere Zeile wäre es ein
	// Gleichstand (blau).
	flach := image.NewNRGBA(image.Rect(0, 0, 10, 10))
	for x := range 10 {
		for y := range 10 {
			c := blau
			if y == 3 || y == 2 && x < 5 {
				c = rot
			}
			flach.SetNRGBA(x, y, c)
		}
	}
	if c := RandFarbe(flach, Bereich{Rahmen: rechteck(2, 2, 8, 4)}); c != rot {
		t.Errorf("untere Kante: %v", c)
	}
	if c := RandFarbe(leer, b); c != (color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}) {
		t.Errorf("durchsichtig: %v, Weiß erwartet", c)
	}
	halb := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	for x := range 4 {
		for y := range 4 {
			c := blau
			if x < 2 {
				c = rot
			}
			c.A = 0x80
			halb.SetNRGBA(x, y, c)
		}
	}
	// 6 rot, 6 blau am Rand: Gleichstand → der kleinere Wert (blau); deckend.
	if c := RandFarbe(halb, Bereich{Rahmen: rechteck(0, 0, 4, 4)}); c != blau {
		t.Errorf("Gleichstand: %v", c)
	}
	el := Bereich{Form: BereichEllipse, Rahmen: rechteck(0, 0, 10, 10)}
	ring := image.NewNRGBA(image.Rect(0, 0, 10, 10))
	for x := range 10 {
		for y := range 10 {
			c := rot
			if el.PixelDrin(x, y) && !(x == 0 || y == 0 || x == 9 || y == 9) {
				c = blau
			}
			ring.SetNRGBA(x, y, c)
		}
	}
	ring.SetNRGBA(5, 5, rot)
	if c := RandFarbe(ring, el); c != blau && c != rot {
		t.Errorf("Ellipse: %v", c)
	}
}

// Der Bereich enthält bei der Ellipse nur das Oval; Rechtsklick hinein öffnet sein Menü.
func TestBereichEnthaeltUndKontext(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	s.SetzeBereichForm(BereichEllipse)
	ziehe(s, document.Pt(10, 10), document.Pt(50, 50))
	if !s.BereichEnthaelt(document.Pt(30, 30)) || s.BereichEnthaelt(document.Pt(12, 12)) {
		t.Error("Ellipse enthält falsch")
	}
	b, _ := s.Bereich()
	if b.PixelDrin(10, 10) || !b.PixelDrin(29, 29) {
		t.Error("PixelDrin")
	}
	if !s.KontextBereich(document.Pt(30, 30)) || s.KontextBereich(document.Pt(70, 70)) {
		t.Error("Kontext")
	}
	if p, ok := s.BereichAnker(); !ok || p != document.Pt(30, 30) {
		t.Errorf("Anker %v %v", p, ok)
	}
	if _, err := s.D.Hinzufuegen(document.Kasten{Bereich: rechteck(60, 60, 75, 75),
		Fuellung: color.NRGBA{R: 0xFF, A: 0xFF}}); err != nil {
		t.Fatal(err)
	}
	// Daneben, auch auf einem Objekt: das Menü des Bilds; das Werkzeug Bereich wählt keine Objekte (ohneGriffe).
	if offen, objekt := s.KontextBei(document.Pt(70, 70)); !offen || objekt || s.Auswahl != 0 {
		t.Errorf("Rechtsklick daneben: Menü des Bilds erwartet, Auswahl %d", s.Auswahl)
	}
}
