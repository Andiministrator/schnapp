// SPDX-License-Identifier: GPL-3.0-or-later

package annotate

import (
	"context"
	"image/color"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0053 Punkt 9: Typ spotlight mit from/to, shape, fill (Abdunkeln) und Rand; Voreinstellung Schwarz 50 % ohne Rand.
func TestWendeSpotlight(t *testing.T) {
	d := dokument(t, 200, 100)
	es := lies(t, `{"annotations":[
		{"type":"spotlight","from":[10,10],"to":[60,40]},
		{"type":"spotlight","from":[70,10],"to":[120,60],"shape":"rounded","fill":"#00008080","color":"#ff0000","width":3},
		{"type":"spotlight","from":[130,10],"to":[180,40],"shape":"ellipse"}]}`)
	if _, err := Wende(context.Background(), d, es); err != nil {
		t.Fatal(err)
	}
	o := d.Objekte()
	k0, k1, k2 := o[0].(document.Kasten), o[1].(document.Kasten), o[2].(document.Kasten)
	if !k0.Aussen || k0.Fuellung != canvas.SpotlightDunkel || k0.Strich.Farbe.A != 0 || k0.Form != document.FormRechteck ||
		k0.Eckradius != 0 {
		t.Errorf("Voreinstellung: %+v", k0)
	}
	if !k1.Aussen || k1.Eckradius != 10 || k1.Fuellung != (color.NRGBA{B: 0x80, A: 0x80}) || k1.Strich.Breite != 3 ||
		k1.Strich.Farbe != (color.NRGBA{R: 255, A: 255}) {
		t.Errorf("abgerundet: %+v", k1)
	}
	if !k2.Aussen || k2.Form != document.FormEllipse {
		t.Errorf("Ellipse: %+v", k2)
	}
	for _, tc := range []struct{ eintrag, teil string }{
		{`{"type":"spotlight","from":[1,1],"to":[5,5],"shape":"cloud"}`, `"shape" must be one of`},
		{`{"type":"spotlight","from":[1,1],"to":[5,5],"start_head":"dot"}`, `start_head`},
		{`{"type":"rect","from":[1,1],"to":[5,5],"shape":"ellipse"}`, `shape`},
	} {
		es, err := Lies(strings.NewReader(`{"annotations":[` + tc.eintrag + `]}`))
		if err == nil {
			_, err = Wende(context.Background(), dokument(t, 50, 50), es)
		}
		if err == nil || !strings.Contains(err.Error(), tc.teil) {
			t.Errorf("%s: %v, soll %q enthalten", tc.eintrag, err, tc.teil)
		}
	}
}

// F-1108, F-1109, ADR-0053 Nachtrag 1: color "none" geht, width ohne color, ein Bereich ohne Fläche und shadow nicht.
func TestSpotlightKritik330(t *testing.T) {
	d := dokument(t, 200, 100)
	es := lies(t, `{"annotations":[{"type":"spotlight","from":[10,10],"to":[60,40],"color":"none"}]}`)
	if _, err := Wende(context.Background(), d, es); err != nil {
		t.Fatalf("color none: %v", err)
	}
	for _, tc := range []struct{ eintrag, teil string }{
		{`{"type":"spotlight","from":[1,1],"to":[5,5],"width":3}`, `"width" and "line_style" draw an outline only with "color"`},
		{`{"type":"spotlight","from":[1,1],"to":[5,5],"line_style":"dashed"}`, `only with "color"`},
		{`{"type":"spotlight","from":[10,10],"to":[10,40]}`, `needs an area`},
		{`{"type":"spotlight","from":[1,1],"to":[5,5],"shadow":true}`, `shadow`},
	} {
		es, err := Lies(strings.NewReader(`{"annotations":[` + tc.eintrag + `]}`))
		if err == nil {
			_, err = Wende(context.Background(), dokument(t, 50, 50), es)
		}
		if err == nil || !strings.Contains(err.Error(), tc.teil) {
			t.Errorf("%s: %v, soll %q enthalten", tc.eintrag, err, tc.teil)
		}
	}
}
