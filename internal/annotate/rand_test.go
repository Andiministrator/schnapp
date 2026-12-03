// SPDX-License-Identifier: GPL-3.0-or-later

package annotate

import (
	"context"
	"image/color"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0021 Nachtrag 31 Punkt 8: "border" setzt die Farbe des Rands, "border_width" seine Breite (ohne: automatisch), an
// arrow, freehand, text und step; ohne "border" ist "border_width" ein Fehler, ebenso eine Breite über MaxRand mal Faktor
// und der Rand an highlight und rect.
func TestWendeRand(t *testing.T) {
	d := dokument(t, 200, 100)
	es := lies(t, `{"annotations":[
		{"type":"arrow","from":[10,10],"to":[60,40],"border":"#ffffff"},
		{"type":"freehand","points":[[70,10],[90,30],[110,10]],"border":"#00000080","border_width":3},
		{"type":"text","at":[10,60],"text":"Hi","border":"#ffcc00","border_width":2.5},
		{"type":"step","at":[150,50],"border":"#000000"},
		{"type":"arrow","from":[120,80],"to":[190,90]}]}`)
	if _, err := Wende(context.Background(), d, es); err != nil {
		t.Fatal(err)
	}
	soll := []document.Rand{
		{Farbe: color.NRGBA{255, 255, 255, 255}},
		{Farbe: color.NRGBA{A: 128}, Breite: 3},
		{Farbe: color.NRGBA{255, 204, 0, 255}, Breite: 2.5},
		{Farbe: color.NRGBA{A: 255}},
		{},
	}
	for i, o := range d.Objekte() {
		if r, _ := document.RandVon(o); r != soll[i] {
			t.Errorf("Objekt %d: %+v, Soll %+v", i, r, soll[i])
		}
	}
	for _, tc := range []struct{ eintrag, teil string }{
		{`{"type":"arrow","from":[10,10],"to":[20,20],"border_width":2}`, `needs "border"`},
		{`{"type":"arrow","from":[10,10],"to":[20,20],"border":"white"}`, `"border" must be #RRGGBB`},
		{`{"type":"arrow","from":[10,10],"to":[20,20],"border":"#ffffff","border_width":17}`, "at most 16"},
		{`{"type":"arrow","from":[10,10],"to":[20,20],"border":"#ffffff","border_width":0}`, "at least 0.01"},
		{`{"type":"arrow","from":[10,10],"to":[20,20],"border":"#ffffff","border_width":0.001}`, "at least 0.01"},
		{`{"type":"highlight","from":[10,10],"to":[20,20],"border":"#ffffff"}`, "border"},
		{`{"type":"rect","from":[10,10],"to":[20,20],"border":"#ffffff"}`, "border"},
	} {
		es, err := Lies(strings.NewReader(`{"annotations":[` + tc.eintrag + `]}`))
		if err == nil {
			_, err = Wende(context.Background(), dokument(t, 200, 100), es)
		}
		if err == nil || !strings.Contains(err.Error(), tc.teil) {
			t.Errorf("%s: %v", tc.eintrag, err)
		}
	}
}
