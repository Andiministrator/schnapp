// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// TestMain sperrt den Papierkorb des Datenträgers für alle Tests dieses Pakets: Sie haben kein zweites Dateisystem,
// und ein Test, der EXDEV nachbaut, legte sonst .Trash-$uid an der echten Wurzel (etwa von /tmp) an. Tests des
// Datenträger-Papierkorbs setzen mit wurzelIn eine Wurzel in ihrem eigenen Ordner.
func TestMain(m *testing.M) {
	dateisystemWurzel = func(string) (string, error) { return "", errors.New("Test: kein zweites Dateisystem") }
	os.Exit(m.Run())
}

// wurzelIn lässt die Wurzel des Dateisystems für die Dauer des Tests w sein (aufgelöst).
func wurzelIn(t *testing.T, w string) string {
	t.Helper()
	echt, err := filepath.EvalSymlinks(w)
	if err != nil {
		t.Fatal(err)
	}
	alt := dateisystemWurzel
	dateisystemWurzel = func(string) (string, error) { return echt, nil }
	t.Cleanup(func() { dateisystemWurzel = alt })
	return echt
}

// exdevImHeim lässt das Umbenennen in den Papierkorb im Heim mit EXDEV scheitern, sonst wirklich umbenennen.
func exdevImHeim(t *testing.T, b *Bibliothek) {
	t.Helper()
	ersetzeUmbenenne(t, func(von, nach string) error {
		if strings.HasPrefix(nach, b.Orte.Papierkorb+string(filepath.Separator)) {
			return &os.LinkError{Op: "rename", Old: von, New: nach, Err: syscall.EXDEV}
		}
		return os.Rename(von, nach)
	})
}

// F-1754: Liegt die Ablage auf einem anderen Dateisystem, legt InPapierkorb die Aufnahme in $topdir/.Trash-$uid, mit
// einer .trashinfo, deren Path relativ zur Wurzel steht; der Ordner entsteht mit 0700.
func TestPapierkorbDesDatentraegers(t *testing.T) {
	a := neuerBestand(t)
	exdevImHeim(t, a.b)
	wurzel := wurzelIn(t, filepath.Dir(a.b.Orte.Ablage))
	v, err := a.b.InPapierkorb(a.alt.Pfad, a.jetzt)
	if err != nil {
		t.Fatal(err)
	}
	korb := filepath.Join(wurzel, ".Trash-"+strconv.Itoa(os.Getuid()))
	if v.Papierkorb != filepath.Join(korb, "files", filepath.Base(a.alt.Pfad)) || a.dateiDa(t, a.alt) {
		t.Fatalf("Papierkorb %q, Datei noch da: %v", v.Papierkorb, a.dateiDa(t, a.alt))
	}
	if st, err := os.Lstat(korb); err != nil || st.Mode().Perm() != 0o700 {
		t.Errorf("Ordner %v, %v", st, err)
	}
	info, err := os.ReadFile(filepath.Join(korb, "info", filepath.Base(a.alt.Pfad)+".trashinfo"))
	soll := "Path=" + filepath.Base(a.b.Orte.Ablage) + "/" + a.alt.Pfad + "\n"
	if err != nil || !strings.Contains(string(info), soll) {
		t.Errorf(".trashinfo %q (Soll mit %q), %v", info, soll, err)
	}
	if n := namen(t, filepath.Join(a.b.Orte.Papierkorb, "info")); len(n) != 0 {
		t.Errorf("Reservierung im Heim liegt noch: %v", n)
	}
	// Auch das Aufräumen wirkt jetzt (vorher blieb es still).
	erg, err := a.b.Aufraeumen(a.jetzt, Voreinstellung)
	if err != nil || len(erg.Uebersprungen) != 0 {
		t.Errorf("Aufräumen: %+v, %v", erg, err)
	}
}

// Ein vorhandenes $topdir/.Trash mit Sticky-Bit gilt zuerst ($uid darin); ohne Sticky-Bit oder als Verweis nicht.
func TestPapierkorbDesDatentraegersGemeinsam(t *testing.T) {
	a := neuerBestand(t)
	exdevImHeim(t, a.b)
	wurzel := wurzelIn(t, filepath.Dir(a.b.Orte.Ablage))
	gemein := filepath.Join(wurzel, ".Trash")
	if err := os.Mkdir(gemein, 0o777); err != nil {
		t.Fatal(err)
	}
	// ohne Sticky-Bit: nicht nehmen
	v, err := a.b.InPapierkorb(a.alt.Pfad, a.jetzt)
	if err != nil || !strings.Contains(v.Papierkorb, ".Trash-") {
		t.Fatalf("ohne Sticky-Bit: %q, %v", v.Papierkorb, err)
	}
	if err := os.Chmod(gemein, 0o777|os.ModeSticky); err != nil {
		t.Fatal(err)
	}
	v, err = a.b.InPapierkorb(a.jung.Pfad, a.jetzt)
	if err != nil || v.Papierkorb != filepath.Join(gemein, strconv.Itoa(os.Getuid()), "files", filepath.Base(a.jung.Pfad)) {
		t.Fatalf("mit Sticky-Bit: %q, %v", v.Papierkorb, err)
	}
}

// Ist $topdir/.Trash-$uid ein Verweis (etwa auf einen fremden Ordner), bleibt die Aufnahme liegen: ErrAnderesDateisystem.
func TestPapierkorbDesDatentraegersVerweis(t *testing.T) {
	a := neuerBestand(t)
	exdevImHeim(t, a.b)
	wurzel := wurzelIn(t, filepath.Dir(a.b.Orte.Ablage))
	fremd := t.TempDir()
	if err := os.Symlink(fremd, filepath.Join(wurzel, ".Trash-"+strconv.Itoa(os.Getuid()))); err != nil {
		t.Fatal(err)
	}
	if _, err := a.b.InPapierkorb(a.alt.Pfad, a.jetzt); !errors.Is(err, ErrAnderesDateisystem) {
		t.Fatalf("Verweis: %v", err)
	}
	if !a.dateiDa(t, a.alt) {
		t.Error("Aufnahme verschwand")
	}
	if n := namen(t, fremd); len(n) != 0 {
		t.Errorf("in den fremden Ordner geschrieben: %v", n)
	}
}
