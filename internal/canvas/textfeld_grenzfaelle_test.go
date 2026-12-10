// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Grenzfälle Karte #320 (Kritik Fable, F-1297 bis F-1302), Gegenproben. Jeder Test beschreibt das Soll; schlägt er fehl, ist der Befund bestätigt.

// K1: Ein gewählter kleiner Text lässt sich mit dem Auswahlwerkzeug an seiner Mitte verschieben. Vor #320 hatte ein
// Text keine Griffe; jetzt liegen die Seitengriffe (Toleranz 6 Fensterpixel) über dem ganzen Schild eines kurzen Texts.
func TestTextfeldGrenzfallKleinerTextVerschieben(t *testing.T) {
	s, _, _ := sitzung(t)
	tx := document.Text{Ort: document.Pt(100, 70), Inhalt: "i", Schriftgrad: 12}
	id, err := s.D.Hinzufuegen(tx)
	if err != nil {
		t.Fatal(err)
	}
	_ = s.D.VergissVerlauf()
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(id)
	g := tx.Grenzen()
	m := document.Pt((g.Min.X+g.Max.X)/2, (g.Min.Y+g.Max.Y)/2)
	t.Logf("Schild %v (Breite %.1f, Höhe %.1f), Mitte %v", g, g.Breite(), g.Hoehe(), m)
	s.Druecken(f(m.X, m.Y), TastePrimaer)
	s.Ziehen(f(m.X+15, m.Y))
	s.Ziehen(f(m.X+30, m.Y))
	s.Loslassen(f(m.X+30, m.Y))
	o, _ := s.D.Objekt(id)
	v := o.(document.Text)
	if v.BreiteGrenze != 0 || v.Ort.X < 120 { // Einrasten darf ein paar Pixel nachziehen
		t.Errorf("Zug an der Mitte des gewählten Texts: Ort %v, feste Breite %v; Soll um rund 30 verschoben, frei",
			v.Ort, v.BreiteGrenze)
	}
}

// K2: Mit dem Textwerkzeug bearbeitet ein Klick auf einen (noch gewählten) kurzen Text diesen Text.
func TestTextfeldGrenzfallKlickAufGewaehltenTextBearbeitet(t *testing.T) {
	s, _, _ := sitzung(t)
	tx := document.Text{Ort: document.Pt(100, 70), Inhalt: "i", Schriftgrad: 12}
	id, _ := s.D.Hinzufuegen(tx)
	_ = s.D.VergissVerlauf()
	s.SetzeWerkzeug(WerkzeugText)
	s.waehleNur(id)
	g := tx.Grenzen()
	m := document.Pt((g.Min.X+g.Max.X)/2, (g.Min.Y+g.Max.Y)/2)
	s.Druecken(f(m.X, m.Y), TastePrimaer)
	s.Loslassen(f(m.X, m.Y))
	if !s.TextLaeuft() {
		t.Errorf("Klick mit dem Textwerkzeug auf die Mitte des gewählten Texts beginnt keine Eingabe")
	}
}

// K3: Das Kästchen „Fixed width“ an einem leeren Text in der Eingabe (eben gesetzt, noch nichts getippt) ergibt ein
// Feld von einem Schriftgrad; danach bricht jedes Wort zwischen Zeichen.
func TestTextfeldGrenzfallFesteBreiteAmLeerenText(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugText)
	if !s.Seitenleiste().MehrOptionen || !s.Stil.MehrOptionen {
		s.SchalteMehrOptionen() // „Fixed width“ steht seit #371 unter „More options“ (der Test sprang sonst stumm)
	}
	s.Druecken(f(20, 20), TastePrimaer)
	s.Loslassen(f(20, 20))
	if !s.Seitenleiste().FesteBreite || !s.KannFesteBreite() {
		t.Fatal("Kästchen am leeren Text nicht angeboten")
	}
	s.SchalteFesteBreite()
	s.Tippe("Hallo Welt")
	tx := textIn(t, s)
	z := strings.Split(tx.Gesetzt(), "\n")
	t.Logf("Breite %v bei Grad %v, Zeilen %q", tx.BreiteGrenze, tx.Schriftgrad, z)
	if len(z) > 2 {
		t.Errorf("„Hallo Welt“ im eben eingeschalteten Feld: %d Zeilen %q (Breite %v = ein Schriftgrad)", len(z), z, tx.BreiteGrenze)
	}
}

// K4 (F-1302): Ein eben gesetzter, leerer Text hat keine Seitengriffe — sie lägen beide über der Einfügemarke; mit dem
// ersten Zeichen kommen sie.
func TestTextfeldGrenzfallGriffeAmLeerenText(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugText)
	s.Druecken(f(60, 60), TastePrimaer)
	s.Loslassen(f(60, 60))
	if gr := Griffe(textIn(t, s)); len(gr) != 0 {
		t.Fatalf("leerer Text in der Eingabe hat %d Griffe, Soll keine (F-1302)", len(gr))
	}
	s.Tippe("a")
	if gr := Griffe(textIn(t, s)); len(gr) != 2 {
		t.Fatalf("nach dem ersten Zeichen %d Griffe, Soll die zwei Seitengriffe", len(gr))
	}
}

