// SPDX-License-Identifier: GPL-3.0-or-later

package portal

import "testing"

// F-196: Erkennung von Pfaden unter dem Dokumenten-Portal, komponentenweise nach filepath.Clean.
func TestUnterDokumentenPortal(t *testing.T) {
	altU, altK := umgebungHolen, nutzerKennung
	t.Cleanup(func() { umgebungHolen, nutzerKennung = altU, altK })
	nutzerKennung = func() int { return 1000 }
	for _, c := range []struct {
		name, xdg, pfad string
		soll            bool
	}{
		{"uid", "", "/run/user/1000/doc/ab12cd34/bericht", true},
		{"xdg", "/run/user/1000", "/run/user/1000/doc/ab12cd34/bericht", true},
		{"xdg anderswo", "/xyz/lauf", "/xyz/lauf/doc/ab/bild", true},
		{"flatpak", "", "/run/flatpak/doc/ab12cd34/bild.png", true},
		{"doc ist kein docs", "/run/user/1000", "/run/user/1000/docs/x", false},
		{"docx", "", "/run/user/1000/docx/x/y", false},
		{"nur der Ordner", "", "/run/user/1000/doc", false},
		{"andere uid", "", "/run/user/1001/doc/ab/x", false},
		{"leeres XDG, fremder Ort", "", "/xyz/lauf/doc/ab/bild", false},
		{"relativ", "/xyz/lauf", "doc/ab/bild", false},
		{"relatives XDG", "lauf", "lauf/doc/ab/bild", false},
		{"leer", "", "", false},
		{"Punkt-Punkt hinaus", "", "/run/user/1000/doc/../x/y", false},
		{"Punkt-Punkt hinein", "", "/run/user/1000/x/../doc/ab/y", true},
		{"normales Ziel", "", "/home/x/bild.png", false},
		{"doppelter Schrägstrich", "", "/run/user/1000//doc//ab/y", true},
	} {
		umgebungHolen = func(string) string { return c.xdg }
		if got := UnterDokumentenPortal(c.pfad); got != c.soll {
			t.Errorf("%s: UnterDokumentenPortal(%q) = %v", c.name, c.pfad, got)
		}
	}
}
