// SPDX-License-Identifier: GPL-3.0-or-later

//go:build probe

package ui

import (
	"errors"
	"os"
	"testing"
)

// F-1352 (Verify 03.12. V-5): Im Drehbuch-Lauf schaltet der Schalter nur das Fenster und schreibt nichts; das Menü
// liest nicht frisch. Nur im Probe-Build, dort ist probeLeisteAus eine Variable.
func TestMauszeigerImDrehbuchLaufSchreibtNicht(t *testing.T) {
	p := eigeneEinstellungen(t, "")
	alt := probeLeisteAus
	probeLeisteAus = true
	t.Cleanup(func() { probeLeisteAus = alt })
	e := testEditor(t)
	e.schalteMauszeiger()
	if !e.mauszeiger {
		t.Error("Fenster nicht geschaltet")
	}
	if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("settings.ini geschrieben: %v", err)
	}
	e.menueFrisch(menueDatei)
	if !e.mauszeiger {
		t.Error("Menü hat im Drehbuch-Lauf frisch gelesen")
	}
}
