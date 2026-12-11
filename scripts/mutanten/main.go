// SPDX-License-Identifier: GPL-3.0-or-later

// Mutationsprobe für Schnapp (F-371): Mutanten stehen als Daten in *.json, das Programm wendet je Mutant eine
// Ersetzung in einer KOPIE des Wurzelmoduls an und lässt das Paket testen. Der Arbeitsbaum bleibt unberührt.
// Aufruf und Format: README.md in diesem Ordner.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"
)

// Mutant ist ein Eintrag einer Gruppendatei.
type Mutant struct {
	Name        string `json:"name"`
	Datei       string `json:"datei"` // relativ zur Wurzel des Moduls
	Paket       string `json:"paket"` // wie für go test, z. B. ./internal/ui
	Alt         string `json:"alt"`
	Neu         string `json:"neu"`
	Aequivalent bool   `json:"aequivalent"`
	Grund       string `json:"grund"`
	Timeout     string `json:"timeout"` // optional: -timeout für go test (z. B. "45s"); für Mutanten, die hängen statt rot zu werden (F-455)
	// Tags: zusätzliche Build-Tags, kommagetrennt (z. B. "probe" für cmd/schnapp-fernbedienung); zu novulkan,nox11 dazu.
	Tags string `json:"tags"`
	// Modul: Unterordner mit eigenem go.mod (etwa "ocr" für schnapp-ocr), in dem go test läuft; datei bleibt relativ
	// zur Wurzel, paket relativ zum Modul. Leer: die Wurzel.
	Modul  string `json:"modul"`
	Gruppe string `json:"-"`
}

// Ausgang eines Mutanten.
const (
	Rot        = "ROT"
	Ueberlebt  = "ÜBERLEBT"
	Fehler     = "FEHLER"
	Aequivalen = "ÄQUIVALENT"
	// Haengt: Das Paket endete am Test-Timeout, mindestens ein Test lief (F-478). Zählt wie ROT: Der Mutant ist bemerkt.
	Haengt = "HÄNGT"
)

// zaehle zählt die nicht überlappenden Vorkommen von alt in text; leeres Muster zählt 0.
func zaehle(text, alt string) int {
	if alt == "" {
		return 0
	}
	return strings.Count(text, alt)
}

// wende ersetzt das genau einmal vorkommende Muster; sonst Fehler „Muster N-mal gefunden“.
func wende(text string, m Mutant) (string, error) {
	if n := zaehle(text, m.Alt); n != 1 {
		return "", fmt.Errorf("Muster %d-mal gefunden", n)
	}
	return strings.Replace(text, m.Alt, m.Neu, 1), nil
}

// ausgelassen nennt die Ordner der obersten Ebene, die nicht in die Kopie kommen (flathub: gitignoriertes Repo des
// Flathub-Manifests samt Bau-Cache von flatpak-builder, Karte #514; ssh: Projektschlüssel, die nicht in liegen
// gebliebene Laufordner gehören).
var ausgelassen = map[string]bool{"tmp": true, ".git": true, ".claude": true, "flathub": true, "ssh": true}

