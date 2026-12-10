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
	"strconv"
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
	// kopieMeldeFrist: So lange wartet Schnapp auf die Meldung des Helfers, dass die Benachrichtigung steht. Länger
	// als Abonnement (kopieAufbau) und Notify (Frist in internal/notify) zusammen, sonst stünde eine Benachrichtigung,
	// deren Helfer schon beendet ist (tote Knöpfe, Kritik 10.12. K-1).
	kopieMeldeFrist = 12 * time.Second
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
	starteHelfer func(u kopieUebergabe) (uint32, error)     // startet den Helfer und wartet auf seine Meldung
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
	aus, _ := a.bieteMitKennung(ks, wahl, fehler)
	return aus
}

// bieteMitKennung ist biete und liefert dazu die Kennung der Benachrichtigung des Helfers (0 ohne): Der MCP-Server
// nimmt sie vor der nächsten Aufnahme zurück und fragt danach für alle Kopien zusammen (Kritik 10.12. K-4).
func (a kopieAnbieter) bieteMitKennung(ks []capture.Kopie, wahl settings.Kopiewahl, fehler io.Writer) (kopieAusgang, uint32) {
	if len(ks) == 0 {
		return kopieKeine, 0
	}
	if wahl == settings.KopieBehalten {
		diagnose(fehler, "Kopie des Portals behalten: %d Datei(en)", len(ks))
		return kopieBehalten, 0
	}
	// Ohne Ablage ist „nicht in der Bibliothek“ nicht zu prüfen: dann weder löschen noch anbieten (Ausfall in Richtung
	// Nichtstun).
	ablage, err := a.ablage()
	if err != nil {
		diagnose(fehler, "Ablage unbekannt, Kopie bleibt: %v", err)
		meldeKopien(ks, fehler)
		if wahl == settings.KopieLoeschen {
			return kopieNichtGeloescht, 0
		}
		return kopieNichtGefragt, 0
	}
	if wahl == settings.KopieLoeschen {
		aus := kopieGeloescht
		for _, k := range ks {
			if err := a.loesche(k, ablage); err != nil {
				diagnose(fehler, "Kopie nicht gelöscht: %v", err)
				fmt.Fprintln(fehler, nichtGeloeschtText(k.Pfad, err))
				aus = kopieNichtGeloescht
			}
		}
		return aus, 0
	}
	id, err := a.starteHelfer(kopieUebergabe{Ablage: ablage, Kopien: ks})
	if err != nil {
		diagnose(fehler, "Helfer für die Kopie des Portals: %v", err)
		meldeKopien(ks, fehler)
		return kopieNichtGefragt, 0
	}
	return kopieGefragt, id
}

