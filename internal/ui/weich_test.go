// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/icons"
)

// ADR-0058 Punkte 1, 4 und 5: U wählt Weichzeichnen mit eigenem Symbol und Hinweis in der Fußzeile; ein zu schmaler
// Rahmen wird geschwärzt, und die Meldung spricht vom Weichzeichnen, nicht vom Verpixeln.
func TestWeichzeichnenTasteSymbolHinweis(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.taste("U", 0)
	if l.e.s.Werkzeug != canvas.WerkzeugWeichzeichnen {
		t.Fatalf("U wählt %v", l.e.s.Werkzeug)
	}
	if s := werkzeugSymbol(canvas.WerkzeugWeichzeichnen); s.Name != icons.Weichzeichnen.Name || s.Name == icons.Verpixeln.Name {
		t.Errorf("Symbol %q", s.Name)
	}
	if h := l.e.hinweis(); !strings.Contains(h, "blur") || !strings.Contains(h, "Redact") {
		t.Errorf("Fußzeile %q", h)
	}
	l.e.s.Auswahl = 0
	l.zug(image.Pt(10, 5), image.Pt(17, 25)) // 7 Pixel bei Zoom 1: über MinObjekt, unter MinBlock
	if c := l.e.s.D.Original().NRGBAAt(13, 15); c != canvas.Schwaerzfarbe {
		t.Fatalf("schmaler Rahmen nicht geschwärzt: %v (Zoom %v)", c, l.e.s.Abb.Zoom)
	}
	if m := l.e.meldung.Text; !strings.Contains(m, "Too narrow to blur") {
		t.Errorf("Meldung %q", m)
	}
}