// kopiereBaum kopiert quelle nach ziel (neu anzulegen). Auf oberster Ebene fallen die Ordner aus ausgelassen weg.
func kopiereBaum(quelle, ziel string) error {
	if err := os.MkdirAll(ziel, 0o755); err != nil {
		return err
	}
	return filepath.WalkDir(quelle, func(pfad string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(quelle, pfad)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if ausgelassen[strings.Split(rel, string(filepath.Separator))[0]] {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		z := filepath.Join(ziel, rel)
		switch {
		case d.IsDir():
			return os.MkdirAll(z, 0o755)
		case d.Type()&fs.ModeSymlink != 0:
			l, err := os.Readlink(pfad)
			if err != nil {
				return err
			}
			return os.Symlink(l, z)
		case d.Type().IsRegular():
			return kopiereDatei(pfad, z)
		}
		return nil
	})
}

func kopiereDatei(quelle, ziel string) error {
	in, err := os.Open(quelle)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(ziel, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// ladeGruppen liest alle *.json aus dir; Gruppenname = Dateiname ohne Endung.
func ladeGruppen(dir string) ([]Mutant, error) {
	namen, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(namen)
	var alle []Mutant
	for _, n := range namen {
		b, err := os.ReadFile(n)
		if err != nil {
			return nil, err
		}
		var ms []Mutant
		// Unbekannte Schlüssel (Tippfehler wie "timout") fielen sonst still weg (F-478).
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&ms); err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(n), err)
		}
		g := strings.TrimSuffix(filepath.Base(n), ".json")
		for i := range ms {
			ms[i].Gruppe = g
			if ms[i].Name == "" || ms[i].Datei == "" || ms[i].Paket == "" || ms[i].Alt == "" {
				return nil, fmt.Errorf("%s: Eintrag %d unvollständig (name, datei, paket, alt)", g, i+1)
			}
			// Ein ungültiger timeout bräche erst mitten im Lauf, als „kein FAIL-Name“ (F-478): schon beim Laden ablehnen.
			if ms[i].Timeout != "" {
				if d, err := time.ParseDuration(ms[i].Timeout); err != nil || d <= 0 {
					return nil, fmt.Errorf("%s: Eintrag %d: timeout %q ist keine positive Dauer (z. B. \"60s\")", g, i+1, ms[i].Timeout)
				}
			}
			if !tagsOK.MatchString(ms[i].Tags) {
				return nil, fmt.Errorf("%s: Eintrag %d: tags %q ungültig (kommagetrennte Namen aus Buchstaben, Ziffern, _)", g, i+1, ms[i].Tags)
			}
			// Die Datei muss in der Kopie liegen: ../ oder ein absoluter Pfad träfe den Arbeitsbaum (Sitzungs-QA, Q-4).
			if !filepath.IsLocal(filepath.FromSlash(ms[i].Datei)) {
				return nil, fmt.Errorf("%s: Eintrag %d: datei %q liegt nicht im Baum", g, i+1, ms[i].Datei)
			}
			if ms[i].Modul != "" && !filepath.IsLocal(filepath.FromSlash(ms[i].Modul)) {
				return nil, fmt.Errorf("%s: Eintrag %d: modul %q liegt nicht im Baum", g, i+1, ms[i].Modul)
			}
		}
		alle = append(alle, ms...)
	}
	return alle, nil
}

// tagsOK erlaubt leer oder kommagetrennte Tag-Namen.
var tagsOK = regexp.MustCompile(`^([A-Za-z0-9_]+(,[A-Za-z0-9_]+)*)?$`)

// goFlags liefert den Wert für GOFLAGS: die festen Tags plus die des Mutanten.
func goFlags(tags string) string {
	// -trimpath: Jeder Lauf kopiert den Baum an einen neuen Ort; ohne trimpath stünde der Pfad in jedem Cache-Schlüssel,
	// und jeder Lauf baute alles (auch Gio mit cgo) neu in den Cache (F-833).
	if tags == "" {
		return "-trimpath -tags=novulkan,nox11"
	}
	return "-trimpath -tags=novulkan,nox11," + tags
}

// cacheGrenze ist die Größe des eigenen Build-Caches der Mutationsläufe, ab der er geleert wird (F-833): vor dem Lauf
// und während des Laufs alle cachePruefTakt Mutanten (Kritik 26.11. K-1).
const (
	cacheGrenze    = 8 << 30
	cachePruefTakt = 25
)

// cacheOrdner ist der eigene Build-Cache der Mutationsläufe unter <wurzel>/tmp/mutanten (F-833): sichtbar im Projekt,
// begrenzt, getrennt vom Cache der übrigen Arbeit.
func cacheOrdner(wurzel string) string { return filepath.Join(wurzel, "tmp", "mutanten", "gocache") }

// ordnerGroesse zählt die Bytes der regulären Dateien unter dir (fehlt er: 0).
func ordnerGroesse(dir string) int64 {
	var n int64
	_ = filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if i, err := d.Info(); err == nil {
				n += i.Size()
			}
		}
		return nil
	})
	return n
}

// cacheSperre hält den gemeinsamen Cache gegen ein Leeren durch einen parallelen Lauf (Kritik 26.11. K-2): Jeder Lauf
// hält sie geteilt, während er baut; geleert wird nur mit exklusivem Griff, und nur wenn niemand sonst baut.
type cacheSperre struct{ f *os.File }

// neueCacheSperre öffnet die Sperrdatei neben dem Cache (<cache>.lock); ohne sie (Fehler) läuft alles ohne Sperre.
func neueCacheSperre(cache string) *cacheSperre {
	if err := os.MkdirAll(filepath.Dir(cache), 0o755); err != nil {
		return &cacheSperre{}
	}
	f, err := os.OpenFile(cache+".lock", os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return &cacheSperre{}
	}
	return &cacheSperre{f: f}
}

