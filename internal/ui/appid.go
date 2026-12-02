// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import "gioui.org/app"

// AppID ist die Kennung der Fenster bei Wayland (xdg_toplevel.app_id). Sie muss zum Namen der Desktop-Datei
// schnapp.desktop passen, sonst findet KDE das Symbol nicht und zeigt das Wayland-Ersatzsymbol. Gio nähme sonst den
// Namen der Programmdatei, und ein umbenannter Bau (etwa tmp/schnapp-340) verlöre das Symbol (ADR-0017 Nachtrag 10).
const AppID = "schnapp"

func init() { app.ID = AppID }
