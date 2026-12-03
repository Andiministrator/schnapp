// SPDX-License-Identifier: GPL-3.0-or-later

package settings

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"unicode/utf8"

	"github.com/Andiministrator/schnapp/internal/errprefix"
)

// Archiv der Einstellungen (ADR-0064): alle Einstellungsdateien als Text in einer JSON-Datei, zum Umziehen und
// Weitergeben. Packen liest die Dateien, wie sie auf der Platte liegen; Lesen prüft alles vorher mit den vorhandenen
// Lesern; Einspielen schreibt je Datei atomar, mit Sicherung daneben, und übernimmt [agents] nur auf Wunsch.

const (
	// ArchivFormat steht im Feld "format" jedes Archivs.
	ArchivFormat = "schnapp-settings"
	// ArchivVersion ist die Version, die Schnapp schreibt und höchstens liest.
	ArchivVersion = 1
	// MaxArchiv ist die Grenze des ganzen Archivs (ADR-0064 Punkt 1).
	MaxArchiv = 1 << 20
	// SicherungEndung hängt an jede vor dem Einspielen gesicherte Datei (ADR-0064 Punkt 3).
	SicherungEndung = ".vor-import"
)

// ArchivDateien sind die Dateien des Archivs, zugleich ihre Namen im Konfigurationsordner, in der Reihenfolge der
// Vorschau.
var ArchivDateien = []string{"settings.ini", "tools.ini", "styles.ini", "colors.ini"}

// Fehler des Archivs. Bei jedem wird nichts geschrieben.
var (
	ErrArchivZuGross = errors.New("the settings archive is larger than 1 MiB")
	ErrArchivFormat  = errors.New("the file is not a Schnapp settings archive")
	ErrArchivVersion = errors.New("the settings archive was written by a newer Schnapp")
	ErrArchivDatei   = errors.New("a file in the settings archive is invalid")
	ErrArchivLeer    = errors.New("the settings archive contains no settings")
)

// ArchivDateiFehler nennt die Datei des Archivs, die ihr Leser nicht annimmt, und den Grund (eine fertig übersetzte
// Warnung des Lesers oder ein Fehlerwert). errors.Is(err, ErrArchivDatei) gilt.
type ArchivDateiFehler struct {
	Name  string
	Grund string // übersetzte Warnung des Lesers; leer, wenn Err gilt
	Err   error  // Fehlerwert (ErrZuGross …); nil, wenn Grund gilt
}

func (f *ArchivDateiFehler) Error() string {
	if f.Err != nil {
		return fmt.Sprintf("%s: %s: %v", ErrArchivDatei, f.Name, f.Err)
	}
	return fmt.Sprintf("%s: %s", ErrArchivDatei, f.Grund)
}

func (f *ArchivDateiFehler) Is(ziel error) bool { return ziel == ErrArchivDatei }

func (f *ArchivDateiFehler) Unwrap() error { return f.Err }

// archivJSON ist die Form auf der Platte.
type archivJSON struct {
	Format  string            `json:"format"`
	Version int               `json:"version"`
	Files   map[string]string `json:"files"`
}

// Archiv ist ein gelesenes und geprüftes Archiv.
type Archiv struct {
	// Dateien: Name aus ArchivDateien → Inhalt. Fehlt ein Name, trägt das Archiv die Datei nicht.
	Dateien map[string]string
	// Unbekannt: Namen in "files", die diese Version nicht kennt (übergangen, die Vorschau sagt es), sortiert.
	Unbekannt []string
}

// PackeArchiv liest die Einstellungsdateien aus dem Konfigurationsordner und liefert das Archiv als JSON. Fehlende
// Dateien fehlen im Archiv; eine unlesbare bricht ab.
func PackeArchiv() ([]byte, error) {
	o, err := konfigOrdner()
	if err != nil {
		return nil, errprefix.Wrap("settings", err)
	}
	daten, err := PackeArchivIn(o)
	return daten, err
}

// PackeArchivIn ist PackeArchiv für den Ordner ordner.
func PackeArchivIn(ordner string) ([]byte, error) {
	daten, err := packeArchiv(ordner)
	return daten, errprefix.Wrap("settings", err)
}

