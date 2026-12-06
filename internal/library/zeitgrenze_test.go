// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !race

package library

// zeitFaktor dehnt die Zeitgrenzen der Tests, die eine Leistungszusage prüfen; ohne Race-Detektor gelten sie wie
// geschrieben. Fristen gegen Hänger (Warten auf Sperre, Marke, Kind) bleiben ungedehnt (F-1558).
const zeitFaktor = 1
