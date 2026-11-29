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
	"regexp"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/icons"
	"github.com/Andiministrator/schnapp/internal/render"
)

// F-1090 (Kritik #332 K-1): Das Export-SVG eines durchscheinenden Kreuzes, gerastert mit rsvg-convert, deckt die
// Kreuzung wie einen Arm (Vereinigung, ein Pfad je Farbe); die runde Plakette ist eine Ellipse.
func TestExportStempelGerastert(t *testing.T) {
	rsvg, err := exec.LookPath("rsvg-convert")
	if err != nil {
		t.Skip("rsvg-convert nicht installiert")
	}
	b := image.NewNRGBA(image.Rect(0, 0, 260, 260))
	for i := range b.Pix {
		b.Pix[i] = 255
	}
	d, err := document.Neu(b)
	if err != nil {
		t.Fatal(err)
	}
	fuege(t, d,
		document.Stempel{Name: "cross", Bereich: document.R(document.Pt(0, 0), document.Pt(240, 240)),
			Farbe: color.NRGBA{B: 200, A: 128}},
		document.Stempel{Name: "check", Bereich: document.R(document.Pt(200, 200), document.Pt(248, 248)),
			Farbe: color.NRGBA{R: 255, G: 255, B: 255, A: 255}, Grund: color.NRGBA{G: 160, A: 255}})
	var buf bytes.Buffer
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	svg := buf.String()
	if n := strings.Count(svg, `fill-opacity`); n != 1 || !strings.Contains(svg, "<ellipse") {
		t.Errorf("%d fill-opacity (Soll 1), Ellipse %v", n, strings.Contains(svg, "<ellipse"))
	}
	dir := t.TempDir()
	sp, pp := filepath.Join(dir, "e.svg"), filepath.Join(dir, "e.png")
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
	bild, err := png.Decode(f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	mitte, arm := bild.At(120, 120), bild.At(80, 80) // Kreuzung bei (12,12), Arm bei (8,8) im Raster
	r1, g1, b1, _ := mitte.RGBA()
	r2, g2, b2, _ := arm.RGBA()
	if d := int(r1>>8) - int(r2>>8) + int(g1>>8) - int(g2>>8) + int(b1>>8) - int(b2>>8); d > 6 || d < -6 ||
		r2>>8 > 200 {
		t.Errorf("Kreuzung %v, Arm %v: Überlappung doppelt gedeckt oder nichts gezeichnet", mitte, arm)
	}
}

// F-1091 (Kritik #332 K-2): 500 riesige Stempel mit Plakette ergeben eine kleine Darstellung (Plakette als Ellipse,
// Zeichen auf Hundertstel), und die Arbeitsdatei lässt sich schreiben.
func TestStempelDarstellungKompakt(t *testing.T) {
	d := beispielDok(t, 100, 100)
	var stempel []document.Objekt
	for i := range 500 {
		v := float64(i)
		stempel = append(stempel, document.Stempel{Name: "check", Bereich: document.R(document.Pt(-9e5+v, -9e5), document.Pt(9e5, 9e5-v)),
			Farbe: color.NRGBA{A: 255}, Grund: color.NRGBA{G: 160, A: 255}})
	}
	fuege(t, d, stempel...)
	if n := len(AngabenSVG(d)); n > 1<<20 {
		t.Errorf("Darstellung %d Bytes, Soll unter 1 MiB", n)
	}
	// Punkte der Darstellung auf Hundertstel (F-1099): an gebrochener Lage keine Zahl mit mehr als zwei Nachkommastellen.
	d2 := beispielDok(t, 100, 100)
	fuege(t, d2, document.Stempel{Name: "check", Bereich: document.R(document.Pt(1.234567, 2.345678), document.Pt(50.111111, 51.222222)),
		Farbe: color.NRGBA{A: 255}})
	a := string(AngabenSVG(d2))
	i := strings.Index(a, `<path d="`)
	if i < 0 {
		t.Fatal("kein Pfad")
	}
	pfad := a[i : i+strings.Index(a[i:], `"/>`)]
	if m := regexp.MustCompile(`\.\d{3,}`).FindString(pfad); m != "" {
		t.Errorf("Zahl mit mehr als zwei Nachkommastellen (%q) in %.200s", m, pfad)
	}
	var buf bytes.Buffer
	if err := SchreibeArbeitsdatei(&buf, d, d.Ansichtsbild(), Metadaten{}); err != nil {
		t.Errorf("Arbeitsdatei nicht schreibbar: %v", err)
	}
}

// F-1097, F-1099 (Verify #332 V-1, V-3): Alle Zeichen, halb durchscheinend, mit und ohne Plakette, an gebrochener
// Lage: Das Export-SVG (gerastert mit rsvg-convert) und der Renderer weichen in keinem Pixel um mehr als 24 Stufen ab —
// auch nicht an Kanten, an denen früher überlappende Teile die Kantenglättung doppelt zählten.
func TestExportStempelAlleWieRenderer(t *testing.T) {
	rsvg, err := exec.LookPath("rsvg-convert")
	if err != nil {
		t.Skip("rsvg-convert nicht installiert")
	}
	const seite = 168.0
	b := image.NewNRGBA(image.Rect(0, 0, 1220, 400))
	for i := range b.Pix {
		b.Pix[i] = 255
	}
	d, err := document.Neu(b)
	if err != nil {
		t.Fatal(err)
	}
	for i, z := range icons.Stempel {
		x := float64(i%6)*200 + 10.3
		y := float64(i/6)*195 + 12.6
		st := document.Stempel{Name: z.Name, Bereich: document.R(document.Pt(x, y), document.Pt(x+seite, y+seite)),
			Farbe: color.NRGBA{A: 128}}
		if i%3 == 2 { // jedes dritte mit Plakette (halb durchscheinend grün)
			st.Grund = color.NRGBA{G: 160, A: 128}
		}
		fuege(t, d, st)
	}
	soll, err := render.Bild(d)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	sp, pp := filepath.Join(dir, "e.svg"), filepath.Join(dir, "e.png")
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
	schlimmst, zahl := 0, 0
	for y := 0; y < 400; y++ {
		for x := 0; x < 1220; x++ {
			r1, g1, b1, _ := ist.At(x, y).RGBA()
			c := soll.NRGBAAt(x, y)
			for _, dd := range []int{int(r1>>8) - int(c.R), int(g1>>8) - int(c.G), int(b1>>8) - int(c.B)} {
				if dd < 0 {
					dd = -dd
				}
				if dd > schlimmst {
					schlimmst = dd
				}
				if dd > 24 {
					zahl++
				}
			}
		}
	}
	if zahl > 0 {
		t.Errorf("%d Farbwerte über 24 Stufen verschieden, schlimmster %d", zahl, schlimmst)
	}
	t.Logf("schlimmste Abweichung %d Stufen", schlimmst)
}
