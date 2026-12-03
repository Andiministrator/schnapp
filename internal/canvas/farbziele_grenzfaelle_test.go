// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Grenzfälle des Kästchens der Farbzeilen (ADR-0031 Nachtrag 17 Punkt 3). Jeder Test prüft das gewollte Verhalten;
// festgelegt nach der Sitzungs-QA vom 02.12.2026 (Q-1 bis Q-6).

func fuellungVon(t *testing.T, s *Sitzung, id int) color.NRGBA {
	t.Helper()
	o, ok := s.D.Objekt(id)
	if !ok {
		t.Fatalf("Objekt %d fehlt", id)
	}
	return o.(document.Kasten).Fuellung
}

// G1: Bei mehreren gewählten behält jedes Objekt seinen Farbton, wenn das Kästchen aus- und wieder einschaltet
// (wie KeineFuellung seit F-948).
func TestFarbzielKaestchenMehrereBehaeltFarbton(t *testing.T) {
	s, k1, _ := sitzung(t)
	mitRand(t, s, k1)
	gruen := color.NRGBA{G: 200, A: 255}
	k2, err := s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(60, 10), document.Pt(90, 50)), Fuellung: gruen,
		Strich: document.Strich{Farbe: color.NRGBA{B: 200, A: 255}, Breite: 2}})
	if err != nil {
		t.Fatal(err)
	}
	_ = s.D.VergissVerlauf()
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(k1)
	if !s.SchalteGewaehlt(k2) || s.AnzahlGewaehlt() != 2 {
		t.Fatalf("Voraussetzung: %d gewählt", s.AnzahlGewaehlt())
	}
	vor1, vor2 := fuellungVon(t, s, k1), fuellungVon(t, s, k2)
	if !s.SchalteFarbziel(FeldFuellung) {
		t.Fatal("Ausschalten ohne Änderung")
	}
	for _, x := range []struct {
		id  int
		vor color.NRGBA
	}{{k1, vor1}, {k2, vor2}} {
		f := fuellungVon(t, s, x.id)
		if f.A != 0 {
			t.Errorf("aus: Objekt %d Füllung %v, Soll Deckkraft 0", x.id, f)
		}
		if f.R != x.vor.R || f.G != x.vor.G || f.B != x.vor.B {
			t.Errorf("aus: Objekt %d Farbton %v, Soll der eigene %v", x.id, f, x.vor)
		}
	}
	if !s.SchalteFarbziel(FeldFuellung) {
		t.Fatal("Einschalten ohne Änderung")
	}
	if f := fuellungVon(t, s, k1); f != vor1 {
		t.Errorf("an: Objekt %d Füllung %v, Soll %v", k1, f, vor1)
	}
	if f := fuellungVon(t, s, k2); f != vor2 {
		t.Errorf("an: Objekt %d Füllung %v, Soll %v", k2, f, vor2)
	}
	if n := schritte(t, s); n != 2 {
		t.Errorf("%d Schritte, Soll 2", n)
	}
}

// G2: Ohne Objekt (nur Werkzeug) ändert das Kästchen den Stil des Werkzeugs; die Rückgabe sagt es („Liefert, ob sich
// etwas geändert hat“).
func TestFarbzielKaestchenNurWerkzeugMeldetAenderung(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugKasten)
	if !s.SchalteFarbziel(FeldFuellung) { // erst eine Füllung, sonst ist der Rand das letzte Sichtbare (Q-6)
		t.Fatal("Füllung einschalten ohne Änderung")
	}
	vor := s.Farbe(FeldVordergrund)
	if vor.A == 0 {
		t.Fatalf("Voraussetzung: Rand des Werkzeugs %v", vor)
	}
	ok := s.SchalteFarbziel(FeldVordergrund)
	nach := s.Farbe(FeldVordergrund)
	if nach.A != 0 {
		t.Fatalf("Rand des Werkzeugs %v, Soll Deckkraft 0", nach)
	}
	if !ok {
		t.Error("Stil geändert, Rückgabe false")
	}
}

// G3: In der Texteingabe gehört das Schalten zur Eingabe; die Rückgabe meldet die Änderung.
func TestFarbzielKaestchenTexteingabe(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugText)
	s.Druecken(f(120, 20), TastePrimaer)
	s.Loslassen(f(120, 20))
	if !s.TextLaeuft() {
		t.Fatal("Voraussetzung: keine Texteingabe")
	}
	s.Tippe("a")
	vor := s.Farbe(FeldFuellung)
	if vor.A == 0 {
		t.Fatalf("Voraussetzung: Schild %v", vor)
	}
	ok := s.SchalteFarbziel(FeldFuellung)
	if !s.TextLaeuft() {
		t.Fatal("Texteingabe beendet")
	}
	if nach := s.Farbe(FeldFuellung); nach.A != 0 {
		t.Fatalf("Schild %v, Soll Deckkraft 0", nach)
	}
	if !ok {
		t.Error("Schild in der Eingabe geändert, Rückgabe false")
	}
	s.TextBestaetigen()
	if n := schritte(t, s); n != 1 {
		t.Errorf("%d Schritte, Soll 1 (Teil der Eingabe)", n)
	}
}

