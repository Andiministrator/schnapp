// SPDX-License-Identifier: GPL-3.0-or-later

// Package sound spielt das Auslösegeräusch einer Aufnahme (ADR-0066) über ein vorhandenes Programm des Desktops: ohne
// cgo und ohne Fremdpaket. Fehlt alles, bleibt es still.
package sound

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// Ereignis ist der Name des Geräuschs in der freedesktop-Klangbenennung.
const Ereignis = "camera-shutter"

// endungen sind die Dateiendungen, nach denen im Klangthema gesucht wird (Vorrang wie in der Spezifikation).
var endungen = []string{".oga", ".ogg", ".wav"}

// ErrKeinWeg: weder canberra-gtk-play noch eine Klangdatei mit pw-play oder paplay.
var ErrKeinWeg = errors.New("sound: no sound player or sound file")

// Nähte für Tests.
var (
	suche  = exec.LookPath
	starte = func(prog string, args ...string) error {
		c := exec.Command(prog, args...)
		c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // abgelöst: läuft zu Ende, auch wenn Schnapp endet
		if err := c.Start(); err != nil {
			return err
		}
		return c.Process.Release()
	}
	datenOrdner = xdgDatenOrdner
	gibt        = func(pfad string) bool {
		fi, err := os.Stat(pfad)
		return err == nil && fi.Mode().IsRegular()
	}
)

// Spiele startet das Auslösegeräusch und kehrt sofort zurück. Zurück kommt das gestartete Programm (für das
// Protokoll) oder ErrKeinWeg.
func Spiele() (string, error) {
	if p, err := suche("canberra-gtk-play"); err == nil {
		if starte(p, "-i", Ereignis, "-d", "Schnapp") == nil {
			return p, nil
		}
	}
	datei := Datei()
	if datei == "" {
		return "", ErrKeinWeg
	}
	for _, name := range []string{"pw-play", "paplay"} {
		if p, err := suche(name); err == nil && starte(p, datei) == nil {
			return p + " " + datei, nil
		}
	}
	return "", ErrKeinWeg
}

// Datei sucht camera-shutter in den Klangthemen der XDG-Datenordner: zuerst im Thema freedesktop, dann in jedem
// anderen (alphabetisch). Leer, wenn es keine gibt.
func Datei() string {
	ordner := datenOrdner()
	for _, o := range ordner {
		if d := imThema(filepath.Join(o, "sounds", "freedesktop")); d != "" {
			return d
		}
	}
	for _, o := range ordner {
		themen, _ := filepath.Glob(filepath.Join(o, "sounds", "*"))
		for _, t := range themen {
			if d := imThema(t); d != "" {
				return d
			}
		}
	}
	return ""
}

func imThema(thema string) string {
	for _, e := range endungen {
		if p := filepath.Join(thema, "stereo", Ereignis+e); gibt(p) {
			return p
		}
	}
	return ""
}

// xdgDatenOrdner sind $XDG_DATA_HOME (Voreinstellung ~/.local/share) und $XDG_DATA_DIRS (Voreinstellung
// /usr/local/share:/usr/share), nur absolute Pfade.
func xdgDatenOrdner() []string {
	var r []string
	heim := os.Getenv("XDG_DATA_HOME")
	if heim == "" {
		if h, err := os.UserHomeDir(); err == nil {
			heim = filepath.Join(h, ".local", "share")
		}
	}
	dirs := os.Getenv("XDG_DATA_DIRS")
	if dirs == "" {
		dirs = "/usr/local/share:/usr/share"
	}
	for _, o := range append([]string{heim}, strings.Split(dirs, ":")...) {
		if filepath.IsAbs(o) {
			r = append(r, o)
		}
	}
	return r
}
