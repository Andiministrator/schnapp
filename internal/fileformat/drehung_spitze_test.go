// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"bytes"
	"image"
	"image/color"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Nur die Spitze einer gedrehten Sprechblase ist sichtbar (F-1376, F-1377, Kritik #324 B-2/B-3): Der Export schreibt
// keine rotate-Gruppe (deren Mitte ist die des verborgenen Schilds und verriete mit der Basis des Dreiecks seine Maße),
// sondern das Dreieck schon gedreht; die Filterfläche eines Schattens umfasst das gezeichnete Dreieck.
func TestGedrehteNurSpitzeOhneSchildmitte(t *testing.T) {
	for _, mitSchatten := range []bool{false, true} {
		d := beispielDok(t, 400, 400)
		sp := document.Pt(300, 300)
		tx := document.Text{Ort: document.Pt(60, 60), Inhalt: "GEHEIM\nGEHEIM\nGEHEIM", Schriftgrad: 16, Farbe: color.NRGBA{A: 255},
			Hintergrund: color.NRGBA{R: 255, G: 230, B: 120, A: 255}, Spitze: &sp, Drehung: 30}
		if mitSchatten {
			tx.Ebene.Schatten = document.StandardSchatten(1)
			tx.Ebene.Schatten.An = true
		}
		fuege(t, d, tx)
		if err := d.SetzeZuschnitt(image.Rect(260, 260, 340, 340)); err != nil {
			t.Fatal(err)
		}
		schrift, dreieck := d.TextSichtbar(tx)
		t.Logf("schrift=%v dreieck=%v", schrift, dreieck)
		var buf bytes.Buffer
		if err := ExportiereSVG(&buf, d); err != nil {
			t.Fatal(err)
		}
		svg := buf.String()
		if strings.Contains(svg, "GEHEIM") {
			t.Error("Text im Export")
		}
		dr := document.DrehungVon(tx)
		l := document.Lokal(tx).(document.Text)
		g := l.Grenzen()
		t.Logf("Schild lokal %v, Mitte %v", g, dr.Mitte)
		m := regexp.MustCompile(`rotate\(([^)]*)\)`).FindStringSubmatch(svg)
		if m != nil {
			t.Errorf("Export trägt %q: Mitte des verborgenen Schilds (%v)", m[0], dr.Mitte)
		}
		a, sp2, b, _ := tx.Spitzendreieck()
		if want := "M" + punkt(dr.Gedreht(a)) + " L" + punkt(dr.Gedreht(sp2)) + " L" + punkt(dr.Gedreht(b)) + " Z"; !strings.Contains(svg, `d="`+want+`"`) {
			t.Errorf("Dreieck nicht gedreht geschrieben, Soll %q", want)
		}
		_ = g
		if mitSchatten {
			f := regexp.MustCompile(`<filter[^>]* x="([^"]*)" y="([^"]*)" width="([^"]*)" height="([^"]*)"`).FindStringSubmatch(svg)
			if f == nil {
				t.Fatal("kein Filter")
			}
			z := func(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v }
			fr := document.Rechteck{Min: document.Pt(z(f[1]), z(f[2])), Max: document.Pt(z(f[1])+z(f[3]), z(f[2])+z(f[4]))}
			a, s, b, _ := tx.Spitzendreieck()
			ga, gs, gb := dr.Gedreht(a), dr.Gedreht(s), dr.Gedreht(b)
			t.Logf("Filterfläche %v; gezeichnetes Dreieck (gedreht) %v %v %v", fr, ga, gs, gb)
			for _, p := range []document.Punkt{ga, gs, gb} {
				if !fr.Enthaelt(p) {
					t.Errorf("Filterfläche %v enthält die gezeichnete Ecke %v nicht (Dreieck wird abgeschnitten)", fr, p)
				}
			}
		}
	}
}

// Ganz verborgener gedrehter Stempel, Kasten bzw. Nummer, nur eine leere Ecke der Hülle im Zuschnitt (F-1373, Kritik
// #324 B-4): nicht im Export.
func TestGedrehtVerborgenNichtImExport(t *testing.T) {
	for _, o := range []document.Objekt{
		document.Stempel{Name: "star", Bereich: document.R(document.Pt(100, 100), document.Pt(300, 140)), Farbe: color.NRGBA{A: 255},
			Grund: color.NRGBA{G: 200, A: 255}, Drehung: 45},
		document.Kasten{Bereich: document.R(document.Pt(100, 100), document.Pt(300, 140)), Fuellung: color.NRGBA{A: 255}, Drehung: 45},
		document.Nummer{Mitte: document.Pt(200, 200), Radius: 40, Wert: 88, Farbe: color.NRGBA{R: 200, A: 255}, Drehung: 45},
	} {
		d := beispielDok(t, 400, 400)
		fuege(t, d, o)
		h := o.Grenzen()
		if err := d.SetzeZuschnitt(image.Rect(int(h.Min.X), int(h.Min.Y), int(h.Min.X)+8, int(h.Min.Y)+8)); err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if err := ExportiereSVG(&buf, d); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(buf.String(), "rotate(") {
			t.Errorf("%T: ganz verborgen (nur Hüllenecke im Zuschnitt), steht aber im Export", o)
		}
	}
}

// Der filter des Schattens steht am äußeren Element, die Drehung in der inneren Gruppe (ADR-0062 Nachtrag 2 Punkt 7,
// Kritik #324 B-5): sonst drehte der Schatten mit.
func TestGedrehterSchattenFilterAussen(t *testing.T) {
	k := document.Kasten{Bereich: document.R(document.Pt(60, 60), document.Pt(160, 120)), Fuellung: color.NRGBA{R: 200, A: 255},
		Drehung: 30}
	k.Ebene.Schatten = document.StandardSchatten(1)
	k.Ebene.Schatten.An = true
	d := beispielDok(t, 300, 300)
	fuege(t, d, k)
	var buf bytes.Buffer
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	svg := buf.String()
	f, r := strings.Index(svg, `filter="url(#`), strings.Index(svg, `rotate(`)
	if f < 0 || r < 0 {
		t.Fatalf("filter %d, rotate %d: beides erwartet", f, r)
	}
	if f > r {
		t.Error("filter steht innerhalb der gedrehten Gruppe: der Schatten dreht mit")
	}
	g := regexp.MustCompile(`<g[^>]*filter="url\(#[^"]*"[^>]*>`).FindString(svg)
	if strings.Contains(g, "rotate(") {
		t.Errorf("filter und rotate am selben Element: %s", g)
	}
}

// Mit Rand: auch der Rand der Spitze steht gedreht in der Datei, ohne rotate-Gruppe (F-1376).
func TestGedrehteNurSpitzeRandGedreht(t *testing.T) {
	d := beispielDok(t, 400, 400)
	sp := document.Pt(300, 300)
	tx := document.Text{Ort: document.Pt(60, 60), Inhalt: "GEHEIM\nGEHEIM", Schriftgrad: 16, Farbe: color.NRGBA{A: 255},
		Hintergrund: color.NRGBA{R: 255, G: 230, B: 120, A: 255}, Spitze: &sp, Drehung: 30,
		Rand: document.Rand{Farbe: color.NRGBA{R: 20, G: 20, B: 200, A: 255}, Breite: 3}}
	fuege(t, d, tx)
	if err := d.SetzeZuschnitt(image.Rect(260, 260, 340, 340)); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	svg := buf.String()
	if strings.Contains(svg, "rotate(") || strings.Contains(svg, "GEHEIM") {
		t.Fatal("rotate-Gruppe oder Text im Export")
	}
	dr := document.DrehungVon(tx)
	a, s2, b, ok := tx.Spitzendreieck()
	if !ok {
		t.Fatal("kein Dreieck")
	}
	if want := vieleckPfad([]document.Punkt{dr.Gedreht(a), dr.Gedreht(s2), dr.Gedreht(b)}, true); !strings.Contains(svg, `d="`+want+`"`) {
		t.Errorf("Rand der Spitze nicht gedreht geschrieben, Soll %q", want)
	}
}

// Nur die Spitze sichtbar, auch bei der Gedankenblase (Kreise) und ohne Füllung (Schenkel): alles schon gedreht, keine
// rotate-Gruppe, die Filterfläche umfasst die gedrehten Kreise (Verify #324 V-2).
func TestGedrehteNurSpitzeKreiseUndSchenkel(t *testing.T) {
	sp := document.Pt(300, 300)
	for _, fall := range []struct {
		name  string
		form  document.Blasenform
		grund color.NRGBA
	}{
		{"Gedankenblase", document.BlaseWolke, color.NRGBA{R: 255, G: 230, B: 120, A: 255}},
		{"ohne Füllung", document.BlaseEckig, color.NRGBA{}},
	} {
		d := beispielDok(t, 400, 400)
		tx := document.Text{Ort: document.Pt(60, 60), Inhalt: "GEHEIM\nGEHEIM", Schriftgrad: 16,
			Farbe: color.NRGBA{A: 255}, Hintergrund: fall.grund, Spitze: &sp, Blasenform: fall.form, Drehung: 30}
		tx.Ebene.Schatten = document.StandardSchatten(1)
		tx.Ebene.Schatten.An = true
		fuege(t, d, tx)
		if err := d.SetzeZuschnitt(image.Rect(260, 260, 340, 340)); err != nil {
			t.Fatal(err)
		}
		if schrift, spitze := d.TextSichtbar(tx); schrift || !spitze {
			t.Fatalf("%s: Vorbedingung nur Spitze sichtbar: %v %v", fall.name, schrift, spitze)
		}
		var buf bytes.Buffer
		if err := ExportiereSVG(&buf, d); err != nil {
			t.Fatal(err)
		}
		svg := buf.String()
		if strings.Contains(svg, "rotate(") || strings.Contains(svg, "GEHEIM") {
			t.Errorf("%s: rotate-Gruppe oder Text im Export", fall.name)
		}
		dr := document.DrehungVon(tx)
		if kreise, _ := tx.Gedankenkreise(); len(kreise) > 0 {
			f := regexp.MustCompile(`<filter[^>]* x="([^"]*)" y="([^"]*)" width="([^"]*)" height="([^"]*)"`).FindStringSubmatch(svg)
			if f == nil {
				t.Fatalf("%s: kein Filter", fall.name)
			}
			z := func(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v }
			fr := document.Rechteck{Min: document.Pt(z(f[1]), z(f[2])), Max: document.Pt(z(f[1])+z(f[3]), z(f[2])+z(f[4]))}
			for _, k := range kreise {
				m := dr.Gedreht(k.Mitte)
				if !strings.Contains(svg, `cx="`+zahl(m.X)+`" cy="`+zahl(m.Y)+`"`) {
					t.Errorf("%s: Kreis nicht gedreht geschrieben, Soll Mitte %v", fall.name, m)
				}
				if !fr.Enthaelt(m) {
					t.Errorf("%s: Filterfläche %v ohne gedrehten Kreis %v", fall.name, fr, m)
				}
			}
		} else {
			a, s2, b, ok := tx.Spitzendreieck()
			if !ok {
				t.Fatalf("%s: kein Dreieck", fall.name)
			}
			if want := "M" + punkt(dr.Gedreht(a)) + " L" + punkt(dr.Gedreht(s2)) + " L" + punkt(dr.Gedreht(b)); !strings.Contains(svg, `d="`+want+`"`) {
				t.Errorf("%s: Schenkel nicht gedreht geschrieben, Soll %q", fall.name, want)
			}
		}
	}
}
