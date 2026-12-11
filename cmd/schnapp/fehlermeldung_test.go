// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"errors"
	"image"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/ui"
)

// F-1686: Jeder Ausgang der Kommandozeile mit Exit ≠ 0 geht wie meldeFehler (F-1673) auch als Benachrichtigung hinaus,
// nicht nur die Fehler der Aufnahmeschicht. Wer über ein Tastenkürzel oder „Öffnen mit“ startet, liest kein stderr.
// Die Benachrichtigung trägt denselben Text wie stderr.
func TestFehlerausgaengeAlsBenachrichtigung(t *testing.T) {
	i18n.Setze(nil)
	for _, f := range []struct {
		name   string
		t      Auftrag
		setze  func(l *lauf)
		erwart string
	}{
		{"kein Zustandsordner", Auftrag{Modus: ModusWiederholen}, func(l *lauf) { l.an.letzterPfad = "" }, "No state directory"},
		{"kein letzter Bereich", Auftrag{Modus: ModusWiederholen}, func(*lauf) {}, "No area to repeat yet"},
		{"Monitore nicht abfragbar", Auftrag{Modus: ModusBereich}, func(l *lauf) {
			l.an.monitore = func() ([]ui.Monitor, error) { return nil, errors.New("Wayland weg") }
		}, "Could not query the monitors: Wayland weg"},
		{"keine Monitore", Auftrag{Modus: ModusBereich}, func(l *lauf) {
			l.an.monitore = func() ([]ui.Monitor, error) { return nil, nil }
		}, "No monitors found."},
		{"Auswahl außerhalb", Auftrag{Modus: ModusBereich}, func(l *lauf) {
			l.overlayErg = ui.OverlayErgebnis{Monitor: 0, Bereich: image.Rect(3, 2, 9, 9)}
		}, "The selection is outside the captured image."},
		{"Ablegen gescheitert", Auftrag{Modus: ModusBereich}, func(l *lauf) {
			l.overlayErg = ui.OverlayErgebnis{Monitor: 0, Bereich: image.Rect(0, 0, 2, 2)}
			l.ablegenErr = errors.New("Platte voll")
		}, "Could not save the screenshot"},
		{"Datei nicht zu öffnen", Auftrag{Modus: ModusOeffnen, Datei: "x.png"}, func(l *lauf) {
			l.an.editor = func(string, bool, document.Kante) error { return errors.New("gibt es nicht") }
		}, "Cannot open x.png"},
	} {
		l := neuerLauf(t)
		var gemeldet []string
		l.an.melde = func(text string) { gemeldet = append(gemeldet, text) }
		f.setze(l)
		code, _, fehler := l.fuehre(f.t)
		if code == exitOK || code == exitAbgebrochen {
			t.Errorf("%s: Exit %d, erwartet einen Fehler", f.name, code)
		}
		if !strings.Contains(fehler, f.erwart) {
			t.Errorf("%s: stderr %q, erwartet %q", f.name, fehler, f.erwart)
		}
		if len(gemeldet) != 1 || !strings.Contains(gemeldet[0], f.erwart) || !strings.Contains(fehler, gemeldet[0]) {
			t.Errorf("%s: gemeldet %q, erwartet genau eine Meldung mit %q wie auf stderr", f.name, gemeldet, f.erwart)
		}
		// Agenten-Aufrufe lesen ihr Ergebnis selbst: keine Benachrichtigung (wie F-1673).
		l2 := neuerLauf(t)
		l2.an.melde = func(text string) { t.Errorf("%s mit --json: gemeldet %q", f.name, text) }
		f.setze(l2)
		mitJSON := f.t
		mitJSON.JSON = true
		l2.fuehre(mitJSON)
	}
}
