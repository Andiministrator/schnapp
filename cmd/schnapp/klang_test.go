// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"image"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/library"
	"github.com/Andiministrator/schnapp/internal/selection"
	"github.com/Andiministrator/schnapp/internal/settings"
	"github.com/Andiministrator/schnapp/internal/ui"
)

// ADR-0066 Punkt 1: Das Auslösegeräusch folgt [capture] sound, nur bei Aufnahmen und nie mit --output.
func TestPlaneKlang(t *testing.T) {
	an, aus := settings.Voreinstellungen(), settings.Voreinstellungen()
	aus.Klang = false
	if !plane(Aufruf{Modus: ModusBereich}, an).Klang || plane(Aufruf{Modus: ModusBereich}, aus).Klang {
		t.Error("Einstellung wirkt nicht")
	}
	if plane(Aufruf{Modus: ModusBereich, Ausgabe: "x.png"}, an).Klang {
		t.Error("Klang mit --output")
	}
	if plane(Aufruf{Modus: ModusOeffnen, Datei: "x.png"}, an).Klang {
		t.Error("Klang beim Öffnen einer Datei")
	}
}

// Punkt 2: einmal je Aufnahme, vor dem Ablegen; ohne Klang im Auftrag still.
func TestAufnahmeSpieltKlang(t *testing.T) {
	for _, mit := range []bool{true, false} {
		l := neuerLauf(t)
		n := 0
		l.an.klang = func(io.Writer) { n++ }
		l.fuehre(Auftrag{Modus: ModusFenster, Klang: mit})
		if soll := map[bool]int{true: 1, false: 0}[mit]; n != soll {
			t.Errorf("Klang %v: %d mal gespielt", mit, n)
		}
	}
	// --output: speichere spielt nichts, auch wenn der Auftrag es verlangte (plane setzt es dort nie).
	n := 0
	an := anschluesse{klang: func(io.Writer) { n++ }}
	var aus, fehler bytes.Buffer
	b := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	an.speichere(b, b.Rect, library.Herkunft{}, Auftrag{Ausgabe: filepath.Join(t.TempDir(), "a.png"), Klang: true}, &aus, &fehler)
	if n != 0 {
		t.Errorf("--output: %d mal gespielt", n)
	}
}

// Nachtrag 3: Beim Bereich spielt das Geräusch, sobald die Auswahl feststeht — noch im Overlay, vor dem Schließen der
// Fenster —, und nur einmal; bei Abbruch gar nicht.
func TestBereichKlangImOverlay(t *testing.T) {
	l := neuerLauf(t)
	l.overlayErg = ui.OverlayErgebnis{Monitor: 0, Bereich: image.Rect(0, 0, 2, 2)}
	imOverlay, n, drin := false, 0, 0
	l.an.klang = func(io.Writer) {
		n++
		if imOverlay {
			drin++
		}
	}
	ov := l.an.overlay
	l.an.overlay = func(b []ui.MonitorBild, m selection.Modus, beiErgebnis func(ui.OverlayErgebnis)) (ui.OverlayErgebnis, error) {
		imOverlay = true
		defer func() { imOverlay = false }()
		return ov(b, m, beiErgebnis)
	}
	if code, _, f := l.fuehre(Auftrag{Modus: ModusBereich, Klang: true}); code != 0 {
		t.Fatalf("Exit %d: %s", code, f)
	}
	if n != 1 || drin != 1 {
		t.Errorf("Klang %d mal, davon %d im Overlay; erwartet einmal im Overlay", n, drin)
	}
	l.overlayErr = ui.ErrAbgebrochen
	n = 0
	l.fuehre(Auftrag{Modus: ModusBereich, Klang: true})
	if n != 0 {
		t.Errorf("Abbruch: %d mal gespielt", n)
	}
	// F-1563: eine verworfene Auswahl klickt nicht
	l.overlayErr, l.overlayErg, n = nil, ui.OverlayErgebnis{Monitor: 0, Bereich: image.Rect(0, 0, 99, 99)}, 0
	if code, _, _ := l.fuehre(Auftrag{Modus: ModusBereich, Klang: true}); code != exitFehler || n != 0 {
		t.Errorf("Auswahl außerhalb: Exit %d, %d mal gespielt", code, n)
	}
}

