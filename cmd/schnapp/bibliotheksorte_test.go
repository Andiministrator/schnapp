// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/library"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// ADR-0016 Nachtrag 13: Die Kommandozeile nimmt Ordner und Muster aus settings.ini; ein unerlaubter Ordner ist ein
// Fehler mit eigenem Text, kein stiller Rückfall auf die Voreinstellung.
func TestBibliotheksOrteAusEinstellungen(t *testing.T) {
	i18n.Setze(nil)
	heim := t.TempDir()
	t.Setenv("HOME", heim)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("XDG_CACHE_HOME", "")
	ini := filepath.Join(heim, ".config", "schnapp", "settings.ini")
	if err := os.MkdirAll(filepath.Dir(ini), 0o700); err != nil {
		t.Fatal(err)
	}
	schreibe := func(s string) {
		if err := os.WriteFile(ini, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	schreibe("[library]\nfolder = ~/Aufnahmen\nname = {date}/{n}\n")
	o, err := bibliotheksOrte()
	if err != nil || o.Ablage != filepath.Join(heim, "Aufnahmen") || o.Muster != "{date}/{n}" || !strings.Contains(filepath.Base(o.Index), "bibliothek-") {
		t.Fatalf("Orte %+v, %v", o, err)
	}
	schreibe("[library]\nfolder = /\n")
	_, err = bibliotheksOrte()
	if !errors.Is(err, library.ErrAblage) || !strings.Contains(nutzerFehler(err), "[library] folder") ||
		!strings.Contains(speicherFehler(err).Error(), "[library] folder") || !strings.Contains(agentGrund(err), "[library] folder") {
		t.Errorf("Fehler %v: %q / %q / %q", err, nutzerFehler(err), speicherFehler(err), agentGrund(err))
	}
	err = library.ErrMuster
	if !strings.Contains(nutzerFehler(err), "[library] name") || !strings.Contains(speicherFehler(err).Error(), "[library] name") ||
		!strings.Contains(agentGrund(err), "[library] name") {
		t.Errorf("Muster: %q / %q / %q", nutzerFehler(err), speicherFehler(err), agentGrund(err))
	}
}

// Kritik 11.12. K-6: Der MCP-Server nimmt Ordner und Muster aus seiner eigenen Einstellungsdatei im Heim.
func TestMcpOrteAusEinstellungen(t *testing.T) {
	heim := t.TempDir()
	ini, err := settings.AgentenPfadIn(heim)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(ini), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ini, []byte("[library]\nfolder = ~/Agentenbilder\nname = {date}/{n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var an mcpAnschluesse
	an.mitHeim(heim, func(string) string { return "" })
	o, err := an.orte()
	if err != nil || o.Ablage != filepath.Join(heim, "Agentenbilder") || o.Muster != "{date}/{n}" || !o.Fremd {
		t.Errorf("Orte %+v, %v", o, err)
	}
}

// Kritik 11.12. K-6: Jeder Weg der Kommandozeile bestimmt die Orte über bibliotheksOrte (oder beim MCP-Server über
// OrteMit); ein Aufruf von library.OrteAus übersähe [library] folder und name.
func TestOrteNurUeberEinstellungen(t *testing.T) {
	dateien, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range dateien {
		if strings.HasSuffix(d, "_test.go") {
			continue
		}
		b, err := os.ReadFile(d)
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(string(b), "library.OrteAus("); n > 0 {
			t.Errorf("%s ruft library.OrteAus %d-mal; Orte nur über bibliotheksOrte", d, n)
		}
	}
}
