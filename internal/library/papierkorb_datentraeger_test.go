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
	flatpakInfo = filepath.Join(os.TempDir(), "schnapp-test-keine-flatpak-info") // Tests in einer Sandbox lesen sonst die echte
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
	// Eine gewöhnliche Datei (0600, eigene) an seiner Stelle ist auch kein Papierkorb: Das fängt nur die Ordnerprüfung.
	korb := filepath.Join(wurzel, ".Trash-"+strconv.Itoa(os.Getuid()))
	if err := os.Remove(korb); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(korb, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := a.b.InPapierkorb(a.alt.Pfad, a.jetzt); !errors.Is(err, ErrAnderesDateisystem) || !a.dateiDa(t, a.alt) {
		t.Fatalf("Datei statt Ordner: %v", err)
	}
}

// F-1763: Die echte Wurzelsuche (ohne Naht) liefert einen Vorfahren auf demselben Gerät, über dem das Gerät wechselt
// oder nichts mehr kommt.
func TestDateisystemWurzelEchtesGeraet(t *testing.T) {
	ordner, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	w, err := echteDateisystemWurzel(ordner)
	if err != nil {
		t.Fatal(err)
	}
	geraet := func(p string) uint64 {
		st, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		return uint64(st.Sys().(*syscall.Stat_t).Dev)
	}
	if r, err := filepath.Rel(w, ordner); err != nil || strings.HasPrefix(r, "..") {
		t.Fatalf("Wurzel %q liegt nicht über %q", w, ordner)
	}
	if geraet(w) != geraet(ordner) {
		t.Errorf("Wurzel %q auf anderem Gerät als %q", w, ordner)
	}
	if oben := filepath.Dir(w); oben != w && geraet(oben) == geraet(w) {
		t.Errorf("über der Wurzel %q liegt %q noch auf demselben Gerät", w, oben)
	}
	if w != ordner {
		// Ein Ordner darunter hat dieselbe Wurzel.
		if w2, _ := echteDateisystemWurzel(filepath.Dir(ordner)); w2 != w {
			t.Errorf("Wurzel des Elternordners %q, Soll %q", w2, w)
		}
	}
}

// F-1763: Die Suche hört am ersten Gerätewechsel auf, auch wenn weiter oben wieder das eigene Gerät kommt, und ein
// Fehler am Elternordner beendet sie ebenso. Erfundene Geräte, weil der Runner der CI oft keinen Wechsel zwischen dem
// temporären Verzeichnis und / hat (Mutant AM-V10, Lauf 48977538649).
func TestWurzelNachGeraetErfunden(t *testing.T) {
	geraete := map[string]uint64{
		"/":                 1,
		"/mnt":              1,
		"/mnt/platte":       2,
		"/mnt/platte/a":     2,
		"/mnt/platte/a/b":   2,
		"/mnt/platte/a/b/c": 3,
		"/x":                5,
		"/x/y":              1, // wieder das Gerät von /: die Suche bleibt trotzdem hier
	}
	geraet := func(p string) (uint64, error) {
		if g, ok := geraete[p]; ok {
			return g, nil
		}
		return 0, os.ErrPermission
	}
	for _, f := range []struct{ von, soll string }{
		{"/mnt/platte/a/b", "/mnt/platte"},
		{"/mnt/platte", "/mnt/platte"},
		{"/mnt/platte/a/b/c", "/mnt/platte/a/b/c"},
		{"/mnt", "/"},
		{"/x/y", "/x/y"},
	} {
		if w, err := wurzelNachGeraet(f.von, geraet); err != nil || w != f.soll {
			t.Errorf("Wurzel von %s = %q, %v; Soll %s", f.von, w, err, f.soll)
		}
	}
	// Ein unlesbarer Elternordner beendet die Suche dort.
	delete(geraete, "/mnt/platte")
	if w, err := wurzelNachGeraet("/mnt/platte/a/b", geraet); err != nil || w != "/mnt/platte/a" {
		t.Errorf("unlesbarer Elternordner: %q, %v", w, err)
	}
	if _, err := wurzelNachGeraet("/fehlt", geraet); err == nil {
		t.Error("unlesbarer Ausgangsordner ohne Fehler")
	}
}

