// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// namen liefert die Namen der Zeilen.
func namen(z []FarbZeile) []FarbzielName {
	var r []FarbzielName
	for _, x := range z {
		r = append(r, x.Name)
	}
	return r
}

func gleicheNamen(a, b []FarbzielName) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Je Werkzeug nur die Farbziele, die es setzen kann, benannt nach der Regel (ADR-0031 Nachtrag 17 Punkt 2).
func TestFarbZeilenJeWerkzeug(t *testing.T) {
	s, _, _ := sitzung(t)
	for _, fall := range []struct {
		w    Werkzeug
		soll []FarbzielName
	}{
		{WerkzeugKasten, []FarbzielName{ZielRand, ZielFuellung, ZielSchatten}},
		{WerkzeugEllipse, []FarbzielName{ZielRand, ZielFuellung, ZielSchatten}},
		// Rand an Pfeil, Freihand, Nummer, Text und Sprechblase, nicht am Textmarker (ADR-0021 Nachtrag 31 Punkt 7).
		{WerkzeugPfeil, []FarbzielName{ZielFuellung, ZielRand, ZielSchatten}},
		{WerkzeugFreihand, []FarbzielName{ZielFuellung, ZielRand, ZielSchatten}},
		{WerkzeugTextmarker, []FarbzielName{ZielFuellung, ZielSchatten}},
		{WerkzeugNummer, []FarbzielName{ZielFuellung, ZielRand, ZielSchatten}},
		{WerkzeugText, []FarbzielName{ZielSchrift, ZielRand, ZielFuellung, ZielSchatten}},
		{WerkzeugSprechblase, []FarbzielName{ZielSchrift, ZielRand, ZielFuellung, ZielSchatten}},
		{WerkzeugStempel, []FarbzielName{ZielZeichen, ZielFuellung, ZielSchatten}},
		{WerkzeugLupe, []FarbzielName{ZielRand, ZielSchatten}},
		{WerkzeugSpotlight, []FarbzielName{ZielRand, ZielAbdunklung}},
		{WerkzeugSchwaerzen, nil},
	} {
		s.SetzeWerkzeug(fall.w)
		if g := namen(s.FarbZeilen()); !gleicheNamen(g, fall.soll) {
			t.Errorf("Werkzeug %v: Zeilen %v, Soll %v", fall.w, g, fall.soll)
		}
	}
	// Ein gewähltes Objekt geht dem Werkzeug vor: der Kasten der Sitzung bei Werkzeug Auswählen.
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(s.D.Objekte()[0].Kennung())
	if g := namen(s.FarbZeilen()); !gleicheNamen(g, []FarbzielName{ZielRand, ZielFuellung, ZielSchatten}) {
		t.Errorf("gewählter Kasten: %v", g)
	}
}

// Das Kästchen der Füllung schaltet zwischen der Farbe und „keine“ und stellt die Deckkraft wieder her; der Farbton
// bleibt; je ein Rückgängig-Schritt; das aktive Feld bleibt (ADR-0031 Nachtrag 17 Punkt 3).
func TestFarbzielKaestchenFuellung(t *testing.T) {
	s, kasten, _ := sitzung(t)
	mitRand(t, s, kasten)
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(kasten)
	halb := color.NRGBA{R: 10, G: 20, B: 30, A: 128}
	s.SetzeFeld(FeldFuellung)
	s.SetzeFarbe(halb)
	s.SetzeFeld(FeldVordergrund)
	_ = s.D.VergissVerlauf()
	if !s.SchalteFarbziel(FeldFuellung) {
		t.Fatal("Ausschalten ohne Änderung")
	}
	o, _ := s.D.Objekt(kasten)
	if f := o.(document.Kasten).Fuellung; f.A != 0 || f.R != 10 || f.G != 20 || f.B != 30 {
		t.Fatalf("aus: Füllung %v, Soll Farbton mit Deckkraft 0", f)
	}
	if s.AktivesFeld() != FeldVordergrund {
		t.Errorf("aktives Feld %v nach dem Kästchen, Soll Vordergrund", s.AktivesFeld())
	}
	if z := s.FarbZeilen(); z[1].An {
		t.Error("Zeile Füllung zeigt an")
	}
	if !s.SchalteFarbziel(FeldFuellung) {
		t.Fatal("Einschalten ohne Änderung")
	}
	o, _ = s.D.Objekt(kasten)
	if f := o.(document.Kasten).Fuellung; f != halb {
		t.Fatalf("an: Füllung %v, Soll %v (gemerkte Deckkraft)", f, halb)
	}
	if n := schritte(t, s); n != 2 {
		t.Errorf("%d Schritte, Soll 2", n)
	}
}

// Ohne gemerkte Deckkraft schaltet das Kästchen deckend ein; ein Ziel ohne Kästchen (Schrift, Strich eines Pfeils)
// schaltet nicht; der Rand eines Rechtecks ist abschaltbar.
func TestFarbzielKaestchenOhneMerker(t *testing.T) {
	s, kasten, pfeil := sitzung(t)
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(kasten)
	o, _ := s.D.Objekt(kasten)
	if o.(document.Kasten).Strich.Farbe.A != 0 { // der Testkasten hat keinen sichtbaren Rand
		t.Fatalf("Voraussetzung: Rand %v", o.(document.Kasten).Strich.Farbe)
	}
	if !s.SchalteFarbziel(FeldVordergrund) {
		t.Fatal("Rand einschalten ohne Änderung")
	}
	o, _ = s.D.Objekt(kasten)
	if o.(document.Kasten).Strich.Farbe.A != 255 {
		t.Fatalf("Rand %v, Soll deckend", o.(document.Kasten).Strich.Farbe)
	}
	s.waehleNur(pfeil)
	if s.SchalteFarbziel(FeldVordergrund) {
		t.Error("Strich eines Pfeils ließ sich ausschalten")
	}
}

// Das Kästchen „Schatten“ schaltet den Schatten wie bisher der Schalter „Shadow“.
func TestFarbzielKaestchenSchatten(t *testing.T) {
	s, kasten, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(kasten)
	if !s.SchalteFarbziel(FeldSchatten) || !s.Schatten().An {
		t.Fatal("Schatten nicht eingeschaltet")
	}
	z := s.FarbZeilen()
	if !z[len(z)-1].An {
		t.Error("Zeile Schatten zeigt aus")
	}
	if !s.SchalteFarbziel(FeldSchatten) || s.Schatten().An {
		t.Fatal("Schatten nicht ausgeschaltet")
	}
}

// mitRand gibt dem Kasten id einen sichtbaren Rand: Rand und Füllung sind dann beide abschaltbar (Q-6).
func mitRand(t *testing.T, s *Sitzung, id int) {
	t.Helper()
	o, _ := s.D.Objekt(id)
	k := o.(document.Kasten)
	k.Strich = document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 2}
	if err := s.D.Ersetzen(k); err != nil {
		t.Fatal(err)
	}
}
