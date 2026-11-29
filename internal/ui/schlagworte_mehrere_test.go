// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"os"
	"slices"
	"strings"
	"testing"

	"gioui.org/io/key"
)

// ADR-0036 Zusatz Karte #373 Teil c: F2 an einer markierten Vorschau der vollen Ansicht öffnet ein leeres Feld für alle
// markierten; „wort“ fügt hinzu, „-wort“ entfernt; die offene Aufnahme bleibt ausgenommen, die Meldung sagt es.
func TestBibliothekSchlagworteMehrere(t *testing.T) {
	l := bibLauf(t, 3)
	b := &l.e.bibl
	// Vorbereitung: Stelle 0 bekommt „alt“ einzeln.
	l.taste(key.NameLeftArrow, 0)
	l.taste(key.NameF2, 0)
	l.tippe("alt")
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	if got := b.r.Eintraege()[0].Schlagworte; !slices.Equal(got, []string{"alt"}) {
		t.Fatalf("Vorbereitung: %q", got)
	}
	// Markieren: 0 und 2 (nicht offen), F2 an 2.
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	if b.bearbeite != l.rel(2) || b.worte != "" || len(b.mehrere) != 2 {
		t.Fatalf("Feld %q %q, mehrere %v", b.bearbeite, b.worte, b.mehrere)
	}
	if h := l.e.bibliothekHinweis(); !strings.Contains(h, "2 captures") {
		t.Errorf("Hinweis %q", h)
	}
	l.tippe("neu, -ALT")
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	for _, i := range []int{0, 2} {
		if got := b.r.Eintraege()[i].Schlagworte; !slices.Equal(got, []string{"neu"}) {
			t.Errorf("Stelle %d: %q", i, got)
		}
	}
	if got := b.r.Eintraege()[1].Schlagworte; len(got) != 0 {
		t.Errorf("nicht markierte Stelle 1: %q", got)
	}
	if !strings.Contains(l.e.meldung.Text, "2 captures") || l.e.meldung.Fehler {
		t.Errorf("Meldung %+v", l.e.meldung)
	}
	if b.bearbeite != "" || b.mehrere != nil {
		t.Errorf("Feld bleibt: %q %v", b.bearbeite, b.mehrere)
	}

	// Mit der offenen (Stelle 1) markiert: sie bleibt ausgenommen.
	l.klickMit(l.bibKachel(1), key.ModShortcut)
	b.r.SetzeFokus(1)
	l.taste(key.NameF2, 0)
	if len(b.mehrere) != 2 || slices.Contains(b.mehrere, l.rel(1)) || !b.mehrereOffen {
		t.Fatalf("mehrere %v, offen %v", b.mehrere, b.mehrereOffen)
	}
	l.tippe("x")
	l.taste(key.NameEscape, 0) // Esc vergisst die Menge
	if b.bearbeite != "" || b.mehrere != nil {
		t.Errorf("Esc: %q %v", b.bearbeite, b.mehrere)
	}
	l.taste(key.NameF2, 0)
	l.tippe("x")
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	if got := b.r.Eintraege()[1].Schlagworte; len(got) != 0 {
		t.Errorf("offene geändert: %q", got)
	}
	if got := b.r.Eintraege()[0].Schlagworte; !slices.Equal(got, []string{"neu", "x"}) {
		t.Errorf("Stelle 0: %q", got)
	}
	if !strings.Contains(l.e.meldung.Text, "left out") {
		t.Errorf("Meldung ohne Hinweis auf die offene: %q", l.e.meldung.Text)
	}
}

// Fehlt eine markierte Datei inzwischen, meldet die Arbeit „1 of 2“ als Fehler; nur die offene markiert (mit einer
// weiteren, die dann die einzige ist) öffnet kein Feld.
func TestBibliothekSchlagworteMehrereTeilfehler(t *testing.T) {
	l := bibLauf(t, 3)
	b := &l.e.bibl
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	if err := os.Remove(l.pfade[0]); err != nil {
		t.Fatal(err)
	}
	l.tippe("y")
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	if !strings.Contains(l.e.meldung.Text, "1 of 2") || !l.e.meldung.Fehler {
		t.Errorf("Meldung %+v", l.e.meldung)
	}
	if l.e.bibSchlagworteMehrereBeginnen(1, []string{l.rel(1)}) || !strings.Contains(l.e.meldung.Text, "open capture") {
		t.Errorf("nur die offene: Meldung %q", l.e.meldung.Text)
	}
}
