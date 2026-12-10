// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Tests zu F-1649: Überlebende der Mutationsprobe an der Werkzeugleiste (UB43).

import (
	"image"
	"testing"
)

// F-516 (Mutant UB43): Unter der Mindestgröße 480 × 320 dp (kachelnde Compositoren wie sway oder Hyprland übergehen
// app.MinSize, ADR-0080) schrumpfen die Knöpfe unter 18 dp, bis 12 dp, und Knöpfe und Farbe bleiben über dem
// Umschalter. Gemessen 10.12.2026: 260 dp → 14, 280 dp → 16, 300 dp → 17 (bei 320 dp sind es 19).
func TestWerkzeugleisteSchrumpftUnter18(t *testing.T) {
	for _, h := range []int{260, 280, 300} {
		l := wlLauf(t, image.Pt(480, h))
		l.e.seiteZu = true
		l.setle()
		u := l.e.wl.umschalterRahmen
		for g, r := range l.e.wl.knopfRahmen {
			if r.Empty() || r.Max.Y > u.Min.Y || r.Dx() >= 18 {
				t.Errorf("Höhe %d: Knopf %d bei %v (Soll unter 18 px, über dem Umschalter %v)", h, g, r, u)
			}
		}
		if f := l.e.farbKnopfRahmen; f.Empty() || f.Max.Y > u.Min.Y {
			t.Errorf("Höhe %d: Farbe %v, Umschalter %v", h, f, u)
		}
	}
}
