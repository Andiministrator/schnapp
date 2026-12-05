// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"image"
	"math/rand/v2"
	"os"
	"testing"
	"time"
)

// zickzackZufall liefert ein Zickzack aus n Punkten über die Höhe h, die x-Lagen zufällig über die Breite w: Jede Zeile
// kreuzt n Kanten in ungeordneter Folge (der ungünstige Fall von F-1449).
func zickzackZufall(r *rand.Rand, n int, w, h float64) []Punkt {
	pts := make([]Punkt, n)
	for i := range pts {
		y := 0.25
		if i%2 == 1 {
			y = h - 0.25
		}
		pts[i] = Pt(r.Float64()*w, y)
	}
	return pts
}

// TestVieleckAufwandMessung misst die Zeilenfahrt eines Zickzacks an MaxFormAufwand (F-1449): Kreuzungen in
// ungeordneter Folge. SCHNAPP_MESSUNG=1. Gemessen am 05.12.2026, vor / nach der sortiert geführten Liste: 4096 Punkte
// über 8192×32768 9,1 / 1,1 s, über 32768×8192 2,3 / 0,27 s, 512 Punkte über 8192×32768 0,52 / 0,10 s.
func TestVieleckAufwandMessung(t *testing.T) {
	if os.Getenv("SCHNAPP_MESSUNG") == "" {
		t.Skip("Messung: SCHNAPP_MESSUNG=1 setzen")
	}
	r := rand.New(rand.NewPCG(1449, 1))
	for _, f := range []struct {
		n    int
		w, h int
	}{
		{4096, 8192, 32768},
		{4096, 32768, 8192},
		{512, 8192, 32768},
	} {
		pts := zickzackZufall(r, f.n, float64(f.w), float64(f.h))
		t0 := time.Now()
		var laeufe int
		VieleckZeilen(pts, image.Rect(0, 0, f.w, f.h), func(int, int, int) { laeufe++ })
		t.Logf("%d Punkte, %d×%d: Aufwand %d (%.2f × 2^28), %d Läufe, %v", f.n, f.w, f.h, VieleckAufwand(pts),
			float64(VieleckAufwand(pts))/(1<<28), laeufe, time.Since(t0))
	}
}
