// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"context"
	"errors"
	"fmt"
	"image"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"golang.org/x/sys/unix"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/pdf"
	"github.com/Andiministrator/schnapp/internal/portal"
)

// Drucken über das Druck-Portal (ADR-0057): Datei → „Print…“, Strg+P. Der Dialog des Desktops wählt Drucker und Seite,
// danach geht das gerenderte Bild als PDF (anonyme Speicherdatei) an Print. Alles nach dem Auslösen läuft in einer
// Goroutine; das Ergebnis holt die Ereignisschleife ab (druckAbholen).

// druckZustand ist der Zustand des Druckens: höchstens einer zugleich. dialog ist wahr, solange der Druckdialog offen ist
// (die Goroutine setzt es zurück, sobald er antwortet); in dieser Zeit sperrt er die Dateidialoge (Kritik 3245c15 K-2).
// fertig wird geschlossen, wenn die Goroutine endet (Zerstören wartet darauf, K-3).
type druckZustand struct {
	laeuft  bool
	dialog  *atomic.Bool
	antwort chan error
	fertig  chan struct{}
	// [S]-Pfad (Kritik A-1 zum Abschluss Sprint 15): Solange der Druckdialog offen ist, bleibt das Fenster bedienbar.
	// veraltet wird wahr, sobald das Fenster ein anderes Dokument zeigt oder dessen Schwärzstand vom Abzug abweicht
	// (druckPruefen in jedem Bild); die Goroutine druckt dann nicht. dok ist das Dokument des Fensters beim Start, stand der
	// Schwärzstand des Abzugs (gleich dem des Fensters beim Start).
	veraltet *atomic.Bool
	dok      *document.Dokument
	stand    uint64
}

// errDruckVeraltet: Seit dem Öffnen des Druckdialogs wurde geschwärzt oder die Aufnahme gewechselt; gedruckt wird
// nichts, der Druck ist neu zu starten (die Tafel rendert dann den jetzigen Stand).
var errDruckVeraltet = errors.New("ui: Druck veraltet")

// druckPruefen markiert einen laufenden Druck als veraltet, sobald das Fenster nicht mehr den Stand des Abzugs zeigt.
// Läuft zu Beginn und am Ende jedes Bilds (frame), also nach jeder Schwärzung, bevor der Dialog antworten kann.
func (e *editor) druckPruefen() {
	z := &e.druck
	if !z.laeuft || z.veraltet == nil || z.veraltet.Load() {
		return
	}
	if e.s == nil || e.s.D != z.dok || e.s.D.SchwaerzStand() != z.stand {
		z.veraltet.Store(true)
	}
}

// dateidialogOffen meldet, ob irgendein Dateidialog des Portals offen ist: Export, Öffnen, Speichern unter, Ordner des
// Exports mehrerer, Druck. Alle Starts und Menüeinträge fragen diese eine Funktion (Sitzungs-QA 30.11. Q-3, ADR-0055
// und ADR-0057: ein Dateidialog zugleich).
func (e *editor) dateidialogOffen() bool {
	return e.exportOffen || e.oeffnenOffen || e.unter.offen || e.mexp.dialog || e.druckDialogOffen() || e.einst.arch.offen
}

// druckDialogOffen meldet, ob gerade der Druckdialog offen ist (Sperre der übrigen Dateidialoge, Kritik 3245c15 K-2).
func (e *editor) druckDialogOffen() bool {
	return e.druck.laeuft && e.druck.dialog != nil && e.druck.dialog.Load()
}

// druckVorbereiten zeigt den Druckdialog (portal.Dialog.DruckVorbereiten); Naht für Tests.
var druckVorbereiten = func(ctx context.Context, titel string, v portal.Druckvorgabe) (portal.Druckwahl, error) {
	d, err := portal.Neu()
	if err != nil {
		return portal.Druckwahl{}, err
	}
	defer d.Close()
	return d.DruckVorbereitenMit(ctx, titel, v)
}

// druckSenden sendet die Datei hinter fd an den Druck (portal.Dialog.Drucke); Naht für Tests.
var druckSenden = func(ctx context.Context, titel string, fd int, token uint32) error {
	d, err := portal.Neu()
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Drucke(ctx, titel, fd, token)
}

