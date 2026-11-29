// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/library"
)

// Karte #373 Teil a (ADR-0036 Zusatz Karte #373): Papierkorb vieler mit einem Index-Schritt (F-889), Rückfrage ab
// einer Schwelle, Obergrenze für „Im Dateimanager zeigen“, Zweig ErrIndex getestet (F-899).

// mitSchwelle setzt die Schwelle der Rückfrage für den Test.
func mitSchwelle(t *testing.T, n int) {
	alt := papierkorbRueckfrageAb
	papierkorbRueckfrageAb = n
	t.Cleanup(func() { papierkorbRueckfrageAb = alt })
}

// F-899: Meldet die Bibliothek nach dem Verschieben ErrIndex, zählt die Arbeit alle als verschoben (keine
// Fehlermeldung) und fordert den Abgleich an.
func TestPapierkorbMehrereIndexfehler(t *testing.T) {
	l := neuerLeistenLauf(t, image.Pt(1200, 800), 4)
	k := &l.e.unten
	alt := papierkorbMehrereFn
	papierkorbMehrereFn = func(b *library.Bibliothek, rels []string, jetzt time.Time) ([]error, error) {
		f, _ := alt(b, rels, jetzt)
		return f, fmt.Errorf("library: %w: Sperre", library.ErrIndex)
	}
	t.Cleanup(func() { papierkorbMehrereFn = alt })
	var abgleiche atomic.Int32 // gleicheAb läuft in der Lese-Goroutine
	altAb := gleicheAb
	gleicheAb = func(b *library.Bibliothek) { abgleiche.Add(1); altAb(b) }
	t.Cleanup(func() { gleicheAb = altAb })
	l.klickMit(l.kachel(2), key.ModShortcut)
	l.klickMit(l.kachel(3), key.ModShortcut)
	l.fokusiere(&k.knoepfe[3])
	l.taste(key.NameDeleteForward, 0)
	l.ruhig()
	imPapierkorb(t, l.pfade[2], l.pfade[3])
	if !strings.Contains(l.e.meldung.Text, "Moved 2 captures") || l.e.meldung.Fehler {
		t.Errorf("Meldung %+v", l.e.meldung)
	}
	l.warte(func() bool { return abgleiche.Load() > 0 && !k.indexLaeuft })
}

// Ab der Schwelle verlangt der Papierkorb ein zweites Auslösen mit derselben Menge innerhalb der Frist; darunter, mit
// einer anderen Menge oder nach der Frist fragt er (wieder).
func TestPapierkorbVieleRueckfrage(t *testing.T) {
	mitSchwelle(t, 2)
	l := neuerLeistenLauf(t, image.Pt(1200, 800), 4)
	k := &l.e.unten
	jetzt := time.Date(2026, 11, 24, 18, 0, 0, 0, time.UTC)
	altUhr := leisteUhr
	leisteUhr = func() time.Time { return jetzt }
	t.Cleanup(func() { leisteUhr = altUhr })
	l.klickMit(l.kachel(2), key.ModShortcut)
	l.klickMit(l.kachel(3), key.ModShortcut)
	l.fokusiere(&k.knoepfe[3])
	l.taste(key.NameDeleteForward, 0)
	l.ruhig()
	nochDa(t, l.pfade...)
	if !strings.Contains(l.e.meldung.Text, "Move 2 captures to the trash?") || l.e.meldung.Fehler {
		t.Fatalf("Rückfrage %+v", l.e.meldung)
	}
	// Nach der Frist fragt es wieder.
	jetzt = jetzt.Add(papierkorbBestaetigtFrist + time.Second)
	l.taste(key.NameDeleteForward, 0)
	l.ruhig()
	nochDa(t, l.pfade...)
	// Innerhalb der Frist bestätigt das zweite Auslösen.
	jetzt = jetzt.Add(papierkorbBestaetigtFrist - time.Second)
	l.taste(key.NameDeleteForward, 0)
	l.ruhig()
	imPapierkorb(t, l.pfade[2], l.pfade[3])
	nochDa(t, l.pfade[0], l.pfade[1])
}

func TestPapierkorbRueckfrageNurGleicheMenge(t *testing.T) {
	mitSchwelle(t, 2)
	l := neuerLeistenLauf(t, image.Pt(1200, 800), 4)
	rel := func(i int) string {
		r, ok := l.b.Relativ(l.pfade[i])
		if !ok {
			t.Fatalf("Pfad %s", l.pfade[i])
		}
		return r
	}
	if l.e.papierkorbBestaetigt([]string{rel(2), rel(3)}) {
		t.Fatal("ohne Rückfrage")
	}
	if l.e.papierkorbBestaetigt([]string{rel(0), rel(3)}) {
		t.Error("andere Menge bestätigt")
	}
	if !l.e.papierkorbBestaetigt([]string{rel(0), rel(3)}) {
		t.Error("gleiche Menge nicht bestätigt")
	}
	if l.e.papierkorbBestaetigt([]string{rel(0), rel(3)}) {
		t.Error("die Bestätigung gilt nur einmal")
	}
	if !l.e.papierkorbBestaetigt([]string{rel(3)}) {
		t.Error("unter der Schwelle gefragt")
	}
	// Gesperrt: keine Rückfrage merken, die Sperre melden.
	l.e.bibl.arbeitLaeuft = true
	if l.e.papierkorbBestaetigt([]string{rel(0), rel(3)}) || l.e.bibl.rueckfrage.rels != nil {
		t.Error("Rückfrage trotz Sperre gemerkt")
	}
	l.e.bibl.arbeitLaeuft = false
	if !strings.Contains(l.e.meldung.Text, "still working") {
		t.Errorf("Meldung %q", l.e.meldung.Text)
	}
}

// „Im Dateimanager zeigen“ übergibt höchstens dateimanagerGrenze Dateien und sagt es.
func TestDateimanagerGrenze(t *testing.T) {
	alt := dateimanagerGrenze
	dateimanagerGrenze = 2
	t.Cleanup(func() { dateimanagerGrenze = alt })
	d := mitDateimanager(t, nil)
	l := neuerLeistenLauf(t, image.Pt(1200, 800), 4)
	for _, i := range []int{0, 2, 3} {
		l.klickMit(l.kachel(i), key.ModShortcut)
	}
	l.rechtsklick(l.kachel(2))
	l.eintragKlick(aktVorschauZeigen)
	l.warte(func() bool { return l.e.dateimanagerAbholen() })
	if got := d.gerufen(); len(got) != 2 || !slices.Contains(l.pfade, got[0]) || !slices.Contains(l.pfade, got[1]) {
		t.Errorf("Dateimanager %v", got)
	}
	if !strings.Contains(l.e.meldung.Text, "first 2 of 3") {
		t.Errorf("Meldung %q", l.e.meldung.Text)
	}
}
