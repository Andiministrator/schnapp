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

// ADR-0053 Punkt 8: s:aussen="true" hebt die Version auf 5 und kommt im Rundlauf an (Rechteck, abgerundet, Ellipse,
// mit Rand); in Version 4 ist es unbekannter Inhalt, der Kasten ein gewöhnlicher. Der Rand steht ohne s:-Angaben im <g>.
func TestSpotlightRundlauf(t *testing.T) {
	rot := document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 3}
	halb := color.NRGBA{A: 128}
	d := beispielDok(t, 120, 90)
	fuege(t, d,
		document.Kasten{Bereich: document.R(document.Pt(4, 4), document.Pt(60, 40)), Aussen: true, Fuellung: halb},
		document.Kasten{Bereich: document.R(document.Pt(64, 4), document.Pt(110, 50)), Aussen: true, Fuellung: halb,
			Eckradius: 8, Strich: rot},
		document.Kasten{Bereich: document.R(document.Pt(10, 50), document.Pt(60, 80)), Aussen: true, Fuellung: halb,
			Form: document.FormEllipse, Strich: rot})
	var buf bytes.Buffer
	if err := SchreibeArbeitsdatei(&buf, d, d.Ansichtsbild(), Metadaten{}); err != nil {
		t.Fatal(err)
	}
	svg := string(entpackeSVG(t, buf.Bytes()))
	if !strings.Contains(svg, `s:format="5"`) || strings.Count(svg, `s:aussen="true"`) != 3 || strings.Count(svg, `s:typ=`) != 3 {
		t.Fatalf("Arbeitsdatei: %s", svg)
	}
	g, err := LeseArbeitsdatei(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	o := g.Dokument.Objekte()
	if len(o) != 3 {
		t.Fatalf("%d Objekte", len(o))
	}
	for i, soll := range d.Objekte() {
		if !document.Gleich(o[i], soll) {
			t.Errorf("Objekt %d nach dem Rundlauf: %+v, Soll %+v", i, o[i], soll)
		}
	}
	// Version 4: s:aussen ist unbekannter Inhalt.
	g4, err := LeseArbeitsdatei(bytes.NewReader(pngMitSVG(t, buf.Bytes(), strings.Replace(svg, `s:format="5"`, `s:format="4"`, 1))))
	if err != nil {
		t.Fatal(err)
	}
	for i, o := range g4.Dokument.Objekte() {
		if o.(document.Kasten).Aussen {
			t.Errorf("Version 4, Objekt %d: Aussen gelesen", i)
		}
	}
	// Ohne Spotlight bleibt es bei der niedrigsten Version.
	d1 := beispielDok(t, 64, 48)
	fuege(t, d1, document.Kasten{Bereich: document.R(document.Pt(4, 4), document.Pt(40, 40)), Strich: rot})
	buf.Reset()
	if err := SchreibeArbeitsdatei(&buf, d1, d1.Ansichtsbild(), Metadaten{}); err != nil {
		t.Fatal(err)
	}
	if svg := string(entpackeSVG(t, buf.Bytes())); !strings.Contains(svg, `s:format="1"`) || strings.Contains(svg, "s:aussen") {
		t.Errorf("Rechteck: %s", svg)
	}
}

// Das Export-SVG, gerastert mit rsvg-convert, zeigt das Spotlight wie der Renderer, auch über einer Naht.
func TestExportSpotlightGerastert(t *testing.T) {
	rsvg, err := exec.LookPath("rsvg-convert")
	if err != nil {
		t.Skip("rsvg-convert nicht installiert")
	}
	for _, naht := range []bool{false, true} {
		b := image.NewNRGBA(image.Rect(0, 0, 240, 160))
		for i := range b.Pix {
			b.Pix[i] = 255
		}
		d, err := document.Neu(b)
		if err != nil {
			t.Fatal(err)
		}
		rot := document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 3}
		fuege(t, d,
			document.Kasten{Bereich: document.R(document.Pt(20.5, 20), document.Pt(90, 70.25)), Aussen: true,
				Fuellung: color.NRGBA{A: 128}, Eckradius: 10},
			document.Kasten{Bereich: document.R(document.Pt(140, 60), document.Pt(220, 140)), Aussen: true,
				Fuellung: color.NRGBA{B: 90, A: 100}, Form: document.FormEllipse, Strich: rot, Ebene: document.Ebene{Schatten: document.StandardSchatten(1)}})
		if naht {
			if err := d.SetzeStreifen([]document.Streifen{{Von: 110, Bis: 130}}); err != nil {
				t.Fatal(err)
			}
		}
		var buf bytes.Buffer
		if err := ExportiereSVG(&buf, d); err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		svg, pngPfad := filepath.Join(dir, "e.svg"), filepath.Join(dir, "e.png")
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
			t.Fatalf("Naht %v: Größe %v, soll %v", naht, gerastert.Bounds(), soll.Bounds())
		}
		schlimmst, bei := 0, image.Point{}
		for y := 0; y < soll.Bounds().Dy(); y++ {
			for x := 0; x < soll.Bounds().Dx(); x++ {
				if naht && x >= 110-int(document.KantenBandHalb) && x < 110+int(document.KantenBandHalb) {
					continue // die Kante der Naht zeichnen Renderer und rsvg verschieden fein
				}
				r1, g1, b1, _ := gerastert.At(x, y).RGBA()
				s := soll.NRGBAAt(x, y)
				for _, dd := range []int{int(r1>>8) - int(s.R), int(g1>>8) - int(s.G), int(b1>>8) - int(s.B)} {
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
			t.Errorf("Naht %v: größte Abweichung %d bei %v", naht, schlimmst, bei)
		}
		t.Logf("Naht %v: größte Abweichung %d bei %v", naht, schlimmst, bei)
	}
}

