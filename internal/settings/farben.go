// SPDX-License-Identifier: GPL-3.0-or-later

package settings

// Paletten (ADR-0021 Nachtrag 29, Karte #317; vorher eine Liste eigener Farbfelder, Nachtrag 24): `colors.ini` im
// Konfigurationsordner, neben `styles.ini`. Die Datei gehört dem Programm wie `styles.ini`: Schnapp schreibt sie ganz
// neu, aber aus dem frisch gelesenen Stand unter einer Sperre; gelesen wird mit denselben Regeln (höchstens 64 KiB,
// Warnungen statt Abbruch, ohne Blockieren öffnen).
//
// Format: ein Abschnitt `[view]` mit `palette = builtin:<schlüssel>` bzw. `palette = own:<name>` (gewählte Palette) und
// `advanced = yes|no` (Bereich „Erweitert“), danach je eigene Palette ein Abschnitt `[palette]` mit `name = …` und bis zu
// acht Zeilen `color = #RRGGBBAA` (beim Lesen auch `#RRGGBB`). Der alte Abschnitt `[swatches]` (bis zu 24 Farben) wird
// als Paletten „<eigene>“, „<eigene> 2“, … zu je acht gelesen; geschrieben wird nur das neue Format.

import (
	"errors"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Andiministrator/schnapp/internal/errprefix"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

// Grenzen der eigenen Paletten (ADR-0021 Nachtrag 29 Punkt 3).
const (
	MaxPaletten       = 32
	MaxPalettenFarben = 8
	MaxPalettenName   = 40 // Zeichen
	altFarbenGrenze   = 24 // so viele Farben las der alte Abschnitt [swatches] (Nachtrag 24)
)

// Fehler beim Ändern der Paletten.
var (
	ErrFarbenUnlesbar  = errors.New("the color swatches file cannot be read, so it is left as it is")
	ErrFarbenGesperrt  = errors.New("the color swatches file is locked by another window")
	ErrFarbenSicherung = errors.New("the color swatches file has parts that cannot be read and colors.ini.bak already exists, so it is left as it is")
)

// Palette ist eine eigene Palette: ein eindeutiger Name und bis zu MaxPalettenFarben verschiedene Farben.
type Palette struct {
	Name   string
	Farben []color.NRGBA
}

// Farbdatei ist der Inhalt von colors.ini: die eigenen Paletten in ihrer Reihenfolge, die gewählte Palette
// („builtin:<schlüssel>“ oder „own:<name>“, leer: keine Angabe) und ob „Erweitert“ offen ist.
type Farbdatei struct {
	Paletten  []Palette
	Gewaehlt  string
	Erweitert bool
}

// Vorsilben der gewählten Palette.
const (
	GewaehltEingebaut = "builtin:"
	GewaehltEigen     = "own:"
)

// Klon ist eine tiefe Kopie.
func (f Farbdatei) Klon() Farbdatei {
	n := f
	n.Paletten = make([]Palette, len(f.Paletten))
	for i, p := range f.Paletten {
		n.Paletten[i] = Palette{Name: p.Name, Farben: slices.Clone(p.Farben)}
	}
	return n
}

// Index ist die Stelle der Palette name (-1: keine).
func (f Farbdatei) Index(name string) int {
	return slices.IndexFunc(f.Paletten, func(p Palette) bool { return p.Name == name })
}

// PalettenName prüft und bereinigt einen Namen: ohne Leerraum am Rand, ohne Steuerzeichen, 1 bis MaxPalettenName
// Zeichen.
func PalettenName(name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > MaxPalettenName {
		return "", false
	}
	if strings.ContainsFunc(name, unicode.IsControl) {
		return "", false
	}
	return name, true
}

// FreierName ist basis, gibt es den Namen schon, „basis 2“, „basis 3“, … (auf MaxPalettenName gekürzt).
func (f Farbdatei) FreierName(basis string) string {
	basis = strings.TrimSpace(basis)
	kurz := func(s string, rest int) string {
		r := []rune(s)
		if len(r) > rest {
			r = r[:rest]
		}
		return strings.TrimSpace(string(r))
	}
	if n := kurz(basis, MaxPalettenName); n != "" && f.Index(n) < 0 {
		return n
	}
	for i := 2; ; i++ {
		zahl := " " + strconv.Itoa(i)
		n := kurz(basis, MaxPalettenName-utf8.RuneCountInString(zahl)) + zahl
		if f.Index(n) < 0 {
			return n
		}
	}
}

func farbenOrt() (string, error) {
	o, err := konfigOrdner()
	if err != nil {
		return "", err
	}
	return filepath.Join(o, "colors.ini"), nil
}

// LadePaletten liest colors.ini neben styles.ini; eigene benennt die Paletten aus dem alten Format. da meldet, ob es die
// Datei gibt.
func LadePaletten(eigene string) (f Farbdatei, da bool, warn []string) {
	pfad, err := farbenOrt()
	if err != nil {
		return Farbdatei{}, false, []string{fmt.Sprintf(i18n.T("Cannot locate the color swatches file (%v); using the built-in swatches."), maske(err.Error()))}
	}
	return LadePalettenDatei(pfad, eigene)
}

// LadePalettenDatei liest die Paletten aus pfad.
func LadePalettenDatei(pfad, eigene string) (f Farbdatei, da bool, warn []string) {
	daten, da, err := leseStileRoh(pfad)
	if err != nil {
		return Farbdatei{}, false, []string{fmt.Sprintf(i18n.T("%s: cannot read the color swatches file (%v); using the built-in swatches."), maske(pfad), maske(err.Error()))}
	}
	if !da {
		return Farbdatei{}, false, nil
	}
	f, warn = ParsePaletten(pfad, string(daten), eigene)
	return f, true, warn
}

// ParsePaletten wertet den Inhalt einer Farbdatei aus; name erscheint in den Warnungen, eigene benennt Paletten aus dem
// alten Abschnitt [swatches]. Ungültige Zeilen fallen mit Warnung weg, doppelte Farben einer Palette still; über den
// Grenzen wird mit Warnung abgeschnitten. Eine Palette ohne gültigen Namen bekommt einen freien.
func ParsePaletten(name, inhalt, eigene string) (Farbdatei, []string) {
	var (
		f     Farbdatei
		warn  []string
		alte  []color.NRGBA
		namen []string // gelesene Namen je Palette, "" ohne
		ab    []int    // Zeile des Abschnitts je Palette (Warnungen)
		zu    []int    // Palette eines Abschnitts [palette], -1: über der Grenze
	)
	melde := func(zeile int, format string, a ...any) {
		if len(warn) < maxWarnungen {
			warn = append(warn, fmt.Sprintf("%s:%d: ", maske(name), zeile)+fmt.Sprintf(format, a...))
		}
	}
	inhalt = strings.TrimPrefix(inhalt, "\xef\xbb\xbf")
	abschnitt := ""
	for i, zeile := range strings.Split(inhalt, "\n") {
		nr := i + 1
		z := strings.TrimSpace(strings.TrimSuffix(zeile, "\r"))
		switch {
		case z == "" || strings.HasPrefix(z, ";") || strings.HasPrefix(z, "#"): // wie styles.ini (F-837)
			continue
		case strings.HasPrefix(z, "[") && strings.HasSuffix(z, "]"):
			abschnitt = strings.TrimSpace(z[1 : len(z)-1])
			switch abschnitt {
			case "palette":
				if len(f.Paletten) >= MaxPaletten {
					melde(nr, i18n.T("Palette ignored: more than %d palettes."), MaxPaletten)
					zu = append(zu, -1)
					continue
				}
				f.Paletten = append(f.Paletten, Palette{})
				namen = append(namen, "")
				ab = append(ab, nr)
				zu = append(zu, len(f.Paletten)-1)
			case "view", "swatches":
			default:
				melde(nr, i18n.T("Unknown section [%s] ignored."), abschnitt)
			}
			continue
		}
		k, w, ok := strings.Cut(z, "=")
		k, w = strings.TrimSpace(k), strings.TrimSpace(w)
		if abschnitt == "" {
			melde(nr, "%s", i18n.T("Line outside of a section ignored."))
			continue
		}
		switch abschnitt {
		case "view":
			switch {
			case ok && k == "palette":
				f.Gewaehlt = w
			case ok && k == "advanced" && (w == "yes" || w == "no"):
				f.Erweitert = w == "yes"
			default:
				melde(nr, "%s", i18n.T("Line ignored: only “palette = …” and “advanced = yes|no” are allowed here."))
			}
			continue
		case "palette":
			p := zu[len(zu)-1]
			if p < 0 {
				continue
			}
			if ok && k == "name" {
				n, gut := PalettenName(w)
				if !gut {
					melde(nr, i18n.T("Palette name %q ignored: 1 to %d characters, no control characters."), w, MaxPalettenName)
					continue
				}
				namen[p] = n
				continue
			}
			if !ok || k != "color" {
				melde(nr, "%s", i18n.T("Line ignored: only “name = …” and “color = #RRGGBBAA” are allowed here."))
				continue
			}
			c, gut := farbeAus(w)
			if !gut {
				melde(nr, i18n.T("Color %q ignored: not #RRGGBB or #RRGGBBAA."), w)
				continue
			}
			if slices.Contains(f.Paletten[p].Farben, c) {
				continue
			}
			if c.A == 0 { // wie FarbeHinzu: Durchsichtiges ist kein Farbfeld (Kritik #317)
				melde(nr, i18n.T("Color %q ignored: fully transparent."), w)
				continue
			}
			if len(f.Paletten[p].Farben) >= MaxPalettenFarben {
				melde(nr, i18n.T("Color ignored: more than %d colors in a palette."), MaxPalettenFarben)
				continue
			}
			f.Paletten[p].Farben = append(f.Paletten[p].Farben, c)
		case "swatches": // altes Format (Nachtrag 24)
			if !ok || k != "color" {
				melde(nr, "%s", i18n.T("Line ignored: only “color = #RRGGBBAA” is allowed here."))
				continue
			}
			c, gut := farbeAus(w)
			if !gut {
				melde(nr, i18n.T("Color %q ignored: not #RRGGBB or #RRGGBBAA."), w)
				continue
			}
			switch {
			case slices.Contains(alte, c):
			case len(alte) >= altFarbenGrenze: // mit Warnung, damit vor dem Schreiben colors.ini.bak entsteht
				melde(nr, i18n.T("Color ignored: more than %d colors in [swatches]."), altFarbenGrenze)
			default:
				alte = append(alte, c)
			}
		}
	}
	// Namen vergeben: gelesene zuerst (eindeutig), fehlende danach frei nach eigene.
	fertig := Farbdatei{Gewaehlt: f.Gewaehlt, Erweitert: f.Erweitert}
	for i, p := range f.Paletten {
		if namen[i] == "" {
			continue
		}
		n := fertig.FreierName(namen[i])
		fertig.Paletten = append(fertig.Paletten, Palette{Name: n, Farben: p.Farben})
	}
	for i, p := range f.Paletten {
		if namen[i] != "" {
			continue
		}
		melde(ab[i], "%s", i18n.T("Palette without a name: it gets one."))
		fertig.Paletten = append(fertig.Paletten, Palette{Name: fertig.FreierName(eigene), Farben: p.Farben})
	}
	erste := ""
	for i := 0; i < len(alte); i += MaxPalettenFarben {
		if len(fertig.Paletten) >= MaxPaletten {
			melde(0, i18n.T("Colors from [swatches] ignored: more than %d palettes."), MaxPaletten)
			break
		}
		teil := alte[i:min(len(alte), i+MaxPalettenFarben)]
		n := fertig.FreierName(eigene)
		if erste == "" {
			erste = n
		}
		fertig.Paletten = append(fertig.Paletten, Palette{Name: n, Farben: slices.Clone(teil)})
	}
	// Übergang ohne gemerkte Wahl: die erste übernommene Palette zeigen, nicht „Standard“ — sonst sähe es aus, als
	// wären die eigenen Farben weg (Kritik #317 K-6).
	if fertig.Gewaehlt == "" && erste != "" {
		fertig.Gewaehlt = GewaehltEigen + erste
	}
	return fertig, warn
}

// FormatPaletten ist der Inhalt einer Farbdatei für f.
func FormatPaletten(f Farbdatei) string {
	var b strings.Builder
	b.WriteString("; Schnapp color palettes. Written by Schnapp: changes made here while Schnapp is open may be lost.\n")
	b.WriteString("[view]\n")
	if f.Gewaehlt != "" {
		fmt.Fprintf(&b, "palette = %s\n", f.Gewaehlt)
	}
	advanced := "no"
	if f.Erweitert {
		advanced = "yes"
	}
	fmt.Fprintf(&b, "advanced = %s\n", advanced)
	for _, p := range f.Paletten {
		fmt.Fprintf(&b, "\n[palette]\nname = %s\n", p.Name)
		for _, c := range p.Farben {
			fmt.Fprintf(&b, "color = %s\n", farbeText(c))
		}
	}
	return b.String()
}

// begrenzt hält f in den Grenzen der Datei (Aufrufer können mehr liefern): höchstens MaxPaletten, je höchstens
// MaxPalettenFarben verschiedene Farben, gültige und eindeutige Namen (sonst fällt die Palette weg).
func (f Farbdatei) begrenzt() Farbdatei {
	n := Farbdatei{Gewaehlt: strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, f.Gewaehlt), Erweitert: f.Erweitert}
	for _, p := range f.Paletten {
		name, ok := PalettenName(p.Name)
		if !ok || n.Index(name) >= 0 || len(n.Paletten) >= MaxPaletten {
			continue
		}
		var farben []color.NRGBA
		for _, c := range p.Farben {
			if !slices.Contains(farben, c) && len(farben) < MaxPalettenFarben {
				farben = append(farben, c)
			}
		}
		n.Paletten = append(n.Paletten, Palette{Name: name, Farben: farben})
	}
	return n
}

