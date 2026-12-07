// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"gioui.org/gesture"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/export"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/portal"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// Einstellungen exportieren und importieren (ADR-0064, Karte #425): zwei Knöpfe unten in der Spalte der Reiter der
// Einstellungstafel. Export schreibt das Archiv (settings.PackeArchiv) in eine neue Datei; Import liest eines, prüft es
// ganz und zeigt in der Tafel, was es ändern würde, bevor settings.SchreibeImport schreibt. Die Agenten-Freigaben gehen
// nur mit eigenem Kästchen mit, und dann nur per Mausklick nach der Sperre wie im Agenten-Dialog (freigabe).

// archivDateiname ist der Vorschlag im Speichern-Dialog.
const archivDateiname = "schnapp-settings.json"

// Nähte für Tests.
var (
	archivDialogSpeichern = func(ctx context.Context, a portal.Anfrage) (portal.Ergebnis, error) {
		d, err := portal.Neu()
		if err != nil {
			return portal.Ergebnis{}, err
		}
		defer d.Close()
		return d.Speichern(ctx, a)
	}
	archivDialogOeffnen = oeffnenDialog
	archivPacken        = settings.PackeArchiv
	archivOrte          = settings.Orte
	archivJetzt         = time.Now
	// archivSchreiben legt das Archiv privat (0600) und atomar an; ein vorhandenes Ziel hat der Dialog bestätigt.
	archivSchreiben = func(pfad string, daten []byte) error {
		return export.SchreibeAtomarPrivat(pfad, func(w io.Writer) error {
			_, err := w.Write(daten)
			return err
		})
	}
)

// archivZustand gehört zur Tafel.
type archivZustand struct {
	dialog   chan archivAntwort // Antwort des offenen Dateidialogs
	offen    bool               // ein Dateidialog ist offen
	vor      *archivVorschau    // offene Vorschau eines Imports; nil: die Reiter
	hinweis  string             // Erfolg im Fuß (nicht rot), bis zur nächsten Handlung
	exportK  widget.Clickable
	importK  widget.Clickable
	exportR  image.Rectangle // Lage beim letzten Zeichnen (Fensterpixel; Tests und Drehbücher)
	importR  image.Rectangle
	tafelNeu bool // nach dem Import: die Tafel liest ihre Werte beim nächsten Auswerten frisch
}

type archivAntwort struct {
	importieren bool
	ergebnis    portal.Ergebnis
	err         error
}

// archivVorschau ist die offene Vorschau eines Imports.
type archivVorschau struct {
	archiv     settings.Archiv
	orte       settings.ImportOrte
	mitAgenten bool
	v          settings.Vorschau
	frei       freigabe // Sperre des Knopfs „Import“, solange das Kästchen an ist; folgt dem Fensterfokus
	// kastenSichtbar: der Kasten der Freigaben lag beim letzten Zeichnen ganz im Inhalt (sonst schaltet das Kästchen nicht).
	kastenSichtbar bool
	// verwirft: in den Reitern gab es ungespeicherte Änderungen; der Import liest danach frisch (die Vorschau sagt es).
	verwirft  bool
	fokus     int // 0 Kästchen (nur mit Agenten), 1 Abbrechen, 2 Import
	kaestchen widget.Clickable
	abbrechen widget.Clickable
	// Knopf „Import“ als gesture.Click: Drücken und Loslassen gehen mit ihrer Zeit an frei (wie der Agenten-Dialog).
	importG gesture.Click
	// Lagen beim letzten Zeichnen (Fensterpixel).
	kaestchenR, abbrechenR, importR image.Rectangle
}

// archivExportStarten öffnet den Speichern-Dialog.
func (e *editor) archivExportStarten() { e.archivDialogStarten(false) }

// archivImportStarten öffnet den Öffnen-Dialog.
func (e *editor) archivImportStarten() { e.archivDialogStarten(true) }