// druckGrau sagt, warum Drucken gerade nicht geht (leer: es geht).
// Ein laufender Zug, Laden oder Speichern machen den Eintrag grau, wie ADR-0057 Punkt 1 sagt (Kritik 3245c15 K-6).
func (e *editor) druckGrau() string {
	switch {
	case e.druckDialogOffen():
		return i18n.T("The print dialog is open.")
	case e.druck.laeuft:
		return i18n.T("Printing is still being prepared. Please wait a moment.")
	case e.dateidialogOffen():
		return i18n.T("Another file dialog is open. Close it first.")
	case e.s.Zieht() || e.wechsel.laedt || e.s.SpeichernLaeuft() || e.einf.laeuft:
		return i18n.T("Finish the current action first.")
	}
	return ""
}

// druckLos startet Dialog und Druck des Abzugs d in einer Goroutine; bild ist das gerenderte Bild der Drucktafel
// (druckTafelDrucken, der einzige Weg; F-1531, F-1535).
func (e *editor) druckLos(d *document.Dokument, bild image.Image, v druckVorgabe) {
	if e.druck.antwort == nil {
		e.druck.antwort = make(chan error, 1)
	}
	dialog, fertig, veraltet := new(atomic.Bool), make(chan struct{}), new(atomic.Bool)
	dialog.Store(true)
	e.druck.laeuft, e.druck.dialog, e.druck.fertig, e.druck.veraltet = true, dialog, fertig, veraltet
	e.druck.dok, e.druck.stand = e.s.D, d.SchwaerzStand()
	titel := e.titel
	if titel == "" {
		titel = "Schnapp"
	}
	ctx, ch, wecker := e.exportCtx, e.druck.antwort, e.wecker
	go func() {
		err := druckeDokumentGeprueft(ctx, d, titel, dialog, veraltet, v, bild)
		close(fertig)
		ch <- err
		if wecker != nil {
			wecker.Anfordern()
		}
	}()
}

// druckeDokument zeigt den Dialog mit der Vorbelegung v, schreibt danach das gerenderte bild als PDF in eine anonyme
// Speicherdatei und sendet es. Läuft in einer Goroutine, ohne Zustand des Editors.
func druckeDokument(ctx context.Context, d *document.Dokument, titel string, dialog *atomic.Bool, v druckVorgabe, bild image.Image) error {
	return druckeDokumentGeprueft(ctx, d, titel, dialog, new(atomic.Bool), v, bild)
}

// druckeDokumentGeprueft ist druckeDokument mit der Marke veraltet: ist sie nach der Antwort des Dialogs gesetzt
// (geschwärzt oder gewechselt, während er offen war), endet es mit errDruckVeraltet, ohne zu drucken.
func druckeDokumentGeprueft(ctx context.Context, d *document.Dokument, titel string, dialog, veraltet *atomic.Bool, v druckVorgabe, bild image.Image) error {
	// Ausrichtung nach dem gedruckten Bild (Rahmen, Schatten, Skala; K-7, ADR-0060, Kritik B-3).
	wahl, err := druckVorbereiten(ctx, titel, v.portal(bild.Bounds().Size()))
	dialog.Store(false)
	if err != nil {
		return err
	}
	if veraltet.Load() {
		return errDruckVeraltet
	}
	fd, err := unix.MemfdCreate("schnapp-druck", unix.MFD_CLOEXEC)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(fd), "schnapp-druck")
	defer f.Close()
	seite := druckSeiteMit(wahl, v, bild.Bounds().Size(), druckFaktor(d))
	if err := pdf.SchreibeBild(f, bild, seite); err != nil {
		return fmt.Errorf("%w: %v", errDruckSeite, err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		return err
	}
	return druckSenden(ctx, titel, int(f.Fd()), wahl.Token)
}

// errDruckSeite: Die Seite ließ sich nicht anlegen (unsinnige Angaben des Dialogs); die Fußzeile sagt es ohne den
// internen Text (Kritik 3245c15 K-8).
var errDruckSeite = errors.New("ui: Druckseite")

// mmZuPt rechnet Millimeter in Punkt.
func mmZuPt(mm float64) float64 { return mm * 72 / 25.4 }

// Zur Seite aus der Wahl im Dialog (ADR-0057 Punkt 3, Nachträge 1 und 2) siehe druckSeiteMit: Papier in pt; quer gewählt
// und hochkant gemeldet (KDE meldet die Papiergröße ungedreht): getauscht — breit definiertes Papier (Ledger) bleibt,
// wie es gemeldet ist (Kritik 3245c15 K-5); Längen über pdf.MaxSeite werden vor der Prüfung des Rands begrenzt (K-8).

