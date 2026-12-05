// SPDX-License-Identifier: GPL-3.0-or-later

package settings

// Kritik an 3bef49f0 K-2 (Fable, ADR-0034 Nachtrag 3): Eine Datei, die der alte Schreiber schon mit mehreren [toolbar]
// beschädigt hat, heilt das nächste Schreiben; sonst warnte der Leser bei jeder Aufnahme und der Export lehnte ab.

import (
	"strings"
	"testing"
)

// altlast ist das, was der Schreiber vor 3bef49f0 nach viermal Schalten derselben Gruppe hinterließ.
const altlast = "[toolbar]\nopen-text = no\n\n[toolbar]\nopen-text = yes\n\n[toolbar]\nopen-text = no\n\n[toolbar]\nnames = yes\n"

func TestAltlastToolbarWirdGeheilt(t *testing.T) {
	neu := setzeZeilen(altlast, []Aenderung{{"toolbar", "open-text", "yes"}})
	if _, warn := Parse("settings.ini", neu); len(warn) > 0 {
		t.Errorf("nach dem nächsten Schreiben warnt der Leser weiter: %v\n%s", warn, neu)
	}
	if n := strings.Count(neu, "open-text"); n != 1 {
		t.Errorf("open-text steht %d-mal in der Datei:\n%s", n, neu)
	}
}

func TestAltlastToolbarExportierbar(t *testing.T) {
	neu := setzeZeilen(altlast, []Aenderung{{"capture", "cursor", "yes"}})
	if err := pruefeArchivDatei("settings.ini", neu); err != nil {
		t.Errorf("Export lehnt die Datei mit der Altlast ab: %v", err)
	}
}
