// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"context"
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"

	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/capture"
)

// mitSchicht setzt die erkannte Aufnahmeschicht für einen Test und stellt danach „unbekannt“ wieder her.
func mitSchicht(t *testing.T, e capture.Erkannt) {
	t.Helper()
	Aufnahmeschicht(e)
	t.Cleanup(func() {
		schicht.mu.Lock()
		schicht.e, schicht.bekannt = capture.Erkannt{}, false
		schicht.mu.Unlock()
	})
}

// ADR-0073 Nachtrag 12: Ohne stille Aufnahme oder ohne layer-shell ist „Scrolling capture“ grau, mit Erklärung, und
// startet weder über das Menü noch über Strg+Umschalt+N. Die übrigen neuen Aufnahmen bleiben an.
func TestLangeSeiteGrau(t *testing.T) {
	t.Setenv("WAYLAND_SOCKET", "")
	l := neuerLeistenLauf(t, image.Pt(1200, 800), 2)
	mitNeuerAufnahme(t, nil)
	alt := neueAufnahmeSperre
	neueAufnahmeSperre = 0
	t.Cleanup(func() { neueAufnahmeSperre = alt })

	// Unbekannt (kein Ergebnis übergeben): an, wie bis v0.11.0.
	if en := eintragVon(l.e.menueEintraegeRoh(menueDatei), aktNeueLangeSeite); !en.an {
		t.Fatalf("ohne Erkennung grau: %q", en.erklaerung)
	}
	for _, f := range []struct {
		name    string
		e       capture.Erkannt
		enthält string
	}{
		{"portal", capture.Erkannt{Schicht: capture.SchichtPortal, Kann: capture.Faehigkeiten{Ebenen: true}}, `"portal"`},
		{"ohne layer-shell", capture.Erkannt{Schicht: capture.SchichtWlroots, Kann: capture.Faehigkeiten{Still: true}}, "layer-shell"},
	} {
		mitSchicht(t, f.e)
		en := eintragVon(l.e.menueEintraegeRoh(menueDatei), aktNeueLangeSeite)
		if en.an || !strings.Contains(en.erklaerung, f.enthält) {
			t.Errorf("%s: an %v, Erklärung %q", f.name, en.an, en.erklaerung)
		}
		if neu := eintragVon(l.e.menueEintraegeRoh(menueDatei), aktNeueAufnahme); !neu.an {
			t.Errorf("%s: „New capture“ grau: %q", f.name, neu.erklaerung)
		}
		l.e.neuGestartet = time.Time{}
		l.e.meldung.Text = ""
		l.e.fuehreAus(layout.Context{}, aktNeueLangeSeite, true)
		// ADR-0078 Nachtrag 1 Punkt 6: das Kürzel sagt den Grund in der Fußzeile, statt still nichts zu tun.
		if l.e.meldung.Text != en.erklaerung {
			t.Errorf("%s: Fußzeile %q, erwartet %q", f.name, l.e.meldung.Text, en.erklaerung)
		}
		if len(neueAufnahmeGesehen) != 0 {
			t.Fatalf("%s: grau und trotzdem gestartet: %v", f.name, neueAufnahmeGesehen)
		}
	}

	// KWin mit layer-shell: an.
	mitSchicht(t, capture.Erkannt{Schicht: capture.SchichtKWin, Kann: capture.Faehigkeiten{Still: true, Ebenen: true}})
	if en := eintragVon(l.e.menueEintraegeRoh(menueDatei), aktNeueLangeSeite); !en.an {
		t.Fatalf("kwin: grau: %q", en.erklaerung)
	}
	l.e.fuehreAus(layout.Context{}, aktNeueLangeSeite, true)
	if len(neueAufnahmeGesehen) != 1 {
		t.Fatalf("kwin: nicht gestartet: %v", neueAufnahmeGesehen)
	}
}

