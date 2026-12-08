// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0077 Punkt 4: Setzen ist ein Rückgängig-Schritt, gleiche Angaben sind keiner, zu lange werden abgelehnt.
func TestSitzungEigenschaften(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 20, 10)))
	if err != nil {
		t.Fatal(err)
	}
	s := NeueSitzung(d)
	e := document.Eigenschaften{Titel: " Titel ", Autor: "A"}
	if !s.SetzeEigenschaften(e) || d.Eigenschaften().Titel != "Titel" || !d.KannRueckgaengig() {
		t.Fatalf("Setzen: %+v", d.Eigenschaften())
	}
	if s.SetzeEigenschaften(e) {
		t.Error("gleiche Angaben noch einmal sind ein Schritt")
	}
	if s.SetzeEigenschaften(document.Eigenschaften{Titel: strings.Repeat("x", document.MaxEigenschaftZeile+1)}) {
		t.Error("zu langer Titel gesetzt")
	}
	if err := d.Rueckgaengig(); err != nil || !d.Eigenschaften().Leer() {
		t.Errorf("Rückgängig: %v %+v", err, d.Eigenschaften())
	}
}
