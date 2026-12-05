// SPDX-License-Identifier: GPL-3.0-or-later

package settings

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	// Unbekannt: Namen in "files", die diese Version nicht kennt (übergangen, die Vorschau sagt es), sortiert,
	// maskiert und gekürzt, höchstens maxUnbekannt; UnbekanntMehr zählt die übrigen.
	Unbekannt     []string
	UnbekanntMehr int
}

// maxUnbekannt ist die Zahl unbekannter Namen, die ein Archiv nennt.
const maxUnbekannt = 5

// PackeArchiv liest die Einstellungsdateien aus dem Konfigurationsordner und liefert das Archiv als JSON. Fehlende
// Dateien fehlen im Archiv; eine unlesbare bricht ab.
func PackeArchiv() ([]byte, error) {
	o, err := Orte()
	if err != nil {
		// Ohne Heim kennt der MCP-Server keine eigene Datei: dann gilt settings.ini im Ordner.
		k, kerr := konfigOrdner()
		if kerr != nil {
			return nil, errprefix.Wrap("settings", kerr)
		}
		o = ImportOrte{Ordner: k}
	}
	return PackeArchivIn(o)
}

// PackeArchivIn ist PackeArchiv für die Orte o (Ordner der Dateien, Datei des MCP-Servers).
func PackeArchivIn(o ImportOrte) ([]byte, error) {
	daten, err := packeArchiv(o)
	return daten, errprefix.Wrap("settings", err)
}

