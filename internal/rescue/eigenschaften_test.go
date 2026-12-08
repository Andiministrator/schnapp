// SPDX-License-Identifier: GPL-3.0-or-later

package rescue

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0077: Die Rettungskopie trägt Titel, Autor, Copyright und Beschreibung (Erzeuge → Schreibe → Lies → Anwenden).
func TestRundlaufEigenschaften(t *testing.T) {
	pfad, k := ausgang(t, "datei")
	ort := filepath.Join(t.TempDir(), "state", "schnapp", "rescue")
	original := bild(64, 64)
	d, err := document.Neu(original)
	if err != nil {
		t.Fatal(err)
	}
	e := document.Eigenschaften{Titel: "T", Autor: "A", Copyright: "C", Beschreibung: "eins\nzwei"}
	if err := d.SetzeEigenschaften(e); err != nil {
		t.Fatal(err)
	}
	kp, err := Erzeuge(d, k, time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC))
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
	if neu.Eigenschaften() != e {
		t.Errorf("nach Anwenden %+v", neu.Eigenschaften())
	}
	// Ein Rückgängig nimmt Angaben und Eigenschaften zusammen zurück (Kritik 08.12. K-6).
	if err := neu.Rueckgaengig(); err != nil || !neu.Eigenschaften().Leer() || neu.KannRueckgaengig() {
		t.Errorf("Rückgängig: %v, %+v, weiterer Schritt %v", err, neu.Eigenschaften(), neu.KannRueckgaengig())
	}
}