// AenderePaletten liest colors.ini unter einer Sperre `colors.ini.lock` neu, wendet aend an (alt und da wie bei
// LadePaletten) und schreibt das Ergebnis atomar (Ordner 0700, Datei 0600) — so gehen Änderungen eines zweiten Fensters
// nicht verloren. Enthielt die Datei Unlesbares, legt der Schreibzug vorher `colors.ini.bak` an; gibt es die schon,
// bleibt alles, wie es ist. Liefert den geschriebenen Stand.
func AenderePaletten(eigene string, aend func(alt Farbdatei, da bool) Farbdatei) (Farbdatei, error) {
	pfad, err := farbenOrt()
	if err != nil {
		return Farbdatei{}, errprefix.Wrap("settings", err)
	}
	return AenderePalettenDatei(pfad, eigene, aend)
}

// AenderePalettenDatei ist AenderePaletten für die Datei pfad.
func AenderePalettenDatei(pfad, eigene string, aend func(alt Farbdatei, da bool) Farbdatei) (Farbdatei, error) {
	neu, err := aenderePalettenDatei(pfad, eigene, aend)
	return neu, errprefix.Wrap("settings", err)
}

func aenderePalettenDatei(pfad, eigene string, aend func(Farbdatei, bool) Farbdatei) (Farbdatei, error) {
	if err := os.MkdirAll(filepath.Dir(pfad), 0o700); err != nil {
		return Farbdatei{}, err
	}
	sp, err := stileSperreNehmen(pfad + ".lock")
	if errors.Is(err, ErrStileGesperrt) {
		return Farbdatei{}, ErrFarbenGesperrt
	}
	if err != nil {
		return Farbdatei{}, err
	}
	if sp != nil {
		defer sp.Close()
	}
	daten, da, err := leseStileRoh(pfad)
	if err != nil {
		// Nicht mit den Fehlerwerten der Stildatei verbinden: fehlerGrund nähme deren Text („the styles file …“, F-837).
		return Farbdatei{}, fmt.Errorf("%w (%s)", ErrFarbenUnlesbar, farbenUrsache(err))
	}
	var alt Farbdatei
	if da {
		var warn []string
		alt, warn = ParsePaletten(pfad, string(daten), eigene)
		if len(warn) > 0 {
			if err := sichereStile(pfad+".bak", daten); err != nil {
				if errors.Is(err, ErrStileSicherung) {
					return Farbdatei{}, ErrFarbenSicherung
				}
				return Farbdatei{}, err
			}
		}
	}
	neu := aend(alt.Klon(), da).begrenzt()
	ziel := pfad
	if info, err := os.Lstat(pfad); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			z, err := filepath.EvalSymlinks(pfad)
			if err != nil {
				return Farbdatei{}, fmt.Errorf("%w (%s)", ErrFarbenUnlesbar, farbenUrsache(err))
			}
			ziel = z
		}
	}
	if err := schreibeAtomar(filepath.Dir(ziel), ziel, []byte(FormatPaletten(neu)), 0o600); err != nil {
		return Farbdatei{}, err
	}
	return neu, nil
}

