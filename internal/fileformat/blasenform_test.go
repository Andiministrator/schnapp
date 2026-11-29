// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Formen der Sprechblase in Arbeitsdatei und Export (ADR-0051 Punkte 4 und 5).

// s:form am Text: Rundlauf nur mit Spitze (ADR-0051 Nachtrag 1, F-1074) — ohne Spitze kein Attribut und Version 1;
// unbekannter Wert und Version 1 lesen sich eckig.
func TestBlasenformRundlauf(t *testing.T) {
	for _, mitSpitze := range []bool{true, false} {
		for _, f := range document.Blasenformen {
			d := beispielDok(t, 64, 48)
			tx := document.Text{Ort: document.Pt(4, 4), Inhalt: "Hi", Schriftgrad: 8, Farbe: color.NRGBA{A: 255},
				Hintergrund: color.NRGBA{R: 255, A: 255}, Blasenform: f}
			if mitSpitze {
				tx.Spitze = &document.Punkt{X: 40, Y: 40}
			}
			fuege(t, d, tx)
			g, svg := schreibeLies(t, d)
			wantV := `s:format="1"`
			if mitSpitze {
				wantV = `s:format="2"`
			}
			if !strings.Contains(svg, wantV) {
				t.Errorf("%v Spitze %v: nicht %s", f, mitSpitze, wantV)
			}
			if got := strings.Contains(svg, `s:form=`); got != (mitSpitze && f != document.BlaseEckig) {
				t.Errorf("%v: s:form geschrieben %v", f, got)
			}
			want := f
			if !mitSpitze {
				want = document.BlaseEckig
			}
			if o := g.Dokument.Objekte()[0].(document.Text); o.Blasenform != want {
				t.Errorf("%v Spitze %v: gelesen %v", f, mitSpitze, o.Blasenform)
			}
		}
	}
	png, svg := beispielSVG(t, "callout-shapes")
	for _, f := range []struct{ alt, neu string }{
		{`s:form="pill"`, `s:form="thought"`},
		{`s:format="2"`, `s:format="1"`}, // in Version 1 ignoriert (die Spitze ebenso)
	} {
		g, err := LeseArbeitsdatei(bytes.NewReader(pngMitSVG(t, png, strings.Replace(svg, f.alt, f.neu, 1))))
		if err != nil {
			t.Fatalf("%s: %v", f.neu, err)
		}
		if o := g.Dokument.Objekte()[0].(document.Text); o.Blasenform != document.BlaseEckig {
			t.Errorf("%s: Form %v", f.neu, o.Blasenform)
		}
	}
}

// Export: ein Pfad aus dem Umriss mit Dreieck; ohne Dreieck (Spitze im Körper) der Körper statt des Rechtecks.
func TestBlasenformExport(t *testing.T) {
	d := beispielDok(t, 64, 48)
	tx := document.Text{Ort: document.Pt(10, 10), Inhalt: "Oval", Schriftgrad: 8, Farbe: color.NRGBA{A: 255},
		Hintergrund: color.NRGBA{R: 255, A: 255}, Spitze: &document.Punkt{X: 50, Y: 40}, Blasenform: document.BlaseEllipse}
	fuege(t, d, tx)
	var buf bytes.Buffer
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(buf.String(), " L"); n < 50 || strings.Contains(buf.String(), "<rect x=\"8") {
		t.Errorf("Export ohne abgetasteten Umriss (%d Strecken)", n)
	}
	mitte := tx.Grenzen().Min.Plus(tx.Grenzen().Max).Mal(0.5)
	tx.Spitze = &mitte
	tx.ID = 1
	if err := d.Ersetzen(tx); err != nil {
		t.Fatal(err)
	}
	buf.Reset()
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	if svg := buf.String(); strings.Contains(svg, `<rect x="`+zahl(tx.Grenzen().Min.X)) || strings.Count(svg, " L") < 50 {
		t.Errorf("ohne Dreieck nicht der Körper: %.1500s", svg)
	}
}

// F-1069 (Kritik #321 K-1): Lässt der Zuschnitt nur eine Ecke des Körperrahmens einer runden Blase übrig (außerhalb
// des Körpers), steht ihr Text nicht im SVG-Export; die eckige Blase zeigt dort ihr Schild und behält ihn.
func TestBlasenformEckeDesRahmensVerraetNichts(t *testing.T) {
	for _, f := range document.Blasenformen {
		d := beispielDok(t, 400, 300)
		tx := document.Text{Ort: document.Pt(100, 100), Inhalt: "GEHEIM-4711 lang", Schriftgrad: 20,
			Farbe: color.NRGBA{A: 255}, Hintergrund: color.NRGBA{R: 255, A: 255}, Spitze: &document.Punkt{X: 40, Y: 250},
			Blasenform: f}
		fuege(t, d, tx)
		g := tx.Grenzen()
		// Zuschnitt höchstens 3 px vor der Ecke: Bei der abgerundeten (Radius 15) liegt das außerhalb des Bogens.
		if err := d.SetzeZuschnitt(image.Rect(int(math.Ceil(g.Max.X))-3, int(math.Ceil(g.Max.Y))-3, 400, 300)); err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if err := ExportiereSVG(&buf, d); err != nil {
			t.Fatal(err)
		}
		drin := strings.Contains(buf.String(), "GEHEIM")
		if want := f == document.BlaseEckig; drin != want {
			t.Errorf("%v: Text im Export %v, erwartet %v", f, drin, want)
		}
	}
}
