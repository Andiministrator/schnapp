// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// F-1750: Im Flatpak (FLATPAK_ID oder /.flatpak-info) gilt ein eingestellter Ordner nur, wenn er schon da ist, also
// freigegeben; sonst entstünde er im flüchtigen Heim der Sandbox. Außerhalb legt Schnapp ihn weiter an. Der
// voreingestellte Ordner gilt immer.
func TestAblageImSandkasten(t *testing.T) {
	heim := t.TempDir()
	alt := flatpakInfo
	flatpakInfo = filepath.Join(heim, "keine-flatpak-info")
	t.Cleanup(func() { flatpakInfo = alt })
	umgebung := func(flatpak string) func(string) string {
		return func(k string) string {
			switch k {
			case "HOME":
				return heim
			case "FLATPAK_ID":
				return flatpak
			}
			return ""
		}
	}
	if _, err := OrteMit(umgebung(""), "~/Fehlt", ""); err != nil {
		t.Errorf("außerhalb des Flatpak, fehlender Ordner: %v", err)
	}
	if _, err := OrteMit(umgebung("io.github.andiministrator.Schnapp"), "~/Fehlt", ""); !errors.Is(err, ErrAblageSandbox) ||
		!errors.Is(err, ErrAblage) {
		t.Errorf("Flatpak, fehlender Ordner: %v", err)
	}
	if err := os.Mkdir(filepath.Join(heim, "Da"), 0o700); err != nil {
		t.Fatal(err)
	}
	if o, err := OrteMit(umgebung("io.github.andiministrator.Schnapp"), "~/Da", ""); err != nil || o.Ablage != filepath.Join(heim, "Da") {
		t.Errorf("Flatpak, freigegebener Ordner: %+v, %v", o, err)
	}
	if err := os.WriteFile(filepath.Join(heim, "Datei"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OrteMit(umgebung("x"), "~/Datei", ""); !errors.Is(err, ErrAblageSandbox) {
		t.Errorf("Flatpak, Datei statt Ordner: %v", err)
	}
	if _, err := OrteMit(umgebung("x"), "", ""); err != nil {
		t.Errorf("Flatpak, Voreinstellung: %v", err)
	}
	// Ohne FLATPAK_ID (MCP-Server) erkennt /.flatpak-info die Sandbox.
	if err := os.WriteFile(flatpakInfo, []byte("[Application]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OrteMit(umgebung(""), "~/Fehlt", ""); !errors.Is(err, ErrAblageSandbox) {
		t.Errorf("/.flatpak-info, fehlender Ordner: %v", err)
	}
}
