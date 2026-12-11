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
