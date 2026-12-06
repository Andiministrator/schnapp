// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/export"
	"github.com/Andiministrator/schnapp/internal/fileformat"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/portal"
	"github.com/Andiministrator/schnapp/internal/render"
)

// Export mehrerer markierter Aufnahmen in einen Ordner (ADR-0055): Kontextmenü der Markierung (Leiste und Ansicht) und
// Menü Bearbeiten der Ansicht. Der Dialog wählt einen Ordner und das Format; geschrieben wird in einer Goroutine, Esc
// hält zwischen zwei Aufnahmen an.

// mehrExport ist der Zustand des Exports mehrerer: höchstens einer zugleich (Dialog oder Schreiben).
type mehrExport struct {
	dialog  bool     // der Ordnerdialog ist offen
	laeuft  bool     // das Schreiben läuft
	rels    []string // die Aufnahmen, relativ zur Ablage, in der Reihenfolge der Liste
	antwort chan mehrExportAntwort
	abbruch *atomic.Bool
	fertig  chan struct{} // geschlossen, wenn das Schreiben endet (Zerstören wartet darauf)
}

// mehrExportAntwort ist die Antwort des Dialogs (ergebnis/err) oder das Ende des Schreibens (ende).
type mehrExportAntwort struct {
	ergebnis portal.Ergebnis
	err      error
	ende     *mehrExportEnde
}

// mehrExportEnde ist das Ergebnis des Schreibens.
type mehrExportEnde struct {
	ordner         string // Name des Ordners (ohne Pfad, F-661)
	format         export.Format
	n              int
	geschrieben    int
	zuGross        int // über dem Rechenbudget übersprungen
	fehlgeschlagen int
	err            error // der erste Fehler
	abgebrochen    bool
}

// mehrExportAuftrag ist eine Aufnahme: entweder der Abzug der offenen (d) oder die Datei abs.
type mehrExportAuftrag struct {
	name string // Dateiname ohne Endung
	abs  string
	d    *document.Dokument
	err  error // der Abzug der offenen scheiterte: gescheitert, nie aus der Datei (Kritik 7eb99f1 K-7)
}

// formatAuswahl ist die Kennung der Auswahlliste „Format“ im Dialog.
const formatAuswahl = "format"

// mehrExportDialog zeigt den Ordnerdialog; Naht für Tests (wie exportDialog).
var mehrExportDialog = func(ctx context.Context, a portal.Anfrage) (portal.Ergebnis, error) {
	d, err := portal.Neu()
	if err != nil {
		return portal.Ergebnis{}, err
	}
	defer d.Close()
	return d.Ordner(ctx, a)
}

// exportMehrereFrist: so lange wartet das Zerstören auf die laufende Aufnahme, nachdem es angehalten hat.
var exportMehrereFrist = 5 * time.Second

// exportMehrereGrau sagt, warum der Export mehrerer gerade nicht geht (leer: er geht).
func (e *editor) exportMehrereGrau() string {
	if e.mexp.dialog || e.mexp.laeuft {
		return i18n.T("An export is still running. Please wait a moment, then try again.")
	}
	if e.dateidialogOffen() { // ein Dateidialog zugleich (Kritik 7eb99f1 K-5, 3245c15 K-2, Sitzungs-QA Q-3)
		return i18n.T("Another file dialog is open. Close it first.")
	}
	if e.bib == nil || e.bib.Bibliothek == nil {
		return i18n.T("The library is not available.")
	}
	return ""
}

