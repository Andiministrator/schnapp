// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/render"
)

var leinwandWeiss = color.NRGBA{255, 255, 255, 255}

func randDok(t *testing.T, z image.Rectangle, l color.NRGBA) *document.Dokument {
	t.Helper()
	d, err := document.Neu(beispielBild(40, 30))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeZuschnitt(z); err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeLeinwand(l); err != nil {
		t.Fatal(err)
	}
	return d
}

// ADR-0059 Punkt 6: Mit Rand schreibt die Arbeitsdatei Version 6 und s:leinwand; Lesen gibt Rand und Farbe zurück.
func TestLeinwandRundlauf(t *testing.T) {
	d := randDok(t, image.Rect(-5, -3, 45, 33), leinwandWeiss)
	svg := string(svgArbeitsdatei(d, Metadaten{}))
	if !strings.Contains(svg, `s:format="6"`) || !strings.Contains(svg, `s:leinwand="#ffffffff"`) ||
		!strings.Contains(svg, `s:zuschnitt="-5 -3 45 33"`) {
		t.Fatalf("SVG: %s", svg)
	}
	var buf bytes.Buffer
	if err := SchreibeArbeitsdatei(&buf, d, d.Ansichtsbild(), Metadaten{}); err != nil {
		t.Fatal(err)
	}
	g, err := LeseArbeitsdatei(&buf)
	if err != nil {
		t.Fatal(err)
	}
	n := g.Dokument
	if n.Zuschnitt() != d.Zuschnitt() || n.Leinwand() != leinwandWeiss || n.KannRueckgaengig() {
		t.Errorf("gelesen: %v %v, Verlauf %v", n.Zuschnitt(), n.Leinwand(), n.KannRueckgaengig())
	}
	a, err := LeseAngaben(strings.NewReader(svg))
	if err != nil || a.Leinwand != leinwandWeiss || a.Zuschnitt != d.Zuschnitt() {
		t.Errorf("Angaben: %+v %v", a, err)
	}
}

// Ohne Rand und ohne Farbe bleibt die Version wie bisher. Eine gesetzte Farbe ohne Rand wird geschrieben (Version 6)
// und überlebt Speichern und Laden, damit ein späterer Rand sie bekommt (ADR-0059 Nachtrag 1, Kritik K-7, F-1223).
func TestLeinwandOhneRand(t *testing.T) {
	d := randDok(t, image.Rect(-5, 0, 40, 30), leinwandWeiss)
	if err := d.SetzeZuschnitt(image.Rect(0, 0, 40, 30)); err != nil {
		t.Fatal(err)
	}
	svg := string(svgArbeitsdatei(d, Metadaten{}))
	if !strings.Contains(svg, `s:format="6"`) || !strings.Contains(svg, `s:leinwand="#ffffffff"`) {
		t.Errorf("SVG: %s", svg)
	}
	a, err := LeseAngaben(strings.NewReader(svg))
	if err != nil || a.Leinwand != leinwandWeiss {
		t.Errorf("gelesen: %+v %v", a, err)
	}
	if err := d.SetzeLeinwand(color.NRGBA{}); err != nil {
		t.Fatal(err)
	}
	svg = string(svgArbeitsdatei(d, Metadaten{}))
	if !strings.Contains(svg, `s:format="1"`) || strings.Contains(svg, "s:leinwand") {
		t.Errorf("ohne Farbe: %s", svg)
	}
	// Durchsichtig mit Rand: Version 6, aber kein s:leinwand.
	d = randDok(t, image.Rect(-5, 0, 40, 30), color.NRGBA{})
	svg = string(svgArbeitsdatei(d, Metadaten{}))
	if !strings.Contains(svg, `s:format="6"`) || strings.Contains(svg, "s:leinwand") {
		t.Errorf("SVG durchsichtig: %s", svg)
	}
}

