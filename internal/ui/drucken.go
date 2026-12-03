// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"golang.org/x/sys/unix"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/pdf"
	"github.com/Andiministrator/schnapp/internal/portal"
	"github.com/Andiministrator/schnapp/internal/render"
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
var druckVorbereiten = func(ctx context.Context, titel string, quer bool) (portal.Druckwahl, error) {
	d, err := portal.Neu()
	if err != nil {
		return portal.Druckwahl{}, err
	}
	defer d.Close()
	return d.DruckVorbereiten(ctx, titel, quer)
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
	case e.s.Zieht() || e.wechsel.laedt || e.s.SpeichernLaeuft():
		return i18n.T("Finish the current action first.")
	}
	return ""
}

// druckStarten prüft, nimmt einen Abzug des Dokuments und startet Dialog und Druck in einer Goroutine (ADR-0057 Punkt 2).
func (e *editor) druckStarten() {
	if grund := e.druckGrau(); grund != "" {
		e.meldeNebenbei(grund, false)
		return
	}
	e.s.TextBestaetigen() // per Menü; per Taste kommt Strg+P in der Texteingabe nicht an (wie Strg+Umschalt+E)
	if err := pruefeBudget(e.s.D); err != nil && !e.ohneGrenze {
		diagnoseEditor("Drucken: %v", err)
		e.meldeNebenbei(i18n.T("Could not print: the image has too many or too large annotations. Remove some first."), true)
		return
	}
	d, err := e.s.D.Abzug()
	if err != nil {
		e.meldeNebenbei(fmt.Sprintf(i18n.T("Could not print: %v"), exportFehlerText(err, "")), true)
		return
	}
	if e.druck.antwort == nil {
		e.druck.antwort = make(chan error, 1)
	}
	dialog, fertig := new(atomic.Bool), make(chan struct{})
	dialog.Store(true)
	e.druck.laeuft, e.druck.dialog, e.druck.fertig = true, dialog, fertig
	titel := e.titel
	if titel == "" {
		titel = "Schnapp"
	}
	ctx, ch, wecker := e.exportCtx, e.druck.antwort, e.wecker
	go func() {
		err := druckeDokument(ctx, d, titel, dialog)
		close(fertig)
		ch <- err
		if wecker != nil {
			wecker.Anfordern()
		}
	}()
}

// druckeDokument zeigt den Dialog, rendert nach der Wahl das PDF in eine anonyme Speicherdatei und sendet es. Läuft in
// einer Goroutine, ohne Zustand des Editors.
func druckeDokument(ctx context.Context, d *document.Dokument, titel string, dialog *atomic.Bool) error {
	gr := d.EffektGroesse() // Ausrichtung nach dem gedruckten Bild, mit Rahmen und Schatten (K-7, ADR-0060)
	wahl, err := druckVorbereiten(ctx, titel, gr.X > gr.Y)
	dialog.Store(false)
	if err != nil {
		return err
	}
	bild, err := render.Bild(d)
	if err != nil {
		return err
	}
	fd, err := unix.MemfdCreate("schnapp-druck", unix.MFD_CLOEXEC)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(fd), "schnapp-druck")
	defer f.Close()
	seite := druckSeite(wahl, gr.X > gr.Y, druckFaktor(d))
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

// druckSeite macht aus der Wahl im Dialog die Seite (ADR-0057 Punkt 3, Nachtrag 1): Papier in pt; quer gewählt und
// hochkant gemeldet (KDE meldet die Papiergröße ungedreht): getauscht — breit definiertes Papier (Ledger) bleibt, wie
// es gemeldet ist (Kritik 3245c15 K-5); größter Rand; Bild höchstens bei 96 dpi mal faktor. Ohne brauchbares Papier: A4
// nach dem Bild, Rand 10 mm. Längen über pdf.MaxSeite werden vor der Prüfung des Rands begrenzt (K-8).
func druckSeite(w portal.Druckwahl, bildQuer bool, faktor float64) pdf.Seite {
	b, h, quer, rand := mmZuPt(w.BreiteMM), mmZuPt(w.HoeheMM), w.Quer, mmZuPt(w.RandMM)
	if b <= 0 || h <= 0 {
		b, h, quer, rand = pdf.A4.Breite, pdf.A4.Hoehe, bildQuer, mmZuPt(10)
	}
	if quer && b < h {
		b, h = h, b
	}
	b, h = min(b, pdf.MaxSeite), min(h, pdf.MaxSeite)
	if 2*rand >= min(b, h) { // ein Rand ohne Fläche (unsinnige Angabe) gilt nicht
		rand = 0
	}
	return pdf.Seite{Breite: b, Hoehe: h, Rand: rand, DPI: 96 * faktor}
}

// druckAbholen nimmt das Ergebnis an (Ereignisschleife). Rückgabe: ob eins kam.
func (e *editor) druckAbholen() bool {
	select {
	case err := <-e.druck.antwort: // nil-Kanal: default
		e.druck.laeuft = false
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
		if err := <-e.druck.antwort; err != nil && !errors.Is(err, portal.ErrAbgebrochen) && !errors.Is(err, portal.ErrDruckUnbestaetigt) {
			fmt.Fprintf(fehlerAusgabe, i18n.T("Could not print: %v")+"\n", strings.TrimRight(exportFehlerText(err, ""), ".")) // übersetzt (Q-10)
		}
	case <-time.After(frist):
		fmt.Fprintln(fehlerAusgabe, i18n.T("Printing was not finished when the window closed; the print job may be lost."))
	}
	e.druck.laeuft = false
}

// druckFrist: so lange wartet das Zerstören auf einen bestätigten Druck.
var druckFrist = 10 * time.Second

// druckFaktor ist der Faktor der Auflösung (mal 96 dpi): Faktor des Originals mal wirksamer Ausgabeskala. So bleibt die
// Seite so groß wie bei 100 % (ADR-0056 Punkt 3, ADR-0059 Nachtrag 3 Punkt 3).
func druckFaktor(d *document.Dokument) float64 {
	return float64(document.KantenFaktor(d.OriginalGroesse())) * d.AusgabeFaktor()
}
