// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"bytes"
	"image/color"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Grenzfälle Karte #320 (Kritik Fable, F-1297 bis F-1302): Die Kopie für die Zwischenablage (AngabenSVG eines Dokuments ohne Pixel) trägt die feste Breite,
// LeseObjekte liest sie wieder.
func TestTextfeldGrenzfallZwischenablageTraegtBreite(t *testing.T) {
	d, err := document.Neu(testbild(120, 90))
	if err != nil {
		t.Fatal(err)
	}
	tx := document.Text{Ort: document.Pt(10, 10), Inhalt: "eins zwei drei vier", Schriftgrad: 10, BreiteGrenze: 40,
		Farbe: color.NRGBA{A: 255}}
	id, err := d.Hinzufuegen(tx)
	if err != nil {
		t.Fatal(err)
	}
	q, err := d.NurObjekte([]int{id})
	if err != nil {
		t.Fatal(err)
	}
	svg := AngabenSVG(q)
	if !strings.Contains(string(svg), `s:format="9"`) {
		t.Errorf("Kopie ohne Version 9")
	}
	g, err := LeseObjekte(bytes.NewReader(svg))
	if err != nil {
		t.Fatal(err)
	}
	if got := g.Objekte()[0].(document.Text); got.BreiteGrenze != 40 {
		t.Errorf("Breite nach LeseObjekte %v, Soll 40", got.BreiteGrenze)
	}
}

// Der SVG-Export schreibt je sichtbarer (umgebrochener) Zeile ein tspan, mit dem Text der Zeile.
func TestTextfeldGrenzfallExportZeilen(t *testing.T) {
	d, err := document.Neu(testbild(200, 120))
	if err != nil {
		t.Fatal(err)
	}
	tx := document.Text{Ort: document.Pt(10, 10), Inhalt: "eins zwei drei vier fünf", Schriftgrad: 10, BreiteGrenze: 45,
		Farbe: color.NRGBA{A: 255}, Hintergrund: color.NRGBA{R: 255, A: 255}}
	if _, err := d.Hinzufuegen(tx); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	zeilen := strings.Split(tx.Gesetzt(), "\n")
	if len(zeilen) < 3 {
		t.Fatalf("Voraussetzung: %q", zeilen)
	}
	s := buf.String()
	if n := strings.Count(s, "<tspan"); n != len(zeilen) {
		t.Errorf("%d tspan bei %d Zeilen", n, len(zeilen))
	}
	for _, z := range zeilen {
		if !strings.Contains(s, ">"+z+"</tspan>") {
			t.Errorf("Zeile %q fehlt im Export", z)
		}
	}
}
