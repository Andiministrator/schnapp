// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Tests zu F-1649: Überlebende der Mutationsprobe an der Übersicht (QA-A8, T190-22; U8 äquivalent).

import (
	"image"
	"strings"
	"testing"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Die Übersicht nennt bei einem Eintrag mit zwei Tasten beide, etwa „Delete“ mit Entf und Rücktaste (als zweites Glied
// des Paars „Duplicate / delete“; der Mutant U8 trifft den Weg für erste Glieder und ist deshalb äquivalent, F-1649).
func TestHilfeNenntZweiteTaste(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	entf, rueck := tastenName(key.Filter{Name: key.NameDeleteForward}), tastenName(key.Filter{Name: key.NameDeleteBackward})
	gefunden := false
	for _, z := range l.e.hilfeZeilen() {
		if strings.Contains(z.taste, entf) && strings.Contains(z.taste, rueck) {
			gefunden = true
		}
	}
	if !gefunden {
		t.Errorf("keine Zeile mit %q und %q", entf, rueck)
	}
}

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
