// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"context"
	"errors"
	"fmt"
	"image/color"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/capture"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

// Farbe vom Bildschirm (ADR-0054): Menü Bearbeiten → „Pick color from screen“ (Strg+Umschalt+P) oder Umschalt+Klick
// auf die Pipette. KWin zeigt sein Fadenkreuz, der Aufruf läuft in einer Goroutine, die Antwort holt das nächste Bild
// ab (bildschirmFarbeAbholen).

// farbeVomBildschirm ist capture.FarbeVomBildschirm; Tests ersetzen es.
var farbeVomBildschirm = capture.FarbeVomBildschirm

type bildschirmFarbeErgebnis struct {
	farbe color.NRGBA
	err   error
}

type bildschirmFarbeZustand struct {
	laeuft  bool
	antwort chan bildschirmFarbeErgebnis
	abbruch context.CancelFunc
}

// bildschirmFarbeStarten beginnt die Farbwahl über KWin. Ein zweiter Start während einer laufenden tut nichts; ruht
// das Bearbeiten, sagt die Fußzeile es. Eine laufende Pipette im Bild endet.
func (e *editor) bildschirmFarbeStarten() {
	z := &e.bfarbe
	if z.laeuft {
		return
	}
	if e.s.Zieht() || e.s.SpeichernLaeuft() || e.s.Ruht() {
		e.meldeNebenbei(i18n.T("Please wait a moment, then try again."), false)
		return
	}
	e.s.BeendePipette()
	if z.antwort == nil {
		z.antwort = make(chan bildschirmFarbeErgebnis, 1)
	}
	ctx, abbruch := context.WithCancel(context.Background())
	z.laeuft, z.abbruch = true, abbruch
	ch, wecker := z.antwort, e.wecker
	go func() {
		c, err := farbeVomBildschirm(ctx)
		ch <- bildschirmFarbeErgebnis{farbe: c, err: err}
		if wecker != nil {
			wecker.Anfordern() // erst nach dem Ablegen der Antwort (F-231)
		}
	}()
}

// bildschirmFarbeAbholen nimmt die Antwort an und übernimmt die Farbe. Rückgabe: ob eine kam.
func (e *editor) bildschirmFarbeAbholen() bool {
	z := &e.bfarbe
	select {
	case r := <-z.antwort: // nil-Kanal: default
		z.laeuft = false
		if z.abbruch != nil {
			z.abbruch()
			z.abbruch = nil
		}
		switch {
		case r.err == nil:
			if !e.s.UebernimmFarbe(r.farbe) {
				e.meldeNebenbei(i18n.T("The color was not applied: editing is paused right now."), true)
				return true
			}
			e.meldeNebenbei(fmt.Sprintf(i18n.T("Picked color %s."), canvas.HexText(r.farbe)), false)
		case errors.Is(r.err, capture.ErrAbgebrochen), errors.Is(r.err, context.Canceled):
		case errors.Is(r.err, capture.ErrKeinFarbwaehler), errors.Is(r.err, capture.ErrFarbwahlLaeuft):
			diagnoseEditor("Farbe vom Bildschirm: %v", r.err)
			e.meldeNebenbei(r.err.Error(), true)
		default:
			diagnoseEditor("Farbe vom Bildschirm: %v", r.err)
			e.meldeNebenbei(i18n.T("Could not pick a color from the screen."), true)
		}
		return true
	default:
		return false
	}
}

// bildschirmFarbeAbbrechen beendet einen laufenden Aufruf (Schließen des Fensters). KWin beendet seine Auswahl dann
// beim nächsten Klick selbst.
func (e *editor) bildschirmFarbeAbbrechen() {
	if z := &e.bfarbe; z.abbruch != nil {
		z.abbruch()
		z.abbruch = nil
	}
}
