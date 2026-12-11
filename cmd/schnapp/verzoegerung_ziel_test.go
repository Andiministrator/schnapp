// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"context"
	"errors"
	"image"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/capture"
	sichtbar "github.com/Andiministrator/schnapp/internal/countdown"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/selection"
	"github.com/Andiministrator/schnapp/internal/settings"
	"github.com/Andiministrator/schnapp/internal/ui"
)

// zielLauf ist ein Lauf mit Attrappe für warteZiel; folge hält die Schritte fest.
type zielLauf struct {
	*lauf
	folge   []string
	ziele   []sichtbar.Ziel
	abbruch bool
	// waehrend läuft im Countdown (etwa: das Monitorbild ändert sich).
	waehrend func()
}

func neuerZielLauf(t *testing.T) *zielLauf {
	z := &zielLauf{lauf: neuerLauf(t)}
	q := z.an.quelle
	z.an.quelle = func(capture.Erkannt) (capture.Quelle, error) {
		z.folge = append(z.folge, "quelle")
		return q(capture.Erkannt{})
	}
	z.an.warte = func(int, io.Writer) bool { z.folge = append(z.folge, "hinweis"); return false }
	z.an.warteZiel = func(sek int, ziel sichtbar.Ziel, _ io.Writer) (bool, func()) {
		z.folge = append(z.folge, "countdown")
		z.ziele = append(z.ziele, ziel)
		if z.waehrend != nil {
			z.waehrend()
		}
		return z.abbruch, func() { z.folge = append(z.folge, "weg") }
	}
	ov := z.an.overlay
	z.an.overlay = func(b []ui.MonitorBild, m selection.Modus, beiErgebnis func(ui.OverlayErgebnis)) (ui.OverlayErgebnis, error) {
		z.folge = append(z.folge, "overlay")
		return ov(b, m, beiErgebnis)
	}
	return z
}

// schritte sind die Schritte samt Aufrufen der Quelle in einer Zeile.
func (z *zielLauf) schritte() string {
	return strings.Join(z.folge, ",") + " | " + strings.Join(z.q.aufrufe, ",")
}

// ADR-0042 Nachtrag 3 Punkt 1: Bereich mit Verzögerung — erst Overlay, dann Countdown über dem gewählten Bereich, dann
// der Monitor frisch; abgelegt wird der Bereich aus dem neuen Bild. Die Anzeige verschwindet nach der Aufnahme.
func TestBereichErstWaehlenDannWarten(t *testing.T) {
	i18n.Setze(nil)
	z := neuerZielLauf(t)
	z.overlayErg = ui.OverlayErgebnis{Monitor: 1, Bereich: image.Rect(1, 1, 4, 3)}
	z.waehrend = func() { z.q.bilder["B"] = testbild(6, 4, 7) } // frisch: andere Kennung
	code, aus, fehler := z.fuehre(Auftrag{Modus: ModusBereich, Verzoegerung: 5})
	if code != exitOK || aus == "" {
		t.Fatalf("Exit %d, %q, %q", code, aus, fehler)
	}
	if got, soll := z.schritte(), "quelle,overlay,countdown,weg | Bildschirm A,Bildschirm B,Bildschirm B"; got != soll {
		t.Errorf("Folge %q, Soll %q", got, soll)
	}
	if len(z.ziele) != 1 || z.ziele[0] != (sichtbar.Ziel{Monitor: "B", Bereich: image.Rect(1, 1, 4, 3)}) {
		t.Errorf("Ziel %+v", z.ziele)
	}
	pruefeAbgelegt(t, z.lauf, 7, image.Rect(1, 1, 4, 3))
}

// Ändert sich der Monitor im Countdown (Größe oder Skala), wird nichts abgelegt.
func TestBereichMonitorGeaendertImCountdown(t *testing.T) {
	i18n.Setze(nil)
	for name, aendern := range map[string]func(z *zielLauf){
		"Größe": func(z *zielLauf) { z.q.bilder["B"] = testbild(8, 4, 7) },
		"Skala": func(z *zielLauf) { z.q.skala = 2 },
	} {
		z := neuerZielLauf(t)
		z.overlayErg = ui.OverlayErgebnis{Monitor: 1, Bereich: image.Rect(1, 1, 4, 3)}
		z.waehrend = func() { aendern(z) }
		// F-1725: Der Ausgang geht wie jeder andere auch als Benachrichtigung hinaus, mit dem Text von stderr.
		var gemeldet []string
		z.an.melde = func(text string) { gemeldet = append(gemeldet, text) }
		code, aus, fehler := z.fuehre(Auftrag{Modus: ModusBereich, Verzoegerung: 3})
		if code != exitFehler || aus != "" || len(z.abgelegt) != 0 || !strings.Contains(fehler, "countdown") {
			t.Errorf("%s: Exit %d, %q, %q, %d abgelegt", name, code, aus, fehler, len(z.abgelegt))
		}
		if len(gemeldet) != 1 || !strings.Contains(gemeldet[0], "The monitor changed during the countdown") || !strings.Contains(fehler, gemeldet[0]) {
			t.Errorf("%s: gemeldet %q, erwartet genau eine Meldung wie auf stderr", name, gemeldet)
		}
	}
}

