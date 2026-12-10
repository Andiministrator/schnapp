// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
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
	if w := werte(); !slices.Equal(w, []string{"auto", "kwin"}) {
		t.Errorf("Optionen %v, erwartet [auto kwin]", w)
	}
	tf.geladen.Schicht, tf.wert.Schicht = "portal", "portal"
	if w := werte(); !slices.Equal(w, []string{"auto", "kwin", "portal"}) {
		t.Errorf("mit portal aus der Datei: %v", w)
	}
	if txt := tf.optionText(z); !strings.Contains(txt, "not supported yet") || !strings.Contains(txt, "Desktop portal") {
		t.Errorf("Text %q", txt)
	}
	// ADR-0078 Nachtrag 1 Punkt 3: maßgeblich ist der Wert beim Öffnen; wer auf auto wechselt, kann zurück.
	tf.wert.Schicht = "auto"
	if w := werte(); !slices.Equal(w, []string{"auto", "kwin", "portal"}) {
		t.Errorf("nach Wechsel auf auto: %v", w)
	}
	// Ein eben gewählter, nicht gebauter Wert ohne Datei-Herkunft kommt nicht hinzu.
	tf.geladen.Schicht, tf.wert.Schicht = "auto", "wlroots"
	if w := werte(); !slices.Equal(w, []string{"auto", "kwin"}) {
		t.Errorf("wlroots nicht aus der Datei: %v", w)
	}
}
