// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Verify #330 (Fable, V-2 bis V-4): Regressionstests aus den Proben des Prüfers.

func spotMitSchatten(schatten bool) document.Kasten {
	k := document.Kasten{Bereich: document.R(document.Pt(80, 20), document.Pt(160, 80)), Aussen: true,
		Fuellung: color.NRGBA{A: 128}}
	if schatten {
		k.Ebene.Schatten = document.StandardSchatten(1)
	}
	return k
}

// F-1113: Ein Spotlight mit Schatten aus einer Datei zeigt keinen Schatten; das Feld Schatten ist nicht wählbar.
func TestSpotlightSchattenAusDatei(t *testing.T) {
	s, _, _ := sitzung(t)
	id, err := s.D.Hinzufuegen(spotMitSchatten(true))
	if err != nil {
		t.Fatal(err)
	}
	s.waehleNur(id)
	i := s.Seitenleiste()
	t.Logf("OhneSchatten=%v Schatten().An=%v", i.OhneSchatten, s.Schatten().An)
	if s.Schatten().An {
		t.Errorf("Leiste/Farbwähler sehen einen eingeschalteten Schatten am Spotlight (Reiter „Shadow“ im Farbwähler)")
	}
	if s.SetzeFeld(FeldSchatten) {
		t.Errorf("Feld Schatten wählbar am Spotlight, AktivesFeld=%v", s.AktivesFeld())
		vor := s.D.Stand()
		s.SetzeFarbe(color.NRGBA{R: 255, A: 255})
		o, _ := s.D.Objekt(id)
		t.Logf("nach SetzeFarbe: Stand geändert=%v Schatten=%+v", s.D.Stand() != vor, o.Ebenenwerte().Schatten)
	}
}

// F-1112: Bei Spotlight und Kasten gewählt zählt der Schatten-Schalter nur den Kasten.
func TestSpotlightMehrfachOhneSchatten(t *testing.T) {
	s, k, _ := sitzung(t)
	id, err := s.D.Hinzufuegen(spotMitSchatten(false))
	if err != nil {
		t.Fatal(err)
	}
	s.waehleNur(k)
	s.SchalteGewaehlt(id)
	if n := s.AnzahlGewaehlt(); n != 2 {
		t.Fatalf("%d gewählt", n)
	}
	i := s.Seitenleiste()
	if i.OhneSchatten {
		t.Error("gemischte Auswahl ohne Schatten-Abschnitt")
	}
	if !s.SchalteSchatten() {
		t.Fatal("Schalten ging nicht")
	}
	o, _ := s.D.Objekt(id)
	ok2, _ := s.D.Objekt(k)
	t.Logf("Spotlight Schatten.An=%v, Kasten Schatten.An=%v, Gemischt=%v", o.Ebenenwerte().Schatten.An, ok2.Ebenenwerte().Schatten.An, s.Gemischt(EigSchatten))
	if o.Ebenenwerte().Schatten.An {
		t.Errorf("Spotlight hat über die Mehrfachauswahl einen Schatten bekommen (wirkt nicht, einzeln nicht mehr abschaltbar)")
	}
	// zweiter Druck: schaltet er wirklich aus?
	s.SchalteSchatten()
	o, _ = s.D.Objekt(id)
	ok2, _ = s.D.Objekt(k)
	t.Logf("nach 2. Schalten: Spotlight %v, Kasten %v", o.Ebenenwerte().Schatten.An, ok2.Ebenenwerte().Schatten.An)

	// Umgekehrt: Spotlight trägt Schatten (Datei), Kasten nicht: Schalter soll den Kasten einschalten.
	s2, k2, _ := sitzung(t)
	id2, _ := s2.D.Hinzufuegen(spotMitSchatten(true))
	s2.waehleNur(id2)
	s2.SchalteGewaehlt(k2)
	t.Logf("Fall B: Hauptauswahl=%d (Kasten %d), Schatten().An=%v Gemischt=%v", s2.Auswahl, k2, s2.Schatten().An, s2.Gemischt(EigSchatten))
	// Nur Spotlights mit Schatten + Kasten ohne — alle "an" bis auf den Kasten.
	// Fall C: Kasten mit Schatten + Spotlight ohne: Kästchen zeigt „teils“, erster Klick schaltet (unsichtbar) das Spotlight ein.
	s3, k3, _ := sitzung(t)
	id3, _ := s3.D.Hinzufuegen(spotMitSchatten(false))
	s3.waehleNur(k3)
	s3.SchalteSchatten() // Kasten an
	s3.SchalteGewaehlt(id3)
	kb, _ := s3.D.Objekt(k3)
	t.Logf("Fall C vorher: Kasten an=%v Gemischt=%v", kb.Ebenenwerte().Schatten.An, s3.Gemischt(EigSchatten))
	if s3.Gemischt(EigSchatten) {
		t.Errorf("Fall C: Kästchen „Shadow“ zeigt gemischt, obwohl das einzige schattenfähige Objekt einen hat")
	}
	s3.SchalteSchatten()
	kb, _ = s3.D.Objekt(k3)
	sb, _ := s3.D.Objekt(id3)
	t.Logf("Fall C nach Klick: Kasten an=%v Spotlight an=%v", kb.Ebenenwerte().Schatten.An, sb.Ebenenwerte().Schatten.An)
	if kb.Ebenenwerte().Schatten.An {
		t.Errorf("Fall C: ein Klick auf das Kästchen schaltet den Schatten des Kastens nicht aus (er schaltet nur das Spotlight unsichtbar ein)")
	}
}

// F-1114: Ein Griff auf der Gegenkante hält das Spotlight 1 px breit, statt auf die Ausgangsgröße zu springen.
func TestSpotlightGriffAnDerGegenkante(t *testing.T) {
	s, _, _ := sitzung(t)
	id, _ := s.D.Hinzufuegen(spotMitSchatten(false))
	s.waehleNur(id)
	// Griff O liegt bei (160, 50)
	s.SetzeAlt(true) // ohne Einrasten
	s.Druecken(f(160, 50), TastePrimaer)
	s.Ziehen(f(120, 50))
	o, _ := s.D.Objekt(id)
	t.Logf("Mitte des Zugs: %+v", o.(document.Kasten).Bereich)
	s.Ziehen(f(80, 50)) // genau auf die Gegenkante
	o, _ = s.D.Objekt(id)
	b := o.(document.Kasten).Bereich
	t.Logf("auf der Gegenkante: %+v", b)
	if b.Breite() == 0 {
		t.Error("flach")
	}
	if b.Breite() == 80 {
		t.Errorf("Zug springt auf der Gegenkante auf die Ausgangsbreite zurück (vorher 40)")
	}
	s.Ziehen(f(60, 50)) // umgeklappt
	o, _ = s.D.Objekt(id)
	t.Logf("umgeklappt: %+v", o.(document.Kasten).Bereich)
	s.Loslassen(f(60, 50))
	o, _ = s.D.Objekt(id)
	if b := o.(document.Kasten).Bereich; b != document.R(document.Pt(60, 20), document.Pt(80, 80)) {
		t.Errorf("Umklappen: %+v", b)
	}
	// Loslassen genau auf der Gegenkante
	s.Druecken(f(60, 50), TastePrimaer) // Griff W
	s.Ziehen(f(70, 50))
	s.Ziehen(f(80, 50))
	s.Loslassen(f(80, 50))
	o, _ = s.D.Objekt(id)
	t.Logf("losgelassen auf Gegenkante: %+v zieht=%v", o.(document.Kasten).Bereich, s.Zieht())
}
