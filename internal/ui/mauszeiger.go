// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"fmt"

	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// Schalter „Include mouse pointer“ im Menü Datei (ADR-0043 Nachtrag 1, Karte #386): schaltet [capture] cursor für die
// nächsten Aufnahmen. Einen Schalter im Overlay gibt es nicht (Nachtrag 1 Punkt 1).

// ladeMauszeiger liest [capture] cursor beim Öffnen des Editors, wie ladeLeiste [library] bar; Naht für Tests.
var ladeMauszeiger = func() bool {
	w, _ := settings.Lade() // Warnungen hat der Start schon ausgegeben
	return w.Mauszeiger
}

// schalteMauszeiger kehrt den Wert um und schreibt ihn sofort über merkeEinstellung. Der Haken folgt erst, wenn das
// Schreiben gelang (Nachtrag 1 Punkt 3): Sonst zeigte das Menü einen Wert, den die nächste Aufnahme nicht liest.
func (e *editor) schalteMauszeiger() {
	neu := !e.mauszeiger
	wert := "no"
	if neu {
		wert = "yes"
	}
	if err := merkeEinstellung(settings.Aenderung{Abschnitt: "capture", Schluessel: "cursor", Wert: wert}); err != nil {
		e.meldeNebenbei(fmt.Sprintf(i18n.T("Could not remember the setting: %v"), fehlerGrund(err)), true)
		return
	}
	e.mauszeiger = neu
	if neu {
		e.meldeNebenbei(i18n.T("The next captures include the mouse pointer"), false)
	} else {
		e.meldeNebenbei(i18n.T("The next captures leave out the mouse pointer"), false)
	}
}
