// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"syscall"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/fileformat"
)

// F-1154: Schlagworte geschrieben, Index gescheitert (ErrIndex) — die Indexzeile trägt die alten Schlagworte. Abgleich
// erkennt die Zeile an einem Merker des Prozesses (merkeVeraltet) oder daran, dass die Datei jünger als der Index ist,
// liest die Metadaten neu und ersetzt sie. Mutanten AV1 bis AV23 in scripts/mutanten/bibliothek-haertung.json.

// veralteteZeile legt eine Aufnahme an, schreibt Schlagworte und stellt danach den alten Index wieder her (mit ersetze
// darin), Änderungszeit des Index um versatz gegen jetzt verschoben. Liefert den relativen Pfad.
func veralteteZeile(t *testing.T, b *Bibliothek, worte []string, ersetze [2]string, versatz time.Duration) string {
	t.Helper()
	d := neuesDokument(t, 40, 30)
	e, err := b.Ablegen(d, d.Original(), fileformat.Metadaten{Erstellt: zeit("2026-11-19T12:35:12Z")})
	if err != nil {
		t.Fatal(err)
	}
	alterIndex, err := os.ReadFile(b.Orte.Index)
	if err != nil {
		t.Fatal(err)
	}
	if ersetze[0] != "" {
		alterIndex = bytes.Replace(alterIndex, []byte(ersetze[0]), []byte(ersetze[1]), 1)
	}
	if _, err := b.SetzeSchlagworte(e.Pfad, worte); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b.Orte.Index, alterIndex, 0o600); err != nil {
		t.Fatal(err)
	}
	z := time.Now().Add(versatz)
	if err := os.Chtimes(b.Orte.Index, z, z); err != nil {
		t.Fatal(err)
	}
	return e.Pfad
}

func zeile(t *testing.T, b *Bibliothek, rel string) Eintrag {
	t.Helper()
	g, err := b.lade()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range g.Eintraege {
		if e.Pfad == rel {
			return e
		}
	}
	t.Fatalf("keine Zeile für %s", rel)
	return Eintrag{}
}

// Datei jünger als der Index: Zeile neu gelesen; Erstellt aus der Datei gilt, wenn sie es trägt (Kritik #417 K417-2).
func TestAbgleichErneuertVeralteteZeile(t *testing.T) {
	b, _ := neueBibliothek(t)
	rel := veralteteZeile(t, b, []string{"neu"}, [2]string{"2026-11-19T12:35:12Z", "2026-11-18T12:35:12Z"}, -time.Hour)
	dateiZeit := time.Now().Add(-10 * time.Minute)
	if err := os.Chtimes(filepath.Join(b.Orte.Ablage, filepath.FromSlash(rel)), dateiZeit, dateiZeit); err != nil {
		t.Fatal(err)
	}
	if n, err := b.Abgleich(); err != nil || n != 0 {
		t.Fatalf("Abgleich %d, %v", n, err)
	}
	// Der geschriebene Index trägt die Zeit der jüngsten gelesenen Datei, nicht „jetzt“ (Verify #417 V-1).
	if fi, err := os.Stat(b.Orte.Index); err != nil || !fi.ModTime().Equal(dateiZeit) {
		t.Errorf("Index-Zeit %v, Soll %v (%v)", fi.ModTime(), dateiZeit, err)
	}
	if z := zeile(t, b, rel); !reflect.DeepEqual(z.Schlagworte, []string{"neu"}) || !z.Erstellt.Equal(zeit("2026-11-19T12:35:12Z")) {
		t.Errorf("Zeile nach dem Abgleich %+v", z)
	}
	// Der Index ist jetzt jünger als die Datei: kein erneutes Schreiben.
	fi, err := os.Stat(b.Orte.Index)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Abgleich(); err != nil {
		t.Fatal(err)
	}
	if fi2, _ := os.Stat(b.Orte.Index); !fi2.ModTime().Equal(fi.ModTime()) {
		t.Error("Index ohne Änderung neu geschrieben")
	}
}

