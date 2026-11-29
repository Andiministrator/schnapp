// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"bytes"
	"image"
	"image/color"
	"math/rand/v2"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// F-1083 bis F-1085, F-1087: Die genaue Sichtprüfung der Spitze (Dreieck, Schenkel, Kreise, Ring) darf nie strenger sein
// als das Gezeichnete. Für viele zufällige Zuschnitte und Streifen nahe der Spitze gilt: Zeichnet der Renderer
// irgendetwas von der Blase, meldet TextSichtbar Schrift oder Spitze (sonst fehlte es im SVG-Export). Die Gegenrichtung
// (nichts gezeichnet, nichts gemeldet) belegen die Leck-Tests in internal/fileformat.
func TestSpitzeSichtbarWennGezeichnet(t *testing.T) {
	zufall := rand.New(rand.NewPCG(40, 8))
	rot := color.NRGBA{R: 220, A: 255}
	sp := document.Punkt{X: 330, Y: 250}
	faelle := []document.Text{
		{Ort: document.Pt(40, 30), Inhalt: "GEHEIM", Schriftgrad: 20, Farbe: rot, Hintergrund: rot, Spitze: &sp},
		{Ort: document.Pt(40, 30), Inhalt: "GEHEIM", Schriftgrad: 20, Farbe: rot, Spitze: &sp},
		{Ort: document.Pt(40, 30), Inhalt: "GEHEIM", Schriftgrad: 20, Farbe: rot, Hintergrund: rot, Spitze: &sp,
			Blasenform: document.BlaseWolke},
		{Ort: document.Pt(40, 30), Inhalt: "GEHEIM", Schriftgrad: 20, Farbe: rot, Spitze: &sp,
			Blasenform: document.BlaseWolke},
		// F-1089: runde Form mit Dreieck, großer Grad (breite Schenkel), Schatten.
		{Ort: document.Pt(40, 30), Inhalt: "GEHEIM", Schriftgrad: 20, Farbe: rot, Hintergrund: rot, Spitze: &sp,
			Blasenform: document.BlaseEllipse},
		{Ort: document.Pt(10, 10), Inhalt: "G", Schriftgrad: 100, Farbe: rot, Spitze: &sp},
		{Ort: document.Pt(10, 10), Inhalt: "G", Schriftgrad: 100, Farbe: rot, Hintergrund: rot, Spitze: &sp,
			Ebene: document.Ebene{Schatten: document.Schatten{An: true, Winkel: 135, Laenge: 6, Weich: 8,
				Farbe: color.NRGBA{A: 255}}}},
	}
	gezeichnet := 0
	for i, tx := range faelle {
		for range 60 {
			grund := image.NewNRGBA(image.Rect(0, 0, 400, 300))
			for j := range grund.Pix {
				grund.Pix[j] = 255
			}
			d, err := document.Neu(grund)
			if err != nil {
				t.Fatal(err)
			}
			// Ein Streifen je Achse irgendwo zwischen Körper und Spitze, dann ein kleiner Zuschnitt nahe der Spitze.
			sx := 150 + zufall.IntN(150)
			sy := 100 + zufall.IntN(120)
			if err := d.SetzeStreifen([]document.Streifen{{Von: sx, Bis: sx + 2 + zufall.IntN(6)},
				{Zeilen: true, Von: sy, Bis: sy + 2 + zufall.IntN(6)}}); err != nil {
				t.Fatal(err)
			}
			x0, y0 := 100+zufall.IntN(280), 60+zufall.IntN(220)
			z := image.Rect(x0, y0, x0+2+zufall.IntN(40), y0+2+zufall.IntN(40)).Intersect(image.Rect(0, 0, 400, 300))
			if err := d.SetzeZuschnitt(z); err != nil {
				t.Fatal(err)
			}
			leer, err := Bild(d)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := d.Hinzufuegen(tx); err != nil {
				t.Fatal(err)
			}
			mit, err := Bild(d)
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Equal(leer.Pix, mit.Pix) {
				continue
			}
			gezeichnet++
			if schrift, spitze := d.TextSichtbar(tx); !schrift && !spitze {
				t.Fatalf("Fall %d, Zuschnitt %v, Streifen %d/%d: gezeichnet, aber nicht sichtbar gemeldet", i, z, sx, sy)
			}
		}
	}
	if gezeichnet < 60 {
		t.Fatalf("nur %d Läufe mit gezeichneter Blase (Aufbau prüfen)", gezeichnet)
	}
}
