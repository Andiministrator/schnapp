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

// errKorbUnbrauchbar: Der Papierkorb an der Wurzel des Dateisystems ist kein eigener Ordner des Benutzers, oder die
// Wurzel lässt andere Benutzer Einträge tauschen.
var errKorbUnbrauchbar = errors.New("Papierkorb des Datenträgers nicht sicher nutzbar")

// eigeneUid ist die Benutzerkennung, der ein Papierkorb gehören muss. Eine Variable als Naht: Tests können keinen
// Ordner eines anderen Benutzers anlegen.
var eigeneUid = os.Getuid

// datentraegerKorb liefert für eine Datei auf einem anderen Dateisystem als dem Heim den Papierkorb an der Wurzel
// ihres Dateisystems nach der freedesktop-Spezifikation (ADR-0016 Nachtrag 16 Punkt 6, F-1754):
//
//  1. $topdir/.Trash/$uid, wenn $topdir/.Trash ein echter Ordner (kein Verweis) mit Sticky-Bit ist; $uid wird angelegt,
//     wenn er fehlt.
//  2. sonst $topdir/.Trash-$uid, angelegt mit 0700, wenn er fehlt.
//
// Der Papierkorb muss ein echter Ordner des Benutzers sein, den kein anderer beschreiben kann. Ist die Wurzel für
// andere beschreibbar und ohne Sticky-Bit, könnte ein anderer Benutzer den Papierkorb zwischen Prüfung und Verschieben
// gegen einen Verweis tauschen: dann gar nicht (F-1766). wurzel ist $topdir, aufgelöst.
func datentraegerKorb(datei string) (korb, wurzel string, err error) {
	ordner, err := filepath.EvalSymlinks(filepath.Dir(datei))
	if err != nil {
		return "", "", err
	}
	wurzel, err = dateisystemWurzel(ordner)
	if err != nil {
		return "", "", err
	}
	if err := tauschsicher(wurzel); err != nil {
		return "", "", err
	}
	uid := strconv.Itoa(eigeneUid())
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

// tauschsicher verlangt, dass in Ordner p kein anderer Benutzer Einträge umbenennen kann: nicht für Gruppe oder andere
// beschreibbar, oder mit Sticky-Bit (F-1766).
func tauschsicher(p string) error {
	st, err := os.Lstat(p)
	if err != nil {
		return err
	}
	if st.Mode().Perm()&0o022 != 0 && st.Mode()&os.ModeSticky == 0 {
		return fmt.Errorf("%w: Wurzel für andere beschreibbar ohne Sticky-Bit", errKorbUnbrauchbar)
	}
	return nil
}

// eigenerKorb legt den Ordner k mit 0700 an, wenn er fehlt, und verlangt einen echten eigenen Ordner (korbOrdnerSicher).
func eigenerKorb(k string) error {
	if err := os.Mkdir(k, rechteOrdner); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	return korbOrdnerSicher(k)
}

// korbOrdnerSicher verlangt, dass k ein echter Ordner (kein Verweis) des Benutzers ist, den weder Gruppe noch andere
// beschreiben können (F-1766: auch ein vorhandener Ordner).
func korbOrdnerSicher(k string) error {
	st, err := os.Lstat(k)
	if err != nil {
		return err
	}
	sys, ok := st.Sys().(*syscall.Stat_t)
	switch {
	case !st.IsDir() || !ok:
		return fmt.Errorf("%w: %s kein Ordner", errKorbUnbrauchbar, filepath.Base(k))
	case int(sys.Uid) != eigeneUid():
		return fmt.Errorf("%w: %s gehört einem anderen Benutzer", errKorbUnbrauchbar, filepath.Base(k))
	case st.Mode().Perm()&0o022 != 0:
		return fmt.Errorf("%w: %s für andere beschreibbar", errKorbUnbrauchbar, filepath.Base(k))
	}
	return nil
}

// dateisystemWurzel ist der oberste Ordner über p (p aufgelöst) auf demselben Gerät, also der Einhängepunkt seines
// Dateisystems. Eine Variable als Naht: Tests haben kein zweites Dateisystem (TestMain sperrt sie,
// TestDateisystemWurzelEchtesGeraet prüft die echte).
var dateisystemWurzel = echteDateisystemWurzel

func echteDateisystemWurzel(p string) (string, error) {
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