// K5: Aufziehen über eine Stauch-Naht: Die feste Breite (Original) enthält den Streifen; in der Ansicht ist das Feld
// so breit wie gezogen. Beobachtung, wie viel Text im Streifen verschwindet.
func TestTextfeldGrenzfallAufziehenUeberNaht(t *testing.T) {
	s, _ := sitzungMitAnsicht(t) // Zuschnitt ab (20,10), Spalten 60..80 fehlen
	s.SetzeWerkzeug(WerkzeugText)
	s.Stil.Schriftgrad = 10
	s.Druecken(f(10, 50), TastePrimaer) // Ansicht (10,50) = Original (30,60)
	s.Ziehen(f(60, 50))
	s.Loslassen(f(110, 50)) // Ansicht 110 = Original 150
	tx := textIn(t, s)
	t.Logf("Ort %v, feste Breite %v (in der Ansicht gezogen: 100)", tx.Ort, tx.BreiteGrenze)
}

// K6: Enter während des Haltens bestätigt den Text; danach darf Ziehen nichts mehr ändern, auch nicht an einem Text,
// der inzwischen wieder bearbeitet wird.
func TestTextfeldGrenzfallEnterWaehrendHalten(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugText)
	s.Druecken(f(60, 60), TastePrimaer)
	s.Tippe("abc")
	s.Enter(false)
	if s.TextLaeuft() {
		t.Fatal("Eingabe läuft noch")
	}
	if !s.TextBearbeiten() { // Enter/F2 an der Auswahl, die Maustaste ist noch unten
		t.Skip("TextBearbeiten nicht möglich")
	}
	s.Ziehen(f(180, 90))
	if tx := textIn(t, s); tx.BreiteGrenze != 0 {
		t.Errorf("Ziehen nach Enter und erneutem Bearbeiten macht ein Textfeld (Breite %v, Ort %v)", tx.BreiteGrenze, tx.Ort)
	}
}

// Im Textwerkzeug bearbeitet ein Klick ins Schild eines breiten gewählten Texts ihn auch nahe der Kante, wo sein
// Seitengriff läge (F-1297); mit dem Auswahlwerkzeug greift dort der Griff.
func TestTextfeldGrenzfallTextwerkzeugBearbeitetAmRand(t *testing.T) {
	s, _, _ := sitzung(t)
	tx := document.Text{Ort: document.Pt(60, 60), Inhalt: "eine breite Zeile", Schriftgrad: 12}
	id, _ := s.D.Hinzufuegen(tx)
	_ = s.D.VergissVerlauf()
	_, rechts := textKanten(tx)
	g := tx.Grenzen()
	p := f(rechts-2, (g.Min.Y+g.Max.Y)/2) // im Schild, 2 px vor der rechten Kante
	s.SetzeWerkzeug(WerkzeugText)
	s.waehleNur(id)
	s.Druecken(p, TastePrimaer)
	s.Loslassen(p)
	if !s.TextLaeuft() {
		t.Fatal("Textwerkzeug: Klick am Rand im Schild beginnt keine Eingabe")
	}
	s.Esc()
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(id)
	zieh(s, p, p.Plus(document.Pt(-20, 0)))
	o, _ := s.D.Objekt(id)
	if o.(document.Text).BreiteGrenze <= 0 {
		t.Error("Auswählen: der Seitengriff am breiten Text greift nicht")
	}
}

// F-1649 (Mutant TF7): Ein verlorenes Loslassen nach dem Setzen eines Texts lässt das Aufziehen nicht weiterlaufen. Ein
// Druck mit der Pipette neben das Bild nimmt keine Farbe und lässt die Eingabe laufen; ein Ziehen danach macht kein
// Textfeld aus dem Text.
func TestTextfeldDruckBeendetAufziehen(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugText)
	s.Druecken(f(60, 60), TastePrimaer) // kein Loslassen (Zeiger-Cancel ohne Ereignis)
	s.Tippe("abc")
	if !s.SchaltePipette() {
		t.Fatal("Pipette nicht einschaltbar")
	}
	s.Druecken(f(2, 2), TastePrimaer) // neben dem Bild: keine Farbe, die Eingabe bleibt
	if !s.TextLaeuft() {
		t.Fatal("Eingabe beendet; der Test braucht sie laufend")
	}
	s.Ziehen(f(180, 90))
	if tx := textIn(t, s); tx.BreiteGrenze != 0 {
		t.Errorf("Ziehen nach neuem Druck macht ein Textfeld (Breite %v, Ort %v)", tx.BreiteGrenze, tx.Ort)
	}
}
