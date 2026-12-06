// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !race

package annotate

// zeitFaktor dehnt die Zeitgrenzen der Tests; ohne Race-Detektor gelten sie wie geschrieben.
const zeitFaktor = 1