// Ein Abbruch im Countdown (Klick auf die Plakette) endet mit Exit 3 ohne zweite Aufnahme; die Anzeige verschwindet.
func TestBereichAbbruchImCountdown(t *testing.T) {
	z := neuerZielLauf(t)
	z.overlayErg = ui.OverlayErgebnis{Monitor: 0, Bereich: image.Rect(0, 0, 2, 2)}
	z.abbruch = true
	code, aus, _ := z.fuehre(Auftrag{Modus: ModusBereich, Verzoegerung: 3})
	if code != exitAbgebrochen || aus != "" || len(z.abgelegt) != 0 {
		t.Errorf("Exit %d, %q", code, aus)
	}
	if got, soll := z.schritte(), "quelle,overlay,countdown,weg | Bildschirm A,Bildschirm B"; got != soll {
		t.Errorf("Folge %q, Soll %q", got, soll)
	}
}

// --repeat und --screen=NAME warten über ihrem Ziel vor der einzigen Aufnahme; Fenster, alle Monitore und der Monitor
// am Zeiger warten wie bisher vorher mit dem Hinweis.
func TestZielOhneOverlay(t *testing.T) {
	z := neuerZielLauf(t)
	z.fuehre(Auftrag{Modus: ModusBildschirm, Ziel: Bildschirmziel{Name: "A"}, Verzoegerung: 3})
	if got, soll := z.schritte(), "quelle,countdown,weg | Bildschirm A"; got != soll {
		t.Errorf("NAME: %q, Soll %q", got, soll)
	}
	if z.ziele[0] != (sichtbar.Ziel{Monitor: "A"}) {
		t.Errorf("NAME: Ziel %+v", z.ziele[0])
	}

	z = neuerZielLauf(t)
	z.overlayErg = ui.OverlayErgebnis{Monitor: 0, Bereich: image.Rect(1, 0, 3, 2)}
	z.fuehre(Auftrag{Modus: ModusBereich}) // merkt den Bereich
	z.folge, z.q.aufrufe, z.abgelegt = nil, nil, nil
	if code, _, f := z.fuehre(Auftrag{Modus: ModusWiederholen, Verzoegerung: 3}); code != exitOK {
		t.Fatalf("repeat: Exit %d, %q", code, f)
	}
	if got, soll := z.schritte(), "quelle,countdown,weg | Bildschirm A"; got != soll {
		t.Errorf("repeat: %q, Soll %q", got, soll)
	}
	if z.ziele[0] != (sichtbar.Ziel{Monitor: "A", Bereich: image.Rect(1, 0, 3, 2)}) {
		t.Errorf("repeat: Ziel %+v", z.ziele[0])
	}

	for _, a := range []Auftrag{
		{Modus: ModusFenster, Verzoegerung: 3},
		{Modus: ModusBildschirm, Ziel: Bildschirmziel{Wahl: settings.WahlAlle}, Verzoegerung: 3},
		{Modus: ModusBildschirm, Ziel: Bildschirmziel{Wahl: settings.WahlZeiger}, Verzoegerung: 3},
	} {
		z := neuerZielLauf(t)
		z.fuehre(a)
		if len(z.folge) < 2 || z.folge[0] != "hinweis" || z.folge[1] != "quelle" || len(z.ziele) != 0 {
			t.Errorf("%+v: %q", a, z.schritte())
		}
	}
}

