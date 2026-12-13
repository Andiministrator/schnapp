// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"os"
	"strings"
	"testing"

	"gioui.org/app"
)

// ADR-0017 Nachtrag 10: Die Kennung der Fenster ist fest „schnapp“ und passt zur Desktop-Datei, unabhängig vom Namen
// der Programmdatei.
func TestAppIDPasstZurDesktopDatei(t *testing.T) {
	if app.ID != AppID || AppID != "schnapp" {
		t.Fatalf("app.ID %q", app.ID)
	}
	if _, err := os.Stat("../../data/" + AppID + ".desktop.in"); err != nil {
		t.Fatalf("keine Desktop-Datei zur Kennung: %v", err)
	}
	roh, err := os.ReadFile("../../data/" + AppID + ".desktop.in")
	if err != nil || !strings.Contains(string(roh), "\nIcon="+AppID+"\n") {
		t.Errorf("Symbol der Desktop-Datei passt nicht zur Kennung")
	}
}

// ADR-0017 Nachtrag 11 (F-1825): Im Flatpak heißen Desktop-Datei und Symbol nach der App-ID; die Fensterkennung folgt
// FLATPAK_ID, außerhalb bleibt sie „schnapp“. Die App-ID des Manifests ist dieselbe wie die der Metainfo.
func TestAppIDImFlatpak(t *testing.T) {
	leer := func(string) string { return "" }
	if got := appID(leer); got != "schnapp" {
		t.Errorf("ohne FLATPAK_ID: %q", got)
	}
	flatpak := func(k string) string {
		if k == "FLATPAK_ID" {
			return "io.github.andiministrator.Schnapp"
		}
		return ""
	}
	if got := appID(flatpak); got != "io.github.andiministrator.Schnapp" {
		t.Errorf("mit FLATPAK_ID: %q", got)
	}
	manifest, err := os.ReadFile("../../packaging/flatpak/io.github.andiministrator.Schnapp.yml")
	if err != nil {
		t.Fatal(err)
	}
	m := string(manifest)
	for _, zeile := range []string{"\nid: io.github.andiministrator.Schnapp\n", "\nrename-desktop-file: " + "schnapp" + ".desktop\n",
		"\nrename-icon: " + "schnapp" + "\n"} {
		if !strings.Contains(m, zeile) {
			t.Errorf("Manifest ohne %q", strings.TrimSpace(zeile))
		}
	}
	meta, err := os.ReadFile("../../data/io.github.andiministrator.Schnapp.metainfo.xml")
	if err != nil || !strings.Contains(string(meta), "<id>io.github.andiministrator.Schnapp</id>") {
		t.Errorf("Metainfo nennt eine andere App-ID")
	}
}
