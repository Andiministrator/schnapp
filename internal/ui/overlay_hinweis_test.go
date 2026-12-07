// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/png"
	"os"
	"strings"
	"testing"

	"gioui.org/layout"
	"gioui.org/op/paint"

	"github.com/Andiministrator/schnapp/internal/selection"
)

// F-1617, ADR-0073 Nachtrag 4: Nur der Scroll-Modus zeigt unter der Bedienhilfe den Hinweis, die Maus nicht zu
// bewegen; Bereich und Monitor bleiben bei einer Zeile.
func TestHinweisZeilen(t *testing.T) {
	for m, soll := range map[selection.Modus]int{
		selection.ModusBereich:      1,
		selection.ModusMonitor:      1,
		selection.ModusScroll:       2,
		selection.ModusScrollSelbst: 2,
		// Mit --delay: Zeiger während des Countdowns auf die Seite (ADR-0073 Nachtrag 8, Kritik A-3).
		selection.ModusScrollVerzoegert: 2,
	} {
		z := hinweisZeilen(m)
		if len(z) != soll {
			t.Fatalf("Modus %v: %d Zeilen, soll %d: %q", m, len(z), soll, z)
		}
		maus := strings.Contains(strings.Join(z, "\n"), "do not move the mouse")
		if maus != (m == selection.ModusScroll || m == selection.ModusScrollVerzoegert) {
			t.Errorf("Modus %v: Maus-Hinweis %v", m, maus)
		}
	}
	for _, m := range []selection.Modus{selection.ModusScroll, selection.ModusScrollSelbst, selection.ModusScrollVerzoegert} {
		if b, s := hinweisZeilen(selection.ModusBereich), hinweisZeilen(m); b[0] != s[0] {
			t.Errorf("Modus %v ändert die Bedienhilfe: %q gegen %q", m, s[0], b[0])
		}
	}
	if s := hinweisZeilen(selection.ModusScrollSelbst)[1]; !strings.Contains(s, "scroll the page yourself") {
		t.Errorf("Selbst rollen: %q", s)
	}
	if s := hinweisZeilen(selection.ModusScrollVerzoegert)[1]; !strings.Contains(s, "During the countdown, put the pointer over the page") {
		t.Errorf("Countdown: %q", s)
	}
}

// Die Schilder des Scroll-Modus stehen untereinander, ohne sich zu überdecken: Zwischen den Zeilen mit der Farbe der
// Leiste liegt eine Lücke im Grund, und beide passen in die Breite. Mit SCHNAPP_HINWEIS_PNG=DATEI bleibt das Bild
// zur Sichtprobe liegen.
func TestHinweisSchilderUntereinander(t *testing.T) {
	groesse := image.Pt(900, 120)
	f := &overlayFenster{thema: editorThema(), groesse: groesse, modus: selection.ModusScroll}
	bild := headlessBild(t, groesse, func(gtx layout.Context) {
		paint.Fill(gtx.Ops, farbeGrund)
		f.zeichneHinweis(gtx)
	})
	if p := os.Getenv("SCHNAPP_HINWEIS_PNG"); p != "" {
		d, err := os.Create(p)
		if err != nil {
			t.Fatal(err)
		}
		defer d.Close()
		if err := png.Encode(d, bild); err != nil {
			t.Fatal(err)
		}
	}
	mitte := groesse.X / 2
	var baender []int // Anfangszeilen der Bänder mit Leistenfarbe in der Mittelspalte
	vorher := false
	for y := 0; y < groesse.Y; y++ {
		p := bild.RGBAAt(mitte, y)
		grund := p.R == farbeGrund.R && p.G == farbeGrund.G && p.B == farbeGrund.B
		if !grund && !vorher {
			baender = append(baender, y)
		}
		vorher = !grund
	}
	if len(baender) != 2 {
		t.Fatalf("Bänder in der Mittelspalte ab Zeilen %v, soll zwei", baender)
	}
	for _, x := range []int{0, groesse.X - 1} {
		for y := 0; y < groesse.Y; y++ {
			if p := bild.RGBAAt(x, y); p.R != farbeGrund.R || p.G != farbeGrund.G || p.B != farbeGrund.B {
				t.Fatalf("Schild reicht bis an den Rand (%d,%d)", x, y)
			}
		}
	}
}
