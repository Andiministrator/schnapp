// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

// ADR-0023 Nachtrag 25 (F-1742, Verify 85a9d74f): Der SVG-Export (gerastert mit rsvg-convert) zeigt Pfeile über einer
// Naht wie der Renderer, mit Rahmen, Zuschnitt, Rand, Zeilen- und Spaltennähten, als Textmarker und entartet; ein
// Streifen am Rand oder außerhalb des Zuschnitts lässt den Pfeil nicht in den Rahmen ragen (W-1). Übernommen aus den
// Gegenproben des Verify-Laufs.

import (
	"bytes"
	"fmt"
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

func rasterWeiss(b, h int) *image.NRGBA {
	bild := image.NewNRGBA(image.Rect(0, 0, b, h))
	for i := range bild.Pix {
		bild.Pix[i] = 255
	}
	return bild
}

// rasterSVGUndBild liefert das mit rsvg gerasterte Export-SVG und das Bild des Renderers.
func rasterSVGUndBild(t *testing.T, d *document.Dokument, name string) (image.Image, *image.NRGBA, string) {
	t.Helper()
	rsvg, err := exec.LookPath("rsvg-convert")
	if err != nil {
		t.Skip("rsvg-convert fehlt")
	}
	var buf bytes.Buffer
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	sp, pp := filepath.Join(dir, name+".svg"), filepath.Join(dir, name+".png")
	if err := os.WriteFile(sp, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(rsvg, "-o", pp, sp).CombinedOutput(); err != nil {
		t.Fatalf("rsvg-convert: %v %s", err, out)
	}
	f, err := os.Open(pp)
	if err != nil {
		t.Fatal(err)
	}
	ist, err := png.Decode(f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	soll, err := render.Bild(d)
	if err != nil {
		t.Fatal(err)
	}
	return ist, soll, buf.String()
}

// rasterAbweichung zählt Pixel, die zwischen rsvg und Renderer um mehr als tol abweichen, außerhalb der Kantenbänder der
// Spaltennähte bei den Ansichts-x in naehte (plus versatz des Effektrahmens).
func rasterAbweichung(ist image.Image, soll *image.NRGBA, naehte []int, tol int) (int, image.Point) {
	n, bei := 0, image.Point{}
	for y := 0; y < soll.Bounds().Dy(); y++ {
	x:
		for x := 0; x < soll.Bounds().Dx(); x++ {
			for _, nx := range naehte {
				if abs(x-nx) <= document.KantenBandHalb+2 {
					continue x
				}
			}
			g := color.NRGBAModel.Convert(ist.At(ist.Bounds().Min.X+x, ist.Bounds().Min.Y+y)).(color.NRGBA)
			s := soll.NRGBAAt(soll.Rect.Min.X+x, soll.Rect.Min.Y+y)
			dd := []int{int(g.A) - int(s.A)}
			if s.A > 64 && g.A > 64 {
				dd = append(dd, int(g.R)-int(s.R), int(g.G)-int(s.G), int(g.B)-int(s.B))
			}
			for _, v := range dd {
				if v > tol || -v > tol {
					if n == 0 {
						bei = image.Pt(x, y)
					}
					n++
					break
				}
			}
		}
	}
	return n, bei
}

// Verify 85a9d74f: Pfeil über einer Naht, dessen Spitze über den Rand der Ansicht hinausragt, mit Rahmen (Bildeffekt). Der Renderer
// schneidet an der Ansicht ab; der Export legt den Pfeil außerhalb der Kacheln.
func TestPfeilNahtRasterRagtInDenRahmen(t *testing.T) {
	for _, naht := range []bool{false, true} {
		d, err := document.Neu(rasterWeiss(300, 150))
		if err != nil {
			t.Fatal(err)
		}
		pf := document.GeraderPfeil(document.Pt(20, 75), document.Pt(310, 75), document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 12})
		fuege(t, d, pf)
		nx := []int{}
		if naht {
			if err := d.SetzeStreifen([]document.Streifen{{Von: 100, Bis: 140}}); err != nil {
				t.Fatal(err)
			}
			nx = append(nx, 100+20)
		}
		if err := d.SetzeBildeffekte(document.Bildeffekte{Rahmen: 20, RahmenFarbe: color.NRGBA{G: 120, B: 255, A: 255}}); err != nil {
			t.Fatal(err)
		}
		ist, soll, _ := rasterSVGUndBild(t, d, fmt.Sprintf("rahmen-naht-%v", naht))
		if ist.Bounds().Size() != soll.Bounds().Size() {
			t.Fatalf("Naht %v: Größe %v gegen %v", naht, ist.Bounds(), soll.Bounds())
		}
		n, bei := rasterAbweichung(ist, soll, nx, 64)
		// Punkt im Rahmen rechts neben der Ansicht auf Höhe des Pfeils
		gx := soll.Bounds().Dx() - 12
		g := color.NRGBAModel.Convert(ist.At(ist.Bounds().Min.X+gx, ist.Bounds().Min.Y+95)).(color.NRGBA)
		s := soll.NRGBAAt(soll.Rect.Min.X+gx, soll.Rect.Min.Y+95)
		t.Logf("Naht %v: %d abweichende Pixel (erstes bei %v); Rahmenpunkt (%d,95): SVG %v, Renderer %v", naht, n, bei, gx, g, s)
		if n > 20 {
			t.Errorf("Naht %v: SVG-Export und Renderer weichen in %d Pixeln ab", naht, n)
		}
	}
}

// Verify 85a9d74f: dasselbe mit Zuschnitt ohne Effekte (das äußere svg schneidet ab) und mit Rand (Leinwand, ADR-0059).
func TestPfeilNahtRasterZuschnittUndRand(t *testing.T) {
	for _, fall := range []string{"zuschnitt", "rand", "zeilen+spalten"} {
		d, err := document.Neu(rasterWeiss(300, 150))
		if err != nil {
			t.Fatal(err)
		}
		gebogen := document.GeraderPfeil(document.Pt(30, 120), document.Pt(280, 110), document.Strich{Farbe: color.NRGBA{B: 200, A: 255}, Breite: 6})
		gebogen = gebogen.MitGriff(gebogen.Griff().Plus(document.Pt(0, -70)))
		fuege(t, d, document.GeraderPfeil(document.Pt(5, 20), document.Pt(310, 140), document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 10}), gebogen)
		var nx []int
		switch fall {
		case "zuschnitt":
			if err := d.SetzeAnsicht(image.Rect(20, 10, 280, 140), []document.Streifen{{Von: 100, Bis: 140}}); err != nil {
				t.Fatal(err)
			}
			nx = []int{80}
		case "rand":
			if err := d.SetzeRand(image.Rect(-30, -20, 340, 170), color.NRGBA{R: 240, G: 240, B: 200, A: 255}); err != nil {
				t.Fatal(err)
			}
			if err := d.SetzeStreifen([]document.Streifen{{Von: 100, Bis: 140}}); err != nil {
				t.Fatal(err)
			}
			nx = []int{130}
		case "zeilen+spalten":
			if err := d.SetzeAnsicht(image.Rect(0, 0, 300, 150), []document.Streifen{{Von: 100, Bis: 140}, {Von: 200, Bis: 230},
				{Zeilen: true, Von: 60, Bis: 90}}); err != nil {
				t.Fatal(err)
			}
			nx = []int{100, 160}
		}
		ist, soll, _ := rasterSVGUndBild(t, d, "fall-"+fall)
		if ist.Bounds().Size() != soll.Bounds().Size() {
			t.Fatalf("%s: Größe %v gegen %v", fall, ist.Bounds(), soll.Bounds())
		}
		// Zeilennaht von Hand ausnehmen
		n, bei := 0, image.Point{}
		if fall == "zeilen+spalten" {
			sub := soll.SubImage(image.Rect(0, 0, soll.Rect.Dx(), 60-document.KantenBandHalb-2)).(*image.NRGBA)
			n, bei = rasterAbweichung(ist, sub, nx, 64)
			unten := image.Rect(0, 60+document.KantenBandHalb+2, soll.Rect.Dx(), soll.Rect.Dy())
			s2 := soll.SubImage(unten).(*image.NRGBA)
			type sub2 interface {
				SubImage(image.Rectangle) image.Image
			}
			n2, bei2 := rasterAbweichung(ist.(sub2).SubImage(unten), s2, nx, 64)
			if n == 0 {
				bei = bei2.Add(unten.Min)
			}
			n += n2
		} else {
			n, bei = rasterAbweichung(ist, soll, nx, 64)
		}
		t.Logf("%s: %d abweichende Pixel (erstes bei %v), Ansicht %v", fall, n, bei, d.Groesse())
		if n > 30 {
			t.Errorf("%s: SVG-Export und Renderer weichen in %d Pixeln ab", fall, n)
		}
	}
}

// Verify 85a9d74f: Textmarker (multiplizierend) in einer zweiten Kachelfolge (ohne Bild in derselben Kachel) und in der
// Ansichtsschicht mischen wie im Renderer.
func TestPfeilNahtRasterTextmarker(t *testing.T) {
	b := rasterWeiss(200, 160)
	for y := 0; y < 160; y++ {
		for x := 60; x < 100; x++ {
			b.SetNRGBA(x, y, color.NRGBA{A: 255})
		}
	}
	d, err := document.Neu(b)
	if err != nil {
		t.Fatal(err)
	}
	gelb := color.NRGBA{R: 0xFF, G: 0xE6, B: 0x28, A: 0xFF}
	mk := func(x1, y float64) document.Pfeil {
		m := document.GeraderPfeil(document.Pt(10, y), document.Pt(x1, y), document.Strich{Farbe: gelb, Breite: 20})
		m.Ende = document.KopfKeine
		m.Ebene.Mischung = document.MischMultiplizieren
		return m
	}
	m1 := mk(195, 20) // über der Naht: Ansichtsschicht
	m2 := mk(120, 60) // links der Naht: zweite Kachelfolge
	m3 := mk(120, 100)
	m3.Ebene = m3.Ebene.MitDeckkraft(50)
	m4 := mk(195, 140) // über der Naht mit Schatten
	m4.Ebene.Schatten = document.Schatten{An: true, Winkel: 90, Laenge: 4, Farbe: color.NRGBA{B: 200, A: 255}}
	fuege(t, d, m1, m2, m3, m4)
	if err := d.SetzeStreifen([]document.Streifen{{Von: 150, Bis: 170}}); err != nil {
		t.Fatal(err)
	}
	ist, soll, svg := rasterSVGUndBild(t, d, "marker")
	t.Logf("Folgen: objekte-2 %v, objekte-4 %v", strings.Contains(svg, "objekte-2"), strings.Contains(svg, "objekte-4"))
	for _, p := range []image.Point{{30, 20}, {80, 20}, {165, 20}, {30, 60}, {80, 60}, {30, 100}, {80, 100}, {30, 140}, {80, 140}, {165, 140}} {
		g := color.NRGBAModel.Convert(ist.At(p.X, p.Y)).(color.NRGBA)
		s := soll.NRGBAAt(p.X, p.Y)
		ok := abs(int(g.R)-int(s.R)) <= 4 && abs(int(g.G)-int(s.G)) <= 4 && abs(int(g.B)-int(s.B)) <= 4
		if !ok {
			t.Errorf("Punkt %v: SVG %v, Renderer %v", p, g, s)
		}
	}
	n, bei := rasterAbweichung(ist, soll, []int{150}, 64)
	t.Logf("Marker: %d abweichende Pixel (erstes bei %v)", n, bei)
}

// Verify 85a9d74f: Beide Enden im selben Streifen, sichtbar nur durch die Strichbreite bzw. den Bogen: entarteter Pfeil.
func TestPfeilNahtRasterBeideEndenImStreifen(t *testing.T) {
	for _, fall := range []string{"dick", "gebogen"} {
		d, err := document.Neu(rasterWeiss(300, 150))
		if err != nil {
			t.Fatal(err)
		}
		pf := document.GeraderPfeil(document.Pt(105, 60), document.Pt(135, 60), document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 30})
		if fall == "gebogen" {
			pf = document.GeraderPfeil(document.Pt(120, 20), document.Pt(120, 130), document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 6})
			pf = pf.MitGriff(pf.Griff().Plus(document.Pt(90, 0)))
		}
		fuege(t, d, pf)
		if err := d.SetzeStreifen([]document.Streifen{{Von: 100, Bis: 140}}); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: sichtbar %v, über Naht %v, Ansicht %+v", fall, d.ObjektSichtbar(pf), d.PfeilUeberNaht(pf), d.PfeilAnsicht(pf))
		ist, soll, svg := rasterSVGUndBild(t, d, "entartet-"+fall)
		if strings.Contains(svg, "NaN") || strings.Contains(svg, "Inf") {
			t.Errorf("%s: NaN/Inf im SVG", fall)
		}
		n, bei := rasterAbweichung(ist, soll, []int{100}, 64)
		tinte := 0
		for i := 0; i < len(soll.Pix); i += 4 {
			if soll.Pix[i+1] < 200 {
				tinte++
			}
		}
		t.Logf("%s: %d abweichende Pixel (erstes bei %v), Tinte im Renderer %d", fall, n, bei, tinte)
		if n > 30 {
			t.Errorf("%s: SVG-Export und Renderer weichen in %d Pixeln ab", fall, n)
		}
	}
}

