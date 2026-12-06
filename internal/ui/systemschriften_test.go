// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// F-1556: Jeder Text-Setzer der Oberfläche lädt nur die eingebauten Go-Schriften. Mit Systemschriften dekodierte Gio
// Bitmap-Glyphen über image.Decode, und darüber wären die angemeldeten Bildleser (WebP von deepteams/webp und
// golang.org/x/image/webp, GIF, JPEG) mit einer untergeschobenen Schrift erreichbar (ADR-0068 Nachtrag 3).
func TestShaperOhneSystemschriften(t *testing.T) {
	dateien, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	aufruf := regexp.MustCompile(`text\.NewShaper\(([^\n]*)\)`)
	n := 0
	for _, d := range dateien {
		if strings.HasSuffix(d, "_test.go") {
			continue
		}
		inhalt, err := os.ReadFile(d)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range aufruf.FindAllSubmatch(inhalt, -1) {
			n++
			if !strings.Contains(string(m[1]), "text.NoSystemFonts()") {
				t.Errorf("%s: %s lädt Systemschriften", d, m[0])
			}
		}
		if strings.Contains(string(inhalt), "material.NewTheme()") && !aufruf.Match(inhalt) {
			t.Errorf("%s: material.NewTheme ohne eigenen Text-Setzer", d)
		}
	}
	if n < 3 {
		t.Errorf("nur %d Text-Setzer gefunden, erwartet Editor, Overlay und Bestätigung", n)
	}
}
