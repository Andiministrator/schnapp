// SPDX-License-Identifier: GPL-3.0-or-later

package export

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0056 Punkte 3 und 5: Format PDF aus der Endung, Seite in Bildgröße bei 96 dpi mal Faktor (ein Bild mit kurzer
// Seite 2160 hat Faktor 2: 2160 px = 810 pt statt 1620 pt).
func TestSchreibePDF(t *testing.T) {
	if f, ok := AusEndung("x.PDF"); !ok || f != PDF || PDF.Endung() != ".pdf" || PDF.MIME() != "application/pdf" {
		t.Fatalf("Endung: %v %v", f, ok)
	}
	if AusIndex(3) != PDF {
		t.Errorf("Filterindex 3: %v", AusIndex(3))
	}
	bild := image.NewNRGBA(image.Rect(0, 0, 2160, 2160))
	draw.Draw(bild, bild.Bounds(), image.NewUniform(color.NRGBA{R: 30, G: 60, B: 90, A: 255}), image.Point{}, draw.Src)
	d, err := document.Neu(bild)
	if err != nil {
		t.Fatal(err)
	}
	if d.KantenFaktor() != 2 {
		t.Fatalf("Faktor %v", d.KantenFaktor())
	}
	var b bytes.Buffer
	if err := Schreibe(d, PDF, &b); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b.Bytes(), []byte("%PDF-1.4\n")) || !bytes.Contains(b.Bytes(), []byte("/MediaBox [0 0 810 810]")) {
		t.Errorf("PDF-Kopf oder Seite falsch: %q", b.Bytes()[:min(b.Len(), 300)])
	}
}

// Kritik f81ecde K-1: Die Seitengröße folgt dem Faktor des Originals, nicht dem durch die Ansicht gedeckelten
// KantenFaktor — ein schmaler Zuschnitt einer 4K-Aufnahme bleibt bei Faktor 2.
func TestSchreibePDFZuschnittBehaeltFaktor(t *testing.T) {
	bild := image.NewNRGBA(image.Rect(0, 0, 3840, 2160))
	d, err := document.Neu(bild)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeZuschnitt(image.Rect(0, 0, 3840, 255)); err != nil {
		t.Fatal(err)
	}
	if d.KantenFaktor() != 1 {
		t.Fatalf("Vorbedingung: gedeckelter Faktor %v", d.KantenFaktor())
	}
	var b bytes.Buffer
	if err := Schreibe(d, PDF, &b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b.Bytes(), []byte("/MediaBox [0 0 1440 95.625]")) {
		t.Errorf("Seite: %q", b.Bytes()[:min(b.Len(), 300)])
	}
}