// Kritik Abschluss S18 K-2: Die Tafel bietet nur an, was diese Fassung kann (auto, kwin). Ein anderer Wert aus der
// Datei bleibt sichtbar und wählbar, mit dem Zusatz „not supported yet“.
func TestTafelAufnahmeschicht(t *testing.T) {
	z := -1
	for i, zeile := range tafelZeilen {
		if zeile.abschnitt == "capture" && zeile.schluessel == "backend" {
			z = i
		}
	}
	if z < 0 {
		t.Fatal("keine Zeile capture.backend")
	}
	var tf tafel
	tf.wert.Schicht = "auto"
	werte := func() []string {
		var r []string
		for _, o := range tf.optionen(z) {
			r = append(r, o.wert)
		}
		return r
	}
	// ADR-0080: alle drei Schichten sind gebaut.
	if w := werte(); !slices.Equal(w, []string{"auto", "kwin", "wlroots", "portal"}) {
		t.Errorf("Optionen %v, erwartet [auto kwin wlroots portal]", w)
	}
	// Weg „noch nicht unterstützt“ mit wlroots als nicht gebaut.
	alt := schichtGebaut
	t.Cleanup(func() { schichtGebaut = alt })
	schichtGebaut = func(s capture.Schicht) bool { return s != capture.SchichtWlroots && alt(s) }
	if w := werte(); !slices.Equal(w, []string{"auto", "kwin", "portal"}) {
		t.Errorf("Optionen %v, erwartet [auto kwin portal]", w)
	}
	tf.geladen.Schicht, tf.wert.Schicht = "wlroots", "wlroots"
	if w := werte(); !slices.Equal(w, []string{"auto", "kwin", "wlroots", "portal"}) {
		t.Errorf("mit wlroots aus der Datei: %v", w)
	}
	if txt := tf.optionText(z); !strings.Contains(txt, "not supported yet") || !strings.Contains(txt, "wlroots protocols") {
		t.Errorf("Text %q", txt)
	}
	// ADR-0078 Nachtrag 1 Punkt 3: maßgeblich ist der Wert beim Öffnen; wer auf auto wechselt, kann zurück.
	tf.wert.Schicht = "auto"
	if w := werte(); !slices.Equal(w, []string{"auto", "kwin", "wlroots", "portal"}) {
		t.Errorf("nach Wechsel auf auto: %v", w)
	}
	// Ein eben gewählter, nicht gebauter Wert ohne Datei-Herkunft kommt nicht hinzu.
	tf.geladen.Schicht, tf.wert.Schicht = "auto", "wlroots"
	if w := werte(); !slices.Equal(w, []string{"auto", "kwin", "portal"}) {
		t.Errorf("wlroots nicht aus der Datei: %v", w)
	}
}

