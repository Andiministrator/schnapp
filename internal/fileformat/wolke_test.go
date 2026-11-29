// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Gedankenblase (ADR-0051 Nachtrag 3, Karte #408).

// Export: Körper als ein Pfad aus Bögen, die Kreise der Spitze als <circle> (gefüllt bzw. umrandet), kein Dreieck.
func TestGedankenblaseExport(t *testing.T) {
	for _, gefuellt := range []bool{true, false} {
		d := beispielDok(t, 300, 200)
		tx := document.Text{Ort: document.Pt(40, 30), Inhalt: "Hmm", Schriftgrad: 20, Farbe: color.NRGBA{B: 200, A: 255},
			Spitze: &document.Punkt{X: 250, Y: 180}, Blasenform: document.BlaseWolke}
		if gefuellt {
			tx.Hintergrund = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		}
		fuege(t, d, tx)
		var buf bytes.Buffer
		if err := ExportiereSVG(&buf, d); err != nil {
			t.Fatal(err)
		}
		svg := buf.String()
		kreise, _ := tx.Gedankenkreise()
		if len(kreise) != 3 || strings.Count(svg, "<circle") != 3 || !strings.Contains(svg, ">Hmm<") {
			t.Fatalf("gefüllt %v: %d Kreise, Export %.600s", gefuellt, strings.Count(svg, "<circle"), svg)
		}
		if gefuellt {
			if !strings.Contains(svg, `<circle cx="`+zahl(kreise[2].Mitte.X)+`" cy="`+zahl(kreise[2].Mitte.Y)+`" r="`+
				zahl(kreise[2].Radius)+`" fill="#ffffff"`) || strings.Count(svg, " L") < 50 {
				t.Errorf("gefüllt: Kreis oder Körper fehlt: %.2000s", svg)
			}
		} else if !strings.Contains(svg, `fill="none" stroke="#0000c8" stroke-width="`) || strings.Contains(svg, " L") {
			t.Errorf("ohne Füllung: Umriss der Kreise erwartet, kein Körper: %.2000s", svg)
		}
	}
}

// Klasse F-728/F-842: Sind nur die Kreise der Spitze sichtbar, schreibt der Export weder den Text noch den Körper, und
// die Fläche des Schattenfilters verrät die Maße der Wolke nicht.
func TestGedankenblaseNurKreiseVerraetNichts(t *testing.T) {
	d := beispielDok(t, 400, 300)
	tx := document.Text{Ort: document.Pt(40, 30), Inhalt: "GEHEIM-4711", Schriftgrad: 20, Farbe: color.NRGBA{A: 255},
		Hintergrund: color.NRGBA{R: 255, A: 255}, Spitze: &document.Punkt{X: 330, Y: 260}, Blasenform: document.BlaseWolke}
	tx.Schatten = document.StandardSchatten(1)
	tx.Schatten.An = true
	fuege(t, d, tx)
	kreise, _ := tx.Gedankenkreise()
	if len(kreise) == 0 {
		t.Fatal("keine Kreise")
	}
	g := tx.Grenzen()
	k := kreise[len(kreise)-1].Rahmen()
	if err := d.SetzeZuschnitt(image.Rect(int(math.Floor(k.Min.X))-2, int(math.Floor(k.Min.Y))-2, 400, 300)); err != nil {
		t.Fatal(err)
	}
	if g.Max.X >= k.Min.X-2 || g.Max.Y >= k.Min.Y-2 {
		t.Fatalf("Wolke %v reicht in den Zuschnitt %v", g, k)
	}
	var buf bytes.Buffer
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	svg := buf.String()
	// Weder Text noch Körper, auch nicht als Rechteck (F-1079).
	if strings.Contains(svg, "GEHEIM") || strings.Contains(svg, " L") || strings.Contains(svg, "<rect") ||
		!strings.Contains(svg, "<circle") {
		t.Errorf("nur Kreise sichtbar: %.3000s", svg)
	}
	// Der Filter umschließt nur die Kreise (plus Rand), nicht die Wolke.
	m := regexp.MustCompile(`<filter[^>]* x="([-0-9.e]+)" y="([-0-9.e]+)"`).FindStringSubmatch(svg)
	if m == nil {
		t.Fatalf("kein Filter: %.2000s", svg)
	}
	x, _ := strconv.ParseFloat(m[1], 64)
	y, _ := strconv.ParseFloat(m[2], 64)
	alle := kreise[0].Rahmen()
	for _, kr := range kreise[1:] {
		alle = alle.Vereint(kr.Rahmen())
	}
	if rand := tx.Schatten.Rand() + 8 + tx.SchenkelBreite() + 0.01; x < alle.Min.X-rand || y < alle.Min.Y-rand {
		t.Errorf("Filter bei %v,%v reicht über die Kreise %v hinaus", x, y, alle)
	}
}

// F-1083 (Kritik #408 V-2): Ein Zuschnitt auf die leere Ecke des Rechtecks um den letzten Kreis zeigt nichts; der Export
// schreibt dann weder Kreise noch Text.
func TestGedankenblaseKreisEckeVerraetNichts(t *testing.T) {
	d := beispielDok(t, 400, 300)
	tx := document.Text{Ort: document.Pt(40, 30), Inhalt: "GEHEIM-4711", Schriftgrad: 20, Farbe: color.NRGBA{A: 255},
		Hintergrund: color.NRGBA{R: 255, A: 255}, Spitze: &document.Punkt{X: 330, Y: 260}, Blasenform: document.BlaseWolke}
	fuege(t, d, tx)
	kreise, _ := tx.Gedankenkreise()
	if len(kreise) != 3 || kreise[2].Mitte != *tx.Spitze || math.Abs(kreise[2].Radius-7.2) > 1e-9 {
		t.Fatalf("Kreise %v (erwartet der letzte bei 330,260 mit Radius 7,2)", kreise)
	}
	// Nächster Punkt des Zuschnitts (337,267): 9,9 px von der Mitte, mehr als Radius 7,2 plus Rand 1,6.
	if err := d.SetzeZuschnitt(image.Rect(337, 267, 400, 300)); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	if svg := buf.String(); strings.Contains(svg, "<circle") || strings.Contains(svg, "GEHEIM") {
		t.Errorf("leere Ecke zeigt Kreise: %.2000s", svg)
	}
	// Gegenprobe: ein Zuschnitt, der den Kreis anschneidet, zeigt ihn.
	if err := d.SetzeZuschnitt(image.Rect(334, 263, 400, 300)); err != nil {
		t.Fatal(err)
	}
	buf.Reset()
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "<circle") {
		t.Error("angeschnittener Kreis fehlt im Export")
	}
}
