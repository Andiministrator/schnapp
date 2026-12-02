// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"testing"

	"github.com/Andiministrator/schnapp/internal/canvas"
)

// TestFarbzielNamenJeWerkzeug: Die Reiter und Hinweise heißen nach dem Werkzeug (ADR-0021 Nachtrag 29 Punkt 2),
// Werkzeuge ohne Farbe allgemein.
func TestFarbzielNamenJeWerkzeug(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.s.Auswahl = 0
	for w, soll := range map[canvas.Werkzeug][2]string{
		canvas.WerkzeugKasten:      {"Outline", "Fill"},
		canvas.WerkzeugEllipse:     {"Outline", "Fill"},
		canvas.WerkzeugPfeil:       {"Line", ""},
		canvas.WerkzeugFreihand:    {"Line", ""},
		canvas.WerkzeugText:        {"Text", "Background"},
		canvas.WerkzeugSprechblase: {"Text", "Bubble"},
		canvas.WerkzeugNummer:      {"Circle", ""},
		canvas.WerkzeugStempel:     {"Symbol", "Badge"},
		canvas.WerkzeugTextmarker:  {"Color", ""},
		canvas.WerkzeugLupe:        {"Frame", ""},
		canvas.WerkzeugSpotlight:   {"Outline", "Dimming"},
		canvas.WerkzeugSchwaerzen:  {"Color", "Fill"},
	} {
		l.e.s.SetzeWerkzeug(w)
		if got := l.e.farbzielName(canvas.FeldVordergrund); got != soll[0] {
			t.Errorf("Werkzeug %v vorn: %q, Soll %q", w, got, soll[0])
		}
		if soll[1] != "" {
			if got := l.e.farbzielName(canvas.FeldFuellung); got != soll[1] {
				t.Errorf("Werkzeug %v Füllung: %q, Soll %q", w, got, soll[1])
			}
		}
		if got := l.e.farbzielName(canvas.FeldSchatten); got != "Shadow" {
			t.Errorf("Werkzeug %v Schatten: %q", w, got)
		}
	}
	// Ein gewählter Text bestimmt die Namen, auch wenn das Werkzeug Auswählen ist.
	l.e.s.SetzeWerkzeug(canvas.WerkzeugAuswahl)
	l.e.s.Auswahl = l.text().ID
	if got := l.e.farbzielName(canvas.FeldFuellung); got != "Background" {
		t.Errorf("gewählter Text: Füllung heißt %q", got)
	}
}

// Die Reiter sind so breit, wie ihr Name nach dem Werkzeug braucht (FR13): bei der Sprechblase „Text“ und „Bubble“.
func TestFarbReiterBreitNachName(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(800, 800))
	l.e.s.Auswahl = 0
	l.e.s.SetzeWerkzeug(canvas.WerkzeugSprechblase)
	l.setle()
	k := &l.e.seite
	g := l.gtx()
	bv := g.Dp(farbReiterRandDp) + l.e.feldTextBreite(g, l.e.farbzielName(canvas.FeldVordergrund), 12)
	bf := g.Dp(farbReiterRandDp) + l.e.feldTextBreite(g, l.e.farbzielName(canvas.FeldFuellung), 12)
	dv, df := k.paarRahmen[paarVorn].Dx(), k.paarRahmen[paarFuellung].Dx()
	if dv < bv || df < bf {
		t.Fatalf("Reiter zu schmal: vorn %d (Bedarf %d), Füllung %d (Bedarf %d)", dv, bv, df, bf)
	}
	if d := (df - dv) - (bf - bv); d < -1 || d > 1 {
		t.Errorf("Breiten folgen nicht den Namen: vorn %d/%d, Füllung %d/%d", dv, bv, df, bf)
	}
}
