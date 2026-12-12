// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// ErrKorbUnsicher: Der Papierkorb an der Wurzel des Dateisystems ist kein eigener Ordner des Benutzers, oder die
// Wurzel lässt andere Benutzer Einträge tauschen.
var ErrKorbUnsicher = errors.New("library: Papierkorb des Datenträgers für andere beschreibbar oder nicht eigen")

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
	if st, err := os.Lstat(gemein); err == nil && st.IsDir() && st.Mode()&os.ModeSticky != 0 && vertraut(st) {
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
	if st.Mode().Perm()&0o022 == 0 {
		return nil
	}
	// In einem Sticky-Ordner darf auch sein Besitzer fremde Einträge umbenennen (F-1769): nur root oder der Benutzer.
	if st.Mode()&os.ModeSticky == 0 || !vertraut(st) {
		return fmt.Errorf("%w: Wurzel für andere beschreibbar", ErrKorbUnsicher)
	}
	return nil
}

// vertraut meldet, ob der Ordner root oder dem Benutzer gehört: Nur dann kann sein Besitzer keine fremden Einträge
// gegen den Willen des Benutzers tauschen (F-1769).
func vertraut(st os.FileInfo) bool {
	sys, ok := st.Sys().(*syscall.Stat_t)
	return ok && vertrauterBesitzer(int(sys.Uid))
}

// vertrauterBesitzer: root oder der Benutzer. Eine Variable als Naht: Tests können keinen Ordner eines Fremden anlegen.
var vertrauterBesitzer = func(uid int) bool { return uid == 0 || uid == eigeneUid() }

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
		return fmt.Errorf("%w: %s kein Ordner", ErrKorbUnsicher, filepath.Base(k))
	case int(sys.Uid) != eigeneUid():
		return fmt.Errorf("%w: %s gehört einem anderen Benutzer", ErrKorbUnsicher, filepath.Base(k))
	case st.Mode().Perm()&0o022 != 0:
		return fmt.Errorf("%w: %s für andere beschreibbar", ErrKorbUnsicher, filepath.Base(k))
	}
	return nil
}

// dateisystemWurzel ist der oberste Ordner über p (p aufgelöst) auf demselben Gerät, also der Einhängepunkt seines
// Dateisystems. Eine Variable als Naht: Tests haben kein zweites Dateisystem (TestMain sperrt sie,
// TestDateisystemWurzelEchtesGeraet prüft die echte).
var dateisystemWurzel = echteDateisystemWurzel

func echteDateisystemWurzel(p string) (string, error) {
	return wurzelNachGeraet(p, func(q string) (uint64, error) {
		st, err := os.Stat(q)
		if err != nil {
			return 0, err
		}
		return uint64(st.Sys().(*syscall.Stat_t).Dev), nil
	})
}

// wurzelNachGeraet steigt von p auf, solange der Elternordner auf demselben Gerät liegt. geraet ist die Naht für den
// Test mit erfundenen Geräten: Im Runner der CI liegt das temporäre Verzeichnis oft auf dem Gerät von /, dann zeigt die
// echte Suche keinen Gerätewechsel (Mutant ablage-muster/AM-V10 überlebte so im Lauf 48977538649).
func wurzelNachGeraet(p string, geraet func(string) (uint64, error)) (string, error) {
	eigenes, err := geraet(p)
	if err != nil {
		return "", err
	}
	for {
		oben := filepath.Dir(p)
		if oben == p {
			return p, nil
		}
		g, err := geraet(oben)
		if err != nil || g != eigenes {
			return p, nil
		}
		p = oben
	}
}

// datentraegerFehler macht aus einem Fehler des Datenträger-Papierkorbs den Fehler nach außen: ErrKorbUnsicher bleibt
// erkennbar (die Oberfläche nennt den Grund, F-1770), alles andere ist ErrAnderesDateisystem ohne Zusatz, denn die
// Oberfläche hängt den Text hinter einem Fehlerwert an (keine Pfade, keine deutschen Innentexte).
func datentraegerFehler(err error) error {
	switch {
	case errors.Is(err, ErrKorbUnsicher):
		return errKorbUnsicherAussen
	case errors.Is(err, fs.ErrPermission), errors.Is(err, syscall.EROFS):
		return errKorbNichtAnlegbarAussen // kein Schreibrecht an der Wurzel oder nur lesbar (F-1777)
	}
	// Ein Systemfehler (kein Platz, Ordner weg, Ein-/Ausgabefehler) bleibt dieser Fehler, nur ohne Pfad: Die Oberfläche
	// nennt ihn dann selbst (F-1784).
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return &fs.PathError{Op: pe.Op, Err: pe.Err}
	}
	var le *os.LinkError
	if errors.As(err, &le) {
		return &os.LinkError{Op: le.Op, Err: le.Err}
	}
	return ErrAnderesDateisystem
}

// ErrKorbNichtAnlegbar: An der Wurzel des Datenträgers lässt sich kein Papierkorb anlegen (kein Schreibrecht, nur
// lesbar eingehängt; F-1777).
var ErrKorbNichtAnlegbar = errors.New("library: Papierkorb des Datenträgers nicht anlegbar")

var (
	errKorbUnsicherAussen      = fmt.Errorf("%w: %w", ErrAnderesDateisystem, ErrKorbUnsicher)
	errKorbNichtAnlegbarAussen = fmt.Errorf("%w: %w", ErrAnderesDateisystem, ErrKorbNichtAnlegbar)
)

// istPapierkorbOrdner meldet, ob ein Ordner der Papierkorb eines Datenträgers ist ($topdir/.Trash oder .Trash-$uid).
// Liegt die Ablage an der Wurzel ihres Dateisystems, liegt er in ihr; die Durchläufe der Bibliothek übergehen ihn, sonst
// kämen weggeworfene Aufnahmen beim nächsten Abgleich zurück (F-1786). Eigene Aufnahmen liegen nie in einem Ordner,
// der mit „.“ beginnt (Muster, ADR-0016 Nachtrag 13 Punkt 3).
func istPapierkorbOrdner(name string) bool {
	return name == ".Trash" || strings.HasPrefix(name, ".Trash-")
}
