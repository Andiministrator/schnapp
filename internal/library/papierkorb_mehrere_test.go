// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"errors"
	"os"
	"syscall"
	"testing"

	"github.com/Andiministrator/schnapp/internal/fileformat"
)

// F-889: InPapierkorbMehrere verschiebt jede Aufnahme wie InPapierkorb, führt den Index aber in einem einzigen
// Lesen-Ändern-Schreiben unter der Sperre nach; Fehler stehen je Aufnahme, ein Indexfehler nach gelungenem Verschieben
// kommt als ErrIndex.
func TestInPapierkorbMehrereEinIndexSchritt(t *testing.T) {
	b, _ := neueBibliothek(t)
	var es []Eintrag
	for _, z := range []string{"2026-05-01T10:00:00Z", "2026-05-01T11:00:00Z", "2026-05-01T12:00:00Z", "2026-05-01T13:00:00Z"} {
		es = append(es, ablegen(t, b, fileformat.Metadaten{Erstellt: zeit(z)}))
	}
	sperren := 0
	alt := flockFn
	flockFn = func(fd, how int) error {
		if how&syscall.LOCK_EX != 0 {
			sperren++
		}
		return alt(fd, how)
	}
	defer func() { flockFn = alt }()
	rels := []string{es[0].Pfad, "2026-05/gibtsnicht.png", es[2].Pfad, es[0].Pfad, es[3].Pfad}
	fehler, idx := b.InPapierkorbMehrere(rels, zeit("2026-11-19T12:00:00Z"))
	if idx != nil {
		t.Fatalf("Indexfehler %v", idx)
	}
	for i, soll := range []bool{true, false, true, false, true} {
		if (fehler[i] == nil) != soll {
			t.Errorf("%s: Fehler %v, verschoben soll %v", rels[i], fehler[i], soll)
		}
	}
	if fehler[1] != nil && !errors.Is(fehler[1], os.ErrNotExist) {
		t.Errorf("fehlende Datei: %v", fehler[1])
	}
	if sperren != 1 {
		t.Errorf("%d Index-Schritte unter der Sperre, Soll 1", sperren)
	}
	g, err := b.lade()
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Eintraege) != 1 || g.Eintraege[0].Pfad != es[1].Pfad {
		t.Errorf("Index %+v, Soll nur %s", g.Eintraege, es[1].Pfad)
	}
	for _, e := range []Eintrag{es[0], es[2], es[3]} {
		if !b.fehltInAblage(e.Pfad) {
			t.Errorf("%s liegt noch in der Ablage", e.Pfad)
		}
	}

	// Ohne Sperre möglich (EIO): verschoben, aber ErrIndex; der Index trägt die Aufnahme noch.
	flockFn = func(int, int) error { return syscall.EIO }
	fehler, idx = b.InPapierkorbMehrere([]string{es[1].Pfad}, zeit("2026-11-19T12:00:00Z"))
	flockFn = alt
	if fehler[0] != nil || !errors.Is(idx, ErrIndex) || !b.fehltInAblage(es[1].Pfad) {
		t.Errorf("Indexfehler: %v, %v, noch da %v", fehler[0], idx, !b.fehltInAblage(es[1].Pfad))
	}
	// Nichts verschoben: kein Index-Schritt, kein ErrIndex.
	sperren = 0
	flockFn = func(fd, how int) error {
		if how&syscall.LOCK_EX != 0 {
			sperren++
		}
		return syscall.EIO
	}
	fehler, idx = b.InPapierkorbMehrere([]string{"2026-05/gibtsnicht.png"}, zeit("2026-11-19T12:00:00Z"))
	flockFn = alt
	if fehler[0] == nil || idx != nil || sperren != 0 {
		t.Errorf("nichts verschoben: %v, %v, %d Sperren", fehler[0], idx, sperren)
	}
}