// Trägt die Datei kein Erstellt, behält die Zeile ihres (sonst nähme sie die Änderungszeit des Schreibens).
func TestAbgleichBehaeltErstelltOhneAngabe(t *testing.T) {
	b, _ := neueBibliothek(t)
	d := neuesDokument(t, 40, 30)
	e, err := b.Ablegen(d, d.Original(), fileformat.Metadaten{Erstellt: zeit("2026-11-19T12:35:12Z")})
	if err != nil {
		t.Fatal(err)
	}
	pfad := filepath.Join(b.Orte.Ablage, filepath.FromSlash(e.Pfad))
	var puffer bytes.Buffer
	if err := fileformat.SchreibeArbeitsdatei(&puffer, d, d.Original(), fileformat.Metadaten{Schlagworte: []string{"neu"}}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pfad, puffer.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	vorher := time.Now().Add(-time.Hour)
	if err := os.Chtimes(b.Orte.Index, vorher, vorher); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Abgleich(); err != nil {
		t.Fatal(err)
	}
	if z := zeile(t, b, e.Pfad); !reflect.DeepEqual(z.Schlagworte, []string{"neu"}) || !z.Erstellt.Equal(zeit("2026-11-19T12:35:12Z")) {
		t.Errorf("Zeile %+v, Soll Schlagwort neu und Erstellt der Zeile", z)
	}
}

// Ist die Datei älter als der Index und nichts gemerkt, bleibt eine abweichende Zeile stehen.
func TestAbgleichLiestAeltereDateiNicht(t *testing.T) {
	b, _ := neueBibliothek(t)
	rel := veralteteZeile(t, b, []string{"neu"}, [2]string{}, time.Hour)
	if _, err := b.Abgleich(); err != nil {
		t.Fatal(err)
	}
	if z := zeile(t, b, rel); len(z.Schlagworte) != 0 {
		t.Errorf("Zeile einer älteren Datei neu gelesen: %+v", z)
	}
}

// Ändert sich die Datei zwischen dem Lesen und der Sperre, ersetzt Abgleich die Zeile nicht (wie beim Ergänzen, F-691).
func TestAbgleichErneuertNurBeiGleichemStand(t *testing.T) {
	b, _ := neueBibliothek(t)
	rel := veralteteZeile(t, b, []string{"neu"}, [2]string{}, -time.Hour)
	alt := ohneIndexzeileFn
	ohneIndexzeileFn = func(b *Bibliothek, bekannt map[string]bool) []kandidat {
		pfad := filepath.Join(b.Orte.Ablage, filepath.FromSlash(rel))
		spaeter := time.Now().Add(time.Minute)
		if err := os.Chtimes(pfad, spaeter, spaeter); err != nil {
			t.Fatal(err)
		}
		return alt(b, bekannt)
	}
	t.Cleanup(func() { ohneIndexzeileFn = alt })
	if _, err := b.Abgleich(); err != nil {
		t.Fatal(err)
	}
	if z := zeile(t, b, rel); len(z.Schlagworte) != 0 {
		t.Errorf("Zeile trotz geändertem Stand ersetzt: %+v", z)
	}
}

// Kritik #417 K417-1: Scheitert der Index für A und gelingt danach ein anderer Schreiber (B), ist der Index jünger als
// A; der Merker des Prozesses holt A trotzdem nach.
func TestAbgleichHoltGemerkteZeileNachAnderemSchreiber(t *testing.T) {
	b, _ := neueBibliothek(t)
	d := neuesDokument(t, 40, 30)
	a, err := b.Ablegen(d, d.Original(), fileformat.Metadaten{Erstellt: zeit("2026-11-19T12:35:12Z")})
	if err != nil {
		t.Fatal(err)
	}
	bb, err := b.Ablegen(d, d.Original(), fileformat.Metadaten{Erstellt: zeit("2026-11-19T12:36:12Z")})
	if err != nil {
		t.Fatal(err)
	}
	// Index nicht lesbar (ein Ordner an seiner Stelle): ErrIndex, die Datei von A ist geschrieben.
	beiseite := b.Orte.Index + ".beiseite"
	if err := os.Rename(b.Orte.Index, beiseite); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(b.Orte.Index, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := b.SetzeSchlagworte(a.Pfad, []string{"neu"}); !errors.Is(err, ErrIndex) {
		t.Fatalf("Soll ErrIndex: %v", err)
	}
	if err := os.Remove(b.Orte.Index); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(beiseite, b.Orte.Index); err != nil {
		t.Fatal(err)
	}
	if _, err := b.SetzeSchlagworte(bb.Pfad, []string{"andere"}); err != nil {
		t.Fatal(err)
	}
	if z := zeile(t, b, a.Pfad); len(z.Schlagworte) != 0 {
		t.Fatalf("Ausgangslage: Zeile von A schon aktuell %+v", z)
	}
	if _, err := b.Abgleich(); err != nil {
		t.Fatal(err)
	}
	if z := zeile(t, b, a.Pfad); !reflect.DeepEqual(z.Schlagworte, []string{"neu"}) {
		t.Errorf("Zeile von A %+v, Soll Schlagwort neu", z)
	}
	b.mu.Lock()
	n := len(b.veraltet)
	b.mu.Unlock()
	if n != 0 {
		t.Errorf("Merker nach dem Erneuern noch %d", n)
	}
}

// Kritik #417 K417-3: Ist eine Datei jünger als der Index, ihre Zeile aber richtig, stempelt Abgleich den Index, damit
// der nächste Lauf sie nicht wieder liest.
func TestAbgleichStempeltIndexBeiStimmenderZeile(t *testing.T) {
	b, _ := neueBibliothek(t)
	d := neuesDokument(t, 40, 30)
	if _, err := b.Ablegen(d, d.Original(), fileformat.Metadaten{Erstellt: zeit("2026-11-19T12:35:12Z")}); err != nil {
		t.Fatal(err)
	}
	vorher := time.Now().Add(-time.Hour)
	if err := os.Chtimes(b.Orte.Index, vorher, vorher); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Abgleich(); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(b.Orte.Index)
	if err != nil {
		t.Fatal(err)
	}
	if !fi.ModTime().After(vorher.Add(time.Minute)) {
		t.Errorf("Index nicht gestempelt: %v", fi.ModTime())
	}
}

// Ein Verweis an der Stelle einer Aufnahme wird nicht geöffnet, seine Zeile bleibt (Kritik #417 K417-4).
func TestAbgleichFolgtKeinemVerweis(t *testing.T) {
	b, heim := neueBibliothek(t)
	rel := veralteteZeile(t, b, []string{"neu"}, [2]string{}, -time.Hour)
	pfad := filepath.Join(b.Orte.Ablage, filepath.FromSlash(rel))
	ziel := filepath.Join(heim, "woanders.png")
	if err := os.Rename(pfad, ziel); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(ziel, pfad); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Abgleich(); err != nil {
		t.Fatal(err)
	}
	if z := zeile(t, b, rel); len(z.Schlagworte) != 0 {
		t.Errorf("Verweis gefolgt: %+v", z)
	}
}

// gleicherEintrag: jede Abweichung zählt, auch gleich viele andere Schlagworte (Kritik #417 K417-4).
func TestGleicherEintrag(t *testing.T) {
	basis := Eintrag{Pfad: "a.png", Erstellt: zeit("2026-11-19T12:35:12Z"), Breite: 4, Hoehe: 3,
		Schlagworte: []string{"x", "y"}, Quelle: "Fenster", Bearbeitet: true}
	if !gleicherEintrag(basis, basis) {
		t.Fatal("gleich gilt nicht als gleich")
	}
	for name, aendere := range map[string]func(*Eintrag){
		"Pfad":        func(e *Eintrag) { e.Pfad = "b.png" },
		"Erstellt":    func(e *Eintrag) { e.Erstellt = e.Erstellt.Add(time.Second) },
		"Breite":      func(e *Eintrag) { e.Breite = 5 },
		"Hoehe":       func(e *Eintrag) { e.Hoehe = 5 },
		"Quelle":      func(e *Eintrag) { e.Quelle = "Bereich" },
		"Bearbeitet":  func(e *Eintrag) { e.Bearbeitet = false },
		"Anzahl":      func(e *Eintrag) { e.Schlagworte = []string{"x"} },
		"Schlagworte": func(e *Eintrag) { e.Schlagworte = []string{"x", "z"} },
	} {
		e := basis
		e.Schlagworte = append([]string(nil), basis.Schlagworte...)
		aendere(&e)
		if gleicherEintrag(basis, e) {
			t.Errorf("%s: Abweichung nicht erkannt", name)
		}
	}
}

// Eine FIFO an der Stelle einer Aufnahme wird nicht geöffnet (Abgleich hinge sonst).
func TestAbgleichOeffnetKeineFIFO(t *testing.T) {
	b, _ := neueBibliothek(t)
	rel := veralteteZeile(t, b, []string{"neu"}, [2]string{}, -time.Hour)
	pfad := filepath.Join(b.Orte.Ablage, filepath.FromSlash(rel))
	if err := os.Remove(pfad); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(pfad, 0o600); err != nil {
		t.Fatal(err)
	}
	fertig := make(chan error, 1)
	go func() { _, err := b.Abgleich(); fertig <- err }()
	select {
	case err := <-fertig:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		// Den Leser freigeben, damit der Test endet.
		if f, err := os.OpenFile(pfad, os.O_WRONLY, 0); err == nil {
			_ = f.Close()
		}
		t.Fatal("Abgleich hängt an einer FIFO")
	}
}

// Speichern mit gescheitertem Index merkt den Pfad; ein gelungenes Ersetzen streicht den Merker.
func TestMerkerSpeichernUndErsetzen(t *testing.T) {
	b, _ := neueBibliothek(t)
	d := neuesDokument(t, 40, 30)
	e, err := b.Ablegen(d, d.Original(), fileformat.Metadaten{Erstellt: zeit("2026-11-19T12:35:12Z")})
	if err != nil {
		t.Fatal(err)
	}
	stand, err := StandVon(filepath.Join(b.Orte.Ablage, filepath.FromSlash(e.Pfad)))
	if err != nil {
		t.Fatal(err)
	}
	beiseite := b.Orte.Index + ".beiseite"
	if err := os.Rename(b.Orte.Index, beiseite); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(b.Orte.Index, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.Speichern(e.Pfad, stand, d, d.Original()); !errors.Is(err, ErrIndex) {
		t.Fatalf("Soll ErrIndex: %v", err)
	}
	if err := os.Remove(b.Orte.Index); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(beiseite, b.Orte.Index); err != nil {
		t.Fatal(err)
	}
	b.mu.Lock()
	gemerkt := b.veraltet[e.Pfad]
	b.mu.Unlock()
	if !gemerkt {
		t.Fatal("Speichern mit ErrIndex merkt den Pfad nicht")
	}
	if _, err := b.SetzeSchlagworte(e.Pfad, []string{"x"}); err != nil {
		t.Fatal(err)
	}
	b.mu.Lock()
	gemerkt = b.veraltet[e.Pfad]
	b.mu.Unlock()
	if gemerkt {
		t.Error("Merker nach gelungenem Ersetzen nicht gestrichen")
	}
}

// Nach Änderungszeit liest ein Abgleich höchstens veraltetGrenze Dateien (Kritik #417 K417-3).
func TestAbgleichGrenzeJeLauf(t *testing.T) {
	alt := veraltetGrenze
	veraltetGrenze = 1
	t.Cleanup(func() { veraltetGrenze = alt })
	b, _ := neueBibliothek(t)
	d := neuesDokument(t, 40, 30)
	var rels []string
	for i := range 2 {
		e, err := b.Ablegen(d, d.Original(), fileformat.Metadaten{Erstellt: zeit("2026-11-19T12:35:12Z").Add(time.Duration(i) * time.Minute)})
		if err != nil {
			t.Fatal(err)
		}
		rels = append(rels, e.Pfad)
	}
	alterIndex, err := os.ReadFile(b.Orte.Index)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rels {
		if _, err := b.SetzeSchlagworte(r, []string{"neu"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(b.Orte.Index, alterIndex, 0o600); err != nil {
		t.Fatal(err)
	}
	for i, r := range rels { // verschiedene Zeiten, auch bei grober Zeitauflösung (Verify #417 V-3)
		z := time.Now().Add(time.Duration(i-3) * time.Minute)
		if err := os.Chtimes(filepath.Join(b.Orte.Ablage, filepath.FromSlash(r)), z, z); err != nil {
			t.Fatal(err)
		}
	}
	vorher := time.Now().Add(-time.Hour)
	if err := os.Chtimes(b.Orte.Index, vorher, vorher); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Abgleich(); err != nil {
		t.Fatal(err)
	}
	neu := 0
	for _, r := range rels {
		if len(zeile(t, b, r).Schlagworte) == 1 {
			neu++
		}
	}
	if neu != 1 {
		t.Errorf("%d Zeilen erneuert, Soll 1 (Grenze)", neu)
	}
	// Der Rest bleibt jünger als der Index; der nächste Lauf holt ihn.
	if _, err := b.Abgleich(); err != nil {
		t.Fatal(err)
	}
	for _, r := range rels {
		if z := zeile(t, b, r); len(z.Schlagworte) != 1 {
			t.Errorf("nach dem zweiten Lauf %+v", z)
		}
	}
}

// Verify #417 V-4: Grenze erreicht, die gelesene Datei stimmt, die ungelesene ist veraltet — der Stempel darf die
// ungelesene nicht verdecken; zwei Läufe holen sie.
func TestAbgleichStempelVerdecktUngeleseneNicht(t *testing.T) {
	alt := veraltetGrenze
	veraltetGrenze = 1
	t.Cleanup(func() { veraltetGrenze = alt })
	b, _ := neueBibliothek(t)
	d := neuesDokument(t, 40, 30)
	var rels []string
	for i := range 2 {
		e, err := b.Ablegen(d, d.Original(), fileformat.Metadaten{Erstellt: zeit("2026-11-19T12:35:12Z").Add(time.Duration(i) * time.Minute)})
		if err != nil {
			t.Fatal(err)
		}
		rels = append(rels, e.Pfad)
	}
	alterIndex, err := os.ReadFile(b.Orte.Index)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.SetzeSchlagworte(rels[1], []string{"neu"}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b.Orte.Index, alterIndex, 0o600); err != nil {
		t.Fatal(err)
	}
	jetzt := time.Now()
	for i, r := range rels { // die stimmende (0) älter als die veraltete (1)
		z := jetzt.Add(time.Duration(i-2) * time.Minute)
		if err := os.Chtimes(filepath.Join(b.Orte.Ablage, filepath.FromSlash(r)), z, z); err != nil {
			t.Fatal(err)
		}
	}
	vorher := jetzt.Add(-time.Hour)
	if err := os.Chtimes(b.Orte.Index, vorher, vorher); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := b.Abgleich(); err != nil {
			t.Fatal(err)
		}
	}
	if z := zeile(t, b, rels[1]); len(z.Schlagworte) != 1 {
		t.Errorf("ungelesene veraltete Zeile verdeckt: %+v", z)
	}
}

// Verify #417 V-3: Tragen mehr Dateien als die Grenze dieselbe Zeit, liest ein Lauf alle gleich alten.
func TestAbgleichGrenzeGleicheZeit(t *testing.T) {
	alt := veraltetGrenze
	veraltetGrenze = 1
	t.Cleanup(func() { veraltetGrenze = alt })
	b, _ := neueBibliothek(t)
	d := neuesDokument(t, 40, 30)
	var rels []string
	for i := range 2 {
		e, err := b.Ablegen(d, d.Original(), fileformat.Metadaten{Erstellt: zeit("2026-11-19T12:35:12Z").Add(time.Duration(i) * time.Minute)})
		if err != nil {
			t.Fatal(err)
		}
		rels = append(rels, e.Pfad)
	}
	alterIndex, err := os.ReadFile(b.Orte.Index)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rels {
		if _, err := b.SetzeSchlagworte(r, []string{"neu"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(b.Orte.Index, alterIndex, 0o600); err != nil {
		t.Fatal(err)
	}
	gleich := time.Now().Add(-time.Minute)
	for _, r := range rels {
		if err := os.Chtimes(filepath.Join(b.Orte.Ablage, filepath.FromSlash(r)), gleich, gleich); err != nil {
			t.Fatal(err)
		}
	}
	vorher := gleich.Add(-time.Hour)
	if err := os.Chtimes(b.Orte.Index, vorher, vorher); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Abgleich(); err != nil {
		t.Fatal(err)
	}
	for _, r := range rels {
		if z := zeile(t, b, r); len(z.Schlagworte) != 1 {
			t.Errorf("gleich alte Datei nicht gelesen: %+v", z)
		}
	}
}

// F-1155 (1): Schreibt ein anderer den Index zwischen Lesen und Stempel, bleibt dessen Zeit stehen.
func TestAbgleichStempelLaesstFremdenIndexStehen(t *testing.T) {
	b, _ := neueBibliothek(t)
	d := neuesDokument(t, 40, 30)
	if _, err := b.Ablegen(d, d.Original(), fileformat.Metadaten{Erstellt: zeit("2026-11-19T12:35:12Z")}); err != nil {
		t.Fatal(err)
	}
	vorher := time.Now().Add(-time.Hour)
	if err := os.Chtimes(b.Orte.Index, vorher, vorher); err != nil {
		t.Fatal(err)
	}
	fremd := vorher.Add(time.Minute) // älter als die Datei: der Stempel würde ihn sonst vorrücken
	alt := ohneIndexzeileFn
	ohneIndexzeileFn = func(b *Bibliothek, bekannt map[string]bool) []kandidat {
		if err := os.Chtimes(b.Orte.Index, fremd, fremd); err != nil {
			t.Fatal(err)
		}
		return alt(b, bekannt)
	}
	t.Cleanup(func() { ohneIndexzeileFn = alt })
	if _, err := b.Abgleich(); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(b.Orte.Index); err != nil || !fi.ModTime().Equal(fremd) {
		t.Errorf("Index-Zeit %v, Soll die des fremden Schreibers %v (%v)", fi.ModTime(), fremd, err)
	}
}

// F-1155 (2): Ändert sich ein Zeit-Kandidat vor der Sperre und wird der Index aus anderem Grund geschrieben, bleibt
// die Datei jünger als der Index.
func TestAbgleichNichtErneuerteBleibtJuenger(t *testing.T) {
	b, _ := neueBibliothek(t)
	d := neuesDokument(t, 40, 30)
	var rels []string
	for i := range 2 {
		e, err := b.Ablegen(d, d.Original(), fileformat.Metadaten{Erstellt: zeit("2026-11-19T12:35:12Z").Add(time.Duration(i) * time.Minute)})
		if err != nil {
			t.Fatal(err)
		}
		rels = append(rels, e.Pfad)
	}
	alterIndex, err := os.ReadFile(b.Orte.Index)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rels {
		if _, err := b.SetzeSchlagworte(r, []string{"neu"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(b.Orte.Index, alterIndex, 0o600); err != nil {
		t.Fatal(err)
	}
	jetzt := time.Now()
	pfadA := filepath.Join(b.Orte.Ablage, filepath.FromSlash(rels[0]))
	for i, r := range rels {
		z := jetzt.Add(time.Duration(-10+i) * time.Minute)
		if err := os.Chtimes(filepath.Join(b.Orte.Ablage, filepath.FromSlash(r)), z, z); err != nil {
			t.Fatal(err)
		}
	}
	vorher := jetzt.Add(-time.Hour)
	if err := os.Chtimes(b.Orte.Index, vorher, vorher); err != nil {
		t.Fatal(err)
	}
	aNeu := jetzt.Add(-20 * time.Minute) // älter als beim Lesen, aber jünger als der alte Index
	alt := ohneIndexzeileFn
	ohneIndexzeileFn = func(b *Bibliothek, bekannt map[string]bool) []kandidat {
		if err := os.Chtimes(pfadA, aNeu, aNeu); err != nil {
			t.Fatal(err)
		}
		return alt(b, bekannt)
	}
	t.Cleanup(func() { ohneIndexzeileFn = alt })
	if _, err := b.Abgleich(); err != nil {
		t.Fatal(err)
	}
	if len(zeile(t, b, rels[1]).Schlagworte) != 1 || len(zeile(t, b, rels[0]).Schlagworte) != 0 {
		t.Fatalf("Ausgangslage: B erneuert, A nicht")
	}
	fi, err := os.Stat(b.Orte.Index)
	if err != nil {
		t.Fatal(err)
	}
	if !aNeu.After(fi.ModTime()) {
		t.Errorf("A (%v) nicht mehr jünger als der Index (%v)", aNeu, fi.ModTime())
	}
}

// F-1155 (3): Stimmt die Zeile eines gemerkten Pfads schon, streicht Abgleich den Merker.
func TestAbgleichStreichtMerkerBeiStimmenderZeile(t *testing.T) {
	b, _ := neueBibliothek(t)
	d := neuesDokument(t, 40, 30)
	e, err := b.Ablegen(d, d.Original(), fileformat.Metadaten{Erstellt: zeit("2026-11-19T12:35:12Z")})
	if err != nil {
		t.Fatal(err)
	}
	b.mu.Lock()
	b.merkeVeraltet(e.Pfad)
	b.mu.Unlock()
	if _, err := b.Abgleich(); err != nil {
		t.Fatal(err)
	}
	b.mu.Lock()
	n := len(b.veraltet)
	b.mu.Unlock()
	if n != 0 {
		t.Errorf("Merker bleibt bei stimmender Zeile: %d", n)
	}
}

// F-1155 (4): Fehlt die Datei eines gemerkten Pfads, streicht Abgleich mit der Zeile auch den Merker.
func TestAbgleichStreichtMerkerBeiFehlenderDatei(t *testing.T) {
	b, _ := neueBibliothek(t)
	d := neuesDokument(t, 40, 30)
	var rels []string
	for i := range 2 { // eine bleibt, sonst gilt die Ablage als leer
		e, err := b.Ablegen(d, d.Original(), fileformat.Metadaten{Erstellt: zeit("2026-11-19T12:35:12Z").Add(time.Duration(i) * time.Minute)})
		if err != nil {
			t.Fatal(err)
		}
		rels = append(rels, e.Pfad)
	}
	b.mu.Lock()
	b.merkeVeraltet(rels[0])
	b.mu.Unlock()
	if err := os.Remove(filepath.Join(b.Orte.Ablage, filepath.FromSlash(rels[0]))); err != nil {
		t.Fatal(err)
	}
	if n, err := b.Abgleich(); err != nil || n != 1 {
		t.Fatalf("Abgleich %d, %v", n, err)
	}
	b.mu.Lock()
	n := len(b.veraltet)
	b.mu.Unlock()
	if n != 0 {
		t.Errorf("Merker bleibt nach dem Streichen der Zeile: %d", n)
	}
}

// Prüfung 8e52cca P418-1: Verschwindet ein Zeit-Kandidat zwischen Lesen und Sperre, stürzt Abgleich nicht ab; die
// übrigen werden erneuert.
func TestAbgleichKandidatVerschwindetVorDerSperre(t *testing.T) {
	b, _ := neueBibliothek(t)
	d := neuesDokument(t, 40, 30)
	var rels []string
	for i := range 3 { // eine bleibt sicher, sonst gilt die Ablage nie als leer
		e, err := b.Ablegen(d, d.Original(), fileformat.Metadaten{Erstellt: zeit("2026-11-19T12:35:12Z").Add(time.Duration(i) * time.Minute)})
		if err != nil {
			t.Fatal(err)
		}
		rels = append(rels, e.Pfad)
	}
	alterIndex, err := os.ReadFile(b.Orte.Index)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rels[:2] {
		if _, err := b.SetzeSchlagworte(r, []string{"neu"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(b.Orte.Index, alterIndex, 0o600); err != nil {
		t.Fatal(err)
	}
	vorher := time.Now().Add(-time.Hour)
	if err := os.Chtimes(b.Orte.Index, vorher, vorher); err != nil {
		t.Fatal(err)
	}
	pfadA := filepath.Join(b.Orte.Ablage, filepath.FromSlash(rels[0]))
	alt := ohneIndexzeileFn
	ohneIndexzeileFn = func(b *Bibliothek, bekannt map[string]bool) []kandidat {
		if err := os.Remove(pfadA); err != nil {
			t.Fatal(err)
		}
		return alt(b, bekannt)
	}
	t.Cleanup(func() { ohneIndexzeileFn = alt })
	if _, err := b.Abgleich(); err != nil {
		t.Fatal(err)
	}
	if z := zeile(t, b, rels[1]); len(z.Schlagworte) != 1 {
		t.Errorf("B nicht erneuert: %+v", z)
	}
}

// Sitzungs-QA 29.11. B-3: Schreibt jemand zwischen Lesen und Streichen dieselbe Datei neu und scheitert wieder am
// Index, bleibt der frisch gesetzte Merker.
func TestAbgleichMerkerBleibtBeiErneutemFehler(t *testing.T) {
	b, _ := neueBibliothek(t)
	d := neuesDokument(t, 40, 30)
	e, err := b.Ablegen(d, d.Original(), fileformat.Metadaten{Erstellt: zeit("2026-11-19T12:35:12Z")})
	if err != nil {
		t.Fatal(err)
	}
	b.mu.Lock()
	b.merkeVeraltet(e.Pfad)
	b.mu.Unlock()
	nachLesenHaken = func(pfad string) {
		spaeter := time.Now().Add(time.Minute) // die Datei ändert sich (neu geschrieben), der Merker ist frisch gesetzt
		if err := os.Chtimes(pfad, spaeter, spaeter); err != nil {
			t.Error(err)
		}
	}
	t.Cleanup(func() { nachLesenHaken = nil })
	if _, err := b.Abgleich(); err != nil {
		t.Fatal(err)
	}
	b.mu.Lock()
	gemerkt := b.veraltet[e.Pfad]
	b.mu.Unlock()
	if !gemerkt {
		t.Error("Merker trotz geänderter Datei gestrichen")
	}
}
