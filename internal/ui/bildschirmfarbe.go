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
	sitzung *canvas.Sitzung // Sitzung beim Start: Nach einem Wechsel der Aufnahme gilt die Antwort nicht (F-1135)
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
	z.laeuft, z.abbruch, z.sitzung = true, abbruch, e.s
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
		start := z.sitzung
		z.sitzung = nil
		switch {
		case e.s != start:
			// Inzwischen ist eine andere Aufnahme offen: Die Farbe war für die alte gedacht (F-1135).
			diagnoseEditor("Farbe vom Bildschirm: Antwort nach Wechsel der Aufnahme verworfen")
		case r.err == nil:
			if !e.s.UebernimmFarbe(r.farbe) {
				e.meldeNebenbei(i18n.T("The color was not applied: editing is paused right now."), true)
				return true
			}
			e.meldeNebenbei(fmt.Sprintf(i18n.T("Picked color %s."), canvas.HexText(r.farbe)), false)
		case errors.Is(r.err, capture.ErrAbgebrochen), errors.Is(r.err, context.Canceled):
		default:
			diagnoseEditor("Farbe vom Bildschirm: %v", r.err)
			e.meldeNebenbei(bildschirmFarbeFehlerText(r.err), true)
		}
		return true
	default:
		return false
	}
}

// bildschirmFarbeFehlerText ist die Meldung zu einem Fehler der Farbwahl, übersetzt und ohne Paketpräfix (F-1140).
// Nach Ablauf der Frist wählt KWin womöglich noch; Esc beendet die Auswahl dort (F-1138).
func bildschirmFarbeFehlerText(err error) string {
	switch {
	case errors.Is(err, capture.ErrKeinFarbwaehler):
		return i18n.T("KWin offers no color picker here. It needs KDE Plasma on Wayland with OpenGL compositing.")
	case errors.Is(err, capture.ErrFarbwahlLaeuft):
		return i18n.T("A color pick is already in progress. Finish it with a click or cancel it with Esc, then try again.")
	case errors.Is(err, context.DeadlineExceeded):
		return i18n.T("Picking a color took too long. If KWin still shows its crosshair, press Esc there.")
	}
	return i18n.T("Could not pick a color from the screen.")
}

// bildschirmFarbeAbbrechen beendet einen laufenden Aufruf (Schließen des Fensters). KWin beendet seine Auswahl dann
// beim nächsten Klick selbst.
func (e *editor) bildschirmFarbeAbbrechen() {
	if z := &e.bfarbe; z.abbruch != nil {
		z.abbruch()
		z.abbruch = nil
	}
}
