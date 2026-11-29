// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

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

// druckZustand ist der Zustand des Druckens: höchstens einer zugleich.
type druckZustand struct {
	laeuft  bool
	antwort chan error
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
func (e *editor) druckGrau() string {
	switch {
	case e.druck.laeuft:
		return i18n.T("Printing is still being prepared. Please wait a moment.")
	case e.exportOffen || e.oeffnenOffen || e.unter.offen || e.mexp.dialog:
		return i18n.T("Another file dialog is open. Close it first.")
	}
	return ""
}

// druckStarten prüft, nimmt einen Abzug des Dokuments und startet Dialog und Druck in einer Goroutine (ADR-0057 Punkt 2).
func (e *editor) druckStarten() {
	if grund := e.druckGrau(); grund != "" {
		e.meldeNebenbei(grund, false)
		return
	}
	e.s.TextBestaetigen()
	if e.s.Zieht() || e.wechsel.laedt || e.s.SpeichernLaeuft() {
		e.meldeNebenbei(i18n.T("Could not print: finish the current action first."), true)
		return
	}
	if err := render.Pruefe(e.s.D); err != nil && !e.ohneGrenze {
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
	e.druck.laeuft = true
	titel := e.titel
	if titel == "" {
		titel = "Schnapp"
	}
	ctx, ch, wecker := e.exportCtx, e.druck.antwort, e.wecker
	go func() {
		ch <- druckeDokument(ctx, d, titel)
		if wecker != nil {
			wecker.Anfordern()
		}
	}()
}

// druckeDokument zeigt den Dialog, rendert nach der Wahl das PDF in eine anonyme Speicherdatei und sendet es. Läuft in
// einer Goroutine, ohne Zustand des Editors.
func druckeDokument(ctx context.Context, d *document.Dokument, titel string) error {
	gr := d.Groesse()
	wahl, err := druckVorbereiten(ctx, titel, gr.X > gr.Y)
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
	seite := druckSeite(wahl, gr.X > gr.Y, float64(document.KantenFaktor(d.OriginalGroesse())))
	if err := pdf.SchreibeBild(f, bild, seite); err != nil {
		return err
	}
	if _, err := f.Seek(0, 0); err != nil {
		return err
	}
	return druckSenden(ctx, titel, int(f.Fd()), wahl.Token)
}

// mmZuPt rechnet Millimeter in Punkt.
func mmZuPt(mm float64) float64 { return mm * 72 / 25.4 }

// druckSeite macht aus der Wahl im Dialog die Seite (ADR-0057 Punkt 3): Papier in pt, quer getauscht, falls hochkant
// gemeldet; größter Rand; Bild höchstens bei 96 dpi mal faktor. Ohne brauchbares Papier: A4 nach dem Bild, Rand 10 mm.
func druckSeite(w portal.Druckwahl, bildQuer bool, faktor float64) pdf.Seite {
	b, h, quer, rand := mmZuPt(w.BreiteMM), mmZuPt(w.HoeheMM), w.Quer, mmZuPt(w.RandMM)
	if b <= 0 || h <= 0 {
		b, h, quer, rand = pdf.A4.Breite, pdf.A4.Hoehe, bildQuer, mmZuPt(10)
	}
	if quer != (b > h) {
		b, h = h, b
	}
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
	switch {
	case err == nil:
		e.meldeNebenbei(i18n.T("Sent to the printer."), false)
	case errors.Is(err, portal.ErrAbgebrochen), errors.Is(err, context.Canceled):
	case errors.Is(err, portal.ErrKeinPortal):
		diagnoseEditor("Drucken: %v", err)
		e.meldeNebenbei(i18n.T("No print dialog available (desktop portal missing)."), true)
	default:
		diagnoseEditor("Drucken: %v", err)
		e.meldeNebenbei(fmt.Sprintf(i18n.T("Could not print: %v"), strings.TrimRight(exportFehlerText(err, ""), ".")), true)
	}
}
