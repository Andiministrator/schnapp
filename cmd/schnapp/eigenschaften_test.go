// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/fileformat"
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

// Kritik 08.12. K-10 a: Auch eine Aufnahme über das MCP-Werkzeug bekommt [general] author/copyright.
func TestMcpAufnahmeMitEigenschaften(t *testing.T) {
	l := neuerMcpLauf(t)
	l.agenten.Bestaetigen = false
	l.an.lade = func() (settings.Einstellungen, []string) {
		e := settings.Voreinstellungen()
		e.Agenten = l.agenten
		e.Autor, e.Copyright = "Erika Muster", "© 2026"
		return e, nil
	}
	e := l.rufe(t, "capture_screen", `{"all":true}`)
	if e.Fehler {
		t.Fatal(text(e))
	}
	f, err := os.Open(e.Strukturiert.(ergebnis).Path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	g, err := fileformat.LeseArbeitsdatei(f)
	if err != nil {
		t.Fatal(err)
	}
	if soll := (document.Eigenschaften{Autor: "Erika Muster", Copyright: "© 2026"}); g.Dokument.Eigenschaften() != soll {
		t.Errorf("Eigenschaften %+v", g.Dokument.Eigenschaften())
	}
}
