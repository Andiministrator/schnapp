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
	var buf bytes.Buffer
	if err := SchreibeArbeitsdatei(&buf, d, d.Ansichtsbild(), Metadaten{}); err != nil {
		t.Errorf("Arbeitsdatei nicht schreibbar: %v", err)
	}
}
