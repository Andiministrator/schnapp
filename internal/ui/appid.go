// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"os"

	"gioui.org/app"
)

// AppID ist die Kennung der Fenster bei Wayland (xdg_toplevel.app_id). Sie muss zum Namen der Desktop-Datei
// schnapp.desktop passen, sonst findet KDE das Symbol nicht und zeigt das Wayland-Ersatzsymbol. Gio nähme sonst den
// Namen der Programmdatei, und ein umbenannter Bau (etwa tmp/schnapp-340) verlöre das Symbol (ADR-0017 Nachtrag 10).
// Im Flatpak heißen Desktop-Datei und Symbol nach der App-ID (rename-desktop-file, rename-icon im Manifest); dort
// gilt deshalb FLATPAK_ID, das flatpak jedem Sandkasten setzt (ADR-0017 Nachtrag 11, F-1825).
var AppID = appID(os.Getenv)

// appID wählt die Kennung: im Flatpak FLATPAK_ID, sonst fest „schnapp“.
func appID(umgebung func(string) string) string {
	if id := umgebung("FLATPAK_ID"); id != "" {
		return id
	}
	return "schnapp"
}

func init() { app.ID = AppID }
