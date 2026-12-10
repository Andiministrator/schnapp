// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Andiministrator/schnapp/internal/capture"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/library"
	"github.com/Andiministrator/schnapp/internal/notify"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// Die Kopie des Desktop-Portals (ADR-0079 Punkt 6, Nachtrag 1): Das Portal legt bei jeder Aufnahme eine eigene,
// ungeschwärzte Kopie in den Bilderordner. Schnapp fragt über eine Benachrichtigung, ob sie weg soll ([capture]
// portal-copy = ask), oder löscht bzw. behält sie nach der Einstellung.

// portalKopieArgument ist das interne, nicht dokumentierte Argument, mit dem Schnapp sich als Helfer startet, der die
// Benachrichtigung zeigt und auf den Klick wartet (Nachtrag 1 Punkt 3). Kopien und Ablage kommen als JSON auf stdin
// (kopieUebergabe), die Meldung „ok“ oder „fehler: …“ geht auf Deskriptor 3.
const portalKopieArgument = "--internal-portal-copy"

const (
	// kopieFragFrist: So lange wartet der Helfer auf einen Klick; danach endet er, ohne zu löschen.
	kopieFragFrist = 30 * time.Minute
	// kopieMeldeFrist: So lange wartet Schnapp auf die Meldung des Helfers, dass die Benachrichtigung steht.
	kopieMeldeFrist = 5 * time.Second
	// kopieAufbau begrenzt das Anmelden des Helfers für die Klicks beim Bus.
	kopieAufbau = 5 * time.Second
	// Schlüssel der Knöpfe.
	aktionKopieLoeschen  = "delete"
	aktionKopieBehalten  = "keep"
	kopieMeldungOK       = "ok"
	kopieMeldungFehler   = "fehler: "
	maxKopieUebergabe    = 1 << 20
	kopieMeldungMaxBytes = 4096
)

// kopieUebergabe ist, was der Helfer auf stdin bekommt. Die Ablage kommt mit, weil der MCP-Server sie aus seinem
// eigenen Heim bestimmt (mitHeim), nicht aus der Umgebung des Prozesses.
type kopieUebergabe struct {
	Ablage string          `json:"library"`
	Kopien []capture.Kopie `json:"copies"`
}

// kopieAusgang sagt, was mit den Kopien geschah; der MCP-Server nennt es dem Agenten (Nachtrag 1 Punkt 6).
type kopieAusgang int

const (
	kopieKeine          kopieAusgang = iota // keine Kopie (andere Schicht, nichts gelesen)
	kopieGefragt                            // die Benachrichtigung fragt den Nutzer
	kopieGeloescht                          // gelöscht ([capture] portal-copy = delete)
	kopieBehalten                           // behalten ([capture] portal-copy = keep)
	kopieNichtGefragt                       // ask, aber die Benachrichtigung kam nicht zustande: liegt noch da
	kopieNichtGeloescht                     // delete, aber mindestens eine Kopie ließ sich nicht löschen
)

// agentText ist der Satz für den Agenten, ohne Pfad (agentGrund, F-492); leer ohne Kopie.
func (a kopieAusgang) agentText() string {
	const anfang = "The desktop portal saved its own copy of the screenshot in the user's Pictures folder; "
	switch a {
	case kopieGefragt:
		return anfang + "the user was asked whether to delete it."
	case kopieGeloescht:
		return anfang + "it was deleted."
	case kopieBehalten:
		return anfang + "it was kept (setting portal-copy = keep)."
	case kopieNichtGefragt, kopieNichtGeloescht:
		return anfang + "it is still there."
	}
	return ""
}

// kopieAnbieter sind die Anschlüsse, mit denen Schnapp nach der Aufnahme mit den Kopien verfährt. Tests setzen
// Attrappen ein.
type kopieAnbieter struct {
	ablage       func() (string, error)                     // Ablage der Bibliothek, unter der nie gelöscht wird
	loesche      func(k capture.Kopie, ablage string) error // capture.LoescheKopie
	starteHelfer func(u kopieUebergabe) error               // startet den Helfer und wartet auf seine Meldung
}

func echterKopieAnbieter() kopieAnbieter {
	return kopieAnbieter{ablage: ablageAusUmgebung, loesche: capture.LoescheKopie, starteHelfer: starteKopieHelfer}
}

// ablageAusUmgebung ist die Ablage der Bibliothek nach der Umgebung des Prozesses.
func ablageAusUmgebung() (string, error) {
	o, err := library.OrteAus(os.Getenv)
	if err != nil {
		return "", err
	}
	return o.Ablage, nil
}

