// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"testing"

	"github.com/Andiministrator/schnapp/internal/canvas"
)

// TestBereichGrundTextVollstaendig: Jeder Grund, aus dem eine Handlung am Bereich nicht geht, hat eine eigene Meldung
// (F-1441: eine Form ohne Pixelmitte hieß vorher „nichts vom Bild“).
func TestBereichGrundTextVollstaendig(t *testing.T) {
	gesehen := map[string]canvas.BereichGrund{}
	for g := canvas.BereichKeinLasso; g <= canvas.BereichFormLeer; g++ {
		s := bereichGrundText(g)
		if s == "" {
			t.Errorf("Grund %d ohne Meldung", g)
		}
		if vor, da := gesehen[s]; da {
			t.Errorf("Grund %d und %d mit derselben Meldung %q", vor, g, s)
		}
		gesehen[s] = g
	}
}
