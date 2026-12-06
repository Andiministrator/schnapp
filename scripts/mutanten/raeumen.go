// SPDX-License-Identifier: GPL-3.0-or-later

package main

// Laufordner aufräumen: Jeder Lauf kopiert den Baum nach tmp/mutanten/lauf-<Zeit>-<Zufall>; bis 06.12.2026 blieben sie
// liegen (rund 70 MB je Lauf, 8 GB nach einem Sprint). Ein Lauf ohne Beanstandung entfernt jetzt seinen Ordner, und
// -raeumen entfernt alte. Gelöscht wird nur nach den Prüfungen in laufOrdnerSicher (CLAUDE.md, Löschen in Skripten:
// Ziel gegen ein festes Präfix prüfen, keine Verweise, nie eine leere Pfadvariable).

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// raeumAlter: -raeumen entfernt nur Laufordner, die älter sind (ein laufender Lauf ist jünger); -raeumalter setzt es,
// nie unter raeumMin.
const (
	raeumAlter = 12 * time.Hour
	raeumMin   = 10 * time.Minute
)

// laufName ist der Name eines Laufordners, wie neuerLaufordner ihn anlegt.
var laufName = regexp.MustCompile(`^lauf-[0-9]{8}-[0-9]{6}-[0-9]+$`)

// modulZeile kennzeichnet die Wurzel des Repos.
const modulZeile = "module github.com/Andiministrator/schnapp\n"

// laufOrdnerSicher prüft, ob pfad ein Laufordner unter <wurzel>/tmp/mutanten ist, der gelöscht werden darf: Wurzel
// nicht leer und mit dem go.mod des Repos, tmp und tmp/mutanten keine Verweise, pfad direkt darunter, Name nach
// laufName, selbst ein Ordner und kein Verweis.
func laufOrdnerSicher(wurzel, pfad string) error {
	if wurzel == "" || pfad == "" || !filepath.IsAbs(wurzel) || !filepath.IsAbs(pfad) {
		return errors.New("Pfad leer oder nicht absolut")
	}
	wurzel, pfad = filepath.Clean(wurzel), filepath.Clean(pfad)
	if wurzel == "/" {
		return errors.New("Wurzel ist /")
	}
	mod, err := os.ReadFile(filepath.Join(wurzel, "go.mod"))
	if err != nil || !strings.HasPrefix(string(mod), modulZeile) {
		return fmt.Errorf("%s ist nicht die Wurzel des Repos", wurzel)
	}
	eltern := filepath.Join(wurzel, "tmp", "mutanten")
	for _, p := range []string{filepath.Join(wurzel, "tmp"), eltern, pfad} {
		fi, err := os.Lstat(p)
		if err != nil {
			return err
		}
		if fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir() {
			return fmt.Errorf("%s ist kein Ordner (oder ein Verweis)", p)
		}
	}
	if filepath.Dir(pfad) != eltern || !laufName.MatchString(filepath.Base(pfad)) {
		return fmt.Errorf("%s ist kein Laufordner unter %s", pfad, eltern)
	}
	return nil
}

// entferneLauf entfernt einen Laufordner nach der Prüfung; Fehler stehen in aus, der Lauf bleibt dann liegen.
func entferneLauf(wurzel, pfad string, aus io.Writer) bool {
	if err := laufOrdnerSicher(wurzel, pfad); err != nil {
		fmt.Fprintln(aus, "Laufordner bleibt:", err)
		return false
	}
	if err := os.RemoveAll(pfad); err != nil {
		fmt.Fprintln(aus, "Laufordner bleibt:", err)
		return false
	}
	return true
}

// raeumeAlte entfernt Laufordner älter als alter (mit trocken nur auflisten). Rückgabe: Exit-Code.
func raeumeAlte(wurzel string, trocken bool, jetzt time.Time, alter time.Duration, aus io.Writer) int {
	eltern := filepath.Join(wurzel, "tmp", "mutanten")
	eintraege, err := os.ReadDir(eltern)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(aus, "Keine Laufordner.")
		return 0
	}
	if err != nil {
		fmt.Fprintln(aus, "Fehler:", err)
		return 2
	}
	n, fehler := 0, 0
	for _, e := range eintraege {
		if !laufName.MatchString(e.Name()) {
			continue
		}
		info, err := e.Info()
		if err != nil || jetzt.Sub(info.ModTime()) < alter {
			continue
		}
		pfad := filepath.Join(eltern, e.Name())
		if trocken {
			if err := laufOrdnerSicher(wurzel, pfad); err != nil {
				fmt.Fprintln(aus, "bliebe:", err)
				fehler++
				continue
			}
			fmt.Fprintln(aus, "entfiele:", pfad)
			n++
			continue
		}
		if entferneLauf(wurzel, pfad, aus) {
			fmt.Fprintln(aus, "entfernt:", pfad)
			n++
		} else {
			fehler++
		}
	}
	fmt.Fprintf(aus, "%d Laufordner %s, %d nicht.\n", n, map[bool]string{true: "entfielen", false: "entfernt"}[trocken], fehler)
	if fehler > 0 {
		return 1
	}
	return 0
}