// Änderungen an einer Palette (ADR-0021 Nachtrag 29 Punkt 3). Sie benennen Palette und Farbe, nicht Stellen: Sie laufen
// auf dem frisch gelesenen Stand (AenderePaletten), den ein zweites Fenster inzwischen geändert haben kann. Fehlt die
// Palette oder die Farbe, bleibt alles; ok meldet, ob sich etwas änderte.

// FarbeHinzu hängt c an die Palette name, wenn c sichtbar ist, noch nicht darin steht und Platz bleibt.
func (f Farbdatei) FarbeHinzu(name string, c color.NRGBA) (Farbdatei, bool) {
	i := f.Index(name)
	if i < 0 || c.A == 0 || slices.Contains(f.Paletten[i].Farben, c) || len(f.Paletten[i].Farben) >= MaxPalettenFarben {
		return f, false
	}
	n := f.Klon()
	n.Paletten[i].Farben = append(n.Paletten[i].Farben, c)
	return n, true
}

// FarbeEntfernt entfernt c aus der Palette name.
func (f Farbdatei) FarbeEntfernt(name string, c color.NRGBA) (Farbdatei, bool) {
	i := f.Index(name)
	if i < 0 {
		return f, false
	}
	j := slices.Index(f.Paletten[i].Farben, c)
	if j < 0 {
		return f, false
	}
	n := f.Klon()
	n.Paletten[i].Farben = slices.Delete(n.Paletten[i].Farben, j, j+1)
	return n, true
}