// biete verfährt mit den Kopien nach wahl ([capture] portal-copy) und meldet auf fehler, was der Nutzer wissen muss.
func (a kopieAnbieter) biete(ks []capture.Kopie, wahl settings.Kopiewahl, fehler io.Writer) kopieAusgang {
	if len(ks) == 0 {
		return kopieKeine
	}
	if wahl == settings.KopieBehalten {
		diagnose(fehler, "Kopie des Portals behalten: %d Datei(en)", len(ks))
		return kopieBehalten
	}
	// Ohne Ablage ist „nicht in der Bibliothek“ nicht zu prüfen: dann weder löschen noch anbieten (Ausfall in Richtung
	// Nichtstun).
	ablage, err := a.ablage()
	if err != nil {
		diagnose(fehler, "Ablage unbekannt, Kopie bleibt: %v", err)
		meldeKopien(ks, fehler)
		if wahl == settings.KopieLoeschen {
			return kopieNichtGeloescht
		}
		return kopieNichtGefragt
	}
	if wahl == settings.KopieLoeschen {
		aus := kopieGeloescht
		for _, k := range ks {
			if err := a.loesche(k, ablage); err != nil {
				diagnose(fehler, "Kopie nicht gelöscht: %v", err)
				fmt.Fprintf(fehler, i18n.T("The copy of the desktop portal was not deleted because it changed or lies in the library: %s")+"\n", k.Pfad)
				aus = kopieNichtGeloescht
			}
		}
		return aus
	}
	if err := a.starteHelfer(kopieUebergabe{Ablage: ablage, Kopien: ks}); err != nil {
		diagnose(fehler, "Helfer für die Kopie des Portals: %v", err)
		meldeKopien(ks, fehler)
		return kopieNichtGefragt
	}
	return kopieGefragt
}

// meldeKopien nennt jede Kopie auf fehler, wenn Schnapp nicht fragen oder löschen konnte.
func meldeKopien(ks []capture.Kopie, fehler io.Writer) {
	for _, k := range ks {
		fmt.Fprintf(fehler, i18n.T("The desktop portal also saved a copy of the screenshot: %s")+"\n", k.Pfad)
	}
}

// starteKopieHelfer startet Schnapp mit portalKopieArgument als abgelösten Prozess (eigene Sitzung, Arbeitsordner /,
// ohne Terminal-Ausgaben), übergibt die Kopien und wartet bis kopieMeldeFrist auf seine Meldung. Meldet er nicht
// „ok“, beendet starteKopieHelfer den eigenen Kindprozess (Ziel steht beim Start fest) und liefert den Fehler.
func starteKopieHelfer(u kopieUebergabe) error {
	programm, err := os.Executable()
	if err != nil {
		return err
	}
	daten, err := json.Marshal(u)
	if err != nil {
		return err
	}
	r, w, err := os.Pipe()
	if err != nil {
		return err
	}
	defer r.Close()
	cmd := exec.Command(programm, portalKopieArgument)
	cmd.Stdin = bytes.NewReader(daten)
	cmd.ExtraFiles = []*os.File{w} // Deskriptor 3 im Kind
	cmd.Dir = "/"
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	err = cmd.Start()
	w.Close()
	if err != nil {
		return err
	}
	fertig := make(chan struct{})
	go func() { // holt das Kind ab, sobald es endet (kein Zombie im MCP-Server)
		_ = cmd.Wait()
		close(fertig)
	}()
	if err := liesKopieMeldung(r, kopieMeldeFrist); err != nil {
		_ = cmd.Process.Kill() // eigenes Kind; ist es schon beendet, schlägt Kill fehl (ignoriert)
		<-fertig
		return err
	}
	return nil
}

// liesKopieMeldung liest die Meldung des Helfers bis EOF, höchstens frist lang: nil bei „ok“.
func liesKopieMeldung(r *os.File, frist time.Duration) error {
	if err := r.SetReadDeadline(time.Now().Add(frist)); err != nil {
		return err
	}
	b, err := io.ReadAll(io.LimitReader(r, kopieMeldungMaxBytes))
	if err != nil {
		return err
	}
	text := strings.TrimSpace(string(b))
	switch {
	case text == kopieMeldungOK:
		return nil
	case text == "":
		return errors.New("Helfer ohne Meldung beendet")
	}
	return errors.New(strings.TrimPrefix(text, kopieMeldungFehler))
}

