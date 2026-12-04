// SPDX-License-Identifier: GPL-3.0-or-later

//go:build probe

package ui

import (
	"os"
	"testing"

	"github.com/Andiministrator/schnapp/internal/settings"
)

// ADR-0031 Nachtrag 20 Punkt 5: Im Drehbuch-Lauf beginnt die Werkzeugleiste mit der Voreinstellung, auch wenn
// settings.ini anderes sagt, und «/» sowie ▾/▸ schreiben nichts (sonst erbte jeder spätere Lauf die Leiste). Nur im
// Probe-Build, dort ist probeLeisteAus eine Variable.
func TestWerkzeugleisteImDrehbuchLaufSchreibtNicht(t *testing.T) {
	p := eigeneEinstellungen(t, "[toolbar]\nnames = yes\nopen-lines = no\n")
	vorher, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	alt := probeLeisteAus
	probeLeisteAus = true
	t.Cleanup(func() { probeLeisteAus = alt })
	e := testEditor(t)
	e.werkzeugleisteLaden()
	if e.wl.namen || e.wl.zu[gruppeLinie] {
		t.Errorf("Drehbuch-Lauf liest settings.ini: Namen %v, zu %v", e.wl.namen, e.wl.zu)
	}
	e.schalteWerkzeugnamen()
	e.schalteGruppe(gruppeForm)
	if !e.wl.namen || !e.wl.zu[gruppeForm] {
		t.Error("Fenster nicht geschaltet")
	}
	nachher, err := os.ReadFile(p)
	if err != nil || string(nachher) != string(vorher) {
		t.Errorf("settings.ini geschrieben: %q (%v)", nachher, err)
	}
	if w, _ := settings.Lade(); !w.Werkzeugleiste.Namen {
		t.Error("Kontrolle: settings.ini sagt names = yes")
	}
}
