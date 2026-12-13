// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"os"
	"strings"
	"testing"

	"gioui.org/app"

	"github.com/Andiministrator/schnapp/internal/appid"
)

// ADR-0017 Nachtrag 10: Die native Kennung der Fenster passt zur Desktop-Datei, unabhängig vom Namen der
// Programmdatei.
func TestAppIDPasstZurDesktopDatei(t *testing.T) {
	nativ := appid.Nativ
	if _, err := os.Stat("../../data/" + nativ + ".desktop.in"); err != nil {
		t.Fatalf("keine Desktop-Datei zur Kennung: %v", err)
	}
	roh, err := os.ReadFile("../../data/" + nativ + ".desktop.in")
	if err != nil || !strings.Contains(string(roh), "\nIcon="+nativ+"\n") {
		t.Errorf("Symbol der Desktop-Datei passt nicht zur Kennung")
	}
}

// F-1837: Die Fensterkennung ist appid.Kennung, beim Start und nach einem Wechsel der Quelle. Unabhängig von der
// Umgebung des Testlaufs, weil die Kennung gesetzt wird statt gelesen.
func TestAppIDFolgtKennung(t *testing.T) {
	if app.ID != appid.Kennung {
		t.Fatalf("beim Start app.ID %q, appid.Kennung %q", app.ID, appid.Kennung)
	}
	alt := appid.Kennung
	t.Cleanup(func() { appid.Kennung = alt; setzeKennung() })
	appid.Kennung = "org.beispiel.Probe"
	setzeKennung()
	if app.ID != "org.beispiel.Probe" {
		t.Errorf("app.ID %q folgt der Kennung nicht", app.ID)
	}
}

// ADR-0017 Nachtrag 11 (F-1825): Im Flatpak heißen Desktop-Datei und Symbol nach der App-ID. Manifest (id,
// rename-…) und Metainfo nennen dieselbe App-ID; die Auswahl selbst prüft internal/appid.
func TestAppIDImFlatpak(t *testing.T) {
	manifest, err := os.ReadFile("../../packaging/flatpak/io.github.andiministrator.Schnapp.yml")
	if err != nil {
		t.Fatal(err)
	}
	m := string(manifest)
	for _, zeile := range []string{"\nid: io.github.andiministrator.Schnapp\n", "\nrename-desktop-file: " + appid.Nativ + ".desktop\n",
		"\nrename-icon: " + appid.Nativ + "\n"} {
		if !strings.Contains(m, zeile) {
			t.Errorf("Manifest ohne %q", strings.TrimSpace(zeile))
		}
	}
	meta, err := os.ReadFile("../../data/io.github.andiministrator.Schnapp.metainfo.xml")
	if err != nil || !strings.Contains(string(meta), "<id>io.github.andiministrator.Schnapp</id>") {
		t.Errorf("Metainfo nennt eine andere App-ID")
	}
}
