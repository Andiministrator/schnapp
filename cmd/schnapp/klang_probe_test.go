// SPDX-License-Identifier: GPL-3.0-or-later

//go:build probe

package main

import (
	"bytes"
	"strings"
	"testing"
)

// F-1580 (Kritik B-6 zum Abschluss Sprint 15): Im Probe-Build bleibt das Auslösegeräusch still, denn der virtuelle KWin
// teilt sich den Ton mit der echten Sitzung (ADR-0066). Der Name beginnt mit TestProbe, damit die CI ihn unter Tag
// probe fährt. PATH zeigt auf einen leeren Ordner: Auch ein Fehler im Schalter spielte so nichts ab.
func TestProbeKlangStill(t *testing.T) {
	t.Setenv("SCHNAPP_DEBUG", "1")
	t.Setenv("PATH", t.TempDir())
	t.Setenv("XDG_DATA_DIRS", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	if !ohneKlang {
		t.Fatal("ohneKlang ist im Probe-Build nicht gesetzt")
	}
	var b bytes.Buffer
	echteAnschluesse().klang(&b)
	if !strings.Contains(b.String(), "im Probe-Build still") {
		t.Errorf("Klang im Probe-Build nicht still: %q", b.String())
	}
	// Kritik B-7: auch kein Weckstrom (er liefe über die echte Audioausgabe). Ohne die Sperre stünde die Zeile
	// „Audioausgabe wecken“ im Protokoll, auch bei leerem PATH.
	b.Reset()
	echteAnschluesse().wecke(&b)()
	if strings.Contains(b.String(), "Audioausgabe wecken") {
		t.Errorf("Probe-Build weckt die Audioausgabe: %q", b.String())
	}
}
