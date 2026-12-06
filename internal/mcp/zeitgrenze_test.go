// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !race

package mcp

// zeitFaktor dehnt die Zeitgrenzen der Tests, die eine Leistungszusage prüfen; ohne Race-Detektor gelten sie wie
// geschrieben (normID, streiche; F-1558).
const zeitFaktor = 1
