// SPDX-License-Identifier: GPL-3.0-or-later

package annotate

import (
	"context"
	"errors"
	"image/color"
	"slices"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/canvas"
)

// ADR-0058 Punkt 8: Typ „blur“ zeichnet weich wie das Werkzeug, ein zu schmaler Bereich wird geschwärzt; gezählt als
// Schwärzung, außerhalb bleibt alles. Das Testbild ist einfarbig; damit Weichzeichnen sichtbar wirkt, liegt vorher ein
// geschwärzter Streifen im Bereich, der danach eine Mischung aus Schwarz und Grau ist.
func TestWendeWeich(t *testing.T) {
	d := dokument(t, 200, 100)
	erg, err := Wende(context.Background(), d, lies(t, `{"annotations":[
		{"type":"redact","from":[110,10],"to":[120,70]},
		{"type":"blur","from":[100,10],"to":[160,70]},
		{"type":"blur","from":[40,40],"to":[42,90]}]}`))
	if err != nil || erg.Schwaerzungen != 3 {
		t.Fatalf("%+v, %v", erg, err)
	}
	o := d.OriginalBild()
	if c := o.NRGBAAt(115, 40); c == canvas.Schwaerzfarbe || c == (color.NRGBA{0x80, 0x80, 0x80, 0x80}) {
		t.Errorf("weichgezeichnet: %v, erwartet eine Mischung", c)
	}
	if c := o.NRGBAAt(41, 60); c != canvas.Schwaerzfarbe {
		t.Errorf("schmal weichgezeichnet → geschwärzt: %v", c)
	}
	if c := o.NRGBAAt(95, 40); c != (color.NRGBA{0x80, 0x80, 0x80, 0x80}) {
		t.Errorf("außerhalb verändert: %v", c)
	}
	if !slices.Contains(Typen(), "blur") {
		t.Error("Typen ohne blur")
	}
}

// ADR-0058 Punkt 8: Weichzeichnungen zählen zum Flächenbudget der Schwärzungen wie Verpixelungen (Kritik #202 B-3):
// zu viele ganzflächige lehnt die Liste vorab ab, ohne etwas anzuwenden.
func TestWendeWeichBudget(t *testing.T) {
	d := dokument(t, 4000, 3000)
	var l strings.Builder
	l.WriteString(`{"annotations":[{"type":"step","at":[1,1]}`)
	passen := int(d.VerlaufPlatz() / (4 * 4000 * 3000))
	for i := 0; i <= passen; i++ {
		l.WriteString(`,{"type":"blur","from":[0,0],"to":[4000,3000]}`)
	}
	l.WriteString("]}")
	_, err := Wende(context.Background(), d, lies(t, l.String()))
	var f *Fehler
	if !errors.As(err, &f) || !strings.Contains(err.Error(), "megapixels") || f.Index != passen+1 {
		t.Fatalf("%d ganzflächige Weichzeichnungen: %v", passen+1, err)
	}
	if d.Geschwaerzt() || len(d.Objekte()) != 0 {
		t.Error("vor der Ablehnung schon angewendet")
	}
}