// FarbeErsetzt ersetzt alt in der Palette name durch neu an derselben Stelle; steht neu schon darin, fällt alt weg
// (keine doppelten Farben). Durchsichtiges ersetzt nichts.
func (f Farbdatei) FarbeErsetzt(name string, alt, neu color.NRGBA) (Farbdatei, bool) {
	i := f.Index(name)
	if i < 0 || neu.A == 0 || alt == neu {
		return f, false
	}
	j := slices.Index(f.Paletten[i].Farben, alt)
	if j < 0 {
		return f, false
	}
	if slices.Contains(f.Paletten[i].Farben, neu) {
		return f.FarbeEntfernt(name, alt)
	}
	n := f.Klon()
	n.Paletten[i].Farben[j] = neu
	return n, true
}

// FarbeVerschoben rückt c in der Palette name um schritt Stellen (−1 nach links, +1 nach rechts), nicht über die Enden.
func (f Farbdatei) FarbeVerschoben(name string, c color.NRGBA, schritt int) (Farbdatei, bool) {
	i := f.Index(name)
	if i < 0 {
		return f, false
	}
	j := slices.Index(f.Paletten[i].Farben, c)
	k := j + schritt
	if j < 0 || k < 0 || k >= len(f.Paletten[i].Farben) || k == j {
		return f, false
	}
	n := f.Klon()
	fs := n.Paletten[i].Farben
	fs[j], fs[k] = fs[k], fs[j]
	return n, true
}

