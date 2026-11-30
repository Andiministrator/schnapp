// SPDX-License-Identifier: GPL-3.0-or-later

package rescue

import (
	"image"
	"path/filepath"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0058 Punkt 6: Die Rettungskopie trägt σ als „weich“; Anwenden auf das Ausgangsbild ergibt dieselben Pixel
// (Weichzeichnen ist ohne Zufall).
func TestRundlaufWeich(t *testing.T) {
	pfad, k := ausgang(t, "datei")
	ort := filepath.Join(t.TempDir(), "state", "schnapp", "rescue")
	original := bild(64, 64)
	d, err := document.Neu(original)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Schwaerzen(image.Rect(4, 4, 40, 30), document.Schwaerzung{Weich: 6}); err != nil {
		t.Fatal(err)
	}
	kp, err := Erzeuge(d, k, time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if len(kp.Schwaerzungen) != 1 || kp.Schwaerzungen[0].Weich != 6 || kp.Schwaerzungen[0].Block != 0 {
		t.Fatalf("Schwärzungen %+v", kp.Schwaerzungen)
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
	if string(neu.OriginalBild().Pix) != string(d.OriginalBild().Pix) {
		t.Error("Pixel nach dem Wiederholen des Weichzeichnens weichen ab")
	}
}

// Präparierte Werte (σ außerhalb 0..MaxWeich, σ mit Block) lehnt Anwenden ab und lässt das Dokument unverändert.
func TestAnwendenPraepariertesWeich(t *testing.T) {
	_, k := ausgang(t, "datei")
	for _, s := range []Schwaerzung{
		{Bereich: [4]int{0, 0, 20, 20}, Weich: document.MaxWeich + 1},
		{Bereich: [4]int{0, 0, 20, 20}, Weich: -1, Farbe: "#000000ff"},
		{Bereich: [4]int{0, 0, 20, 20}, Weich: 4, Block: 8, Farbe: "#000000ff"},
		{Bereich: [4]int{0, 0, 4, 20}, Weich: 4},
	} {
		if s.Farbe == "" {
			s.Farbe = "#00000000"
		}
		d, _ := document.Neu(bild(64, 64))
		vorher := string(d.OriginalBild().Pix)
		kp, _ := Erzeuge(d, k, time.Now())
		kp.Schwaerzungen = []Schwaerzung{{Bereich: [4]int{2, 2, 6, 6}, Farbe: "#000000ff"}, s}
		if err := Anwenden(d, &kp, nil); err == nil {
			t.Errorf("%+v angewendet", s)
		}
		if string(d.OriginalBild().Pix) != vorher {
			t.Errorf("%+v: Dokument verändert", s)
		}
	}
}
