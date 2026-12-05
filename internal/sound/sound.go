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
	suche = exec.LookPath
	// starte startet prog abgelöst und liefert eine Funktion, die auf sein Ende wartet (in einer Goroutine gerufen:
	// so bleibt kein Zombie, Kritik #458 B-3).
	starte = func(prog string, args ...string) (func() error, error) {
		c := exec.Command(prog, args...)
		c.Dir = "/" // hält kein Arbeitsverzeichnis fest
		c.Env = ohneWaylandSocket(os.Environ())
		c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // eigene Sitzung: läuft zu Ende, auch wenn Schnapp endet
		if err := c.Start(); err != nil {
			return nil, err
		}
		return c.Wait, nil
	}
	datenOrdner = xdgDatenOrdner
	gibt        = func(pfad string) bool {
		fi, err := os.Stat(pfad)
		return err == nil && fi.Mode().IsRegular()
	}
	// imHintergrund führt f nebenläufig aus; Tests machen es synchron.
	imHintergrund = func(f func()) { go f() }
)

// ohneWaylandSocket streicht WAYLAND_SOCKET: Ein geerbter Deskriptor gehört Schnapp, nicht dem Kind (canberra-gtk-play
// ist ein GTK-Programm, Kritik #458 B-5).
func ohneWaylandSocket(env []string) []string {
	r := make([]string, 0, len(env))
	for _, e := range env {
		if !strings.HasPrefix(e, "WAYLAND_SOCKET=") {
			r = append(r, e)
		}
	}
	return r
}

// Spiele startet das Auslösegeräusch und kehrt sofort zurück. Zurück kommt das gestartete Programm (für das
// Protokoll) oder ErrKeinWeg. Startet canberra-gtk-play, entscheidet es allein: Sein Fehlerende heißt auch
// „Ereignisklänge abgeschaltet“, ein Rückfall auf die Datei überginge diese Wahl (Sitzungs-Kritik B-1, ADR-0066
// Nachtrag 2). Die Datei mit pw-play/paplay gilt nur, wenn canberra fehlt oder nicht startet.
func Spiele() (string, error) {
	if p, err := suche("canberra-gtk-play"); err == nil {
		if warte, err := starte(p, "-i", Ereignis, "-d", "Schnapp"); err == nil {
			imHintergrund(func() { _ = warte() }) // abholen: kein Zombie
			return p, nil
		}
	}
	return spieleDatei()
}

// spieleDatei spielt die Datei des Themas mit pw-play, sonst paplay.
func spieleDatei() (string, error) {
	datei := Datei()
	if datei == "" {
		return "", ErrKeinWeg
	}
	for _, name := range []string{"pw-play", "paplay"} {
		p, err := suche(name)
		if err != nil {
			continue
		}
		if warte, err := starte(p, datei); err == nil {
			imHintergrund(func() { _ = warte() })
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
		// ReadDir statt Glob: [, ? und * im Ordnernamen sind kein Muster (Kritik #458 B-6); Reihenfolge alphabetisch.
		themen, _ := os.ReadDir(filepath.Join(o, "sounds"))
		for _, t := range themen {
			if d := imThema(filepath.Join(o, "sounds", t.Name())); d != "" {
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
