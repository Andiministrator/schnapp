// SPDX-License-Identifier: GPL-3.0-or-later

package portal

import (
	"errors"
	"net/url"
	"path/filepath"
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
	ohne := strings.TrimRight(uri, "/")
	if strings.HasSuffix(strings.ToLower(ohne), "file:") || strings.HasSuffix(ohne, "://localhost") {
		return "", ErrKeineDatei // nur die Wurzel: nicht als Exportziel
	}
	return URIZuPfad(ohne)
}
