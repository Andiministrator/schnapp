// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// F-1742 (ADR-0023 Nachtrag 25): Ein Pfeil über einer Naht steht im SVG-Export in Ansichtskoordinaten außerhalb der
// Kacheln, zwischen den Objekten davor und danach in derselben Reihenfolge wie im Renderer. Ein Pfeil abseits jeder
// Naht bleibt in den Kacheln.
func TestExportPfeilUeberNahtInDerAnsicht(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 400, 200)))
	if err != nil {
		t.Fatal(err)
	}
	rot, blau := color.NRGBA{R: 200, A: 255}, color.NRGBA{B: 200, A: 255}
	for _, o := range []document.Objekt{
		document.Kasten{Bereich: document.R(document.Pt(10, 10), document.Pt(60, 60)), Fuellung: blau},
		document.GeraderPfeil(document.Pt(20, 40), document.Pt(380, 160), document.Strich{Farbe: rot, Breite: 4}),
		document.GeraderPfeil(document.Pt(20, 180), document.Pt(100, 180), document.Strich{Farbe: rot, Breite: 4}),
		document.Kasten{Bereich: document.R(document.Pt(300, 10), document.Pt(350, 60)), Fuellung: blau},
	} {
		if _, err := d.Hinzufuegen(o); err != nil {
			t.Fatal(err)
		}
	}
	if err := d.SetzeStreifen([]document.Streifen{{Von: 150, Bis: 190}}); err != nil {
		t.Fatal(err)
	}
	svg := exportSVG(t, d)
	defs := svg[:strings.Index(svg, "</defs>")]
	// Der Pfeil über der Naht steht nach den defs als eigener Pfad, in Ansichtskoordinaten (Ende x = 340 statt 380).
	ueber := strings.Index(svg, `<path d="M20,40 Q`)
	if ueber < len(defs) || strings.Contains(defs, `M20,40 Q`) {
		t.Fatalf("Pfeil über der Naht nicht außerhalb der Kacheln:\n%s", kuerze(svg))
	}
	// Der Schaft endet vor der Spitze bei (340,160) in der Ansicht, also bei x zwischen 300 und 340 (im Original wären es
	// über 340).
	d0 := svg[ueber+len(`<path d="`):]
	d0 = d0[:strings.IndexByte(d0, '"')]
	felder := strings.Fields(d0)
	var x, y float64
	if _, err := fmt.Sscanf(felder[len(felder)-1], "%g,%g", &x, &y); err != nil || x < 300 || x > 340 || y < 140 {
		t.Errorf("Schaft endet bei (%v,%v), Soll vor (340,160) in der Ansicht: %q", x, y, d0)
	}
	// Reihenfolge: erste Kachelfolge (Kasten links), dann der Pfeil, dann die zweite Folge (kurzer Pfeil, Kasten rechts).
	erste, zweite := strings.Index(svg, `<use href="#objekte"/>`), strings.Index(svg, `<use href="#objekte-2"/>`)
	if erste < 0 || zweite < 0 || !(erste < ueber && ueber < zweite) {
		t.Errorf("Reihenfolge erste Folge %d, Pfeil %d, zweite Folge %d", erste, ueber, zweite)
	}
	// Der kurze Pfeil links der Naht bleibt in den Kacheln (Original-Koordinaten), in der zweiten Folge.
	if i := strings.Index(defs, `id="objekte-2"`); i < 0 || !strings.Contains(defs[i:], `M20,180 Q`) {
		t.Errorf("kurzer Pfeil nicht in der zweiten Kachelfolge")
	}
	if n := strings.Count(svg, "<image"); n != 2 {
		t.Errorf("%d Bildteile, Soll 2 (eins je Kachel, nur unter der ersten Folge)", n)
	}
}

// Ohne Pfeil über einer Naht bleibt der Export, wie er war: eine Folge, keine zweite Objektgruppe.
func TestExportOhnePfeilUeberNahtEineFolge(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 400, 200)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Hinzufuegen(document.GeraderPfeil(document.Pt(20, 40), document.Pt(120, 160),
		document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 4})); err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeStreifen([]document.Streifen{{Von: 150, Bis: 190}}); err != nil {
		t.Fatal(err)
	}
	svg := exportSVG(t, d)
	if defs := svg[:strings.Index(svg, "</defs>")]; strings.Contains(svg, "objekte-2") || !strings.Contains(defs, `M20,40 Q`) {
		t.Errorf("Export ohne Pfeil über der Naht verändert:\n%s", kuerze(svg))
	}
}

// kuerze lässt eingebettete Bilder weg, damit eine Fehlermeldung lesbar bleibt.
func kuerze(svg string) string {
	var b strings.Builder
	for {
		i := strings.Index(svg, "base64,")
		if i < 0 {
			b.WriteString(svg)
			return b.String()
		}
		b.WriteString(svg[:i+7] + "…")
		j := strings.IndexByte(svg[i:], '"')
		if j < 0 {
			return b.String()
		}
		svg = svg[i+j:]
	}
}