func packeArchiv(o ImportOrte) ([]byte, error) {
	a := archivJSON{Format: ArchivFormat, Version: ArchivVersion, Files: map[string]string{}}
	for _, name := range ArchivDateien {
		daten, da, err := leseEigene(filepath.Join(o.Ordner, name), maxDateigroesse)
		if err == nil && da && !utf8.Valid(daten) {
			err = ErrKeinUTF8
		}
		if err != nil {
			return nil, &ArchivDateiFehler{Name: name, Err: err}
		}
		if !da {
			continue
		}
		inhalt := string(daten)
		if name == "settings.ini" {
			// Altlast aus F-1477 (doppelte [toolbar]) heilen wie beim nächsten Schreiben (ADR-0034 Nachtrag 3), sonst
			// lehnte pruefeArchivDatei die Datei ab, solange niemand geschrieben hat (Kritik orch3 K-2).
			inhalt = setzeZeilen(inhalt, nil)
		}
		if name == "settings.ini" && o.AgentenDatei != "" && !gleicherPfad(o.AgentenDatei, filepath.Join(o.Ordner, name)) {
			// Die Freigaben, die der MCP-Server wirklich liest, stehen in seiner eigenen Datei (Kritik #425 K-9).
			ag, _ := LadeDatei(o.AgentenDatei)
			hier, _ := Parse(name, inhalt)
			inhalt = setzeZeilen(inhalt, abweichende(agentenWerte(hier), agentenWerte(ag)))
		}
		// Was der Import ablehnen würde, wird gar nicht erst exportiert (Kritik #425 K-4): eine eigene Datei mit Warnung
		// nennt der Fuß, statt erst am Zielrechner zu scheitern.
		if err := pruefeArchivDatei(name, inhalt); err != nil {
			return nil, err
		}
		a.Files[name] = inhalt
	}
	if len(a.Files) == 0 {
		return nil, ErrArchivLeer // nichts zu exportieren (Kritik #425 K-3)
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

// abweichende liefert aus neu die Schlüssel, deren Wert von alt abweicht (gleiche Reihenfolge, aus agentenWerte).
func abweichende(alt, neu []Aenderung) []Aenderung {
	var aus []Aenderung
	for i := range alt {
		if alt[i].Wert != neu[i].Wert {
			aus = append(aus, neu[i])
		}
	}
	return aus
}

// gleicherPfad meldet, ob a und b dieselbe Datei sind: über die Datei selbst (os.SameFile, auch über Verweise im
// Pfad), sonst über die aufgelösten bzw. bereinigten Pfade (Verify 03.12. V-2, F-1368: /home → /var/home).
func gleicherPfad(a, b string) bool {
	if ia, err := os.Stat(a); err == nil {
		if ib, err := os.Stat(b); err == nil {
			return os.SameFile(ia, ib)
		}
	}
	aufl := func(p string) string {
		if r, err := filepath.EvalSymlinks(filepath.Dir(p)); err == nil {
			return filepath.Join(r, filepath.Base(p))
		}
		return filepath.Clean(p)
	}
	return aufl(a) == aufl(b)
}

// leseEigene liest eine eigene Einstellungsdatei roh, ohne an einem FIFO zu hängen, höchstens grenze Bytes. Fehlt sie,
// ist da false. Fehler in der Sprache der Einstellungen (nicht der Stildatei, Kritik #425 K-9).
func leseEigene(pfad string, grenze int) (daten []byte, da bool, _ error) {
	daten, da, err := leseStileRohBis(pfad, grenze)
	switch {
	case errors.Is(err, ErrStileKeineDatei):
		err = ErrKeineDatei
	case errors.Is(err, ErrStileZuGross):
		err = ErrZuGross
	}
	return daten, da, err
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
	if _, err := dec.Token(); err != io.EOF { // kein Rest hinter dem JSON, auch kein „}“ (Kritik #425 K-9)
		return Archiv{}, ErrArchivFormat
	}
	if roh.Format != ArchivFormat || roh.Version < 1 {
		return Archiv{}, ErrArchivFormat
	}
	if roh.Version > ArchivVersion {
		return Archiv{}, ErrArchivVersion
	}
	a := Archiv{Dateien: map[string]string{}}
	for name, inhalt := range roh.Files {
		if !slices.Contains(ArchivDateien, name) {
			a.Unbekannt = append(a.Unbekannt, maske(kuerze(name))) // kein fremder Text roh in der Vorschau (K-6)
			continue
		}
		if err := pruefeArchivDatei(name, inhalt); err != nil {
			return Archiv{}, err
		}
		a.Dateien[name] = inhalt
	}
	sort.Strings(a.Unbekannt)
	if len(a.Unbekannt) > maxUnbekannt { // die Vorschau nennt wenige und zählt den Rest (Kritik #425 K-1)
		a.UnbekanntMehr = len(a.Unbekannt) - maxUnbekannt
		a.Unbekannt = a.Unbekannt[:maxUnbekannt]
	}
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
	// AgentenDatei: Mit Kästchen wird zusätzlich die eigene Datei des MCP-Servers geändert (sie liegt nicht im Ordner);
	// die Vorschau nennt sie. Leer: nein.
	AgentenDatei string
	// neu: der Inhalt, der je ersetzter Datei geschrieben würde.
	neu map[string]string
	// agentenEigens: die abweichenden Freigaben des Archivs für die eigene Datei des MCP-Servers.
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
		// Warnungen der eigenen Datei halten den Import nicht auf (Kritik #425 K-4): Unlesbares gilt wie beim Start als
		// Voreinstellung, also die sichere Seite (Freigaben aus).
		eigene, _ := LadeDatei(o.AgentenDatei)
		fremd, _ := Parse("settings.ini", neu) // geprüft in LiesArchiv
		eigeneW, fremdW := agentenWerte(eigene), agentenWerte(fremd)
		for i := range eigeneW {
			if eigeneW[i].Wert != fremdW[i].Wert {
				v.Agenten = append(v.Agenten, AgentenAenderung{Schluessel: eigeneW[i].Schluessel, Alt: eigeneW[i].Wert, Neu: fremdW[i].Wert})
			}
		}
		if mitAgenten {
			if !gleicherPfad(o.AgentenDatei, settingsPfad) && len(v.Agenten) > 0 {
				v.agentenEigens = abweichende(eigeneW, fremdW)
				v.AgentenDatei = o.AgentenDatei
			}
		} else {
			// Die eigenen Freigaben in den Text des Archivs setzen, bevor er geschrieben wird: kein Augenblick, in dem
			// fremde Freigaben auf der Platte stehen.
			neu = setzeZeilen(neu, abweichende(fremdW, eigeneW))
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
		// Roh verglichen: eine kaputte oder übergroße eigene Datei wird ersetzt (und gesichert), statt den Import zu
		// sperren (Kritik #425 K-4).
		alt, da, err := leseEigene(filepath.Join(o.Ordner, name), MaxArchiv)
		if err != nil {
			return Vorschau{}, &ArchivDateiFehler{Name: name, Err: err}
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

// Gleich meldet, ob w dasselbe schriebe wie v. Vor dem Schreiben rechnet die Tafel die Vorschau neu; weicht sie ab
// (ein zweites Fenster hat geschrieben), zeigt sie die neue, statt zu schreiben (Kritik #425 K-5).
func (v Vorschau) Gleich(w Vorschau) bool {
	return slices.Equal(v.Dateien, w.Dateien) && slices.Equal(v.Agenten, w.Agenten) && v.AgentenDatei == w.AgentenDatei &&
		maps2Gleich(v.neu, w.neu) && slices.Equal(v.agentenEigens, w.agentenEigens)
}

func maps2Gleich(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, x := range a {
		if y, ok := b[k]; !ok || x != y {
			return false
		}
	}
	return true
}

// sperreVon ist die Sperrdatei, unter der die Datei name geändert wird (wie AendereStile und AenderePaletten); leer:
// keine.
func sperreVon(name string) string {
	switch name {
	case "styles.ini", "colors.ini":
		return name + ".lock"
	}
	return ""
}

// ErrWiederherstellen: Nach einem Fehler ließ sich mindestens eine schon ersetzte Datei nicht zurückschreiben; ihre
// Sicherung *.vor-import liegt daneben (Kritik #425 K-7).
var ErrWiederherstellen = errors.New("some replaced settings files could not be restored; their backups *.vor-import lie next to them")

// SchreibeImport schreibt die Vorschau v an die Orte o (ADR-0064 Punkt 3): je ersetzter Datei vorher eine Sicherung
// <datei>.vor-import daneben, dann atomar; scheitert eine Datei, stellt es die schon geschriebenen wieder her und meldet
// den Fehler (scheitert auch das, zusätzlich ErrWiederherstellen). Die Sperren von styles.ini und colors.ini gelten
// über den ganzen Lauf samt Zurückrollen. Die Freigaben für den MCP-Server schreibt es zuletzt, ebenfalls mit Sicherung.
// gesichert zählt die angelegten Sicherungen. Der Name beginnt mit „Schreibe“, damit TestMCPErreichtDenSchreiberNicht
// ihn wie die übrigen Schreiber bewacht (ADR-0064 Punkt 4).
func SchreibeImport(v Vorschau, o ImportOrte) (gesichert int, err error) {
	gesichert, err = v.spiele(o)
	return gesichert, errprefix.Wrap("settings", err)
}

// nachDateiGeschrieben ist eine Naht für Tests: läuft nach jeder ersetzten Datei des Ordners (etwa um das Zurückrollen
// scheitern zu lassen).
var nachDateiGeschrieben = func(name string) {}

type geschrieben struct {
	ziel  string
	alt   []byte
	da    bool
	modus os.FileMode
}

func (v Vorschau) spiele(o ImportOrte) (gesichert int, err error) {
	if err := os.MkdirAll(o.Ordner, 0o700); err != nil {
		return 0, err
	}
	for _, name := range ArchivDateien {
		if _, ok := v.neu[name]; !ok || sperreVon(name) == "" {
			continue
		}
		sp, err := stileSperreNehmen(filepath.Join(o.Ordner, sperreVon(name)))
		if err != nil {
			return 0, fmt.Errorf("%s: %w", name, err)
		}
		if sp != nil {
			defer sp.Close() // erst nach dem Zurückrollen (Defer-Reihenfolge)
		}
	}
	var fertig []geschrieben
	defer func() {
		if err == nil {
			return
		}
		var rest []error
		for i := len(fertig) - 1; i >= 0; i-- {
			g := fertig[i]
			var e error
			if g.da {
				e = schreibeAtomar(filepath.Dir(g.ziel), g.ziel, g.alt, g.modus)
			} else if e = os.Remove(g.ziel); os.IsNotExist(e) {
				e = nil
			}
			if e != nil {
				rest = append(rest, fmt.Errorf("%s: %w", filepath.Base(g.ziel), e))
			}
		}
		if len(rest) > 0 {
			err = errors.Join(append([]error{err, ErrWiederherstellen}, rest...)...)
		}
	}()
	for _, name := range ArchivDateien {
		neu, ok := v.neu[name]
		if !ok {
			continue
		}
		g, err := spieleDatei(filepath.Join(o.Ordner, name), func([]byte) ([]byte, error) { return []byte(neu), nil })
		if err != nil {
			return gesichert, fmt.Errorf("%s: %w", name, err)
		}
		fertig = append(fertig, g)
		if g.da {
			gesichert++
		}
		nachDateiGeschrieben(name)
	}
	if len(v.agentenEigens) > 0 {
		g, err := spieleDatei(o.AgentenDatei, func(alt []byte) ([]byte, error) {
			if !utf8.Valid(alt) {
				return nil, ErrKeinUTF8
			}
			inhalt := string(alt)
			if len(alt) == 0 {
				inhalt = kopfNeueDatei + "\n"
			}
			n := setzeZeilen(inhalt, v.agentenEigens)
			if len(n) > maxDateigroesse {
				return nil, ErrZuGross
			}
			return []byte(n), nil
		})
		if err != nil {
			return gesichert, fmt.Errorf("%s: %w", filepath.Base(o.AgentenDatei), err)
		}
		fertig = append(fertig, g)
		if g.da {
			gesichert++
		}
	}
	return gesichert, nil
}

// spieleDatei sichert die Datei pfad als <ziel>.vor-import (0600) und ersetzt sie atomar durch inhalt(alt). Ein Verweis
// bleibt, sein Ziel wird geschrieben (wie beim Schreiber der Einstellungen); gelesen wird roh bis MaxArchiv, auch eine
// kaputte oder übergroße eigene Datei wird so gesichert (Kritik #425 K-4).
func spieleDatei(pfad string, inhalt func(alt []byte) ([]byte, error)) (geschrieben, error) {
	ziel := pfad
	if info, err := os.Lstat(pfad); err == nil && info.Mode()&os.ModeSymlink != 0 {
		z, err := filepath.EvalSymlinks(pfad)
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
	if err := os.MkdirAll(filepath.Dir(ziel), 0o700); err != nil {
		return geschrieben{}, err
	}
	alt, da, err := leseEigene(ziel, MaxArchiv)
	if err != nil {
		return geschrieben{}, err
	}
	modus := os.FileMode(0o600)
	if da {
		if info, err := os.Stat(ziel); err == nil {
			modus = info.Mode().Perm()
		}
		if err := schreibeAtomar(filepath.Dir(ziel), ziel+SicherungEndung, alt, 0o600); err != nil {
			return geschrieben{}, err
		}
	}
	neu, err := inhalt(alt)
	if err != nil {
		return geschrieben{}, err
	}
	if err := schreibeAtomar(filepath.Dir(ziel), ziel, neu, modus); err != nil {
		return geschrieben{}, err
	}
	return geschrieben{ziel: ziel, alt: alt, da: da, modus: modus}, nil
}