// exportMehrereStarten öffnet den Ordnerdialog für die Aufnahmen rels (relativ zur Ablage).
func (e *editor) exportMehrereStarten(rels []string) {
	if len(rels) == 0 {
		return
	}
	if grund := e.exportMehrereGrau(); grund != "" {
		e.meldeNebenbei(grund, false)
		return
	}
	e.mexp.dialog, e.mexp.rels = true, append([]string(nil), rels...)
	if e.mexp.antwort == nil {
		e.mexp.antwort = make(chan mehrExportAntwort, 1)
	}
	anfrage := portal.Anfrage{
		Titel: fmt.Sprintf(i18n.N("Export %d capture to folder", "Export %d captures to folder", len(rels)), len(rels)),
		Auswahl: []portal.Auswahl{{ID: formatAuswahl, Name: i18n.T("Format"), Vorgabe: "png", Werte: [][2]string{
			{"png", i18n.T("PNG image")}, {"jpg", i18n.T("JPEG image")}, {"svg", i18n.T("SVG image")}, {"pdf", i18n.T("PDF document")},
			{"gif", i18n.T("GIF image")}, {"webp", i18n.T("WebP image")}}}},
	}
	ctx, ch, wecker := e.exportCtx, e.mexp.antwort, e.wecker
	go func() {
		var r mehrExportAntwort
		r.ergebnis, r.err = mehrExportDialog(ctx, anfrage)
		ch <- r
		if wecker != nil {
			wecker.Anfordern()
		}
	}()
}

// formatAus liefert das Format zur Wahl im Dialog; ohne Wahl PNG (ADR-0055 Punkt 1).
func formatAus(auswahl map[string]string) export.Format {
	switch auswahl[formatAuswahl] {
	case "jpg":
		return export.JPG
	case "svg":
		return export.SVG
	case "pdf":
		return export.PDF
	case "gif":
		return export.GIF
	case "webp":
		return export.WEBP
	}
	return export.PNG
}

// exportMehrereAbholen nimmt eine Antwort an (Dialog oder Ende); Rückgabe: ob eine kam.
func (e *editor) exportMehrereAbholen() bool {
	select {
	case r := <-e.mexp.antwort: // nil-Kanal: default
		if r.ende != nil {
			e.exportMehrereFertig(*r.ende)
		} else {
			e.mexp.dialog = false
			e.exportMehrereGewaehlt(r)
		}
		return true
	default:
		return false
	}
}

// exportMehrereGewaehlt prüft den gewählten Ordner und startet das Schreiben.
func (e *editor) exportMehrereGewaehlt(r mehrExportAntwort) {
	switch {
	case errors.Is(r.err, portal.ErrAbgebrochen), errors.Is(r.err, context.Canceled):
		return
	case errors.Is(r.err, portal.ErrKeinPortal):
		diagnoseEditor("Export mehrerer: %v", r.err)
		e.meldeNebenbei(i18n.T("No file dialog available (desktop portal missing)."), true)
		return
	case r.err != nil:
		e.meldeNebenbei(fmt.Sprintf(i18n.T("Could not export: %v"), exportFehlerText(r.err, "")), true)
		return
	}
	ordner, err := portal.URIZuOrdner(r.ergebnis.URI) // mit Schrägstrich am Ende (Kritik 7eb99f1 K-1)
	if err != nil {
		e.meldeNebenbei(i18n.T("Could not export: only local files can be written."), true)
		return
	}
	if st, err := os.Stat(ordner); err != nil || !st.IsDir() { // ein altes Portal ohne directory lieferte eine Datei (K-8)
		e.meldeNebenbei(i18n.T("Could not export: the chosen target is not a folder."), true)
		return
	}
	if e.bib == nil || e.bib.Bibliothek == nil {
		return
	}
	ablage := e.bib.Bibliothek.Orte.Ablage
	if inOrdner(ablage, filepath.Join(ordner, "x")) { // auch über einen Verweis (ADR-0055 Punkt 4, wie F-1018)
		e.meldeNebenbei(i18n.T("Could not export: choose a folder outside the library."), true)
		return
	}
	f := formatAus(r.ergebnis.Auswahl)
	if e.s.Zieht() { // wie der Export eines Bilds (A-5): ein laufendes Ziehen gehört nicht halb in die Datei
		e.meldeNebenbei(i18n.T("Could not export: finish the current action first."), true)
		return
	}
	// Die offene Aufnahme mit dem Stand, den das Fenster zeigt (ADR-0055 Punkt 2): ein laufender Text gehört dazu.
	auftraege := make([]mehrExportAuftrag, 0, len(e.mexp.rels))
	for _, rel := range e.mexp.rels {
		abs := filepath.Join(ablage, filepath.FromSlash(rel))
		a := mehrExportAuftrag{name: strings.TrimSuffix(filepath.Base(abs), filepath.Ext(abs)), abs: abs}
		if e.istOffen(abs) {
			e.s.TextBestaetigen()
			if d, err := e.s.D.Abzug(); err != nil {
				a.err = err
			} else {
				a.d = d
			}
		}
		auftraege = append(auftraege, a)
	}
	abbruch := new(atomic.Bool)
	fertig := make(chan struct{})
	e.mexp.laeuft, e.mexp.abbruch, e.mexp.fertig = true, abbruch, fertig
	e.meldeNebenbei(fmt.Sprintf(i18n.N("Exporting %d capture… Press Esc to stop.", "Exporting %d captures… Press Esc to stop.",
		len(auftraege)), len(auftraege)), false)
	ch, wecker := e.mexp.antwort, e.wecker
	go func() {
		ende := exportiereMehrere(auftraege, ordner, f, abbruch)
		close(fertig)
		ch <- mehrExportAntwort{ende: &ende}
		if wecker != nil {
			wecker.Anfordern()
		}
	}()
}

