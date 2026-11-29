// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0052 Punkt 4: Ein Stempel hebt die Datei auf Version 4; in Version 3 ist er beschädigt; ein unbekannter Name
// bleibt beim Lesen und Schreiben erhalten (Punkt 3), ein Ebenenname steht daneben in s:name.
func TestStempelFormat(t *testing.T) {
	png, svg := beispielSVG(t, "stamps")
	if !strings.Contains(svg, `s:format="4"`) || !strings.Contains(svg, `s:zeichen="warning"`) {
		t.Fatalf("Beispiel ohne Version 4 oder s:zeichen: %.300s", svg)
	}
	alt := strings.Replace(svg, `s:format="4"`, `s:format="3"`, 1)
	if _, err := LeseArbeitsdatei(bytes.NewReader(pngMitSVG(t, png, alt))); !errors.Is(err, ErrBeschaedigt) {
		t.Errorf("Stempel in Version 3: %v, erwartet beschädigt", err)
	}
	neu := strings.Replace(svg, `s:zeichen="star"`, `s:zeichen="rocket" s:name="Mein Stern"`, 1)
	g, err := LeseArbeitsdatei(bytes.NewReader(pngMitSVG(t, png, neu)))
	if err != nil {
		t.Fatal(err)
	}
	var st document.Stempel
	for _, o := range g.Dokument.Objekte() {
		if s, ok := o.(document.Stempel); ok && s.Name == "rocket" {
			st = s
		}
	}
	if st.Name != "rocket" || st.Ebenenwerte().Name != "Mein Stern" {
		t.Fatalf("unbekannter Name oder Ebenenname verloren: %+v", st)
	}
	if a := string(AngabenSVG(g.Dokument)); !strings.Contains(a, `s:zeichen="rocket"`) || !strings.Contains(a, `s:name="Mein Stern"`) {
		t.Errorf("Schreiber gibt Name oder Ebenenname nicht zurück: %.600s", a)
	}
}
