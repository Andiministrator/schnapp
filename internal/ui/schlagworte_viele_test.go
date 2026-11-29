// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"gioui.org/io/key"
	"gioui.org/io/pointer"
)

// F-1142: Schlagworte für viele schreiben jede Arbeitsdatei neu. Ab schlagworteRueckfrageAb fragt Enter erst nach (zweites
// Enter nach der Sperre, innerhalb der Frist, gleiche Menge und Eingabe); Esc hält eine laufende Arbeit zwischen zwei
// Aufnahmen an, die Meldung nennt den Zwischenstand. Mutanten SV1 bis SV20 in scripts/mutanten/schlagworte-mehrere.json.

func mitWorteSchwelle(t *testing.T, n int) {
	alt := schlagworteRueckfrageAb
	schlagworteRueckfrageAb = n
	t.Cleanup(func() { schlagworteRueckfrageAb = alt })
}

func TestSchlagworteVieleRueckfrage(t *testing.T) {
	mitWorteSchwelle(t, 2)
	l := bibLauf(t, 3)
	b := &l.e.bibl
	jetzt := time.Date(2026, 11, 24, 18, 0, 0, 0, time.UTC)
	leisteUhr = func() time.Time { return jetzt } // bibLauf stellt die Uhr am Ende zurück
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	l.tippe("neu")
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	if got := b.r.Eintraege()[0].Schlagworte; len(got) != 0 {
		t.Fatalf("ohne Bestätigung geschrieben: %q", got)
	}
	if !strings.Contains(l.e.meldung.Text, "Change the keywords of 2 captures") || l.e.meldungHaelt != haltRueckfrage {
		t.Fatalf("Rückfrage %+v (hält %v)", l.e.meldung, l.e.meldungHaelt)
	}
	if b.bearbeite == "" || b.worte != "neu" {
		t.Fatalf("Feld nach der Rückfrage zu: %q %q", b.bearbeite, b.worte)
	}
	// Enter in der Sperre (Tastenwiederholung) bestätigt nicht.
	jetzt = jetzt.Add(300 * time.Millisecond)
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	if got := b.r.Eintraege()[0].Schlagworte; len(got) != 0 {
		t.Fatalf("in der Sperre bestätigt: %q", got)
	}
	// Eine geänderte Eingabe fragt neu.
	jetzt = jetzt.Add(time.Second)
	l.tippe("x")
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	if got := b.r.Eintraege()[0].Schlagworte; len(got) != 0 || b.rueckfrage.eingabe != "neux" {
		t.Fatalf("geänderte Eingabe ohne neue Rückfrage: %q, %q", got, b.rueckfrage.eingabe)
	}
	// Nach der Sperre, innerhalb der Frist: bestätigt.
	jetzt = jetzt.Add(time.Second)
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	for _, i := range []int{0, 2} {
		if got := b.r.Eintraege()[i].Schlagworte; !slices.Equal(got, []string{"neux"}) {
			t.Errorf("Stelle %d: %q", i, got)
		}
	}
	// Nach der Frist: nichts geschrieben, die Fußzeile sagt es.
	l.taste(key.NameF2, 0)
	l.tippe("spaet")
	l.taste(key.NameReturn, 0)
	jetzt = jetzt.Add(11 * time.Second)
	l.bild()
	if !strings.Contains(l.e.meldung.Text, "Not confirmed; no keywords were changed") || l.e.meldungHaelt == haltRueckfrage {
		t.Errorf("nach der Frist: %+v", l.e.meldung)
	}
	if got := b.r.Eintraege()[0].Schlagworte; !slices.Equal(got, []string{"neux"}) {
		t.Errorf("nach der Frist geschrieben: %q", got)
	}
	// Esc im Feld vergisst auch die Rückfrage.
	l.taste(key.NameReturn, 0)
	l.taste(key.NameEscape, 0)
	if b.rueckfrage.rels != nil {
		t.Errorf("Rückfrage nach Esc: %v", b.rueckfrage.rels)
	}
}

