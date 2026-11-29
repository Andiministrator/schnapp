// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/fileformat"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/library"
	"github.com/Andiministrator/schnapp/internal/ui"
)

// F-1151: Schreibt die Ansicht die Schlagworte, scheitert aber der Index (library.ErrIndex), bleibt die Rettungskopie
// anwendbar. Ein anderer Fehler (die Datei hat ein anderer ersetzt) zieht sie nicht nach (Kritik #415 K-1).
// Mutant N19 in scripts/mutanten/rescue.json.
func TestSchlagworteMitIndexfehlerHaltenRettungskopie(t *testing.T) {
	for _, fall := range []struct {
		name        string
		indexFehler bool
		anwendbar   bool
	}{
		{"ErrIndex", true, true},
		{"anderer Fehler", false, false},
	} {
		t.Run(fall.name, func(t *testing.T) {
			i18n.Setze(nil)
			staat := t.TempDir()
			alt := rettungUmgebung
			rettungUmgebung = func(k string) string {
				if k == "XDG_STATE_HOME" {
					return staat
				}
				return os.Getenv(k)
			}
			t.Cleanup(func() { rettungUmgebung = alt })

			b := testBibliothek(t)
			d0, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 40, 30)))
			if err != nil {
				t.Fatal(err)
			}
			e, err := b.Ablegen(d0, d0.Ansichtsbild(), fileformat.Metadaten{})
			if err != nil {
				t.Fatal(err)
			}
			abs := filepath.Join(b.Orte.Ablage, filepath.FromSlash(e.Pfad))

			var (
				rettung ui.Rettung
				dok     *document.Dokument
			)
			altStart := editorStarten
			editorStarten = func(g ui.Geoeffnet, _ *ui.Anbindung) error {
				rettung, dok = g.Rettung, g.Dokument
				return nil
			}
			t.Cleanup(func() { editorStarten = altStart })

			if err := oeffneImEditor(abs, false, document.KanteAbriss); err != nil {
				t.Fatal(err)
			}
			mitKasten(t, dok)
			rettung.Sichere(dok)
			rettung.Ende()

			anderer := errors.New("Datei von anderem ersetzt")
			err = anbindungFuer(b, document.KanteAbriss).UmDatei(abs, func() error {
				if _, err := b.SetzeSchlagworte(e.Pfad, []string{"wichtig"}); err != nil {
					t.Fatal(err)
				}
				if fall.indexFehler {
					return fmt.Errorf("library: %w: Platte voll", library.ErrIndex)
				}
				return anderer
			})
			if fall.indexFehler && !errors.Is(err, library.ErrIndex) || !fall.indexFehler && !errors.Is(err, anderer) {
				t.Fatalf("Fehler %v", err)
			}

			if err := oeffneImEditor(abs, false, document.KanteAbriss); err != nil {
				t.Fatal(err)
			}
			text, _ := rettung.Wiederherstellen(dok)
			if got := strings.Contains(text, "Restored unsaved changes") && len(dok.Objekte()) == 1; got != fall.anwendbar {
				t.Errorf("wiederhergestellt %v, Soll %v: %q, %d Objekte", got, fall.anwendbar, text, len(dok.Objekte()))
			}
			rettung.Ende()
		})
	}
}
