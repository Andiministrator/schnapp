// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"image/color"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/icons"
)

// Stempel (ADR-0052).

// Plakette und Zeichen liegen im Bereich, alle Teile gleich ausgerichtet; ohne Plakette kein Grund-Teil, mit
// Plakette genau einer zuerst; ein unbekannter Name zeichnet „question“.
func TestStempelTeile(t *testing.T) {
	gruen := color.NRGBA{G: 160, A: 255}
	for _, z := range icons.Stempel {
		for _, grund := range []color.NRGBA{{}, gruen} {
			s := Stempel{Name: z.Name, Bereich: R(Pt(100, 50), Pt(148, 98)), Farbe: color.NRGBA{A: 255}, Grund: grund}
			if err := s.pruefe(); err != nil {
				t.Fatal(err)
			}
			teile := StempelTeile(s)
			grundTeile := 0
			for i, tl := range teile {
				if tl.Grund {
					grundTeile++
					if i != 0 {
						t.Errorf("%s: Plakette nicht zuerst", z.Name)
					}
				}
				if flaecheVon(tl.Punkte) <= 0 {
					t.Errorf("%s: Teil %d nicht positiv ausgerichtet", z.Name, i)
				}
				for _, p := range tl.Punkte {
					if !s.Bereich.Enthaelt(p) {
						t.Errorf("%s: Punkt %v außerhalb des Bereichs", z.Name, p)
					}
				}
			}
			if want := map[bool]int{false: 0, true: 1}[grund.A > 0]; grundTeile != want {
				t.Errorf("%s Grund %v: %d Plaketten", z.Name, grund.A, grundTeile)
			}
		}
	}
	a := StempelTeile(Stempel{Name: "gibt-es-nicht", Bereich: R(Pt(0, 0), Pt(24, 24))})
	b := StempelTeile(Stempel{Name: "question", Bereich: R(Pt(0, 0), Pt(24, 24))})
	if len(a) != len(b) || a[0].Punkte[0] != b[0].Punkte[0] {
		t.Error("unbekannter Name zeichnet nicht „question“")
	}
	for _, kaputt := range []Stempel{
		{Name: "check", Bereich: R(Pt(0, 0), Pt(3, 24))},
		{Name: "", Bereich: R(Pt(0, 0), Pt(24, 24))},
		{Name: string(make([]byte, 65)), Bereich: R(Pt(0, 0), Pt(24, 24))},
	} {
		if kaputt.pruefe() == nil {
			t.Errorf("%+v gilt als gültig", kaputt.Bereich)
		}
	}
	// Reichweite: Bereich plus 1 px.
	s := Stempel{Name: "check", Bereich: R(Pt(10, 10), Pt(34, 34))}
	if r := Reichweite(s); r != R(Pt(9, 9), Pt(35, 35)) {
		t.Errorf("Reichweite %v", r)
	}
}

// flaecheVon ist die vorzeichenbehaftete Fläche (y nach unten, wie gleichGerichtet).
func flaecheVon(v []Punkt) float64 {
	a := 0.0
	for i, p := range v {
		q := v[(i+1)%len(v)]
		a += p.X*q.Y - q.X*p.Y
	}
	return a / 2
}

// ADR-0052 Punkt 2: Auf der runden Plakette steht das Zeichen auf 60 % um die Mitte (Plus: Raster 4…20 → 7,2…16,8),
// ohne Plakette füllt es den Bereich (4…20); auf dem Dreieck der Warnung unverkleinert.
func TestStempelZeichenGroesse(t *testing.T) {
	rahmen := func(s Stempel) Rechteck {
		var r Rechteck
		erst := true
		for _, tl := range StempelTeile(s) {
			if tl.Grund {
				continue
			}
			for _, p := range tl.Punkte {
				if erst {
					r, erst = Rechteck{Min: p, Max: p}, false
				}
				r = r.Vereint(Rechteck{Min: p, Max: p})
			}
		}
		return r
	}
	b := R(Pt(0, 0), Pt(240, 240))
	mit := rahmen(Stempel{Name: "plus", Bereich: b, Grund: color.NRGBA{A: 255}})
	ohne := rahmen(Stempel{Name: "plus", Bereich: b})
	if !nahe(mit.Min.X, 72) || !nahe(mit.Max.X, 168) || !nahe(ohne.Min.X, 40) || !nahe(ohne.Max.X, 200) {
		t.Errorf("Plus mit Plakette %v, ohne %v", mit, ohne)
	}
	w := rahmen(Stempel{Name: "warning", Bereich: b, Grund: color.NRGBA{A: 255}})
	if !nahe(w.Min.X, 107) || !nahe(w.Max.Y, 178) { // „!“ unverkleinert: x 10,7 · 10, Punkt bis 17,8 · 10
		t.Errorf("Warnung mit Plakette %v", w)
	}
}

func nahe(a, b float64) bool { return a-b < 1e-9 && b-a < 1e-9 }

// Ohne Plakette trägt die Warnung ihr Dreieck als Rahmen (Raster 1…23 → 10…230 bei 240 px), mit Plakette nicht.
func TestStempelWarnungRahmen(t *testing.T) {
	b := R(Pt(0, 0), Pt(240, 240))
	ohne := StempelTeile(Stempel{Name: "warning", Bereich: b})
	mit := StempelTeile(Stempel{Name: "warning", Bereich: b, Grund: color.NRGBA{A: 255}})
	links := 240.0
	for _, tl := range ohne {
		for _, p := range tl.Punkte {
			links = min(links, p.X)
		}
	}
	if len(ohne) != 5 || len(mit) != 3 || !nahe(links, 10) { // 3 Trapeze + „!“ (2) ohne; Plakette + „!“ mit
		t.Errorf("ohne Plakette %d Teile (links %v), mit %d", len(ohne), links, len(mit))
	}
}

// F-1095: Namen nur aus a–z, 0–9 und „-“, 1 bis 64 Zeichen.
func TestStempelNameGueltig(t *testing.T) {
	for _, n := range []string{"check", "x-2", strings.Repeat("a", 64)} {
		if !StempelNameGueltig(n) {
			t.Errorf("%q abgelehnt", n)
		}
	}
	for _, n := range []string{"", "a\nb", "Check", "a b", "\u202echeck", strings.Repeat("a", 65), "häkchen"} {
		if StempelNameGueltig(n) || (Stempel{Name: n, Bereich: R(Pt(0, 0), Pt(24, 24))}).pruefe() == nil {
			t.Errorf("%q angenommen", n)
		}
	}
}

// F-1091: Die runde Plakette hat höchstens 64 Schritte je Viertel, auch riesig.
func TestStempelPlaketteGedeckelt(t *testing.T) {
	riesig := Stempel{Name: "minus", Bereich: R(Pt(-9e5, -9e5), Pt(9e5, 9e5)), Grund: color.NRGBA{A: 255}}
	if n := len(StempelTeile(riesig)[0].Punkte); n > 256 || n < 64 {
		t.Errorf("Plakette mit %d Punkten", n)
	}
}
