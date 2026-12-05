// SPDX-License-Identifier: GPL-3.0-or-later

// Tests aus der Kritik (Fable) am Orchestrator der Sitzung 05.12.2026 nachmittags (orch3).
package settings

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Randfälle von zeileGueltig/Heilung: Wirksames bleibt, was der Leser vorher las.
func TestOrch3HeilungRandfaelle(t *testing.T) {
	for _, f := range []struct{ name, ein string }{
		{"Kommentar am Ende der letzten Zeile", "[capture]\ncursor = yes\ncursor = no # aus\n"},
		{"CRLF letzte Zeile ohne Umbruch", "[agents]\r\nimage = no\r\nimage = nein"},
		{"CRLF gültig", "[agents]\r\nimage = no\r\nimage = yes\r\n"},
		{"unbekannter Schlüssel doppelt", "[capture]\nfremd = 1\nfremd = 2\n"},
		{"gültig, ungültig, gültig", "[library]\ncleanup = true\ncleanup = no\ncleanup = false\n"},
		{"gültig, gültig, ungültig", "[library]\ncleanup = true\ncleanup = false\ncleanup = no\n"},
		{"BOM vor Kopf", "\xef\xbb\xbf[agents]\ncapture = yes\n[agents]\ncapture = ja\n"},
		{"Zeile ohne = zuletzt", "[agents]\ncapture = yes\ncapture\n"},
		{"agents alle fünf", "[agents]\ncapture = yes\nlibrary = yes\nedit = yes\nconfirm = no\nimage = no\n[agents]\ncapture = 1\nlibrary = 0\nedit = on\nconfirm = off\nimage = x\n"},
	} {
		vor, _ := Parse("", f.ein)
		aus := setzeZeilen(f.ein, []Aenderung{{"toolbar", "names", "yes"}})
		nach, _ := Parse("", aus)
		vor.Werkzeugleiste.Namen = true
		if !reflect.DeepEqual(vor, nach) {
			t.Errorf("%s: wirksam anders\nein: %q\naus: %q", f.name, f.ein, aus)
		}
		t.Logf("%s:\n  ein %q\n  aus %q", f.name, f.ein, aus)
	}
}

// Export der Einstellungen bei doppelten Schlüsseln (Altlast F-1477): gleiche Datei, verschiedenes Urteil je nachdem, ob
// die Agentendatei dieselbe ist (Normalfall) oder eine eigene.
func TestOrch3ExportAltlast(t *testing.T) {
	alt := "[toolbar]\nnames = yes\n\n[toolbar]\nnames = no\n"
	a := t.TempDir()
	if err := os.WriteFile(filepath.Join(a, "settings.ini"), []byte(alt), 0o600); err != nil {
		t.Fatal(err)
	}
	_, errGleich := PackeArchivIn(ImportOrte{Ordner: a, AgentenDatei: filepath.Join(a, "settings.ini")})
	b := t.TempDir()
	ag := filepath.Join(b, "settings.ini")
	if err := os.WriteFile(ag, []byte("[agents]\ncapture = no\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	daten, errEigen := PackeArchivIn(ImportOrte{Ordner: a, AgentenDatei: ag})
	t.Logf("Agentendatei = settings.ini: %v", errGleich)
	t.Logf("eigene Agentendatei:         %v (Archiv enthält ein [toolbar]: %v)", errEigen, strings.Count(string(daten), "[toolbar]") == 1)
	if (errGleich == nil) != (errEigen == nil) {
		t.Errorf("Export derselben settings.ini mit Altlast: einmal %v, einmal %v", errGleich, errEigen)
	}
}
