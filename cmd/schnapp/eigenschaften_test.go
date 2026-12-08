// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// ADR-0077 Punkt 3: [general] author/copyright gelangen über plane in den Auftrag und in jede neue Aufnahme, ohne
// Rückgängig-Schritt; ohne Einstellung bleibt die Aufnahme ohne Angaben.
func TestAufnahmeMitEigenschaften(t *testing.T) {
	i18n.Setze(nil)
	e := settings.Voreinstellungen()
	if p := plane(Aufruf{Modus: ModusBereich}, e); !p.Eigenschaften.Leer() {
		t.Errorf("Voreinstellung: %+v", p.Eigenschaften)
	}
	e.Autor, e.Copyright = "Erika Muster", "© 2026 Erika Muster"
	p := plane(Aufruf{Modus: ModusFenster}, e)
	soll := document.Eigenschaften{Autor: "Erika Muster", Copyright: "© 2026 Erika Muster"}
	if p.Eigenschaften != soll {
		t.Fatalf("plane: %+v", p.Eigenschaften)
	}
	l := neuerLauf(t)
	if code, _, fehler := l.fuehre(p); code != exitOK || fehler != "" {
		t.Fatalf("Code %d, %q", code, fehler)
	}
	if len(l.abgelegt) != 1 || l.abgelegt[0].Eigenschaften() != soll || l.abgelegt[0].KannRueckgaengig() {
		t.Errorf("abgelegt %+v", l.abgelegt)
	}
}
