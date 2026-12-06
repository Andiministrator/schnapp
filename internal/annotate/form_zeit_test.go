// SPDX-License-Identifier: GPL-3.0-or-later

package annotate

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

// Rechenzeit von Formen (F-1439, Kritik F-1417 B-1): Ein Zickzack aus 4096 Punkten über die ganze Höhe hat eine schmale
// Hülle (kleine Fläche), kostet aber je Zeile 4096 Kreuzungen.

// zickzack ist ein Eintrag redact mit 4096 Punkten, die abwechselnd oben und unten liegen, über 14 px Breite.
func zickzack(h int) string {
	pts := make([]string, MaxFormPunkte)
	for i := range pts {
		y := 1.0
		if i%2 == 1 {
			y = float64(h - 1)
		}
		pts[i] = fmt.Sprintf("[%d,%g]", 1+i*14/MaxFormPunkte, y)
	}
	return `{"type":"redact","points":[` + strings.Join(pts, ",") + `]}`
}

func zickzackListe(h, n int) string {
	l := make([]string, n)
	for i := range l {
		l[i] = zickzack(h)
	}
	return `{"annotations":[` + strings.Join(l, ",") + `]}`
}

// TestFormZeitAbgelaufen: Mit abgelaufenem ctx kehrt Wende bei einer vollen Liste solcher Einträge sofort zurück, ohne
// etwas anzuwenden — die Vorprüfung schaut je Eintrag auf ctx.
func TestFormZeitAbgelaufen(t *testing.T) {
	d := dokument(t, 16, 2000)
	es := lies(t, zickzackListe(2000, 24)) // 24 Einträge passen in MaxBytes
	ctx, ab := context.WithCancel(context.Background())
	ab()
	t0 := time.Now()
	_, err := Wende(ctx, d, es)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("abgebrochen: %v", err)
	}
	if dt := time.Since(t0); dt > zeitFaktor*time.Second {
		t.Errorf("Rückkehr nach %v, erwartet sofort", dt)
	}
	if d.Geschwaerzt() {
		t.Error("trotz Abbruch geschwärzt")
	}
	// Die Vorprüfung selbst bricht ab: Eine Liste über dem Aufwand meldet mit abgelaufenem ctx den Abbruch, nicht die
	// Grenze (sonst liefe die Vorprüfung trotz Abbruch durch).
	_, err = Wende(ctx, dokument(t, 16, 32000), lies(t, zickzackListe(32000, 3)))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Vorprüfung nach Abbruch: %v", err)
	}
}

var schwarz = canvas.Schwaerzfarbe

// [S] TestFormRundungEhrlich (F-1440, Kritik B-2): Die Punkte gelten auf 1/100 px gerundet, und zwar schon in der
// Prüfung. Rechte Kante 20.5049 wird 20.50: Die Mitte von Pixel 20 (20,5) liegt dann genau auf der rechten Kante und
// gehört nicht dazu — wie bei der Form mit 20.50; Pixel 19 ist schwarz. 20.5051 wird 20.51: Pixel 20 ist schwarz. Für
// jedes Pixel gilt: schwarz genau dann, wenn seine Mitte in der gerundeten Form liegt.
func TestFormRundungEhrlich(t *testing.T) {
	for _, fall := range []struct {
		kante, gerundet float64
		pixel20         bool
	}{{20.5049, 20.50, false}, {20.5051, 20.51, true}, {20.495, 20.50, false}, {20.5, 20.5, false}} {
		d := dokument(t, 40, 40)
		spec := fmt.Sprintf(`{"annotations":[{"type":"redact","points":[[10,10],[%g,10],[%g,30],[10,30]]}]}`, fall.kante, fall.kante)
		if _, err := Wende(context.Background(), d, lies(t, spec)); err != nil {
			t.Fatalf("Kante %g: %v", fall.kante, err)
		}
		o := d.OriginalBild()
		if got := o.NRGBAAt(20, 15) == schwarz; got != fall.pixel20 {
			t.Errorf("Kante %g: Pixel (20,15) schwarz = %v, erwartet %v", fall.kante, got, fall.pixel20)
		}
		for y := range 40 {
			for x := range 40 {
				// Mitte in [10, gerundet) × [10, 30): linke und obere Kante gehören dazu, rechte und untere nicht.
				drin := x >= 10 && float64(x)+0.5 < fall.gerundet && y >= 10 && y < 30
				if ist := o.NRGBAAt(x, y) == schwarz; ist != drin {
					t.Fatalf("Kante %g: Pixel (%d,%d) schwarz = %v, Mitte in der gerundeten Form = %v", fall.kante, x, y, ist, drin)
				}
			}
		}
	}
}

// TestFormSplitterFehler (F-1440/F-1441): Ein Splitter von 0,008 px Breite (enthält ungerundet 20 Pixelmitten auf
// x = 10,5) ist gerundet ohne Fläche. Prüfung und Anwenden sehen dieselbe gerundete Form: Fehler „contains no pixel
// centre“ schon in der Prüfung, nicht „cannot redact“ danach; nichts geschwärzt.
func TestFormSplitterFehler(t *testing.T) {
	d := dokument(t, 40, 40)
	_, err := Wende(context.Background(), d, lies(t, `{"annotations":[{"type":"redact","points":[[10.496,10],[10.504,10],[10.504,30],[10.496,30]]}]}`))
	if err == nil || !strings.Contains(err.Error(), "contains no pixel centre") {
		t.Fatalf("Splitter: %v", err)
	}
	if d.Geschwaerzt() {
		t.Error("Splitter geschwärzt")
	}
}

// TestFormAufwandBudget: Der Aufwand der Zeilenfahrten aller Formen ist begrenzt (MaxFormAufwand): Zickzacks über eine
// hohe Seite lehnt die Liste vorab ab, mit dem Index des Eintrags, der die Grenze überschreitet; ein einzelner geht.
func TestFormAufwandBudget(t *testing.T) {
	const h = 32000
	je := document.VieleckAufwand(func() []document.Punkt {
		p := make([]document.Punkt, MaxFormPunkte)
		for i := range p {
			p[i] = document.Pt(0, float64(i%2)*float64(h-2))
		}
		return p
	}())
	n := int(MaxFormAufwand/je) + 1 // so viele überschreiten die Grenze
	d := dokument(t, 16, h)
	t0 := time.Now()
	_, err := Wende(context.Background(), d, lies(t, zickzackListe(h, n)))
	var f *Fehler
	if !errors.As(err, &f) || f.Index != n-1 || !strings.Contains(err.Error(), "too costly") {
		t.Fatalf("%d Zickzacks über %d Zeilen: %v", n, h, err)
	}
	if d.Geschwaerzt() {
		t.Error("vor der Ablehnung schon angewendet")
	}
	t.Logf("Ablehnung nach %v", time.Since(t0))

	d = dokument(t, 16, h)
	t0 = time.Now()
	if _, err := Wende(context.Background(), d, lies(t, zickzackListe(h, 1))); err != nil {
		t.Fatalf("ein Zickzack: %v", err)
	}
	t.Logf("ein Zickzack über %d Zeilen: %v", h, time.Since(t0))
}