// ADR-0042 Nachtrag 3 Punkt 6: Strg+N mit Verzögerung und Ziel wartet zuerst, bis das Fenster weg ist (das Overlay
// kommt sofort); ohne Ziel deckt der Hinweis-Countdown davor die Zeit.
func TestNachMinimierenMitZiel(t *testing.T) {
	z := neuerZielLauf(t)
	z.overlayErg = ui.OverlayErgebnis{Monitor: 0, Bereich: image.Rect(0, 0, 2, 2)}
	z.an.nachMinimieren = func() { z.folge = append(z.folge, "pause") }
	z.fuehre(Auftrag{Modus: ModusBereich, Verzoegerung: 3})
	if !strings.HasPrefix(z.schritte(), "pause,quelle,overlay,countdown") {
		t.Errorf("Bereich: %q", z.schritte())
	}
	z.folge = nil
	z.fuehre(Auftrag{Modus: ModusFenster, Verzoegerung: 3})
	if !strings.HasPrefix(z.schritte(), "hinweis,quelle") {
		t.Errorf("Fenster: %q", z.schritte())
	}
}

func TestHatZiel(t *testing.T) {
	for _, f := range []struct {
		a    Auftrag
		soll bool
	}{
		{Auftrag{Modus: ModusBereich}, true},
		{Auftrag{Modus: ModusWiederholen}, true},
		{Auftrag{Modus: ModusBildschirm, Ziel: Bildschirmziel{Name: "X"}}, true},
		{Auftrag{Modus: ModusBildschirm, Ziel: Bildschirmziel{Wahl: settings.WahlKlick}}, true},
		{Auftrag{Modus: ModusBildschirm, Ziel: Bildschirmziel{Wahl: settings.WahlAlle}}, false},
		{Auftrag{Modus: ModusBildschirm, Ziel: Bildschirmziel{Wahl: settings.WahlZeiger}}, false},
		{Auftrag{Modus: ModusFenster}, false},
	} {
		if hatZiel(f.a) != f.soll {
			t.Errorf("%+v: Soll %v", f.a, f.soll)
		}
	}
}

// ADR-0042 Nachtrag 3 Punkt 5: Lässt sich die Anzeige nicht aufbauen, zählt sichtbarWarten über die Benachrichtigung
// herunter (volle Wartezeit) und liefert ein leeres Aufräumen; sonst läuft die Anzeige und wird mit danach geschlossen.
func TestSichtbarWartenRueckfall(t *testing.T) {
	jetzt := time.Unix(1000, 0)
	altZ, altJ, altS, altE, altC := countdownZeige, countdownJetzt, countdownSchlaf, countdownErsetze, countdownSchliesse
	t.Cleanup(func() {
		countdownZeige, countdownJetzt, countdownSchlaf, countdownErsetze, countdownSchliesse = altZ, altJ, altS, altE, altC
	})
	countdownJetzt = func() time.Time { return jetzt }
	countdownSchlaf = func(d time.Duration) { jetzt = jetzt.Add(d) }
	hinweise := 0
	countdownErsetze = func(context.Context, uint32, string, string, bool) (uint32, error) { hinweise++; return 1, nil }
	countdownSchliesse = func(context.Context, uint32) error { return nil }
	countdownZeige = func(sichtbar.Ziel, int, sichtbar.Optionen) (laeufer, error) {
		return nil, errors.New("keine Layer-Shell")
	}
	start := jetzt
	ab, danach := sichtbarWarten(2, sichtbar.Ziel{Monitor: "A"}, io.Discard)
	danach()
	if ab || jetzt.Sub(start) != 2*time.Second || hinweise != 2 {
		t.Errorf("Rückfall: abgebrochen %v, gewartet %v, %d Hinweise", ab, jetzt.Sub(start), hinweise)
	}

	l := &laeuferAttrappe{ergebnis: true}
	countdownZeige = func(z sichtbar.Ziel, sek int, _ sichtbar.Optionen) (laeufer, error) {
		if z.Monitor != "A" || sek != 4 {
			t.Errorf("Zeige %+v, %d", z, sek)
		}
		return l, nil
	}
	hinweise = 0
	ab, danach = sichtbarWarten(4, sichtbar.Ziel{Monitor: "A"}, io.Discard)
	if !ab || l.lief != 4 || l.zu || hinweise != 0 {
		t.Errorf("Anzeige: %v, %+v, %d Hinweise", ab, l, hinweise)
	}
	danach()
	if !l.zu {
		t.Error("danach schließt die Anzeige nicht")
	}
}

type laeuferAttrappe struct {
	ergebnis bool
	lief     int
	zu       bool
}

func (l *laeuferAttrappe) Laufe(sek int) bool { l.lief = sek; return l.ergebnis }
func (l *laeuferAttrappe) Close()             { l.zu = true }
