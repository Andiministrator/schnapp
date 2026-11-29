// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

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
	if ohne := l.e.bibOhneOffene(b.mehrere); len(ohne) != 2 || slices.Contains(ohne, l.rel(1)) {
		t.Fatalf("mehrere %v, ohne offene %v", b.mehrere, ohne)
	}
	if h := l.e.bibliothekHinweis(); !strings.Contains(h, "2 captures") {
		t.Errorf("Hinweis zählt die offene mit: %q", h)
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

// F-1150 V-3 (ersetzt K-4): Ein Klick ohne Umschalter auf die Kachel mit dem Feld (auch ins Feld) lässt die Markierung
// stehen, schließt das Feld nicht und öffnet auch als Doppelklick nicht; Enter gilt weiter allen.
func TestSchlagworteMehrereKlickInsFeld(t *testing.T) {
	l := bibLauf(t, 3)
	b := &l.e.bibl
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(0)
	l.taste(key.NameF2, 0)
	if b.bearbeite != l.rel(0) {
		t.Fatalf("Feld an %q", b.bearbeite)
	}
	b.r.SetzeFokus(1)
	l.bibDruck(mitte(b.feldRahmen), time.Second)
	l.bibDruck(l.bibKachel(0), time.Second+50*time.Millisecond) // zweiter Druck = Doppelklick-Zeit
	if b.r.Markierung().Anzahl() != 2 || b.bearbeite != l.rel(0) || len(b.mehrere) != 2 {
		t.Fatalf("Markierung %d, Feld %q, mehrere %v", b.r.Markierung().Anzahl(), b.bearbeite, b.mehrere)
	}
	if b.r.Fokus() != 0 {
		t.Errorf("Fokus %d, erwartet die Kachel mit dem Feld", b.r.Fokus())
	}
	l.tippe("z")
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	if l.e.pfad() != l.pfade[1] {
		t.Errorf("Doppelklick hat %q geöffnet", l.e.pfad())
	}
	for _, i := range []int{0, 2} {
		if got := worteIn(t, l, l.rel(i)); !slices.Equal(got, []string{"z"}) {
			t.Errorf("Stelle %d: %q", i, got)
		}
	}
}

// F-1150 V-5.2: Welche Aufnahme offen und damit ausgenommen ist, gilt beim Enter, nicht beim Öffnen des Felds.
func TestSchlagworteMehrereOffeneBeimEnter(t *testing.T) {
	l := bibLauf(t, 3)
	b := &l.e.bibl
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	b.r.SetzeAktuell(l.rel(2)) // inzwischen ist Stelle 2 die offene
	if h := l.e.bibliothekHinweis(); !strings.Contains(h, "1 capture:") {
		t.Errorf("Hinweis %q", h)
	}
	l.tippe("neu")
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	if got := worteIn(t, l, l.rel(2)); len(got) != 0 {
		t.Errorf("jetzt offene geändert: %q", got)
	}
	if got := worteIn(t, l, l.rel(0)); !slices.Equal(got, []string{"neu"}) {
		t.Errorf("Stelle 0: %q", got)
	}
	if !strings.Contains(l.e.meldung.Text, "1 capture.") || !strings.Contains(l.e.meldung.Text, "left out") {
		t.Errorf("Meldung %q", l.e.meldung.Text)
	}
	// Ist beim Enter nur noch die offene übrig, wird nichts geschrieben und das Feld schließt mit Meldung.
	l.klickMit(l.bibKachel(0), key.ModShortcut) // Stelle 0 abwählen, 2 bleibt markiert
	if b.r.Markierung().Anzahl() != 1 {
		t.Fatalf("Markierung %d", b.r.Markierung().Anzahl())
	}
	b.r.SetzeAktuell("")
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	b.r.SetzeFokus(0)
	l.taste(key.NameF2, 0)
	b.r.SetzeAktuell(l.rel(2))
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.tippe("x")
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	if b.bearbeite != "" || !strings.Contains(l.e.meldung.Text, "open capture cannot be changed") {
		t.Errorf("Feld %q, Meldung %q", b.bearbeite, l.e.meldung.Text)
	}
	if got := worteIn(t, l, l.rel(2)); len(got) != 0 {
		t.Errorf("offene geändert: %q", got)
	}
}

// F-1150 VX4: Ist beim Enter keine der gemerkten mehr markiert, wird nichts geschrieben und die Meldung sagt es.
func TestSchlagworteMehrereMarkierungWeg(t *testing.T) {
	l := bibLauf(t, 3)
	b := &l.e.bibl
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	b.r.Markierung().Leere()
	l.tippe("neu")
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	if !strings.Contains(l.e.meldung.Text, "selection changed") || b.bearbeite != "" || b.mehrere != nil {
		t.Errorf("Meldung %q, Feld %q %v", l.e.meldung.Text, b.bearbeite, b.mehrere)
	}
	for _, i := range []int{0, 2} {
		if got := worteIn(t, l, l.rel(i)); len(got) != 0 {
			t.Errorf("Stelle %d geändert: %q", i, got)
		}
	}
}

// F-1150 VX2/VX3: Meldet die Bibliothek nach dem Schreiben ErrIndex, zählt die Aufnahme als gespeichert (kein Fehler)
// und der Abgleich wird angefordert.
func TestSchlagworteMehrereErrIndex(t *testing.T) {
	l := bibLauf(t, 3)
	b := &l.e.bibl
	altUm := l.e.bib.UmDatei
	l.e.bib.UmDatei = func(pfad string, f func() error) error {
		if err := f(); err != nil {
			return err
		}
		return fmt.Errorf("library: %w: Sperre", library.ErrIndex)
	}
	t.Cleanup(func() { l.e.bib.UmDatei = altUm })
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	l.tippe("neu")
	l.taste(key.NameReturn, 0)
	l.warte(func() bool {
		return !b.arbeitLaeuft && b.bearbeite == "" && strings.Contains(l.e.meldung.Text, "saved")
	})
	if !strings.Contains(l.e.meldung.Text, "Keywords saved for 2 captures.") || l.e.meldung.Fehler {
		t.Errorf("Meldung %+v", l.e.meldung)
	}
	l.bibRuhig()
}

// F-1150 VX3/VX6/V-5.1: Die Schlussmeldung zählt neu geschriebene, unveränderte und gescheiterte getrennt; den Abgleich
// fordert sie nur nach ErrIndex oder einem Fehler an.
func TestSchlagworteMehrereFertigZaehlt(t *testing.T) {
	l := bibLauf(t, 3)
	l.bibRuhig()
	rels := []string{"a", "b", "c", "d", "e", "f"}
	for _, f := range []struct {
		name             string
		a                bibArbeit
		soll, nicht      []string
		fehler, abgleich bool
	}{
		{"teils", bibArbeit{anzahl: 3, unveraendert: 2, fehlgeschlagen: 1, err: errors.New("Platte voll")},
			[]string{"Keywords saved for 3 captures.", "Could not save keywords for 1 of 6 captures"}, []string{"Stopped"}, true, true},
		{"nur unverändert und gescheitert", bibArbeit{unveraendert: 5, fehlgeschlagen: 1, err: errors.New("x")},
			[]string{"Could not save keywords for 1 of 6"}, []string{"saved for", "No keywords changed"}, true, true},
		{"alles gut", bibArbeit{anzahl: 4, unveraendert: 2}, []string{"Keywords saved for 4 captures."},
			[]string{"of 6", "No keywords"}, false, false},
		{"nichts", bibArbeit{unveraendert: 6}, []string{"No keywords changed."}, []string{"saved for"}, false, false},
		{"index", bibArbeit{anzahl: 6, index: true}, []string{"Keywords saved for 6 captures."}, nil, false, true},
		{"abgebrochen", bibArbeit{anzahl: 1, unveraendert: 1, fehlgeschlagen: 1, err: errors.New("x"), abgebrochen: true},
			[]string{"Stopped after 3 of 6", "Keywords saved for 1 capture.", "Could not save keywords for 1 of 6"},
			[]string{"No keywords"}, true, true},
	} {
		l.e.unten.abgleich, l.e.bibl.abgleich = false, false
		f.a.worteMehrere, f.a.rels = true, rels
		l.e.schlagworteMehrereFertig(f.a)
		for _, s := range f.soll {
			if !strings.Contains(l.e.meldung.Text, s) {
				t.Errorf("%s: %q fehlt in %q", f.name, s, l.e.meldung.Text)
			}
		}
		for _, s := range f.nicht {
			if strings.Contains(l.e.meldung.Text, s) {
				t.Errorf("%s: %q steht in %q", f.name, s, l.e.meldung.Text)
			}
		}
		if l.e.meldung.Fehler != f.fehler || l.e.bibl.abgleich != f.abgleich || l.e.unten.abgleich != f.abgleich {
			t.Errorf("%s: Fehler %v, Abgleich %v/%v", f.name, l.e.meldung.Fehler, l.e.bibl.abgleich, l.e.unten.abgleich)
		}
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
