// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"math"
	"strings"
	"testing"

	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0023 Nachtrag 23 (Karte #422): Nach dem Ziehen mit dem Werkzeug Zuschneiden ist der Rahmen offen, die Fußzeile
// sagt, wie er übernommen wird; Enter auf der Leinwand übernimmt ihn, Esc verwirft ihn.
func TestZuschnittOffenOberflaeche(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.s.SetzeWerkzeug(canvas.WerkzeugZuschneiden)
	l.bild()
	fenster := func(x, y float64) image.Point {
		f := l.e.leinwandFlaeche(l.gtx())
		p := l.e.s.Abb.ZuFenster(document.Pt(x, y))
		return image.Pt(int(math.Round(p.X))+f.Min.X, int(math.Round(p.Y))+f.Min.Y)
	}
	zug := func() {
		a, b := fenster(10, 8), fenster(30, 22)
		l.maus(pointer.Move, a, 0)
		l.setle()
		l.maus(pointer.Press, a, pointer.ButtonPrimary)
		l.setle()
		l.maus(pointer.Move, b, pointer.ButtonPrimary)
		l.setle()
		l.maus(pointer.Release, b, 0)
		l.setle()
	}
	zug()
	if !l.e.s.RahmenOffen() || l.e.s.D.Zuschnitt() != image.Rect(0, 0, 40, 30) {
		t.Fatalf("offen %v, Zuschnitt %v", l.e.s.RahmenOffen(), l.e.s.D.Zuschnitt())
	}
	if h := l.e.hinweis(); !strings.Contains(h, "Enter or double-click: crop") {
		t.Errorf("Hinweis %q", h)
	}
	l.taste(key.NameEscape, 0)
	if l.e.s.RahmenOffen() || l.e.s.Werkzeug != canvas.WerkzeugZuschneiden || l.e.s.D.Zuschnitt() != image.Rect(0, 0, 40, 30) {
		t.Fatalf("Esc: offen %v, Werkzeug %v, Zuschnitt %v", l.e.s.RahmenOffen(), l.e.s.Werkzeug, l.e.s.D.Zuschnitt())
	}
	if h := l.e.hinweis(); strings.Contains(h, "Enter or double-click") {
		t.Errorf("Hinweis nach Esc %q", h)
	}
	zug()
	l.taste(key.NameReturn, 0)
	if l.e.s.RahmenOffen() || l.e.s.D.Zuschnitt() != image.Rect(10, 8, 30, 22) {
		t.Fatalf("Enter: offen %v, Zuschnitt %v", l.e.s.RahmenOffen(), l.e.s.D.Zuschnitt())
	}
	// Stauchen: eigener Hinweis.
	l.e.s.SetzeWerkzeug(canvas.WerkzeugStauchen)
	l.bild()
	a, b := fenster(5, 2), fenster(6, 8)
	l.maus(pointer.Move, a, 0)
	l.setle()
	l.maus(pointer.Press, a, pointer.ButtonPrimary)
	l.setle()
	l.maus(pointer.Move, b, pointer.ButtonPrimary)
	l.setle()
	l.maus(pointer.Release, b, 0)
	l.setle()
	if h := l.e.hinweis(); !l.e.s.RahmenOffen() || !strings.Contains(h, "Enter or double-click: cut out") {
		t.Errorf("Stauchen: offen %v, Hinweis %q", l.e.s.RahmenOffen(), h)
	}
}

// Kritik #422 K-1: Ein Menüeintrag per Maus übernimmt den offenen Rahmen nicht vorab — Wiederholen wirkt wie per Taste.
func TestZuschnittOffenMenueMaus(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	n := len(l.e.s.D.Objekte())
	if _, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(2, 2), document.Pt(9, 9)),
		Strich: document.Strich{Farbe: canvas.Schwaerzfarbe, Breite: 1}}); err != nil {
		t.Fatal(err)
	}
	if !l.e.s.Rueckgaengig() {
		t.Fatal("Rückgängig")
	}
	l.e.s.SetzeWerkzeug(canvas.WerkzeugZuschneiden)
	l.bild()
	f := l.e.leinwandFlaeche(l.gtx())
	fenster := func(x, y float64) image.Point {
		p := l.e.s.Abb.ZuFenster(document.Pt(x, y))
		return image.Pt(int(math.Round(p.X))+f.Min.X, int(math.Round(p.Y))+f.Min.Y)
	}
	a, b := fenster(10, 8), fenster(30, 22)
	l.maus(pointer.Move, a, 0)
	l.setle()
	l.maus(pointer.Press, a, pointer.ButtonPrimary)
	l.setle()
	l.maus(pointer.Move, b, pointer.ButtonPrimary)
	l.setle()
	l.maus(pointer.Release, b, 0)
	l.setle()
	if !l.e.s.RahmenOffen() {
		t.Fatal("kein offener Rahmen")
	}
	l.e.fuehreAus(l.gtx(), aktWiederholen, true)
	if l.e.s.D.Zuschnitt() != image.Rect(0, 0, 40, 30) || len(l.e.s.D.Objekte()) != n+1 {
		t.Errorf("Menü per Maus: Zuschnitt %v, Objekte %d", l.e.s.D.Zuschnitt(), len(l.e.s.D.Objekte()))
	}
}
