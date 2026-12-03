// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"slices"
	"testing"
)

// gruppe34 gruppiert die Kästen 3 und 4 (liegen schon zusammen).
func gruppe34(t *testing.T) (*Sitzung, int) {
	t.Helper()
	s := fuenfKaesten(t)
	s.WaehleEbene(3)
	s.WaehleEbeneMehr(4, true)
	if ok, _ := s.GruppierenZusammen(); !ok {
		t.Fatal("nicht gruppiert")
	}
	return s, s.GruppeVon(3)
}

// ADR-0032 Nachtrag 3 Punkt 3: OrdneEbeneIn legt eine Zeile in eine Gruppe (Stelle und Gruppe ein Schritt), nimmt sie
// heraus (der Rest einer Zweiergruppe verliert die Kennung im selben Schritt), lehnt eine Gruppe ohne zwei Mitglieder
// ab; OrdnenAendert meldet ohne Änderung falsch.
func TestOrdneEbeneIn(t *testing.T) {
	s, g := gruppe34(t)
	// Liste von oben: 5, 4, 3, 2, 1; Slot 2 = zwischen 4 und 3
	vor := s.D.Stand()
	if !s.OrdnenAendert([]int{1}, 2, g, true) || !s.OrdneEbeneIn(1, 2, g) {
		t.Fatal("Ablegen in die Gruppe abgelehnt")
	}
	if f := folge(s); !slices.Equal(f, []int{2, 3, 1, 4, 5}) || s.GruppeVon(1) != g {
		t.Fatalf("Folge %v, Gruppe %d", f, s.GruppeVon(1))
	}
	if !s.Rueckgaengig() || s.D.Stand() != vor || s.GruppeVon(1) != 0 || !slices.Equal(folge(s), []int{1, 2, 3, 4, 5}) {
		t.Fatalf("Rückgängig: Folge %v, Gruppe %d", folge(s), s.GruppeVon(1))
	}
	// heraus: 4 unter alles (Slot 5); 3 bleibt allein und verliert die Kennung
	if !s.OrdneEbeneIn(4, 5, 0) {
		t.Fatal("heraus abgelehnt")
	}
	if f := folge(s); !slices.Equal(f, []int{4, 1, 2, 3, 5}) || s.GruppeVon(4) != 0 {
		t.Fatalf("Folge %v", f)
	}
	if o, _ := s.D.Objekt(3); o.Ebenenwerte().Gruppe != 0 {
		t.Error("Rest der Zweiergruppe behält die Kennung")
	}
	if !s.Rueckgaengig() || s.GruppeVon(3) != g || s.GruppeVon(4) != g {
		t.Fatal("Rückgängig stellt die Gruppe nicht her")
	}
	// gleiche Stelle, gleiche Gruppe: keine Änderung
	if s.OrdnenAendert([]int{4}, 1, g, true) || s.OrdneEbeneIn(4, 1, g) {
		t.Error("Ablegen an der eigenen Stelle meldet eine Änderung")
	}
	// gleiche Stelle, aber heraus: Änderung ohne Umordnen
	if !s.OrdnenAendert([]int{4}, 1, 0, true) {
		t.Error("Herausnehmen an der eigenen Stelle ohne Änderung gemeldet")
	}
	// keine neue Gruppe aus der Liste
	if s.OrdneEbeneIn(1, 0, 99) || s.OrdnenAendert([]int{1}, 0, 99, true) {
		t.Error("unbekannte Gruppe angenommen")
	}
	// Block (ohne inGruppe): die eigene Stelle ändert nichts (F-1284)
	if s.OrdnenAendert([]int{4, 3}, 1, 0, false) {
		t.Error("Block an der eigenen Stelle meldet eine Änderung")
	}
}

// ADR-0032 Nachtrag 3 Punkt 1: Das Kontextmenü einer Zeile wählt mit Werkzeug Auswählen; eine gewählte unter mehreren
// wird Hauptauswahl, die anderen bleiben; die Kopfzeile wählt die Gruppe, das Bild hebt die Auswahl auf. Während des
// Speicherns geht keins auf.
func TestKontextEbene(t *testing.T) {
	s, g := gruppe34(t)
	s.SetzeWerkzeug(WerkzeugPfeil)
	s.pipette = true
	if !s.KontextEbene(2) || s.Werkzeug != WerkzeugAuswahl || s.Auswahl != 2 || s.AnzahlGewaehlt() != 1 || s.pipette {
		t.Fatalf("Werkzeug %v, Auswahl %d (%d), Pipette %v", s.Werkzeug, s.Auswahl, s.AnzahlGewaehlt(), s.pipette)
	}
	s.WaehleEbeneMehr(1, true)
	if !s.KontextEbene(2) || s.Auswahl != 2 || !s.IstGewaehlt(1) {
		t.Fatalf("gewählte als Hauptauswahl: Auswahl %d, 1 gewählt %v", s.Auswahl, s.IstGewaehlt(1))
	}
	if !s.KontextEbene(5) || s.IstGewaehlt(1) || s.Auswahl != 5 {
		t.Error("nicht gewählte steht nicht allein")
	}
	if !s.KontextGruppe(g) || !s.IstGewaehlt(3) || !s.IstGewaehlt(4) {
		t.Error("Kopfzeile wählt die Gruppe nicht")
	}
	if !s.KontextBild() || s.Auswahl != 0 || s.AnzahlGewaehlt() != 0 {
		t.Error("Bild hebt die Auswahl nicht auf")
	}
	if s.KontextEbene(99) {
		t.Error("unbekannte Kennung")
	}
	s.SpeichernJetzt()
	if s.KontextEbene(2) || s.KontextGruppe(g) || s.KontextBild() {
		t.Error("Kontextmenü während des Speicherns")
	}
}

// Kritik #424 K-1: Eine verwaiste Gruppenkennung (Partner gelöscht) zählt beim Ablegen nicht; an der eigenen Stelle
// ohne Gruppe ändert sich nichts, kein leerer Schritt. In eine bestehende Gruppe kommt die Zeile trotzdem.
func TestOrdneEbeneInVerwaisteKennung(t *testing.T) {
	s, _ := gruppe34(t)
	s.WaehleEbene(4)
	if !s.Loeschen() || !slices.Equal(folge(s), []int{1, 2, 3, 5}) {
		t.Fatalf("Vorlauf: Folge %v", folge(s))
	}
	vor := s.D.Stand()
	if s.OrdnenAendert([]int{3}, 1, 0, true) || s.OrdneEbeneIn(3, 1, 0) || s.D.Stand() != vor {
		t.Error("Ablegen an der eigenen Stelle mit verwaister Kennung meldet eine Änderung")
	}
	// Gruppe 1+2 anlegen, 3 hineinlegen: es bekommt deren Kennung
	s.WaehleEbene(1)
	s.WaehleEbeneMehr(2, true)
	s.GruppierenZusammen()
	g := s.GruppeVon(1)
	if !s.OrdneEbeneIn(3, 3, g) || s.GruppeVon(3) != g {
		t.Errorf("verwaiste Zeile kommt nicht in die Gruppe: %d (Soll %d), Folge %v", s.GruppeVon(3), g, folge(s))
	}
}
