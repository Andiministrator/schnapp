// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"image"
	"path/filepath"
	"testing"

	"github.com/Andiministrator/schnapp/internal/capture"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/library"
	"github.com/Andiministrator/schnapp/internal/selection"
	"github.com/Andiministrator/schnapp/internal/settings"
	"github.com/Andiministrator/schnapp/internal/ui"
)

// ADR-0016 Nachtrag 18 Punkt 5: Jeder Aufnahmezweig reicht die Herkunft für {screen}, {window}, {app} bis zum Ablegen
// durch.
func TestHerkunftDurchgereicht(t *testing.T) {
	i18n.Setze(nil)
	for _, f := range []struct {
		name    string
		auftrag Auftrag
		vorher  func(l *lauf)
		soll    library.Herkunft
	}{
		{"Bereich im Overlay", Auftrag{Modus: ModusBereich}, func(l *lauf) {
			l.overlayErg = ui.OverlayErgebnis{Monitor: 1, Bereich: image.Rect(0, 0, 2, 2)}
		}, library.Herkunft{Bildschirm: "B"}},
		{"Monitor per Klick", Auftrag{Modus: ModusBildschirm, Ziel: Bildschirmziel{Wahl: settings.WahlKlick}}, func(l *lauf) {
			l.overlayErg = ui.OverlayErgebnis{Monitor: 0, Bereich: image.Rect(0, 0, 4, 3)}
		}, library.Herkunft{Bildschirm: "A"}},
		{"benannter Monitor", Auftrag{Modus: ModusBildschirm, Ziel: Bildschirmziel{Name: "A"}}, nil,
			library.Herkunft{Bildschirm: "A"}},
		{"Monitor am Zeiger", Auftrag{Modus: ModusBildschirm, Ziel: Bildschirmziel{Wahl: settings.WahlZeiger}}, func(l *lauf) {
			l.q.aktivName = "Z-1"
		}, library.Herkunft{Bildschirm: "Z-1"}},
		{"alle Monitore", Auftrag{Modus: ModusBildschirm, Ziel: Bildschirmziel{Wahl: settings.WahlAlle}}, nil, library.Herkunft{}},
		{"Fenster", Auftrag{Modus: ModusFenster}, func(l *lauf) {
			l.q.fensterBild = capture.Bild{Bildschirm: "B", Fenster: "Titel", Programm: "kate"}
		}, library.Herkunft{Bildschirm: "B", Fenster: "Titel", Programm: "kate"}},
		{"Wiederholen", Auftrag{Modus: ModusWiederholen}, func(l *lauf) {
			if err := selection.SpeichereLetzten(l.an.letzterPfad, selection.Letzter{Monitor: "B", Groesse: image.Pt(6, 4), Skala: 1,
				Bereich: image.Rect(2, 0, 5, 2)}); err != nil {
				t.Fatal(err)
			}
		}, library.Herkunft{Bildschirm: "B"}},
	} {
		l := neuerLauf(t)
		if f.vorher != nil {
			f.vorher(l)
		}
		code, _, fehler := l.fuehre(f.auftrag)
		if code != exitOK || len(l.herkunft) != 1 {
			t.Errorf("%s: Code %d, %d abgelegt, fehler %q", f.name, code, len(l.herkunft), fehler)
			continue
		}
		if l.herkunft[0] != f.soll {
			t.Errorf("%s: Herkunft %+v, Soll %+v", f.name, l.herkunft[0], f.soll)
		}
	}
}

// Nachtrag 18 Punkt 5: Auch capture_screen über den MCP-Server füllt {screen}, unter agents/.
func TestMcpHerkunft(t *testing.T) {
	l := neuerMcpLauf(t)
	o := l.orte
	o.Muster = "{screen}/{n}"
	l.an.orte = func() (library.Orte, error) { return o, nil }
	e := l.rufe(t, "capture_screen", `{"screen":"DP-1"}`)
	s, ok := e.Strukturiert.(ergebnis)
	if e.Fehler || !ok {
		t.Fatalf("Fehler: %s", text(e))
	}
	if soll := filepath.Join(o.Ablage, "agents", "DP-1", "1.png"); s.Path != soll {
		t.Errorf("Pfad %s, Soll %s", s.Path, soll)
	}
}
