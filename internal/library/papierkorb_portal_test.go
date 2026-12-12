// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/fileformat"
)

// naht setzt PortalPapierkorb für den Test und stellt sie danach zurück.
func naht(t *testing.T, f func(fd int) error) {
	t.Helper()
	alt := PortalPapierkorb
	t.Cleanup(func() { PortalPapierkorb = alt })
	PortalPapierkorb = f
}

// Kritik 12.12. K-3: Meldet das Portal Erfolg, die Datei liegt aber noch da, gilt sie nicht als weggeworfen: Fehler
// ErrPapierkorbPortal, Eintrag und Vorschau bleiben. Verlässt die Datei die Ablage, ist es ein Erfolg.
func TestPortalErfolgWirdNachgeprueft(t *testing.T) {
	a := neuerBestand(t)
	t.Setenv("FLATPAK_ID", "io.github.andiministrator.Schnapp")
	quelle := filepath.Join(a.b.Orte.Ablage, filepath.FromSlash(a.alt.Pfad))
	loeschen := false
	naht(t, func(int) error {
		if loeschen {
			if err := os.Remove(quelle); err != nil {
				t.Error(err)
			}
		}
		return nil
	})
	if _, err := a.b.InPapierkorb(a.alt.Pfad, a.jetzt); !errors.Is(err, ErrPapierkorbPortal) || !a.dateiDa(t, a.alt) {
		t.Fatalf("Portal meldet Erfolg, Datei bleibt: %v", err)
	}
	if treffer, _ := a.b.Suchen(Anfrage{}); !trifftPfad(treffer, a.alt.Pfad) {
		t.Error("Eintrag fiel aus dem Index, obwohl die Datei noch da ist")
	}
	if _, err := os.Stat(a.b.VorschauPfad(a.alt.Pfad)); err != nil {
		t.Errorf("Vorschau entfernt: %v", err)
	}
	loeschen = true
	if _, err := a.b.InPapierkorb(a.alt.Pfad, a.jetzt); err != nil || a.dateiDa(t, a.alt) {
		t.Fatalf("Portal verschiebt: %v", err)
	}
	if treffer, _ := a.b.Suchen(Anfrage{}); trifftPfad(treffer, a.alt.Pfad) {
		t.Error("weggeworfene Aufnahme steht noch im Index")
	}
}

// Kritik 12.12. K-4: Eine schreibgeschützte Aufnahme lässt sich im Flatpak nicht zum Schreiben öffnen (das Portal
// verlangt es): eigener Fehlerwert ohne Pfad, das Portal wird nicht gefragt, die Aufnahme bleibt.
func TestPortalSchreibgeschuetzteAufnahme(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("als root wirken Dateirechte nicht")
	}
	a := neuerBestand(t)
	t.Setenv("FLATPAK_ID", "io.github.andiministrator.Schnapp")
	quelle := filepath.Join(a.b.Orte.Ablage, filepath.FromSlash(a.alt.Pfad))
	if err := os.Chmod(quelle, 0o444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(quelle, 0o600) })
	aufrufe := 0
	naht(t, func(int) error { aufrufe++; return nil })
	_, err := a.b.InPapierkorb(a.alt.Pfad, a.jetzt)
	if !errors.Is(err, ErrPapierkorbSchreibschutz) || strings.Contains(err.Error(), a.b.Orte.Ablage) || aufrufe != 0 {
		t.Fatalf("schreibgeschützt: %v (Aufrufe %d)", err, aufrufe)
	}
	if !a.dateiDa(t, a.alt) {
		t.Error("Aufnahme fehlt")
	}
}

// Kritik 12.12. K-5: Versagt das Portal (fehlt, Frist, Ablehnung), fragt ein Lauf des Aufräumens oder des Wegwerfens
// mehrerer es nicht je Aufnahme erneut; die übrigen bleiben liegen und werden gemeldet. Der nächste Lauf fragt wieder.
func TestPortalVersagtNurEinmalJeLauf(t *testing.T) {
	b, _ := neueBibliothek(t)
	t.Setenv("FLATPAK_ID", "io.github.andiministrator.Schnapp")
	alt := zeit("2026-05-01T10:00:00Z")
	var es []Eintrag
	for i := range 3 {
		es = append(es, ablegen(t, b, fileformat.Metadaten{Erstellt: alt.Add(time.Duration(i) * time.Minute)}))
	}
	jetzt := zeit("2026-11-19T12:00:00Z")
	aufrufe := 0
	ziel := ""
	naht(t, func(int) error {
		aufrufe++
		if ziel == "" {
			return errors.New("Test: Portal antwortet nicht")
		}
		return os.Remove(ziel)
	})

	erg, err := b.Aufraeumen(jetzt, Voreinstellung)
	if err != nil || aufrufe != 1 || len(erg.Verschoben) != 0 || len(erg.Uebersprungen) != 3 {
		t.Fatalf("Aufräumen: %+v %v (Aufrufe %d)", erg, err, aufrufe)
	}
	for _, u := range erg.Uebersprungen {
		if !errors.Is(u.Grund, ErrPapierkorbPortal) {
			t.Errorf("%s: %v", u.Pfad, u.Grund)
		}
	}

	rels := []string{es[0].Pfad, es[1].Pfad, es[2].Pfad}
	fehler, ierr := b.InPapierkorbMehrere(rels, jetzt)
	if ierr != nil || aufrufe != 2 {
		t.Fatalf("Mehrere: %v (Aufrufe %d)", ierr, aufrufe)
	}
	for i, f := range fehler {
		if !errors.Is(f, ErrPapierkorbPortal) {
			t.Errorf("%s: %v", rels[i], f)
		}
	}
	if treffer, _ := b.Suchen(Anfrage{}); len(treffer) != 3 {
		t.Errorf("Index hat %d Einträge, Soll 3", len(treffer))
	}

	// Der nächste Lauf fragt das Portal wieder.
	ziel = filepath.Join(b.Orte.Ablage, filepath.FromSlash(es[0].Pfad))
	if _, err := b.InPapierkorb(es[0].Pfad, jetzt); err != nil || aufrufe != 3 {
		t.Fatalf("neuer Lauf: %v (Aufrufe %d)", err, aufrufe)
	}
}

// Kritik 12.12. K-9: ueberPortal folgt keinem Verweis (O_NOFOLLOW) und reicht nur eine gewöhnliche Datei weiter
// (Prüfung am offenen Deskriptor); ein FIFO oder Verweis erreicht das Portal nie.
func TestUeberPortalNurGewoehnlicheDatei(t *testing.T) {
	dir := t.TempDir()
	datei := filepath.Join(dir, "aufnahme.png")
	if err := os.WriteFile(datei, []byte("bild"), 0o600); err != nil {
		t.Fatal(err)
	}
	verweis := filepath.Join(dir, "verweis.png")
	if err := os.Symlink(datei, verweis); err != nil {
		t.Fatal(err)
	}
	fifo := filepath.Join(dir, "fifo.png")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	aufrufe := 0
	naht(t, func(int) error { aufrufe++; return nil })
	if _, err := ueberPortal(verweis); err == nil || aufrufe != 0 {
		t.Errorf("Verweis: %v (Aufrufe %d)", err, aufrufe)
	}
	if _, err := ueberPortal(fifo); !errors.Is(err, ErrPfad) || aufrufe != 0 {
		t.Errorf("FIFO: %v (Aufrufe %d)", err, aufrufe)
	}
	if _, err := os.Lstat(datei); err != nil {
		t.Errorf("Ziel des Verweises: %v", err)
	}
}
