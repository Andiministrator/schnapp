// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"errors"
	"image"
	"testing"
)

// F-1562: Der Rückruf von OverlayMit läuft nur mit einer Auswahl, nie bei Abbruch (Esc) oder Fehler.
func TestRufeBeiErgebnis(t *testing.T) {
	aus := OverlayErgebnis{Monitor: 1, Bereich: image.Rect(1, 2, 3, 4)}
	for name, f := range map[string]struct {
		e    ergebnis
		soll bool
	}{
		"Auswahl": {ergebnis{OverlayErgebnis: aus}, true},
		"Esc":     {ergebnis{err: ErrAbgebrochen}, false},
		"Fehler":  {ergebnis{err: errors.New("ui: kaputt")}, false},
	} {
		var bekam []OverlayErgebnis
		rufeBeiErgebnis(f.e, func(e OverlayErgebnis) { bekam = append(bekam, e) })
		if (len(bekam) == 1) != f.soll || (f.soll && bekam[0] != aus) {
			t.Errorf("%s: %v", name, bekam)
		}
	}
	rufeBeiErgebnis(ergebnis{OverlayErgebnis: aus}, nil) // ohne Rückruf: nichts
}
