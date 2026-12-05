// SPDX-License-Identifier: GPL-3.0-or-later

package export

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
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

// ADR-0059 Nachtrag 3 Punkt 3: Mit Ausgabeskala hat das PNG die Ausgabegröße, die PDF-Seite bleibt so groß wie bei
// 100 % (die Auflösung wächst mit), der SVG-Export setzt width/height.
func TestSchreibeMitSkala(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 2160, 2160)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeSkala(document.SkalaProzent(50)); err != nil {
		t.Fatal(err)
	}
	var p bytes.Buffer
	if err := Schreibe(d, PNG, &p); err != nil {
		t.Fatal(err)
	}
	c, err := png.DecodeConfig(&p)
	if err != nil || c.Width != 1080 || c.Height != 1080 {
		t.Errorf("PNG %dx%d %v", c.Width, c.Height, err)
	}
	var b bytes.Buffer
	if err := Schreibe(d, PDF, &b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b.Bytes(), []byte("/MediaBox [0 0 810 810]")) || !bytes.Contains(b.Bytes(), []byte("/Width 1080")) {
		t.Errorf("PDF: %q", b.Bytes()[:min(b.Len(), 400)])
	}
	var s bytes.Buffer
	if err := Schreibe(d, SVG, &s); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(s.Bytes(), []byte(`width="1080" height="1080" viewBox="0 0 2160 2160"`)) {
		t.Errorf("SVG: %.200s", s.String())
	}
}

// ADR-0060 Punkte 5 und 7: Mit Bildeffekten haben PNG und PDF-Bild die Effektgröße, die PDF-Seite ist die Effektgröße
// bei 96 dpi mal Faktor, die viewBox des SVG beginnt beim Effektrahmen.
func TestSchreibeMitBildeffekten(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 100, 60)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeBildeffekte(document.Bildeffekte{Rahmen: 10, RahmenFarbe: color.NRGBA{A: 255}}); err != nil {
		t.Fatal(err)
	}
	var p bytes.Buffer
	if err := Schreibe(d, PNG, &p); err != nil {
		t.Fatal(err)
	}
	if c, err := png.DecodeConfig(&p); err != nil || c.Width != 120 || c.Height != 80 {
		t.Errorf("PNG %dx%d %v", c.Width, c.Height, err)
	}
	var b bytes.Buffer
	if err := Schreibe(d, PDF, &b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b.Bytes(), []byte("/MediaBox [0 0 90 60]")) || !bytes.Contains(b.Bytes(), []byte("/Width 120")) {
		t.Errorf("PDF: %q", b.Bytes()[:min(b.Len(), 400)])
	}
	var s bytes.Buffer
	if err := Schreibe(d, SVG, &s); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(s.Bytes(), []byte(`width="120" height="80" viewBox="-10 -10 120 80"`)) {
		t.Errorf("SVG: %.200s", s.String())
	}
}
