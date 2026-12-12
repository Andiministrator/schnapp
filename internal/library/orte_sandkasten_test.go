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
	for _, o := range []string{filepath.Join(bilder, "schnapp"), filepath.Join(heim, "Dokumente"), filepath.Join(heim, "Weg"),
		filepath.Join(heim, "Shots")} {
		if err := os.MkdirAll(o, 0o700); err != nil {
			t.Fatal(err)
		}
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
	// F-1774: Der genaueste Eintrag gilt — :ro unter home sperrt, eine beschreibbare Freigabe unter :ro gibt frei.
	freigaben("home;~/Pictures:ro;~/Pictures/schnapp:create;")
	if _, err := OrteMit(flatpak, "~/Pictures/shots", ""); !errors.Is(err, ErrAblageSandbox) {
		t.Errorf(":ro unter home: %v", err)
	}
	if _, err := OrteMit(flatpak, "~/Pictures/schnapp/x", ""); err != nil {
		t.Errorf("beschreibbar unter :ro: %v", err)
	}
	if _, err := OrteMit(flatpak, "~/Aufnahmen", ""); err != nil {
		t.Errorf("home neben :ro: %v", err)
	}
	freigaben("~/Pictures:ro;home;") // der genauere Eintrag gilt auch, wenn er vorn steht
	if _, err := OrteMit(flatpak, "~/Pictures/shots", ""); !errors.Is(err, ErrAblageSandbox) {
		t.Errorf(":ro vor home: %v", err)
	}
	freigaben("host;!host:reset;")
	if _, err := OrteMit(flatpak, "/daten/x", ""); err != nil { // nicht in hostFreigaben: nur „/“ entscheidet
		t.Errorf(":reset nach host: %v", err)
	}
	// F-1776: !…:reset setzt nur Geerbtes zurück; eine spätere Freigabe hebt eine Verneinung desselben Pfads auf.
	freigaben("!host:reset;home;!~/Weg;~/Weg;")
	if _, err := OrteMit(flatpak, "~/x", ""); err != nil {
		t.Errorf("!host:reset: %v", err)
	}
	if _, err := OrteMit(flatpak, "~/Weg/x", ""); err != nil {
		t.Errorf("spätere Freigabe nach Verneinung: %v", err)
	}
	// F-1775: Ein Verweis muss geschrieben und aufgelöst freigegeben sein.
	draussen := t.TempDir()
	if err := os.MkdirAll(filepath.Join(heim, "Frei"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(draussen, filepath.Join(heim, "Frei", "nach-draussen")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(heim, "Frei"), filepath.Join(heim, "von-draussen")); err != nil {
		t.Fatal(err)
	}
	freigaben("~/Frei;")
	if _, err := OrteMit(flatpak, "~/Frei/nach-draussen", ""); !errors.Is(err, ErrAblageSandbox) {
		t.Errorf("Verweis aus der Freigabe nach außen: %v", err)
	}
	if _, err := OrteMit(flatpak, "~/von-draussen", ""); !errors.Is(err, ErrAblageSandbox) {
		t.Errorf("Verweis von außen in die Freigabe: %v", err)
	}
	if _, err := OrteMit(flatpak, "~/Frei/a", ""); err != nil {
		t.Errorf("in der Freigabe: %v", err)
	}
	// F-1782: host schließt /tmp, /var, /run, /root … aus, /run/media nicht; home/… ist ~/….
	freigaben("host;")
	for _, f := range []string{"/tmp/shots", "/var/tmp/shots", "/run/user/1000/x", "/root/x"} {
		if _, err := OrteMit(flatpak, f, ""); !errors.Is(err, ErrAblageSandbox) {
			t.Errorf("host, %s: %v", f, err)
		}
	}
	for _, f := range []string{"/srv/x", "/run/media/u/stick/x"} {
		if _, err := OrteMit(flatpak, f, ""); err != nil {
			t.Errorf("host, %s: %v", f, err)
		}
	}
	freigaben("host;/var/lib/shots:create;")
	if _, err := OrteMit(flatpak, "/var/lib/shots/a", ""); err != nil {
		t.Errorf("ausdrücklich unter einer Ausnahme von host: %v", err)
	}
	freigaben("home/Shots;")
	if _, err := OrteMit(flatpak, "~/Shots/a", ""); err != nil {
		t.Errorf("home/Shots: %v", err)
	}
	// F-1787: Eine Freigabe ohne vorhandenen Ordner bindet Flatpak nicht ein (außer :create).
	freigaben("~/Fehlt;")
	if _, err := OrteMit(flatpak, "~/Fehlt", ""); !errors.Is(err, ErrAblageSandbox) {
		t.Errorf("Freigabe ohne Ordner: %v", err)
	}
	freigaben("~/Fehlt:create;")
	if _, err := OrteMit(flatpak, "~/Fehlt", ""); err != nil {
		t.Errorf("Freigabe mit :create: %v", err)
	}
	// F-1788: host gibt die Ziele von /home & Co. frei, auch wenn sie unter /var liegen (Fedora Atomic).
	varHome := filepath.Join(t.TempDir(), "var", "home")
	if err := os.MkdirAll(varHome, 0o700); err != nil {
		t.Fatal(err)
	}
	homeVerweis := filepath.Join(t.TempDir(), "home")
	if err := os.Symlink(varHome, homeVerweis); err != nil {
		t.Fatal(err)
	}
	altFrei, altAus := hostFreigaben, hostAusnahmen
	hostFreigaben, hostAusnahmen = []string{homeVerweis}, []string{filepath.Dir(varHome)}
	t.Cleanup(func() { hostFreigaben, hostAusnahmen = altFrei, altAus })
	freigaben("host;")
	if _, err := OrteMit(flatpak, filepath.Join(varHome, "u", "Shots"), ""); err != nil {
		t.Errorf("host, Heim unter /var/home: %v", err)
	}
	if _, err := OrteMit(flatpak, filepath.Join(filepath.Dir(varHome), "lib", "x"), ""); !errors.Is(err, ErrAblageSandbox) {
		t.Errorf("host, sonst unter /var: %v", err)
	}
	hostFreigaben, hostAusnahmen = altFrei, altAus
	// F-1780: Die Voreinstellung gilt auch ausdrücklich eingestellt und ganz ohne Freigaben.
	freigaben("")
	if _, err := OrteMit(flatpak, "~/Pictures/schnapp", ""); err != nil {
		t.Errorf("Voreinstellung ausdrücklich, ohne Freigaben: %v", err)
	}
	// Ohne FLATPAK_ID (MCP-Server) erkennt /.flatpak-info die Sandbox; ohne Freigaben gilt nur die Voreinstellung.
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

// F-1781: Liegt das Heim hinter einem Verweis (/home → /var/home), gelten home, ~/… und xdg-… trotzdem; der aufgelöste
// Ordner wird gegen die aufgelösten Freigaben gehalten.
func TestAblageImSandkastenHeimHinterVerweis(t *testing.T) {
	echt := t.TempDir()
	heim := filepath.Join(t.TempDir(), "heim")
	if err := os.Symlink(echt, heim); err != nil {
		t.Fatal(err)
	}
	info := filepath.Join(t.TempDir(), "flatpak-info")
	alt := flatpakInfo
	flatpakInfo = info
	t.Cleanup(func() { flatpakInfo = alt })
	flatpak := func(k string) string {
		switch k {
		case "HOME":
			return heim
		case "FLATPAK_ID":
			return "x"
		}
		return ""
	}
	for _, o := range []string{"Aufnahmen", "Pictures"} {
		if err := os.MkdirAll(filepath.Join(echt, o), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, fall := range []struct{ freigabe, ordner string }{
		{"home;", "~/Aufnahmen"}, {"~/Aufnahmen;", "~/Aufnahmen"}, {"xdg-pictures;", "~/Pictures/shots"},
	} {
		if err := os.WriteFile(info, []byte("[Context]\nfilesystems="+fall.freigabe+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := OrteMit(flatpak, fall.ordner, ""); err != nil {
			t.Errorf("%s %s: %v", fall.freigabe, fall.ordner, err)
		}
	}
}
