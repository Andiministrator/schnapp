// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Tests zu F-1649: Überlebende der Mutationsprobe an der Sperre während des Speicherns (O3).

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

// F-280 (Mutant O3): Menüeintrag Speichern und ein Knopf der Werkzeugleiste im selben Bild. Das Menü wird zuerst
// ausgewertet: Das Speichern läuft schon, wenn der Knopf an die Reihe kommt, und das Werkzeug bleibt.
func TestSpeichernUndWerkzeugImSelbenBild(t *testing.T) {
	i18n.Setze(nil)
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	v := neuerSperrSpeicher()
	l.e.speichern = v.speichern
	l.fokusiere(l.e)
	if err := l.e.s.D.Schwaerzen(image.Rect(0, 0, 10, 10), document.Schwaerzung{Farbe: color.NRGBA{A: 255}}); err != nil {
		t.Fatal(err)
	}
	vor := l.e.s.Werkzeug
	g := -1
	for i := range werkzeugGruppen {
		if l.e.gezeigteVariante(i) != vor {
			g = i
			break
		}
	}
	if g < 0 {
		t.Fatal("Aufbau: keine Gruppe mit anderem Werkzeug")
	}
	l.zuMenue(aktSpeichern)
	l.titel().Click()
	l.setle()
	l.e.menue.eintraege[l.index(aktSpeichern)].Click()
	l.e.gruppenKnopf(g).Click()
	l.bild()
	if !l.e.s.SpeichernLaeuft() {
		t.Fatal("Speichern läuft nicht")
	}
	if l.e.s.Werkzeug != vor {
		t.Errorf("Werkzeugknopf im selben Bild wirkt: %v → %v (Soll: das Speichern sperrt ihn)", vor, l.e.s.Werkzeug)
	}
	close(v.frei)
	l.warteBis(t, "Speichern", func() bool { return !l.e.s.SpeichernLaeuft() })
}
