// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"context"
	"errors"
	"io"
	"os"
	"time"

	"golang.org/x/sys/unix"

	"github.com/Andiministrator/schnapp/internal/capture"
	"github.com/Andiministrator/schnapp/internal/notify"
	"github.com/Andiministrator/schnapp/internal/settings"
	"github.com/Andiministrator/schnapp/internal/ui"
)

// pruefeSchicht erkennt die Aufnahmeschicht und prüft, ob sie den Modus trägt (ADR-0078, ADR-0073 Nachtrag 12). ok
// false: der Lauf endet mit code, die Meldung steht auf stderr und ohne Terminal auch als Benachrichtigung. Das
// Ergebnis bekommt auch ein Editor, der nach der Aufnahme in diesem Prozess öffnet (ADR-0078 Punkt 7).
// Die erkannte Schicht öffnet danach die Quelle (ADR-0078 Nachtrag 1 Punkt 2); ohne Erkennung (Tests) bleibt sie der
// Nullwert.
func (an anschluesse) pruefeSchicht(t Auftrag, fehler io.Writer) (e capture.Erkannt, code int, ok bool) {
	if an.erkenne == nil {
		return capture.Erkannt{}, 0, true
	}
	e, err := an.erkenne(context.Background(), t.Schicht)
	diagnose(fehler, "[capture] backend=%s erzwungen=%v unsicher=%v %+v: %v", e.Schicht, e.Erzwungen, e.Unsicher, e.Kann, err)
	if err != nil {
		an.meldeSchicht(t, fehler, err.Error())
		return e, exitFehler, false
	}
	uebergebeSchicht(e)
	if grund := modusGrau(e, t); grund != "" {
		an.meldeSchicht(t, fehler, grund)
		return e, exitFehler, false
	}
	return e, 0, true
}

// modusGrau sagt, warum die Schicht den Modus des Auftrags nicht trägt; leer, wenn sie ihn trägt.
func modusGrau(e capture.Erkannt, t Auftrag) string {
	switch {
	case t.Modus == ModusScroll:
		return e.OhneScroll()
	case t.Modus == ModusFenster:
		return e.OhneFenster()
	case t.Modus == ModusBildschirm && t.Ziel.Wahl == settings.WahlAlle:
		return e.OhneAlle() // ADR-0078 Nachtrag 1 Punkt 4
	}
	return ""
}

// schichtFuerEditor erkennt vor einem Editor ohne Aufnahme (schnapp DATEI), damit „Scrolling capture“ richtig grau
// ist (ADR-0078 Punkt 7). Scheitert die Erkennung (keine Schicht, erzwungene fehlt oder ist nicht gebaut), bleiben die
// Einträge an: Die neue Aufnahme läuft als eigener Aufruf und meldet den Grund selbst, auch als Benachrichtigung
// (Kritik Abschluss S18 K-3 a: sonst stünde am grauen Eintrag eine falsche Begründung).
func (an anschluesse) schichtFuerEditor(ctx context.Context, t Auftrag, fehler io.Writer) {
	if an.erkenne == nil {
		return
	}
	e, err := an.erkenne(ctx, t.Schicht)
	diagnose(fehler, "[capture] backend=%s erzwungen=%v unsicher=%v %+v (Editor): %v", e.Schicht, e.Erzwungen, e.Unsicher, e.Kann, err)
	if uebernimmtEditor(e, err) {
		uebergebeSchicht(e)
	}
}

// uebernimmtEditor sagt, ob ein Editor ohne Aufnahme das Ergebnis der Erkennung übernimmt. Erkannt, aber nicht gebaut
// (automatisch gewählt): die Fähigkeiten sind bekannt, der Editor graut danach aus (Verify Abschluss S18 N-2). Nichts
// übernimmt er bei Fehlschlägen ohne verlässliche Fähigkeiten und bei einer unsicheren Erkennung: Sonst bliebe ein
// einmal langsamer Bus für die ganze Sitzung als falsch grauer Eintrag stehen (ADR-0078 Nachtrag 1 Punkt 5).
func uebernimmtEditor(e capture.Erkannt, err error) bool {
	if e.Unsicher {
		return false
	}
	return err == nil || errors.Is(err, capture.ErrSchichtNichtGebaut) && !e.Erzwungen
}

// meldeSchicht schreibt text nach stderr und zeigt ihn als Benachrichtigung, wenn niemand stderr liest (ADR-0078
// Punkt 6). Agenten-Aufrufe (--json, --output) lesen ihr Ergebnis selbst und bekommen keine Benachrichtigung.
// Dieselbe Bedingung wie meldeText (aufnehmen.go), darum darüber (Kritik 11.12. K-8).
func (an anschluesse) meldeSchicht(t Auftrag, fehler io.Writer, text string) {
	an.meldeText(t, fehler, text)
}

// meldeOhneTerminal zeigt text als Benachrichtigung, wenn stderr kein Terminal ist (Aufruf aus dem Menü, stderr nach
// /dev/null; ADR-0078 Punkt 6). Scheitert die Benachrichtigung, bleibt es bei stderr.
func meldeOhneTerminal(text string) {
	if istTerminal(int(os.Stderr.Fd())) {
		return
	}
	zeigeMeldung(text)
}

// istTerminal fragt den Terminal-Zustand ab (TCGETS): Nur ein echtes Terminal antwortet, /dev/null und Pipes nicht
// (Kritik Abschluss S18 K-1: der Test auf ein Zeichengerät hielt /dev/null für ein Terminal).
var istTerminal = func(fd int) bool {
	_, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	return err == nil
}

// zeigeMeldung zeigt text als Benachrichtigung; Tests ersetzen sie.
var zeigeMeldung = func(text string) {
	ctx, abbruch := context.WithTimeout(context.Background(), 5*time.Second)
	defer abbruch()
	_, _ = notify.Zeige(ctx, "Schnapp", text)
}

// uebergebeSchicht gibt das Ergebnis der Erkennung an den Editor (ui.Aufnahmeschicht); Tests ersetzen sie.
var uebergebeSchicht = ui.Aufnahmeschicht
