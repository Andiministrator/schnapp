// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// F-1404: Bild und Bereich kopieren prüfen das Rechenbudget vor dem Rendern wie Export und Drucken; darüber meldet die
// Fußzeile es und nichts wird gerendert, außer mit --ignore-limit geöffnet.

import (
	"errors"
	"testing"

	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

func TestKopierenPrueftBudget(t *testing.T) {
	halterAttrappe(t, nil)
	alt := pruefeBudget
	pruefeBudget = func(*document.Dokument) error { return errors.New("render: zu teuer") }
	t.Cleanup(func() { pruefeBudget = alt })
	soll := i18n.T("Could not copy: the image has too many or too large annotations. Remove some first.")

	e := editorMitBereich(t, canvas.Bereich{Rahmen: document.R(document.Pt(2, 2), document.Pt(30, 25))})
	for _, ausschneiden := range []bool{false, true} {
		e.meldung.Text = ""
		e.bereichKopieren(ausschneiden)
		if e.kopierLaeuft || e.ber.schneide != nil || e.meldung.Text != soll {
			t.Errorf("Bereich (ausschneiden %v): kopiert %v, Meldung %q", ausschneiden, e.kopierLaeuft, e.meldung.Text)
		}
	}
	e.meldung.Text = ""
	e.kopieren(layout.Context{})
	if e.kopierLaeuft || e.meldung.Text != soll {
		t.Errorf("Bild: kopiert %v, Meldung %q", e.kopierLaeuft, e.meldung.Text)
	}

	e.ohneGrenze = true // --ignore-limit: kopiert trotzdem
	e.bereichKopieren(false)
	if !e.kopierLaeuft {
		t.Error("mit --ignore-limit: Bereich nicht kopiert")
	}
}
