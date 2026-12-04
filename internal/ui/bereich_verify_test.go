// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// F-1414 (Verify #325 Teil a, V-2): Jeder Eintrag der Schwärz-Arten fragt seine eigene Art (nach B bleiben „Pixelate“
// und „Blur“ frei, ADR-0063 Nachtrag 2 Punkt 1), und Ablehnungen bei Entf und Strg+X halten die Meldung nur an der
// Objektgrenze (Nachtrag 2 Punkt 3).

import (
	"testing"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

func TestBereichEintragFragtSeineArt(t *testing.T) {
	arten := map[aktion]canvas.SchwaerzArt{
		aktBereichSchwaerzen: canvas.SchwaerzSchwarz,
		aktBereichVerpixeln:  canvas.SchwaerzMosaik,
		aktBereichWeich:      canvas.SchwaerzWeich,
	}
	for getan, art := range arten {
		e := editorMitBereich(t, canvas.Bereich{Rahmen: document.R(document.Pt(2, 2), document.Pt(30, 25))})
		if g := e.s.BereichSchwaerzen(art); g != canvas.BereichGeht {
			t.Fatalf("%v: %v", art, g)
		}
		for a := range arten {
			en := e.bereichEintrag(a)
			if soll := a != getan; en.an != soll {
				t.Errorf("nach Art %v: Eintrag %v an=%v, soll %v", art, en.text, en.an, soll)
			}
		}
	}
}

func TestBereichAblehnungNichtHaltend(t *testing.T) {
	halterAttrappe(t, nil)
	e := editorMitBereich(t, canvas.Bereich{Rahmen: document.R(document.Pt(2, 2), document.Pt(30, 25))})
	e.bereichAbdecken()
	e.meldung.Text = ""
	e.bereichAbdecken() // schon getan
	if e.meldung.Text != bereichGrundText(canvas.BereichSchonGetan) || e.meldung.Fehler {
		t.Errorf("Entf wiederholt: %q, haltend %v", e.meldung.Text, e.meldung.Fehler)
	}
	e.meldung.Text = ""
	e.bereichKopieren(true) // Strg+X: Vorabprüfung sagt „schon getan“
	if e.kopierLaeuft || e.meldung.Text != bereichGrundText(canvas.BereichSchonGetan) || e.meldung.Fehler {
		t.Errorf("Strg+X wiederholt: kopiert %v, %q, haltend %v", e.kopierLaeuft, e.meldung.Text, e.meldung.Fehler)
	}
}