// PaletteNeu hängt eine Palette mit einem freien Namen nach basis und den Farben farben (höchstens
// MaxPalettenFarben, sichtbare, ohne doppelte) an und wählt sie; liefert den Namen. Bei MaxPaletten Paletten nichts.
func (f Farbdatei) PaletteNeu(basis string, farben []color.NRGBA) (Farbdatei, string, bool) {
	if len(f.Paletten) >= MaxPaletten {
		return f, "", false
	}
	if _, ok := PalettenName(basis); !ok {
		return f, "", false
	}
	var fs []color.NRGBA
	for _, c := range farben {
		if c.A > 0 && !slices.Contains(fs, c) && len(fs) < MaxPalettenFarben {
			fs = append(fs, c)
		}
	}
	n := f.Klon()
	name := n.FreierName(basis)
	n.Paletten = append(n.Paletten, Palette{Name: name, Farben: fs})
	n.Gewaehlt = GewaehltEigen + name
	return n, name, true
}

// Umbenannt gibt der Palette alt den Namen neu (gültig, nicht vergeben); die Wahl folgt.
func (f Farbdatei) Umbenannt(alt, neu string) (Farbdatei, bool) {
	i := f.Index(alt)
	name, ok := PalettenName(neu)
	if i < 0 || !ok || name == alt || f.Index(name) >= 0 {
		return f, false
	}
	n := f.Klon()
	n.Paletten[i].Name = name
	if n.Gewaehlt == GewaehltEigen+alt {
		n.Gewaehlt = GewaehltEigen + name
	}
	return n, true
}

// Geloescht entfernt die Palette name; war sie gewählt, gilt danach die Voreinstellung (leere Wahl).
func (f Farbdatei) Geloescht(name string) (Farbdatei, bool) {
	i := f.Index(name)
	if i < 0 {
		return f, false
	}
	n := f.Klon()
	n.Paletten = slices.Delete(n.Paletten, i, i+1)
	if n.Gewaehlt == GewaehltEigen+name {
		n.Gewaehlt = ""
	}
	return n, true
}

// farbenUrsache ist die Ursache eines Lesefehlers der Farbdatei als Text, ohne die Fehlerwerte der Stildatei, deren
// Texte von styles.ini sprächen (F-837).
func farbenUrsache(err error) string {
	switch {
	case errors.Is(err, ErrStileKeineDatei):
		return "not a regular file"
	case errors.Is(err, ErrStileZuGross):
		return "larger than 64 KiB"
	}
	return maske(err.Error())
}
