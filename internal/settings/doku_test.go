// SPDX-License-Identifier: GPL-3.0-or-later

package settings

import (
	"os"
	"strings"
	"testing"
)

// F-1581: docs/settings.md führt jeden Schlüssel, den Werte kennt, in der Tabelle „Keys in settings.ini“ (Zeile mit
// Abschnitt und Schlüssel in Backticks). Ein neuer Schlüssel ohne Doku-Zeile lässt den Test scheitern.
func TestDokuNenntJedenSchluessel(t *testing.T) {
	roh, err := os.ReadFile("../../docs/settings.md")
	if err != nil {
		t.Fatal(err)
	}
	zeilen := strings.Split(string(roh), "\n")
	for _, a := range Werte(Voreinstellungen()) {
		gefunden := false
		for _, z := range zeilen {
			if strings.HasPrefix(z, "| `["+a.Abschnitt+"]` |") && strings.Contains(z, "`"+a.Schluessel+"`") {
				gefunden = true
				break
			}
		}
		if !gefunden {
			t.Errorf("docs/settings.md: keine Zeile für [%s] %s", a.Abschnitt, a.Schluessel)
		}
	}
}
