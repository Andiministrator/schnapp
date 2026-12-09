// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/capture"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// kwinMitEbenen ist die Erkennung unter KDE: alles da.
var kwinMitEbenen = capture.Erkannt{Schicht: capture.SchichtKWin,
	Kann: capture.Faehigkeiten{Still: true, Fenster: true, Alle: true, Mauszeiger: true, Farbe: true, Ebenen: true}}

// mitErkennung setzt eine feste Erkennung und zählt Aufrufe und Benachrichtigungen.
func (l *lauf) mitErkennung(e capture.Erkannt, err error) (wahlen *[]capture.Schicht, gemeldet *[]string) {
	var w []capture.Schicht
	var m []string
	l.an.erkenne = func(wahl capture.Schicht) (capture.Erkannt, error) { w = append(w, wahl); return e, err }
	l.an.melde = func(text string) { m = append(m, text) }
	return &w, &m
}

// ADR-0073 Nachtrag 12: Ohne stille Aufnahme endet --scroll vor der Bereichswahl, mit Meldung und Exit 1; ohne
// Terminal zusätzlich als Benachrichtigung (ADR-0078 Punkt 6). Nichts wird aufgenommen.
func TestScrollOhneStill(t *testing.T) {
	l := neuerLauf(t)
	_, gemeldet := l.mitErkennung(capture.Erkannt{Schicht: capture.SchichtPortal, Kann: capture.Faehigkeiten{Alle: true, Ebenen: true}}, nil)
	rollen := 0
	l.an.rollen = func(context.Context, io.Writer) (scrollRoller, error) {
		rollen++
		return nil, errors.New("nicht erwartet")
	}
	code, aus, fehler := l.fuehre(Auftrag{Modus: ModusScroll, Verzoegerung: 3})
	if code != exitFehler || aus != "" || !strings.Contains(fehler, `"portal"`) {
		t.Fatalf("Exit %d, stdout %q, stderr %q", code, aus, fehler)
	}
	if len(*gemeldet) != 1 || !strings.Contains((*gemeldet)[0], `"portal"`) {
		t.Errorf("Benachrichtigung %q", *gemeldet)
	}
	if rollen != 0 || len(l.overlayMod) != 0 || len(l.q.aufrufe) != 0 || len(l.abgelegt) != 0 {
		t.Errorf("trotzdem begonnen: rollen %d, Overlay %v, Aufnahmen %v, abgelegt %d", rollen, l.overlayMod, l.q.aufrufe, len(l.abgelegt))
	}
}

// ADR-0073 Nachtrag 12: Ohne layer-shell gibt es keine Plakette zum Beenden, also keine Scroll-Aufnahme.
func TestScrollOhneEbenen(t *testing.T) {
	l := neuerLauf(t)
	l.mitErkennung(capture.Erkannt{Schicht: capture.SchichtKWin, Kann: capture.Faehigkeiten{Still: true, Fenster: true}}, nil)
	code, _, fehler := l.fuehre(Auftrag{Modus: ModusScroll})
	if code != exitFehler || !strings.Contains(fehler, "layer-shell") || len(l.overlayMod) != 0 {
		t.Fatalf("Exit %d, stderr %q, Overlay %v", code, fehler, l.overlayMod)
	}
}

// ADR-0078 Punkt 6: Eine Schicht ohne Fensterwahl lehnt --window ab; der Bildschirm geht weiter.
func TestFensterOhneFensterwahl(t *testing.T) {
	l := neuerLauf(t)
	l.mitErkennung(capture.Erkannt{Schicht: capture.SchichtWlroots, Kann: capture.Faehigkeiten{Still: true, Ebenen: true}}, nil)
	code, _, fehler := l.fuehre(Auftrag{Modus: ModusFenster})
	if code != exitFehler || !strings.Contains(fehler, `"wlroots"`) || len(l.q.aufrufe) != 0 {
		t.Fatalf("Exit %d, stderr %q, Aufnahmen %v", code, fehler, l.q.aufrufe)
	}
	code, _, fehler = l.fuehre(Auftrag{Modus: ModusBildschirm, Ziel: Bildschirmziel{Name: "A"}})
	if code != exitOK {
		t.Fatalf("Bildschirm: Exit %d, stderr %q", code, fehler)
	}
}

// ADR-0078 Punkte 3 und 4: Die Wahl aus [capture] backend kommt bei der Erkennung an; scheitert sie, endet der Lauf
// vor der Quelle mit der Meldung der Erkennung und Exit 1.
func TestSchichtFehlt(t *testing.T) {
	l := neuerLauf(t)
	wahlen, gemeldet := l.mitErkennung(capture.Erkannt{}, errors.New("No supported way to take screenshots on this desktop"))
	quelle := 0
	l.an.quelle = func() (capture.Quelle, error) { quelle++; return l.q, nil }
	code, _, fehler := l.fuehre(Auftrag{Modus: ModusBereich, Schicht: capture.SchichtWlroots})
	if code != exitFehler || !strings.Contains(fehler, "No supported way") || quelle != 0 {
		t.Fatalf("Exit %d, stderr %q, Quelle %d-mal", code, fehler, quelle)
	}
	if len(*wahlen) != 1 || (*wahlen)[0] != capture.SchichtWlroots {
		t.Errorf("Wahl %v, erwartet [wlroots]", *wahlen)
	}
	if len(*gemeldet) != 1 {
		t.Errorf("Benachrichtigung %q", *gemeldet)
	}
}

