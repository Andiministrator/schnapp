// SPDX-License-Identifier: GPL-3.0-or-later

//go:build race

package palette

import "time"

// Unter dem Race-Detektor ist die Zeitgrenze 0: gemessen und geloggt, nicht geprüft (der Detektor bremst um ein
// Vielfaches; die CI lief rot, 06.12.2026).
const reduzierZeit time.Duration = 0