func (c *cacheSperre) flock(art int) error {
	if c.f == nil {
		return nil
	}
	return syscall.Flock(int(c.f.Fd()), art)
}

// geteilt hält die Sperre geteilt (blockierend), frei gibt sie frei.
func (c *cacheSperre) geteilt() { _ = c.flock(syscall.LOCK_SH) }
func (c *cacheSperre) frei()    { _ = c.flock(syscall.LOCK_UN) }

// schliessen gibt die Sperre frei und schließt die Datei.
func (c *cacheSperre) schliessen() {
	if c.f != nil {
		c.frei()
		_ = c.f.Close()
	}
}

// cacheBegrenzen leert den Cache cache mit go clean -cache, wenn er größer als grenze ist und kein anderer Lauf ihn
// gerade nutzt (exklusiver Griff ohne Warten); liefert die Größe davor. Die eigene geteilte Sperre muss frei sein.
func cacheBegrenzen(cache string, grenze int64, sperre *cacheSperre, aus io.Writer) int64 {
	n := ordnerGroesse(cache)
	if n <= grenze {
		return n
	}
	if err := sperre.flock(syscall.LOCK_EX | syscall.LOCK_NB); err != nil {
		fmt.Fprintf(aus, "Build-Cache %s hat %.1f GiB, über der Grenze; ein anderer Lauf nutzt ihn, nicht geleert\n", cache,
			float64(n)/(1<<30))
		return n
	}
	defer sperre.frei()
	fmt.Fprintf(aus, "Build-Cache %s hat %.1f GiB, über der Grenze: go clean -cache\n", cache, float64(n)/(1<<30))
	cmd := exec.Command("go", "clean", "-cache")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOCACHE="+cache)
	if out, err := cmd.CombinedOutput(); err != nil {
		fmt.Fprintf(aus, "go clean -cache: %v %s\n", err, kurz(string(out)))
	}
	return n
}

// waehle filtert nach Gruppe und Name (leer = alle).
func waehle(alle []Mutant, gruppe, nur string) []Mutant {
	var r []Mutant
	for _, m := range alle {
		if (gruppe == "" || m.Gruppe == gruppe) && (nur == "" || m.Name == nur) {
			r = append(r, m)
		}
	}
	return r
}

// testeMutant wendet m auf die Kopie baum an, testet das Paket (mit -run muster, wenn nicht leer; ADR-0076) und stellt
// die Datei wieder her.
func testeMutant(baum, lauf, cache string, m Mutant, muster string) (status string, rote []string, detail string) {
	datei := filepath.Join(baum, filepath.FromSlash(m.Datei))
	orig, err := os.ReadFile(datei)
	if err != nil {
		return Fehler, nil, err.Error()
	}
	neu, err := wende(string(orig), m)
	if err != nil {
		return Fehler, nil, err.Error()
	}
	if err := os.WriteFile(datei, []byte(neu), 0o644); err != nil {
		return Fehler, nil, err.Error()
	}
	defer os.WriteFile(datei, orig, 0o644)

	text, runErr := goTest(baum, lauf, cache, m, muster)
	for _, z := range strings.Split(text, "\n") {
		if strings.HasPrefix(z, "--- FAIL") {
			if f := strings.Fields(z); len(f) >= 3 {
				rote = append(rote, f[2])
			}
		}
	}
	if runErr == nil {
		return Ueberlebt, nil, ""
	}
	if strings.Contains(text, "[build failed]") || strings.Contains(text, "[setup failed]") {
		return Fehler, nil, "Bau: " + kurz(text)
	}
	if len(rote) == 0 {
		// Ein Test, der am Test-Timeout hängt, ist kein FAIL-Name, aber ein bemerkter Mutant (F-478).
		if laufend := haengendeTests(text); len(laufend) > 0 {
			return Haengt, laufend, ""
		}
		return Fehler, nil, "kein FAIL-Name: " + kurz(text)
	}
	return Rot, rote, ""
}

// StatusBauOK ist der Ausgang des Trockenlaufs mit -bau, wenn das Muster passt und das Paket samt Tests baut (F-1712).
const StatusBauOK = "BAU OK"

