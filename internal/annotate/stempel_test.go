// SPDX-License-Identifier: GPL-3.0-or-later

package annotate

import (
	"context"
	"errors"
	"image/color"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0052 Punkt 8: `stamp` setzt einen Stempel mittig auf `at`, Größe 48 und die Farben des Zeichens als
// Voreinstellung; `fill: none` ohne Plakette; Schatten wie bei den übrigen Typen.
func TestWendeStempel(t *testing.T) {
	d := dokument(t, 200, 100)
	es := lies(t, `{"annotations":[
		{"type":"stamp","at":[50,50],"stamp":"check"},
		{"type":"stamp","at":[150,50],"stamp":"star","size":20,"color":"#0000FF","fill":"none","shadow":true}]}`)
	if _, err := Wende(context.Background(), d, es); err != nil {
		t.Fatal(err)
	}
	a, b := d.Objekte()[0].(document.Stempel), d.Objekte()[1].(document.Stempel)
	if a.Name != "check" || a.Bereich != document.R(document.Pt(26, 26), document.Pt(74, 74)) ||
		a.Grund != (color.NRGBA{R: 46, G: 158, B: 68, A: 255}) || a.Farbe != (color.NRGBA{255, 255, 255, 255}) {
		t.Errorf("Haken: %+v", a)
	}
	if b.Name != "star" || b.Bereich.Breite() != 20 || b.Grund.A != 0 || b.Farbe != (color.NRGBA{B: 255, A: 255}) ||
		!b.Ebenenwerte().Schatten.An {
		t.Errorf("Stern: %+v", b)
	}
}

// Unbekanntes Zeichen, fehlendes `stamp`, zu kleine Größe und Schlüssel anderer Typen sind Fehler.
func TestStempelFehler(t *testing.T) {
	for _, tc := range []struct{ eintrag, teil string }{
		{`{"type":"stamp","at":[10,10],"stamp":"rocket"}`, `"stamp" must be one of`},
		{`{"type":"stamp","at":[10,10],"stamp":"check","size":3}`, `"size" must be at least 4`},
	} {
		d := dokument(t, 200, 100)
		_, err := Wende(context.Background(), d, lies(t, `{"annotations":[`+tc.eintrag+`]}`))
		if err == nil || !strings.Contains(err.Error(), tc.teil) {
			t.Errorf("%s: %v", tc.eintrag, err)
		}
	}
	var f *Fehler
	for _, spec := range []string{
		`{"annotations":[{"type":"stamp","at":[1,1]}]}`,
		`{"annotations":[{"type":"stamp","at":[1,1],"stamp":"check","radius":3}]}`,
	} {
		if _, err := Lies(strings.NewReader(spec)); !errors.As(err, &f) {
			t.Errorf("%s: %v", spec, err)
		}
	}
}
