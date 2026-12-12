// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/capture"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/library"
	"github.com/Andiministrator/schnapp/internal/selection"
	"github.com/Andiministrator/schnapp/internal/ui"
)

// F-1748: Eine unerlaubte Ablage endet vor Countdown, Overlay und Quelle, nicht erst beim Ablegen. Mit --output gilt
// die Bibliothek nicht, dort wird nicht geprüft.
func TestAblageVorDerAufnahmeGeprueft(t *testing.T) {
	i18n.Setze(nil)
	for _, modus := range []Modus{ModusBereich, ModusBildschirm, ModusFenster, ModusWiederholen, ModusScroll} {
		l := neuerLauf(t)
		var gerufen []string
		l.an.quelle = func(capture.Erkannt) (capture.Quelle, error) { gerufen = append(gerufen, "quelle"); return l.q, nil }
		l.an.monitore = func() ([]ui.Monitor, error) { gerufen = append(gerufen, "monitore"); return nil, nil }
		l.an.overlay = func([]ui.MonitorBild, selection.Modus, func(ui.OverlayErgebnis)) (ui.OverlayErgebnis, error) {
			gerufen = append(gerufen, "overlay")
			return ui.OverlayErgebnis{}, nil
		}
		l.an.warte = func(int, io.Writer) bool { gerufen = append(gerufen, "warte"); return false }
		l.an.pruefeAblage = func() error { return library.ErrAblageHeim }
		var meldung []string
		l.an.melde = func(s string) { meldung = append(meldung, s) }
		code, aus, fehler := l.fuehre(Auftrag{Modus: modus, Verzoegerung: 3})
		if code != exitFehler || aus != "" || len(gerufen) != 0 || len(l.abgelegt) != 0 {
			t.Errorf("%v: Exit %d, stdout %q, gerufen %v, abgelegt %d", modus, code, aus, gerufen, len(l.abgelegt))
		}
		if !strings.Contains(fehler, "[library] folder") || !strings.Contains(fehler, "home folder or a folder above it") ||
			len(meldung) != 1 {
			t.Errorf("%v: Meldung %q, Benachrichtigung %v", modus, fehler, meldung)
		}
	}
	// --output legt nicht in der Bibliothek ab: keine Prüfung.
	l := neuerLauf(t)
	geprueft := false
	l.an.pruefeAblage = func() error { geprueft = true; return library.ErrAblageHeim }
	l.overlayErg = ui.OverlayErgebnis{Monitor: 0, Bereich: image.Rect(0, 0, 2, 2)}
	ziel := filepath.Join(t.TempDir(), "aus.png")
	if code, _, fehler := l.fuehre(Auftrag{Modus: ModusBereich, Ausgabe: ziel}); code != exitOK || geprueft {
		t.Errorf("--output: Exit %d, geprüft %v, %s", code, geprueft, fehler)
	}
}

// F-1749: Mit einem hängenden Symlink als [library] folder öffnet schnapp DATEI trotzdem den Editor (die Tafel bleibt
// erreichbar); die Warnung und das gescheiterte Speichern nennen den Symlink, nicht Heim, eigene Ordner, Papierkorb.
func TestEditorTrotzUngueltigerAblage(t *testing.T) {
	i18n.Setze(nil)
	heim := t.TempDir()
	t.Setenv("HOME", heim)
	for _, name := range []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME"} {
		t.Setenv(name, "")
	}
	link := filepath.Join(heim, "weg")
	if err := os.Symlink(filepath.Join(heim, "gibt-es-nicht", "x"), link); err != nil {
		t.Fatal(err)
	}
	ini := filepath.Join(heim, ".config", "schnapp", "settings.ini")
	if err := os.MkdirAll(filepath.Dir(ini), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ini, []byte("[library]\nfolder = ~/weg/bilder\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := bibliotheksOrte(); err == nil {
		t.Fatal("hängender Symlink als Ablage angenommen")
	}
	bild := schreibeEinfachesPNG(t, heim, "bild.png")

	var warnung []string
	altW := warneOhneBibliothek
	warneOhneBibliothek = func(s string) { warnung = append(warnung, s) }
	t.Cleanup(func() { warneOhneBibliothek = altW })
	var geo ui.Geoeffnet
	var anb *ui.Anbindung
	gestartet := false
	altE := editorStarten
	editorStarten = func(g ui.Geoeffnet, a *ui.Anbindung) error { geo, anb, gestartet = g, a, true; return nil }
	t.Cleanup(func() { editorStarten = altE })

	t.Cleanup(func() { ui.SetzeOhneAblage(false) })
	if err := oeffneImEditor(bild, false, document.KanteAbriss); err != nil {
		t.Fatalf("Öffnen: %v", err)
	}
	if !ui.OhneAblage() {
		t.Error("„New capture“ nicht gesperrt (F-1764)")
	}
	if !gestartet || anb != nil || geo.Dokument == nil || geo.Aussen {
		t.Fatalf("Editor gestartet %v, Anbindung %v, Dokument %v, Aussen %v", gestartet, anb, geo.Dokument != nil, geo.Aussen)
	}
	if len(warnung) != 1 || !strings.Contains(warnung[0], "symbolic link") || strings.Contains(warnung[0], "trash") {
		t.Errorf("Warnung %q", warnung)
	}
	_, err := geo.Speichern(geo.Dokument)
	if err == nil || !ungesichert(err) || !strings.Contains(nutzerFehler(err), "symbolic link") {
		t.Errorf("Speichern: %v / %q", err, nutzerFehler(err))
	}
	// Die geöffnete Datei bleibt unberührt, eine Ablage entsteht nicht.
	if _, err := os.Lstat(filepath.Join(heim, "gibt-es-nicht")); err == nil {
		t.Error("Ordner hinter dem Symlink angelegt")
	}
	if geo.Rettung != nil {
		geo.Rettung.Ende() // Rettungskopie dieses Tests nicht liegen lassen
	}
}

