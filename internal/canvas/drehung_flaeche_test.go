// SPDX-License-Identifier: GPL-3.0-or-later

// Tests aus der Kritik (Fable) am Orchestrator der Sitzung 05.12.2026 nachmittags (orch3).
package canvas

import (
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Ein Objekt MIT Winkel (Sprechblase) neben einer Lupe gewählt: dreht das Menü wie einzeln gewählt (um DrehMitte),
// und führen +30° und −30° zurück? drehMitteFuer nimmt für Winkel-Objekte die Mitte der Hülle (mit Spitze).
func TestOrch3WinkelObjektNebenLupe(t *testing.T) {
	sp := document.Pt(60, 260)
	tx := document.Text{Ort: document.Pt(200, 100), Inhalt: "Hallo", Schriftgrad: 20, Farbe: color.NRGBA{A: 255},
		Hintergrund: color.NRGBA{R: 255, G: 255, B: 255, A: 255}, Spitze: &sp}
	// einzeln
	a, ka := drehSitzung(t, tx)
	einzelnVor := objektVon(t, a, ka)
	if !a.Drehe(30) {
		t.Fatalf("einzeln: Drehe abgelehnt (%v)", a.Abgelehnt())
	}
	einzeln := objektVon(t, a, ka).(document.Text)
	// neben Lupe
	b, kb := drehSitzung(t, tx)
	lupe := document.Lupe{Quelle: document.R(document.Pt(20, 20), document.Pt(40, 40)), Ziel: document.R(document.Pt(300, 20), document.Pt(340, 60)),
		Strich: document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 4}}
	if _, err := b.D.Hinzufuegen(lupe); err != nil {
		t.Fatal(err)
	}
	if !b.WaehleAlle() {
		t.Fatal("alle")
	}
	vor := objektVon(t, b, kb).(document.Text)
	if !b.Drehe(30) {
		t.Fatalf("mit Lupe: Drehe abgelehnt (%v)", b.Abgelehnt())
	}
	mit := objektVon(t, b, kb).(document.Text)
	t.Logf("einzeln: Ort %v Spitze %v; neben Lupe: Ort %v Spitze %v", einzeln.Ort, *einzeln.Spitze, mit.Ort, *mit.Spitze)
	if !nahe(einzeln.Ort, mit.Ort, 0.05) {
		t.Errorf("Sprechblase neben Lupe dreht um eine andere Mitte als einzeln: Ort %v statt %v", mit.Ort, einzeln.Ort)
	}
	if !b.Drehe(-30) {
		t.Fatalf("zurück abgelehnt")
	}
	z := objektVon(t, b, kb).(document.Text)
	if !nahe(z.Ort, vor.Ort, 0.05) {
		t.Errorf("+30°/−30° neben Lupe führt nicht zurück: Ort %v, vorher %v", z.Ort, vor.Ort)
	}
	_ = einzelnVor
}

// Flächen-Freihand (Lasso-Abdeckung): PunktMitte über den geschlossenen Umriss (Flächenmitte); hin und zurück bleibt.
func TestOrch3FlaechenFreihand(t *testing.T) {
	ps := []document.Punkt{{X: 100, Y: 100}, {X: 200, Y: 100}, {X: 200, Y: 180}, {X: 100, Y: 180}}
	fr := document.NeuerFreihand(ps, document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 4})
	fr.Flaeche = true
	s, k := drehSitzung(t, fr)
	pm, _ := document.PunktMitte(objektVon(t, s, k))
	if !nahe(pm, document.Pt(150, 140), 1e-9) {
		t.Errorf("Flächen-Freihand: PunktMitte %v, Soll (150, 140)", pm)
	}
	if !s.DrehungStufe(45) || !s.DrehungStufe(-45) {
		t.Fatalf("abgelehnt %v", s.Abgelehnt())
	}
	n := objektVon(t, s, k).(document.Freihand).Punkte()
	for i := range ps {
		if !nahe(n[i], ps[i], 0.05) {
			t.Errorf("Punkt %d nach +45/−45: %v statt %v", i, n[i], ps[i])
		}
	}
}

// Zwei gleiche Punkte / Länge 0: kein NaN.
func TestOrch3FreihandLaengeNull(t *testing.T) {
	fr := document.NeuerFreihand([]document.Punkt{{X: 10, Y: 10}, {X: 10, Y: 10}}, document.Strich{Breite: 4})
	pm, ok := document.PunktMitte(fr)
	if !ok || pm.X != pm.X || pm.Y != pm.Y {
		t.Errorf("PunktMitte %v ok %v", pm, ok)
	}
	t.Logf("Länge 0: PunktMitte %v, Punkte %v", pm, fr.Punkte())
}
