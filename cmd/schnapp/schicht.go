// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/Andiministrator/schnapp/internal/notify"
	"github.com/Andiministrator/schnapp/internal/ui"
)

// pruefeSchicht erkennt die Aufnahmeschicht und prüft, ob sie den Modus trägt (ADR-0078, ADR-0073 Nachtrag 12). ok
// false: der Lauf endet mit code, die Meldung steht auf stderr und ohne Terminal auch als Benachrichtigung. Das
// Ergebnis bekommt auch ein Editor, der nach der Aufnahme in diesem Prozess öffnet (ADR-0078 Punkt 7).
func (an anschluesse) pruefeSchicht(t Auftrag, fehler io.Writer) (code int, ok bool) {
	if an.erkenne == nil {
		return 0, true
	}
	e, err := an.erkenne(t.Schicht)
	diagnose(fehler, "[capture] backend=%s erzwungen=%v %+v: %v", e.Schicht, e.Erzwungen, e.Kann, err)
	if err != nil {
		an.meldeSchicht(fehler, err.Error())
		return exitFehler, false
	}
	ui.Aufnahmeschicht(e)
	grund := ""
	switch t.Modus {
	case ModusScroll:
		grund = e.OhneScroll()
	case ModusFenster:
		grund = e.OhneFenster()
	}
	if grund != "" {
		an.meldeSchicht(fehler, grund)
		return exitFehler, false
	}
	return 0, true
}

// schichtFuerEditor erkennt vor einem Editor ohne Aufnahme (schnapp DATEI), damit „Scrolling capture“ richtig grau
// ist (ADR-0078 Punkt 7). Scheitert die Erkennung ganz, bleibt der Eintrag an; die neue Aufnahme meldet es selbst.
func (an anschluesse) schichtFuerEditor(t Auftrag, fehler io.Writer) {
	if an.erkenne == nil {
		return
	}
	e, err := an.erkenne(t.Schicht)
	diagnose(fehler, "[capture] backend=%s erzwungen=%v %+v (Editor): %v", e.Schicht, e.Erzwungen, e.Kann, err)
	if e.Schicht != "" {
		ui.Aufnahmeschicht(e)
	}
}

func (an anschluesse) meldeSchicht(fehler io.Writer, text string) {
	fmt.Fprintln(fehler, text)
	if an.melde != nil {
		an.melde(text)
	}
}

// meldeOhneTerminal zeigt text als Benachrichtigung, wenn stderr kein Terminal ist (Aufruf aus dem Menü, ADR-0078
// Punkt 6). Scheitert die Benachrichtigung, bleibt es bei stderr.
func meldeOhneTerminal(text string) {
	if info, err := os.Stderr.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
		return
	}
	ctx, abbruch := context.WithTimeout(context.Background(), 5*time.Second)
	defer abbruch()
	_, _ = notify.Zeige(ctx, "Schnapp", text)
}
