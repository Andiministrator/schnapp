// SPDX-License-Identifier: GPL-3.0-or-later

// Command readmebild schreibt das synthetische Bildschirmfoto, das die Bilder im README zeigen (Karte #459): eine
// erfundene Web-Anwendung mit Navigation, Kennzahlen, Balkendiagramm und einem Feld mit einem Beispiel-Schlüssel zum
// Schwärzen. Keine echten Inhalte, nur Go-Schriften (CLAUDE.md: keine echten Bildschirmfotos im Repo).
//
//	go run ./scripts/readmebild tmp/readme/app.png
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const breite, hoehe = 1200, 760

var (
	grund    = color.NRGBA{R: 0xF4, G: 0xF5, B: 0xF7, A: 0xFF}
	kopf     = color.NRGBA{R: 0x1F, G: 0x29, B: 0x37, A: 0xFF}
	navi     = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
	linie    = color.NRGBA{R: 0xE2, G: 0xE5, B: 0xEA, A: 0xFF}
	text     = color.NRGBA{R: 0x1F, G: 0x29, B: 0x37, A: 0xFF}
	grau     = color.NRGBA{R: 0x6B, G: 0x72, B: 0x80, A: 0xFF}
	blau     = color.NRGBA{R: 0x25, G: 0x63, B: 0xEB, A: 0xFF}
	hellblau = color.NRGBA{R: 0xDB, G: 0xEA, B: 0xFE, A: 0xFF}
	gruen    = color.NRGBA{R: 0x16, G: 0xA3, B: 0x4A, A: 0xFF}
	weiss    = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
)

func schrift(daten []byte, groesse float64) font.Face {
	f, err := opentype.Parse(daten)
	if err != nil {
		panic(err)
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: groesse, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		panic(err)
	}
	return face
}

func flaeche(b *image.NRGBA, r image.Rectangle, c color.NRGBA) {
	draw.Draw(b, r, image.NewUniform(c), image.Point{}, draw.Src)
}

func schreibe(b *image.NRGBA, f font.Face, c color.NRGBA, x, y int, s string) {
	d := font.Drawer{Dst: b, Src: image.NewUniform(c), Face: f, Dot: fixed.P(x, y)}
	d.DrawString(s)
}

func rahmen(b *image.NRGBA, r image.Rectangle, c color.NRGBA) {
	flaeche(b, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+1), c)
	flaeche(b, image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y), c)
	flaeche(b, image.Rect(r.Min.X, r.Min.Y, r.Min.X+1, r.Max.Y), c)
	flaeche(b, image.Rect(r.Max.X-1, r.Min.Y, r.Max.X, r.Max.Y), c)
}

func karte(b *image.NRGBA, r image.Rectangle) {
	flaeche(b, r, weiss)
	rahmen(b, r, linie)
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Aufruf: readmebild ZIEL.png")
		os.Exit(2)
	}
	b := image.NewNRGBA(image.Rect(0, 0, breite, hoehe))
	flaeche(b, b.Rect, grund)
	klein, normal, fett, gross := schrift(goregular.TTF, 13), schrift(goregular.TTF, 15), schrift(gobold.TTF, 15),
		schrift(gobold.TTF, 26)

	// Kopf
	flaeche(b, image.Rect(0, 0, breite, 56), kopf)
	schreibe(b, schrift(gobold.TTF, 18), weiss, 24, 35, "Sample Analytics")
	schreibe(b, normal, color.NRGBA{R: 0xD1, G: 0xD5, B: 0xDB, A: 0xFF}, 1010, 34, "Help    Sign out")

	// Navigation
	flaeche(b, image.Rect(0, 56, 220, hoehe), navi)
	flaeche(b, image.Rect(219, 56, 220, hoehe), linie)
	for i, n := range []string{"Overview", "Reports", "Customers", "Invoices", "Settings"} {
		y := 100 + i*44
		if i == 0 {
			flaeche(b, image.Rect(12, y-26, 208, y+12), hellblau)
			schreibe(b, fett, blau, 28, y, n)
			continue
		}
		schreibe(b, normal, text, 28, y, n)
	}

	// Titel und Kennzahlen
	schreibe(b, gross, text, 252, 104, "Monthly overview")
	schreibe(b, normal, grau, 252, 130, "All figures are example data.")
	for i, k := range [][3]string{{"Visitors", "48,210", "+12 %"}, {"Sign-ups", "1,904", "+4 %"}, {"Revenue", "$31,870", "+9 %"}} {
		r := image.Rect(252+i*306, 152, 252+i*306+290, 252)
		karte(b, r)
		schreibe(b, normal, grau, r.Min.X+20, r.Min.Y+32, k[0])
		schreibe(b, gross, text, r.Min.X+20, r.Min.Y+72, k[1])
		schreibe(b, fett, gruen, r.Min.X+200, r.Min.Y+72, k[2])
	}

	// Balkendiagramm
	d := image.Rect(252, 272, 802, 712)
	karte(b, d)
	schreibe(b, fett, text, d.Min.X+20, d.Min.Y+34, "Visitors per week")
	werte := []int{120, 180, 150, 230, 210, 290, 260, 330}
	for i, w := range werte {
		x := d.Min.X + 40 + i*62
		flaeche(b, image.Rect(x, d.Max.Y-50-w, x+38, d.Max.Y-50), blau)
		schreibe(b, klein, grau, x+4, d.Max.Y-26, fmt.Sprintf("W%d", i+1))
	}
	flaeche(b, image.Rect(d.Min.X+30, d.Max.Y-50, d.Max.X-30, d.Max.Y-49), linie)

	// Zugang mit Beispiel-Schlüssel
	z := image.Rect(822, 272, 1170, 712)
	karte(b, z)
	schreibe(b, fett, text, z.Min.X+20, z.Min.Y+34, "API access")
	schreibe(b, normal, grau, z.Min.X+20, z.Min.Y+74, "Account")
	schreibe(b, normal, text, z.Min.X+20, z.Min.Y+98, "demo@example.org")
	schreibe(b, normal, grau, z.Min.X+20, z.Min.Y+138, "Secret key")
	f := image.Rect(z.Min.X+20, z.Min.Y+150, z.Max.X-20, z.Min.Y+190)
	flaeche(b, f, grund)
	rahmen(b, f, linie)
	schreibe(b, schrift(goregular.TTF, 14), text, f.Min.X+12, f.Min.Y+26, "ex_live_7Hq2xL9pVb4kR8sT")
	k := image.Rect(z.Min.X+20, z.Min.Y+214, z.Min.X+170, z.Min.Y+254)
	flaeche(b, k, blau)
	schreibe(b, fett, weiss, k.Min.X+22, k.Min.Y+26, "Rotate key")
	schreibe(b, klein, grau, z.Min.X+20, z.Min.Y+300, "Keys are shown once. Store them")
	schreibe(b, klein, grau, z.Min.X+20, z.Min.Y+320, "somewhere safe.")

	o, err := os.OpenFile(os.Args[1], os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := png.Encode(o, b); err != nil {
		o.Close()
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := o.Close(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
