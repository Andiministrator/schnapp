// SPDX-License-Identifier: GPL-3.0-or-later

package settings

import (
	"image/color"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0021 Nachtrag 31 Punkt 7: border in tools.ini übersteht den Rundlauf über den Text (auch aus und mit krummer
// Breite); ungültige Werte (Hex-Gleitkomma, Vorzeichen, zu klein, zu groß) fallen allein weg (F-1346, Kritik K-5).
func TestWerkzeugStileRand(t *testing.T) {
	ein := []WerkzeugStil{
		{Stil: Stil{Art: ArtPfeil, Breite: 6}, Rand: document.Rand{Farbe: color.NRGBA{R: 255, G: 255, B: 255, A: 255}}},
		{Stil: Stil{Art: ArtNummer, Radius: 14}, Rand: document.Rand{Farbe: color.NRGBA{R: 1, G: 2, B: 3}, Breite: 2.5}},
	}
	text, err := FormatWerkzeugStile(ein)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "border = #FFFFFFFF\n") || !strings.Contains(text, "border = #01020300 2.5\n") {
		t.Fatalf("geschrieben:\n%s", text)
	}
	aus, warn := ParseWerkzeugStile("tools.ini", text)
	if len(warn) > 0 || len(aus) != 2 || aus[0].Rand != ein[0].Rand || aus[1].Rand != ein[1].Rand {
		t.Fatalf("gelesen %+v, Warnungen %v", aus, warn)
	}
	for _, falsch := range []string{"#FFFFFFFF 0x1p2", "#FFFFFFFF -1", "#FFFFFFFF 0.001", "#FFFFFFFF 17", "weiss", "#FFFFFFFF 1 2"} {
		st, warn := ParseWerkzeugStile("tools.ini", "[arrow]\nborder = "+falsch+"\n")
		if len(warn) != 1 || len(st) != 1 || st[0].Gesetzt["border"] {
			t.Errorf("%q: Warnungen %v, gesetzt %v", falsch, warn, st[0].Gesetzt)
		}
	}
	if st, _ := ParseWerkzeugStile("tools.ini", "[box]\nborder = #FFFFFFFF\n"); st[0].Gesetzt["border"] {
		t.Error("border am Kasten angenommen")
	}
}
