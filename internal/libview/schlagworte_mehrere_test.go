// SPDX-License-Identifier: GPL-3.0-or-later

package libview

import (
	"slices"
	"testing"
)

// ADR-0036 Zusatz Karte #373 Teil c: „wort“ fügt hinzu, „-wort“ oder „−wort“ entfernt (gleich nach EqualFold), die
// übrigen behalten ihre Reihenfolge; leere und doppelte Einträge zählen nicht.
func TestAendereSchlagworte(t *testing.T) {
	for _, fall := range []struct {
		alt       []string
		eingabe   string
		soll      []string
		geaendert bool
	}{
		{[]string{"Rechnung", "2026"}, "Kunde, rechnung", []string{"Rechnung", "2026", "Kunde"}, true},
		{[]string{"Rechnung", "2026"}, "-rechnung", []string{"2026"}, true},
		{[]string{"Rechnung", "2026"}, "−2026, neu", []string{"Rechnung", "neu"}, true},
		{[]string{"a"}, "- , -b, a", []string{"a"}, false},
		{nil, "x, X", []string{"x"}, true},
		{[]string{"a"}, "", []string{"a"}, false},
		{nil, "x, -x", nil, false},                // hinzu und weg: keine Änderung (K-6)
		{[]string{"-a"}, "--a", []string{}, true}, // „--wort“ entfernt „-wort“
	} {
		got, g := AendereSchlagworte(fall.alt, fall.eingabe)
		if !slices.Equal(got, fall.soll) || g != fall.geaendert {
			t.Errorf("%v + %q = %v (%v), Soll %v (%v)", fall.alt, fall.eingabe, got, g, fall.soll, fall.geaendert)
		}
	}
	alt := []string{"a", "b"}
	AendereSchlagworte(alt, "-a, c")
	if !slices.Equal(alt, []string{"a", "b"}) {
		t.Errorf("alt verändert: %v", alt)
	}
}
