// SPDX-License-Identifier: GPL-3.0-or-later

package rescue

import (
	"errors"
	"image/color"
	"path/filepath"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0060 Punkt 8: Die Rettungskopie trägt die Bildeffekte (Erzeuge → Schreibe → Lies → Anwenden).
func TestRundlaufBildeffekte(t *testing.T) {
	pfad, k := ausgang(t, "datei")
	ort := filepath.Join(t.TempDir(), "state", "schnapp", "rescue")
	original := bild(64, 64)
	d, err := document.Neu(original)
	if err != nil {
		t.Fatal(err)
	}
	e := document.Bildeffekte{Rahmen: 2, RahmenFarbe: color.NRGBA{R: 9, A: 255}, Ecken: 5,
		Schatten: document.Schatten{An: true, Winkel: 90, Laenge: 3, Weich: 2, Farbe: color.NRGBA{A: 99}}}
	if err := d.SetzeBildeffekte(e); err != nil {
		t.Fatal(err)
	}
	kp, err := Erzeuge(d, k, time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if err := Schreibe(ort, kp); err != nil {
		t.Fatal(err)
	}
	gelesen, err := Lies(ort, pfad)
	if err != nil {
		t.Fatal(err)
	}
	neu, err := document.Neu(original)
	if err != nil {
		t.Fatal(err)
	}
	if err := Anwenden(neu, gelesen, nil); err != nil {
		t.Fatal(err)
	}
	if neu.Bildeffekte() != e {
		t.Errorf("nach Anwenden %+v", neu.Bildeffekte())
	}
}

// Die Prüfung (Budget) sieht die Effekte schon am Abzug: Lehnt sie ab, bleibt das Dokument unverändert (Kritik
// 88ed9135, Mutant KM10).
func TestAnwendenPrueftEffekte(t *testing.T) {
	pfad, k := ausgang(t, "datei")
	ort := filepath.Join(t.TempDir(), "state", "schnapp", "rescue")
	original := bild(64, 64)
	d, err := document.Neu(original)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeBildeffekte(document.Bildeffekte{Ecken: 5}); err != nil {
		t.Fatal(err)
	}
	kp, err := Erzeuge(d, k, time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if err := Schreibe(ort, kp); err != nil {
		t.Fatal(err)
	}
	gelesen, err := Lies(ort, pfad)
	if err != nil {
		t.Fatal(err)
	}
	neu, err := document.Neu(original)
	if err != nil {
		t.Fatal(err)
	}
	abgelehnt := errors.New("zu aufwendig")
	err = Anwenden(neu, gelesen, func(p *document.Dokument) error {
		if !p.Bildeffekte().Leer() {
			return abgelehnt
		}
		return nil
	})
	if !errors.Is(err, abgelehnt) || !neu.Bildeffekte().Leer() || neu.KannRueckgaengig() {
		t.Errorf("Anwenden %v, Effekte %+v", err, neu.Bildeffekte())
	}
}
