// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"sync"

	"github.com/Andiministrator/schnapp/internal/capture"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

// schicht ist das Ergebnis der Erkennung der Aufnahmeschicht, das der Editor übernimmt (ADR-0078 Punkt 7). Solange
// keines übergeben wurde, graut der Editor nichts deshalb aus: Die neue Aufnahme läuft als eigener Aufruf und meldet
// selbst, was fehlt.
var schicht struct {
	mu      sync.Mutex
	e       capture.Erkannt
	bekannt bool
}

// Aufnahmeschicht übergibt dem Editor die erkannte Aufnahmeschicht; der Aufrufer erkennt einmal je Lauf, vor dem
// Editor (ADR-0078 Punkt 7).
func Aufnahmeschicht(e capture.Erkannt) {
	schicht.mu.Lock()
	defer schicht.mu.Unlock()
	schicht.e, schicht.bekannt = e, true
}

// langeSeiteGrau sagt, warum „Scrolling capture“ grau ist; leer, wenn es geht (ADR-0073 Nachtrag 12).
func langeSeiteGrau() string {
	if g := neueAufnahmeGrau(); g != "" {
		return g
	}
	schicht.mu.Lock()
	defer schicht.mu.Unlock()
	if !schicht.bekannt {
		return ""
	}
	return schicht.e.OhneScroll()
}

// schichtName ist der Name einer Aufnahmeschicht in der Tafel.
func schichtName(s capture.Schicht) string {
	switch s {
	case capture.SchichtKWin:
		return "KWin"
	case capture.SchichtWlroots:
		return i18n.T("wlroots protocols")
	case capture.SchichtPortal:
		return i18n.T("Desktop portal")
	}
	return string(s)
}