func TestSchlagworteVieleEscHaeltAn(t *testing.T) {
	l := bibLauf(t, 3)
	b := &l.e.bibl
	tor := make(chan struct{}, 4)
	aufrufe := make(chan string, 4)
	altUm := l.e.bib.UmDatei
	l.e.bib.UmDatei = func(pfad string, f func() error) error {
		aufrufe <- pfad
		<-tor
		return f()
	}
	t.Cleanup(func() { l.e.bib.UmDatei = altUm })
	mitWorteSchwelle(t, 2)
	jetzt := time.Date(2026, 11, 24, 18, 0, 0, 0, time.UTC)
	leisteUhr = func() time.Time { return jetzt }
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	l.tippe("neu")
	l.taste(key.NameReturn, 0)
	jetzt = jetzt.Add(time.Second)
	l.taste(key.NameReturn, 0)
	if !strings.Contains(l.e.meldung.Text, "Press Esc to stop") {
		t.Errorf("Startmeldung %+v", l.e.meldung)
	}
	<-aufrufe // die erste Aufnahme wartet am Tor
	l.taste(key.NameEscape, 0)
	if !strings.Contains(l.e.meldung.Text, "Stopping") || !b.offen {
		t.Errorf("Esc während der Arbeit: %+v, Ansicht offen %v", l.e.meldung, b.offen)
	}
	tor <- struct{}{}
	l.bibRuhig()
	if !strings.Contains(l.e.meldung.Text, "Stopped after 1 of 2") || !strings.Contains(l.e.meldung.Text, "saved for 1 capture") || l.e.meldung.Fehler {
		t.Errorf("Meldung %+v", l.e.meldung)
	}
	select {
	case p := <-aufrufe:
		t.Errorf("nach Esc noch geschrieben: %s", p)
	default:
	}
	if b.abbruch != nil {
		t.Error("Abbruch-Merker bleibt")
	}
	if got := b.r.Eintraege()[2].Schlagworte; len(got) != 0 {
		t.Errorf("zweite trotz Esc geändert: %q", got)
	}
}

// schlagworteViele startet Schlagworte für die Stellen 0 und 2 (Schwelle 2) und hält die Arbeit am Tor in UmDatei an.
// fehlerErste: die erste Aufnahme scheitert.
func schlagworteViele(t *testing.T, fehlerErste bool) (l *leistenLauf, tor chan struct{}, aufrufe chan string, jetzt *time.Time) {
	t.Helper()
	l = bibLauf(t, 3)
	b := &l.e.bibl
	tor, aufrufe = make(chan struct{}, 4), make(chan string, 4)
	altUm := l.e.bib.UmDatei
	erste := true
	l.e.bib.UmDatei = func(pfad string, f func() error) error {
		aufrufe <- pfad
		<-tor
		if fehlerErste && erste {
			erste = false
			return errors.New("Platte voll")
		}
		return f()
	}
	t.Cleanup(func() { l.e.bib.UmDatei = altUm })
	mitWorteSchwelle(t, 2)
	z := time.Date(2026, 11, 24, 18, 0, 0, 0, time.UTC)
	jetzt = &z
	leisteUhr = func() time.Time { return *jetzt }
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	l.tippe("neu")
	l.taste(key.NameReturn, 0)
	*jetzt = jetzt.Add(time.Second)
	l.taste(key.NameReturn, 0)
	<-aufrufe // die erste Aufnahme wartet am Tor
	return l, tor, aufrufe, jetzt
}

