// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/capture"
	sichtbar "github.com/Andiministrator/schnapp/internal/countdown"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/settings"
	"github.com/Andiministrator/schnapp/internal/ui"
)

// kwinMitEbenen ist die Erkennung unter KDE: alles da.
var kwinMitEbenen = capture.Erkannt{Schicht: capture.SchichtKWin,
	Kann: capture.Faehigkeiten{Still: true, Fenster: true, Alle: true, Mauszeiger: true, Farbe: true, Ebenen: true}}

// mitErkennung setzt eine feste Erkennung und zählt Aufrufe und Benachrichtigungen.
func (l *lauf) mitErkennung(e capture.Erkannt, err error) (wahlen *[]capture.Schicht, gemeldet *[]string) {
	var w []capture.Schicht
	var m []string
	l.an.erkenne = func(_ context.Context, wahl capture.Schicht) (capture.Erkannt, error) {
		w = append(w, wahl)
		return e, err
	}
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
	l.an.quelle = func(capture.Erkannt) (capture.Quelle, error) { quelle++; return l.q, nil }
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
	an := anschluesse{erkenne: func(context.Context, capture.Schicht) (capture.Erkannt, error) {
		return capture.Erkannt{Schicht: capture.SchichtWlroots, Erzwungen: true}, errors.New("fehlt")
	}}
	an.schichtFuerEditor(context.Background(), Auftrag{}, &fehler)
	if len(uebergeben) != 0 {
		t.Fatalf("bei Fehler übergeben: %+v", uebergeben)
	}
	an.erkenne = func(context.Context, capture.Schicht) (capture.Erkannt, error) { return kwinMitEbenen, nil }
	an.schichtFuerEditor(context.Background(), Auftrag{}, &fehler)
	if len(uebergeben) != 1 || uebergeben[0] != kwinMitEbenen {
		t.Errorf("übergeben %+v", uebergeben)
	}
	// Verify Abschluss S18 N-2: automatisch erkannt, aber nicht gebaut (GNOME): Fähigkeiten übergeben, damit
	// „Scrolling capture“ grau ist; erzwungen und nicht gebaut: nichts.
	portal := capture.Erkannt{Schicht: capture.SchichtPortal, Kann: capture.Faehigkeiten{Alle: true, Farbe: true}}
	an.erkenne = func(context.Context, capture.Schicht) (capture.Erkannt, error) {
		return portal, fmt.Errorf("x: %w", capture.ErrSchichtNichtGebaut)
	}
	an.schichtFuerEditor(context.Background(), Auftrag{}, &fehler)
	if len(uebergeben) != 2 || uebergeben[1] != portal {
		t.Errorf("nicht gebaut, automatisch: übergeben %+v", uebergeben)
	}
	portal.Erzwungen = true
	an.schichtFuerEditor(context.Background(), Auftrag{}, &fehler)
	if len(uebergeben) != 2 {
		t.Errorf("nicht gebaut, erzwungen: übergeben %+v", uebergeben)
	}
}

// ADR-0078 Nachtrag 1 Punkt 2: Die Quelle öffnet die erkannte Schicht, nicht fest KWin.
func TestQuelleAusErkennung(t *testing.T) {
	l := neuerLauf(t)
	l.mitErkennung(kwinMitEbenen, nil)
	var bekommen []capture.Erkannt
	l.an.quelle = func(e capture.Erkannt) (capture.Quelle, error) { bekommen = append(bekommen, e); return l.q, nil }
	if code, _, fehler := l.fuehre(Auftrag{Modus: ModusBildschirm, Ziel: Bildschirmziel{Name: "A"}}); code != exitOK {
		t.Fatalf("Exit %d, stderr %q", code, fehler)
	}
	if len(bekommen) != 1 || bekommen[0] != kwinMitEbenen {
		t.Errorf("Quelle bekam %+v, erwartet die Erkennung", bekommen)
	}
}

