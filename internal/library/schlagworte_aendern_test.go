// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Andiministrator/schnapp/internal/fileformat"
)

// F-1150 V-1 (VX1/VX20): AendereSchlagworte hatte keinen eigenen Test in library. Es rechnet am Stand der Datei, schreibt
// ohne Änderung nicht und trägt wie SetzeSchlagworte das Präfix „library: “ genau einmal.
func TestAendereSchlagworte(t *testing.T) {
	b, _ := neueBibliothek(t)
	d := neuesDokument(t, 20, 20)
	e, err := b.Ablegen(d, d.Original(), fileformat.Metadaten{Erstellt: zeit("2026-11-19T12:35:12Z")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.SetzeSchlagworte(e.Pfad, []string{"alt"}); err != nil {
		t.Fatal(err)
	}
	pfad := filepath.Join(b.Orte.Ablage, filepath.FromSlash(e.Pfad))
	vorher, err := StandVon(pfad)
	if err != nil {
		t.Fatal(err)
	}

	// Ohne Änderung: f sieht den Stand der Datei, nichts wird geschrieben.
	var gesehen []string
	neu, geaendert, err := b.AendereSchlagworte(e.Pfad, func(alt []string) ([]string, bool) {
		gesehen = slices.Clone(alt)
		return alt, false
	})
	if err != nil || geaendert || neu.Pfad != "" {
		t.Fatalf("ohne Änderung: %+v %v %v", neu, geaendert, err)
	}
	if !slices.Equal(gesehen, []string{"alt"}) {
		t.Errorf("f sah %q", gesehen)
	}
	if st, _ := StandVon(pfad); st != vorher {
		t.Error("ohne Änderung neu geschrieben")
	}

	// Mit Änderung: Datei und Index folgen, bereinigt wie SetzeSchlagworte.
	neu, geaendert, err = b.AendereSchlagworte(e.Pfad, func(alt []string) ([]string, bool) {
		return append(alt, "Neu", "neu"), true
	})
	if err != nil || !geaendert || !slices.Equal(neu.Schlagworte, []string{"alt", "Neu"}) {
		t.Fatalf("mit Änderung: %+v %v %v", neu, geaendert, err)
	}
	if es, _ := b.Suchen(Anfrage{Schlagwort: "neu"}); len(es) != 1 || es[0].Pfad != e.Pfad {
		t.Errorf("Suche %+v", es)
	}

	// Fehler: Präfix genau einmal, auch über SetzeSchlagworte.
	_, _, err = b.AendereSchlagworte("2026-11/gibt-es-nicht.png", func(a []string) ([]string, bool) { return a, true })
	einmalPraefix(t, "AendereSchlagworte fehlt", err)
	_, _, err = b.AendereSchlagworte("../x.png", func(a []string) ([]string, bool) { return a, true })
	einmalPraefix(t, "AendereSchlagworte ErrPfad", err)
	if !errors.Is(err, ErrPfad) {
		t.Errorf("ErrPfad erwartet: %v", err)
	}
	_, err = b.SetzeSchlagworte("2026-11/gibt-es-nicht.png", []string{"x"})
	einmalPraefix(t, "SetzeSchlagworte fehlt", err)

	// Index nicht schreibbar (ein Ordner an seiner Stelle): geschrieben, ErrIndex mit Präfix, Eintrag geliefert.
	beiseite := b.Orte.Index + ".beiseite"
	if err := os.Rename(b.Orte.Index, beiseite); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(b.Orte.Index, 0o700); err != nil {
		t.Fatal(err)
	}
	neu, geaendert, err = b.AendereSchlagworte(e.Pfad, func(alt []string) ([]string, bool) { return []string{"z"}, true })
	einmalPraefix(t, "AendereSchlagworte ErrIndex", err)
	if !errors.Is(err, ErrIndex) || !geaendert || !slices.Equal(neu.Schlagworte, []string{"z"}) {
		t.Errorf("ErrIndex: %+v %v %v", neu, geaendert, err)
	}
	if err := os.Remove(b.Orte.Index); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(beiseite, b.Orte.Index); err != nil {
		t.Fatal(err)
	}
}
