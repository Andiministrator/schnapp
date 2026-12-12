// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Datei → „New capture“ (Strg+N, ADR-0046 Punkt 7): startet dasselbe Programm mit NeueAufnahmeArgument als abgelösten
// Prozess.
// Er nimmt auf wie der globale Kurzbefehl (Bereich als Voreinstellung, [capture] delay und cursor liest er selbst),
// legt in der Bibliothek ab und öffnet ein eigenes Editorfenster. Dieses Fenster minimiert sich vorher, damit es nicht
// in der Aufnahme steht (ADR-0046 Nachtrag 3, Karte #395); zurück kommt es über die Taskleiste.

import (
	"os"
	"os/exec"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"

	"gioui.org/app"
	"gioui.org/io/system"

	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/wlclip"
)

// NeueAufnahmeArgument ist das Argument, mit dem Strg+N das eigene Programm startet: cmd/schnapp schließt damit erst die
// geerbten Deskriptoren ohne CLOEXEC und nimmt dann auf wie ohne Argumente (Kritik K-7).
const NeueAufnahmeArgument = "--internal-new-capture"

// neueAufnahmeSperre: So lange nach einem Start startet Strg+N keinen weiteren Prozess (Kritik K-2: gehaltene Taste
// wiederholt den Tastendruck, ein Doppelklick im Menü ebenso).
var neueAufnahmeSperre = 3 * time.Second

// neueAufnahmeProgramm liefert das eigene Programm; Naht für Tests.
var neueAufnahmeProgramm = os.Executable

// neueAufnahmeStufen sind die Verzögerungen der Einträge „New capture in N s“ im Menü Datei, wie die Stufen der
// Einstellungstafel (ADR-0042 Nachtrag 2).
var neueAufnahmeStufen = [...]int{3, 5, 10}

// neueAufnahmeArgumente liefert die Argumente des neuen Prozesses: sek > 0 gibt --delay=SEK mit (vor [capture] delay),
// sonst gilt die Einstellung (ADR-0042 Nachtrag 2 Punkt 2).
func neueAufnahmeArgumente(sek int) []string {
	if sek > 0 {
		return []string{NeueAufnahmeArgument, "--delay=" + strconv.Itoa(sek)}
	}
	return []string{NeueAufnahmeArgument}
}

// neueLangeSeiteArgumente liefert die Argumente für „Scrolling capture“ im Menü Datei (ADR-0046 Nachtrag 5): wie Strg+N,
// dazu --scroll; ohne eigene Verzögerungsstufen — [capture] delay gilt wie bei der Desktop-Aktion (dann mit dem Hinweis,
// den Zeiger während des Countdowns auf die Seite zu legen, ADR-0073 Nachtrag 8).
func neueLangeSeiteArgumente() []string { return []string{NeueAufnahmeArgument, "--scroll"} }

// neueAufnahmeStart startet programm abgelöst mit args und holt es nach dem Ende ab (kein Zombie); Naht für Tests.
var neueAufnahmeStart = func(programm string, args []string) error {
	c := exec.Command(programm, args...)
	c.Dir = "/"
	// Eigene Sitzung: Ein Strg+C im Terminal dieses Fensters trifft die neue Aufnahme nicht, und sie überlebt das
	// Schließen dieses Fensters. Ein- und Ausgabe leer (der neue Prozess schreibt den Pfad der Aufnahme auf stdout);
	// die Fehlerausgabe nur zur Diagnose, sonst schriebe er nach dem Schließen des Terminals ins Leere, und nie in eine
	// Pipe: `schnapp 2>&1 | tee` endete sonst erst mit dem zweiten Fenster (wie beim Halter, F-325; Kritik K-6).
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if stderrWeitergeben(os.Getenv("SCHNAPP_DEBUG") != "", wlclip.IstPipe(2)) {
		c.Stderr = os.Stderr
	}
	if err := c.Start(); err != nil {
		return err
	}
	go func() { _ = c.Wait() }() // Ende abholen; Abbruch im Overlay (Exit 3) ist kein Fehler dieses Fensters
	return nil
}

