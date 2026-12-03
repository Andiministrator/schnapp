// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"math"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// textIn liefert den Text der laufenden Eingabe.
func textIn(t *testing.T, s *Sitzung) document.Text {
	t.Helper()
	tx, ok := s.TextObjekt()
	if !ok {
		t.Fatal("keine Texteingabe")
	}
	return tx
}

// Ziehen mit dem Textwerkzeug zieht ein Textfeld auf: Ort links oben, feste Breite = Breite des Rahmens, die Höhe zählt
// nicht; danach läuft die Texteingabe (ADR-0021 Nachtrag 30 Punkt 2).
func TestTextfeldAufziehen(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugText)
	s.Druecken(f(150, 30), TastePrimaer)
	s.Ziehen(f(100, 50))
	s.Loslassen(f(20, 90)) // nach links unten: der Ort ist trotzdem die linke obere Ecke
	if !s.TextLaeuft() {
		t.Fatal("Texteingabe läuft nicht")
	}
	tx := textIn(t, s)
	if !nah(tx.Ort, document.Pt(20, 30)) || math.Abs(tx.BreiteGrenze-130) > 1e-9 {
		t.Fatalf("Ort %v, Breite %v; Soll (20, 30), 130", tx.Ort, tx.BreiteGrenze)
	}
	s.Tippe("eins zwei drei vier fünf sechs sieben acht neun zehn")
	s.Enter(false)
	o := letztes(t, s).(document.Text)
	if o.BreiteGrenze != 130 || len(o.Zeilen()) < 2 {
		t.Fatalf("bestätigt: Breite %v, %d Zeilen", o.BreiteGrenze, len(o.Zeilen()))
	}
	if n := schritte(t, s); n != 1 {
		t.Errorf("%d Rückgängig-Schritte, Soll 1", n)
	}
}

// Ein Klick (und ein Zug unter MinObjekt) setzt freien Text an der Druckstelle; die Breite folgt dem Zug auch zurück.
func TestTextfeldKlickBleibtFrei(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugText)
	s.Druecken(f(60, 60), TastePrimaer)
	s.Loslassen(f(60, 60))
	if tx := textIn(t, s); tx.BreiteGrenze != 0 || !nah(tx.Ort, document.Pt(60, 60)) {
		t.Fatalf("Klick: %+v", tx)
	}
	s.Esc()
	s.Druecken(f(60, 60), TastePrimaer)
	s.Ziehen(f(140, 60))
	if tx := textIn(t, s); tx.BreiteGrenze != 80 {
		t.Fatalf("beim Ziehen Breite %v, Soll 80", tx.BreiteGrenze)
	}
	s.Ziehen(f(60+MinObjekt/2, 62))
	s.Loslassen(f(60+MinObjekt/2, 62))
	if tx := textIn(t, s); tx.BreiteGrenze != 0 || !nah(tx.Ort, document.Pt(60, 60)) {
		t.Fatalf("kurzer Zug: %+v, Soll freier Text an der Druckstelle", tx)
	}
	// Nach dem Loslassen zieht nichts mehr am Text.
	s.Ziehen(f(190, 90))
	if tx := textIn(t, s); tx.BreiteGrenze != 0 {
		t.Fatalf("nach dem Loslassen Breite %v", tx.BreiteGrenze)
	}
}

// Ein schmaler Rahmen ergibt mindestens einen Schriftgrad Breite.
func TestTextfeldMindestbreite(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugText)
	s.Stil.Schriftgrad = 40
	s.Druecken(f(60, 20), TastePrimaer)
	s.Loslassen(f(60+MinObjekt+1, 60))
	if tx := textIn(t, s); tx.BreiteGrenze != 40 {
		t.Fatalf("Breite %v, Soll ein Schriftgrad (40)", tx.BreiteGrenze)
	}
}

