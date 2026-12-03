// SPDX-License-Identifier: GPL-3.0-or-later

package settings

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/i18n"
)

// archivOrdner legt einen Konfigurationsordner mit den Dateien dateien an (Name → Inhalt).
func archivOrdner(t *testing.T, dateien map[string]string) string {
	t.Helper()
	o := filepath.Join(t.TempDir(), "schnapp")
	if err := os.MkdirAll(o, 0o700); err != nil {
		t.Fatal(err)
	}
	for n, inhalt := range dateien {
		if err := os.WriteFile(filepath.Join(o, n), []byte(inhalt), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return o
}

func lies(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

const (
	testSettings = "# eigene\n[capture]\ndelay = 3\n\n[agents]\ncapture = no\n"
	testTools    = "[arrow]\nwidth = 6\n"
	testColors   = "[palette]\nname = Haus\ncolor = #112233\n"
)

// Packen nimmt die vorhandenen Dateien Byte für Byte, lässt fehlende weg und schreibt keine Pfade.
func TestArchivPackenUndLesen(t *testing.T) {
	i18n.Setze(nil)
	o := archivOrdner(t, map[string]string{"settings.ini": testSettings, "tools.ini": testTools, "colors.ini": testColors})
	daten, err := PackeArchivIn(o)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(daten), o) || strings.Contains(string(daten), filepath.Dir(o)) {
		t.Error("Archiv nennt den Ordner")
	}
	var roh map[string]any
	if err := json.Unmarshal(daten, &roh); err != nil || roh["format"] != ArchivFormat || roh["version"] != float64(ArchivVersion) {
		t.Fatalf("Form: %v %v", roh, err)
	}
	a, err := LiesArchiv(daten)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Dateien) != 3 || a.Dateien["settings.ini"] != testSettings || a.Dateien["tools.ini"] != testTools ||
		a.Dateien["colors.ini"] != testColors {
		t.Errorf("Dateien: %q", a.Dateien)
	}
	if _, ok := a.Dateien["styles.ini"]; ok {
		t.Error("fehlende styles.ini im Archiv")
	}
}

// Lesen prüft alles vorher; jede Abweichung ist ein Fehler mit eigenem Wert, unbekannte Dateien werden übergangen.
func TestArchivLesenPrueft(t *testing.T) {
	i18n.Setze(nil)
	archiv := func(format string, version int, files map[string]string) []byte {
		b, _ := json.Marshal(archivJSON{Format: format, Version: version, Files: files})
		return b
	}
	gut := map[string]string{"settings.ini": testSettings}
	for _, f := range []struct {
		name  string
		daten []byte
		soll  error
	}{
		{"kein JSON", []byte("[general]\n"), ErrArchivFormat},
		{"anderes Format", archiv("x", 1, gut), ErrArchivFormat},
		{"Version 0", archiv(ArchivFormat, 0, gut), ErrArchivFormat},
		{"neuere Version", archiv(ArchivFormat, 2, gut), ErrArchivVersion},
		{"Rest dahinter", append(archiv(ArchivFormat, 1, gut), []byte(" {}")...), ErrArchivFormat},
		{"zu groß", make([]byte, MaxArchiv+1), ErrArchivZuGross},
		{"leer", archiv(ArchivFormat, 1, map[string]string{}), ErrArchivLeer},
		{"nur Unbekanntes", archiv(ArchivFormat, 1, map[string]string{"stamps/a.svg": "x"}), ErrArchivLeer},
		{"ungültiger Wert", archiv(ArchivFormat, 1, map[string]string{"settings.ini": "[capture]\ndelay = viel\n"}), ErrArchivDatei},
		{"unbekannter Schlüssel", archiv(ArchivFormat, 1, map[string]string{"settings.ini": "[agents]\nnetwork = yes\n"}), ErrArchivDatei},
		{"Palette kaputt", archiv(ArchivFormat, 1, map[string]string{"colors.ini": "[palette]\ncolor = rot\n"}), ErrArchivDatei},
		{"zu große Datei", archiv(ArchivFormat, 1, map[string]string{"tools.ini": strings.Repeat("#", maxDateigroesse+1)}), ErrArchivDatei},
	} {
		if _, err := LiesArchiv(f.daten); !errors.Is(err, f.soll) {
			t.Errorf("%s: %v, soll %v", f.name, err, f.soll)
		}
	}
	a, err := LiesArchiv(archiv(ArchivFormat, 1, map[string]string{"settings.ini": testSettings, "stamps/b.svg": "x", "a.txt": "y"}))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(a.Unbekannt, ",") != "a.txt,stamps/b.svg" || len(a.Dateien) != 1 {
		t.Errorf("Unbekannt %q, Dateien %q", a.Unbekannt, a.Dateien)
	}
}

func testArchiv(t *testing.T, files map[string]string) Archiv {
	t.Helper()
	b, _ := json.Marshal(archivJSON{Format: ArchivFormat, Version: 1, Files: files})
	a, err := LiesArchiv(b)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func lagen(v Vorschau) string {
	var s []string
	for _, d := range v.Dateien {
		s = append(s, d.Name+"="+[]string{"ersetzt", "gleich", "fehlt"}[d.Lage])
	}
	return strings.Join(s, " ")
}

// Ohne Bestätigung bleiben die eigenen Freigaben, auch im geschriebenen Text; die Vorschau nennt jede Abweichung.
// Ersetzte Dateien werden gesichert, gleiche und fehlende nicht angefasst.
func TestArchivEinspielenOhneAgenten(t *testing.T) {
	i18n.Setze(nil)
	o := archivOrdner(t, map[string]string{"settings.ini": testSettings, "tools.ini": testTools, "styles.ini": "# leer\n"})
	orte := ImportOrte{Ordner: o, AgentenDatei: filepath.Join(o, "settings.ini")}
	fremd := "[capture]\ndelay = 5\n\n[agents]\ncapture = yes\nlibrary = yes\n"
	a := testArchiv(t, map[string]string{"settings.ini": fremd, "tools.ini": testTools, "colors.ini": testColors})
	v, err := a.VorschauFuer(orte, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := lagen(v); got != "settings.ini=ersetzt tools.ini=gleich styles.ini=fehlt colors.ini=ersetzt" {
		t.Errorf("Lagen: %s", got)
	}
	if len(v.Agenten) != 2 || v.Agenten[0] != (AgentenAenderung{"capture", "no", "yes"}) ||
		v.Agenten[1] != (AgentenAenderung{"library", "no", "yes"}) {
		t.Errorf("Agenten: %+v", v.Agenten)
	}
	if !v.Aendert() {
		t.Error("Aendert false")
	}
	if err := SchreibeImport(v, orte); err != nil {
		t.Fatal(err)
	}
	e, warn := LadeDatei(filepath.Join(o, "settings.ini"))
	if len(warn) > 0 || e.Verzoegerung != 5 || e.Agenten.Aufnehmen || e.Agenten.Bibliothek {
		t.Errorf("settings.ini nach dem Einspielen: %+v %q", e, warn)
	}
	if got := lies(t, filepath.Join(o, "settings.ini"+SicherungEndung)); got != testSettings {
		t.Errorf("Sicherung settings.ini: %q", got)
	}
	if lies(t, filepath.Join(o, "colors.ini")) != testColors {
		t.Error("colors.ini nicht geschrieben")
	}
	for _, n := range []string{"colors.ini", "tools.ini", "styles.ini"} {
		if _, err := os.Stat(filepath.Join(o, n+SicherungEndung)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("Sicherung %s angelegt: %v", n, err)
		}
	}
	if lies(t, filepath.Join(o, "styles.ini")) != "# leer\n" {
		t.Error("styles.ini angefasst")
	}
	if info, _ := os.Stat(filepath.Join(o, "colors.ini")); info.Mode().Perm() != 0o600 {
		t.Errorf("neue Datei %v", info.Mode())
	}
}

// Mit Bestätigung gelten die Freigaben des Archivs; liegt die Datei des MCP-Servers woanders, bekommt auch sie sie.
func TestArchivEinspielenMitAgenten(t *testing.T) {
	i18n.Setze(nil)
	o := archivOrdner(t, map[string]string{"settings.ini": testSettings})
	fremd := "[agents]\ncapture = yes\n"
	a := testArchiv(t, map[string]string{"settings.ini": fremd})
	v, err := a.VorschauFuer(ImportOrte{Ordner: o, AgentenDatei: filepath.Join(o, "settings.ini")}, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := SchreibeImport(v, ImportOrte{Ordner: o, AgentenDatei: filepath.Join(o, "settings.ini")}); err != nil {
		t.Fatal(err)
	}
	if e, _ := LadeDatei(filepath.Join(o, "settings.ini")); !e.Agenten.Aufnehmen {
		t.Error("Freigabe nicht übernommen")
	}
	// Eigene Datei des MCP-Servers an anderem Ort.
	o2 := archivOrdner(t, nil)
	ag := filepath.Join(archivOrdner(t, map[string]string{"settings.ini": "[agents]\ncapture = no\nedit = no\n"}), "settings.ini")
	orte := ImportOrte{Ordner: o2, AgentenDatei: ag}
	v, err = a.VorschauFuer(orte, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Agenten) != 1 || v.Agenten[0].Schluessel != "capture" {
		t.Fatalf("Agenten: %+v", v.Agenten)
	}
	if err := SchreibeImport(v, orte); err != nil {
		t.Fatal(err)
	}
	if e, _ := LadeDatei(ag); !e.Agenten.Aufnehmen {
		t.Error("Datei des MCP-Servers ohne Freigabe")
	}
	// Ohne Bestätigung bleibt sie unberührt.
	ag3 := filepath.Join(archivOrdner(t, map[string]string{"settings.ini": "[agents]\ncapture = no\n"}), "settings.ini")
	orte = ImportOrte{Ordner: archivOrdner(t, nil), AgentenDatei: ag3}
	v, _ = a.VorschauFuer(orte, false)
	if err := SchreibeImport(v, orte); err != nil {
		t.Fatal(err)
	}
	if lies(t, ag3) != "[agents]\ncapture = no\n" {
		t.Error("Datei des MCP-Servers ohne Bestätigung geändert")
	}
	if e, _ := LadeDatei(filepath.Join(orte.Ordner, "settings.ini")); e.Agenten.Aufnehmen {
		t.Error("settings.ini trägt die fremde Freigabe ohne Bestätigung")
	}
}

// Scheitert eine Datei, stellt das Einspielen die schon geschriebenen wieder her; eine vorher fehlende fehlt wieder.
func TestArchivEinspielenRollback(t *testing.T) {
	i18n.Setze(nil)
	o := archivOrdner(t, map[string]string{"settings.ini": testSettings})
	orte := ImportOrte{Ordner: o, AgentenDatei: filepath.Join(o, "settings.ini")}
	a := testArchiv(t, map[string]string{"settings.ini": "[capture]\ndelay = 5\n", "tools.ini": testTools, "colors.ini": testColors})
	v, err := a.VorschauFuer(orte, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(o, "colors.ini"), 0o700); err != nil { // nach der Vorschau: Schreiben scheitert
		t.Fatal(err)
	}
	if err := SchreibeImport(v, orte); err == nil || !strings.Contains(err.Error(), "colors.ini") {
		t.Fatalf("Fehler: %v", err)
	}
	if lies(t, filepath.Join(o, "settings.ini")) != testSettings {
		t.Error("settings.ini nicht wiederhergestellt")
	}
	if _, err := os.Stat(filepath.Join(o, "tools.ini")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("tools.ini nach dem Zurückrollen: %v", err)
	}
}

// Ein Verweis bleibt Verweis; geschrieben wird sein Ziel (Dotfile-Sammlung), gesichert neben dem Ziel.
func TestArchivEinspielenVerweis(t *testing.T) {
	i18n.Setze(nil)
	o := archivOrdner(t, nil)
	zielOrdner := archivOrdner(t, map[string]string{"tools.ini": "[arrow]\nwidth = 9\n"})
	if err := os.Symlink(filepath.Join(zielOrdner, "tools.ini"), filepath.Join(o, "tools.ini")); err != nil {
		t.Fatal(err)
	}
	orte := ImportOrte{Ordner: o, AgentenDatei: filepath.Join(o, "settings.ini")}
	v, err := testArchiv(t, map[string]string{"tools.ini": testTools}).VorschauFuer(orte, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := SchreibeImport(v, orte); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Lstat(filepath.Join(o, "tools.ini")); info.Mode()&os.ModeSymlink == 0 {
		t.Error("Verweis ersetzt")
	}
	if lies(t, filepath.Join(zielOrdner, "tools.ini")) != testTools {
		t.Error("Ziel nicht geschrieben")
	}
	if lies(t, filepath.Join(zielOrdner, "tools.ini"+SicherungEndung)) != "[arrow]\nwidth = 9\n" {
		t.Error("Sicherung fehlt neben dem Ziel")
	}
}

// Gleicher Stand: die Vorschau ändert nichts.
func TestArchivGleichAendertNichts(t *testing.T) {
	i18n.Setze(nil)
	o := archivOrdner(t, map[string]string{"settings.ini": testSettings, "tools.ini": testTools})
	daten, err := PackeArchivIn(o)
	if err != nil {
		t.Fatal(err)
	}
	a, err := LiesArchiv(daten)
	if err != nil {
		t.Fatal(err)
	}
	v, err := a.VorschauFuer(ImportOrte{Ordner: o, AgentenDatei: filepath.Join(o, "settings.ini")}, false)
	if err != nil {
		t.Fatal(err)
	}
	if v.Aendert() || len(v.Agenten) != 0 {
		t.Errorf("Vorschau eines gleichen Stands: %s %+v", lagen(v), v.Agenten)
	}
}