func (e *editor) archivDialogStarten(importieren bool) {
	a := &e.einst.arch
	if a.offen || a.vor != nil || e.dateidialogOffen() {
		return
	}
	e.einst.fehler, a.hinweis = "", ""
	a.offen = true
	if a.dialog == nil {
		a.dialog = make(chan archivAntwort, 1)
	}
	filter := []portal.Filter{{Name: i18n.T("Schnapp settings"), Globs: []string{"*.json"}, MIMEs: []string{"application/json"}}}
	anfrage := portal.Anfrage{Titel: i18n.T("Export settings"), Dateiname: archivDateiname, Filter: filter}
	dialog := archivDialogSpeichern
	if importieren {
		anfrage = portal.Anfrage{Titel: i18n.T("Import settings"), Filter: filter}
		dialog = archivDialogOeffnen
	}
	ctx, ch, wecker := e.exportCtx, a.dialog, e.wecker
	if ctx == nil {
		ctx = context.Background()
	}
	go func() {
		r := archivAntwort{importieren: importieren}
		r.ergebnis, r.err = dialog(ctx, anfrage)
		ch <- r
		if wecker != nil {
			wecker.Anfordern() // erst nach dem Ablegen der Antwort (F-231)
		}
	}()
}

// archivAbholen nimmt die Antwort des Dialogs in der Ereignisschleife an; Rückgabe: ob eine kam.
func (e *editor) archivAbholen() bool {
	a := &e.einst.arch
	select {
	case r := <-a.dialog: // nil-Kanal: default
		a.offen = false
		e.archivGewaehlt(r)
		return true
	default:
		return false
	}
}

// archivGewaehlt wertet die Wahl aus. Ist die Tafel inzwischen zu (Kritik #425 K-8, F-1362), schreibt ein Export
// trotzdem und meldet sich in der Fußzeile des Editors; ein Import sagt, dass er neu zu starten ist.
func (e *editor) archivGewaehlt(r archivAntwort) {
	t := &e.einst
	switch {
	case errors.Is(r.err, portal.ErrAbgebrochen), errors.Is(r.err, context.Canceled):
		return
	}
	fehler := func(s string) {
		if t.offen {
			t.fehler = s
		} else {
			e.meldeNebenbei(s, true)
		}
	}
	if r.err != nil {
		if errors.Is(r.err, portal.ErrKeinPortal) {
			fehler(i18n.T("No file dialog available (desktop portal missing)."))
		} else {
			diagnoseEditor("Einstellungen-Archiv: %v", r.err)
			fehler(i18n.T("Could not show the file dialog."))
		}
		return
	}
	pfad, err := portal.URIZuPfad(r.ergebnis.URI)
	if err != nil {
		fehler(i18n.T("Only local files can be used."))
		return
	}
	switch {
	case !t.offen && r.importieren:
		e.meldeNebenbei(i18n.T("The settings panel was closed; start the import again from File → Settings…"), false)
	case !t.offen:
		e.archivSchreibenNach(pfad)
		if t.fehler != "" {
			e.meldeNebenbei(t.fehler, true)
			t.fehler = ""
		} else {
			e.meldeNebenbei(t.arch.hinweis, false)
			t.arch.hinweis = ""
		}
	case r.importieren:
		e.archivLesen(pfad)
	default:
		e.archivSchreibenNach(pfad)
	}
}

// archivZielGesperrt: Das Archiv gehört weder in den Ordner der Einstellungen (es ersetzte dort eine Datei durch JSON)
// noch in die Ablage der Bibliothek.
func (e *editor) archivZielGesperrt(pfad string) string {
	echt := pfad
	if r, err := filepath.EvalSymlinks(pfad); err == nil {
		echt = r
	}
	if o, err := archivOrte(); err == nil && (inOrdner(o.Ordner, echt) || gleicheDatei(filepath.Dir(pfad), o.Ordner) ||
		gleicheDatei(filepath.Dir(echt), o.Ordner)) {
		return i18n.T("Choose a place outside the settings folder.")
	}
	if e.bib != nil && e.bib.Bibliothek != nil {
		if ab := e.bib.Bibliothek.Orte.Ablage; inOrdner(ab, pfad) || inOrdner(ab, echt) {
			return i18n.T("Choose a place outside the library; the library keeps its captures itself.")
		}
	}
	return ""
}

