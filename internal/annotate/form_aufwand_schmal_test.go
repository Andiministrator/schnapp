// SPDX-License-Identifier: GPL-3.0-or-later

package annotate

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

// leererZickzack ist ein Eintrag redact mit einem Zickzack aus MaxFormPunkte Punkten über h Zeilen, dessen x alle
// zwischen zwei Pixelmitten liegen (10,51 … 11,49): keine Pixelmitte in der Form.
func leererZickzack(h int) string {
	p := make([]string, MaxFormPunkte)
	for i := range p {
		x := 10.51 + 0.98*float64(i)/float64(MaxFormPunkte)
		p[i] = fmt.Sprintf("[%.4f,%d]", x, (i%2)*(h-2))
	}
	return `{"type":"redact","points":[` + strings.Join(p, ",") + `]}`
}

// F-1453 (Verify F-1417 V-1): Formen ohne Pixelmitte zählen gegen MaxFormAufwand, bevor eine Form gefahren wird. 18
// leere Zickzacks über 32000 Zeilen endeten vorher nach rund 24 s mit dem Fehler des ersten Eintrags; jetzt lehnt die
// Prüfung die Liste beim Eintrag ab, der die Grenze überschreitet, in der Zeit ohne Zeilenfahrt.
func TestFormLeerZaehltAufwand(t *testing.T) {
	const h = 32000
	l := make([]string, 18)
	for i := range l {
		l[i] = leererZickzack(h)
	}
	d := dokument(t, 16, h)
	t0 := time.Now()
	_, err := Wende(context.Background(), d, lies(t, `{"annotations":[`+strings.Join(l, ",")+`]}`))
	dt := time.Since(t0)
	var f *Fehler
	if !errors.As(err, &f) || !strings.Contains(err.Error(), "too costly") || f.Index >= 18 {
		t.Fatalf("18 leere Zickzacks: %v", err)
	}
	if d.Geschwaerzt() {
		t.Error("geschwärzt")
	}
	if dt > 3*time.Second {
		t.Errorf("Ablehnung nach %v, erwartet unter 3 s", dt)
	}
	t.Logf("Ablehnung bei Eintrag %d nach %v", f.Index, dt)
}

// F-1454 (Verify F-1417 V-2): Ein Vieleck, dessen Hülle 7,00 bis 7,01 px breit ist, wird beim Verpixeln und
// Weichzeichnen geschwärzt (zu schmal), nicht als leer gemeldet. Die Mindestgröße misst an den Pixeln der Form
// (canvas.SchwaerzForm über formStaerke, ADR-0063 Nachtrag 7 Punkt 10), so dass die gerundete Hülle nie schmaler ist
// als das, was gemessen wurde.
func TestFormSiebenPixelWirdSchwarz(t *testing.T) {
	for _, typ := range []string{"blur", "pixelate"} {
		for _, pts := range []string{
			`[[10.996,10],[18,10],[18,60],[10.996,60]]`,
			`[[11,10],[18.004,10],[18.004,60],[11,60]]`,
			`[[10.996,10],[18.004,10],[18.004,60],[10.996,60]]`,
		} {
			d := dokument(t, 100, 100)
			_, err := Wende(context.Background(), d, lies(t, `{"annotations":[{"type":"`+typ+`","points":`+pts+`}]}`))
			if err != nil {
				t.Fatalf("%s %s: %v", typ, pts, err)
			}
			o := d.Original()
			n := 0
			for y := range 100 {
				for x := range 100 {
					if o.NRGBAAt(x, y) == schwarz {
						n++
					}
				}
			}
			if n != 350 {
				t.Errorf("%s %s: %d schwarze Pixel, Soll 350 (7 × 50)", typ, pts, n)
			}
		}
	}
}

// abzaehlKontext endet nach n Abfragen von Err: Die ersten n melden nil, alle weiteren context.Canceled.
type abzaehlKontext struct {
	context.Context
	n int
}

func (k *abzaehlKontext) Err() error {
	if k.n <= 0 {
		return context.Canceled
	}
	k.n--
	return nil
}

// Endet ctx zwischen dem Durchgang über den Aufwand und dem über die Fläche, fährt die Vorprüfung keine Form mehr: Der
// zweite Durchgang schaut je Eintrag auf ctx (F-1439, F-1453). Zwei leere Zickzacks über 32000 Zeilen (innerhalb von
// MaxFormAufwand) kosten je über 1 s, weil die Prüfung „leer?“ alle Zeilen fährt; die Rückkehr kommt ohne sie.
func TestFormAbbruchZwischenDenDurchgaengen(t *testing.T) {
	const h = 32000
	d := dokument(t, 16, h)
	es := lies(t, `{"annotations":[`+leererZickzack(h)+","+leererZickzack(h)+`]}`) // ohne Pixelmitte: volle Zeilenfahrt
	ctx := &abzaehlKontext{Context: context.Background(), n: 2}                    // zwei Abfragen im ersten Durchgang
	t0 := time.Now()
	_, err := Wende(ctx, d, es)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("abgebrochen: %v", err)
	}
	if dt := time.Since(t0); dt > 500*time.Millisecond {
		t.Errorf("Rückkehr nach %v: der zweite Durchgang hat Formen gefahren", dt)
	}
	if d.Geschwaerzt() {
		t.Error("trotz Abbruch geschwärzt")
	}
}
