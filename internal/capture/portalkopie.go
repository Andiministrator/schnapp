// SPDX-License-Identifier: GPL-3.0-or-later

package capture

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// Kopie ist eine Datei, die das Desktop-Portal bei einer Aufnahme in den Bilderordner gelegt hat (ADR-0079 Punkt 6,
// Nachtrag 1). Gerät, Inode, Größe und Änderungszeit stammen aus dem Deskriptor, aus dem Schnapp das Bild las:
// LoescheKopie löscht nur genau diese Datei. Die JSON-Namen trägt die Übergabe an den Helfer (--internal-portal-copy).
type Kopie struct {
	Pfad    string `json:"path"`
	Geraet  uint64 `json:"dev"`
	Inode   uint64 `json:"ino"`
	Groesse int64  `json:"size"`
	Zeit    int64  `json:"mtime_ns"` // Änderungszeit in Nanosekunden seit 1970
}

// KopienQuelle ist eine Quelle, die Kopien hinterlässt (portal). Kopien liefert alle bisher gelesenen, auch nach
// einer gescheiterten oder abgebrochenen Aufnahme.
type KopienQuelle interface {
	Kopien() []Kopie
}

// Kopien liefert die Dateien, die das Portal für diese Quelle in den Bilderordner gelegt hat (Nachtrag 1 Punkt 1).
func (p *Portal) Kopien() []Kopie { return append([]Kopie(nil), p.kopien...) }

// kopieAus merkt die Datei pfad mit den Angaben aus st, wenn sie nicht vor seit geändert wurde. Eine Sekunde Spielraum
// unter der abgerundeten Sekunde: FAT und exFAT speichern nur gerade Sekunden (Kritik 10.12. K-8 Punkt 3). Sonst nil:
// Eine ältere Datei hat nicht das Portal für diese Anfrage angelegt.
func kopieAus(pfad string, st fs.FileInfo, seit time.Time) *Kopie {
	sys, ok := st.Sys().(*syscall.Stat_t)
	if !ok || st.ModTime().Before(seit.Truncate(time.Second).Add(-time.Second)) {
		return nil
	}
	return &Kopie{Pfad: pfad, Geraet: uint64(sys.Dev), Inode: uint64(sys.Ino), Groesse: st.Size(), Zeit: st.ModTime().UnixNano()}
}

// Erkennbare Gründe, eine Kopie nicht zu löschen (Nachtrag 1 Punkt 4).
var (
	// ErrKopieGeaendert: Unter dem Pfad liegt nicht mehr die gelesene Datei (ersetzt, verändert, Symlink, keine
	// reguläre Datei).
	ErrKopieGeaendert = errors.New("capture: portal copy changed")
	// ErrKopieInBibliothek: Die Datei liegt in der Ablage der Bibliothek, oder die Ablage ist unbekannt (leer, relativ);
	// dort löscht Schnapp nichts über diesen Weg.
	ErrKopieInBibliothek = errors.New("capture: portal copy inside the library")
)

// LoescheKopie löscht die Kopie k endgültig (unlink, kein Papierkorb: Kernprinzip 2), wenn unter ihrem Pfad noch genau
// die gelesene Datei liegt und weder der Pfad noch sein aufgelöster Ordner unter ablage liegt (Nachtrag 1 Punkt 4).
// Prüfen und Löschen laufen relativ zum einmal geöffneten Ordner (fstatat, unlinkat ohne rmdir): Ein zwischendurch
// getauschter Ordner trifft so nichts anderes (Kritik 10.12. K-6). Eine schon fehlende Datei ist kein Fehler.
func LoescheKopie(k Kopie, ablage string) error {
	if k.Pfad == "" || !filepath.IsAbs(k.Pfad) {
		return fmt.Errorf("%w: %q", ErrKopieGeaendert, k.Pfad)
	}
	if !filepath.IsAbs(ablage) { // ohne Ablage ist „nicht in der Bibliothek“ nicht prüfbar
		return fmt.Errorf("%w: Ablage %q", ErrKopieInBibliothek, ablage)
	}
	ordner, name := filepath.Split(filepath.Clean(k.Pfad))
	if unter(k.Pfad, ablage) || unter(aufgeloest(ordner), aufgeloest(ablage)) {
		return ErrKopieInBibliothek
	}
	dfd, err := unix.Open(ordner, unix.O_DIRECTORY|unix.O_RDONLY|unix.O_CLOEXEC, 0)
	if errors.Is(err, unix.ENOENT) {
		return nil
	}
	if err != nil {
		return err
	}
	defer unix.Close(dfd)
	var st unix.Stat_t
	err = unix.Fstatat(dfd, name, &st, unix.AT_SYMLINK_NOFOLLOW)
	if errors.Is(err, unix.ENOENT) {
		return nil
	}
	if err != nil {
		return err
	}
	if st.Mode&unix.S_IFMT != unix.S_IFREG || uint64(st.Dev) != k.Geraet || uint64(st.Ino) != k.Inode ||
		st.Size != k.Groesse || time.Unix(st.Mtim.Sec, st.Mtim.Nsec).UnixNano() != k.Zeit {
		return ErrKopieGeaendert
	}
	if err := unix.Unlinkat(dfd, name, 0); err != nil && !errors.Is(err, unix.ENOENT) {
		return err
	}
	return nil
}

// aufgeloest ist der Pfad mit aufgelösten Symlinks; gelingt das nicht, der bereinigte Pfad.
func aufgeloest(p string) string {
	if a, err := filepath.EvalSymlinks(p); err == nil {
		return a
	}
	return filepath.Clean(p)
}

// unter meldet, ob p gleich basis ist oder darunter liegt.
func unter(p, basis string) bool {
	r, err := filepath.Rel(filepath.Clean(basis), filepath.Clean(p))
	return err == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator))
}
