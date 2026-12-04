// SPDX-License-Identifier: GPL-3.0-or-later

package annotate

import (
	"context"
	"errors"
	"image/color"
	"slices"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0065 Punkt 7: `polygon` übernimmt die Ecken wie gegeben, Farben und Breite wie das Rechteck, dazu Füllung,
// Strichart und Schatten.
func TestWendeVieleck(t *testing.T) {
	d := dokument(t, 200, 100)
	es := lies(t, `{"annotations":[
		{"type":"polygon","points":[[10,10],[60.25,12],[30,50]]},
		{"type":"polygon","points":[[100,10],[190,10],[190,90],[100,90]],"color":"#0000FF","fill":"#00FF0080","width":3,
		 "line_style":"dashed","shadow":true}]}`)
	if _, err := Wende(context.Background(), d, es); err != nil {
		t.Fatal(err)
	}
	a, b := d.Objekte()[0].(document.Vieleck), d.Objekte()[1].(document.Vieleck)
	if !slices.Equal(a.Punkte(), []document.Punkt{document.Pt(10, 10), document.Pt(60.25, 12), document.Pt(30, 50)}) ||
		a.Strich.Farbe.A == 0 || a.Strich.Breite != 6 {
		t.Errorf("erstes: %+v", a)
	}
	if b.Strich.Farbe != (color.NRGBA{B: 255, A: 255}) || b.Fuellung != (color.NRGBA{G: 255, A: 128}) ||
		b.Strich.Breite != 3 || b.Strich.Art != document.StrichGestrichelt || !b.Ebenenwerte().Schatten.An {
		t.Errorf("zweites: %+v", b)
	}
}

// Zu wenige, zu viele oder gleiche Ecken und Schlüssel anderer Typen sind Fehler.
func TestVieleckFehler(t *testing.T) {
	viele := strings.Repeat("[1,1],", document.MaxVieleckEcken) + "[2,2]"
	for _, tc := range []struct{ eintrag, teil string }{
		{`{"type":"polygon","points":[[1,1],[5,5]]}`, `"points" needs 3 to 1024 points`},
		{`{"type":"polygon","points":[` + viele + `]}`, `"points" needs 3 to 1024 points`},
		{`{"type":"polygon","points":[[1,1],[1.001,1],[5,5]]}`, `3 different points`},
		{`{"type":"polygon","points":[[10,10],[60,10],[10,10],[60,10]]}`, `do not all lie on one straight line`}, // F-1470
		{`{"type":"polygon","points":[[10,10],[60,10],[110,10]]}`, `do not all lie on one straight line`},
		{`{"type":"polygon","points":[[10,10],[60,12],[30,50]],"color":"none"}`, `must not both be none`}, // F-1469
		{`{"type":"polygon","points":[[10,10],[60,12],[30,50]],"color":"#FF000000","fill":"#00000000"}`, `must not both be none`},
		{`{"type":"polygon","points":[[1,1],[9,1],[5,5]],"line_style":"wavy"}`, `"line_style" must be one of`},
	} {
		d := dokument(t, 200, 100)
		_, err := Wende(context.Background(), d, lies(t, `{"annotations":[`+tc.eintrag+`]}`))
		if err == nil || !strings.Contains(err.Error(), tc.teil) {
			t.Errorf("%s: %v", tc.eintrag[:min(60, len(tc.eintrag))], err)
		}
	}
	var f *Fehler
	for _, spec := range []string{
		`{"annotations":[{"type":"polygon"}]}`,
		`{"annotations":[{"type":"polygon","points":[[1,1],[9,1],[5,5]],"rotation":30}]}`,
		`{"annotations":[{"type":"polygon","points":[[1,1],[9,1],[5,5]],"border":"#FFFFFF"}]}`,
	} {
		if _, err := Lies(strings.NewReader(spec)); !errors.As(err, &f) {
			t.Errorf("%s: %v", spec, err)
		}
	}
}
