// SPDX-License-Identifier: GPL-3.0-or-later

// Command bildvergleich vergleicht zwei Bilder (PNG) Pixel für Pixel: Größe, Zahl der abweichenden Pixel und Zeilen,
// erste abweichende Zeile. Für Sichtproben im virtuellen KWin, etwa die Scroll-Aufnahme gegen die bekannte Seite
// (scripts/drehbuecher/scroll-504.sh). Exit 0 gleich, 1 verschieden, 2 Fehler.
//
//	go run ./scripts/bildvergleich ERGEBNIS.png ERWARTET.png
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
)

func lies(pfad string) (image.Image, error) {
	f, err := os.Open(pfad)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Aufruf: bildvergleich ERGEBNIS.png ERWARTET.png")
		os.Exit(2)
	}
	a, err := lies(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	b, err := lies(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	ga, gb := a.Bounds().Size(), b.Bounds().Size()
	fmt.Printf("Größe %dx%d, erwartet %dx%d\n", ga.X, ga.Y, gb.X, gb.Y)
	w, h := min(ga.X, gb.X), min(ga.Y, gb.Y)
	pixel, zeilen, erste := 0, 0, -1
	for y := range h {
		anders := false
		for x := range w {
			p := color.NRGBAModel.Convert(a.At(a.Bounds().Min.X+x, a.Bounds().Min.Y+y)).(color.NRGBA)
			q := color.NRGBAModel.Convert(b.At(b.Bounds().Min.X+x, b.Bounds().Min.Y+y)).(color.NRGBA)
			if p != q {
				pixel++
				anders = true
			}
		}
		if anders {
			zeilen++
			if erste < 0 {
				erste = y
			}
		}
	}
	fmt.Printf("abweichend im gemeinsamen Teil: %d Pixel in %d Zeilen, erste Zeile %d\n", pixel, zeilen, erste)
	if ga != gb || pixel > 0 {
		fmt.Println("VERSCHIEDEN")
		os.Exit(1)
	}
	fmt.Println("GLEICH")
}
