// SPDX-License-Identifier: GPL-3.0-or-later

// Package appid bestimmt die Kennung, unter der Schnapp sich meldet: als Fensterkennung bei Wayland
// (xdg_toplevel.app_id, internal/ui) und als Symbol und desktop-entry der Hinweise (internal/notify). Beide müssen zum
// Namen der Desktop-Datei passen, sonst zeigt die Arbeitsfläche das Ersatzsymbol (ADR-0017 Nachträge 10 und 11).
//
// Nativ heißt die Desktop-Datei schnapp.desktop. Im Flatpak benennt flatpak-builder sie und das Symbol auf die App-ID
// um (rename-desktop-file, rename-icon). Die App-ID kommt aus /.flatpak-info, die flatpak in jedem Sandkasten
// schreibgeschützt anlegt, nicht aus der Umgebung: FLATPAK_ID setzt bei `schnapp mcp` der Agenten-Client, und ein
// fremdes Repo könnte die Hinweise einer Agenten-Aufnahme sonst unter dem Namen eines anderen Programms erscheinen
// lassen (ADR-0030 Nachtrag 4 Punkt 1, F-1835).
package appid

import (
	"os"
	"strings"
)

// Nativ ist die Kennung außerhalb des Flatpak, der Name der Desktop-Datei ohne Endung.
const Nativ = "schnapp"

// Kennung ist die Kennung dieses Prozesses, einmal beim Start bestimmt. Tests dürfen sie setzen und zurücksetzen.
var Kennung = ausInfo(infoDatei)

// infoDatei ist die Datei, die flatpak in jedem Sandkasten anlegt.
const infoDatei = "/.flatpak-info"

// ausInfo liest die App-ID aus einer flatpak-info-Datei; fehlt die Datei oder trägt sie keinen gültigen Namen, gilt
// Nativ.
func ausInfo(pfad string) string {
	roh, err := os.ReadFile(pfad)
	if err != nil {
		return Nativ
	}
	return name(string(roh))
}

// name sucht in einer flatpak-info (Schlüsseldatei wie .desktop) den Schlüssel name im Abschnitt [Application].
func name(inhalt string) string {
	abschnitt := ""
	for _, zeile := range strings.Split(inhalt, "\n") {
		zeile = strings.TrimSpace(zeile)
		if strings.HasPrefix(zeile, "[") && strings.HasSuffix(zeile, "]") {
			abschnitt = zeile
			continue
		}
		if abschnitt != "[Application]" {
			continue
		}
		schluessel, wert, ok := strings.Cut(zeile, "=")
		if ok && strings.TrimSpace(schluessel) == "name" {
			if wert = strings.TrimSpace(wert); gueltig(wert) {
				return wert
			}
			return Nativ
		}
	}
	return Nativ
}

// gueltig prüft nur die grobe Form einer App-ID: mindestens drei Teile, getrennt durch Punkte, jeder aus Buchstaben,
// Ziffern, _ und -, höchstens 255 Zeichen. Die strengeren Regeln von flatpak (etwa keine Ziffer am Anfang eines Teils)
// prüft flatpak selbst, bevor es /.flatpak-info schreibt; hier geht es nur darum, keinen Pfad oder Unsinn als Kennung
// weiterzugeben (F-1842).
func gueltig(id string) bool {
	if id == "" || len(id) > 255 {
		return false
	}
	teile := strings.Split(id, ".")
	if len(teile) < 3 {
		return false
	}
	for _, t := range teile {
		if t == "" {
			return false
		}
		for _, r := range t {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-') {
				return false
			}
		}
	}
	return true
}
