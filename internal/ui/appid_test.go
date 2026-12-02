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