// F-1763: Gehört der Papierkorb einem anderen Benutzer, bleibt die Aufnahme liegen.
func TestPapierkorbDesDatentraegersFremderBesitzer(t *testing.T) {
	a := neuerBestand(t)
	exdevImHeim(t, a.b)
	wurzelIn(t, filepath.Dir(a.b.Orte.Ablage))
	alt := eigeneUid
	eigeneUid = func() int { return alt() + 1 } // der Ordner, den Schnapp anlegt, gehört dann „einem anderen“
	t.Cleanup(func() { eigeneUid = alt })
	if _, err := a.b.InPapierkorb(a.alt.Pfad, a.jetzt); !errors.Is(err, ErrAnderesDateisystem) || !a.dateiDa(t, a.alt) {
		t.Fatalf("fremder Besitzer: %v, Datei da %v", err, a.dateiDa(t, a.alt))
	}
}

// F-1763: Liegt die Datei nicht unter der gemeldeten Wurzel, entsteht keine .trashinfo mit „../“.
func TestPapierkorbDesDatentraegersNichtUnterWurzel(t *testing.T) {
	a := neuerBestand(t)
	exdevImHeim(t, a.b)
	fremd := wurzelIn(t, t.TempDir())
	if _, err := a.b.InPapierkorb(a.alt.Pfad, a.jetzt); !errors.Is(err, ErrAnderesDateisystem) || !a.dateiDa(t, a.alt) {
		t.Fatalf("nicht unter der Wurzel: %v", err)
	}
	if n := namen(t, filepath.Join(fremd, ".Trash-"+strconv.Itoa(os.Getuid()), "info")); len(n) != 0 {
		t.Errorf("Reservierung liegt noch: %v", n)
	}
}

// F-1766: Eine Wurzel, die andere beschreiben können, ohne Sticky-Bit, nimmt Schnapp nicht; mit Sticky-Bit schon. Ein
// vorhandener Papierkorb, den andere beschreiben können, oder ein Verweis als files gilt nicht.
func TestPapierkorbDesDatentraegersTauschsicher(t *testing.T) {
	a := neuerBestand(t)
	exdevImHeim(t, a.b)
	wurzel := wurzelIn(t, filepath.Dir(a.b.Orte.Ablage))
	st, err := os.Stat(wurzel)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(wurzel, st.Mode()) })
	if err := os.Chmod(wurzel, 0o777); err != nil {
		t.Fatal(err)
	}
	if _, err := a.b.InPapierkorb(a.alt.Pfad, a.jetzt); !errors.Is(err, ErrAnderesDateisystem) {
		t.Fatalf("offene Wurzel: %v", err)
	}
	if err := os.Chmod(wurzel, 0o777|os.ModeSticky); err != nil {
		t.Fatal(err)
	}
	if _, err := a.b.InPapierkorb(a.alt.Pfad, a.jetzt); err != nil {
		t.Fatalf("Wurzel mit Sticky-Bit: %v", err)
	}
	korb := filepath.Join(wurzel, ".Trash-"+strconv.Itoa(os.Getuid()))
	if err := os.Chmod(korb, 0o777); err != nil {
		t.Fatal(err)
	}
	if _, err := a.b.InPapierkorb(a.jung.Pfad, a.jetzt); !errors.Is(err, ErrAnderesDateisystem) || !a.dateiDa(t, a.jung) {
		t.Fatalf("Papierkorb 0777: %v", err)
	}
	if err := os.Chmod(korb, 0o700); err != nil {
		t.Fatal(err)
	}
	dateien := filepath.Join(korb, "files")
	if err := os.Rename(dateien, filepath.Join(korb, "files-alt")); err != nil {
		t.Fatal(err)
	}
	fremd := t.TempDir()
	if err := os.Symlink(fremd, dateien); err != nil {
		t.Fatal(err)
	}
	if _, err := a.b.InPapierkorb(a.jung.Pfad, a.jetzt); !errors.Is(err, ErrAnderesDateisystem) || !a.dateiDa(t, a.jung) {
		t.Fatalf("files als Verweis: %v", err)
	}
	if n := namen(t, fremd); len(n) != 0 {
		t.Errorf("durch den Verweis geschrieben: %v", n)
	}
}