// exportiereMehrere schreibt die Aufträge nacheinander in ordner (läuft in einer Goroutine, ohne Zustand des Editors).
func exportiereMehrere(auftraege []mehrExportAuftrag, ordner string, f export.Format, abbruch *atomic.Bool) mehrExportEnde {
	r := mehrExportEnde{ordner: filepath.Base(ordner), format: f, n: len(auftraege)}
	for _, a := range auftraege {
		if abbruch.Load() {
			r.abgebrochen = true
			break
		}
		err := exportiereEine(a, ordner, f)
		switch {
		case err == nil:
			r.geschrieben++
		case errors.Is(err, errZuGross):
			r.zuGross++
		default:
			r.fehlgeschlagen++
			if r.err == nil {
				r.err = err
			}
		}
	}
	return r
}

// errZuGross: Die Aufnahme liegt über dem Rechenbudget (oder ihr SVG über der Grenze der Lupenpixel).
var errZuGross = errors.New("ui: über dem Rechenbudget")

// maxNamensVersuche: so viele Namen („-2“ … „-99“) probiert der Export, bevor er die Aufnahme als gescheitert zählt.
const maxNamensVersuche = 99

// exportiereEine lädt, prüft, rendert einmal in den Speicher und schreibt unter dem ersten freien Namen.
func exportiereEine(a mehrExportAuftrag, ordner string, f export.Format) error {
	if a.err != nil {
		return a.err
	}
	d := a.d
	if d == nil {
		g, err := fileformat.Oeffne(a.abs)
		if err != nil {
			return err
		}
		d = g.Dokument
	}
	if err := pruefeBudget(d); err != nil {
		diagnoseEditor("Export mehrerer %s: %v", a.name, err)
		return errZuGross
	}
	if f == export.SVG {
		if err := fileformat.PruefeSVGExport(d); err != nil {
			diagnoseEditor("Export mehrerer %s: %v", a.name, err)
			return errZuGross
		}
	}
	var buf bytes.Buffer
	if err := export.Schreibe(d, f, &buf); err != nil {
		return err
	}
	inhalt := buf.Bytes()
	for i := 1; i <= maxNamensVersuche; i++ {
		name := a.name
		if i > 1 {
			name += "-" + strconv.Itoa(i)
		}
		err := schreibeNeu(filepath.Join(ordner, name+f.Endung()), func(w io.Writer) error {
			_, err := w.Write(inhalt)
			return err
		})
		if !errors.Is(err, export.ErrZielVorhanden) && !errors.Is(err, fs.ErrExist) {
			return err
		}
	}
	return fmt.Errorf("%w: %s", fs.ErrExist, a.name+f.Endung())
}

// pruefeBudget ist render.Pruefe; Naht für Tests (ein Dokument über dem Budget wäre teuer zu bauen). Export mehrerer
// und Drucken teilen sie.
var pruefeBudget = render.Pruefe

