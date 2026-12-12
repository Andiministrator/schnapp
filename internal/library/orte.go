// SPDX-License-Identifier: GPL-3.0-or-later

// Package library verwaltet die Ablage der Aufnahmen (ADR-0016): Dateien im Bilderordner, einen Index als
// Cache (JSON-Zeilen) mit Vorschaubildern, Suche und das Aufräumen alter, unbeachteter Aufnahmen über den
// freedesktop-Papierkorb. Nur Standardbibliothek, kein cgo.
package library

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Andiministrator/schnapp/internal/errprefix"
)

// Rechte nach ADR-0016: Aufnahmen zeigen oft Vertrauliches.
const (
	rechteOrdner os.FileMode = 0o700
	rechteDatei  os.FileMode = 0o600
)

// Orte sind die Verzeichnisse und Dateien der Bibliothek. Alle Pfade sind absolut.
type Orte struct {
	Ablage     string // <Bilderordner>/schnapp
	Index      string // <Datenordner>/schnapp/bibliothek.jsonl
	Vorschau   string // <Cacheordner>/schnapp/vorschau
	Papierkorb string // <Datenordner>/Trash (freedesktop-Papierkorb des Nutzers)
	// Muster der Dateinamen ([library] name, ADR-0016 Nachtrag 13); leer: VorgabeMuster.
	Muster string
	// Fremd: Die Ablage ist ein vom Nutzer eingestellter Ordner, nicht der voreingestellte. Schnapp legt dann fehlende
	// Ordner mit 0700 an, stellt aber vorhandene nicht um (Kritik 11.12. K-3).
	Fremd bool

	// Schlüssel der Vorschaubilder (ADR-0016 Nachtrag 15, F-1747): wurzel ist die aufgelöste eigene Ablage, vorgabe
	// die aufgelöste voreingestellte. Leer (von Hand gebaute Orte in Tests): Schlüssel ist der relative Pfad.
	wurzel, vorgabe string
	// agentenRel: Liegt die voreingestellte Ablage in dieser, der relative Pfad ihres Agenten-Ordners mit „/“ am Ende
	// (F-1755); sonst leer.
	agentenRel string
}

// ErrKeinHeim meldet, dass die Umgebung kein absolutes Heimverzeichnis liefert.
var ErrKeinHeim = errors.New("library: kein absolutes Heimverzeichnis (HOME)")

// ErrAblage: Der eingestellte Ordner der Ablage ([library] folder) ist nicht erlaubt; der Text sagt warum.
var ErrAblage = errors.New("library: Ordner der Ablage nicht erlaubt")

// Die Gründe hinter ErrAblage, damit die Oberfläche den wahren nennt (F-1749): Jeder ist auch ErrAblage.
var (
	ErrAblageRelativ = fmt.Errorf("%w: kein absoluter Pfad", ErrAblage)
	ErrAblageSymlink = fmt.Errorf("%w: Symlink ohne erreichbares Ziel", ErrAblage) // hängend oder Schleife
	ErrAblageHeim    = fmt.Errorf("%w: Heimverzeichnis oder darüber", ErrAblage)
	ErrAblageEigen   = fmt.Errorf("%w: in einem Ordner von Schnapp oder im Papierkorb", ErrAblage)
	ErrAblageSandbox = fmt.Errorf("%w: im Flatpak nicht freigegeben", ErrAblage)
)

