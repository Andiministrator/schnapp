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
	// F-1202: Mit Weichzeichnen Fassung 2 (eine ältere Fassung von Schnapp meldet „neuer“), sonst bleibt es 1.
	if kp.Format != FormatOhneForm || FormatOhneForm != 2 {
		t.Errorf("Fassung %d", kp.Format)
	}
	if ohne, _ := Erzeuge(neuDok(t), k, time.Now()); ohne.Format != FormatOhneWeich {
		t.Errorf("Fassung ohne Weichzeichnen %d, want %d", ohne.Format, FormatOhneWeich)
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

func neuDok(t *testing.T) *document.Dokument {
	t.Helper()
	d, err := document.Neu(bild(64, 64))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Schwaerzen(image.Rect(4, 4, 20, 20), document.Schwaerzung{Block: 8, Mosaik: 4}); err != nil {
		t.Fatal(err)
	}
	return d
}

// F-1198: Die Rettungskopie wendet das Weichzeichnen erst nach den Streifen an — über einer Naht hängt dann nichts
// außerhalb des Streifens vom verborgenen Inhalt ab, wie im Editor.
func TestAnwendenWeichNachStreifen(t *testing.T) {
	_, k := ausgang(t, "datei")
	ergebnis := func(rot bool) []byte {
		b := bild(64, 64)
		if rot {
			for y := 20; y < 40; y++ {
				for x := 0; x < 64; x++ {
					b.Pix[b.PixOffset(x, y)] = 0xFF
				}
			}
		}
		quelle, err := document.Neu(b)
		if err != nil {
			t.Fatal(err)
		}
		if err := quelle.SetzeStreifen([]document.Streifen{{Zeilen: true, Von: 20, Bis: 40}}); err != nil {
			t.Fatal(err)
		}
		if err := quelle.Schwaerzen(image.Rect(4, 10, 60, 50), document.Schwaerzung{Weich: 8}); err != nil {
			t.Fatal(err)
		}
		kp, err := Erzeuge(quelle, k, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		d, err := document.Neu(b)
		if err != nil {
			t.Fatal(err)
		}
		if err := Anwenden(d, &kp, nil); err != nil {
			t.Fatal(err)
		}
		o := d.OriginalBild()
		var aussen []byte
		for y := 0; y < 64; y++ {
			if y >= 20 && y < 40 {
				continue
			}
			aussen = append(aussen, o.Pix[o.PixOffset(0, y):o.PixOffset(0, y)+4*64]...)
		}
		return aussen
	}
	if string(ergebnis(false)) != string(ergebnis(true)) {
		t.Error("sichtbare Zeilen hängen vom verborgenen Streifen ab")
	}
}