// ADR-0078 Nachtrag 1 Punkt 4: „alle Monitore“ endet auf einer Schicht ohne Alle vor der Aufnahme; ein einzelner
// Monitor geht weiter.
func TestAlleOhneFaehigkeit(t *testing.T) {
	l := neuerLauf(t)
	ohneAlle := kwinMitEbenen
	ohneAlle.Kann.Alle = false
	_, gemeldet := l.mitErkennung(ohneAlle, nil)
	code, _, fehler := l.fuehre(Auftrag{Modus: ModusBildschirm, Ziel: Bildschirmziel{Wahl: settings.WahlAlle}})
	if code != exitFehler || !strings.Contains(fehler, "all screens") || len(l.q.aufrufe) != 0 || len(*gemeldet) != 1 {
		t.Fatalf("Exit %d, stderr %q, Aufnahmen %v, Benachrichtigungen %q", code, fehler, l.q.aufrufe, *gemeldet)
	}
	if code, _, fehler := l.fuehre(Auftrag{Modus: ModusBildschirm, Ziel: Bildschirmziel{Name: "A"}}); code != exitOK {
		t.Errorf("einzelner Monitor: Exit %d, stderr %q", code, fehler)
	}
	l = neuerLauf(t)
	l.mitErkennung(kwinMitEbenen, nil)
	if code, _, fehler := l.fuehre(Auftrag{Modus: ModusBildschirm, Ziel: Bildschirmziel{Wahl: settings.WahlAlle}}); code != exitOK {
		t.Errorf("mit Alle: Exit %d, stderr %q", code, fehler)
	}
}

// ADR-0078 Nachtrag 1 Punkt 5: Ein unsicheres Ergebnis übernimmt der Editor nicht, auch wenn es sonst passte.
func TestEditorUebernimmtUnsicheresNicht(t *testing.T) {
	alt := uebergebeSchicht
	t.Cleanup(func() { uebergebeSchicht = alt })
	var uebergeben []capture.Erkannt
	uebergebeSchicht = func(e capture.Erkannt) { uebergeben = append(uebergeben, e) }
	portal := capture.Erkannt{Schicht: capture.SchichtPortal, Unsicher: true}
	an := anschluesse{erkenne: func(context.Context, capture.Schicht) (capture.Erkannt, error) {
		return portal, fmt.Errorf("x: %w", capture.ErrSchichtNichtGebaut)
	}}
	var fehler bytes.Buffer
	an.schichtFuerEditor(context.Background(), Auftrag{}, &fehler)
	if len(uebergeben) != 0 {
		t.Errorf("unsicher übergeben: %+v", uebergeben)
	}
	sicher := kwinMitEbenen
	an.erkenne = func(context.Context, capture.Schicht) (capture.Erkannt, error) { return sicher, nil }
	an.schichtFuerEditor(context.Background(), Auftrag{}, &fehler)
	sicher.Unsicher = true
	an.schichtFuerEditor(context.Background(), Auftrag{}, &fehler)
	if len(uebergeben) != 1 {
		t.Errorf("übergeben %+v, erwartet nur das sichere", uebergeben)
	}
}

// ADR-0078 Nachtrag 1 Punkt 7: Vor schnapp DATEI blockiert die Erkennung den Editor nicht; sie endet mit ihm.
func TestEditorWartetNichtAufErkennung(t *testing.T) {
	l := neuerLauf(t)
	gestartet := make(chan struct{})
	beendet := make(chan error, 1)
	l.an.erkenne = func(ctx context.Context, _ capture.Schicht) (capture.Erkannt, error) {
		close(gestartet)
		// Wartet, bis der Editor zu ist. Höchstens 2 s: Wartet der Editor auf die Erkennung (Mutant AS27), endet der
		// Test damit rot statt erst am Timeout (F-1669).
		select {
		case <-ctx.Done():
			beendet <- ctx.Err()
		case <-time.After(2 * time.Second):
			beendet <- errors.New("Editor kam nicht, während die Erkennung lief")
		}
		return capture.Erkannt{}, errors.New("Erkennung beendet")
	}
	editorOffen := false
	l.an.editor = func(string, bool, document.Kante) error {
		editorOffen = true
		<-gestartet // die Erkennung läuft schon und ist noch nicht fertig
		return nil
	}
	start := time.Now()
	code, _, fehler := l.fuehre(Auftrag{Modus: ModusOeffnen, Datei: filepath.Join(t.TempDir(), "x.png")})
	if code != exitOK || !editorOffen {
		t.Fatalf("Exit %d, Editor %v, stderr %q", code, editorOffen, fehler)
	}
	select {
	case err := <-beendet:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Erkennung endete mit %v", err)
		}
	default:
		t.Error("Erkennung lief nach dem Editor weiter")
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("Dauer %v", d)
	}
}

// auswahlQuelle ist eine Quelle mit Auswahl im Dialog des Desktops (wie capture.Portal).
type auswahlQuelle struct {
	*quelleAttrappe
	auswahl int
	err     error
}

func (q *auswahlQuelle) Auswahl(context.Context, capture.Optionen) (*capture.Bild, error) {
	q.auswahl++
	if q.err != nil {
		return nil, q.err
	}
	return &capture.Bild{Pixel: testbild(7, 5, 9), Skala: 1}, nil
}