func packeArchiv(ordner string) ([]byte, error) {
	a := archivJSON{Format: ArchivFormat, Version: ArchivVersion, Files: map[string]string{}}
	for _, name := range ArchivDateien {
		daten, da, err := leseArchivQuelle(filepath.Join(ordner, name))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if da {
			a.Files[name] = string(daten)
		}
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(a); err != nil {
		return nil, err
	}
	if b.Len() > MaxArchiv {
		return nil, ErrArchivZuGross
	}
	return b.Bytes(), nil
}

// leseArchivQuelle liest eine Einstellungsdatei mit den Grenzen der Leser (64 KiB, nur reguläre Datei, UTF-8).
func leseArchivQuelle(pfad string) ([]byte, bool, error) {
	daten, da, err := leseStileRoh(pfad)
	if err != nil {
		return nil, false, err
	}
	if da && !utf8.Valid(daten) {
		return nil, false, ErrKeinUTF8
	}
	return daten, da, nil
}

// LiesArchiv prüft daten vollständig, bevor irgendetwas geschrieben wird (ADR-0064 Punkt 3): Größe, Form, Version, je
// Datei Größe und UTF-8, und jede Datei muss ihr Leser ohne Warnung annehmen. Sonst kommt ein Fehler, der die Datei
// und den Grund nennt.
func LiesArchiv(daten []byte) (Archiv, error) {
	a, err := liesArchiv(daten)
	return a, errprefix.Wrap("settings", err)
}

func liesArchiv(daten []byte) (Archiv, error) {
	if len(daten) > MaxArchiv {
		return Archiv{}, ErrArchivZuGross
	}
	var roh archivJSON
	dec := json.NewDecoder(bytes.NewReader(daten))
	if err := dec.Decode(&roh); err != nil {
		return Archiv{}, ErrArchivFormat
	}
	if dec.More() || roh.Format != ArchivFormat || roh.Version < 1 {
		return Archiv{}, ErrArchivFormat
	}
	if roh.Version > ArchivVersion {
		return Archiv{}, ErrArchivVersion
	}
	a := Archiv{Dateien: map[string]string{}}
	for name, inhalt := range roh.Files {
		if !slices.Contains(ArchivDateien, name) {
			a.Unbekannt = append(a.Unbekannt, name)
			continue
		}
		if err := pruefeArchivDatei(name, inhalt); err != nil {
			return Archiv{}, err
		}
		a.Dateien[name] = inhalt
	}
	sort.Strings(a.Unbekannt)
	if len(a.Dateien) == 0 {
		return Archiv{}, ErrArchivLeer
	}
	return a, nil
}

// pruefeArchivDatei prüft eine Datei des Archivs mit ihrem Leser.
func pruefeArchivDatei(name, inhalt string) error {
	if len(inhalt) > maxDateigroesse {
		return &ArchivDateiFehler{Name: name, Err: ErrZuGross}
	}
	var warn []string
	switch name {
	case "settings.ini":
		_, warn = Parse(name, inhalt)
	case "tools.ini":
		_, warn = ParseWerkzeugStile(name, inhalt)
	case "styles.ini":
		_, warn = ParseStile(name, inhalt)
	case "colors.ini":
		_, warn = ParsePaletten(name, inhalt, "")
	}
	if len(warn) > 0 {
		return &ArchivDateiFehler{Name: name, Grund: warn[0]}
	}
	return nil
}

// Lage ist das, was das Einspielen mit einer Datei tut.
type Lage int

const (
	LageErsetzt Lage = iota // das Archiv trägt sie, ihr Inhalt ändert sich (oder sie fehlt bisher)
	LageGleich              // das Archiv trägt sie mit demselben Inhalt
	LageFehlt               // das Archiv trägt sie nicht, sie bleibt
)

// DateiVorschau ist eine Zeile der Vorschau.
type DateiVorschau struct {
	Name string
	Lage Lage
}

// AgentenAenderung ist ein Schlüssel aus [agents], dessen Wert das Archiv ändern würde.
type AgentenAenderung struct {
	Schluessel, Alt, Neu string
}

// ImportOrte sind die Ziele des Einspielens: der Konfigurationsordner und die Datei, deren [agents] der MCP-Server
// liest (AgentenPfad, ADR-0034 Nachtrag 1). Meist liegt sie im Ordner (settings.ini), sonst wird sie eigens
// geschrieben.
type ImportOrte struct {
	Ordner       string
	AgentenDatei string
}

// Orte liefert die Ziele der laufenden Sitzung.
func Orte() (ImportOrte, error) {
	o, err := konfigOrdner()
	if err != nil {
		return ImportOrte{}, errprefix.Wrap("settings", err)
	}
	ag, err := AgentenPfad()
	if err != nil {
		return ImportOrte{}, err
	}
	return ImportOrte{Ordner: o, AgentenDatei: ag}, nil
}

// Vorschau ist das, was das Einspielen ändern würde.
type Vorschau struct {
	Dateien []DateiVorschau
	// Agenten: abweichende Freigaben des Archivs gegen die eigenen, in der Reihenfolge von Werte. Leer, wenn das
	// Archiv keine settings.ini trägt oder keine abweicht.
	Agenten []AgentenAenderung
	// neu: der Inhalt, der je ersetzter Datei geschrieben würde.
	neu map[string]string
	// agentenEigens: die Freigaben des Archivs gehen zusätzlich in die eigene Datei des MCP-Servers.
	agentenEigens []Aenderung
}

// agentenWerte sind die Schlüssel aus [agents] der Einstellungen e in der Normalform des Schreibers.
func agentenWerte(e Einstellungen) []Aenderung {
	var aus []Aenderung
	for _, w := range Werte(e) {
		if w.Abschnitt == "agents" {
			aus = append(aus, w)
		}
	}
	return aus
}

// VorschauFuer rechnet aus, was das Einspielen von a an den Orten o tut. mitAgenten: die Freigaben aus [agents]
// übernehmen (nur nach eigener Bestätigung, ADR-0064 Punkt 3); ohne bleiben die eigenen in settings.ini stehen.
func (a Archiv) VorschauFuer(o ImportOrte, mitAgenten bool) (Vorschau, error) {
	v, err := a.vorschau(o, mitAgenten)
	return v, errprefix.Wrap("settings", err)
}

func (a Archiv) vorschau(o ImportOrte, mitAgenten bool) (Vorschau, error) {
	v := Vorschau{neu: map[string]string{}}
	settingsPfad := filepath.Join(o.Ordner, "settings.ini")
	if neu, ok := a.Dateien["settings.ini"]; ok {
		eigene, warn := LadeDatei(o.AgentenDatei)
		if len(warn) > 0 {
			// Unlesbare eigene Freigaben: nicht raten, was zu erhalten wäre.
			return Vorschau{}, &ArchivDateiFehler{Name: filepath.Base(o.AgentenDatei), Grund: warn[0]}
		}
		fremd, _ := Parse("settings.ini", neu) // geprüft in LiesArchiv
		eigeneW, fremdW := agentenWerte(eigene), agentenWerte(fremd)
		var behalten []Aenderung // die eigenen Werte der abweichenden Schlüssel
		for i := range eigeneW {
			if eigeneW[i].Wert != fremdW[i].Wert {
				v.Agenten = append(v.Agenten, AgentenAenderung{Schluessel: eigeneW[i].Schluessel, Alt: eigeneW[i].Wert, Neu: fremdW[i].Wert})
				behalten = append(behalten, eigeneW[i])
			}
		}
		if mitAgenten {
			if filepath.Clean(o.AgentenDatei) != filepath.Clean(settingsPfad) && len(v.Agenten) > 0 {
				v.agentenEigens = fremdW
			}
		} else {
			// Die eigenen Freigaben in den Text des Archivs setzen, bevor er geschrieben wird: kein Augenblick, in dem
			// fremde Freigaben auf der Platte stehen.
			neu = setzeZeilen(neu, behalten)
			if len(neu) > maxDateigroesse {
				return Vorschau{}, &ArchivDateiFehler{Name: "settings.ini", Err: ErrZuGross}
			}
		}
		a.Dateien = maps(a.Dateien, "settings.ini", neu)
	}
	for _, name := range ArchivDateien {
		neu, ok := a.Dateien[name]
		if !ok {
			v.Dateien = append(v.Dateien, DateiVorschau{Name: name, Lage: LageFehlt})
			continue
		}
		alt, da, err := leseArchivQuelle(filepath.Join(o.Ordner, name))
		if err != nil {
			return Vorschau{}, fmt.Errorf("%s: %w", name, err)
		}
		if da && string(alt) == neu {
			v.Dateien = append(v.Dateien, DateiVorschau{Name: name, Lage: LageGleich})
			continue
		}
		v.Dateien = append(v.Dateien, DateiVorschau{Name: name, Lage: LageErsetzt})
		v.neu[name] = neu
	}
	return v, nil
}

// maps liefert eine Kopie von m mit k = w (das Archiv des Aufrufers bleibt unverändert).
func maps(m map[string]string, k, w string) map[string]string {
	n := make(map[string]string, len(m))
	for a, b := range m {
		n[a] = b
	}
	n[k] = w
	return n
}

// Aendert meldet, ob das Einspielen etwas schreiben würde.
func (v Vorschau) Aendert() bool { return len(v.neu) > 0 || len(v.agentenEigens) > 0 }

// sperreVon ist die Sperrdatei, unter der die Datei name geändert wird (wie AendereStile und AenderePaletten); leer:
// keine.
func sperreVon(name string) string {
	switch name {
	case "styles.ini", "colors.ini":
		return name + ".lock"
	}
	return ""
}

// SchreibeImport schreibt die Vorschau v an die Orte o (ADR-0064 Punkt 3): je ersetzter Datei vorher eine Sicherung
// <datei>.vor-import daneben, dann atomar; scheitert eine Datei, stellt es die schon geschriebenen wieder her und meldet
// den Fehler. Die Freigaben für den MCP-Server schreibt es zuletzt. Der Name beginnt mit „Schreibe“, damit
// TestMCPErreichtDenSchreiberNicht ihn wie die übrigen Schreiber bewacht (ADR-0064 Punkt 4).
func SchreibeImport(v Vorschau, o ImportOrte) error {
	return errprefix.Wrap("settings", v.spiele(o))
}

type geschrieben struct {
	ziel  string
	alt   []byte
	da    bool
	modus os.FileMode
}

func (v Vorschau) spiele(o ImportOrte) (err error) {
	if err := os.MkdirAll(o.Ordner, 0o700); err != nil {
		return err
	}
	var fertig []geschrieben
	defer func() {
		if err == nil {
			return
		}
		for i := len(fertig) - 1; i >= 0; i-- {
			g := fertig[i]
			if g.da {
				_ = schreibeAtomar(filepath.Dir(g.ziel), g.ziel, g.alt, g.modus)
			} else {
				_ = os.Remove(g.ziel)
			}
		}
	}()
	for _, name := range ArchivDateien {
		neu, ok := v.neu[name]
		if !ok {
			continue
		}
		g, err := spieleDatei(o.Ordner, name, neu)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		fertig = append(fertig, g)
	}
	if len(v.agentenEigens) > 0 {
		if err := schreibeDatei(o.AgentenDatei, v.agentenEigens); err != nil {
			return fmt.Errorf("%s: %w", filepath.Base(o.AgentenDatei), err)
		}
	}
	return nil
}

// spieleDatei sichert und ersetzt eine Datei unter ihrer Sperre. Ein Verweis bleibt, sein Ziel wird geschrieben (wie
// beim Schreiber der Einstellungen).
func spieleDatei(ordner, name, neu string) (geschrieben, error) {
	ziel := filepath.Join(ordner, name)
	if s := sperreVon(name); s != "" {
		sp, err := stileSperreNehmen(filepath.Join(ordner, s))
		if err != nil {
			return geschrieben{}, err
		}
		if sp != nil {
			defer sp.Close()
		}
	}
	if info, err := os.Lstat(ziel); err == nil && info.Mode()&os.ModeSymlink != 0 {
		z, err := filepath.EvalSymlinks(ziel)
		if err != nil {
			if os.IsNotExist(err) {
				return geschrieben{}, ErrVerweisLeer
			}
			return geschrieben{}, err
		}
		ziel = z
	} else if err != nil && !os.IsNotExist(err) {
		return geschrieben{}, err
	}
	alt, modus, da, err := leseZumSchreibenRoh(ziel)
	if err != nil {
		return geschrieben{}, err
	}
	if !da {
		modus = 0o600
	} else if err := schreibeAtomar(filepath.Dir(ziel), ziel+SicherungEndung, alt, 0o600); err != nil {
		return geschrieben{}, err
	}
	if err := schreibeAtomar(filepath.Dir(ziel), ziel, []byte(neu), modus); err != nil {
		return geschrieben{}, err
	}
	return geschrieben{ziel: ziel, alt: alt, da: da, modus: modus}, nil
}

// leseZumSchreibenRoh ist leseZumSchreiben ohne die Prüfung auf UTF-8: Gesichert wird jede Datei, wie sie ist.
func leseZumSchreibenRoh(pfad string) ([]byte, os.FileMode, bool, error) {
	inhalt, modus, da, err := leseZumSchreiben(pfad)
	if errors.Is(err, ErrKeinUTF8) {
		daten, da2, err2 := leseStileRoh(pfad)
		if err2 != nil {
			return nil, 0, false, err2
		}
		info, err3 := os.Stat(pfad)
		if err3 != nil {
			return nil, 0, false, err3
		}
		return daten, info.Mode().Perm(), da2, nil
	}
	return []byte(inhalt), modus, da, err
}