// F-1749: Jeder Grund hat seinen eigenen Text auf allen Wegen (Kommandozeile, Tafel, Agent).
func TestAblageGruendeEinzeln(t *testing.T) {
	i18n.Setze(nil)
	for err, soll := range map[error]string{
		library.ErrAblageSymlink: "symbolic link",
		library.ErrAblageRelativ: "absolute path",
		library.ErrAblageHeim:    "home folder",
		library.ErrAblageEigen:   "Schnapp's own folders",
		library.ErrAblageSandbox: "Flatpak sandbox",
	} {
		eingepackt := fmt.Errorf("library: %w", err)
		for weg, s := range map[string]string{"nutzer": nutzerFehler(eingepackt), "speichern": speicherFehler(eingepackt).Error(), "agent": agentGrund(eingepackt)} {
			if !strings.Contains(s, soll) || !strings.Contains(s, "[library] folder") {
				t.Errorf("%v über %s: %q, Soll mit %q", err, weg, s, soll)
			}
		}
	}
}

// F-1748 über MCP: Ohne output endet capture_screen bei unerlaubter Ablage vor Dialog und Aufnahme, mit dem Grund.
// Mit output nennt die Prüfung des Ziels den wahren Grund statt „location unknown“ (F-1749).
func TestMcpAblageVorDerAufnahme(t *testing.T) {
	l := neuerMcpLauf(t)
	l.an.orte = func() (library.Orte, error) {
		return library.Orte{}, fmt.Errorf("library: %w", library.ErrAblageSymlink)
	}
	e := l.rufe(t, "capture_screen", `{"screen":"DP-1"}`)
	if !e.Fehler || len(l.schritte) != 0 || !strings.Contains(text(e), "Nothing was captured") ||
		!strings.Contains(text(e), "symbolic link") || !strings.Contains(text(e), "[library] folder") {
		t.Errorf("ohne output: %q, Schritte %v", text(e), l.schritte)
	}
	ziel := filepath.Join(t.TempDir(), "aus.png")
	e = l.rufe(t, "capture_screen", `{"screen":"DP-1","output":`+strconvQuote(ziel)+`}`)
	if !e.Fehler || len(l.schritte) != 0 || !strings.Contains(text(e), "symbolic link") {
		t.Errorf("mit output: %q, Schritte %v", text(e), l.schritte)
	}
}

func strconvQuote(s string) string { return fmt.Sprintf("%q", s) }

// F-1758: Die Anleitung an den Client nennt alle Aufnahmeschichten, nicht nur KDE (wie docs/agents.md).
func TestMcpAnleitungAlleDesktops(t *testing.T) {
	for _, s := range []string{"KDE Plasma", "wlroots", "desktop portal"} {
		if !strings.Contains(mcpAnleitung, s) {
			t.Errorf("Anleitung ohne %q: %s", s, mcpAnleitung)
		}
	}
	if strings.Contains(mcpAnleitung, "on a KDE Plasma (Wayland) desktop") {
		t.Error("Anleitung nennt nur KDE Plasma")
	}
}

// F-1762: Die echten Anschlüsse prüfen die Ablage wirklich (die Closure in echteAnschluesse), und der MCP-Server mit
// seiner echten Einstellungsdatei (mitHeim) lehnt vor Dialog und Aufnahme ab — nicht nur mit Attrappen.
func TestAblageVorabpruefungEchtVerdrahtet(t *testing.T) {
	i18n.Setze(nil)
	heim := t.TempDir()
	t.Setenv("HOME", heim)
	for _, name := range []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME"} {
		t.Setenv(name, "")
	}
	ini := filepath.Join(heim, ".config", "schnapp", "settings.ini")
	if err := os.MkdirAll(filepath.Dir(ini), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ini, []byte("[agents]\ncapture = yes\nconfirm = no\n[library]\nfolder = /\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	an := echteAnschluesse()
	if an.pruefeAblage == nil {
		t.Fatal("echteAnschluesse ohne Vorabprüfung der Ablage")
	}
	if err := an.pruefeAblage(); !errors.Is(err, library.ErrAblageHeim) {
		t.Errorf("Vorabprüfung: %v, Soll ErrAblageHeim", err)
	}

	l := neuerMcpLauf(t)
	l.an.mitHeim(heim, func(string) string { return "" })
	e := l.rufe(t, "capture_screen", `{"screen":"DP-1"}`)
	if !e.Fehler || len(l.schritte) != 0 || !strings.Contains(text(e), "home folder") {
		t.Errorf("MCP mit echter Datei: %q, Schritte %v", text(e), l.schritte)
	}
}
