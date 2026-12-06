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
	if dt > 3*zeitFaktor*time.Second {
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
// zweite Durchgang schaut je Eintrag auf ctx (F-1439, F-1453). Zwei leere Zickzacks über 28000 Zeilen (innerhalb von
// MaxFormAufwand) kosten je über 1 s, weil die Prüfung „leer?“ alle Zeilen fährt; die Rückkehr kommt ohne sie.
func TestFormAbbruchZwischenDenDurchgaengen(t *testing.T) {
	const h = 28000 // zwei passen unter MaxFormAufwand, seit die Vertauschungen (Kanten²) mitzählen (F-1449)
	d := dokument(t, 16, h)
	es := lies(t, `{"annotations":[`+leererZickzack(h)+","+leererZickzack(h)+`]}`) // ohne Pixelmitte: volle Zeilenfahrt
	ctx := &abzaehlKontext{Context: context.Background(), n: 2}                    // zwei Abfragen im ersten Durchgang
	t0 := time.Now()
	_, err := Wende(ctx, d, es)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("abgebrochen: %v", err)
	}
	if dt := time.Since(t0); dt > 500*zeitFaktor*time.Millisecond {
		t.Errorf("Rückkehr nach %v: der zweite Durchgang hat Formen gefahren", dt)
	}
	if d.Geschwaerzt() {
		t.Error("trotz Abbruch geschwärzt")
	}
}

// F-1459 (Kritik #325c K-1): Leere Splitter mit großer Hülle kosten bei blur und pixelate nicht je Eintrag die
// Hüllfläche: Die Leer-Prüfung kommt vor der Mindestgröße an der Form, und deren Aufwand (Hüllfläche) zählt in der
// Vorprüfung gegen MaxFormAufwand. 200 Einträge enden unter 1 s mit einem Fehler, nichts geschwärzt.
func TestFormLeereSplitterKosten(t *testing.T) {
	const s = 4000
	for _, typ := range []string{"redact", "blur", "pixelate"} {
		l := make([]string, 200)
		for i := range l {
			l[i] = `{"type":"` + typ + `","points":[[0.6,0.8],[3999.2,3999.4],[3999.2,3999.4001]]}`
		}
		d := dokument(t, s, s)
		t0 := time.Now()
		_, err := Wende(context.Background(), d, lies(t, `{"annotations":[`+strings.Join(l, ",")+`]}`))
		dt := time.Since(t0)
		if err == nil || d.Geschwaerzt() {
			t.Fatalf("%s: kein Fehler oder geschwärzt (%v)", typ, err)
		}
		// Schwärzen misst keine Mindestgröße: leer. Verpixeln und Weichzeichnen zählen die Hüllfläche: zu teuer.
		if want := map[bool]string{true: "no pixel centre", false: "too costly"}[typ == "redact"]; !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, erwartet %q", typ, err, want)
		}
		// Der Text nennt auch die Hüllfläche, die hier gezählt hat, nicht nur die Punkte (F-1465).
		if typ != "redact" && (!strings.Contains(err.Error(), "points") || !strings.Contains(err.Error(), "bounding areas")) {
			t.Errorf("%s: Text nennt Punkte und Hüllfläche nicht: %v", typ, err)
		}
		if dt > zeitFaktor*time.Second {
			t.Errorf("%s × 200: %v, erwartet unter 1 s", typ, dt)
		}
		t.Logf("%s × 200: %v, %v", typ, dt, err)
	}
}

// F-1459: Unter der Grenze (100 Einträge) kommt die Leer-Prüfung vor der Mindestgröße: Die Liste endet sofort mit
// „contains no pixel centre“, ohne je Eintrag die Hüllfläche zu maskieren.
func TestFormLeerVorMindestgroesse(t *testing.T) {
	const s = 4000
	l := make([]string, 100)
	for i := range l {
		l[i] = `{"type":"blur","points":[[0.6,0.8],[3999.2,3999.4],[3999.2,3999.4001]]}`
	}
	d := dokument(t, s, s)
	t0 := time.Now()
	_, err := Wende(context.Background(), d, lies(t, `{"annotations":[`+strings.Join(l, ",")+`]}`))
	dt := time.Since(t0)
	if err == nil || !strings.Contains(err.Error(), "no pixel centre") {
		t.Fatalf("Fehler %v", err)
	}
	if dt > 500*zeitFaktor*time.Millisecond {
		t.Errorf("blur × 100 leer: %v, erwartet unter 0,5 s", dt)
	}
}

// F-1415 über --annotate (eine Rechnung mit dem Editor, SchwaerzForm/formStaerke): Ein 3 px breites, schräges Band mit
// großer Hülle wird bei blur und pixelate geschwärzt, nicht weichgezeichnet bzw. verpixelt.
func TestFormDuennesBandWirdSchwarz(t *testing.T) {
	for _, typ := range []string{"blur", "pixelate"} {
		d := dokument(t, 240, 100)
		_, err := Wende(context.Background(), d, lies(t,
			`{"annotations":[{"type":"`+typ+`","points":[[10,10],[210,70],[210,73],[10,13]]}]}`))
		if err != nil {
			t.Fatalf("%s: %v", typ, err)
		}
		if c := d.Original().NRGBAAt(110, 41); c != schwarz {
			t.Errorf("%s: Band nicht schwarz: %v", typ, c)
		}
	}
}
