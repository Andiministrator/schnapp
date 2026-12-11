// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"errors"
	"image"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/capture"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/portal"
	"github.com/Andiministrator/schnapp/internal/selection"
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
		// Kritik 11.12. K-2: die übrigen Ausgänge, die der erste Test nicht abdeckte.
		{"Öffnen, ungesichert", Auftrag{Modus: ModusOeffnen, Datei: "x.png"}, func(l *lauf) {
			l.an.editor = func(string, bool, document.Kante) error { return errors.Join(nil, ui.ErrSpeichernHaengt) }
		}, "The editor could not be opened or saved"},
		{"Aufnahme, Editor ungesichert", Auftrag{Modus: ModusBereich, Editor: true}, func(l *lauf) {
			l.overlayErg = ui.OverlayErgebnis{Monitor: 0, Bereich: image.Rect(0, 0, 2, 2)}
			l.an.bearbeiten = func(abgelegt) error { return ui.ErrSpeichernHaengt }
		}, "The editor could not be opened or saved"},
		{"Wiederholen ohne Ebenen", Auftrag{Modus: ModusWiederholen}, func(l *lauf) {
			l.mitErkennung(capture.Erkannt{Schicht: capture.SchichtPortal, Kann: capture.Faehigkeiten{Fenster: true, Alle: true}}, nil)
		}, "own area selection"},
		{"Monitor des letzten Bereichs geändert", Auftrag{Modus: ModusWiederholen}, func(l *lauf) {
			if err := selection.SpeichereLetzten(l.an.letzterPfad, selection.Letzter{Monitor: "B", Groesse: image.Pt(6, 4), Skala: 1, Bereich: image.Rect(2, 0, 5, 2)}); err != nil {
				t.Fatal(err)
			}
			l.q.skala = 2
		}, "The monitor of the last area has changed"},
	} {
		l := neuerLauf(t)
		f.setze(l) // vor melde: mitErkennung setzt eine eigene
		var gemeldet []string
		l.an.melde = func(text string) { gemeldet = append(gemeldet, text) }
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
		f.setze(l2)
		l2.an.melde = func(text string) { t.Errorf("%s mit --json: gemeldet %q", f.name, text) }
		mitJSON := f.t
		mitJSON.JSON = true
		if code, _, _ := l2.fuehre(mitJSON); code == exitOK || code == exitAbgebrochen {
			t.Errorf("%s mit --json: Exit %d, der Fehlerpfad wurde nicht erreicht", f.name, code)
		}
	}
}

// Kritik 11.12. K-2: Ein reiner Fensterfehler nach der Aufnahme bleibt eine Warnung (Exit 0) und meldet nichts.
func TestFensterfehlerNachAufnahmeMeldetNicht(t *testing.T) {
	i18n.Setze(nil)
	l := neuerLauf(t)
	l.an.melde = func(text string) { t.Errorf("gemeldet %q", text) }
	l.overlayErg = ui.OverlayErgebnis{Monitor: 0, Bereich: image.Rect(0, 0, 2, 2)}
	l.an.bearbeiten = func(abgelegt) error { return errors.New("kein Wayland") }
	if code, _, fehler := l.fuehre(Auftrag{Modus: ModusBereich, Editor: true}); code != exitOK || !strings.Contains(fehler, "The editor could not be opened or saved") {
		t.Errorf("Exit %d, stderr %q", code, fehler)
	}
}

// Kritik 11.12. K-1, K-2: die Fehlerausgänge der Scroll-Aufnahme.
func TestScrollFehlerausgaengeAlsBenachrichtigung(t *testing.T) {
	i18n.Setze(nil)
	for _, f := range []struct {
		name   string
		setze  func(l *scrollLauf)
		erwart string
	}{
		{"zu viel Freigabe", func(l *scrollLauf) { l.rollErr = portal.ErrZuVielFreigabe }, "granted more than pointer control"},
		{"Start gescheitert", func(l *scrollLauf) { l.rollErr = errors.New("Bus weg") }, "Could not start scrolling."},
		{"Monitor vor dem Start geändert", func(l *scrollLauf) { l.w.skalaAb = 2 }, "The monitor changed before the scrolling capture began"},
	} {
		l := neuerScrollLauf(t)
		var gemeldet []string
		l.an.melde = func(text string) { gemeldet = append(gemeldet, text) }
		f.setze(l)
		code, _, fehler := l.fuehre()
		if code != exitFehler || !strings.Contains(fehler, f.erwart) {
			t.Errorf("%s: Exit %d, stderr %q", f.name, code, fehler)
		}
		if len(gemeldet) != 1 || !strings.Contains(gemeldet[0], f.erwart) {
			t.Errorf("%s: gemeldet %q", f.name, gemeldet)
		}
	}
}