// stderrWeitergeben entscheidet, ob die neue Aufnahme die Fehlerausgabe erbt: nur zur Diagnose und nie als Pipe (F-1012).
func stderrWeitergeben(debug, pipe bool) bool { return debug && !pipe }

// ohneAblage: Der Editor läuft ohne Bibliothek, weil [library] folder oder name ungültig ist (F-1749). Eine neue
// Aufnahme scheiterte dann an der Vorabprüfung, das minimierte Fenster bliebe verschwunden (F-1764).
var ohneAblage atomic.Bool

// SetzeOhneAblage legt fest, ob der nächste Editor ohne Bibliothek läuft (cmd/schnapp, oeffneOhneBibliothek).
func SetzeOhneAblage(an bool) { ohneAblage.Store(an) }

// OhneAblage liefert die Einstellung von SetzeOhneAblage (für Tests der Verdrahtung).
func OhneAblage() bool { return ohneAblage.Load() }

// neueAufnahmeGrau ist der Grund, warum „New capture“ nicht geht (leer: geht): Mit geerbtem WAYLAND_SOCKET fände der
// neue Prozess den Compositor nicht sicher (wie der Halter der Zwischenablage, ADR-0024 Nachtrag 5).
// Ohne Bibliothek ebenso nicht (ohneAblage).
func neueAufnahmeGrau() string {
	if ohneAblage.Load() {
		return i18n.T("Not available: the library folder is not allowed. Correct it under Settings, Library, and start Schnapp again.")
	}
	if wlclip.HalterMoeglich(os.Getenv) != nil {
		return i18n.T("Not available: this window was started on an inherited Wayland connection.")
	}
	return ""
}

// neueAufnahme startet die neue Aufnahme mit den Argumenten args (neueAufnahmeArgumente, neueLangeSeiteArgumente);
// scheitert der Start, sagt es die Fußzeile.
func (e *editor) neueAufnahme(args []string) {
	if neueAufnahmeGrau() != "" || e.erzwungen || e.s.SignalVorgemerkt() {
		return
	}
	if !e.neuGestartet.IsZero() && time.Since(e.neuGestartet) < neueAufnahmeSperre {
		return // eben gestartet; die Fußzeile sagt es schon
	}
	programm, err := neueAufnahmeProgramm()
	if err == nil {
		// Erst minimieren, dann starten (ADR-0046 Nachtrag 3): Ohne Animation blendet KWin das Fenster in < 150 ms aus;
		// mit Minimier-Animation wartet der neue Prozess vorher minimierPause (cmd/schnapp, Nachtrag 4). Scheitert der
		// Start, bleibt es minimiert; die Fußzeile sagt es, sobald es zurück ist.
		minimiert := e.fensterModus != app.Fullscreen // Gio minimiert ein Vollbild nicht (Kritik 03.12. K-5)
		if minimiert {
			e.minimieren()
		}
		err = neueAufnahmeStart(programm, args)
		if err == nil && !minimiert {
			e.neuGestartet = time.Now()
			e.meldeNebenbei(i18n.T("Starting a new capture…"), false)
			return
		}
	}
	if err != nil {
		diagnoseEditor("Neue Aufnahme: %v", err)
		e.meldeNebenbei(i18n.T("Could not start a new capture."), true)
		return
	}
	e.neuGestartet = time.Now()
	e.meldeNebenbei(i18n.T("Starting a new capture… This window is minimized; bring it back from the task bar."), false)
}

// minimieren minimiert das Fenster in der eigenen Schleife (Naht perform für Tests ohne Fenster).
func (e *editor) minimieren() {
	if e.perform != nil {
		e.perform(system.ActionMinimize)
		return
	}
	if e.w != nil {
		e.w.Perform(system.ActionMinimize)
	}
}
