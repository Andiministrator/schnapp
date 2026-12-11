// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"image"
	"testing"
)

// Verify 85a9d74f W-1, W-2: PfeilUeberNaht meldet einen Pfeil, dessen Reichweite einen Streifen im Zuschnitt berührt,
// auch eine Zeilennaht, ein Ende im Streifen und einen Streifen am Rand des Zuschnitts; Streifen ganz außerhalb des
// Zuschnitts zählen nicht (dort ist PfeilAnsicht eine reine Verschiebung).
func TestPfeilUeberNaht(t *testing.T) {
	for _, f := range []struct {
		name      string
		a, b      Punkt
		zuschnitt image.Rectangle
		streifen  []Streifen
		soll      bool
	}{
		{"quer über Spalten", Pt(20, 40), Pt(380, 160), image.Rect(0, 0, 400, 200), []Streifen{{Von: 150, Bis: 190}}, true},
		{"quer über Zeilen", Pt(20, 10), Pt(60, 190), image.Rect(0, 0, 400, 200), []Streifen{{Zeilen: true, Von: 80, Bis: 110}}, true},
		{"Ende im Streifen", Pt(20, 40), Pt(170, 60), image.Rect(0, 0, 400, 200), []Streifen{{Von: 150, Bis: 190}}, true},
		{"abseits", Pt(20, 40), Pt(120, 60), image.Rect(0, 0, 400, 200), []Streifen{{Von: 150, Bis: 190}}, false},
		{"Streifen am Rand des Zuschnitts", Pt(5, 40), Pt(120, 60), image.Rect(0, 0, 400, 200), []Streifen{{Von: 0, Bis: 30}}, true},
		{"Streifen außerhalb des Zuschnitts", Pt(5, 40), Pt(120, 60), image.Rect(40, 0, 400, 200), []Streifen{{Von: 0, Bis: 30}}, false},
	} {
		d, err := Neu(image.NewNRGBA(image.Rect(0, 0, 400, 200)))
		if err != nil {
			t.Fatal(err)
		}
		if err := d.SetzeAnsicht(f.zuschnitt, f.streifen); err != nil {
			t.Fatalf("%s: %v", f.name, err)
		}
		if got := d.PfeilUeberNaht(GeraderPfeil(f.a, f.b, Strich{Breite: 4})); got != f.soll {
			t.Errorf("%s: PfeilUeberNaht %v, Soll %v", f.name, got, f.soll)
		}
	}
}
