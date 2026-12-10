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

// Farbe vom Bildschirm (ADR-0054): Menü Bearbeiten → „Pick color from screen“ (Strg+Umschalt+P) oder ein Klick auf
// die Pipette (seit Nachtrag 2; Umschalt+Klick nimmt das genaue Pixel aus dem Bild). KWin zeigt sein Fadenkreuz, der
// Aufruf läuft in einer Goroutine, die Antwort holt das nächste Bild ab (bildschirmFarbeAbholen).

// farbeVomBildschirm ist der Farbwähler der erkannten Schicht (farbeJeSchicht, ADR-0079 Punkt 4); Tests ersetzen es.
var farbeVomBildschirm = farbeJeSchicht

type bildschirmFarbeErgebnis struct {
	farbe color.NRGBA
	err   error
}

type bildschirmFarbeZustand struct {
	laeuft  bool
	antwort chan bildschirmFarbeErgebnis
	abbruch context.CancelFunc
	sitzung *canvas.Sitzung // Sitzung beim Start: Nach einem Wechsel der Aufnahme gilt die Antwort nicht (F-1135)
	// ausPipette: gestartet über einen Klick auf die Pipette; fehlt KWins Farbwähler, beginnt dann die Pipette im Bild
	// (ADR-0054 Nachtrag 2 Punkt 3). ohne: KWin hat hier keinen Farbwähler, weitere Klicks gehen gleich ins Bild.
	ausPipette, ohne bool
}

// pipetteKlick ist ein Klick auf die Pipette (ADR-0054 Nachtrag 2): mit Umschalt die Pipette im Bild, ohne die Farbwahl
// über den ganzen Bildschirm. Läuft die Pipette im Bild, beendet der Klick sie; fehlt KWins Farbwähler (gemerkt), geht
// er gleich ins Bild.
func (e *editor) pipetteKlick(umschalt bool) {
	if umschalt || e.s.PipetteLaeuft() || e.bfarbe.ohne {
		e.s.SchaltePipette()
		return
	}
	e.bildschirmFarbeStarten()
	if e.bfarbe.laeuft {
		e.bfarbe.ausPipette = true
	}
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
	z.laeuft, z.abbruch, z.sitzung, z.ausPipette = true, abbruch, e.s, false
	// Die Naht vor dem Start lesen: Die Goroutine kann einen Test überleben, dessen Nachfolger sie umsetzt (Race in
	// der CI seit 61dcdf48, F-1515).
	ch, wecker, waehle := z.antwort, e.wecker, farbeVomBildschirm
	go func() {
		c, err := waehle(ctx)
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
		start, ausPipette := z.sitzung, z.ausPipette
		z.sitzung, z.ausPipette = nil, false
		switch {
		case e.s != start:
			// Inzwischen ist eine andere Aufnahme offen: Die Farbe war für die alte gedacht (F-1135).
			diagnoseEditor("Farbe vom Bildschirm: Antwort nach Wechsel der Aufnahme verworfen")
		case r.err == nil:
			z.ohne = false // KWins Farbwähler geht wieder (Kritik B-7)
			if !e.s.UebernimmFarbe(r.farbe) {
				e.meldeNebenbei(i18n.T("The color was not applied: editing is paused right now."), true)
				return true
			}
			e.meldeNebenbei(fmt.Sprintf(i18n.T("Picked color %s."), canvas.HexText(r.farbe)), false)
		case errors.Is(r.err, capture.ErrAbgebrochen), errors.Is(r.err, context.Canceled):
		case ausPipette && errors.Is(r.err, capture.ErrKeinFarbwaehler):
			// Ohne KWins Farbwähler nimmt der Klick auf die Pipette die Farbe im Bild (ADR-0054 Nachtrag 2 Punkt 3).
			z.ohne = true
			if !e.s.PipetteLaeuft() && !e.s.SchaltePipette() { // Bearbeiten ruht gerade (Kritik B-8)
				e.meldeNebenbei(i18n.T("Please wait a moment, then try again."), false)
				return true
			}
			e.meldeNebenbei(i18n.T("This desktop offers no screen color picker; click in the image to pick a color."), false)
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
