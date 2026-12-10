// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/capture"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// ADR-0078 Nachtrag 1 Punkt 1 (F-1654): schnapp mcp erkennt vor jeder Aufnahme nach [capture] backend aus seiner
// Einstellungsdatei; was die Schicht nicht trägt, endet vor dem Dialog mit einem Fehlerergebnis.
func TestMcpErkenntSchicht(t *testing.T) {
	kwin := capture.Erkannt{Schicht: capture.SchichtKWin, Kann: capture.Faehigkeiten{Still: true, Fenster: true, Alle: true, Ebenen: true}}
	ohneAlle := kwin
	ohneAlle.Kann.Alle = false
	faelle := []struct {
		name    string
		args    string
		e       capture.Erkannt
		err     error
		enthält string // leer: Aufnahme gelingt
	}{
		{"kwin", `{"screen":"DP-1"}`, kwin, nil, ""},
		{"keine Schicht", `{}`, capture.Erkannt{}, fmt.Errorf("x: %w", capture.ErrKeineSchicht), "No supported way"},
		{"erzwungen fehlt", `{}`, capture.Erkannt{Schicht: capture.SchichtWlroots, Erzwungen: true},
			fmt.Errorf("x: %w", capture.ErrSchichtFehlt), `"wlroots" set in ~/.config/schnapp/settings.ini`},
		{"erzwungen nicht gebaut", `{}`, capture.Erkannt{Schicht: capture.SchichtPortal, Erzwungen: true},
			fmt.Errorf("x: %w", capture.ErrSchichtNichtGebaut), "not supported by this version"},
		{"automatisch nicht gebaut", `{}`, capture.Erkannt{Schicht: capture.SchichtPortal},
			fmt.Errorf("x: %w", capture.ErrSchichtNichtGebaut), `offers the capture backend "portal"`},
		{"alle ohne Fähigkeit", `{"all":true}`, ohneAlle, nil, "cannot capture all screens"},
		{"einzeln ohne Alle", `{"screen":"DP-1"}`, ohneAlle, nil, ""},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			l := neuerMcpLauf(t)
			var wahlen []capture.Schicht
			var bekommen []capture.Erkannt
			l.an.erkenne = func(_ context.Context, w capture.Schicht) (capture.Erkannt, error) {
				wahlen = append(wahlen, w)
				return f.e, f.err
			}
			quelle := l.an.quelle
			l.an.quelle = func(e capture.Erkannt) (capture.Quelle, error) { bekommen = append(bekommen, e); return quelle(e) }
			r := l.rufe(t, "capture_screen", f.args)
			if len(wahlen) != 1 || wahlen[0] != capture.SchichtAuto {
				t.Errorf("Wahl %v, erwartet [auto] aus den Voreinstellungen", wahlen)
			}
			if f.enthält == "" {
				if r.Fehler || len(bekommen) != 1 || bekommen[0] != f.e {
					t.Fatalf("Fehler %v %q, Quelle bekam %+v", r.Fehler, text(r), bekommen)
				}
				return
			}
			if !r.Fehler || !strings.Contains(text(r), f.enthält) || !strings.Contains(text(r), "nothing was captured") &&
				!strings.Contains(text(r), "single screen") {
				t.Errorf("Ergebnis %v %q, erwartet mit %q", r.Fehler, text(r), f.enthält)
			}
			for _, s := range l.schritte {
				if strings.HasPrefix(s, "dialog:") || s == "aufnahme" {
					t.Errorf("trotzdem %s", s)
				}
			}
		})
	}
}

// Die Wahl kommt aus der Einstellungsdatei des Servers, auch bei capture_repeat.
func TestMcpSchichtAusEinstellung(t *testing.T) {
	l := neuerMcpLauf(t)
	lade := l.an.lade
	l.an.lade = func() (s2 settings.Einstellungen, w []string) {
		s2, w = lade()
		s2.Schicht = "portal"
		return
	}
	var wahlen []capture.Schicht
	l.an.erkenne = func(_ context.Context, w capture.Schicht) (capture.Erkannt, error) {
		wahlen = append(wahlen, w)
		return capture.Erkannt{Schicht: w, Erzwungen: true}, fmt.Errorf("x: %w", capture.ErrSchichtNichtGebaut)
	}
	for _, w := range []string{"capture_screen", "capture_repeat"} {
		if r := l.rufe(t, w, `{}`); !r.Fehler || !strings.Contains(text(r), `"portal"`) {
			t.Errorf("%s: %v %q", w, r.Fehler, text(r))
		}
	}
	if len(wahlen) != 2 || wahlen[0] != capture.SchichtPortal || wahlen[1] != capture.SchichtPortal {
		t.Errorf("Wahlen %v", wahlen)
	}
}

// Kritik 10.12. Befund 3: Fehler der Portal-Quelle kommen beim Agenten als Hinweis an, nicht als „unexpected error“.
func TestMcpPortalFehler(t *testing.T) {
	for _, f := range []struct {
		err     error
		enthält string
	}{
		{capture.ErrKeinAktiverBildschirm, "name a screen"},
		{capture.ErrLageUnpassend, "single screen"},
		{capture.ErrUnbekannterBildschirm, "list_screens"},
		{capture.ErrPortalBild, "no readable image"},
		{capture.ErrPortalAbgelehnt, "declined"},
		{capture.ErrAbgebrochen, "cancelled"},
		{capture.ErrPortalFrist, "in time"},
		// Quelle wlroots (Kritik Abschluss S19 D-4, F-1681): eigene Gründe statt „unexpected error“.
		{capture.ErrWlrootsFormat, "pixel format"},
		{capture.ErrWlrootsAufnahme, "compositor failed"},
	} {
		if g := agentGrund(fmt.Errorf("x: %w", f.err)); !strings.Contains(g, f.enthält) || strings.Contains(g, "portal") && f.err != capture.ErrPortalBild && f.err != capture.ErrPortalFrist {
			t.Errorf("%v: %q", f.err, g)
		}
	}
}
