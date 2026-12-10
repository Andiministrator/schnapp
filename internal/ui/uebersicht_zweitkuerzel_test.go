// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Übersicht F1: zweite Taste in der Liste, Leiste dahinter gesperrt (F-1649: QA-A8, T190-22, F189-19; U8 äquivalent).

import (
	"image"
	"strings"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"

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

// Kritik 10.12. K-7 (Mutant F189-19): F1 und ein Druck auf die Farbfläche im selben Bild. Die Tasten werden vor der
// Leiste ausgewertet; die Übersicht ist dann schon offen, ihr Zeigerziel aber erst im nächsten Bild angemeldet. Der
// Druck beginnt keinen Farbzug (seiteAn), die Farbe bleibt.
func TestFarbflaecheMitF1ImSelbenBild(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 900))
	fw := &l.e.seite.fw
	l.fokusiere(l.e)
	farbe, stand := l.e.s.Stil.Farbe, l.e.s.D.Stand()
	p := lageIn(fw.flaeche, 0.8, 0.2)
	pos := f32.Pt(float32(p.X), float32(p.Y))
	l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: pos})
	l.bild()
	l.r.Queue(key.Event{Name: key.NameF1, State: key.Press})
	l.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
	l.bild()
	if !l.e.hilfeOffen {
		t.Fatal("Aufbau: F1 hat die Übersicht nicht geöffnet")
	}
	if fw.zieht != reglerKeiner {
		t.Errorf("Druck im selben Bild wie F1 beginnt einen Farbzug (%v)", fw.zieht)
	}
	l.r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: pos})
	l.setle()
	if l.e.s.Stil.Farbe != farbe || l.e.s.D.Stand() != stand {
		t.Error("Farbe hinter der eben geöffneten Übersicht geändert")
	}
}