// G4: Das Kästchen eines anderen Felds lässt den gemerkten Farbton des aktiven Felds stehen (Grau verliert beim
// Ziehen den Ton nicht, ADR-0021 Nachtrag 9 Punkt 3) — „das aktive Feld des Farbwählers bleibt“.
func TestFarbzielKaestchenLaesstGemerktenFarbton(t *testing.T) {
	s, kasten, _ := sitzung(t)
	mitRand(t, s, kasten) // sonst ist die Füllung das letzte Sichtbare und das Kästchen gesperrt (Q-6)
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(kasten)
	s.SetzeFeld(FeldVordergrund)
	if !s.BeginneFarbZug() {
		t.Fatal("kein Farbzug")
	}
	s.FarbZugHSV(HSV{H: 200, S: 0, V: 0.5}, 255) // Grau mit gemerktem Ton 200
	s.BeendeFarbZug()
	if h := s.FarbeHSV().H; h != 200 {
		t.Fatalf("Voraussetzung: Ton %v", h)
	}
	s.SchalteFarbziel(FeldFuellung)
	if s.AktivesFeld() != FeldVordergrund {
		t.Fatalf("aktives Feld %v", s.AktivesFeld())
	}
	if h := s.FarbeHSV().H; h != 200 {
		t.Errorf("Ton des aktiven Felds %v nach dem Kästchen der Füllung, Soll 200", h)
	}
}

// G5: Der Merker des Kästchens gilt einmal (ADR-0031 Nachtrag 17 Punkt 10 b): Wurde die Füllung danach auf anderem Weg
// (Deckkraft-Feld 0 %) ausgeschaltet, schaltet das Kästchen deckend ein, nicht mit der alten Deckkraft.
func TestFarbzielKaestchenVeralteterMerker(t *testing.T) {
	s, kasten, _ := sitzung(t)
	mitRand(t, s, kasten) // sonst ist die Füllung das letzte Sichtbare und das Kästchen gesperrt (Q-6)
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(kasten)
	s.SetzeFeld(FeldFuellung)
	s.SetzeFarbe(color.NRGBA{R: 10, G: 20, B: 30, A: 128})
	s.SchalteFarbziel(FeldFuellung) // aus, merkt 128
	s.SchalteFarbziel(FeldFuellung) // an, 128
	if !s.SetzeDeckkraftText("80") {
		t.Fatal("Deckkraft 80")
	}
	zuletzt := fuellungVon(t, s, kasten).A
	if !s.SetzeDeckkraftText("0") { // aus über das Deckkraft-Feld
		t.Fatal("Deckkraft 0")
	}
	s.SchalteFarbziel(FeldFuellung) // an: der Merker vom ersten Ausschalten ist verbraucht, also deckend
	if a := fuellungVon(t, s, kasten).A; a != 255 || zuletzt == 128 {
		t.Errorf("an: Deckkraft %d, Soll deckend 255 (der alte Merker 128 gilt nicht mehr; zuletzt sichtbar %d)", a, zuletzt)
	}
}

// G6: Rand und Füllung des Rechteck-Werkzeugs nicht beide aus (ADR-0031 Nachtrag 17 Punkt 10 c): Ist die Füllung keine,
// ist das Kästchen des Rands gesperrt; der nächste Kasten ist sichtbar.
func TestFarbzielKaestchenBeidesAusNeuerKasten(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugKasten)
	s.SchalteFarbziel(FeldVordergrund)
	if s.Farbe(FeldFuellung).A != 0 {
		t.Fatalf("Voraussetzung: Füllung %v", s.Farbe(FeldFuellung))
	}
	n := len(s.D.Objekte())
	s.Druecken(f(110, 60), TastePrimaer)
	s.Ziehen(f(150, 90))
	s.Loslassen(f(150, 90))
	os := s.D.Objekte()
	if len(os) != n+1 {
		t.Logf("kein neues Objekt (%d → %d)", n, len(os))
		return
	}
	k := os[len(os)-1].(document.Kasten)
	if k.Strich.Farbe.A == 0 && k.Fuellung.A == 0 {
		t.Errorf("neuer Kasten ohne sichtbaren Rand und ohne Füllung angelegt: %+v", k)
	}
}

// G7: Das Feld Schatten als aktives Feld übersteht das Kästchen eines anderen Felds.
func TestFarbzielKaestchenFeldSchattenBleibt(t *testing.T) {
	s, kasten, _ := sitzung(t)
	mitRand(t, s, kasten)
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(kasten)
	if !s.SchalteFarbziel(FeldSchatten) || !s.SetzeFeld(FeldSchatten) {
		t.Fatal("Voraussetzung: Feld Schatten")
	}
	s.SchalteFarbziel(FeldFuellung)
	if s.AktivesFeld() != FeldSchatten {
		t.Errorf("aktives Feld %v, Soll Schatten", s.AktivesFeld())
	}
	if fuellungVon(t, s, kasten).A != 0 {
		t.Error("Füllung nicht aus")
	}
	if !s.Schatten().An {
		t.Error("Schatten aus")
	}
}

// G8: Ein Rechteck mit Füllung, aber ohne sichtbaren Rand: das Kästchen der Füllung ist gesperrt (letztes Sichtbares),
// das des Rands nicht (ADR-0031 Nachtrag 17 Punkt 10 c).
func TestFarbzielKaestchenLetztesSichtbaresGesperrt(t *testing.T) {
	s, kasten, _ := sitzung(t) // der Testkasten: Füllung schwarz, Rand unsichtbar
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(kasten)
	z := s.FarbZeilen()
	if z[0].Name != ZielRand || !z[0].Abschaltbar || z[0].Gesperrt || z[1].Name != ZielFuellung || !z[1].Abschaltbar || !z[1].Gesperrt {
		t.Fatalf("Zeilen %+v: Rand abschaltbar, Füllung gesperrt erwartet", z)
	}
	if s.SchalteFarbziel(FeldFuellung) {
		t.Error("die letzte sichtbare Füllung ließ sich ausschalten")
	}
}