// Kritik F-1142 Befund 1: Während der Arbeit schließt die Ansicht nicht (Esc hält nur dort an).
func TestSchlagworteVieleAnsichtBleibtOffen(t *testing.T) {
	l, tor, _, _ := schlagworteViele(t, false)
	l.taste("L", key.ModShortcut|key.ModShift)
	if !l.e.bibl.offen || !strings.Contains(l.e.meldung.Text, "still being saved") {
		t.Errorf("Ansicht offen %v, Meldung %+v", l.e.bibl.offen, l.e.meldung)
	}
	tor <- struct{}{}
	tor <- struct{}{}
	l.bibRuhig()
}

// Kritik F-1142 Befund 2: Schließen des Fensters hält die Arbeit nach der laufenden Aufnahme an.
func TestSchlagworteVieleFensterHaeltAn(t *testing.T) {
	l, tor, aufrufe, _ := schlagworteViele(t, false)
	ab := l.e.bibl.abbruch
	fertig := make(chan struct{})
	go func() { l.e.bibliothekArbeitAbwarten(10 * time.Second); close(fertig) }()
	l.warte(func() bool { return ab.Load() })
	tor <- struct{}{}
	<-fertig
	select {
	case p := <-aufrufe:
		t.Errorf("nach dem Schließen noch geschrieben: %s", p)
	default:
	}
}

// Kritik F-1142 Befund 3: Scheitert eine Aufnahme vor dem Esc, sagt die Meldung „Stopped“ und nennt den Fehler.
func TestSchlagworteVieleAbbruchMitFehler(t *testing.T) {
	l, tor, _, _ := schlagworteViele(t, true)
	l.taste(key.NameEscape, 0)
	tor <- struct{}{}
	l.bibRuhig()
	if !strings.Contains(l.e.meldung.Text, "Stopped after 1 of 2") || !strings.Contains(l.e.meldung.Text, "Could not save keywords for 1 of 2") || strings.Contains(l.e.meldung.Text, "saved for") || !l.e.meldung.Fehler {
		t.Errorf("Meldung %+v", l.e.meldung)
	}
}

// Kritik F-1142 Befund 4: Ein Klick woanders schließt das Feld und vergisst die Rückfrage.
func TestSchlagworteVieleKlickVergisstRueckfrage(t *testing.T) {
	mitWorteSchwelle(t, 2)
	l := bibLauf(t, 3)
	b := &l.e.bibl
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	l.tippe("neu")
	l.taste(key.NameReturn, 0)
	if b.rueckfrage.rels == nil {
		t.Fatal("keine Rückfrage")
	}
	l.klick(l.bibKachel(1))
	if b.bearbeite != "" || b.rueckfrage.rels != nil || l.e.meldungHaelt == haltRueckfrage {
		t.Errorf("Feld %q, Rückfrage %v, hält %v", b.bearbeite, b.rueckfrage.rels, l.e.meldungHaelt)
	}
}

// Kritik F-1142 Befund 5: Gehaltenes Enter bestätigt nicht (die Sperre beginnt bei jeder Wiederholung neu).
func TestSchlagworteVieleGehaltenesEnter(t *testing.T) {
	mitWorteSchwelle(t, 2)
	l := bibLauf(t, 3)
	b := &l.e.bibl
	jetzt := time.Date(2026, 11, 24, 18, 0, 0, 0, time.UTC)
	leisteUhr = func() time.Time { return jetzt }
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	l.tippe("neu")
	l.taste(key.NameReturn, 0)
	for range 3 {
		jetzt = jetzt.Add(300 * time.Millisecond)
		l.taste(key.NameReturn, 0)
	}
	l.bibRuhig()
	if got := b.r.Eintraege()[0].Schlagworte; len(got) != 0 {
		t.Fatalf("gehaltenes Enter bestätigt: %q", got)
	}
	jetzt = jetzt.Add(time.Second)
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	if got := b.r.Eintraege()[0].Schlagworte; !slices.Equal(got, []string{"neu"}) {
		t.Errorf("nach der Ruhe nicht bestätigt: %q", got)
	}
}

