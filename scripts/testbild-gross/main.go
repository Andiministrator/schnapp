// SPDX-License-Identifier: GPL-3.0-or-later

// Command testbild-gross schreibt ein synthetisches Testbild 2600 × 1800 (drei Farbflächen) als PNG: Mit den Bildeffekten
// liegt seine Effektfläche über der Schwelle effektSofort (4 Mi Pixel), die Vorschau rechnet dann im Hintergrund
// (ADR-0060 Nachträge 3 und 7, F-1274). Ein großes PNG gehört nicht ins Repo; das Drehbuch
// scripts/drehbuecher/bildeffekte-gross-421.txt nennt den Aufruf:
//
//	go run ./scripts/testbild-gross tmp/probe/effekt-gross.png
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Aufruf: testbild-gross ZIEL.png")
		os.Exit(2)
	}
	const breite, hoehe = 2600, 1800
	b := image.NewNRGBA(image.Rect(0, 0, breite, hoehe))
	flaechen := []color.NRGBA{{R: 200, G: 60, B: 60, A: 255}, {R: 60, G: 160, B: 80, A: 255}, {R: 60, G: 90, B: 200, A: 255}}
	for y := range hoehe {
		for x := range breite {
			b.SetNRGBA(x, y, flaechen[min(x*3/breite, 2)])
		}
	}
	f, err := os.OpenFile(os.Args[1], os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := png.Encode(f, b); err != nil {
		f.Close()
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := f.Close(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
