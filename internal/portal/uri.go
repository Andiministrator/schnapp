// SPDX-License-Identifier: GPL-3.0-or-later

package portal

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Andiministrator/schnapp/internal/errprefix"
)

// ErrKeineDatei: Die Adresse ist keine lokale Datei (kein file://), ADR-0025 Punkt 3.
var ErrKeineDatei = errors.New("portal: keine lokale Datei (file://)")

// URIZuPfad wandelt eine file://-Adresse des Portals in einen Pfad (Prozentkodierung aufgelöst). Andere Schemata,
// fremde Rechnernamen, relative und leere Pfade lehnt sie ab.
func URIZuPfad(uri string) (string, error) {
	u, err := url.Parse(uri)
	if err != nil {
		return "", errprefix.Wrap("portal", err) // F-379
	}
	if !strings.EqualFold(u.Scheme, "file") {
		return "", ErrKeineDatei
	}
	if u.Host != "" && !strings.EqualFold(u.Host, "localhost") {
		return "", ErrKeineDatei
	}
	p := u.Path
	if p == "" || p[0] != '/' || strings.ContainsRune(p, 0) || strings.HasSuffix(p, "/") {
		return "", ErrKeineDatei
	}
	return filepath.Clean(p), nil
}

// URIZuOrdner ist URIZuPfad für einen Ordner (ADR-0055): Ein Schrägstrich am Ende ist dort gültig (KDE liefert ihn,
// wenn man im Zielordner „OK“ drückt); die Wurzel „file:///“ bleibt abgelehnt.
func URIZuOrdner(uri string) (string, error) {
	return URIZuPfad(strings.TrimRight(uri, "/")) // die Wurzel wird dabei leer und abgelehnt
}

// Nähte der Erkennung des Dokumenten-Portals (Tests setzen sie).
var (
	umgebungHolen = os.Getenv
	nutzerKennung = os.Getuid
)

// UnterDokumentenPortal sagt, ob pfad unter dem Dokumenten-Portal liegt (F-196): unter $XDG_RUNTIME_DIR/doc,
// /run/user/<uid>/doc oder /run/flatpak/doc. Das Portal gewährt dort genau die eine gewählte Datei; ein daneben
// angelegter Name hat kein Schreibrecht. Verglichen wird nach filepath.Clean und komponentenweise (doc ist kein docs);
// relative Pfade und ein leeres XDG_RUNTIME_DIR zählen nicht.
func UnterDokumentenPortal(pfad string) bool {
	if pfad == "" || !filepath.IsAbs(pfad) {
		return false
	}
	pfad = filepath.Clean(pfad)
	wurzeln := []string{"/run/user/" + strconv.Itoa(nutzerKennung()) + "/doc", "/run/flatpak/doc"}
	if x := umgebungHolen("XDG_RUNTIME_DIR"); x != "" && filepath.IsAbs(x) {
		wurzeln = append(wurzeln, filepath.Join(x, "doc"))
	}
	for _, w := range wurzeln {
		if pfad != w && strings.HasPrefix(pfad, w+"/") {
			return true
		}
	}
	return false
}
