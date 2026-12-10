// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Tests zu F-1649: Überlebende der Mutationsprobe hinter der Übersicht (QA-A8, T190-22).

import (
	"image"
	"testing"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/document"
)

// QA-A8, T190-22: Ein Knopf der Leiste mit Tastaturfokus wirkt hinter der Übersicht nicht, auch nicht per Leertaste
// (die Tafel fängt nur Zeiger; seiteAn sperrt den Weg über die Tastatur). Gegenprobe ohne Übersicht: „Bold“ schaltet.
func TestSchriftstilHinterUebersicht(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	l.e.s.WaehleEbene(l.id) // Text „Hallo“
	l.setle()
	leertaste := func() {
		l.r.Queue(key.Event{Name: key.NameSpace, State: key.Press})
		l.setle()
		l.r.Queue(key.Event{Name: key.NameSpace, State: key.Release})
		l.setle()
	}
	fett := func() bool {
		o, _ := l.e.s.D.Objekt(l.id)
		return o.(document.Text).Fett
	}
	vor := fett()
	l.fokusiere(&l.e.seite.sw.stil[0])
	l.e.hilfeOffen = true
	l.setle()
	leertaste()
	if fett() != vor {
		t.Error("„Bold“ hinter der Übersicht geschaltet")
	}
	l.e.hilfeOffen = false
	l.setle()
	l.fokusiere(&l.e.seite.sw.stil[0])
	leertaste()
	if fett() == vor {
		t.Error("Gegenprobe: Leertaste auf „Bold“ schaltet ohne Übersicht nicht")
	}
}
