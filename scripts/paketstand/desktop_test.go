// SPDX-License-Identifier: GPL-3.0-or-later

package paketstand

import (
	"strings"
	"testing"
)

// data/schnapp.desktop ist die Vorlage data/schnapp.desktop.in ab [Desktop Entry] mit "@EXEC@" = schnapp ohne
// Anführungszeichen (flatpak-builder nähme sie als Teil des Programmnamens), für Pakete,
// in denen das Programm im PATH liegt (Flatpak, Karte #514). Davor nur Kommentarzeilen, die erste ist die
// SPDX-Kennung.
func TestDesktopDateiWieVorlage(t *testing.T) {
	vorlage := lies(t, "data/schnapp.desktop.in")
	i := strings.Index(vorlage, "\n[Desktop Entry]\n")
	if i < 0 {
		t.Fatal("Vorlage ohne [Desktop Entry]")
	}
	will := strings.ReplaceAll(vorlage[i+1:], `"@EXEC@"`, "schnapp")
	if strings.Contains(will, "@EXEC@") {
		t.Fatal("Vorlage mit @EXEC@ ohne Anführungszeichen")
	}
	ist := lies(t, "data/schnapp.desktop")
	if !strings.HasPrefix(ist, "# SPDX-License-Identifier: GPL-3.0-or-later\n") {
		t.Error("data/schnapp.desktop beginnt nicht mit der SPDX-Kennung")
	}
	j := strings.Index(ist, "[Desktop Entry]\n")
	if j < 0 {
		t.Fatal("data/schnapp.desktop ohne [Desktop Entry]")
	}
	for _, z := range strings.Split(strings.TrimSuffix(ist[:j], "\n"), "\n") {
		if !strings.HasPrefix(z, "#") {
			t.Errorf("Kopfzeile ist kein Kommentar: %q", z)
		}
	}
	if ist[j:] != will {
		t.Error("data/schnapp.desktop weicht von der Vorlage ab; neu erzeugen: Kopf behalten, dann " +
			"sed -n '/^\\[Desktop Entry\\]$/,$p' data/schnapp.desktop.in | sed 's|\"@EXEC@\"|schnapp|g'")
	}
}
