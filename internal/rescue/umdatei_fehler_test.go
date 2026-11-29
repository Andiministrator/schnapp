// SPDX-License-Identifier: GPL-3.0-or-later

package rescue

// F-1151: Scheitert aendere erst nach dem eigenen Schreiben der Datei (library.ErrIndex beim Schlagworte-Setzen, vom
// Aufrufer mit NachSchreiben gekennzeichnet), zieht UmDatei die Kopie trotzdem nach und reicht den Fehler weiter. Ein
// ungekennzeichneter Fehler (etwa library.ErrGeaendert: ein fremder Schreiber hat ersetzt) zieht nicht nach (Kritik
// #415 K-1). Mutanten: scripts/mutanten/rescue.json (N16 bis N19).

import (
	"errors"
	"os"
	"testing"
)

var errNurIndex = errors.New("Index nicht aktualisiert")

func TestUmDateiZiehtNachFehlerNachDemSchreibenNach(t *testing.T) {
	pfad, ort, _ := aufnahmeMitKopie(t)
	err := UmDatei(ort, pfad, func(unv func() bool) error {
		if !unv() {
			t.Fatal("Stand vor dem Lesen nicht bestätigt")
		}
		ueberschreibe(t, pfad, "bild mit neuem schlagwort, länger als vorher")
		return NachSchreiben(errNurIndex)
	})
	if !errors.Is(err, errNurIndex) {
		t.Fatalf("Fehler von aendere nicht weitergereicht: %v", err)
	}
	k, err := KennungVon(pfad)
	if err != nil {
		t.Fatal(err)
	}
	kp, err := Lies(ort, pfad)
	if err != nil {
		t.Fatal(err)
	}
	if !kp.Datei.Gleich(k) {
		t.Errorf("Kopie trägt nach Schreiben mit Indexfehler nicht die neue Kennung")
	}
}

// Kritik #415 K-1: Ersetzt ein fremder Schreiber die Datei nach der Bestätigung und aendere scheitert deshalb (ohne
// Kennzeichnung), behält die Kopie die alte Kennung.
func TestUmDateiZiehtBeiFremdemErsetzenMitFehlerNichtNach(t *testing.T) {
	pfad, ort, _ := aufnahmeMitKopie(t)
	k0, err := KennungVon(pfad)
	if err != nil {
		t.Fatal(err)
	}
	errGeaendert := errors.New("Datei geändert")
	err = UmDatei(ort, pfad, func(unv func() bool) error {
		unv()
		ueberschreibe(t, pfad, "fremder Stand mit anderen Beschriftungen")
		return errGeaendert
	})
	if !errors.Is(err, errGeaendert) {
		t.Fatalf("Fehler von aendere nicht weitergereicht: %v", err)
	}
	kp, err := Lies(ort, pfad)
	if err != nil {
		t.Fatal(err)
	}
	if !kp.Datei.Gleich(k0) {
		t.Errorf("Kopie an den fremden Stand gebunden")
	}
}

func TestUmDateiLaesstKopieBeiFehlerOhneSchreiben(t *testing.T) {
	pfad, ort, _ := aufnahmeMitKopie(t)
	k0, err := KennungVon(pfad)
	if err != nil {
		t.Fatal(err)
	}
	err = UmDatei(ort, pfad, func(unv func() bool) error {
		unv()
		return NachSchreiben(errNurIndex)
	})
	if !errors.Is(err, errNurIndex) {
		t.Fatalf("Fehler von aendere nicht weitergereicht: %v", err)
	}
	kp, err := Lies(ort, pfad)
	if err != nil {
		t.Fatal(err)
	}
	if !kp.Datei.Gleich(k0) {
		t.Errorf("Kopie verlor die passende Kennung")
	}
}

// Kritik #415 K-2: Ist die Datei nach dem Schreiben weg, kommt der Fehler trotzdem durch.
func TestUmDateiDateiWegFehlerKommtDurch(t *testing.T) {
	pfad, ort, _ := aufnahmeMitKopie(t)
	err := UmDatei(ort, pfad, func(unv func() bool) error {
		unv()
		if err := os.Remove(pfad); err != nil {
			t.Fatal(err)
		}
		return NachSchreiben(errNurIndex)
	})
	if !errors.Is(err, errNurIndex) {
		t.Errorf("Fehler verschluckt: %v", err)
	}
}

func TestNachSchreibenNilBleibtNil(t *testing.T) {
	if NachSchreiben(nil) != nil {
		t.Error("NachSchreiben(nil) ist nicht nil")
	}
}
