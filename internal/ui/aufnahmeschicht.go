// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"context"
	"fmt"
	"image/color"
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

// farbeJeSchicht wählt den Farbwähler der erkannten Schicht: über das Portal (PickColor), sonst über KWin wie bis
// v0.12.0 (ADR-0079 Punkt 4). Unbekannt bleibt es bei KWin.
func farbeJeSchicht(ctx context.Context) (color.NRGBA, error) {
	schicht.mu.Lock()
	portal := schicht.bekannt && schicht.e.Schicht == capture.SchichtPortal
	schicht.mu.Unlock()
	if portal {
		return farbePortal(ctx)
	}
	return farbeKWin(ctx)
}

// farbePortal und farbeKWin sind die beiden Farbwähler; Tests ersetzen sie.
var (
	farbePortal = capture.FarbeUeberPortal
	farbeKWin   = capture.FarbeVomBildschirm
)

// faehigkeitGrau ist leer, solange keine Schicht bekannt ist oder sie die Fähigkeit hat; sonst text mit dem Namen der
// Schicht.
func faehigkeitGrau(hat func(capture.Faehigkeiten) bool, text string) string {
	schicht.mu.Lock()
	defer schicht.mu.Unlock()
	if !schicht.bekannt || hat(schicht.e.Kann) {
		return ""
	}
	return fmt.Sprintf(text, string(schicht.e.Schicht))
}

// farbeGrau sagt, warum „Pick color from screen“ grau ist (ADR-0079 Punkt 4).
func farbeGrau() string {
	return faehigkeitGrau(func(k capture.Faehigkeiten) bool { return k.Farbe },
		i18n.T("Not available: the capture backend %q has no color picker."))
}

// mauszeigerGrau sagt, warum „Include mouse pointer“ grau ist: Über das Portal entscheidet der Dialog des Desktops
// (ADR-0079 Punkt 4).
func mauszeigerGrau() string {
	return faehigkeitGrau(func(k capture.Faehigkeiten) bool { return k.Mauszeiger },
		i18n.T("Not available: with the capture backend %q the desktop decides whether the mouse pointer is included."))
}