// druckAbholen nimmt das Ergebnis an (Ereignisschleife). Rückgabe: ob eins kam.
func (e *editor) druckAbholen() bool {
	select {
	case err := <-e.druck.antwort: // nil-Kanal: default
		e.druck.laeuft = false
		e.druck.dok = nil // hält sonst nach einem Wechsel das verlassene Dokument samt Verlauf (Verify V-4, F-1585)
		e.druckFertig(err)
		return true
	default:
		return false
	}
}

// druckFertig meldet das Ergebnis (ADR-0057 Punkt 4).
func (e *editor) druckFertig(err error) {
	if err != nil {
		diagnoseEditor("Drucken: %v", err)
	}
	switch {
	case err == nil:
		e.meldeNebenbei(i18n.T("Sent to the printer."), false)
	case errors.Is(err, portal.ErrAbgebrochen), errors.Is(err, context.Canceled):
	case errors.Is(err, errDruckVeraltet):
		e.meldeNebenbei(i18n.T("Not printed: while the print dialog was open, the image was redacted or another capture was opened. Print again."), true)
	case errors.Is(err, portal.ErrKeinPortal):
		e.meldeNebenbei(i18n.T("No print dialog available (desktop portal missing)."), true)
	case errors.Is(err, portal.ErrDruckUnbestaetigt): // KDE meldet so auch einen gelungenen Druck (K-1)
		e.meldeNebenbei(i18n.T("Handed over to the printer; the desktop did not confirm it. If nothing comes out, check the print queue."), false)
	case errors.Is(err, portal.ErrDruckGescheitert):
		e.meldeNebenbei(i18n.T("Could not print: the desktop reported that the print job failed."), true)
	case errors.Is(err, portal.ErrAntwort):
		e.meldeNebenbei(i18n.T("Could not print: the print dialog ended without a result."), true)
	case errors.Is(err, errDruckSeite):
		e.meldeNebenbei(i18n.T("Could not print: the page from the print dialog cannot be used."), true)
	default:
		e.meldeNebenbei(fmt.Sprintf(i18n.T("Could not print: %v"), strings.TrimRight(exportFehlerText(err, ""), ".")), true)
	}
}

// druckAbwarten läuft beim Zerstören nach dem Notspeichern (Kritik 3245c15 K-3): Ist der Dialog schon bestätigt, wird
// höchstens frist auf das Senden gewartet; ein offener Dialog endet mit dem Kontext des Fensters. Was nicht mehr
// ankommt, sagt die Fehlerausgabe.
func (e *editor) druckAbwarten(frist time.Duration) {
	if !e.druck.laeuft || e.druck.fertig == nil || e.druckDialogOffen() {
		return
	}
	select {
	case <-e.druck.fertig:
		err := <-e.druck.antwort
		if errors.Is(err, errDruckVeraltet) {
			fmt.Fprintln(fehlerAusgabe, i18n.T("Not printed: while the print dialog was open, the image was redacted or another capture was opened. Print again."))
		} else if err != nil && !errors.Is(err, portal.ErrAbgebrochen) && !errors.Is(err, portal.ErrDruckUnbestaetigt) {
			fmt.Fprintf(fehlerAusgabe, i18n.T("Could not print: %v")+"\n", strings.TrimRight(exportFehlerText(err, ""), ".")) // übersetzt (Q-10)
		}
	case <-time.After(frist):
		fmt.Fprintln(fehlerAusgabe, i18n.T("Printing was not finished when the window closed; the print job may be lost."))
	}
	e.druck.laeuft, e.druck.dok = false, nil
}

// druckFrist: so lange wartet das Zerstören auf einen bestätigten Druck.
var druckFrist = 10 * time.Second

// druckFaktor ist der Faktor der Auflösung (mal 96 dpi): Faktor des Originals mal wirksamer Ausgabeskala. So bleibt die
// Seite so groß wie bei 100 % (ADR-0056 Punkt 3, ADR-0059 Nachtrag 3 Punkt 3).
func druckFaktor(d *document.Dokument) float64 {
	return float64(document.KantenFaktor(d.OriginalGroesse())) * d.AusgabeFaktor()
}
