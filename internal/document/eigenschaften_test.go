// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

// ADR-0077 Punkt 1 (QA 08.12. Q-3): Setzen ist ein Schritt, gleiche Angaben keiner, Laden ohne Schritt, Abzug trägt
// sie, SetzeAngabenMit nimmt sie in den Schritt der übrigen Angaben.
func TestEigenschaftenImDokument(t *testing.T) {
	d, err := Neu(image.NewNRGBA(image.Rect(0, 0, 8, 6)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.LadeEigenschaften(Eigenschaften{Autor: "A"}); err != nil || d.KannRueckgaengig() {
		t.Fatalf("Laden: %v, Schritt %v", err, d.KannRueckgaengig())
	}
	if err := d.LadeEigenschaften(Eigenschaften{Autor: " A"}); err == nil {
		t.Error("Laden nimmt Leerraum am Rand")
	}
	if err := d.SetzeEigenschaften(Eigenschaften{Titel: " T\x00 ", Autor: "A"}); err != nil || d.Eigenschaften().Titel != "T" {
		t.Fatalf("Setzen: %v %+v", err, d.Eigenschaften())
	}
	vor := d.Stand()
	if err := d.SetzeEigenschaften(Eigenschaften{Titel: "T", Autor: "A"}); err != nil || d.Stand() != vor {
		t.Error("gleiche Angaben sind ein Schritt")
	}
	a, err := d.Abzug()
	if err != nil || a.Eigenschaften() != d.Eigenschaften() {
		t.Errorf("Abzug: %v %+v", err, a.Eigenschaften())
	}
	if err := d.SetzeAngabenMit(nil, d.Zuschnitt(), nil, d.Kante(), color.NRGBA{}, Skala{}, Bildeffekte{},
		Eigenschaften{Copyright: "C"}); err != nil || d.Eigenschaften().Copyright != "C" {
		t.Fatalf("SetzeAngabenMit: %v", err)
	}
	if err := d.Rueckgaengig(); err != nil || d.Eigenschaften().Titel != "T" {
		t.Errorf("Rückgängig: %v %+v", err, d.Eigenschaften())
	}
	if err := d.Rueckgaengig(); err != nil || d.Eigenschaften() != (Eigenschaften{Autor: "A"}) {
		t.Errorf("zweites Rückgängig: %v %+v", err, d.Eigenschaften())
	}
	if k := KuerzeZeile(strings.Repeat("x", MaxEigenschaftZeile-1) + " yz"); len([]rune(k)) != MaxEigenschaftZeile-1 {
		t.Errorf("KuerzeZeile: %d", len([]rune(k)))
	}
}