// W-F: Streifen am Rand der Ansicht (keine Naht, also keine Maske): Pfeil mit Ende im Streifen und Rahmen.
func TestPfeilNahtRasterStreifenAmRandMitRahmen(t *testing.T) {
	for _, fall := range []string{"streifen-links", "streifen-ausserhalb-zuschnitt", "ohne-effekt"} {
		d, err := document.Neu(rasterWeiss(300, 150))
		if err != nil {
			t.Fatal(err)
		}
		pf := document.GeraderPfeil(document.Pt(20, 75), document.Pt(200, 75), document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 24})
		fuege(t, d, pf)
		var err2 error
		switch fall {
		case "streifen-links", "ohne-effekt":
			err2 = d.SetzeStreifen([]document.Streifen{{Von: 0, Bis: 40}})
		default:
			err2 = d.SetzeAnsicht(image.Rect(40, 0, 300, 150), []document.Streifen{{Von: 0, Bis: 30}})
		}
		if err2 != nil {
			t.Logf("%s: Ansicht abgelehnt: %v", fall, err2)
			continue
		}
		if fall != "ohne-effekt" {
			if err := d.SetzeBildeffekte(document.Bildeffekte{Rahmen: 20, RahmenFarbe: color.NRGBA{G: 120, B: 255, A: 255}}); err != nil {
				t.Fatal(err)
			}
		}
		ist, soll, svg := rasterSVGUndBild(t, d, fall)
		n, bei := rasterAbweichung(ist, soll, nil, 64)
		t.Logf("%s: Streifen %v, Nähte %d, Maske %v, über Naht %v, Größe %v/%v: %d abweichende Pixel (erstes bei %v)", fall, d.Streifen(), len(d.Naehte()),
			strings.Contains(svg, `mask="url(#spalt)"`), d.PfeilUeberNaht(pf), ist.Bounds().Size(), soll.Bounds().Size(), n, bei)
		if n > 20 {
			t.Errorf("%s: SVG-Export und Renderer weichen in %d Pixeln ab", fall, n)
		}
	}
}