// ADR-0079 Punkt 2: Ohne layer-shell wählt der Nutzer Bereich und Monitor im Dialog des Desktops, nicht im Overlay;
// ein Abbruch dort endet wie Esc. Mit layer-shell bleibt es beim Overlay, auch über das Portal.
func TestAuswahlOhneEbenen(t *testing.T) {
	portal := capture.Erkannt{Schicht: capture.SchichtPortal, Kann: capture.Faehigkeiten{Fenster: true, Alle: true, Farbe: true}}
	for _, a := range []Auftrag{{Modus: ModusBereich}, {Modus: ModusBildschirm, Ziel: Bildschirmziel{Wahl: settings.WahlKlick}}} {
		l := neuerLauf(t)
		l.mitErkennung(portal, nil)
		q := &auswahlQuelle{quelleAttrappe: l.q}
		l.an.quelle = func(capture.Erkannt) (capture.Quelle, error) { return q, nil }
		code, aus, fehler := l.fuehre(a)
		if code != exitOK || q.auswahl != 1 || len(l.overlayMod) != 0 || len(l.abgelegt) != 1 || aus == "" {
			t.Fatalf("%+v: Exit %d, Auswahl %d, Overlay %v, abgelegt %d, stderr %q", a, code, q.auswahl, l.overlayMod, len(l.abgelegt), fehler)
		}
		if b := l.abgelegt[0].Original().Bounds(); b.Dx() != 7 || b.Dy() != 5 {
			t.Errorf("abgelegt %v, erwartet das Bild der Auswahl", b)
		}
		q.err = fmt.Errorf("x: %w", capture.ErrAbgebrochen)
		if code, _, _ := l.fuehre(a); code != exitAbgebrochen {
			t.Errorf("Abbruch: Exit %d", code)
		}
	}
	l := neuerLauf(t)
	mitEbenen := portal
	mitEbenen.Kann.Ebenen = true
	l.mitErkennung(mitEbenen, nil)
	l.overlayErg = ui.OverlayErgebnis{Monitor: 1, Bereich: image.Rect(1, 1, 4, 3)}
	q := &auswahlQuelle{quelleAttrappe: l.q}
	l.an.quelle = func(capture.Erkannt) (capture.Quelle, error) { return q, nil }
	if code, _, fehler := l.fuehre(Auftrag{Modus: ModusBereich}); code != exitOK || q.auswahl != 0 || len(l.overlayMod) != 1 {
		t.Errorf("mit Ebenen: Exit %d, Auswahl %d, Overlay %v, stderr %q", code, q.auswahl, l.overlayMod, fehler)
	}
}

// ADR-0079 Punkt 5: Ohne layer-shell gibt es keinen Countdown über dem Ziel; gewartet wird vorher (Benachrichtigung).
func TestVerzoegerungOhneEbenen(t *testing.T) {
	l := neuerLauf(t)
	l.mitErkennung(capture.Erkannt{Schicht: capture.SchichtPortal, Kann: capture.Faehigkeiten{Fenster: true, Alle: true}}, nil)
	var folge []string
	l.an.warte = func(int, io.Writer) bool { folge = append(folge, "warte"); return false }
	l.an.warteZiel = func(int, sichtbar.Ziel, io.Writer) (bool, func()) {
		folge = append(folge, "warteZiel")
		return false, func() {}
	}
	if code, _, fehler := l.fuehre(Auftrag{Modus: ModusBildschirm, Ziel: Bildschirmziel{Name: "A"}, Verzoegerung: 3}); code != exitOK {
		t.Fatalf("Exit %d, stderr %q", code, fehler)
	}
	if len(folge) != 1 || folge[0] != "warte" {
		t.Errorf("Folge %v, erwartet [warte]", folge)
	}
}

// Kritik 10.12. Befund 9: --repeat ohne layer-shell verweist nicht auf --region, das dort keinen Bereich merkt.
func TestWiederholenOhneEbenen(t *testing.T) {
	l := neuerLauf(t)
	l.mitErkennung(capture.Erkannt{Schicht: capture.SchichtPortal, Kann: capture.Faehigkeiten{Fenster: true, Alle: true}}, nil)
	code, _, fehler := l.fuehre(Auftrag{Modus: ModusWiederholen})
	if code != exitFehler || strings.Contains(fehler, "--region") || !strings.Contains(fehler, "own area selection") {
		t.Errorf("Exit %d, stderr %q", code, fehler)
	}
}