// Die Seitengriffe setzen die feste Breite: rechts hält die linke Kante, links die rechte; ein freier Text wird so zum
// Textfeld. Ein Griff-Zug ist ein Rückgängig-Schritt (ADR-0021 Nachtrag 30 Punkt 4).
func TestTextfeldSeitengriffe(t *testing.T) {
	s, _, _ := sitzung(t)
	id, err := s.D.Hinzufuegen(document.Text{Ort: document.Pt(60, 60), Inhalt: "eins zwei drei", Schriftgrad: 12})
	if err != nil {
		t.Fatal(err)
	}
	_ = s.D.VergissVerlauf()
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(id)
	o, _ := s.D.Objekt(id)
	links, rechts := textKanten(o.(document.Text))
	d := document.TextInnenabstand * 12
	g := o.(document.Text).Grenzen()
	my := (g.Min.Y + g.Max.Y) / 2
	// rechter Griff um 20 nach links: feste Breite = alte Blockbreite − 20, Ort bleibt
	block := rechts - links - 2*d
	zieh(s, f(rechts, my), f(rechts-20, my))
	tx, _ := s.D.Objekt(id)
	if v := tx.(document.Text); math.Abs(v.BreiteGrenze-(block-20)) > 1e-6 || v.Ort.X != 60 {
		t.Fatalf("rechter Griff: Ort %v, Breite %v, Soll 60, %v", v.Ort, v.BreiteGrenze, block-20)
	}
	if n := schritte(t, s); n != 1 {
		t.Errorf("%d Schritte nach dem Griff, Soll 1", n)
	}
	// linker Griff um 10 nach rechts: die rechte Kante bleibt
	o, _ = s.D.Objekt(id)
	links, rechts = textKanten(o.(document.Text))
	g = o.(document.Text).Grenzen() // umgebrochen ist das Feld höher, der Griff sitzt tiefer
	my = (g.Min.Y + g.Max.Y) / 2
	zieh(s, f(links, my), f(links+10, my))
	tx, _ = s.D.Objekt(id)
	v := tx.(document.Text)
	if math.Abs(v.Ort.X-70) > 1e-6 || math.Abs(v.Ort.X+v.BreiteGrenze+d-rechts) > 1e-6 {
		t.Fatalf("linker Griff: Ort %v, Breite %v, rechte Kante %v (Soll %v)", v.Ort, v.BreiteGrenze, v.Ort.X+v.BreiteGrenze+d, rechts)
	}
	// über die Gegenseite: mindestens ein Schriftgrad, die rechte Kante bleibt
	links, rechts = textKanten(v)
	g = v.Grenzen()
	my = (g.Min.Y + g.Max.Y) / 2
	zieh(s, f(links, my), f(rechts+30, my))
	tx, _ = s.D.Objekt(id)
	if v := tx.(document.Text); v.BreiteGrenze != 12 || math.Abs(v.Ort.X+12+d-rechts) > 1e-6 {
		t.Fatalf("über die Gegenseite: Ort %v, Breite %v", v.Ort, v.BreiteGrenze)
	}
}

// Das Kästchen „Fixed width“ macht einen gewählten Text zum Textfeld mit der Breite seines Blocks und wieder frei, je
// ein Rückgängig-Schritt; in der Texteingabe gehört es zur Eingabe (ADR-0021 Nachtrag 30 Punkt 5).
func TestTextfeldKaestchen(t *testing.T) {
	s, _, _ := sitzung(t)
	id, _ := s.D.Hinzufuegen(document.Text{Ort: document.Pt(60, 60), Inhalt: "eins zwei", Schriftgrad: 12})
	_ = s.D.VergissVerlauf()
	s.SetzeWerkzeug(WerkzeugAuswahl)
	if s.KannFesteBreite() {
		t.Fatal("ohne Auswahl wirkt das Kästchen")
	}
	s.waehleNur(id)
	s.SchalteMehrOptionen() // „Fixed width“ ist eine seltene Einstellung (ADR-0031 Nachtrag 18)
	if _, an := s.FesteBreite(); an || !s.KannFesteBreite() || !s.Seitenleiste().FesteBreite {
		t.Fatalf("gewählter freier Text: an %v, kann %v, Leiste %v", an, s.KannFesteBreite(), s.Seitenleiste().FesteBreite)
	}
	o, _ := s.D.Objekt(id)
	block := max(o.(document.Text).FeldBreite(), FeldStartGrade*12) // kurzer Text: Startbreite (F-1298)
	if !s.SchalteFesteBreite() {
		t.Fatal("Einschalten ohne Änderung")
	}
	if b, an := s.FesteBreite(); !an || b != block {
		t.Fatalf("eingeschaltet: %v %v, Soll %v", b, an, block)
	}
	if !s.SchalteFesteBreite() {
		t.Fatal("Ausschalten ohne Änderung")
	}
	if _, an := s.FesteBreite(); an {
		t.Fatal("ausgeschaltet noch Textfeld")
	}
	if n := schritte(t, s); n != 2 {
		t.Errorf("%d Schritte, Soll 2", n)
	}
	// In der Eingabe: kein eigener Schritt.
	s.SetzeWerkzeug(WerkzeugText)
	s.Druecken(f(20, 20), TastePrimaer)
	s.Loslassen(f(20, 20))
	s.Tippe("neu")
	s.SchalteFesteBreite()
	if b, an := s.FesteBreite(); !an || b <= 0 {
		t.Fatalf("in der Eingabe: %v %v", b, an)
	}
	s.Enter(false)
	if n := schritte(t, s); n != 3 {
		t.Errorf("nach der Eingabe %d Schritte, Soll 3", n)
	}
	// Mindestens ein Schriftgrad: ein Text aus einem schmalen Zeichen.
	id2, _ := s.D.Hinzufuegen(document.Text{Ort: document.Pt(20, 80), Inhalt: "i", Schriftgrad: 30})
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(id2)
	s.SchalteFesteBreite()
	if b, _ := s.FesteBreite(); b != 180 { // 10 Schriftgrade = 300, begrenzt auf den Bildrand (200 − 20)
		t.Errorf("schmaler Text: Breite %v, Soll 180", b)
	}
	// Ein langer Text behält die Breite seines Blocks, auch über die Startbreite hinaus.
	id3, _ := s.D.Hinzufuegen(document.Text{Ort: document.Pt(0, 10), Inhalt: "eine lange Zeile mit vielen Wörtern", Schriftgrad: 8})
	s.waehleNur(id3)
	o3, _ := s.D.Objekt(id3)
	s.SchalteFesteBreite()
	if b, _ := s.FesteBreite(); b != o3.(document.Text).FeldBreite() {
		t.Errorf("langer Text: Breite %v, Soll %v (Block)", b, o3.(document.Text).FeldBreite())
	}
}