// F-1103: Ein Spotlight wirft keinen Schatten — auch nicht, wenn die Datei einen trägt: kein Filter im Export, und das
// gerasterte SVG gleicht dem Renderer (vorher fehlte außerhalb der Filterfläche die Abdunklung).
// F-1106: Der gemusterte Rand steht in der Arbeitsdatei als Näherung, nicht in Stücken (wenige Hundert Byte).
// F-1107: Liegt der helle Bereich ganz außerhalb des Zuschnitts, schreibt der Export weder Loch noch Rand.
func TestSpotlightKritik330(t *testing.T) {
	d := beispielDok(t, 3840, 2160)
	k := document.Kasten{Bereich: document.R(document.Pt(2, 2), document.Pt(3830, 2150)), Aussen: true,
		Fuellung: color.NRGBA{A: 128}, Form: document.FormEllipse,
		Strich: document.Strich{Farbe: color.NRGBA{R: 255, A: 255}, Breite: 1, Art: document.StrichGepunktet}}
	k.Ebene.Schatten = document.StandardSchatten(1)
	fuege(t, d, k)
	var buf bytes.Buffer
	if err := SchreibeArbeitsdatei(&buf, d, d.Ansichtsbild(), Metadaten{}); err != nil {
		t.Fatal(err)
	}
	if svg := entpackeSVG(t, buf.Bytes()); len(svg) > 4000 || bytes.Contains(svg, []byte("<filter")) {
		t.Errorf("Arbeitsdatei %d Byte, Filter %v", len(svg), bytes.Contains(svg, []byte("<filter")))
	}
	buf.Reset()
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "<filter") || strings.Contains(buf.String(), "filter=") {
		t.Error("Export mit Schattenfilter am Spotlight")
	}
	// Verborgener heller Bereich.
	d2 := beispielDok(t, 200, 120)
	fuege(t, d2, document.Kasten{Bereich: document.R(document.Pt(150, 80), document.Pt(190, 110)), Aussen: true,
		Fuellung: color.NRGBA{A: 128}, Strich: document.Strich{Farbe: color.NRGBA{R: 255, A: 255}, Breite: 3}})
	if err := d2.SetzeZuschnitt(image.Rect(0, 0, 100, 60)); err != nil {
		t.Fatal(err)
	}
	buf.Reset()
	if err := ExportiereSVG(&buf, d2); err != nil {
		t.Fatal(err)
	}
	if e := buf.String(); strings.Contains(e, "150") || strings.Contains(e, "stroke=") || !strings.Contains(e, `d="M0,0 H200 V120 H0 Z"`) {
		t.Errorf("Export verrät den verborgenen Bereich: %s", e)
	}
}

// F-1111 (Verify #330 V-1): Ein unsichtbarer Rand (Farbe „keine“, Breite aus dem Stil) zählt nicht zur Sichtbarkeit:
// Liegt der helle Bereich knapp außerhalb des Zuschnitts, schreibt der Export kein Loch.
func TestSpotlightKnappVerborgen(t *testing.T) {
	for _, k := range []document.Kasten{
		{Bereich: document.R(document.Pt(110, 20), document.Pt(190, 110)), Strich: document.Strich{Breite: 32}},
		{Bereich: document.R(document.Pt(100.5, 20), document.Pt(190, 110))},
	} {
		d := beispielDok(t, 200, 120)
		k.Aussen, k.Fuellung = true, color.NRGBA{A: 128}
		fuege(t, d, k)
		if err := d.SetzeZuschnitt(image.Rect(0, 0, 100, 120)); err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if err := ExportiereSVG(&buf, d); err != nil {
			t.Fatal(err)
		}
		if e := buf.String(); !strings.Contains(e, `d="M0,0 H200 V120 H0 Z"`) {
			t.Errorf("%v: Export verrät den Bereich: %s", k.Bereich, e)
		}
	}
}

// F-1117 (Sitzungs-QA Q-2): Sichtbarkeit am Umriss, nicht an der Hülle — eine Ellipse oder ein abgerundeter Bereich,
// dessen Hüllen-Ecke im Zuschnitt liegt, der Umriss aber nicht, steht nicht im Export; ein angeschnittener schon.
func TestSpotlightUmrissVerborgen(t *testing.T) {
	for _, fall := range []struct {
		k      document.Kasten
		sicher bool // Umriss reicht in den Zuschnitt
	}{
		{document.Kasten{Bereich: document.R(document.Pt(95, 55), document.Pt(195, 115)), Form: document.FormEllipse}, false},
		{document.Kasten{Bereich: document.R(document.Pt(98, 58), document.Pt(198, 118)), Eckradius: 40}, false},
		{document.Kasten{Bereich: document.R(document.Pt(80, 30), document.Pt(180, 110)), Form: document.FormEllipse}, true},
		// quer durch: kein Eckpunkt im offenen Stück, nur die Kanten durchqueren es
		{document.Kasten{Bereich: document.R(document.Pt(0, 20), document.Pt(150, 40))}, true},
	} {
		d := beispielDok(t, 200, 120)
		k := fall.k
		k.Aussen, k.Fuellung = true, color.NRGBA{A: 128}
		fuege(t, d, k)
		if err := d.SetzeZuschnitt(image.Rect(0, 0, 100, 60)); err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if err := ExportiereSVG(&buf, d); err != nil {
			t.Fatal(err)
		}
		nurRing := strings.Contains(buf.String(), `d="M0,0 H200 V120 H0 Z"`)
		if nurRing == fall.sicher {
			t.Errorf("%+v: nur äußerer Ring %v, Umriss sichtbar %v", k.Bereich, nurRing, fall.sicher)
		}
	}
}