// F-1773: Auch Schreibrecht nur für die Gruppe macht Wurzel und Papierkorb unsicher; der Fehler nennt ErrKorbUnsicher.
func TestPapierkorbDesDatentraegersGruppe(t *testing.T) {
	a := neuerBestand(t)
	exdevImHeim(t, a.b)
	wurzel := wurzelIn(t, filepath.Dir(a.b.Orte.Ablage))
	st, err := os.Stat(wurzel)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(wurzel, st.Mode()) })
	if err := os.Chmod(wurzel, 0o770); err != nil {
		t.Fatal(err)
	}
	if _, err := a.b.InPapierkorb(a.alt.Pfad, a.jetzt); !errors.Is(err, ErrAnderesDateisystem) || !errors.Is(err, ErrKorbUnsicher) {
		t.Fatalf("Wurzel 0770: %v", err)
	}
	if err := os.Chmod(wurzel, 0o750); err != nil {
		t.Fatal(err)
	}
	korb := filepath.Join(wurzel, ".Trash-"+strconv.Itoa(os.Getuid()))
	if err := os.Mkdir(korb, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(korb, 0o770); err != nil {
		t.Fatal(err)
	}
	if _, err := a.b.InPapierkorb(a.alt.Pfad, a.jetzt); !errors.Is(err, ErrKorbUnsicher) || !a.dateiDa(t, a.alt) {
		t.Fatalf("Papierkorb 0770: %v", err)
	}
	if err := os.Chmod(korb, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := a.b.InPapierkorb(a.alt.Pfad, a.jetzt); err != nil {
		t.Fatalf("Wurzel 0750, Papierkorb 0700: %v", err)
	}
}

// F-1769: Gehört eine Sticky-Wurzel oder $topdir/.Trash weder root noch dem Benutzer, könnte ihr Besitzer Einträge
// tauschen: Die Wurzel gilt dann nicht, .Trash wird übergangen (dann .Trash-$uid).
func TestPapierkorbDesDatentraegersFremderStickyBesitzer(t *testing.T) {
	a := neuerBestand(t)
	exdevImHeim(t, a.b)
	wurzel := wurzelIn(t, filepath.Dir(a.b.Orte.Ablage))
	alt := vertrauterBesitzer
	vertrauterBesitzer = func(int) bool { return false } // jeder Besitzer gilt als fremd
	t.Cleanup(func() { vertrauterBesitzer = alt })
	gemein := filepath.Join(wurzel, ".Trash")
	if err := os.Mkdir(gemein, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(gemein, 0o777|os.ModeSticky); err != nil {
		t.Fatal(err)
	}
	v, err := a.b.InPapierkorb(a.alt.Pfad, a.jetzt)
	if err != nil || !strings.Contains(v.Papierkorb, ".Trash-") {
		t.Fatalf(".Trash eines Fremden: %q, %v", v.Papierkorb, err)
	}
	st, err := os.Stat(wurzel)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(wurzel, st.Mode()) })
	if err := os.Chmod(wurzel, 0o777|os.ModeSticky); err != nil {
		t.Fatal(err)
	}
	if _, err := a.b.InPapierkorb(a.jung.Pfad, a.jetzt); !errors.Is(err, ErrKorbUnsicher) || !a.dateiDa(t, a.jung) {
		t.Fatalf("Sticky-Wurzel eines Fremden: %v", err)
	}
	vertrauterBesitzer = alt
	if _, err := a.b.InPapierkorb(a.jung.Pfad, a.jetzt); err != nil {
		t.Fatalf("Sticky-Wurzel des Benutzers: %v", err)
	}
}