// Ein verlorenes Loslassen (Zeiger-Cancel ohne Release) zieht kein Textfeld weiter: Der nächste Druck auf den Text
// bearbeitet ihn, Ziehen ändert seine Breite nicht. Ebenso nach Esc während des Haltens (Abbrechen).
func TestTextfeldVerlorenesLoslassen(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugText)
	s.Druecken(f(60, 60), TastePrimaer)
	s.Tippe("abc")                      // kein Loslassen
	s.Druecken(f(62, 62), TastePrimaer) // bestätigt „abc“ und öffnet ihn wieder zur Bearbeitung
	s.Ziehen(f(180, 70))
	if tx := textIn(t, s); tx.BreiteGrenze != 0 {
		t.Fatalf("nach verlorenem Loslassen Breite %v, Soll 0", tx.BreiteGrenze)
	}
	s.Loslassen(f(180, 70))
	s.Enter(false)
	s.Druecken(f(20, 80), TastePrimaer)
	s.Abbrechen()
	s.Ziehen(f(120, 80))
	if tx := textIn(t, s); tx.BreiteGrenze != 0 {
		t.Fatalf("nach Abbrechen Breite %v, Soll 0", tx.BreiteGrenze)
	}
}

// Ohne feste Breite ist die Breite des Felds die längste Zeile, nicht die letzte.
func TestTextfeldBreiteMehrzeilig(t *testing.T) {
	tx := document.Text{Ort: document.Pt(0, 0), Inhalt: "eine lange Zeile\nkurz", Schriftgrad: 12}
	if b, soll := tx.FeldBreite(), tx.Vorschub("eine lange Zeile"); b != soll {
		t.Fatalf("FeldBreite %v, Soll %v", b, soll)
	}
}

// Ein Seitengriff ändert nur die Breite: Er zeigt keine waagrechte Hilfslinie, auch wenn der Zeiger an einer Kante
// einrastet (ADR-0021 Nachtrag 30 Punkt 4).
func TestTextfeldGriffOhneWaagrechteLinie(t *testing.T) {
	s, _, _ := sitzung(t)
	tx := document.Text{Ort: document.Pt(60, 40), Inhalt: "eins zwei", Schriftgrad: 12}
	g := tx.Grenzen()
	tx.Ort.Y += 50 - (g.Min.Y+g.Max.Y)/2 // Griffhöhe genau auf der Unterkante des Kastens (y = 50)
	id, _ := s.D.Hinzufuegen(tx)
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(id)
	_, rechts := textKanten(tx)
	s.Druecken(f(rechts, 50), TastePrimaer)
	s.Ziehen(f(rechts+5, 50))
	for _, l := range s.Hilfslinien() {
		if l.Waagrecht {
			t.Errorf("waagrechte Hilfslinie bei %v am Seitengriff", l.Lage)
		}
	}
	s.Loslassen(f(rechts+5, 50))
}