// nichtGeloeschtText sagt, warum die Kopie pfad bleibt (Kritik 10.12. K-8 Punkt 4).
func nichtGeloeschtText(pfad string, err error) string {
	switch {
	case errors.Is(err, capture.ErrKopieGeaendert):
		return fmt.Sprintf(i18n.T("The copy of the desktop portal was not deleted because the file changed: %s"), pfad)
	case errors.Is(err, capture.ErrKopieInBibliothek):
		return fmt.Sprintf(i18n.T("The copy of the desktop portal was not deleted because it lies in the library: %s"), pfad)
	}
	return fmt.Sprintf(i18n.T("The copy of the desktop portal could not be deleted (%v): %s"), err, pfad)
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
func starteKopieHelfer(u kopieUebergabe) (uint32, error) {
	programm, err := os.Executable()
	if err != nil {
		return 0, err
	}
	daten, err := json.Marshal(u)
	if err != nil {
		return 0, err
	}
	r, w, err := os.Pipe()
	if err != nil {
		return 0, err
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
		return 0, err
	}
	fertig := make(chan struct{})
	go func() { // holt das Kind ab, sobald es endet (kein Zombie im MCP-Server)
		_ = cmd.Wait()
		close(fertig)
	}()
	id, err := liesKopieMeldung(r, kopieMeldeFrist)
	if err != nil {
		_ = cmd.Process.Kill() // eigenes Kind; ist es schon beendet, schlägt Kill fehl (ignoriert)
		<-fertig
		return 0, err
	}
	return id, nil
}

// liesKopieMeldung liest die Meldung des Helfers bis EOF, höchstens frist lang: bei „ok KENNUNG“ die Kennung der
// Benachrichtigung.
func liesKopieMeldung(r *os.File, frist time.Duration) (uint32, error) {
	if err := r.SetReadDeadline(time.Now().Add(frist)); err != nil {
		return 0, err
	}
	b, err := io.ReadAll(io.LimitReader(r, kopieMeldungMaxBytes))
	if err != nil {
		return 0, err
	}
	text := strings.TrimSpace(string(b))
	if wort, rest, _ := strings.Cut(text, " "); wort == kopieMeldungOK {
		id, err := strconv.ParseUint(rest, 10, 32)
		if err != nil || id == 0 {
			return 0, fmt.Errorf("Helfer meldet keine Kennung: %q", text)
		}
		return uint32(id), nil
	}
	if text == "" {
		return 0, errors.New("Helfer ohne Meldung beendet")
	}
	return 0, errors.New(strings.TrimPrefix(text, kopieMeldungFehler))
}

// kopieHelfer ist der Helfer selbst: Benachrichtigung zeigen, auf den Klick warten, bei „Delete copy“ löschen.
type kopieHelfer struct {
	frage func(ctx context.Context, titel, text string, aktionen ...string) (uint32, error)
	// knoepfe meldet, ob der Dienst Knöpfe zeigt; ohne sie wäre die Frage keine (F-1672).
	knoepfe  func(ctx context.Context) (bool, error)
	aktionen func(ctx context.Context, aufbau time.Duration) (<-chan notify.Aktion, error)
	zeige    func(ctx context.Context, titel, text string) (uint32, error) // Meldung, wenn das Löschen scheitert
	// schliesse nimmt die eigene Benachrichtigung zurück, wenn der Helfer ohne Klick endet: Sonst stünden Knöpfe, auf
	// die niemand mehr hört (Kritik 10.12. K-1).
	schliesse func(ctx context.Context, id uint32) error
	loesche   func(k capture.Kopie, ablage string) error
	frist     time.Duration
}

func echterKopieHelfer() kopieHelfer {
	return kopieHelfer{frage: notify.Frage, knoepfe: notify.KannKnoepfe, aktionen: notify.Aktionen, zeige: notify.Zeige,
		schliesse: notify.Schliesse, loesche: capture.LoescheKopie, frist: kopieFragFrist}
}

// kopieHelferEinstieg startet den Helfer, wenn args genau portalKopieArgument ist (ADR-0079 Nachtrag 1 Punkt 3): erst
// alle geerbten Deskriptoren ab 4 schließen (3 ist die Meldung an den Aufrufer; Geerbtes ohne CLOEXEC, F-189), dann
// laufen. ok false: kein Helferaufruf.
func kopieHelferEinstieg(args []string, schliesse func(ab int) []int, lauf func() int) (code int, ok bool) {
	if len(args) != 1 || args[0] != portalKopieArgument {
		return 0, false
	}
	schliesse(4)
	return lauf(), true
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
	// Ohne Knöpfe ist die Benachrichtigung keine Frage: Ein Klick schlösse sie nur, und die Kopie bliebe ohne Hinweis
	// auf ihren Pfad. Dann als Fehler melden, der Aufrufer wertet das als „nicht gefragt“ und nennt den Pfad (F-1672).
	if ok, err := h.knoepfe(ctx); err != nil || !ok {
		grund := "Benachrichtigungsdienst ohne Knöpfe (Fähigkeit actions fehlt)"
		if err != nil {
			grund = err.Error()
		}
		melde(kopieMeldungFehler + grund)
		return exitFehler
	}
	// Erst das Abonnement, dann die Benachrichtigung: Ein schneller Klick geht sonst verloren.
	klicks, err := h.aktionen(ctx, kopieAufbau)
	if err != nil {
		melde(kopieMeldungFehler + err.Error())
		return exitFehler
	}
	id, err := h.frage(ctx, i18n.T("Copy of the screenshot"), kopieText(ks),
		aktionKopieLoeschen, i18n.T("Delete copy"), aktionKopieBehalten, i18n.T("Keep"))
	if err != nil {
		melde(kopieMeldungFehler + err.Error())
		return exitFehler
	}
	melde(kopieMeldungOK + " " + strconv.FormatUint(uint64(id), 10))
	for {
		select {
		case <-ctx.Done():
			// Frist abgelaufen: die Benachrichtigung zurücknehmen, mit frischem Context (der eigene ist abgelaufen).
			zctx, zende := context.WithTimeout(context.Background(), kopieAufbau)
			_ = h.schliesse(zctx, id)
			zende()
			return exitOK
		case a := <-klicks:
			if a.ID != id {
				continue
			}
			if a.Geschlossen { // weggeklickt oder zurückgenommen (MCP vor der nächsten Aufnahme): nichts löschen
				return exitOK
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
	_, _ = h.zeige(ctx, i18n.T("Copy not deleted"), fmt.Sprintf(i18n.T("Schnapp did not delete %s because the file changed, lies in the library or could not be removed."), namen(geblieben)))
	return exitFehler
}

// kopieText ist der Text der Benachrichtigung: welche Dateien in welchem Ordner (nicht jedes Portal legt in den
// Bilderordner, Kritik 10.12. K-8 Punkt 5), und dass sie ohne Schwärzungen sind.
func kopieText(ks []capture.Kopie) string {
	return fmt.Sprintf(i18n.N("The desktop saved %d copy of the screenshot in %s: %s.",
		"The desktop saved %d copies of the screenshot in %s: %s.", len(ks)), len(ks), filepath.Dir(ks[0].Pfad), namen(ks)) +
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