// F-1777, F-1779: Darf der Benutzer an der Wurzel nichts anlegen, heißt der Fehler ErrKorbNichtAnlegbar (nicht nur
// „another file system“); nach außen trägt kein Fehler einen Pfad oder deutschen Innentext über die Fehlerwerte hinaus.
func TestPapierkorbDesDatentraegersNichtAnlegbar(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root darf überall anlegen")
	}
	a := neuerBestand(t)
	exdevImHeim(t, a.b)
	wurzel := wurzelIn(t, filepath.Dir(a.b.Orte.Ablage))
	st, err := os.Stat(wurzel)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(wurzel, st.Mode()) })
	if err := os.Chmod(wurzel, 0o555); err != nil {
		t.Fatal(err)
	}
	_, err = a.b.InPapierkorb(a.alt.Pfad, a.jetzt)
	if !errors.Is(err, ErrAnderesDateisystem) || !errors.Is(err, ErrKorbNichtAnlegbar) || !a.dateiDa(t, a.alt) {
		t.Fatalf("Wurzel 0555: %v", err)
	}
	erlaubt := strings.Join([]string{ErrAnderesDateisystem.Error(), ErrKorbNichtAnlegbar.Error()}, ": ")
	if !strings.HasSuffix(err.Error(), erlaubt) || strings.Contains(err.Error(), wurzel) {
		t.Errorf("Fehlertext %q trägt mehr als die Fehlerwerte", err.Error())
	}
	// Ein unsicherer Papierkorb ebenso nur mit Fehlerwerten.
	if err := os.Chmod(wurzel, 0o777); err != nil {
		t.Fatal(err)
	}
	_, err = a.b.InPapierkorb(a.alt.Pfad, a.jetzt)
	if !errors.Is(err, ErrKorbUnsicher) || strings.Contains(err.Error(), wurzel) || strings.Contains(err.Error(), "Wurzel") {
		t.Errorf("unsicher: %q", err)
	}
}

// F-1784: Ein Systemfehler beim Anlegen des Datenträger-Papierkorbs bleibt dieser Fehler (kein „another file system“),
// trägt aber keinen Pfad.
func TestDatentraegerFehlerSystemfehlerOhnePfad(t *testing.T) {
	err := datentraegerFehler(&os.PathError{Op: "mkdir", Path: "/geheim/.Trash-1000", Err: syscall.ENOSPC})
	if !errors.Is(err, syscall.ENOSPC) || errors.Is(err, ErrAnderesDateisystem) || strings.Contains(err.Error(), "geheim") {
		t.Errorf("ENOSPC: %v", err)
	}
	err = datentraegerFehler(&os.LinkError{Op: "rename", Old: "/geheim/a", New: "/geheim/b", Err: syscall.EIO})
	if !errors.Is(err, syscall.EIO) || strings.Contains(err.Error(), "geheim") {
		t.Errorf("EIO: %v", err)
	}
	if err := datentraegerFehler(errors.New("sonst")); err != ErrAnderesDateisystem {
		t.Errorf("sonst: %v", err)
	}
}

// F-1786: Ist die Ablage selbst die Wurzel ihres Dateisystems, liegt der Papierkorb in ihr. Abgleich und Neuaufbau
// übergehen ihn: Eine weggeworfene Aufnahme kommt nicht zurück in die Bibliothek.
func TestPapierkorbInDerAblageBleibtDraussen(t *testing.T) {
	a := neuerBestand(t)
	exdevImHeim(t, a.b)
	wurzelIn(t, a.b.Orte.Ablage)
	v, err := a.b.InPapierkorb(a.alt.Pfad, a.jetzt)
	if err != nil || !strings.Contains(v.Papierkorb, ".Trash-") {
		t.Fatalf("InPapierkorb: %+v, %v", v, err)
	}
	if _, err := a.b.Abgleich(); err != nil {
		t.Fatal(err)
	}
	for _, p := range a.indexPfade(t) {
		if strings.Contains(p, ".Trash") {
			t.Errorf("Abgleich trug den Papierkorb ein: %s", p)
		}
	}
	if _, err := a.b.Neuaufbau(); err != nil {
		t.Fatal(err)
	}
	for _, p := range a.indexPfade(t) {
		if strings.Contains(p, ".Trash") {
			t.Errorf("Neuaufbau trug den Papierkorb ein: %s", p)
		}
	}
}

