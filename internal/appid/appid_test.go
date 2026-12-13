// SPDX-License-Identifier: GPL-3.0-or-later

package appid

import (
	"os"
	"path/filepath"
	"testing"
)

// F-1835: Die Kennung kommt aus /.flatpak-info, nie aus der Umgebung. FLATPAK_ID allein ändert nichts.
func TestKennungNichtAusDerUmgebung(t *testing.T) {
	t.Setenv("FLATPAK_ID", "org.mozilla.firefox")
	fehlt := filepath.Join(t.TempDir(), "fehlt")
	if got := ausInfo(fehlt); got != Nativ {
		t.Errorf("ohne flatpak-info, mit FLATPAK_ID: %q, soll %q", got, Nativ)
	}
}

// Im Sandkasten gilt der Name aus [Application]; ein name in einem anderen Abschnitt zählt nicht.
func TestKennungAusFlatpakInfo(t *testing.T) {
	faelle := []struct{ inhalt, soll string }{
		{"[Application]\nname=io.github.andiministrator.Schnapp\nruntime=runtime/org.freedesktop.Platform/x86_64/26.08\n",
			"io.github.andiministrator.Schnapp"},
		{"[Instance]\nname=org.beispiel.Fremd\n\n[Application]\n name = io.github.andiministrator.Schnapp \n",
			"io.github.andiministrator.Schnapp"},
		{"[Instance]\nname=org.beispiel.Fremd\n", Nativ},
		{"[Application]\nruntime=x\n", Nativ},
		{"[Application]\nname=\n", Nativ},
		{"[Application]\nname=schnapp\n", Nativ},
		{"[Application]\nname=org.beispiel/../x\n", Nativ},
		{"[Application]\nname=org..x\n", Nativ},
		{"", Nativ},
		// F-1843: Zeilenenden CRLF, Kommentare, doppelter Abschnitt, ungültiger erster name.
		{"[Application]\r\nname=io.github.andiministrator.Schnapp\r\n", "io.github.andiministrator.Schnapp"},
		{"[Application]\n#name=org.beispiel.Kommentar\nname=io.github.andiministrator.Schnapp\n", "io.github.andiministrator.Schnapp"},
		{"[Application]\n# name=org.beispiel.Kommentar\n", Nativ},
		{"[Application]\nname=io.github.andiministrator.Schnapp\n[Application]\nname=org.beispiel.Zweit\n", "io.github.andiministrator.Schnapp"},
		{"[Application]\nname=kaputt\nname=org.beispiel.Zweit\n", Nativ},
	}
	for _, f := range faelle {
		pfad := filepath.Join(t.TempDir(), "flatpak-info")
		if err := os.WriteFile(pfad, []byte(f.inhalt), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := ausInfo(pfad); got != f.soll {
			t.Errorf("%q: %q, soll %q", f.inhalt, got, f.soll)
		}
	}
}

func TestGueltig(t *testing.T) {
	for id, soll := range map[string]bool{
		"io.github.andiministrator.Schnapp": true,
		"org.beispiel.App_2-x":              true,
		"org.beispiel":                      false,
		"org.bei spiel.x":                   false,
		".org.beispiel":                     false,
		"org.beispiel.":                     false,
	} {
		if got := gueltig(id); got != soll {
			t.Errorf("gueltig(%q) = %v, soll %v", id, got, soll)
		}
	}
	lang := "a.b."
	for len(lang) <= 255 {
		lang += "c"
	}
	if gueltig(lang) {
		t.Error("über 255 Zeichen gültig")
	}
}
