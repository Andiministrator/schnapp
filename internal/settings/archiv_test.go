// SPDX-License-Identifier: GPL-3.0-or-later

package settings

import (
	"encoding/json"
	"errors"
	"fmt"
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
	daten, err := PackeArchivIn(ImportOrte{Ordner: o})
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
	if _, err := SchreibeImport(v, orte); err != nil {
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
	if _, err := SchreibeImport(v, ImportOrte{Ordner: o, AgentenDatei: filepath.Join(o, "settings.ini")}); err != nil {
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
	if _, err := SchreibeImport(v, orte); err != nil {
		t.Fatal(err)
	}
	if e, _ := LadeDatei(ag); !e.Agenten.Aufnehmen {
		t.Error("Datei des MCP-Servers ohne Freigabe")
	}
	// Ohne Bestätigung bleibt sie unberührt.
	ag3 := filepath.Join(archivOrdner(t, map[string]string{"settings.ini": "[agents]\ncapture = no\n"}), "settings.ini")
	orte = ImportOrte{Ordner: archivOrdner(t, nil), AgentenDatei: ag3}
	v, _ = a.VorschauFuer(orte, false)
	if _, err := SchreibeImport(v, orte); err != nil {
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
	if _, err := SchreibeImport(v, orte); err == nil || !strings.Contains(err.Error(), "colors.ini") {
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
	if _, err := SchreibeImport(v, orte); err != nil {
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
	daten, err := PackeArchivIn(ImportOrte{Ordner: o})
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

// Kritik #425 K-3/K-4 (F-1357, F-1358): Der Export packt nichts, was der Import ablehnen würde, und kein leeres Archiv.
func TestArchivExportPrueft(t *testing.T) {
	i18n.Setze(nil)
	for name, inhalt := range map[string]string{
		"settings.ini": "[general]\nfarbe = blau\n",
		"tools.ini":    "[arrow]\nunbekannt = 1\n",
		"colors.ini":   "[palette]\ncolor = rot\n",
		"styles.ini":   "# \xff\n",
	} {
		o := archivOrdner(t, map[string]string{name: inhalt})
		_, err := PackeArchivIn(ImportOrte{Ordner: o})
		var df *ArchivDateiFehler
		if !errors.As(err, &df) || df.Name != name {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := PackeArchivIn(ImportOrte{Ordner: archivOrdner(t, nil)}); !errors.Is(err, ErrArchivLeer) {
		t.Errorf("leerer Ordner: %v", err)
	}
}

// K-9 (F-1363): Der Export nimmt die Freigaben aus der Datei des MCP-Servers, wenn sie woanders liegt.
func TestArchivExportAgentenAusEigenerDatei(t *testing.T) {
	i18n.Setze(nil)
	o := archivOrdner(t, map[string]string{"settings.ini": "[capture]\ndelay = 3\n"})
	ag := filepath.Join(archivOrdner(t, map[string]string{"settings.ini": "[agents]\ncapture = yes\n"}), "settings.ini")
	daten, err := PackeArchivIn(ImportOrte{Ordner: o, AgentenDatei: ag})
	if err != nil {
		t.Fatal(err)
	}
	a, err := LiesArchiv(daten)
	if err != nil {
		t.Fatal(err)
	}
	if e, _ := Parse("x", a.Dateien["settings.ini"]); !e.Agenten.Aufnehmen || e.Verzoegerung != 3 {
		t.Errorf("settings.ini im Archiv: %q", a.Dateien["settings.ini"])
	}
}

// K-4 (F-1358): Kaputte eigene Dateien sperren den Import nicht; sie werden ersetzt und roh gesichert.
func TestArchivEigeneKaputteDateien(t *testing.T) {
	i18n.Setze(nil)
	gross := "[arrow]\n" + strings.Repeat("# x\n", maxDateigroesse/4+10)
	o := archivOrdner(t, map[string]string{"settings.ini": "[general]\nfarbe = blau\n[agents]\ncapture = no\n",
		"colors.ini": "# \xff\n", "tools.ini": gross})
	orte := ImportOrte{Ordner: o, AgentenDatei: filepath.Join(o, "settings.ini")}
	a := testArchiv(t, map[string]string{"settings.ini": "[capture]\ndelay = 4\n", "colors.ini": testColors, "tools.ini": testTools})
	v, err := a.VorschauFuer(orte, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := lagen(v); got != "settings.ini=ersetzt tools.ini=ersetzt styles.ini=fehlt colors.ini=ersetzt" {
		t.Fatalf("Lagen: %s", got)
	}
	n, err := SchreibeImport(v, orte)
	if err != nil || n != 3 {
		t.Fatalf("gesichert %d: %v", n, err)
	}
	if lies(t, filepath.Join(o, "colors.ini"+SicherungEndung)) != "# \xff\n" || lies(t, filepath.Join(o, "tools.ini"+SicherungEndung)) != gross {
		t.Error("Sicherung nicht roh")
	}
	if info, _ := os.Stat(filepath.Join(o, "tools.ini"+SicherungEndung)); info.Mode().Perm() != 0o600 {
		t.Errorf("Sicherung %v", info.Mode())
	}
}

// K-6, K-9 (F-1360, F-1363): Unbekannte Namen maskiert, gekürzt, höchstens fünf; ein „}“ hinter dem JSON ist ein Fehler.
func TestArchivUnbekannteUndRest(t *testing.T) {
	i18n.Setze(nil)
	files := map[string]string{"settings.ini": testSettings, "a\n\nAlles gut.": "y"}
	for i := range 8 {
		files[fmt.Sprintf("stamps/%d.svg", i)] = "z"
	}
	a := testArchiv(t, files)
	if len(a.Unbekannt) != 5 || a.UnbekanntMehr != 4 {
		t.Fatalf("Unbekannt %q, mehr %d", a.Unbekannt, a.UnbekanntMehr)
	}
	for _, n := range a.Unbekannt {
		if strings.ContainsAny(n, "\n\r") {
			t.Errorf("Name roh: %q", n)
		}
	}
	b, _ := json.Marshal(archivJSON{Format: ArchivFormat, Version: 1, Files: map[string]string{"settings.ini": testSettings}})
	for _, rest := range []string{" }", " ]", "x"} {
		if _, err := LiesArchiv(append(b, rest...)); !errors.Is(err, ErrArchivFormat) {
			t.Errorf("Rest %q: %v", rest, err)
		}
	}
}

// K-7 (F-1361): Mit Kästchen wird die eigene Datei des MCP-Servers gesichert; scheitert sie, rollen die übrigen zurück.
func TestArchivAgentenDateiSicherungUndRueckbau(t *testing.T) {
	i18n.Setze(nil)
	o := archivOrdner(t, map[string]string{"settings.ini": testSettings})
	agOrdner := archivOrdner(t, map[string]string{"settings.ini": "[agents]\ncapture = no\n"})
	orte := ImportOrte{Ordner: o, AgentenDatei: filepath.Join(agOrdner, "settings.ini")}
	a := testArchiv(t, map[string]string{"settings.ini": "[capture]\ndelay = 9\n\n[agents]\ncapture = yes\n"})
	v, err := a.VorschauFuer(orte, true)
	if err != nil || v.AgentenDatei != orte.AgentenDatei {
		t.Fatalf("Vorschau: %+v %v", v, err)
	}
	if _, err := SchreibeImport(v, orte); err != nil {
		t.Fatal(err)
	}
	if lies(t, orte.AgentenDatei+SicherungEndung) != "[agents]\ncapture = no\n" {
		t.Error("Datei des MCP-Servers nicht gesichert")
	}
	// Scheitert sie (ein Ordner statt Datei), steht settings.ini im Ordner wieder wie vorher.
	o2 := archivOrdner(t, map[string]string{"settings.ini": testSettings})
	ag2 := filepath.Join(t.TempDir(), "kaputt")
	if err := os.MkdirAll(ag2, 0o700); err != nil {
		t.Fatal(err)
	}
	orte2 := ImportOrte{Ordner: o2, AgentenDatei: ag2}
	v, err = a.VorschauFuer(orte2, true)
	if err == nil {
		_, err = SchreibeImport(v, orte2)
	}
	if err == nil {
		t.Fatal("kein Fehler")
	}
	if lies(t, filepath.Join(o2, "settings.ini")) != testSettings {
		t.Error("settings.ini nicht zurückgerollt")
	}
}

// K-7 (F-1361): Scheitert auch das Zurückrollen, sagt der Fehler es (ErrWiederherstellen).
func TestArchivRueckbauGescheitert(t *testing.T) {
	i18n.Setze(nil)
	ziel := archivOrdner(t, map[string]string{"settings.ini": testSettings})
	o := archivOrdner(t, nil)
	if err := os.Symlink(filepath.Join(ziel, "settings.ini"), filepath.Join(o, "settings.ini")); err != nil {
		t.Fatal(err)
	}
	orte := ImportOrte{Ordner: o, AgentenDatei: filepath.Join(o, "settings.ini")}
	v, err := testArchiv(t, map[string]string{"settings.ini": "[capture]\ndelay = 5\n", "colors.ini": testColors}).VorschauFuer(orte, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(o, "colors.ini"), 0o700); err != nil {
		t.Fatal(err)
	}
	alt := nachDateiGeschrieben
	nachDateiGeschrieben = func(name string) {
		if name == "settings.ini" {
			_ = os.Chmod(ziel, 0o500) // der Ordner des Ziels wird schreibgeschützt: zurückschreiben scheitert
		}
	}
	t.Cleanup(func() { nachDateiGeschrieben = alt; _ = os.Chmod(ziel, 0o700) })
	_, err = SchreibeImport(v, orte)
	if !errors.Is(err, ErrWiederherstellen) {
		t.Errorf("Fehler: %v", err)
	}
}

// K-7 (F-1361): Hält ein anderes Fenster die Sperre von colors.ini, schreibt der Import nichts.
func TestArchivSperre(t *testing.T) {
	i18n.Setze(nil)
	o := archivOrdner(t, map[string]string{"settings.ini": testSettings})
	sp, err := stileSperreNehmen(filepath.Join(o, "colors.ini.lock"))
	if err != nil || sp == nil {
		t.Skipf("keine Sperre: %v", err)
	}
	defer sp.Close()
	orte := ImportOrte{Ordner: o, AgentenDatei: filepath.Join(o, "settings.ini")}
	v, err := testArchiv(t, map[string]string{"settings.ini": "[capture]\ndelay = 5\n", "colors.ini": testColors}).VorschauFuer(orte, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SchreibeImport(v, orte); !errors.Is(err, ErrStileGesperrt) {
		t.Errorf("Fehler: %v", err)
	}
	if lies(t, filepath.Join(o, "settings.ini")) != testSettings {
		t.Error("settings.ini trotz Sperre geändert")
	}
}

// K-5 (F-1359): Ändert ein zweites Fenster die Freigaben zwischen Vorschau und Schreiben, ist die neue Vorschau eine andere.
func TestArchivVorschauVeraltet(t *testing.T) {
	i18n.Setze(nil)
	o := archivOrdner(t, map[string]string{"settings.ini": "[agents]\ncapture = yes\n"})
	orte := ImportOrte{Ordner: o, AgentenDatei: filepath.Join(o, "settings.ini")}
	a := testArchiv(t, map[string]string{"settings.ini": "[agents]\ncapture = yes\n"})
	v1, _ := a.VorschauFuer(orte, false)
	if err := os.WriteFile(filepath.Join(o, "settings.ini"), []byte("[agents]\ncapture = no\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	v2, _ := a.VorschauFuer(orte, false)
	if v1.Gleich(v2) || len(v2.Agenten) != 1 {
		t.Errorf("veraltete Vorschau nicht erkannt: %+v / %+v", v1, v2)
	}
	v3, _ := a.VorschauFuer(orte, false)
	if !v2.Gleich(v3) {
		t.Error("gleiche Vorschau ungleich")
	}
}

// ADR-0064 Konsequenzen (K-10, F-1364): Jeder Schlüssel von Werte ist entweder eine Freigabe in [agents] (eigene
// Bestätigung beim Import) oder ausdrücklich unbedenklich. Ein neuer Schlüssel braucht hier seine Entscheidung.
func TestArchivSicherheitsSchluessel(t *testing.T) {
	unbedenklich := map[string]bool{"general.language": true, "capture.screen": true, "capture.open-editor": true,
		"capture.seam": true, "capture.delay": true, "capture.cursor": true,
		"capture.sound": true, // Auslösegeräusch: nur Ton, keine Freigabe (ADR-0066)
		// Wer rollt: Die Fernsteuerung gibt erst der Dialog des Desktops frei, nicht die Einstellung (ADR-0073 Punkt 3).
		"capture.scroll-input": true,
		// Aufnahmeschicht: wählt nur den Weg zum Bild, keine Freigabe; ein fehlender Weg ist ein Fehler (ADR-0078 Punkt 3).
		"capture.backend": true,
		// Kopie des Portals: delete löscht nur die Datei, die das Portal eben für Schnapp angelegt hat, nie anderes
		// (ADR-0079 Nachtrag 1 Punkt 4); keine Freigabe nach außen.
		"capture.portal-copy": true,
		// Vorgaben für Autor und Copyright neuer Aufnahmen: sichtbar in „Properties…“, in einen Export nur mit
		// „Include metadata“ (ADR-0077 Punkt 3), keine Freigabe.
		"general.author": true, "general.copyright": true}
	for _, w := range Werte(Voreinstellungen()) {
		k := w.Abschnitt + "." + w.Schluessel
		if w.Abschnitt == "agents" || w.Abschnitt == "library" || w.Abschnitt == "toolbar" {
			continue // [agents]: eigene Bestätigung; [library]: Ablage und Aufräumen, keine Freigabe; [toolbar]: Ansicht
		}
		if !unbedenklich[k] {
			t.Errorf("%s: neuer Schlüssel — Freigabe (dann in [agents] oder eigene Bestätigung) oder unbedenklich?", k)
		}
	}
}

// Verify 03.12. V-2 (F-1368): Ist die Datei des MCP-Servers dieselbe Datei über einen anderen Pfad (Verweis im Ordner),
// wird sie nur einmal gesichert; die Sicherung trägt das Original.
func TestArchivGleicheDateiUeberVerweis(t *testing.T) {
	i18n.Setze(nil)
	o := archivOrdner(t, map[string]string{"settings.ini": "[agents]\ncapture = no\n"})
	verweis := filepath.Join(t.TempDir(), "andersrum")
	if err := os.Symlink(o, verweis); err != nil {
		t.Fatal(err)
	}
	orte := ImportOrte{Ordner: o, AgentenDatei: filepath.Join(verweis, "settings.ini")}
	v, err := testArchiv(t, map[string]string{"settings.ini": "[agents]\ncapture = yes\n"}).VorschauFuer(orte, true)
	if err != nil {
		t.Fatal(err)
	}
	if v.AgentenDatei != "" {
		t.Errorf("dieselbe Datei als eigene Datei des MCP-Servers erkannt: %q", v.AgentenDatei)
	}
	n, err := SchreibeImport(v, orte)
	if err != nil || n != 1 {
		t.Fatalf("gesichert %d: %v", n, err)
	}
	if lies(t, filepath.Join(o, "settings.ini"+SicherungEndung)) != "[agents]\ncapture = no\n" {
		t.Error("Sicherung trägt nicht das Original")
	}
}