// archivSchreibenNach packt die Einstellungen und schreibt sie nach pfad.
func (e *editor) archivSchreibenNach(pfad string) {
	t := &e.einst
	if portal.UnterDokumentenPortal(pfad) {
		// F-196, F-1604: Das Portal gewährt genau diese eine Datei; eine angehängte Endung hätte kein Schreibrecht.
		if !strings.EqualFold(filepath.Ext(pfad), ".json") {
			diagnoseEditor("Einstellungs-Archiv: Pfad unter dem Dokumenten-Portal, keine Endung angehängt")
		}
	} else if !strings.EqualFold(filepath.Ext(pfad), ".json") {
		pfad += ".json"
		// Nur der Name ohne Endung war bestätigt: ein vorhandenes Ziel nicht still ersetzen (wie der Export, A-1).
		if err := export.PruefeAngehaengt(pfad, true); err != nil {
			t.fehler = exportFehlerText(err, filepath.Base(pfad))
			return
		}
	}
	if s := e.archivZielGesperrt(pfad); s != "" {
		t.fehler = s
		return
	}
	// Der Stil je Werkzeug steht sonst erst beim Schließen in tools.ini (Kritik #425 K-3, F-1357).
	// Scheitert das (nur lesbarer Ordner), exportiert er trotzdem den Stand der Platte und sagt es (Verify V-4, F-1370).
	stileFehler := e.werkzeugStileSichern()
	daten, err := archivPacken()
	if err != nil {
		t.fehler = archivFehlerText(i18n.T("Could not export the settings: %v"), err)
		return
	}
	if err := archivSchreiben(pfad, daten); err != nil {
		t.fehler = exportFehlerText(err, filepath.Base(pfad))
		return
	}
	t.arch.hinweis = fmt.Sprintf(i18n.T("Settings exported to %s."), filepath.Base(pfad))
	if stileFehler != nil {
		t.arch.hinweis += " " + fmt.Sprintf(i18n.T("The tool styles of this window could not be saved first (%v); the archive has those on disk."), fehlerGrund(stileFehler))
	}
}

