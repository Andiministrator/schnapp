// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"os"
	"slices"
	"strings"
	"testing"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/library"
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

func worteIn(t *testing.T, l *leistenLauf, rel string) []string {
	t.Helper()
	for _, e := range l.e.bibl.r.Eintraege() {
		if e.Pfad == rel {
			return e.Schlagworte
		}
	}
	t.Fatalf("%s fehlt in der Liste", rel)
	return nil
}

// F-1141 (Prüfung 29.11. K-1): Die Liste der Ansicht verliert eine markierte Aufnahme, während das Feld offen ist (Neulesen).
func TestSchlagworteMehrereListeSchrumpft(t *testing.T) {
	l := bibLauf(t, 3)
	b := &l.e.bibl
	l.taste(key.NameLeftArrow, 0)
	l.taste(key.NameF2, 0)
	l.tippe("alt")
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	rel0 := l.rel(0)
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	var ohne []library.Eintrag
	for _, e := range b.r.Eintraege() {
		if e.Pfad != rel0 {
			ohne = append(ohne, e)
		}
	}
	b.r.Setze(ohne) // wie bibliothekAbholen nach einem Neulesen
	l.tippe("neu")
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	// Nicht mehr gezeigt: unberührt, die Eingabe ersetzt nichts.
	if got, _ := l.e.bib.Bibliothek.Suchen(library.Anfrage{}); !slices.ContainsFunc(got, func(e library.Eintrag) bool {
		return e.Pfad == rel0 && slices.Equal(e.Schlagworte, []string{"alt"})
	}) {
		t.Errorf("Stelle 0 nach Hinzufügen nicht unberührt: %v", got)
	}
}

// F-1141 (K-2): Ein anderes Fenster hat inzwischen ein Schlagwort gesetzt; die Liste der Ansicht ist veraltet.
func TestSchlagworteMehrereAmDateistand(t *testing.T) {
	l := bibLauf(t, 3)
	b := &l.e.bibl
	rel0 := l.rel(0)
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	if _, err := l.e.bib.Bibliothek.SetzeSchlagworte(rel0, []string{"fremd"}); err != nil {
		t.Fatal(err)
	}
	l.tippe("neu")
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	if got := worteIn(t, l, rel0); !slices.Equal(got, []string{"fremd", "neu"}) {
		t.Errorf("Stelle 0: %q, das fremde Schlagwort ist weg", got)
	}
}

// F-1141 (K-4): Klick ohne Umschalter auf die Kachel mit dem Feld hebt die Markierung auf, das Feld gilt weiter allen.
func TestSchlagworteMehrereNurNochMarkierte(t *testing.T) {
	l := bibLauf(t, 3)
	b := &l.e.bibl
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	l.klickMit(l.bibKachel(2), 0)
	l.tippe("z")
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	if b.r.Markierung().Anzahl() == 0 && len(worteIn(t, l, l.rel(0))) != 0 {
		t.Errorf("nicht mehr markierte Stelle 0 bekam %q", worteIn(t, l, l.rel(0)))
	}
}

// K-6: Eine Eingabe ohne Wirkung schreibt nichts und meldet „No keywords changed.“
func TestSchlagworteMehrereOhneAenderung(t *testing.T) {
	l := bibLauf(t, 3)
	b := &l.e.bibl
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	l.tippe("-gibtsnicht")
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	if !strings.Contains(l.e.meldung.Text, "No keywords changed") || l.e.meldung.Fehler {
		t.Errorf("Meldung %+v", l.e.meldung)
	}
}
