// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"gioui.org/app"

	"github.com/Andiministrator/schnapp/internal/appid"
)

// Die Kennung der Fenster bei Wayland (xdg_toplevel.app_id) muss zum Namen der Desktop-Datei passen, sonst findet KDE
// das Symbol nicht und zeigt das Wayland-Ersatzsymbol. Gio nähme sonst den Namen der Programmdatei, und ein umbenannter
// Bau (etwa tmp/schnapp-340) verlöre das Symbol (ADR-0017 Nachtrag 10). Im Flatpak ist es die App-ID aus
// /.flatpak-info, nie FLATPAK_ID aus der Umgebung (ADR-0017 Nachtrag 11, F-1825, F-1835); die Auswahl trifft
// internal/appid für Fenster und Hinweise gemeinsam (F-1838).
func init() { setzeKennung() }

// setzeKennung übernimmt appid.Kennung als Fensterkennung; Naht für den Test der Verdrahtung (F-1837).
func setzeKennung() { app.ID = appid.Kennung }
