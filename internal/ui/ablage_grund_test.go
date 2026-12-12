// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/library"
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

// F-1770: Ist der Papierkorb eines Datenträgers unsicher, nennt die Meldung den Grund statt nur „another file system“,
// ohne deutschen Innentext.
func TestFehlerGrundKorbUnsicher(t *testing.T) {
	i18n.Setze(nil)
	err := fmt.Errorf("library: %w", fmt.Errorf("%w: %w", library.ErrAnderesDateisystem, library.ErrKorbUnsicher))
	if g := fehlerGrund(err); !strings.Contains(g, "mount options") || strings.Contains(g, "Papierkorb") {
		t.Errorf("Grund %q", g)
	}
	if g := fehlerGrund(fmt.Errorf("library: %w", library.ErrAnderesDateisystem)); g != "the trash is on another file system" {
		t.Errorf("ohne Zusatz: %q", g)
	}
}

// F-1777: Ohne Schreibrecht an der Wurzel nennt die Meldung genau das.
func TestFehlerGrundKorbNichtAnlegbar(t *testing.T) {
	i18n.Setze(nil)
	err := fmt.Errorf("library: %w", fmt.Errorf("%w: %w", library.ErrAnderesDateisystem, library.ErrKorbNichtAnlegbar))
	if g := fehlerGrund(err); !strings.Contains(g, "no write access") || strings.Contains(g, "Papierkorb") {
		t.Errorf("Grund %q", g)
	}
}
