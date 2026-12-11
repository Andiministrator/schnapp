// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/fileformat"
)

// F-1752 (Kritik Abschluss S20 A-6): Ein unlesbarer Unterordner im eingestellten Ordner (lost+found an der Wurzel einer
// Platte) hält den Neuaufbau nicht auf. Die übrigen Aufnahmen kommen in den Index, der Teil steht in Uebergangen.
// VerwaisteVorschauen meldet dagegen einen Fehler statt einer Liste, in der die Vorschaubilder des Teils verwaist wären.
func TestNeuaufbauUebergehtUnlesbarenUnterordner(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("als root sind Ordner mit Modus 0 lesbar")
	}
	env, heim := umgebung(t, nil)
	o, err := OrteMit(env, filepath.Join(heim, "Platte"), "")
	if err != nil {
		t.Fatal(err)
	}
	b := Neu(o)
	b.Zone = time.UTC
	ablegen(t, b, fileformat.Metadaten{Erstellt: zeit("2026-11-19T12:35:12Z")})
	gesperrt := filepath.Join(o.Ablage, "lost+found")
	if err := os.Mkdir(gesperrt, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(gesperrt, 0o700) })
	erg, err := b.Neuaufbau()
	if err != nil {
		t.Fatalf("Neuaufbau bricht am unlesbaren Unterordner ab: %v", err)
	}
	if erg.Aufgenommen != 1 {
		t.Errorf("Aufgenommen %d, Soll 1", erg.Aufgenommen)
	}
	if len(erg.Uebergangen) != 1 || filepath.Base(erg.Uebergangen[0]) != "lost+found" {
		t.Errorf("Uebergangen %v, Soll [.../lost+found]", erg.Uebergangen)
	}
	if _, err := b.VerwaisteVorschauen(); err == nil {
		t.Error("VerwaisteVorschauen übergeht den unlesbaren Teil, seine Vorschaubilder gälten als verwaist")
	}
}