// schreibeNeu legt eine Datei exklusiv neu an (nie ersetzen, ADR-0055 Punkt 3); Naht für Tests.
var schreibeNeu = export.SchreibeOhneErsetzen

// exportMehrereEsc hält einen laufenden Export mehrerer an (Esc) und liefert, ob es das tat.
func (e *editor) exportMehrereEsc() bool {
	if !e.mexp.laeuft || e.mexp.abbruch == nil || e.mexp.abbruch.Load() {
		return false
	}
	e.mexp.abbruch.Store(true)
	e.meldeNebenbei(i18n.T("Stopping the export after the current capture…"), false) // haltend bleibt (Kritik K-2)
	return true
}

// exportMehrereFertig meldet das Ende in der Fußzeile.
func (e *editor) exportMehrereFertig(r mehrExportEnde) {
	e.mexp.laeuft, e.mexp.abbruch, e.mexp.fertig, e.mexp.rels = false, nil, nil, nil
	var teile []string
	if r.abgebrochen {
		teile = append(teile, fmt.Sprintf(i18n.N("Export stopped after %d of %d capture.", "Export stopped after %d of %d captures.",
			r.n), r.geschrieben+r.zuGross+r.fehlgeschlagen, r.n))
	}
	if r.geschrieben > 0 || (r.zuGross+r.fehlgeschlagen == 0 && !r.abgebrochen) { // kein „Exported 0“ nach Esc (K-8)
		teile = append(teile, fmt.Sprintf(i18n.N("Exported %d capture as %s to “%s”.", "Exported %d captures as %s to “%s”.",
			r.geschrieben), r.geschrieben, formatName(r.format), r.ordner))
	}
	if r.zuGross > 0 {
		teile = append(teile, fmt.Sprintf(i18n.N("%d was skipped: too many or too large annotations.",
			"%d were skipped: too many or too large annotations.", r.zuGross), r.zuGross))
	}
	if r.fehlgeschlagen > 0 {
		teile = append(teile, fmt.Sprintf(i18n.N("Could not export %d of %d capture: %v.", "Could not export %d of %d captures: %v.",
			r.n), r.fehlgeschlagen, r.n, strings.TrimRight(exportFehlerText(r.err, ""), "."))) // Mehrzahl nach n (Sitzungs-QA Q-5)
	}
	e.meldeNebenbei(strings.Join(teile, " "), r.fehlgeschlagen > 0 || r.zuGross > 0)
}

// formatName ist der kurze Name des Formats in Meldungen.
func formatName(f export.Format) string {
	switch f {
	case export.JPG:
		return "JPEG"
	case export.SVG:
		return "SVG"
	case export.PDF:
		return "PDF"
	case export.GIF:
		return "GIF"
	case export.WEBP:
		return "WebP"
	}
	return "PNG"
}

// exportMehrereAbwarten läuft beim Zerstören: anhalten, dann höchstens frist auf die laufende Aufnahme warten.
func (e *editor) exportMehrereAbwarten(frist time.Duration) {
	if !e.mexp.laeuft || e.mexp.fertig == nil {
		return
	}
	e.mexp.abbruch.Store(true)
	select {
	case <-e.mexp.fertig:
	case <-time.After(frist):
		fmt.Fprintln(fehlerAusgabe, i18n.T("The export was not finished when the window closed; a temporary file may be left in the target folder."))
	}
}

// bibExportEintrag ist „Export N captures…“ im Menü Bearbeiten der Ansicht: für die Markierung, grau ohne mindestens
// eine markierte oder während eines laufenden Exports (ADR-0055 Punkt 1).
func (e *editor) bibExportEintrag() menueEintrag {
	n := 0
	if e.bibl.r != nil {
		n = len(e.bibl.r.Markierung().Pfade(e.bibl.r.Eintraege()))
	}
	grau := e.exportMehrereGrau()
	if n == 0 && grau == "" {
		grau = i18n.T("Mark captures first (Ctrl+click or Shift+click).")
	}
	return menueEintrag{akt: aktBibExport, text: fmt.Sprintf(i18n.N("Export %d capture…", "Export %d captures…", n), n),
		an: grau == "", erklaerung: grau}
}
