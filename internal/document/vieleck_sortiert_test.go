// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"cmp"
	"image"
	"math"
	"math/rand/v2"
	"slices"
	"sort"
	"testing"
)

// vieleckZeilenVonVorn ist vieleckZeilen vor F-1449: je Zeile alle Kreuzungen von vorn sortiert. Die Vorgabe, gegen
// die die sortiert geführte Liste dieselben Läufe liefern muss ([S]-Pfad: Schwärzen in Form, ADR-0063 Nachtrag 4).
func vieleckZeilenVonVorn(pts []Punkt, r image.Rectangle, f func(y, x0, x1 int)) {
	if len(pts) < 3 || r.Empty() {
		return
	}
	type kante struct {
		y0, y1, x0, dx float64
		w              int
	}
	var ks []kante
	for i := range pts {
		a, b := pts[i], pts[(i+1)%len(pts)]
		if a.Y == b.Y {
			continue
		}
		w := 1
		if a.Y > b.Y {
			a, b, w = b, a, -1
		}
		ks = append(ks, kante{y0: a.Y, y1: b.Y, x0: a.X, dx: (b.X - a.X) / (b.Y - a.Y), w: w})
	}
	sort.Slice(ks, func(i, j int) bool { return ks[i].y0 < ks[j].y0 })
	type kreuzung struct {
		x float64
		w int
	}
	var aktiv []int
	var kr []kreuzung
	naechste := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		yc := float64(y) + 0.5
		for naechste < len(ks) && ks[naechste].y0 <= yc {
			aktiv = append(aktiv, naechste)
			naechste++
		}
		kr = kr[:0]
		n := 0
		for _, i := range aktiv {
			k := ks[i]
			if k.y1 <= yc {
				continue
			}
			aktiv[n] = i
			n++
			kr = append(kr, kreuzung{x: k.x0 + (yc-k.y0)*k.dx, w: k.w})
		}
		aktiv = aktiv[:n]
		if len(kr) < 2 {
			continue
		}
		slices.SortFunc(kr, func(a, b kreuzung) int { return cmp.Compare(a.x, b.x) })
		w := 0
		for i := 0; i+1 < len(kr); i++ {
			w += kr[i].w
			if w == 0 {
				continue
			}
			x0, x1 := int(math.Ceil(kr[i].x-0.5)), int(math.Ceil(kr[i+1].x-0.5))
			x0, x1 = max(x0, r.Min.X), min(x1, r.Max.X)
			if x0 < x1 {
				f(y, x0, x1)
			}
		}
	}
}

type lauf struct{ y, x0, x1 int }

func laeufe(fahrt func(pts []Punkt, r image.Rectangle, f func(y, x0, x1 int)), pts []Punkt, r image.Rectangle) []lauf {
	var ls []lauf
	fahrt(pts, r, func(y, x0, x1 int) { ls = append(ls, lauf{y, x0, x1}) })
	return ls
}

// TestVieleckZeilenSortiertWieVonVorn hält die sortiert geführte aktive Liste (F-1449) gleich zur Fahrt mit
// Sortieren je Zeile: Zufallsvielecke mit sich kreuzenden Kanten, Ecken auf ganzen und halben Zahlen (gleiche x-Lagen
// und Ecken genau auf Zeilenmitten), Hundertstel wie nach FormAufHundertstel, Zickzacks mit ungeordneten Kreuzungen,
// Ausschnitte, die oben, unten und seitlich in das Vieleck schneiden.
func TestVieleckZeilenSortiertWieVonVorn(t *testing.T) {
	r := rand.New(rand.NewPCG(1449, 2))
	ausschnitte := []image.Rectangle{image.Rect(0, 0, 64, 64), image.Rect(10, 17, 50, 40), image.Rect(-5, -5, 70, 70)}
	for fall := range 3000 {
		n := 3 + r.IntN(40)
		pts := make([]Punkt, n)
		for i := range pts {
			switch fall % 3 {
			case 0: // ganze Zahlen: viele gleiche x und Ecken auf Pixelgrenzen
				pts[i] = Pt(float64(r.IntN(65)), float64(r.IntN(65)))
			case 1: // halbe Zahlen: Ecken genau auf Zeilenmitten
				pts[i] = Pt(float64(r.IntN(130))/2, float64(r.IntN(130))/2)
			default: // Hundertstel
				pts[i] = Pt(float64(r.IntN(6500))/100, float64(r.IntN(6500))/100)
			}
		}
		for _, a := range ausschnitte {
			alt, neu := laeufe(vieleckZeilenVonVorn, pts, a), laeufe(VieleckZeilen, pts, a)
			if !slices.Equal(alt, neu) {
				t.Fatalf("Fall %d, Ausschnitt %v: %d Läufe von vorn, %d sortiert geführt\nEcken %v", fall, a, len(alt), len(neu), pts)
			}
		}
	}
	// Kollinear (Kritik #440 K-1): ein Zickzack auf einer schrägen Geraden, Ecken auf Hundertsteln, dazu eine Ecke
	// abseits, damit die Form Fläche hat; die Kreuzungen sind nur im Rundungsrauschen verschieden und liegen teils genau
	// an Pixelgrenzen.
	for _, g := range []struct{ s, off float64 }{{0.01, 5}, {1, 0}, {0.5, 0}, {0.3, 0.15}, {0.7, 0.35}, {1, 0.5}} {
		pts := make([]Punkt, 0, 301)
		for i := range 300 {
			y := float64((i % 2) * 199)
			pts = append(pts, aufHundertstel(Pt(y*g.s+g.off, y)))
		}
		pts = append(pts, Pt(250, 100))
		for _, a := range []image.Rectangle{image.Rect(0, 0, 300, 200), image.Rect(-3, 5, 120, 150)} {
			if alt, neu := laeufe(vieleckZeilenVonVorn, pts, a), laeufe(VieleckZeilen, pts, a); !slices.Equal(alt, neu) {
				t.Fatalf("kollinear s=%v off=%v, Ausschnitt %v: Läufe verschieden (%d gegen %d)", g.s, g.off, a, len(alt), len(neu))
			}
		}
	}
	for _, n := range []int{4, 64, 512} {
		pts := zickzackZufall(r, n, 300, 200)
		a := image.Rect(0, 0, 300, 200)
		if alt, neu := laeufe(vieleckZeilenVonVorn, pts, a), laeufe(VieleckZeilen, pts, a); !slices.Equal(alt, neu) {
			t.Fatalf("Zickzack %d Punkte: Läufe verschieden (%d gegen %d)", n, len(alt), len(neu))
		}
	}
}

