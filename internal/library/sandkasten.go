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
		p := freigabePfad(pfad, heim, konfig)
		if p == "" {
			continue
		}
		// Ohne :create bindet Flatpak nur ein, was auf dem Rechner schon da ist; sonst entstünde der Ordner im
		// flüchtigen Heim der Sandbox (F-1787). Eine Verneinung gilt immer.
		if !nein && modus != "create" {
			if st, err := os.Stat(p); err != nil || !st.IsDir() {
				continue
			}
		}
		regeln = append(regeln, regel{pfad: p, schreiben: !nein && modus != "ro"})
		if pfad == "host" && !nein {
			// host teilt nicht alles: flatpak-metadata(5) nimmt diese Ordner aus (F-1782) …
			for _, aus := range hostAusnahmen {
				regeln = append(regeln, regel{pfad: aus})
			}
			// … teilt aber ausdrücklich /home, /media, /opt, /run/media, /srv, auch wo sie Verweise unter /var sind
			// (Fedora Atomic: /home → /var/home, F-1788). Geschrieben und aufgelöst eintragen, weil ein Heim unter
			// /var/home auch geschrieben so heißt.
			for _, frei := range hostFreigaben {
				regeln = append(regeln, regel{pfad: frei, schreiben: modus != "ro"},
					regel{pfad: aufgeloestOder(frei), schreiben: modus != "ro"})
			}
		}
	}
	gilt := func(q string, aufloesen bool) bool {
		bester, ja := -1, false
		for _, r := range regeln {
			p := r.pfad
			if aufloesen {
				p = aufgeloestOder(p) // Heim oder Freigabe hinter einem Verweis (F-1781)
			}
			if (q == p || inOrdner(p, q)) && len(p) >= bester {
				bester, ja = len(p), r.schreiben
			}
		}
		return ja
	}
	// Geschrieben gegen die geschriebenen Freigaben, aufgelöst gegen die aufgelösten (F-1775, F-1781).
	return gilt(ab, false) && gilt(aufgeloestOder(ab), true)
}

// hostFreigaben teilt host ausdrücklich (flatpak-metadata(5)); /mnt dazu, weil es auf Fedora Atomic unter /var liegt.
// Eine Variable als Naht: Tests können /home nicht umbiegen.
var hostFreigaben = []string{"/home", "/media", "/mnt", "/opt", "/run/media", "/srv"}

// hostAusnahmen sind die Ordner, die die Freigabe host nicht einschließt (flatpak-metadata(5)).
var hostAusnahmen = []string{"/app", "/bin", "/boot", "/efi", "/etc", "/lib", "/lib32", "/lib64", "/proc", "/root",
	"/run", "/sbin", "/tmp", "/usr", "/var"}

// freigabePfad deutet einen Eintrag von filesystems ohne Modus; leer: unbekannt oder ohne Bezug zur Ablage.
func freigabePfad(e, heim, konfig string) string {
	switch {
	case e == "host":
		return "/"
	case e == "home" || e == "~":
		return heim
	case strings.HasPrefix(e, "~/"):
		return filepath.Join(heim, e[2:])
	case strings.HasPrefix(e, "home/"): // Schreibweise für ~/… seit flatpak 1.10 (F-1782)
		return filepath.Join(heim, e[5:])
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
