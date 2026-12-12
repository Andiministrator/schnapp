// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/i18n"
)

// F-1764: Im Editor ohne Bibliothek ist „New capture“ grau und sagt warum; ohne die Sperre wie bisher.
func TestNeueAufnahmeOhneAblageGrau(t *testing.T) {
	i18n.Setze(nil)
	t.Cleanup(func() { SetzeOhneAblage(false) })
	t.Setenv("WAYLAND_SOCKET", "")
	SetzeOhneAblage(false)
	if g := neueAufnahmeGrau(); g != "" {
		t.Fatalf("ohne Sperre grau: %q", g)
	}
	SetzeOhneAblage(true)
	if g := neueAufnahmeGrau(); !strings.Contains(g, "library folder") {
		t.Errorf("ohne Bibliothek: %q", g)
	}
}
