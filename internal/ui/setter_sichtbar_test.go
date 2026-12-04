// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// F-1395: Lehnt ein Setter der Leiste ab, weil ein Objekt das sichtbare Bild verlassen hätte, sagt es die Fußzeile
// einmal nach dem Ereignis; ohne neue Ablehnung bleibt die Meldung aus.

import (
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

func TestSetterAblehnungGemeldet(t *testing.T) {
	e := testEditor(t)
	id, err := e.s.D.Hinzufuegen(document.Text{Ort: document.Pt(-300, 40), Inhalt: strings.Repeat("x", 30), Schriftgrad: 40})
	if err != nil {
		t.Fatal(err)
	}
	e.s.Auswahl = id
	soll := i18n.T("Not done: an object would leave the visible image.")
	e.meldung.Text = ""
	if e.setterAblehnungMelden() {
		t.Error("Meldung ohne Ablehnung")
	}
	if e.s.SetzeSchriftgrad(4) {
		t.Fatal("Schriftgrad 4 angenommen")
	}
	if !e.setterAblehnungMelden() || e.meldung.Text != soll {
		t.Errorf("Meldung %q", e.meldung.Text)
	}
	e.meldung.Text = ""
	if e.setterAblehnungMelden() || e.meldung.Text != "" {
		t.Error("dieselbe Ablehnung zweimal gemeldet")
	}
}
