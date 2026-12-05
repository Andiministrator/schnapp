// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0062 Nachtrag 13 (F-1479, Verify S14 V-7): Mit einem Zeichenwerkzeug bleibt das eben gesetzte Objekt gewählt,
// trägt aber keinen Drehgriff. Ein Klick (Nummer, Stempel) bzw. Zug (Kasten, Ellipse) an der Stelle, an der er im
// Werkzeug Auswählen stünde, setzt ein neues Objekt; das vorige bleibt unverändert. Im Werkzeug Auswählen ist der
// Drehgriff da.
func TestDrehgriffNichtImZeichenwerkzeug(t *testing.T) {
	for _, w := range []Werkzeug{WerkzeugNummer, WerkzeugStempel, WerkzeugKasten, WerkzeugEllipse} {
		s, _ := drehSitzung(t, nil)
		if !s.SetzeWerkzeug(w) {
			t.Fatalf("Werkzeug %v", w)
		}
		zieht := w == WerkzeugKasten || w == WerkzeugEllipse
		s.Druecken(f(150, 220), TastePrimaer)
		if zieht {
			s.Ziehen(f(230, 270))
			s.Loslassen(f(230, 270))
		} else {
			s.Loslassen(f(150, 220))
		}
		alt := s.Auswahl
		if alt == 0 {
			t.Fatalf("Werkzeug %v: nichts gewählt nach dem Setzen", w)
		}
		if _, _, ok := s.Drehgriff(); ok {
			t.Errorf("Werkzeug %v: Drehgriff am eben gesetzten Objekt", w)
		}
		vorher := objektVon(t, s, alt)
		r := vorher.Grenzen()
		g := f((r.Min.X+r.Max.X)/2, r.Min.Y-DrehgriffDp) // Lage des Drehgriffs im Werkzeug Auswählen
		n := len(s.D.Objekte())
		s.Druecken(g, TastePrimaer)
		if zieht {
			s.Ziehen(g.Plus(document.Pt(40, 30)))
			s.Loslassen(g.Plus(document.Pt(40, 30)))
		} else {
			s.Loslassen(g)
		}
		if len(s.D.Objekte()) != n+1 {
			t.Errorf("Werkzeug %v: an der Stelle des Drehgriffs kein neues Objekt (%d → %d)", w, n, len(s.D.Objekte()))
		}
		if !document.Gleich(objektVon(t, s, alt), vorher) {
			t.Errorf("Werkzeug %v: das vorige Objekt wurde verändert", w)
		}
		s.SetzeWerkzeug(WerkzeugAuswahl)
		s.WaehleEbene(alt)
		if _, _, ok := s.Drehgriff(); !ok {
			t.Errorf("Werkzeug Auswählen: kein Drehgriff am Objekt aus Werkzeug %v", w)
		}
	}
}