// kopieHelfer ist der Helfer selbst: Benachrichtigung zeigen, auf den Klick warten, bei „Delete copy“ löschen.
type kopieHelfer struct {
	frage    func(ctx context.Context, titel, text string, aktionen ...string) (uint32, error)
	aktionen func(ctx context.Context, aufbau time.Duration) (<-chan notify.Aktion, error)
	zeige    func(ctx context.Context, titel, text string) (uint32, error) // Meldung, wenn das Löschen scheitert
	loesche  func(k capture.Kopie, ablage string) error
	frist    time.Duration
}

func echterKopieHelfer() kopieHelfer {
	return kopieHelfer{frage: notify.Frage, aktionen: notify.Aktionen, zeige: notify.Zeige,
		loesche: capture.LoescheKopie, frist: kopieFragFrist}
}

// laufeKopieHelfer ist der Einstieg mit portalKopieArgument: Deskriptor 3 trägt die Meldung.
func laufeKopieHelfer() int {
	meldung := os.NewFile(3, "meldung")
	if meldung == nil {
		return exitFehler
	}
	return echterKopieHelfer().lauf(os.Stdin, meldung)
}

// lauf liest die Kopien von ein, zeigt die Benachrichtigung, meldet „ok“ auf meldung (und schließt sie) und wartet
// auf einen Klick, höchstens h.frist. Ohne Klick, bei „Keep“ und nach Ablauf bleibt alles liegen.
func (h kopieHelfer) lauf(ein io.Reader, meldung io.WriteCloser) int {
	melde := func(text string) {
		fmt.Fprintln(meldung, text)
		meldung.Close()
	}
	var u kopieUebergabe
	if err := json.NewDecoder(io.LimitReader(ein, maxKopieUebergabe)).Decode(&u); err != nil || len(u.Kopien) == 0 || !filepath.IsAbs(u.Ablage) {
		melde(kopieMeldungFehler + "keine Kopien oder keine Ablage übergeben")
		return exitFehler
	}
	ks := u.Kopien
	ctx, ende := context.WithTimeout(context.Background(), h.frist)
	defer ende()
	// Erst das Abonnement, dann die Benachrichtigung: Ein schneller Klick geht sonst verloren.
	klicks, err := h.aktionen(ctx, kopieAufbau)
	if err != nil {
		melde(kopieMeldungFehler + err.Error())
		return exitFehler
	}
	id, err := h.frage(ctx, i18n.T("Copy in your Pictures folder"), kopieText(ks),
		aktionKopieLoeschen, i18n.T("Delete copy"), aktionKopieBehalten, i18n.T("Keep"))
	if err != nil {
		melde(kopieMeldungFehler + err.Error())
		return exitFehler
	}
	melde(kopieMeldungOK)
	for {
		select {
		case <-ctx.Done():
			return exitOK
		case a := <-klicks:
			if a.ID != id {
				continue
			}
			switch a.Schluessel {
			case aktionKopieBehalten:
				return exitOK
			case aktionKopieLoeschen:
				return h.loescheAlle(ks, u.Ablage)
			}
		}
	}
}

// loescheAlle löscht jede Kopie; scheitert eine, sagt eine Benachrichtigung, welche liegen blieb.
func (h kopieHelfer) loescheAlle(ks []capture.Kopie, ablage string) int {
	var geblieben []capture.Kopie
	for _, k := range ks {
		if h.loesche(k, ablage) != nil {
			geblieben = append(geblieben, k)
		}
	}
	if len(geblieben) == 0 {
		return exitOK
	}
	ctx, ende := context.WithTimeout(context.Background(), kopieAufbau)
	defer ende()
	_, _ = h.zeige(ctx, i18n.T("Copy not deleted"), fmt.Sprintf(i18n.T("Schnapp did not delete %s because the file changed or lies in the library."), namen(geblieben)))
	return exitFehler
}

// kopieText ist der Text der Benachrichtigung: welche Dateien, und dass sie ohne Schwärzungen sind.
func kopieText(ks []capture.Kopie) string {
	return fmt.Sprintf(i18n.N("The desktop saved %d copy of the screenshot in your Pictures folder: %s.",
		"The desktop saved %d copies of the screenshot in your Pictures folder: %s.", len(ks)), len(ks), namen(ks)) +
		" " + i18n.T("It does not contain your annotations or redactions.")
}

// namen sind die Dateinamen der Kopien, durch Komma getrennt.
func namen(ks []capture.Kopie) string {
	n := make([]string, len(ks))
	for i, k := range ks {
		n[i] = filepath.Base(k.Pfad)
	}
	return strings.Join(n, ", ")
}
