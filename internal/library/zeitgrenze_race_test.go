// SPDX-License-Identifier: GPL-3.0-or-later

//go:build race

package library

// Unter dem Race-Detektor bremst Rechenarbeit um den Faktor 9 bis 22 (knowledge/topics/lehren.md); die Grenzen prüfen
// dort nur grobe Ausreißer (F-1558, wie internal/annotate).
const zeitFaktor = 25
