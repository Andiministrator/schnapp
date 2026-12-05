// SPDX-License-Identifier: GPL-3.0-or-later

package rescue

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0059 Nachtrag 3 Punkt 7: Die Rettungskopie trägt die Ausgabeskala (Erzeuge → Schreibe → Lies → Anwenden).
func TestRundlaufSkala(t *testing.T) {
	pfad, k := ausgang(t, "datei")
	ort := filepath.Join(t.TempDir(), "state", "schnapp", "rescue")
	original := bild(64, 64)
	d, err := document.Neu(original)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeSkala(document.SkalaProzent(33)); err != nil {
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
	if neu.Skala() != document.SkalaProzent(33) {
		t.Errorf("nach Anwenden Skala %d", neu.Skala())
	}
}
