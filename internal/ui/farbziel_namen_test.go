// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"testing"

	"github.com/Andiministrator/schnapp/internal/canvas"
)

// TestFarbzielNamenJeWerkzeug: Die Zeilen und Hinweise heißen nach der Regel „Rand = Umrandung, Füllung = Fläche
// innen“ (ADR-0031 Nachtrag 17 Punkt 2, vorher ADR-0021 Nachtrag 29 Punkt 2), Werkzeuge ohne Farbe allgemein.
func TestFarbzielNamenJeWerkzeug(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.s.Auswahl = 0
	for w, soll := range map[canvas.Werkzeug][2]string{
		canvas.WerkzeugKasten:      {"Outline", "Fill"},
		canvas.WerkzeugEllipse:     {"Outline", "Fill"},
		canvas.WerkzeugPfeil:       {"Fill", ""},
		canvas.WerkzeugFreihand:    {"Fill", ""},
		canvas.WerkzeugText:        {"Text", "Fill"},
		canvas.WerkzeugSprechblase: {"Text", "Fill"},
		canvas.WerkzeugNummer:      {"Fill", ""},
		canvas.WerkzeugStempel:     {"Symbol", "Fill"},
		canvas.WerkzeugTextmarker:  {"Fill", ""},
		canvas.WerkzeugLupe:        {"Outline", ""},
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
	if got := l.e.farbzielName(canvas.FeldVordergrund); got != "Text" {
		t.Errorf("gewählter Text: Vordergrund heißt %q", got)
	}
}

// Die Namen der Zeilen passen neben Kästchen und Farbfeld (vorher: Reiter so breit wie ihr Name, FR13): bei der
// Sprechblase „Text“ und „Fill“ ohne Kürzung.
func TestFarbzeileNamePasst(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(800, 800))
	l.e.s.Auswahl = 0
	l.e.s.SetzeWerkzeug(canvas.WerkzeugSprechblase)
	l.setle()
	k := &l.e.seite
	g := l.gtx()
	for i, z := range k.fk.zeilen {
		frei := k.fk.zeilRahmen[i].Dx() - g.Dp(4) - g.Dp(30) - g.Dp(8)
		if b := l.e.feldTextBreite(g, farbzielText(z.Name), 12); b > frei {
			t.Errorf("Zeile %v: Name %d px, Platz %d px", z.Name, b, frei)
		}
	}
}
