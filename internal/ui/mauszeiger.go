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

// menueFrisch liest beim Öffnen des Menüs i (auch beim Wechsel per Überfahren) den Stand, den ein anderes Fenster
// geändert haben kann: Nach Strg+N gibt es regelmäßig zwei Fenster, und der Schalter wirkt auf jede nächste Aufnahme
// (ADR-0043 Nachtrag 1 Punkt 3, Kritik #386 K-1, F-1349). Eine kleine Datei, nur beim Öffnen, nicht je Bild.
func (e *editor) menueFrisch(i int) {
	if i == menueDatei && !probeLeisteAus {
		e.mauszeiger = ladeMauszeiger()
	}
}

// schalteMauszeiger kehrt den Wert um und schreibt ihn sofort über merkeEinstellung. Der Haken folgt erst, wenn das
// Schreiben gelang (Nachtrag 1 Punkt 3): Sonst zeigte das Menü einen Wert, den die nächste Aufnahme nicht liest. Im
// Drehbuch-Lauf (probeLeisteAus) schaltet er nur das Fenster und merkt nichts, wie die Leiste (Lehre F-539, Kritik
// #386 K-4, F-1352): Sonst erbte jeder spätere Probe-Lauf den Zeiger.
func (e *editor) schalteMauszeiger() {
	neu := !e.mauszeiger
	if probeLeisteAus {
		e.mauszeiger = neu
		return
	}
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
		e.meldeNebenbei(i18n.T("The next captures include the mouse pointer where it is when the capture starts"), false)
	} else {
		e.meldeNebenbei(i18n.T("The next captures leave out the mouse pointer"), false)
	}
}
