// SPDX-License-Identifier: GPL-3.0-or-later

//go:build race

package countdown

// Unter dem Race-Detektor kamen im CI-Runner nur 18 Bilder in 2 s (Sitzungs-Kritik B-2, rot seit 7c10653b, wackelig):
// dort wird nur geprüft, dass überhaupt gezeichnet wird.
const mindestBilder = 1