// OrteMit ist OrteAus mit den Einstellungen [library] folder (ordner, leer: Voreinstellung) und name (muster) nach
// ADR-0016 Nachtrag 13. Ein anderer Ordner als der voreingestellte hat einen eigenen Index; die Vorschaubilder teilen
// sich alle Bibliotheken, geschlüsselt nach dem Ort der Datei (Nachtrag 15, F-1747): Zeigen zwei Bibliotheken dieselbe
// Datei, gibt es nur ein Vorschaubild, und Schwärzen oder Papierkorb über die eine erneuert bzw. entfernt es für beide.
// Ein unzulässiger Ordner oder ein ungültiges Muster ist ein Fehler: Dann wird nicht aufgenommen.
func OrteMit(umgebung func(string) string, ordner, muster string) (_ Orte, fehler error) {
	defer errprefix.Defer("library", &fehler)
	o, err := OrteAus(umgebung)
	if err != nil {
		return Orte{}, err
	}
	if _, err := LeseMuster(muster); err != nil {
		return Orte{}, err
	}
	o.Muster = muster
	if ordner == "" {
		return o, nil
	}
	ab, err := pruefeAblage(umgebung("HOME"), ordner, o)
	if err != nil {
		return Orte{}, err
	}
	// Im Flatpak sieht Schnapp nur freigegebene Ordner; ein anderer entstünde im flüchtigen Heim der Sandbox, die
	// Aufnahmen verschwänden mit ihr (F-1750). Ob er freigegeben ist, steht in /.flatpak-info, nicht im Dateisystem: Auch
	// Elternordner einer Freigabe sind in der Sandbox da (F-1768). Unter einer Freigabe darf er fehlen (F-1772).
	if imSandkasten(umgebung) && ab != o.Ablage && !freigegeben(ab, umgebung) {
		return Orte{}, ErrAblageSandbox
	}
	if ab == o.Ablage {
		return o, nil
	}
	h := sha256.Sum256([]byte(ab))
	kennung := hex.EncodeToString(h[:6])
	o.Ablage, o.Fremd = ab, true
	o.Index = filepath.Join(filepath.Dir(o.Index), "bibliothek-"+kennung+".jsonl")
	o.wurzel = aufgeloestOder(ab)
	if r, err := filepath.Rel(o.wurzel, o.vorgabe); err == nil && inOrdner(o.wurzel, o.vorgabe) {
		o.agentenRel = filepath.ToSlash(filepath.Join(r, AgentenOrdner)) + "/"
	}
	return o, nil
}

// aufgeloestOder ist aufgeloest(p), bei einem Symlink ohne Ziel p selbst.
func aufgeloestOder(p string) string {
	if a := aufgeloest(p); a != "" {
		return a
	}
	return p
}

// pruefeAblage macht aus ordner (absolut oder „~/…“) einen sauberen absoluten Pfad und lehnt ab, was Nachtrag 13
// Punkt 1 verbietet: Heimverzeichnis und alles darüber, Schnapps eigene Ordner und den Papierkorb.
func pruefeAblage(heim, ordner string, o Orte) (string, error) {
	falsch := func(grund error) (string, error) { return "", grund }
	heim = filepath.Clean(heim)
	switch {
	case ordner == "~" || strings.HasPrefix(ordner, "~/"):
		ordner = filepath.Join(heim, ordner[1:])
	case !filepath.IsAbs(ordner):
		return falsch(ErrAblageRelativ)
	}
	ordner = filepath.Clean(ordner)
	// Geprüft wird der geschriebene und der wirkliche Pfad: Ein Symlink auf das Heim oder den Papierkorb darf nicht
	// durchrutschen (Kritik 11.12. K-8, QA Q-3). Aufgelöst wird der längste vorhandene Teil.
	if aufgeloest(ordner) == "" {
		return falsch(ErrAblageSymlink) // hängend oder Schleife (Verify 4502bb5b V-6)
	}
	for _, p := range []string{ordner, aufgeloest(ordner)} {
		if p == heim || inOrdner(p, heim) || p == aufgeloest(heim) || inOrdner(p, aufgeloest(heim)) {
			return falsch(ErrAblageHeim)
		}
		for _, eigen := range []string{filepath.Dir(o.Index), filepath.Dir(o.Vorschau), o.Papierkorb} {
			for _, e := range []string{eigen, aufgeloest(eigen)} {
				if p == e || inOrdner(e, p) || inOrdner(p, e) {
					return falsch(ErrAblageEigen)
				}
			}
		}
	}
	return ordner, nil
}

// aufgeloest löst den längsten vorhandenen Anfang von p über Symlinks auf und hängt den Rest an (p sauber, absolut).
// Leer, wenn unterwegs ein Symlink ohne erreichbares Ziel liegt (hängend, Schleife).
func aufgeloest(p string) string {
	rest := ""
	for q := p; ; q = filepath.Dir(q) {
		if r, err := filepath.EvalSymlinks(q); err == nil {
			return filepath.Join(r, rest)
		}
		if fi, err := os.Lstat(q); err == nil && fi.Mode()&os.ModeSymlink != 0 {
			return ""
		}
		if q == filepath.Dir(q) {
			return p
		}
		rest = filepath.Join(filepath.Base(q), rest)
	}
}