// Kritik F-1142 Befund 5: Die Rückfragen von Papierkorb und Schlagworten bestätigen einander nicht.
func TestRueckfragenBestaetigenEinanderNicht(t *testing.T) {
	mitWorteSchwelle(t, 2)
	mitSchwelle(t, 2)
	l := bibLauf(t, 3)
	b := &l.e.bibl
	jetzt := time.Date(2026, 11, 24, 18, 0, 0, 0, time.UTC)
	leisteUhr = func() time.Time { return jetzt }
	rels := []string{l.rel(0), l.rel(2)}
	if l.e.schlagworteBestaetigt(rels, "") {
		t.Fatal("Schlagworte ohne Rückfrage")
	}
	jetzt = jetzt.Add(time.Second)
	if l.e.papierkorbBestaetigt(rels) || b.rueckfrage.worte {
		t.Error("Schlagwort-Rückfrage bestätigt den Papierkorb")
	}
	jetzt = jetzt.Add(time.Second)
	if l.e.schlagworteBestaetigt(rels, "") || !b.rueckfrage.worte {
		t.Error("Papierkorb-Rückfrage bestätigt die Schlagworte")
	}
	l.e.rueckfrageVergessen()
}

// rueckfrageOffen öffnet das Feld für die Stellen 0 und 2 und stellt die Rückfrage (Schwelle 2).
func rueckfrageOffen(t *testing.T) *leistenLauf {
	t.Helper()
	mitWorteSchwelle(t, 2)
	l := bibLauf(t, 3)
	b := &l.e.bibl
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	l.tippe("neu")
	l.taste(key.NameReturn, 0)
	if b.rueckfrage.rels == nil || l.e.meldungHaelt != haltRueckfrage {
		t.Fatal("keine Rückfrage")
	}
	return l
}

func rueckfrageWeg(t *testing.T, l *leistenLauf, weg string) {
	t.Helper()
	if b := &l.e.bibl; b.bearbeite != "" || b.rueckfrage.rels != nil || l.e.meldungHaelt == haltRueckfrage {
		t.Errorf("%s: Feld %q, Rückfrage %v, hält %v", weg, b.bearbeite, b.rueckfrage.rels, l.e.meldungHaelt)
	}
}

// Sitzungs-QA 29.11. B-1/B-2: Auch Schließen der Ansicht, Neulesen ohne die bearbeitete Aufnahme, Rechtsklick und das
// Menü „Search by keyword“ schließen das Feld über feldSchliessen und vergessen die Rückfrage.
func TestSchlagworteVieleRueckfrageAndereWege(t *testing.T) {
	t.Run("Ansicht schließen", func(t *testing.T) {
		l := rueckfrageOffen(t)
		l.taste("L", key.ModShortcut|key.ModShift)
		rueckfrageWeg(t, l, "Strg+Umschalt+L")
	})
	t.Run("Neulesen", func(t *testing.T) {
		l := rueckfrageOffen(t)
		if _, err := l.b.InPapierkorb(l.rel(2), time.Now()); err != nil { // die bearbeitete Aufnahme verschwindet
			t.Fatal(err)
		}
		l.e.bibliothekNeuLesen()
		l.bibRuhig()
		rueckfrageWeg(t, l, "Neulesen")
	})
	t.Run("Rechtsklick", func(t *testing.T) {
		l := rueckfrageOffen(t)
		p := l.bibKachel(1)
		l.maus(pointer.Move, p, 0)
		l.maus(pointer.Press, p, pointer.ButtonSecondary)
		l.maus(pointer.Release, p, 0)
		l.setle()
		rueckfrageWeg(t, l, "Rechtsklick")
	})
	t.Run("Menü Suche", func(t *testing.T) {
		l := rueckfrageOffen(t)
		l.e.wirkung(aktBibSuchen)(l.gtx())
		rueckfrageWeg(t, l, "Search by keyword")
		if l.e.bibl.ziel != bibZielSuche {
			t.Errorf("Ziel %v", l.e.bibl.ziel)
		}
	})
}
