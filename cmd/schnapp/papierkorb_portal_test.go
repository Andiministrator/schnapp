// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/library"
)

// Kritik S21 K-2: Das Programm bindet das Papierkorb-Portal an die Bibliothek an (sonst bliebe im Flatpak jede
// Aufnahme liegen), reicht den Deskriptor durch und gibt dem Ruf eine Frist von höchstens zehn Sekunden.
func TestPapierkorbPortalVerdrahtet(t *testing.T) {
	if library.PortalPapierkorb == nil {
		t.Fatal("library.PortalPapierkorb ist nicht gesetzt")
	}
	alt := inDenPapierkorb
	t.Cleanup(func() { inDenPapierkorb = alt })
	gerufen := -1
	var rest time.Duration
	inDenPapierkorb = func(ctx context.Context, fd int) error {
		gerufen = fd
		frist, ok := ctx.Deadline()
		if !ok {
			t.Error("Ruf ohne Frist")
		}
		rest = time.Until(frist)
		return errors.New("Test")
	}
	if err := library.PortalPapierkorb(7); err == nil || gerufen != 7 {
		t.Fatalf("Ruf: %v, Deskriptor %d", err, gerufen)
	}
	if rest <= 0 || rest > 10*time.Second {
		t.Errorf("Frist %v, Soll höchstens 10 s", rest)
	}
}