// docs/format.md 7.1: Ein Rand vor Version 6 ist beschädigt; ab 6 gelten die Grenzen; s:leinwand ist Darstellung.
func TestLeinwandLesen(t *testing.T) {
	svg := func(version, zuschnitt, extra string) string {
		return `<svg xmlns="http://www.w3.org/2000/svg" xmlns:s="` + ns + `" s:format="` + version +
			`" width="40" height="30"><metadata><s:ansicht s:zuschnitt="` + zuschnitt + `"` + extra +
			`/></metadata><g s:ebene="objekte"/></svg>`
	}
	for name, f := range map[string]struct {
		svg  string
		teil string
	}{
		"Rand in Version 5":        {svg("5", "-1 0 40 30", ""), "vor Formatversion 6"},
		"Rand in Version 1":        {svg("1", "0 0 41 30", ` s:leinwand="#ffffffff"`), "vor Formatversion 6"},
		"trifft das Bild nicht":    {svg("6", "40 0 50 30", ""), "trifft das Bild"},
		"zu weit":                  {svg("6", "-40000 0 40 30", ""), "zu weit"},
		"Ansicht zu groß":          {svg("6", "-20000 -20000 12000 12000", ""), "Ansicht"},
		"Ansicht breiter MaxSeite": {svg("6", "-32768 0 40 30", ""), "Ansicht"},
	} {
		// LeseAngaben reicht die Fehler der Prüfung ohne ErrBeschaedigt durch (wie bisher, PruefeInhalt); der Leser
		// selbst meldet ErrBeschaedigt.
		_, err := LeseAngaben(strings.NewReader(f.svg))
		if err == nil || !strings.Contains(err.Error(), f.teil) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, f := range map[string]struct {
		svg  string
		soll color.NRGBA
	}{
		"gültig":              {svg("6", "-1 0 40 30", ` s:leinwand="#11223344"`), color.NRGBA{0x11, 0x22, 0x33, 0x44}},
		"ungültig":            {svg("6", "-1 0 40 30", ` s:leinwand="weiss"`), color.NRGBA{}},
		"fehlt":               {svg("6", "-1 0 40 30", ""), color.NRGBA{}},
		"Version 5 ohne Rand": {svg("5", "0 0 40 30", ` s:leinwand="#ffffffff"`), color.NRGBA{}},
		"Großbuchstaben":      {svg("6", "-1 0 40 30", ` s:leinwand="#FFFFFFFF"`), leinwandWeiss},
	} {
		a, err := LeseAngaben(strings.NewReader(f.svg))
		if err != nil || a.Leinwand != f.soll {
			t.Errorf("%s: %v %v", name, a, err)
		}
	}
}

// ADR-0059 Punkt 6: Der SVG-Export legt je Kachel ein Rechteck in der Leinwandfarbe unter das Bild und bettet nur den
// Schnitt mit dem Original ein; durchsichtig ohne Rechteck.
func TestExportSVGMitRand(t *testing.T) {
	d := randDok(t, image.Rect(-5, -3, 45, 30), leinwandWeiss)
	var buf bytes.Buffer
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	s := buf.String()
	if !strings.Contains(s, `width="50" height="33" viewBox="0 0 50 33"`) {
		t.Errorf("Größe fehlt: %.300s", s)
	}
	if !strings.Contains(s, `<rect x="-5" y="-3" width="50" height="33" fill="#ffffff"/>`) {
		t.Errorf("Leinwand-Rechteck fehlt: %.600s", s)
	}
	if !strings.Contains(s, `<image x="0" y="0" width="40" height="30"`) {
		t.Errorf("Bild nicht auf das Original begrenzt: %.600s", s)
	}
	d = randDok(t, image.Rect(-5, -3, 45, 30), color.NRGBA{})
	buf.Reset()
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "<rect") {
		t.Error("durchsichtiger Rand mit Rechteck")
	}
}