// TestVieleckHatPixelHoertAuf: Auch mit der sortiert geführten Liste endet die Prüfung „leer?“ beim ersten Lauf.
func TestVieleckHatPixelHoertAuf(t *testing.T) {
	pts := []Punkt{Pt(0, 0), Pt(10, 0), Pt(10, 10), Pt(0, 10)}
	if !VieleckHatPixel(pts, image.Rect(0, 0, 10, 10)) {
		t.Fatal("Quadrat ohne Pixel gemeldet")
	}
	if VieleckHatPixel(pts, image.Rect(20, 20, 30, 30)) {
		t.Fatal("Pixel außerhalb gemeldet")
	}
}

// TestVieleckAufwandZaehltVertauschungen: VieleckAufwand trägt die Vertauschungen der sortiert geführten Liste
// (Kanten²) zu den Kreuzungen (F-1449).
func TestVieleckAufwandZaehltVertauschungen(t *testing.T) {
	// Quadrat über 10 Zeilen: zwei senkrechte Kanten zu je 11, zwei waagerechte ohne; dazu 2² Vertauschungen.
	pts := []Punkt{Pt(0, 0), Pt(10, 0), Pt(10, 10), Pt(0, 10)}
	if got, want := VieleckAufwand(pts), int64(2*11+2*2); got != want {
		t.Fatalf("VieleckAufwand = %d, erwartet %d", got, want)
	}
}

// TestVieleckZeilenRueckfallGreift: Beginnen viele Kanten oberhalb des Ausschnitts in der umgekehrten Folge ihrer Lage,
// kämen sie in der ersten Zeile umgekehrt in die Liste; über zeilenTausch sortiert die Zeile von vorn, mit denselben
// Läufen (Verify #440/#441 V-1: „Rückfall nie“ überlebte vorher).
func TestVieleckZeilenRueckfallGreift(t *testing.T) {
	var pts []Punkt
	for i := range 300 {
		x := 2000 - 6*float64(i)
		pts = append(pts, Pt(x, 0.001*float64(i)), Pt(x-3, 500))
	}
	a := image.Rect(0, 100, 2100, 300)
	vorher := zeilenRueckfaelle.Load()
	neu := laeufe(VieleckZeilen, pts, a)
	if zeilenRueckfaelle.Load() == vorher {
		t.Fatal("kein Rückfall, obwohl die erste Zeile 600 Kreuzungen umgekehrt einreiht")
	}
	if alt := laeufe(vieleckZeilenVonVorn, pts, a); !slices.Equal(alt, neu) {
		t.Fatalf("Läufe verschieden (%d gegen %d)", len(alt), len(neu))
	}
}

// TestZeilenTauschHoehe hält die Höhe des Deckels fest: etwa so viele Vertauschungen, wie das Sortieren der Zeile
// kostet (k · bits.Len(k)), mindestens 64 (Kritik Orchestrator 05.12. B-6: „Deckel zehnfach“ überlebte).
func TestZeilenTauschHoehe(t *testing.T) {
	for _, f := range []struct{ k, want int }{{1, 64}, {2, 64}, {8, 64}, {16, 80}, {600, 6000}, {4096, 4096 * 13}} {
		if got := zeilenTausch(f.k); got != f.want {
			t.Errorf("zeilenTausch(%d) = %d, erwartet %d", f.k, got, f.want)
		}
	}
}
