// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !race

package palette

import "time"

// Zeitgrenze der Zeittests im Normalbau; unter -race entfällt sie (zeitgrenze_race_test.go, wie internal/canvas).
const reduzierZeit = 15 * time.Second
