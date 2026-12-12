// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// F-1750, F-1768, F-1772: Im Flatpak (FLATPAK_ID oder /.flatpak-info) gilt ein eingestellter Ordner nur unter einer
// beschreibbaren Freigabe aus [Context] filesystems; dort darf er noch fehlen. Ein vorhandener, aber nicht
// freigegebener Ordner (der Bilderordner als Elternordner von xdg-pictures/schnapp) gilt nicht. Außerhalb legt Schnapp
// jeden erlaubten Ordner an. Der voreingestellte Ordner gilt immer.
func TestAblageImSandkasten(t *testing.T) {
	heim := t.TempDir()
	info := filepath.Join(t.TempDir(), "flatpak-info")
	alt := flatpakInfo
	flatpakInfo = info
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
	freigaben := func(s string) {
		t.Helper()
		if err := os.WriteFile(info, []byte("[Application]\nname=x\n\n[Context]\nshared=ipc;\nfilesystems="+s+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	bilder := filepath.Join(heim, "Pictures")
	if err := os.MkdirAll(filepath.Join(bilder, "schnapp"), 0o700); err != nil {
		t.Fatal(err)
	}
	// Außerhalb des Flatpak: alles wie bisher.
	if _, err := OrteMit(umgebung(""), "~/Fehlt", ""); err != nil {
		t.Errorf("außerhalb des Flatpak, fehlender Ordner: %v", err)
	}
	freigaben("xdg-pictures/schnapp:create;")
	flatpak := umgebung("io.github.andiministrator.Schnapp")
	for _, f := range []string{"~/Pictures", "~/Fehlt", "/tmp/shots"} {
		if _, err := OrteMit(flatpak, f, ""); !errors.Is(err, ErrAblageSandbox) || !errors.Is(err, ErrAblage) {
			t.Errorf("nur xdg-pictures/schnapp, %s: %v", f, err)
		}
	}
	if o, err := OrteMit(flatpak, "~/Pictures/schnapp/fehlt-noch", ""); err != nil || o.Ablage != filepath.Join(bilder, "schnapp", "fehlt-noch") {
		t.Errorf("unter der Freigabe, fehlender Unterordner: %+v, %v", o, err)
	}
	if _, err := OrteMit(flatpak, "", ""); err != nil {
		t.Errorf("Voreinstellung: %v", err)
	}
	// Freigabe per override: ~/Dokumente, darunter ein noch fehlender Ordner (F-1772); nur lesend zählt nicht.
	freigaben("xdg-pictures/schnapp:create;~/Dokumente;/srv/bilder:ro;")
	if _, err := OrteMit(flatpak, "~/Dokumente/shots", ""); err != nil {
		t.Errorf("unter ~/Dokumente: %v", err)
	}
	if _, err := OrteMit(flatpak, "/srv/bilder/x", ""); !errors.Is(err, ErrAblageSandbox) {
		t.Errorf("nur lesend freigegeben: %v", err)
	}
	// home und host geben alles frei, eine Verneinung darunter sperrt.
	freigaben("home;!~/Geheim;")
	if _, err := OrteMit(flatpak, "~/Aufnahmen", ""); err != nil {
		t.Errorf("home: %v", err)
	}
	if _, err := OrteMit(flatpak, "~/Geheim/x", ""); !errors.Is(err, ErrAblageSandbox) {
		t.Errorf("verneint: %v", err)
	}
	freigaben("host;")
	if _, err := OrteMit(flatpak, "/srv/x", ""); err != nil {
		t.Errorf("host: %v", err)
	}
	// xdg-documents nach user-dirs.dirs.
	if err := os.MkdirAll(filepath.Join(heim, ".config"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(heim, ".config", "user-dirs.dirs"), []byte("XDG_DOCUMENTS_DIR=\"$HOME/Dokumente\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	freigaben("xdg-documents;")
	if _, err := OrteMit(flatpak, "~/Dokumente/a", ""); err != nil {
		t.Errorf("xdg-documents: %v", err)
	}
	if _, err := OrteMit(flatpak, "~/Documents/a", ""); !errors.Is(err, ErrAblageSandbox) {
		t.Errorf("xdg-documents ist ~/Dokumente, nicht ~/Documents: %v", err)
	}
	// Ohne FLATPAK_ID (MCP-Server) erkennt /.flatpak-info die Sandbox; ohne Freigaben gilt nur die Voreinstellung.
	freigaben("")
	if _, err := OrteMit(umgebung(""), "~/Pictures/schnapp/x", ""); !errors.Is(err, ErrAblageSandbox) {
		t.Errorf("/.flatpak-info ohne Freigaben: %v", err)
	}
	// Ohne lesbare /.flatpak-info, aber mit FLATPAK_ID: nichts freigegeben.
	if err := os.Remove(info); err != nil {
		t.Fatal(err)
	}
	if _, err := OrteMit(flatpak, "~/Pictures/schnapp/x", ""); !errors.Is(err, ErrAblageSandbox) {
		t.Errorf("FLATPAK_ID ohne Info: %v", err)
	}
}