// Nachtrag 4: Die Audioausgabe wird beim Einfrieren geweckt (vor dem Overlay) und erst nach dem Geräusch wieder frei
// gegeben; bei Abbruch endet der Weckstrom ohne Geräusch; ohne Klang wird nicht geweckt.
func TestBereichWecktAudioVorDemOverlay(t *testing.T) {
	l := neuerLauf(t)
	l.overlayErg = ui.OverlayErgebnis{Monitor: 0, Bereich: image.Rect(0, 0, 2, 2)}
	var folge []string
	l.an.klang = func(io.Writer) { folge = append(folge, "klang") }
	l.an.wecke = func(io.Writer) func() {
		folge = append(folge, "wecke")
		return func() { folge = append(folge, "stopp") }
	}
	ov := l.an.overlay
	l.an.overlay = func(b []ui.MonitorBild, m selection.Modus, beiErgebnis func(ui.OverlayErgebnis)) (ui.OverlayErgebnis, error) {
		folge = append(folge, "overlay")
		return ov(b, m, beiErgebnis)
	}
	if code, _, f := l.fuehre(Auftrag{Modus: ModusBereich, Klang: true}); code != 0 {
		t.Fatalf("Exit %d: %s", code, f)
	}
	if got := strings.Join(folge, " "); got != "wecke overlay klang stopp" {
		t.Errorf("Folge %q", got)
	}
	l.overlayErr, folge = ui.ErrAbgebrochen, nil
	l.fuehre(Auftrag{Modus: ModusBereich, Klang: true})
	if got := strings.Join(folge, " "); got != "wecke overlay stopp" {
		t.Errorf("Abbruch: Folge %q", got)
	}
	l.overlayErr, folge = nil, nil
	l.fuehre(Auftrag{Modus: ModusBereich, Klang: false})
	if got := strings.Join(folge, " "); got != "overlay" {
		t.Errorf("ohne Klang: Folge %q", got)
	}
}

// F-1562: Mit Countdown über dem gewählten Bereich spielt das Geräusch erst nach dem Countdown, genau einmal.
func TestKlangNachDemCountdown(t *testing.T) {
	i18n.Setze(nil)
	z := neuerZielLauf(t)
	z.overlayErg = ui.OverlayErgebnis{Monitor: 1, Bereich: image.Rect(1, 1, 4, 3)}
	z.waehrend = func() { z.q.bilder["B"] = testbild(6, 4, 7) }
	z.an.klang = func(io.Writer) { z.folge = append(z.folge, "klang") }
	z.an.wecke = func(io.Writer) func() {
		z.folge = append(z.folge, "wecke")
		return func() { z.folge = append(z.folge, "stopp") }
	}
	if code, _, f := z.fuehre(Auftrag{Modus: ModusBereich, Verzoegerung: 5, Klang: true}); code != exitOK {
		t.Fatalf("Exit %d: %s", code, f)
	}
	got := strings.Join(z.folge, ",")
	if strings.Count(got, "klang") != 1 || strings.Index(got, "klang") < strings.Index(got, "countdown") {
		t.Errorf("Folge %q: Geräusch nicht genau einmal nach dem Countdown", got)
	}
	// Nachtrag 4: geweckt beim Einfrieren; F-1594 (Nachtrag 5): vor dem Countdown frisch geweckt (der alte Strom endet
	// vorher, die Obergrenze zählt ab dem Countdown), frei erst nach dem Geräusch.
	if want := "quelle,wecke,overlay,stopp,wecke,countdown,klang,stopp,weg"; got != want {
		t.Errorf("Folge %q, will %q", got, want)
	}
}

// F-1594 (ADR-0066 Nachtrag 5): Ein Countdown ohne Ziel (vor der Aufnahme, hier das aktive Fenster) weckt die Ausgabe
// vor dem Warten; das Geräusch klingt bei wacher Ausgabe, danach endet der Strom. Ohne Klang wird nicht geweckt.
func TestCountdownOhneZielWeckt(t *testing.T) {
	i18n.Setze(nil)
	for _, klang := range []bool{true, false} {
		z := neuerZielLauf(t)
		z.an.klang = func(io.Writer) { z.folge = append(z.folge, "klang") }
		z.an.wecke = func(io.Writer) func() {
			z.folge = append(z.folge, "wecke")
			return func() { z.folge = append(z.folge, "stopp") }
		}
		code, _, f := z.fuehre(Auftrag{Modus: ModusFenster, Verzoegerung: 3, Klang: klang})
		if code != exitOK {
			t.Fatalf("Klang %v: Exit %d: %s", klang, code, f)
		}
		got := strings.Join(z.folge, ",")
		want := "wecke,hinweis,quelle,klang,stopp"
		if !klang {
			want = "hinweis,quelle"
		}
		if got != want {
			t.Errorf("Klang %v: Folge %q, will %q", klang, got, want)
		}
	}
}
