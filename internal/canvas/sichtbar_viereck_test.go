// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

// F-1397: Am gedrehten Objekt muss das Viereck selbst um MinSichtbar sichtbar bleiben, nicht nur seine Hülle — eine
// Raute, deren Hülle die Bildecke um 16 px überdeckt, von der aber nur ein Splitter mit 4 px Schenkeln im Bild liegt,
// gilt als nicht sichtbar.

import (
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

func raute(t *testing.T, mitte document.Punkt) document.Objekt {
	t.Helper()
	const h = 20.0 // halbe Seite; gedreht um 45° ist die halbe Diagonale 20·√2 ≈ 28,3
	k := document.Kasten{Bereich: document.R(mitte.Minus(document.Pt(h, h)), mitte.Plus(document.Pt(h, h)))}
	g, ok := document.MitDrehung(k, 45)
	if !ok {
		t.Fatal("MitDrehung")
	}
	return g
}

func TestViereckSichtbarMitMindestmass(t *testing.T) {
	s, _, _ := sitzung(t) // 200×100, Zoom 1
	// Halbe Diagonale ≈ 28,3: Mitte (-12, -12) lässt x+y ≤ 4,3 im Bild (Splitter), Mitte (-8, -8) x+y ≤ 12,3.
	if x, y := s.sichtbarIn(raute(t, document.Pt(-12, -12))); x || y {
		t.Errorf("Splitter gilt als sichtbar (%v, %v)", x, y)
	}
	if x, y := s.sichtbarIn(raute(t, document.Pt(-8, -8))); !x || !y {
		t.Errorf("12 px Schenkel gelten als unsichtbar (%v, %v)", x, y)
	}
	// Die Hülle allein sähe beide sichtbar.
	g := raute(t, document.Pt(-12, -12))
	if x, y := s.gestaltSichtbar(gestalt(g)); !x || !y {
		t.Fatalf("Hülle schon unsichtbar, der Test prüft nichts (%v, %v)", x, y)
	}
	if !s.D.ObjektSichtbar(g) {
		t.Fatal("ObjektSichtbar (positive Fläche) sieht den Splitter nicht, der Test prüft nichts")
	}
}

// Verschieben einer Raute an die Bildecke hält vor dem Splitter an.
func TestVerschiebenHaeltRauteVorDemSplitter(t *testing.T) {
	s, _, _ := sitzung(t)
	g := raute(t, document.Pt(30, 30))
	d := s.begrenzeVerschieben(g, document.Pt(-42, -42)) // Ziel: Mitte (-12, -12)
	ziel := Verschiebe(g, d)
	if x, y := s.sichtbarIn(ziel); !x || !y {
		t.Errorf("nach begrenzeVerschieben unsichtbar: d = %v", d)
	}
	if d.X <= -42+1e-6 {
		t.Errorf("bis zum Splitter verschoben: d = %v", d)
	}
}

// Ein gedrehtes Objekt, kleiner als MinSichtbar, ganz im Bild gilt als sichtbar (das Maß ist min(MinSichtbar, eigene
// Ausdehnung)); an der Bildecke halb draußen nicht.
func TestKleinesViereckSichtbar(t *testing.T) {
	s, _, _ := sitzung(t)
	k := document.Kasten{Bereich: document.R(document.Pt(48, 48), document.Pt(52, 52))} // gedreht ≈ 5,7 px
	g, _ := document.MitDrehung(k, 45)
	if x, y := s.sichtbarIn(g); !x || !y {
		t.Errorf("kleine Raute ganz im Bild unsichtbar (%v, %v)", x, y)
	}
	k = document.Kasten{Bereich: document.R(document.Pt(-2, -2), document.Pt(2, 2))}
	g, _ = document.MitDrehung(k, 45)
	if x, y := s.sichtbarIn(g); x && y {
		t.Error("kleine Raute halb an der Ecke gilt als sichtbar")
	}
}

// Ein breiter, aber flacher Splitter (9,3 × 5,7 px an der Bildecke, Hülle 9,3 × 20,3) genügt nicht: das Maß gilt auf
// beiden Achsen des beschnittenen Vierecks.
func TestFlacherSplitterUnsichtbar(t *testing.T) {
	s, _, _ := sitzung(t)
	k := document.Kasten{Bereich: document.R(document.Pt(-38, -27), document.Pt(2, 13))} // 40×40 um (-18, -7)
	g, _ := document.MitDrehung(k, 60)
	if x, y := s.gestaltSichtbar(gestalt(g)); !x || !y {
		t.Fatalf("Hülle schon unsichtbar (%v, %v)", x, y)
	}
	if x, y := s.sichtbarIn(g); x || y {
		t.Errorf("flacher Splitter gilt als sichtbar (%v, %v)", x, y)
	}
}
