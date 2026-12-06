// SPDX-License-Identifier: GPL-3.0-or-later

//go:build race

package annotate

// Unter dem Race-Detektor bremst Rechenarbeit um den Faktor 9 bis 22 (knowledge/topics/lehren.md); im CI-Runner lag
// TestFormLeerZaehltAufwand bei 3,01 s gegen 3 s (06.12.2026). Die Grenzen prüfen dort nur grobe Ausreißer.
const zeitFaktor = 25