// Das Export-SVG mit Rand, gerastert mit rsvg-convert, zeigt dasselbe wie der Renderer: Rand in der Leinwandfarbe,
// ein Kasten im Rand, ein Spotlight, das den Rand mit abdunkelt (ADR-0059 Punkte 4 und 5); durchsichtig mit Alpha 0.
func TestExportSVGMitRandGerastert(t *testing.T) {
	rsvg, err := exec.LookPath("rsvg-convert")
	if err != nil {
		t.Skip("rsvg-convert nicht installiert")
	}
	for _, l := range []color.NRGBA{leinwandWeiss, {}} {
		d := randDok(t, image.Rect(-30, -20, 70, 50), l)
		fuege(t, d,
			document.Kasten{Bereich: document.R(document.Pt(-25, -15), document.Pt(10, 5)),
				Strich: document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 3}},
			document.Kasten{Bereich: document.R(document.Pt(5, 5), document.Pt(30, 25)), Aussen: true,
				Fuellung: color.NRGBA{A: 128}})
		var buf bytes.Buffer
		if err := ExportiereSVG(&buf, d); err != nil {
			t.Fatal(err)
		}
		ordner := t.TempDir()
		svg, pngPfad := filepath.Join(ordner, "a.svg"), filepath.Join(ordner, "a.png")
		if err := os.WriteFile(svg, buf.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command(rsvg, "-o", pngPfad, svg).CombinedOutput(); err != nil {
			t.Fatalf("rsvg-convert: %v %s", err, out)
		}
		f, err := os.Open(pngPfad)
		if err != nil {
			t.Fatal(err)
		}
		gerastert, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		soll, err := render.Bild(d)
		if err != nil {
			t.Fatal(err)
		}
		if gerastert.Bounds().Size() != soll.Bounds().Size() {
			t.Fatalf("Größe %v, soll %v", gerastert.Bounds(), soll.Bounds())
		}
		schlimmst, bei := 0, image.Point{}
		for y := 0; y < soll.Bounds().Dy(); y++ {
			for x := 0; x < soll.Bounds().Dx(); x++ {
				g := color.NRGBAModel.Convert(gerastert.At(x, y)).(color.NRGBA)
				s := soll.NRGBAAt(x, y)
				diffs := []int{int(g.A) - int(s.A)}
				if s.A > 0 {
					diffs = append(diffs, int(g.R)-int(s.R), int(g.G)-int(s.G), int(g.B)-int(s.B))
				}
				for _, dd := range diffs {
					if dd < 0 {
						dd = -dd
					}
					if dd > schlimmst {
						schlimmst, bei = dd, image.Pt(x, y)
					}
				}
			}
		}
		if schlimmst > 24 {
			t.Errorf("Leinwand %v: größte Abweichung %d bei %v", l, schlimmst, bei)
		}
		// Ecke im Rand: Leinwandfarbe, im Spotlight halb abgedunkelt.
		if c := soll.NRGBAAt(0, 0); l.A > 0 && (c.R > 140 || c.R < 115 || c.A != 255) || l.A == 0 && c.A != 128 {
			t.Errorf("Leinwand %v: Ecke im Rand %v", l, c)
		}
	}
}

// Kritik K-2 (F-1218): Rand und Streifen zusammen halten die Grenzen nur gemeinsam; alle Lesewege setzen beides in
// einem Schritt und lesen, was geschrieben wurde.
func TestRandMitStreifenRundlauf(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, document.MaxSeite, 16)))
	if err != nil {
		t.Fatal(err)
	}
	st := []document.Streifen{{Von: 1000, Bis: 11000}}
	z := image.Rect(-2000, 0, document.MaxSeite+2000, 16)
	if err := d.SetzeAnsicht(z, st); err != nil {
		t.Fatal(err)
	}
	fuege(t, d, document.Kasten{Bereich: document.R(document.Pt(-1500, 2), document.Pt(-1000, 12)), Strich: beispielRot})
	var buf bytes.Buffer
	if err := SchreibeArbeitsdatei(&buf, d, d.Ansichtsbild(), Metadaten{}); err != nil {
		t.Fatal(err)
	}
	daten := buf.Bytes()
	g, err := LeseArbeitsdatei(bytes.NewReader(daten))
	if err != nil || g.Dokument.Zuschnitt() != z || g.Dokument.Groesse() != d.Groesse() {
		t.Fatalf("LeseArbeitsdatei: %v", err)
	}
	m, err := LeseMetadaten(bytes.NewReader(daten))
	if err != nil || image.Pt(m.Breite, m.Hoehe) != d.Groesse() {
		t.Errorf("LeseMetadaten: %+v %v", m, err)
	}
	if _, err := LeseAngaben(bytes.NewReader(svgArbeitsdatei(d, Metadaten{}))); err != nil {
		t.Errorf("LeseAngaben: %v", err)
	}
	if _, err := d.NurObjekte([]int{1}); err != nil {
		t.Errorf("NurObjekte: %v", err)
	}
}
