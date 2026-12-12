// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// xdgOrdner sind die Benutzerordner, die Flatpak als xdg-<name> freigibt, mit Schlüssel in user-dirs.dirs und
// Voreinstellung (flatpak-metadata(5), xdg-user-dirs).
var xdgOrdner = map[string][2]string{
	"desktop":      {"DESKTOP", "Desktop"},
	"documents":    {"DOCUMENTS", "Documents"},
	"download":     {"DOWNLOAD", "Downloads"},
	"music":        {"MUSIC", "Music"},
	"pictures":     {"PICTURES", "Pictures"},
	"public-share": {"PUBLICSHARE", "Public"},
	"templates":    {"TEMPLATES", "Templates"},
	"videos":       {"VIDEOS", "Videos"},
}

// freigegeben meldet, ob ab (absolut, sauber) im Flatpak unter einer beschreibbaren Freigabe liegt, laut
// [Context] filesystems in /.flatpak-info (ADR-0016 Nachtrag 16 Punkte 8 und 9, F-1768, F-1772, F-1774 bis F-1776).
// Bekannt sind host, home, ~/…, absolute Pfade und xdg-<Benutzerordner>[/…]. Es gilt der genaueste Eintrag über dem
// Ordner (wie Flatpak den spezifischeren Pfad einbindet; bei gleichem Pfad der spätere): :ro oder eine Verneinung (!…)
// dort sperren, auch unter einer allgemeineren beschreibbaren Freigabe. Einträge mit :reset setzen nur Geerbtes zurück
// und zählen nicht. Ein Verweis muss geschrieben und aufgelöst freigegeben sein (F-1775). Was sich nicht lesen oder nicht
// deuten lässt, gilt als nicht freigegeben: lieber ablehnen als im flüchtigen Heim ablegen.
func freigegeben(ab string, umgebung func(string) string) bool {
	heim := filepath.Clean(umgebung("HOME"))
	konfig := filepath.Join(heim, ".config")
	if k := umgebung("XDG_CONFIG_HOME"); filepath.IsAbs(k) {
		konfig = filepath.Clean(k)
	}
	type regel struct {
		pfad      string
		schreiben bool
	}
	var regeln []regel
	for _, eintrag := range flatpakFreigaben() {
		nein := strings.HasPrefix(eintrag, "!")
		pfad, modus, _ := strings.Cut(strings.TrimPrefix(eintrag, "!"), ":")
		if modus == "reset" {
			continue
		}
		if p := freigabePfad(pfad, heim, konfig); p != "" {
			regeln = append(regeln, regel{pfad: p, schreiben: !nein && modus != "ro"})
		}
	}
	gilt := func(q string) bool {
		bester, ja := -1, false
		for _, r := range regeln {
			if (q == r.pfad || inOrdner(r.pfad, q)) && len(r.pfad) >= bester {
				bester, ja = len(r.pfad), r.schreiben
			}
		}
		return ja
	}
	return gilt(ab) && gilt(aufgeloestOder(ab))
}

// freigabePfad deutet einen Eintrag von filesystems ohne Modus; leer: unbekannt oder ohne Bezug zur Ablage.
func freigabePfad(e, heim, konfig string) string {
	switch {
	case e == "host":
		return "/"
	case e == "home" || e == "~":
		return heim
	case strings.HasPrefix(e, "~/"):
		return filepath.Join(heim, e[2:])
	case strings.HasPrefix(e, "/"):
		return filepath.Clean(e)
	case strings.HasPrefix(e, "xdg-"):
		name, rest, _ := strings.Cut(strings.TrimPrefix(e, "xdg-"), "/")
		x, ok := xdgOrdner[name]
		if !ok {
			return "" // xdg-config, xdg-data, xdg-cache, xdg-run: nie eine Ablage
		}
		return filepath.Join(benutzerordner(filepath.Join(konfig, "user-dirs.dirs"), heim, x[0], x[1]), rest)
	}
	return ""
}

// flatpakFreigaben liest die Einträge von filesystems im Abschnitt [Context] von flatpakInfo.
func flatpakFreigaben() []string {
	f, err := os.Open(flatpakInfo)
	if err != nil {
		return nil
	}
	defer f.Close()
	var r []string
	abschnitt := ""
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		z := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(z, "[") && strings.HasSuffix(z, "]") {
			abschnitt = z
			continue
		}
		wert, ok := strings.CutPrefix(z, "filesystems=")
		if abschnitt != "[Context]" || !ok {
			continue
		}
		for _, e := range strings.Split(wert, ";") {
			if e = strings.TrimSpace(e); e != "" {
				r = append(r, e)
			}
		}
	}
	return r
}
