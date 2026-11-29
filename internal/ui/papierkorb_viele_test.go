// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"fmt"
	"image"
	"os"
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
	jetzt := time.Date(2026, 11, 24, 18, 0, 0, 0, time.UTC)
	altUhr := leisteUhr
	leisteUhr = func() time.Time { return jetzt }
	t.Cleanup(func() { leisteUhr = altUhr })
	weiter := func() { jetzt = jetzt.Add(papierkorbBestaetigtSperre) }
	if l.e.papierkorbBestaetigt([]string{rel(2), rel(3)}) {
		t.Fatal("ohne Rückfrage")
	}
	weiter()
	if l.e.papierkorbBestaetigt([]string{rel(0), rel(3)}) {
		t.Error("andere Menge bestätigt")
	}
	if l.e.papierkorbBestaetigt([]string{rel(0), rel(3)}) {
		t.Error("in der Sperre bestätigt (Tastenwiederholung, Kritik #373a K-1)")
	}
	weiter()
	if !l.e.papierkorbBestaetigt([]string{rel(0), rel(3)}) {
		t.Error("gleiche Menge nicht bestätigt")
	}
	if l.e.papierkorbBestaetigt([]string{rel(0), rel(3)}) {
		t.Error("die Bestätigung gilt nur einmal")
	}
	if !l.e.papierkorbBestaetigt([]string{rel(3)}) {
		t.Error("unter der Schwelle gefragt")
	}
	// Nach der Frist bestätigt dieselbe Menge nicht mehr, auch ohne Bild dazwischen (PV8).
	if l.e.papierkorbBestaetigt([]string{rel(1), rel(2)}) {
		t.Fatal("ohne Rückfrage")
	}
	jetzt = jetzt.Add(papierkorbBestaetigtFrist + time.Second)
	if l.e.papierkorbBestaetigt([]string{rel(1), rel(2)}) {
		t.Error("nach der Frist bestätigt")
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

// Kritik #373a K-1, K-2: Entf gehalten (Wiederholung ohne Pause) bestätigt nicht; die Rückfrage hält gegen späte
// Meldungen und wird nach der Frist abgeräumt.
func TestPapierkorbRueckfrageSperreUndAblauf(t *testing.T) {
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
	for range 5 { // gehaltene Taste
		l.taste(key.NameDeleteForward, 0)
		jetzt = jetzt.Add(100 * time.Millisecond)
	}
	l.ruhig()
	nochDa(t, l.pfade...)
	frage := l.e.meldung.Text
	if !strings.Contains(frage, "Move 2 captures") {
		t.Fatalf("Rückfrage %q", frage)
	}
	l.e.meldeNebenbei("späte Antwort", false)
	if l.e.meldung.Text != frage {
		t.Errorf("Rückfrage verdrängt: %q", l.e.meldung.Text)
	}
	jetzt = jetzt.Add(papierkorbBestaetigtFrist)
	l.setle()
	if !strings.Contains(l.e.meldung.Text, "Nothing was moved") || l.e.bibl.rueckfrage.rels != nil {
		t.Errorf("nach der Frist: %q, Rückfrage %v", l.e.meldung.Text, l.e.bibl.rueckfrage.rels)
	}
	l.taste(key.NameDeleteForward, 0) // fragt neu
	l.ruhig()
	nochDa(t, l.pfade...)
}

// Kritik #373a K-5: Läuft ein Aufruf des Dateimanagers schon, startet keiner und die Grenz-Meldung bleibt aus.
func TestDateimanagerGrenzeNurBeiStart(t *testing.T) {
	alt := dateimanagerGrenze
	dateimanagerGrenze = 2
	t.Cleanup(func() { dateimanagerGrenze = alt })
	mitDateimanager(t, nil)
	l := neuerLeistenLauf(t, image.Pt(1200, 800), 4)
	for _, i := range []int{0, 2, 3} {
		l.klickMit(l.kachel(i), key.ModShortcut)
	}
	l.rechtsklick(l.kachel(2))
	// Der Eintrag ist grau, solange ein Aufruf läuft; die Handlung selbst prüft es noch einmal (der Aufruf kann zwischen
	// Zeichnen und Klick beginnen).
	l.e.dateimanager.laeuft = true
	l.e.vorschauWirkung(aktVorschauZeigen)(l.gtx())
	if strings.Contains(l.e.meldung.Text, "first 2") {
		t.Errorf("Meldung ohne Start: %q", l.e.meldung.Text)
	}
	l.e.dateimanager.laeuft = false
}

// F-1143 (Verify 93b8d9d V-1): Entf länger als die Sperre gehalten (Tastenwiederholung alle 100 ms, 1,5 s lang).
func TestPapierkorbRueckfrageGehalteneTaste(t *testing.T) {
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
	for range 15 {
		l.taste(key.NameDeleteForward, 0)
		jetzt = jetzt.Add(100 * time.Millisecond)
	}
	l.ruhig()
	weg := 0
	for _, p := range l.pfade {
		if _, err := os.Stat(p); err != nil {
			weg++
		}
	}
	if weg != 0 {
		t.Errorf("gehaltene Taste hat nach der Sperre bestätigt: %d Aufnahmen im Papierkorb", weg)
	}
}

// F-1144 (V-2): Rückfrage steht, dann wird die Leiste ausgeschaltet; die Frist läuft ab.
func TestPapierkorbRueckfrageAblaufOhneLeiste(t *testing.T) {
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
	frage := l.e.meldung.Text
	k.an = false // wie Ansicht → „Recent captures“ aus
	l.setle()
	jetzt = jetzt.Add(papierkorbBestaetigtFrist + time.Minute)
	l.setle()
	l.setle()
	l.e.meldeNebenbei("Copied to clipboard", false)
	if l.e.meldung.Text == frage {
		t.Errorf("abgelaufene Rückfrage steht und hält weiter, späte Meldung verschluckt: %q", l.e.meldung.Text)
	}
}