// F-1786: Im Flatpak gibt es keinen Datenträger-Papierkorb (Freigaben sind eigene Einhängungen): Die Aufnahme bleibt
// liegen, nichts wird an der Wurzel angelegt.
func TestPapierkorbDesDatentraegersNichtImFlatpak(t *testing.T) {
	a := neuerBestand(t)
	exdevImHeim(t, a.b)
	wurzel := wurzelIn(t, filepath.Dir(a.b.Orte.Ablage))
	t.Setenv("FLATPAK_ID", "io.github.andiministrator.Schnapp")
	alt := PortalPapierkorb
	PortalPapierkorb = nil // kein Portal angebunden: kein Rückfall auf einen eigenen Papierkorb (ADR-0016 Nachtrag 17)
	t.Cleanup(func() { PortalPapierkorb = alt })
	if _, err := a.b.InPapierkorb(a.alt.Pfad, a.jetzt); !errors.Is(err, ErrPapierkorbPortal) || !a.dateiDa(t, a.alt) {
		t.Fatalf("Flatpak ohne Portal: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(wurzel, ".Trash-"+strconv.Itoa(os.Getuid()))); err == nil {
		t.Error("Papierkorb im Flatpak angelegt")
	}
}

// ADR-0016 Nachtrag 17, F-1797: Im Flatpak geht jedes Wegwerfen über das Papierkorb-Portal, auch ohne EXDEV, mit einem
// zum Schreiben offenen Deskriptor auf genau die Aufnahme; der Papierkorb der Sandbox bleibt leer. Lehnt das Portal ab,
// bleibt die Aufnahme im Index, und der Fehler ist ErrPapierkorbPortal ohne Zusatz.
func TestPapierkorbImFlatpakUeberPortal(t *testing.T) {
	a := neuerBestand(t)
	t.Setenv("FLATPAK_ID", "io.github.andiministrator.Schnapp")
	quelle := filepath.Join(a.b.Orte.Ablage, filepath.FromSlash(a.alt.Pfad))
	soll, err := os.Stat(quelle)
	if err != nil {
		t.Fatal(err)
	}
	var aufrufe int
	var portalFehler error
	alt := PortalPapierkorb
	t.Cleanup(func() { PortalPapierkorb = alt })
	PortalPapierkorb = func(fd int) error {
		aufrufe++
		var st syscall.Stat_t
		if err := syscall.Fstat(fd, &st); err != nil {
			t.Errorf("Deskriptor: %v", err)
		} else if st.Ino != soll.Sys().(*syscall.Stat_t).Ino || st.Dev != soll.Sys().(*syscall.Stat_t).Dev {
			t.Error("Deskriptor zeigt nicht auf die Aufnahme")
		}
		modus, err := fcntlModus(fd)
		if err != nil || modus&syscall.O_ACCMODE != syscall.O_RDWR {
			t.Errorf("Deskriptor nicht zum Schreiben offen: %#x, %v", modus, err)
		}
		if portalFehler == nil {
			// wie das echte Portal: die Datei verlässt die Ablage (K-3 prüft das nach)
			if err := os.Remove(quelle); err != nil {
				t.Error(err)
			}
		}
		return portalFehler
	}

	portalFehler = errors.New("Test: Portal lehnt ab /geheimer/pfad")
	_, err = a.b.InPapierkorb(a.alt.Pfad, a.jetzt)
	if !errors.Is(err, ErrPapierkorbPortal) || strings.Contains(err.Error(), "geheimer") || aufrufe != 1 {
		t.Fatalf("Portal lehnt ab: %v (Aufrufe %d)", err, aufrufe)
	}
	if treffer, _ := a.b.Suchen(Anfrage{}); !trifftPfad(treffer, a.alt.Pfad) {
		t.Error("abgelehnte Aufnahme fiel aus dem Index")
	}

	portalFehler = nil
	v, err := a.b.InPapierkorb(a.alt.Pfad, a.jetzt)
	if err != nil || v.Pfad != a.alt.Pfad || v.Papierkorb != "" || aufrufe != 2 {
		t.Fatalf("über das Portal: %+v, %v (Aufrufe %d)", v, err, aufrufe)
	}
	if treffer, _ := a.b.Suchen(Anfrage{}); trifftPfad(treffer, a.alt.Pfad) {
		t.Error("weggeworfene Aufnahme steht noch im Index")
	}
	if eintraege, _ := os.ReadDir(filepath.Join(a.b.Orte.Papierkorb, "files")); len(eintraege) != 0 {
		t.Errorf("Papierkorb der Sandbox benutzt: %v", eintraege)
	}
}

// fcntlModus liest die Zugriffsart eines Deskriptors (F_GETFL).
func fcntlModus(fd int) (int, error) {
	r, _, e := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_GETFL, 0)
	if e != 0 {
		return 0, e
	}
	return int(r), nil
}

// trifftPfad meldet, ob ein Treffer den Pfad rel hat.
func trifftPfad(treffer []Eintrag, rel string) bool {
	for _, e := range treffer {
		if e.Pfad == rel {
			return true
		}
	}
	return false
}