// Mit allen Fähigkeiten läuft die Aufnahme wie bisher, genau eine Erkennung je Lauf, ohne Benachrichtigung.
func TestSchichtTraegt(t *testing.T) {
	l := neuerLauf(t)
	wahlen, gemeldet := l.mitErkennung(kwinMitEbenen, nil)
	code, _, fehler := l.fuehre(Auftrag{Modus: ModusFenster})
	if code != exitOK || len(*wahlen) != 1 || len(*gemeldet) != 0 {
		t.Fatalf("Exit %d, stderr %q, Erkennungen %d, Benachrichtigungen %q", code, fehler, len(*wahlen), *gemeldet)
	}
}

// Plane übernimmt [capture] backend in den Auftrag.
func TestPlaneSchicht(t *testing.T) {
	e := settings.Voreinstellungen()
	e.Schicht = "portal"
	if s := plane(Aufruf{Modus: ModusBereich}, e).Schicht; s != capture.SchichtPortal {
		t.Errorf("Schicht %q", s)
	}
}

// Kritik Abschluss S18 K-1: Ohne Terminal (auch /dev/null) kommt die Benachrichtigung, mit Terminal nicht.
func TestMeldeOhneTerminal(t *testing.T) {
	altT, altZ := istTerminal, zeigeMeldung
	t.Cleanup(func() { istTerminal, zeigeMeldung = altT, altZ })
	var gezeigt []string
	zeigeMeldung = func(s string) { gezeigt = append(gezeigt, s) }
	istTerminal = func(int) bool { return true }
	meldeOhneTerminal("a")
	istTerminal = func(int) bool { return false }
	meldeOhneTerminal("b")
	if len(gezeigt) != 1 || gezeigt[0] != "b" {
		t.Errorf("gezeigt %q, erwartet [b]", gezeigt)
	}
	// /dev/null ist ein Zeichengerät, aber kein Terminal.
	f, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if altT(int(f.Fd())) {
		t.Error("/dev/null gilt als Terminal")
	}
}

// Aus dem Editor gestartet (Strg+N), meldet eine fehlende Schicht immer eine Benachrichtigung (K-1).
func TestMitPauseMeldetImmer(t *testing.T) {
	alt := zeigeMeldung
	t.Cleanup(func() { zeigeMeldung = alt })
	var gezeigt []string
	zeigeMeldung = func(s string) { gezeigt = append(gezeigt, s) }
	an := mitPause(anschluesse{melde: func(string) { t.Error("alte Meldung gerufen") }}, true, func(time.Duration) {})
	an.melde("x")
	if len(gezeigt) != 1 {
		t.Errorf("gezeigt %q", gezeigt)
	}
	if an := mitPause(anschluesse{}, true, func(time.Duration) {}); an.melde != nil {
		t.Error("ohne Melder (Tests) bleibt melde nil")
	}
}

// Agenten-Aufrufe (--json, --output) lesen ihr Ergebnis selbst: keine Benachrichtigung (K-1).
func TestSchichtAgentenOhneBenachrichtigung(t *testing.T) {
	for _, a := range []Auftrag{{Modus: ModusBereich, JSON: true}, {Modus: ModusBereich, Ausgabe: filepath.Join(t.TempDir(), "x.png")}} {
		l := neuerLauf(t)
		_, gemeldet := l.mitErkennung(capture.Erkannt{}, errors.New("No supported way"))
		if code, _, _ := l.fuehre(a); code != exitFehler || len(*gemeldet) != 0 {
			t.Errorf("%+v: Exit %d, Benachrichtigungen %q", a, code, *gemeldet)
		}
	}
}

// Kritik Abschluss S18 K-3 a: Scheitert die Erkennung vor dem Editor, übernimmt der Editor nichts (keine falsche
// Begründung am grauen Eintrag); gelingt sie, übernimmt er das Ergebnis.
func TestSchichtFuerEditor(t *testing.T) {
	alt := uebergebeSchicht
	t.Cleanup(func() { uebergebeSchicht = alt })
	var uebergeben []capture.Erkannt
	uebergebeSchicht = func(e capture.Erkannt) { uebergeben = append(uebergeben, e) }
	var fehler bytes.Buffer
	an := anschluesse{erkenne: func(capture.Schicht) (capture.Erkannt, error) {
		return capture.Erkannt{Schicht: capture.SchichtWlroots, Erzwungen: true}, errors.New("fehlt")
	}}
	an.schichtFuerEditor(Auftrag{}, &fehler)
	if len(uebergeben) != 0 {
		t.Fatalf("bei Fehler übergeben: %+v", uebergeben)
	}
	an.erkenne = func(capture.Schicht) (capture.Erkannt, error) { return kwinMitEbenen, nil }
	an.schichtFuerEditor(Auftrag{}, &fehler)
	if len(uebergeben) != 1 || uebergeben[0] != kwinMitEbenen {
		t.Errorf("übergeben %+v", uebergeben)
	}
	// Verify Abschluss S18 N-2: automatisch erkannt, aber nicht gebaut (GNOME): Fähigkeiten übergeben, damit
	// „Scrolling capture“ grau ist; erzwungen und nicht gebaut: nichts.
	portal := capture.Erkannt{Schicht: capture.SchichtPortal, Kann: capture.Faehigkeiten{Alle: true, Farbe: true}}
	an.erkenne = func(capture.Schicht) (capture.Erkannt, error) {
		return portal, fmt.Errorf("x: %w", capture.ErrSchichtNichtGebaut)
	}
	an.schichtFuerEditor(Auftrag{}, &fehler)
	if len(uebergeben) != 2 || uebergeben[1] != portal {
		t.Errorf("nicht gebaut, automatisch: übergeben %+v", uebergeben)
	}
	portal.Erzwungen = true
	an.schichtFuerEditor(Auftrag{}, &fehler)
	if len(uebergeben) != 2 {
		t.Errorf("nicht gebaut, erzwungen: übergeben %+v", uebergeben)
	}
}