// archivDateiLesen liest höchstens settings.MaxArchiv+1 Bytes aus einer regulären Datei, ohne an einem FIFO zu hängen.
func archivDateiLesen(pfad string) ([]byte, error) {
	f, err := os.OpenFile(pfad, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil {
		return nil, err
	} else if !info.Mode().IsRegular() {
		return nil, settings.ErrArchivFormat
	}
	return io.ReadAll(io.LimitReader(f, settings.MaxArchiv+1))
}

// archivLesen liest und prüft das Archiv pfad und öffnet die Vorschau.
func (e *editor) archivLesen(pfad string) {
	t := &e.einst
	// Der Stil je Werkzeug kommt vorher in tools.ini, damit die Sicherung ihn trägt (Kritik #425 K-3, F-1357).
	if err := e.werkzeugStileSichern(); err != nil {
		t.fehler = fmt.Sprintf(i18n.T("Could not import the settings: %v"), fehlerGrund(err))
		return
	}
	daten, err := archivDateiLesen(pfad)
	var a settings.Archiv
	if err == nil {
		a, err = settings.LiesArchiv(daten)
	}
	var orte settings.ImportOrte
	if err == nil {
		orte, err = archivOrte()
	}
	var v settings.Vorschau
	if err == nil {
		v, err = a.VorschauFuer(orte, false)
	}
	if err != nil {
		t.fehler = archivFehlerText(i18n.T("Could not import the settings: %v"), err)
		return
	}
	// Fokus auf „Cancel“, nie auf dem Kästchen (Kritik #425 K-1, F-1355). Eine offene Auswahlliste der Tafel schließt,
	// die Vorschau liegt sonst darunter; ungespeicherte Änderungen der Reiter nennt die Vorschau (K-8).
	t.arch.vor = &archivVorschau{archiv: a, orte: orte, v: v, fokus: 1, frei: freigabe{fokussiert: true},
		verwirft: len(settings.Unterschiede(t.geladen, t.wert)) > 0}
	if e.menue.offen && istListe(e.menue.welches) {
		e.menue.offen = false
	}
}

// archivFehlerText ist der Fehler eines Imports für den Fuß: Bei einer ungültigen Datei des Archivs steht die Warnung
// ihres Lesers da (schon übersetzt, mit Name und Zeile), sonst der übersetzte Grund.
func archivFehlerText(format string, err error) string {
	var df *settings.ArchivDateiFehler
	if errors.As(err, &df) {
		grund := df.Grund
		if df.Err != nil {
			grund = df.Name + ": " + fehlerGrund(df.Err)
		}
		return fmt.Sprintf(format, grund)
	}
	return fmt.Sprintf(format, fehlerGrund(err))
}

// archivKaestchen schaltet „Also import agent permissions“ und rechnet die Vorschau neu. Eingeschaltet beginnt die
// Sperre des Knopfs „Import“ neu (freigabe), wie beim Erscheinen des Agenten-Dialogs.
func (e *editor) archivKaestchen() {
	t := &e.einst
	p := t.arch.vor
	if p == nil || len(p.v.Agenten) == 0 {
		return
	}
	if !p.kastenSichtbar { // die Liste „alt → neu“ muss ganz zu sehen sein (Kritik #425 K-1, F-1355)
		t.fehler = i18n.T("Make the window larger to see all agent permissions before taking them over.")
		return
	}
	v, err := p.archiv.VorschauFuer(p.orte, !p.mitAgenten)
	if err != nil {
		t.fehler = archivFehlerText(i18n.T("Could not import the settings: %v"), err)
		return
	}
	p.mitAgenten, p.v = !p.mitAgenten, v
	p.frei = freigabe{fokussiert: p.frei.fokussiert}
	p.frei.bild(archivJetzt())
}

// importBereit meldet, ob „Import“ etwas tun würde.
func (p *archivVorschau) importBereit() bool { return p != nil && p.v.Aendert() }

// archivImportieren schreibt die Vorschau. perZeiger: ein gültiger Klick nach der Sperre (nur dann mit Agenten).
func (e *editor) archivImportieren(perZeiger bool) {
	t := &e.einst
	p := t.arch.vor
	if !p.importBereit() || (p.mitAgenten && !perZeiger) {
		return
	}
	// Vor dem Schreiben neu rechnen: hat ein anderes Fenster inzwischen geschrieben, zeigt die Tafel die neue Vorschau,
	// statt eine Änderung (etwa einen Widerruf einer Freigabe) zu überschreiben (Kritik #425 K-5, F-1359).
	frisch, err := p.archiv.VorschauFuer(p.orte, p.mitAgenten)
	if err != nil { // ohne frische Vorschau nicht aus dem alten Stand schreiben (Verify 03.12. V-3, F-1369)
		t.fehler = archivFehlerText(i18n.T("Could not import the settings: %v"), err)
		return
	}
	if !frisch.Gleich(p.v) {
		// Geändert: das Kästchen geht aus und die Vorschau ohne fremde Freigaben gilt. Wer sie übernehmen will, schaltet
		// es bewusst neu ein — dann mit Sichtprüfung und neuer Sperre (Verify 03.12. V-1, F-1367).
		if p.mitAgenten {
			if ohne, err := p.archiv.VorschauFuer(p.orte, false); err == nil {
				frisch = ohne
			} else {
				t.arch.vor = nil
				t.fehler = archivFehlerText(i18n.T("Could not import the settings: %v"), err)
				return
			}
		}
		p.v, p.mitAgenten = frisch, false
		p.frei = freigabe{fokussiert: p.frei.fokussiert}
		t.fehler = i18n.T("The settings changed in the meantime; check the preview again.")
		return
	}
	gesichert, err := settings.SchreibeImport(p.v, p.orte)
	if err != nil {
		t.fehler = archivFehlerText(i18n.T("Could not import the settings: %v"), err)
		return
	}
	t.arch.vor = nil
	// Wirkung im laufenden Fenster (ADR-0064 Punkt 3): Paletten, Schnellstile, Werkzeugstile, die Schalter des Menüs.
	e.stileLaden()
	e.farbfelderLaden()
	e.werkzeugStileLaden()
	e.mauszeiger = ladeMauszeiger() && !probeLeisteAus // wie beim Öffnen (ADR-0043 Nachtrag 1 Punkt 6, Verify V-6)
	if e.unten.l != nil && !probeLeisteAus {
		e.unten.an = ladeLeiste()
	}
	if !probeLeisteAus { // Namen und Gruppen der Werkzeugleiste (ADR-0031 Nachtrag 20 Punkt 5)
		e.werkzeugleisteUebernehmen(ladeWerkzeugleiste())
	}
	t.arch.tafelNeu = true
	t.arch.hinweis = i18n.T("Settings imported.")
	if gesichert > 0 {
		t.arch.hinweis = i18n.T("Settings imported. The replaced files were kept as *.vor-import.")
	}
}

// archivAbbrechen schließt die Vorschau ohne zu schreiben.
func (t *tafel) archivAbbrechen() {
	t.arch.vor = nil
	t.fehler = ""
}

// archivTaste wertet eine Taste in der Vorschau aus: Tab/Umschalt+Tab wandern, Leertaste/Enter lösen das Ziel aus,
// Esc bricht ab. „Import“ geht per Taste nur ohne Agenten-Freigaben (ADR-0064 Punkt 3).
func (e *editor) archivTaste(name key.Name, mod key.Modifiers) {
	t := &e.einst
	p := t.arch.vor
	erstes := 1
	if len(p.v.Agenten) > 0 {
		erstes = 0
	}
	switch name {
	case key.NameEscape:
		t.archivAbbrechen()
	case key.NameTab:
		schritt := 1
		if mod.Contain(key.ModShift) {
			schritt = -1
		}
		n := 3 - erstes
		p.fokus = erstes + ((p.fokus-erstes+schritt)%n+n)%n
	case key.NameSpace, key.NameReturn, key.NameEnter:
		switch p.fokus {
		case 0:
			if name == key.NameSpace {
				e.archivKaestchen()
			}
		case 1:
			t.archivAbbrechen()
		case 2:
			if p.mitAgenten {
				t.fehler = i18n.T("Click “Import” to take over the agent permissions.")
				return
			}
			e.archivImportieren(false)
		}
	}
}

// lageText ist die Spalte „was geschieht“ einer Datei in der Vorschau.
func lageText(l settings.Lage) string {
	switch l {
	case settings.LageErsetzt:
		return i18n.T("replaced")
	case settings.LageGleich:
		return i18n.T("unchanged")
	}
	return i18n.T("not in the archive – stays")
}

// zeichneArchivKnoepfe zeichnet „Export…“ und „Import…“ unten in der Spalte der Reiter (spalte: deren Fläche in
// Tafelkoordinaten). In der Vorschau und bei offenem Dialog sind sie grau.
func (e *editor) zeichneArchivKnoepfe(gtx layout.Context, spalte image.Rectangle, fenster func(image.Rectangle) image.Rectangle) {
	a := &e.einst.arch
	dp := gtx.Dp
	h := dp(30)
	an := !a.offen && a.vor == nil && !e.dateidialogOffen()
	ir := image.Rect(spalte.Min.X+dp(10), spalte.Max.Y-dp(14)-h, spalte.Max.X-dp(10), spalte.Max.Y-dp(14))
	er := ir.Sub(image.Pt(0, h+dp(8)))
	if er.Min.Y < spalte.Min.Y+dp(14)+int(reiterAnzahl)*dp(38) { // zu niedrig: unter die Reiter passt nichts
		a.exportR, a.importR = image.Rectangle{}, image.Rectangle{}
		return
	}
	for _, kk := range []struct {
		c *widget.Clickable
		r image.Rectangle
		s string
	}{{&a.exportK, er, i18n.T("Export…")}, {&a.importK, ir, i18n.T("Import…")}} {
		g := farbeLinie
		if an && kk.c.Hovered() {
			g = farbeGrund
		}
		paint.FillShape(gtx.Ops, g, clip.Rect(kk.r).Op())
		c := farbeText
		if !an {
			c = farbeNebentext
		}
		s := e.tafelText(gtx, kk.s, unit.Sp(13), c, kk.r.Dx()-dp(12), 1, false)
		s.setze(gtx, kk.r.Min.Add(kk.r.Size().Sub(s.groesse).Div(2)))
		if an {
			tafelKnopf(gtx, kk.c, kk.r)
		}
	}
	a.exportR, a.importR = fenster(er), fenster(ir)
}

// zeichneArchivVorschau zeichnet die Vorschau eines Imports in die Fläche inhalt (Tafelkoordinaten). Die Freigaben
// stehen zuerst, dann die Dateien, dann (gekürzt) die übergangenen Namen; was unten nicht mehr passt, ist
// abgeschnitten. Das Kästchen schaltet nur, wenn der Kasten der Freigaben ganz im Inhalt lag (Kritik #425 K-1).
func (e *editor) zeichneArchivVorschau(gtx layout.Context, inhalt image.Rectangle, fenster func(image.Rectangle) image.Rectangle,
	ring func(image.Rectangle)) {
	p := e.einst.arch.vor
	dp := gtx.Dp
	ic := clip.Rect(inhalt).Push(gtx.Ops)
	defer ic.Pop()
	x0 := inhalt.Min.X + dp(20)
	breite := inhalt.Max.X - x0 - dp(24)
	y := inhalt.Min.Y + dp(20)
	k := e.tafelText(gtx, i18n.T("IMPORT SETTINGS"), unit.Sp(11), farbeNebentext, breite, 1, true)
	k.setze(gtx, image.Pt(x0, y))
	y += k.groesse.Y + dp(10)
	einl := i18n.T("Nothing is written until you confirm with “Import”. Every replaced file is kept as *.vor-import next to it.")
	if p.verwirft {
		einl += " " + i18n.T("Unsaved changes in the tabs are discarded.")
	}
	ei := e.tafelText(gtx, einl, unit.Sp(12), farbeNebentext, min(breite, dp(480)), 0, false)
	ei.setze(gtx, image.Pt(x0, y))
	y += ei.groesse.Y + dp(14)
	p.kaestchenR, p.kastenSichtbar = image.Rectangle{}, false
	if len(p.v.Agenten) > 0 {
		// Agenten-Freigaben: Kasten wie die Warnungen, Schlüssel für Schlüssel, Kästchen voreingestellt aus.
		var zeilen []string
		for _, a := range p.v.Agenten {
			zeilen = append(zeilen, fmt.Sprintf("[agents] %s: %s → %s", a.Schluessel, a.Alt, a.Neu))
		}
		if p.v.AgentenDatei != "" {
			zeilen = append(zeilen, i18n.T("Also written: the settings file that “schnapp mcp” reads."))
		}
		wb := min(breite, dp(560))
		kopf := e.tafelText(gtx, i18n.T("The archive has other agent permissions than yours:"), unit.Sp(12), farbeText, wb-dp(30), 0, true)
		liste := e.tafelText(gtx, strings.Join(zeilen, "\n"), unit.Sp(12), farbeText, wb-dp(30), 0, false)
		kh := dp(tafelFeldDp)
		hr := image.Rect(x0, y, x0+wb, y+dp(10)+kopf.groesse.Y+dp(6)+liste.groesse.Y+dp(10)+kh+dp(10))
		paint.FillShape(gtx.Ops, farbeWarnGrund, clip.Rect(hr).Op())
		paint.FillShape(gtx.Ops, farbeAkzent, clip.Rect(image.Rect(hr.Min.X, hr.Min.Y, hr.Min.X+dp(3), hr.Max.Y)).Op())
		ty := hr.Min.Y + dp(10)
		kopf.setze(gtx, image.Pt(hr.Min.X+dp(14), ty))
		ty += kopf.groesse.Y + dp(6)
		liste.setze(gtx, image.Pt(hr.Min.X+dp(14), ty))
		ty += liste.groesse.Y + dp(10)
		kb := dp(18)
		kr := image.Rect(hr.Min.X+dp(14), ty+(kh-kb)/2, hr.Min.X+dp(14)+kb, ty+(kh-kb)/2+kb)
		zeichneKaestchen(gtx, kr, p.mitAgenten)
		tt := e.tafelText(gtx, i18n.T("Also import agent permissions"), unit.Sp(14), farbeText, hr.Max.X-kr.Max.X-dp(24), 1, false)
		tt.setze(gtx, image.Pt(kr.Max.X+dp(10), ty+(kh-tt.groesse.Y)/2))
		zr := image.Rect(kr.Min.X, ty, kr.Max.X+dp(10)+tt.groesse.X, ty+kh) // Klickfläche: Kästchen samt Text
		if p.fokus == 0 {
			ring(zr)
		}
		p.kastenSichtbar = hr.In(inhalt)
		if p.kastenSichtbar {
			tafelKnopf(gtx, &p.kaestchen, zr)
			p.kaestchenR = fenster(zr)
		}
		y = hr.Max.Y + dp(8)
		if !p.mitAgenten {
			s := e.tafelText(gtx, i18n.T("Without it, your own agent permissions stay."), unit.Sp(12), farbeNebentext, breite, 0, false)
			s.setze(gtx, image.Pt(x0, y))
			y += s.groesse.Y
		}
		y += dp(14)
	}
	spalte := x0 + min(dp(180), breite/2)
	for _, d := range p.v.Dateien {
		n := e.tafelText(gtx, d.Name, unit.Sp(14), farbeText, spalte-x0-dp(8), 1, false)
		n.setze(gtx, image.Pt(x0, y))
		c := farbeNebentext
		if d.Lage == settings.LageErsetzt {
			c = farbeAkzent
		}
		l := e.tafelText(gtx, lageText(d.Lage), unit.Sp(14), c, inhalt.Max.X-spalte-dp(24), 1, false)
		l.setze(gtx, image.Pt(spalte, y))
		y += max(n.groesse.Y, l.groesse.Y) + dp(8)
	}
	if len(p.archiv.Unbekannt) > 0 {
		s := fmt.Sprintf(i18n.T("Skipped (unknown to this version): %s"), strings.Join(p.archiv.Unbekannt, ", "))
		if p.archiv.UnbekanntMehr > 0 {
			s += " " + fmt.Sprintf(i18n.T("and %d more"), p.archiv.UnbekanntMehr)
		}
		u := e.tafelText(gtx, s, unit.Sp(12), farbeNebentext, breite, 2, false)
		u.setze(gtx, image.Pt(x0, y+dp(4)))
	}
}

// zeichneArchivFuss zeichnet den Fuß der Vorschau: „Cancel“ und „Import“ rechts (Lagen ab, ok wie die Tafel).
// „Import“ ist grau, solange es nichts ändern würde oder die Sperre läuft.
func (e *editor) zeichneArchivFuss(gtx layout.Context, ab, ok image.Rectangle, fenster func(image.Rectangle) image.Rectangle,
	ring func(image.Rectangle)) {
	p := e.einst.arch.vor
	jetzt := archivJetzt()
	gesperrt := p.mitAgenten && p.frei.gesperrt(jetzt)
	if gesperrt {
		gtx.Execute(op.InvalidateCmd{At: p.frei.sperreBis})
	}
	bereit := p.importBereit() && !gesperrt
	// Abbrechen
	g := farbeLinie
	if p.abbrechen.Hovered() {
		g = farbeGrund
	}
	paint.FillShape(gtx.Ops, g, clip.Rect(ab).Op())
	s := e.tafelText(gtx, i18n.T("Cancel"), unit.Sp(14), farbeText, ab.Dx(), 1, false)
	s.setze(gtx, ab.Min.Add(ab.Size().Sub(s.groesse).Div(2)))
	if p.fokus == 1 {
		ring(ab)
	}
	tafelKnopf(gtx, &p.abbrechen, ab)
	// Import
	g, c := farbeAuswahl, farbeWeiss
	if !bereit {
		g, c = farbeLinie, farbeNebentext
	}
	paint.FillShape(gtx.Ops, g, clip.Rect(ok).Op())
	s = e.tafelText(gtx, i18n.T("Import"), unit.Sp(14), c, ok.Dx(), 1, false)
	s.setze(gtx, ok.Min.Add(ok.Size().Sub(s.groesse).Div(2)))
	if p.fokus == 2 {
		ring(ok)
	}
	t := op.Offset(ok.Min).Push(gtx.Ops)
	cl := clip.Rect(image.Rectangle{Max: ok.Size()}).Push(gtx.Ops)
	p.importG.Add(gtx.Ops)
	if bereit {
		pointer.CursorPointer.Add(gtx.Ops)
	}
	cl.Pop()
	t.Pop()
	p.abbrechenR, p.importR = fenster(ab), fenster(ok)
}

// archivAuswerten verarbeitet Klicks der Knöpfe und der Vorschau (vor dem Zeichnen, in einstellungenAuswerten).
// Rückgabe: true, wenn die Vorschau offen ist und die übrigen Ereignisse der Tafel nicht gelten.
func (e *editor) archivAuswerten(gtx layout.Context) bool {
	t := &e.einst
	a := &t.arch
	if a.tafelNeu {
		a.tafelNeu = false
		hinweis := a.hinweis
		e.einstellungenOeffnen(gtx) // frisch gelesen: die Tafel zeigt den eingespielten Stand
		a.hinweis = hinweis
	}
	if a.exportK.Clicked(gtx) {
		e.archivExportStarten()
	}
	if a.importK.Clicked(gtx) {
		e.archivImportStarten()
	}
	p := a.vor
	if p == nil {
		return false
	}
	jetzt := archivJetzt()
	p.frei.bild(jetzt)
	if p.kaestchen.Clicked(gtx) {
		p.fokus = 0
		e.archivKaestchen()
	}
	if p.abbrechen.Clicked(gtx) {
		t.archivAbbrechen()
		return true
	}
	for {
		k, ok := p.importG.Update(gtx.Source)
		if !ok {
			break
		}
		switch k.Kind {
		case gesture.KindPress:
			p.frei.druck(jetzt)
		case gesture.KindCancel:
			p.frei.abbruch()
		case gesture.KindClick:
			if !p.mitAgenten || p.frei.klick(jetzt) {
				p.fokus = 2
				e.archivImportieren(true)
				return true
			}
		}
	}
	return true
}
