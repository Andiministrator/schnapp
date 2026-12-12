// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
)

// errKorbUnbrauchbar: Der Papierkorb an der Wurzel des Dateisystems ist kein eigener Ordner des Benutzers.
var errKorbUnbrauchbar = errors.New("Papierkorb des Datenträgers kein eigener Ordner")

// datentraegerKorb liefert für eine Datei auf einem anderen Dateisystem als dem Heim den Papierkorb an der Wurzel
// ihres Dateisystems nach der freedesktop-Spezifikation (ADR-0016 Nachtrag 16 Punkt 6, F-1754):
//
//  1. $topdir/.Trash/$uid, wenn $topdir/.Trash ein echter Ordner (kein Verweis) mit Sticky-Bit ist; $uid wird angelegt,
//     wenn er fehlt.
//  2. sonst $topdir/.Trash-$uid, angelegt mit 0700, wenn er fehlt.
//
// Der Papierkorb muss ein echter Ordner des Benutzers sein, kein Verweis. wurzel ist $topdir, aufgelöst.
func datentraegerKorb(datei string) (korb, wurzel string, err error) {
	ordner, err := filepath.EvalSymlinks(filepath.Dir(datei))
	if err != nil {
		return "", "", err
	}
	wurzel, err = dateisystemWurzel(ordner)
	if err != nil {
		return "", "", err
	}
	uid := strconv.Itoa(os.Getuid())
	gemein := filepath.Join(wurzel, ".Trash")
	if st, err := os.Lstat(gemein); err == nil && st.IsDir() && st.Mode()&os.ModeSticky != 0 {
		k := filepath.Join(gemein, uid)
		if eigenerKorb(k) == nil {
			return k, wurzel, nil
		}
	}
	k := filepath.Join(wurzel, ".Trash-"+uid)
	if err := eigenerKorb(k); err != nil {
		return "", "", err
	}
	return k, wurzel, nil
}

// eigenerKorb legt den Ordner k mit 0700 an, wenn er fehlt, und verlangt einen echten Ordner des Benutzers.
func eigenerKorb(k string) error {
	if err := os.Mkdir(k, rechteOrdner); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	st, err := os.Lstat(k)
	if err != nil {
		return err
	}
	sys, ok := st.Sys().(*syscall.Stat_t)
	if !st.IsDir() || !ok || int(sys.Uid) != os.Getuid() {
		return fmt.Errorf("%w: %s", errKorbUnbrauchbar, filepath.Base(k))
	}
	return nil
}

// dateisystemWurzel ist der oberste Ordner über p (p aufgelöst) auf demselben Gerät, also der Einhängepunkt seines
// Dateisystems. Eine Variable als Naht: Tests haben kein zweites Dateisystem.
var dateisystemWurzel = func(p string) (string, error) {
	st, err := os.Stat(p)
	if err != nil {
		return "", err
	}
	geraet := st.Sys().(*syscall.Stat_t).Dev
	for {
		oben := filepath.Dir(p)
		if oben == p {
			return p, nil
		}
		so, err := os.Stat(oben)
		if err != nil || so.Sys().(*syscall.Stat_t).Dev != geraet {
			return p, nil
		}
		p = oben
	}
}
