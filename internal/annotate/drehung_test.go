// SPDX-License-Identifier: GPL-3.0-or-later

package annotate

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0062 Punkt 6: `rotation` dreht rect, ellipse, text (auch mit tip), step und stamp um die Mitte; der Winkel wird
// auf (−180, 180] und 1/100 Grad gebracht, die Spitze einer Sprechblase bleibt, wo sie angegeben ist.
func TestWendeDrehung(t *testing.T) {
	d := dokument(t, 300, 200)
	es := lies(t, `{"annotations":[
		{"type":"rect","from":[10,10],"to":[60,40],"rotation":30},
		{"type":"ellipse","from":[70,10],"to":[120,40],"rotation":270},
		{"type":"text","at":[10,80],"text":"Hallo","tip":[120,150],"rotation":-12.345},
		{"type":"step","at":[200,50],"rotation":540},
		{"type":"stamp","at":[250,150],"stamp":"star","rotation":-180}]}`)
	if _, err := Wende(context.Background(), d, es); err != nil {
		t.Fatal(err)
	}
	soll := []float64{30, -90, -12.35, 180, 180}
	for i, o := range d.Objekte() {
		if w := document.WinkelVon(o); w != soll[i] {
			t.Errorf("Objekt %d (%T): Winkel %v, Soll %v", i, o, w, soll[i])
		}
	}
	if sp := d.Objekte()[2].(document.Text).Spitze; sp == nil || *sp != document.Pt(120, 150) {
		t.Errorf("Spitze %v, Soll (120, 150) unverändert", sp)
	}
}

// `rotation` gibt es nur an rect, ellipse, text, step und stamp; nicht endlich ist ein Fehler (JSON kennt ohnehin nur
// endliche Zahlen, der Wert über 1e308 wird beim Lesen zu groß).
func TestDrehungFehler(t *testing.T) {
	var f *Fehler
	for _, typ := range []string{
		`{"type":"arrow","from":[1,1],"to":[9,9],"rotation":10}`,
		`{"type":"highlight","from":[1,1],"to":[9,9],"rotation":10}`,
		`{"type":"freehand","points":[[1,1],[9,9]],"rotation":10}`,
		`{"type":"spotlight","from":[1,1],"to":[9,9],"rotation":10}`,
		`{"type":"redact","from":[1,1],"to":[9,9],"rotation":10}`,
	} {
		if _, err := Lies(strings.NewReader(`{"annotations":[` + typ + `]}`)); !errors.As(err, &f) ||
			!strings.Contains(err.Error(), `"rotation" does not apply`) {
			t.Errorf("%s: %v", typ, err)
		}
	}
	if _, err := Lies(strings.NewReader(`{"annotations":[{"type":"rect","from":[1,1],"to":[9,9],"rotation":1e999}]}`)); err == nil {
		t.Error("1e999 angenommen")
	}
}