// ADR-0079 Punkt 4: Über das Portal wählt PickColor die Farbe; „Include mouse pointer“ ist grau, sein Kürzel nennt
// den Grund. Unter KWin und ohne Erkennung bleibt alles wie bisher.
func TestPortalFarbeUndMauszeiger(t *testing.T) {
	altP, altK := farbePortal, farbeKWin
	t.Cleanup(func() { farbePortal, farbeKWin = altP, altK })
	var gerufen []string
	farbePortal = func(context.Context) (color.NRGBA, error) {
		gerufen = append(gerufen, "portal")
		return color.NRGBA{}, nil
	}
	farbeKWin = func(context.Context) (color.NRGBA, error) {
		gerufen = append(gerufen, "kwin")
		return color.NRGBA{}, nil
	}
	l := neuerLeistenLauf(t, image.Pt(1200, 800), 2)

	_, _ = farbeJeSchicht(context.Background()) // ohne Erkennung: KWin
	if g := mauszeigerGrau(); g != "" {
		t.Errorf("ohne Erkennung grau: %q", g)
	}
	mitSchicht(t, capture.Erkannt{Schicht: capture.SchichtPortal, Kann: capture.Faehigkeiten{Fenster: true, Alle: true, Farbe: true}})
	_, _ = farbeJeSchicht(context.Background())
	if !slices.Equal(gerufen, []string{"kwin", "portal"}) {
		t.Errorf("Farbwähler %v", gerufen)
	}
	en := eintragVon(l.e.menueEintraegeRoh(menueDatei), aktMauszeiger)
	if en.an || !strings.Contains(en.erklaerung, `"portal"`) {
		t.Errorf("Mauszeiger an %v, Erklärung %q", en.an, en.erklaerung)
	}
	vorher := l.e.mauszeiger
	l.e.fuehreAus(layout.Context{}, aktMauszeiger, true)
	if l.e.mauszeiger != vorher || l.e.meldung.Text != en.erklaerung {
		t.Errorf("Kürzel auf grauem Mauszeiger: umgeschaltet %v, Fußzeile %q", l.e.mauszeiger != vorher, l.e.meldung.Text)
	}
	if g := farbeGrau(); g != "" {
		t.Errorf("Portal mit Farbe grau: %q", g)
	}
	// Eine Schicht ohne Farbwähler (wlroots, ADR-0078 Punkt 5): grau, Kürzel nennt den Grund.
	mitSchicht(t, capture.Erkannt{Schicht: capture.SchichtWlroots, Kann: capture.Faehigkeiten{Still: true, Mauszeiger: true}})
	l.e.meldung.Text = ""
	l.e.fuehreAus(layout.Context{}, aktBildschirmFarbe, true)
	if g := farbeGrau(); g == "" || l.e.meldung.Text != g || l.e.bfarbe.laeuft {
		t.Errorf("wlroots: grau %q, Fußzeile %q, läuft %v", g, l.e.meldung.Text, l.e.bfarbe.laeuft)
	}
	mitSchicht(t, kwinFuerTest)
	if mauszeigerGrau() != "" || farbeGrau() != "" {
		t.Errorf("KWin grau: %q %q", mauszeigerGrau(), farbeGrau())
	}
}

var kwinFuerTest = capture.Erkannt{Schicht: capture.SchichtKWin,
	Kann: capture.Faehigkeiten{Still: true, Fenster: true, Alle: true, Mauszeiger: true, Farbe: true, Ebenen: true}}

// F-1669: Jede Graufunktion fragt genau ihre Fähigkeit ab — nur sie da: nicht grau; alle anderen da, sie nicht: grau
// mit dem Namen der Schicht.
func TestFaehigkeitGrauJeFaehigkeit(t *testing.T) {
	alle := capture.Faehigkeiten{Still: true, Fenster: true, Alle: true, Mauszeiger: true, Farbe: true, Ebenen: true}
	for _, f := range []struct {
		name   string
		grau   func() string
		allein capture.Faehigkeiten
		ohne   func(k *capture.Faehigkeiten)
	}{
		{"Farbe", farbeGrau, capture.Faehigkeiten{Farbe: true}, func(k *capture.Faehigkeiten) { k.Farbe = false }},
		{"Mauszeiger", mauszeigerGrau, capture.Faehigkeiten{Mauszeiger: true}, func(k *capture.Faehigkeiten) { k.Mauszeiger = false }},
	} {
		mitSchicht(t, capture.Erkannt{Schicht: capture.SchichtWlroots, Kann: f.allein})
		if g := f.grau(); g != "" {
			t.Errorf("%s: nur diese Fähigkeit, trotzdem grau: %q", f.name, g)
		}
		k := alle
		f.ohne(&k)
		mitSchicht(t, capture.Erkannt{Schicht: capture.SchichtWlroots, Kann: k})
		if g := f.grau(); !strings.Contains(g, `"wlroots"`) {
			t.Errorf("%s: ohne diese Fähigkeit %q, erwartet grau mit Schichtname", f.name, g)
		}
	}
}
