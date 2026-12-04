// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"bytes"
	"errors"
	"image/color"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0065 Punkt 6: Das Vieleck hebt die Version auf 13 und kommt im Rundlauf an (gefüllt, gemustert, mit Schatten);
// in Version 12 ist es ein unbekannter Objekttyp (beschädigt); zu wenige, zu viele oder kaputte Ecken beschädigen.
func TestVieleckRundlauf(t *testing.T) {
	d := beispielDok(t, 120, 90)
	rot := document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 3}
	gest := rot
	gest.Art = document.StrichGepunktet
	a := document.NeuesVieleck([]document.Punkt{document.Pt(10, 10), document.Pt(60.25, 12), document.Pt(30, 50.5)}, rot,
		color.NRGBA{B: 200, A: 128})
	b := document.NeuesVieleck([]document.Punkt{document.Pt(70, 10), document.Pt(110, 10), document.Pt(110, 80),
		document.Pt(70, 80)}, gest, color.NRGBA{})
	b.Ebene.Schatten = document.StandardSchatten(1)
	fuege(t, d, a, b)
	var buf bytes.Buffer
	if err := SchreibeArbeitsdatei(&buf, d, d.Ansichtsbild(), Metadaten{}); err != nil {
		t.Fatal(err)
	}
	svg := string(entpackeSVG(t, buf.Bytes()))
	if !strings.Contains(svg, `s:format="13"`) || strings.Count(svg, `s:typ="vieleck"`) != 2 ||
		!strings.Contains(svg, `s:ecken="10,10 50.25,2 -30.25,38.5"`) || !strings.Contains(svg, `stroke-linejoin="miter"`) {
		t.Fatalf("Arbeitsdatei: %s", svg)
	}
	g, err := LeseArbeitsdatei(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	o := g.Dokument.Objekte()
	for i, soll := range d.Objekte() {
		if !document.Gleich(o[i], soll) {
			t.Errorf("Objekt %d nach dem Rundlauf: %+v, Soll %+v", i, o[i], soll)
		}
	}
	for name, fremd := range map[string]string{
		"Version 12":   strings.Replace(svg, `s:format="13"`, `s:format="12"`, 1),
		"zwei Ecken":   strings.Replace(svg, `s:ecken="10,10 50.25,2 -30.25,38.5"`, `s:ecken="10,10 50.25,2"`, 1),
		"Ecke kaputt":  strings.Replace(svg, `s:ecken="10,10 50.25,2 -30.25,38.5"`, `s:ecken="10,10 x,2 -30.25,38.5"`, 1),
		"gleich":       strings.Replace(svg, `s:ecken="10,10 50.25,2 -30.25,38.5"`, `s:ecken="10,10 0,0 0,0"`, 1),
		"ABAB":         strings.Replace(svg, `s:ecken="10,10 50.25,2 -30.25,38.5"`, `s:ecken="10,10 10,0 -10,0 10,0"`, 1),
		"Gerade":       strings.Replace(svg, `s:ecken="10,10 50.25,2 -30.25,38.5"`, `s:ecken="10,10 10,0 10,0"`, 1),
		"ohne Füllung": strings.Replace(svg, `s:fuellung="#0000c880"`, ``, 1),
	} {
		if _, err := LeseArbeitsdatei(bytes.NewReader(pngMitSVG(t, buf.Bytes(), fremd))); !errors.Is(err, ErrBeschaedigt) {
			t.Errorf("%s: %v, Soll beschädigt", name, err)
		}
	}
	viele := make([]string, document.MaxVieleckEcken+1)
	for i := range viele {
		viele[i] = "1,1"
	}
	zuViel := strings.Replace(svg, `s:ecken="10,10 50.25,2 -30.25,38.5"`, `s:ecken="`+strings.Join(viele, " ")+`"`, 1)
	if _, err := LeseArbeitsdatei(bytes.NewReader(pngMitSVG(t, buf.Bytes(), zuViel))); !errors.Is(err, ErrBeschaedigt) {
		t.Errorf("zu viele Ecken: %v, Soll beschädigt", err)
	}
}

// Ohne Vieleck bleibt die Version, wo sie war (ADR-0065 Konsequenzen).
func TestVieleckNurMitVieleckVersion13(t *testing.T) {
	if v := schreibVersion([]document.Objekt{document.Kasten{Bereich: document.R(document.Pt(1, 1), document.Pt(9, 9))}}); v >= versionVieleck {
		t.Errorf("ohne Vieleck Version %d", v)
	}
	v := document.NeuesVieleck([]document.Punkt{document.Pt(1, 1), document.Pt(9, 1), document.Pt(5, 8)}, document.Strich{}, color.NRGBA{})
	if s := schreibVersion([]document.Objekt{v}); s != versionVieleck || FormatVersion < versionVieleck {
		t.Errorf("mit Vieleck Version %d (FormatVersion %d)", s, FormatVersion)
	}
}

// Der Export zeichnet einen gemusterten Strich als Stücke mit Gehrung, nie als stroke-dasharray (ADR-0021 Nachtrag 25).
func TestVieleckExportGemustert(t *testing.T) {
	d := beispielDok(t, 120, 90)
	st := document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 4, Art: document.StrichGestrichelt}
	fuege(t, d, document.NeuesVieleck([]document.Punkt{document.Pt(10, 10), document.Pt(100, 10), document.Pt(50, 80)}, st,
		color.NRGBA{G: 200, A: 255}))
	var buf bytes.Buffer
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	svg := buf.String()
	if strings.Contains(svg, "stroke-dasharray") || strings.Contains(svg, `s:typ`) ||
		!strings.Contains(svg, `stroke-linejoin="miter"`) || !strings.Contains(svg, `fill-rule="nonzero"`) {
		t.Fatalf("Export: %s", svg)
	}
}