// baueMutant wendet m auf die Kopie baum an und baut das Paket samt Tests (go test -c, ohne Lauf) mit denselben Flags
// und derselben Umgebung wie der echte Lauf; danach stellt es die Datei wieder her (F-1712). Ein Muster, das nicht mehr
// baut (H490-1: „declared and not used“), fiel sonst erst im echten Lauf der CI als FEHLER „Bau“ auf.
func baueMutant(baum, lauf, cache string, m Mutant) (status, detail string) {
	datei := filepath.Join(baum, filepath.FromSlash(m.Datei))
	orig, err := os.ReadFile(datei)
	if err != nil {
		return Fehler, err.Error()
	}
	neu, err := wende(string(orig), m)
	if err != nil {
		return Fehler, err.Error()
	}
	if err := os.WriteFile(datei, []byte(neu), 0o644); err != nil {
		return Fehler, err.Error()
	}
	defer os.WriteFile(datei, orig, 0o644)
	if out, err := baue(baum, lauf, cache, m); err != nil {
		return Fehler, "Bau: " + kurzAnfang(out)
	}
	return StatusBauOK, ""
}

// baue baut das Paket des Mutanten m samt Tests in der Kopie baum, ohne Testlauf (go test -c, Ausgabe verworfen).
func baue(baum, lauf, cache string, m Mutant) (string, error) {
	cmd := exec.Command("go", "test", "-c", "-vet=off", "-o", os.DevNull, m.Paket)
	cmd.Dir = filepath.Join(baum, filepath.FromSlash(m.Modul))
	cmd.Env = testUmgebung(m, filepath.Join(lauf, "g"), cache)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// kurzAnfang ist kurz, aber vom Anfang: Der erste Compilerfehler ist der eigentliche (Kritik 11.12. K-5).
func kurzAnfang(s string) string {
	if len(s) > 500 {
		s = s[:500]
	}
	return strings.ReplaceAll(strings.TrimSpace(s), "\n", " | ")
}

// haengendeTests liefert die Tests, die beim Abbruch durch das Test-Timeout liefen („running tests:“ in der Panik-Ausgabe
// von go test). Leer, wenn der Lauf nicht am Timeout endete oder kein Test gestartet war (Hänger in init oder TestMain
// sagt nichts über die Tests: FEHLER). F-478.
func haengendeTests(text string) []string {
	_, rest, ok := strings.Cut(text, "panic: test timed out after ")
	if !ok {
		return nil
	}
	_, rest, ok = strings.Cut(rest, "running tests:\n")
	if !ok {
		return nil
	}
	var namen []string
	for _, z := range strings.Split(rest, "\n") {
		if !strings.HasPrefix(z, "\t") {
			break
		}
		if f := strings.Fields(z); len(f) > 0 {
			namen = append(namen, f[0])
		}
	}
	return namen
}

// goTest testet das Paket des Mutanten m in der Kopie baum (im Unterordner m.Modul, wenn gesetzt) mit dem Build-Cache
// cache (F-833). -failfast: ein roter Test genügt; -vet=off: die Tests urteilen, nicht vet (ADR-0076 Punkt 1). Ein
// nicht leeres muster geht als -run mit (Stufe 1 und ihr Grundlauf, ADR-0076 Punkte 2 und 3).
func goTest(baum, lauf, cache string, m Mutant, muster string) (string, error) {
	args := []string{"test", "-count=1", "-failfast", "-vet=off"}
	if m.Timeout != "" {
		args = append(args, "-timeout", m.Timeout)
	}
	if muster != "" {
		args = append(args, "-run", muster)
	}
	cmd := exec.Command("go", append(args, m.Paket)...)
	cmd.Dir = filepath.Join(baum, filepath.FromSlash(m.Modul))
	g := filepath.Join(lauf, "g")
	cmd.Env = testUmgebung(m, g, cache)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// testUmgebung ist die Umgebung eines Testaufrufs: Toolchain, Flags, eigene Temp-Ordner g und der Build-Cache cache.
func testUmgebung(m Mutant, g, cache string) []string {
	return append(os.Environ(), "GOTOOLCHAIN=local", "GOFLAGS="+goFlags(m.Tags), "TMPDIR="+g, "GOTMPDIR="+g,
		"GOCACHE="+cache)
}

func kurz(s string) string {
	if len(s) > 500 {
		s = s[len(s)-500:]
	}
	return strings.ReplaceAll(strings.TrimSpace(s), "\n", " | ")
}

// ausgangSchluessel kennzeichnet den Test-Aufruf eines Mutanten: Modul, Paket, timeout und Tags (F-489, F-614).
func ausgangSchluessel(m Mutant) string {
	return m.Modul + "\x00" + m.Paket + "\x00" + m.Timeout + "\x00" + m.Tags
}

// jetzt ist die Uhr für den Laufordner; Tests setzen sie fest (F-495).
var jetzt = time.Now

// neuerLaufordner legt <wurzel>/tmp/mutanten/lauf-<Zeit>-<Zufall> neu an; eindeutig auch bei gleicher Sekunde (F-495).
func neuerLaufordner(wurzel string, t time.Time) (string, error) {
	eltern := filepath.Join(wurzel, "tmp", "mutanten")
	if err := os.MkdirAll(eltern, 0o755); err != nil {
		return "", err
	}
	return os.MkdirTemp(eltern, "lauf-"+t.Format("20060102-150405")+"-")
}

func main() {
	os.Exit(lauf(os.Args[1:], os.Stdout))
}

func lauf(args []string, aus io.Writer) int {
	fs := flag.NewFlagSet("mutanten", flag.ContinueOnError)
	fs.SetOutput(aus)
	wurzel := fs.String("wurzel", "../..", "Wurzel des Moduls, das gemutet wird")
	dir := fs.String("mutanten", ".", "Ordner mit den *.json-Gruppendateien")
	gruppe := fs.String("gruppe", "", "nur diese Gruppe (Dateiname ohne .json)")
	nur := fs.String("nur", "", "nur den Mutanten mit diesem Namen")
	trocken := fs.Bool("trocken", false, "nur die Muster zählen, nichts kopieren oder testen")
	bau := fs.Bool("bau", false, "mit -trocken: jeden Mutanten in einer Kopie bauen (Paket samt Tests, ohne Testlauf; F-1712)")
	raeumen := fs.Bool("raeumen", false, "Laufordner unter tmp/mutanten entfernen, die älter als -raeumalter sind (mit -trocken nur auflisten)")
	alter := fs.Duration("raeumalter", raeumAlter, "Mindestalter für -raeumen (ein laufender Lauf ist jünger; nicht unter 10 min)")
	behalten := fs.Bool("behalten", false, "den eigenen Laufordner auch ohne Beanstandung behalten")
	voll := fs.Bool("voll", false, "jeden Mutanten über das ganze Paket testen, ohne Stufe 1 mit gemerkten Tests (ADR-0076)")
	seit := fs.String("seit", "", "nur Mutanten, deren datei sich seit dieser Revision geändert hat (git diff, mit Arbeitsbaum)")
	teilArg := fs.String("teil", "", "nur Teil K von N der Gruppen (K/N, ganze Gruppen, nach Größe verteilt; für die Matrix der CI)")
	annot := fs.Bool("annotationen", false, "Beanstandungen zusätzlich als GitHub-Annotation (::error) ausgeben")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	w, err := filepath.Abs(*wurzel)
	if err != nil {
		fmt.Fprintln(aus, "Fehler:", err)
		return 2
	}
	if *bau && !*trocken { // der echte Lauf baut ohnehin; -bau allein wäre ein Missverständnis
		fmt.Fprintln(aus, "Fehler: -bau nur zusammen mit -trocken")
		return 2
	}
	if *raeumen {
		return raeumeAlte(w, *trocken, jetzt(), max(*alter, raeumMin), aus)
	}
	alle, err := ladeGruppen(*dir)
	if err != nil {
		fmt.Fprintln(aus, "Fehler:", err)
		return 2
	}
	ms := waehle(alle, *gruppe, *nur)
	k, n, err := leseTeil(*teilArg)
	if err != nil {
		fmt.Fprintln(aus, "Fehler:", err)
		return 2
	}
	if len(ms) == 0 { // ein Tippfehler in -gruppe/-nur ist auch mit -teil kein Erfolg (Sitzungskritik 10.12. K-1)
		fmt.Fprintln(aus, "Fehler: kein Mutant gewählt")
		return 2
	}
	if n > 0 {
		ms = teil(ms, k, n)
		fmt.Fprintf(aus, "Teil %d/%d: %d Mutanten\n", k, n, len(ms))
		if len(ms) == 0 { // mehr Teile als Gruppen: dieser Teil ist leer, kein Fehler
			return 0
		}
	}
	if len(ms) == 0 { // auch mit -seit: ein Tippfehler in -gruppe/-nur ist kein Erfolg (Kritik 08.12. K-3)
		fmt.Fprintln(aus, "Fehler: kein Mutant gewählt")
		return 2
	}
	if *seit != "" {
		geaendert, err := geaenderteDateien(w, *seit)
		if err != nil {
			fmt.Fprintln(aus, "Fehler:", err)
			return 2
		}
		gOrdner := gruppenOrdnerIn(w, *dir)
		if *bau && *trocken {
			ms = waehleGeaendert(ms, geaendert, gOrdner, true, alteGruppen(w, *seit, gOrdner))
		} else {
			ms = nurGeaendert(ms, geaendert, gOrdner)
		}
		fmt.Fprintf(aus, "Seit %s geänderte Dateien: %d, Mutanten darin: %d\n", *seit, len(geaendert), len(ms))
		if len(ms) == 0 { // keine geänderte Datei trägt Mutanten: nichts zu prüfen, kein Fehler
			return 0
		}
	}
	if len(ms) == 0 {
		fmt.Fprintln(aus, "Fehler: kein Mutant gewählt")
		return 2
	}

	baum, laufDir := w, ""
	cache := cacheOrdner(w)
	sperre := &cacheSperre{}
	kopie := !*trocken || *bau // -trocken -bau braucht die Kopie, der reine Trockenlauf liest den Arbeitsbaum
	if kopie {
		sperre = neueCacheSperre(cache)
		defer sperre.schliessen()
		// Eindeutiger Ordner auch bei zwei Läufen in derselben Sekunde (F-495).
		laufDir, err = neuerLaufordner(w, jetzt())
		if err != nil {
			fmt.Fprintln(aus, "Fehler:", err)
			return 2
		}
		baum = filepath.Join(laufDir, "baum")
		if err := os.MkdirAll(filepath.Join(laufDir, "g"), 0o755); err != nil {
			fmt.Fprintln(aus, "Fehler:", err)
			return 2
		}
		cacheBegrenzen(cache, cacheGrenze, sperre, aus)
		sperre.geteilt()
		fmt.Fprintf(aus, "Kopie nach %s\n", baum)
		if err := kopiereBaum(w, baum); err != nil {
			fmt.Fprintln(aus, "Fehler beim Kopieren:", err)
			return 2
		}
	}

	// Ausgangslage: Jeder Test-Aufruf (Paket und timeout) muss ohne Mutation grün sein, sonst gälte jeder Mutant als
	// getötet (Sitzungs-QA, Q-3). Mit demselben timeout wie der Mutant: ein zu knapper timeout ließe sonst jeden Mutanten
	// als HÄNGT (rot) durchgehen (F-489). Einmal je Kombination, erst wenn ein Mutant voll laufen soll (ADR-0076: im
	// Schnellweg sichert der Grundlauf je Muster ab; der volle Grundlauf kostet in internal/ui rund 50 s).
	ausgangRot := map[string]string{}
	ausgang := func(m Mutant) string {
		k := ausgangSchluessel(m)
		if grund, gesehen := ausgangRot[k]; gesehen {
			return grund
		}
		ausgangRot[k] = ""
		if text, err := goTest(baum, laufDir, cache, m, ""); err != nil {
			ausgangRot[k] = "Ausgangslage rot (ohne Mutation)"
			if m.Timeout != "" {
				ausgangRot[k] += " mit timeout " + m.Timeout
				if strings.Contains(text, "panic: test timed out") {
					ausgangRot[k] += " (TIMEOUT-ZU-KNAPP: timeout in der Gruppendatei erhöhen)"
				}
			}
			ausgangRot[k] += ": " + kurz(text)
			fmt.Fprintf(aus, "Paket %s: %s\n", m.Paket, ausgangRot[k])
		}
		return ausgangRot[k]
	}

	zaehler := map[string]int{}
	schlecht := 0
	// Schnellweg (ADR-0076): Zuordnung aus früheren Läufen, Grundläufe je Muster (nur einmal je Lauf).
	zuPfad := zuordnungPfad(w)
	zu := ladeZuordnung(zuPfad)
	grundMuster := map[string]bool{}
	grundBau := map[string]string{} // Ausgangslage des Bau-Trockenlaufs je ausgangSchluessel ("" = baut)
	for i, m := range ms {
		if kopie && i > 0 && i%cachePruefTakt == 0 { // auch während eines langen Laufs begrenzen (K-1)
			sperre.frei()
			cacheBegrenzen(cache, cacheGrenze, sperre, aus)
			sperre.geteilt()
		}
		var status, detail, stufe string
		var rote []string
		t := time.Now()
		if *trocken {
			b, err := os.ReadFile(filepath.Join(baum, filepath.FromSlash(m.Datei)))
			if err != nil {
				status, detail = Fehler, err.Error()
			} else if _, err := wende(string(b), m); err != nil {
				status, detail = Fehler, err.Error()
			} else if *bau {
				// Ausgangslage je Test-Aufruf einmal: Baut das Paket schon ohne Mutation nicht, wäre jeder Mutant FEHLER
				// mit derselben Meldung (Kritik 11.12. K-5).
				k := ausgangSchluessel(m)
				if _, gesehen := grundBau[k]; !gesehen {
					grundBau[k] = ""
					if out, err := baue(baum, laufDir, cache, m); err != nil {
						grundBau[k] = "Ausgangslage baut nicht (ohne Mutation): " + kurzAnfang(out)
						fmt.Fprintf(aus, "Paket %s: %s\n", m.Paket, grundBau[k])
					}
				}
				if grundBau[k] != "" {
					status, detail = Fehler, grundBau[k]
				} else {
					status, detail = baueMutant(baum, laufDir, cache, m)
				}
			} else {
				status = "MUSTER OK"
			}
		} else {
			status, rote, detail, stufe = pruefeMutant(baum, laufDir, cache, m, *voll, zuPfad, zu, grundMuster,
				func() string { return ausgang(m) }, aus)
			zaehler[stufe]++
		}
		anzeige := status
		switch {
		case m.Aequivalent && status == Ueberlebt:
			anzeige = Aequivalen + " (überlebt erwartungsgemäß)"
		case m.Aequivalent && (status == Rot || status == Haengt):
			anzeige = status + " (als äquivalent markiert, Markierung prüfen)"
			if *annot {
				annotiere(aus, "warning", m, anzeige)
			}
		case status == Haengt:
			anzeige = Haengt + " (Test-Timeout, zählt als rot)"
		case status == Ueberlebt || status == Fehler:
			schlecht++
			if *annot {
				annotiere(aus, "error", m, strings.TrimSpace(status+" "+detail))
			}
		case status == "MUSTER OK" || status == StatusBauOK:
		}
		if m.Aequivalent && status == Ueberlebt {
			zaehler[Aequivalen]++
		} else {
			zaehler[status]++
		}
		fmt.Fprintf(aus, "[%s] %s: %s", m.Gruppe, m.Name, anzeige)
		if stufe != "" {
			fmt.Fprintf(aus, " (%s)", stufe)
		}
		if kopie {
			fmt.Fprintf(aus, " (%.0f s)", time.Since(t).Seconds())
		}
		if len(rote) > 0 {
			fmt.Fprintf(aus, " rot: %s", strings.Join(rote, " "))
		}
		if detail != "" {
			fmt.Fprintf(aus, " — %s", detail)
		}
		if m.Aequivalent && m.Grund != "" {
			fmt.Fprintf(aus, " [Grund: %s]", m.Grund)
		}
		fmt.Fprintln(aus)
	}
	fmt.Fprintf(aus, "Summe: %d Mutanten, %d ROT, %d HÄNGT (zählt als rot), %d ÜBERLEBT, %d FEHLER, %d ÄQUIVALENT; zu beanstanden: %d\n",
		len(ms), zaehler[Rot], zaehler[Haengt], zaehler[Ueberlebt], zaehler[Fehler], zaehler[Aequivalen], schlecht)
	if *bau {
		fmt.Fprintf(aus, "Gebaut: %d von %d Mutanten\n", zaehler[StatusBauOK], len(ms))
	}
	if !*trocken {
		fmt.Fprintf(aus, "Stufen: %d mit gemerkten Tests (Muster), %d über das ganze Paket (voll)\n", zaehler[StufeMuster], zaehler[StufeVoll])
	}
	if schlecht > 0 {
		if laufDir != "" {
			fmt.Fprintln(aus, "Laufordner bleibt zur Ansicht:", laufDir)
		}
		return 1
	}
	if laufDir != "" && !*behalten { // ohne Beanstandung braucht ihn niemand mehr
		entferneLauf(w, laufDir, aus)
	}
	return 0
}