// inOrdner meldet, ob pfad echt unter ordner liegt (beide sauber und absolut).
func inOrdner(ordner, pfad string) bool {
	r, err := filepath.Rel(ordner, pfad)
	return err == nil && r != "." && r != ".." && !strings.HasPrefix(r, "../")
}

// OrteAus bestimmt die Orte aus einer Umgebung (Umgebungsvariable → Wert, leer wenn nicht gesetzt). Das Programm
// übergibt os.Getenv, Tests ihre eigene Umgebung.
func OrteAus(umgebung func(string) string) (_ Orte, fehler error) {
	defer errprefix.Defer("library", &fehler)
	heim := umgebung("HOME")
	if !filepath.IsAbs(heim) {
		return Orte{}, ErrKeinHeim
	}
	heim = filepath.Clean(heim)
	ordner := func(name, vorgabe string) string {
		if w := umgebung(name); filepath.IsAbs(w) { // laut XDG gelten nur absolute Werte
			return filepath.Clean(w)
		}
		return filepath.Join(heim, vorgabe)
	}
	konfig := ordner("XDG_CONFIG_HOME", ".config")
	daten := ordner("XDG_DATA_HOME", filepath.Join(".local", "share"))
	cache := ordner("XDG_CACHE_HOME", ".cache")

	bilder := bilderordner(filepath.Join(konfig, "user-dirs.dirs"), heim)
	ablage := filepath.Join(bilder, "schnapp")
	w := aufgeloestOder(ablage)
	return Orte{
		Ablage:     ablage,
		Index:      filepath.Join(daten, "schnapp", "bibliothek.jsonl"),
		Vorschau:   filepath.Join(cache, "schnapp", "vorschau"),
		Papierkorb: filepath.Join(daten, "Trash"),
		wurzel:     w,
		vorgabe:    w,
	}, nil
}

// bilderordner liest XDG_PICTURES_DIR aus user-dirs.dirs; fehlt die Datei oder die Zeile, gilt ~/Pictures.
func bilderordner(datei, heim string) string {
	return benutzerordner(datei, heim, "PICTURES", "Pictures")
}

// benutzerordner liest XDG_<schluessel>_DIR aus user-dirs.dirs; fehlt die Datei oder die Zeile, gilt ~/<vorgabeName>.
func benutzerordner(datei, heim, schluessel, vorgabeName string) string {
	vorgabe := filepath.Join(heim, vorgabeName)
	f, err := os.Open(datei)
	if err != nil {
		return vorgabe
	}
	defer f.Close()
	gefunden := ""
	sc := bufio.NewScanner(f)
	for sc.Scan() { // die letzte gültige Zeile gewinnt, wie bei einer Shell-Datei
		z := strings.TrimSpace(sc.Text())
		wert, ok := strings.CutPrefix(z, "XDG_"+schluessel+"_DIR=")
		if !ok {
			continue
		}
		wert = strings.TrimSpace(wert)
		if len(wert) >= 2 && wert[0] == '"' && wert[len(wert)-1] == '"' {
			wert = wert[1 : len(wert)-1]
		}
		wert = strings.ReplaceAll(wert, `\"`, `"`)
		if r, ok := strings.CutPrefix(wert, "$HOME"); ok && (r == "" || r[0] == '/') {
			wert = heim + r
		}
		if filepath.IsAbs(wert) {
			gefunden = filepath.Clean(wert)
		}
	}
	if gefunden == "" || gefunden == heim { // das Heimverzeichnis selbst ist nach XDG „kein Bilderordner“
		return vorgabe
	}
	return gefunden
}

// imSandkasten meldet, ob Schnapp im Flatpak läuft: FLATPAK_ID in der Umgebung oder /.flatpak-info (der MCP-Server
// sieht seine Umgebung nur ohne FLATPAK_ID, ADR-0030 Nachtrag 4). flatpakInfo ist die Naht für Tests.
func imSandkasten(umgebung func(string) string) bool {
	if umgebung("FLATPAK_ID") != "" {
		return true
	}
	_, err := os.Stat(flatpakInfo)
	return err == nil
}

// flatpakInfo ist die Datei, die Flatpak in jeder Sandbox anlegt.
var flatpakInfo = "/.flatpak-info"
