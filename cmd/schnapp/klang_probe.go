// SPDX-License-Identifier: GPL-3.0-or-later

//go:build probe

package main

// Im Probe-Build bleibt die Aufnahme still: Der virtuelle KWin von scripts/probe.sh läuft in der Sitzung des Menschen,
// ein Geräusch käme aus dessen Lautsprechern (ADR-0066).
func init() { ohneKlang = true }
