// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Ziehen und Ablegen nach außen (ADR-0061 Teil b, Karte #340): Eine Vorschau der Leiste oder der vollen Ansicht, die
// über ziehSchwelleDp gezogen wird, geht als gerendertes Bild an ein anderes Programm — als image/png (nur eine) und
// als text/uri-list auf PNG-Kopien unter $XDG_CACHE_HOME/schnapp/drag/. Nie die Arbeitsdatei: Sie trägt das Original
// ohne Zuschnitt (ADR-0055 Punkt 6).

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/io/pointer"
	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/export"
	"github.com/Andiministrator/schnapp/internal/fileformat"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/libview"
	"github.com/Andiministrator/schnapp/internal/portal"
)

// ziehSchwelleDp: So weit muss der Zeiger bei gedrückter Taste wandern, bis aus einem Klick ein Ziehen wird.
const ziehSchwelleDp = 8

// ziehWarten: So lange wartet die Antwort an das Ziel höchstens auf das Rendern (ADR-0061 Punkt 4).
var ziehWarten = 20 * time.Second

// ziehGrenze: höchstens so viele Aufnahmen gehen mit einem Ziehen (wie „Im Dateimanager zeigen“, Kritik #340 K-2).
var ziehGrenze = 100 // Variable: Tests setzen eine kleinere Grenze

// ziehAlter: Kopien unter drag/, die älter sind, räumen der Start des Editors und jedes neue Ziehen (ADR-0061 Punkt 5,
// Nachtrag 7).
const ziehAlter = 24 * time.Hour

// ziehSchlussFrist: So lange wartet das Schließen höchstens auf laufendes Rendern eines Ziehens.
var ziehSchlussFrist = 2 * time.Second

// ziehBehalten: So viele Ziehen eines Fensters behalten ihre Kopien höchstens; ein weiteres räumt das älteste
// (ADR-0061 Nachtrag 7). Ziele, die erst spät lesen (Mail beim Senden), haben damit Zeit, ohne dass der Cache wächst.
var ziehBehalten = 20 // Variable: Tests setzen eine kleinere Zahl

// ziehUnterPraefix beginnt den Namen des Unterordners je Ziehen (ADR-0061 Nachtrag 7); nur solche Ordner räumt Schnapp.
const ziehUnterPraefix = "z-"

// mimePNG und mimeURIListe sind die angebotenen Typen.
const (
	mimePNG      = "image/png"
	mimeURIListe = "text/uri-list"
	// Dateiübergabe über das Dokumenten-Portal an Programme in einer Sandbox (ADR-0061 Nachtrag 5); der zweite Name
	// ist der ältere, den GTK 4.6 benutzt.
	mimePortal    = "application/vnd.portal.filetransfer"
	mimePortalAlt = "application/vnd.portal.files"
)

// starteZiehen ist Window.StartDrag; Naht für Tests (ohne Fenster und Compositor).
var starteZiehen = func(w *app.Window, src app.DragSource) error {
	if w == nil {
		return app.ErrDragUnsupported
	}
	return w.StartDrag(src)
}

// ziehDruck merkt einen Druck auf einer Vorschau, bis er losgelassen wird oder über die Schwelle zum Ziehen wird.
type ziehDruck struct {
	an     bool   // ein Druck läuft (Nullwert: keiner)
	stelle int    // Vorschau des Drucks
	pfad   string // ihre Aufnahme: rückt bis zum Ziehen eine andere an die Stelle, gilt der Druck nicht (Kritik #340 K-8)
	start  f32.Point
	// leeren: Der Druck traf ohne Umschalter eine markierte Vorschau der vollen Ansicht; erst ein Loslassen ohne
	// Ziehen hebt die Markierung auf, sonst nimmt das Ziehen sie mit (ADR-0061 Punkt 2).
	leeren bool
}

// ueberSchwelle meldet, ob p um mehr als die Schwelle (in Pixeln) vom Druckpunkt entfernt ist.
func (z ziehDruck) ueberSchwelle(p f32.Point, schwellePx float32) bool {
	if !z.an {
		return false
	}
	d := p.Sub(z.start)
	return d.X*d.X+d.Y*d.Y > schwellePx*schwellePx
}

// ziehZustand gehört dem Editor: der Ordner der Kopien, die Ziehen dieses Fensters, deren Kopien noch liegen, und die
// Meldung aus der Goroutine.
type ziehZustand struct {
	ordner  string        // $XDG_CACHE_HOME/schnapp/drag; leer: ohne Bibliothek kein Ziehen
	ablagen []*ziehAblage // älteste zuerst, höchstens ziehBehalten (F-1283)
	letzter *ziehInhalt   // Inhalt des letzten Ziehens: seine Übergabe über das Portal endet mit dem nächsten
	antwort chan ziehEnde
	// geprueft ist der Stand der letzten Prüfung: Ändert sich nichts, prüft das nächste Bild ohne Dateizugriff
	// (Verify 03.12. V-2). Er trägt auch das Paar Dokument/Pfad, an dem ein Pfadwechsel erkannt wird (V-1).
	geprueft ziehPruefStand
}

// ziehPruefStand ist das, wovon die Prüfung der Ablagen abhängt.
type ziehPruefStand struct {
	dok     *document.Dokument
	pfad    string
	stand   uint64
	ablagen int
}

// ziehAblage ist ein Ziehen mit seinen Kopien in einem eigenen Unterordner (ADR-0061 Nachtrag 7, F-1283). Das nächste
// Ziehen räumt sie nicht: Ein Ziel, das erst spät liest, behält sie. Geräumt wird, sobald eine Quelle in diesem Fenster
// neu geschwärzt wird oder in den Papierkorb geht, sonst nach ziehAlter oder als älteste über ziehBehalten.
// Nur das Fenster (Ereignisschleife) liest und schreibt sie.
type ziehAblage struct {
	unter   string    // Unterordner der Kopien, sobald gerendert; leer: (noch) keiner
	fertig  bool      // das Rendern ist abgeholt
	weg     bool      // räumen, sobald fertig
	zeit    time.Time // Beginn des Ziehens
	quellen []string  // die gezogenen Aufnahmen (absolute Pfade)
	// dok und stand: das offene Dokument beim Ziehen und sein SchwaerzStand; ein anderes Dokument derselben Datei ist
	// neu geladen und vergleicht gegen 0.
	dok   *document.Dokument
	stand uint64
	// inhalt ist der Inhalt im Speicher (PNG, Liste, Übergabe): Er wird mit den Kopien verworfen (Kritik 03.12. K-3).
	inhalt *ziehInhalt
}

// ziehEnde meldet das Ergebnis des Renderns an das Fenster.
type ziehEnde struct {
	zuGross, gescheitert int
	frist                bool // das Ziel fragte und bekam nach ziehWarten nichts
	kopien               []string
	unter                string      // Unterordner der Kopien ("" ohne)
	ablage               *ziehAblage // das Ziehen, zu dem es gehört
}

// ziehInhalt ist das Ergebnis des Renderns eines Ziehens: das PNG (nur bei einer Aufnahme) und die Liste der Kopien.
// abgebrochen setzt das Ende des Ziehens ohne Ablage (das Rendern hört nach der laufenden Aufnahme auf), frist eine
// Anfrage des Ziels, die nach ziehWarten leer blieb (die Fußzeile sagt es, Kritik #340 K-2).
type ziehInhalt struct {
	fertig      chan struct{}
	png         []byte
	uris        []byte
	abgebrochen atomic.Bool
	verworfen   atomic.Bool // Quelle geschwärzt oder weggeworfen: nichts mehr ausliefern (Kritik 03.12. K-3)
	frist       atomic.Bool
	pfade       []string // die Kopien, für die Übergabe über das Portal

	anfragen atomic.Int32 // begonnene Anfragen des Ziels: danach bricht ein Ende ohne Ablage das Rendern nicht mehr ab

	mu         sync.Mutex // schützt die Übergaben; nie über einen Aufruf des Portals gehalten (Kritik K-A1)
	uebergaben []*portal.Uebergabe
	abbrueche  []context.CancelFunc // laufende Anmeldungen, Schliessen bricht sie ab
	zu         bool
}

// starteUebergabe meldet die Kopien beim Portal an; Naht für Tests.
var starteUebergabe = portal.StarteUebergabe

// portalSchluessel meldet die Kopien je Anfrage neu beim Portal an und liefert den Schlüssel (mit NUL wie GTK): Mit
// autostop endet eine Übergabe nach dem ersten Abholen, ein überstrichenes Programm verbraucht sie sonst für das Ziel
// (Kritik K-A2, K-A3). Der Aufruf läuft ohne Sperre, Schliessen bricht ihn ab (K-A1).
func (z *ziehInhalt) portalSchluessel() ([]byte, error) {
	z.mu.Lock()
	if z.zu || len(z.pfade) == 0 {
		z.mu.Unlock()
		return nil, errors.New("ui: keine Kopien für die Übergabe")
	}
	ctx, abbruch := context.WithTimeout(context.Background(), ziehWarten)
	z.abbrueche = append(z.abbrueche, abbruch)
	pfade := z.pfade
	z.mu.Unlock()
	u, err := starteUebergabe(ctx, pfade)
	abbruch()
	if err != nil {
		diagnoseEditor("Ziehen: Übergabe über das Portal: %v", err)
		return nil, errors.New("ui: keine Übergabe über das Portal")
	}
	z.mu.Lock()
	defer z.mu.Unlock()
	if z.zu { // inzwischen geschlossen: diese Übergabe gleich wieder beenden
		go u.Schliesse()
		return nil, errors.New("ui: Ziehen beendet")
	}
	z.uebergaben = append(z.uebergaben, u)
	return append([]byte(u.Schluessel), 0), nil
}

// schliesse beendet alle Übergaben über das Portal und bricht laufende Anmeldungen ab; danach entsteht keine neue.
// Das Beenden selbst läuft im Hintergrund, damit das Schließen des Fensters nicht auf das Portal wartet.
func (z *ziehInhalt) schliesse() {
	if z == nil {
		return
	}
	z.mu.Lock()
	z.zu = true
	us, abs := z.uebergaben, z.abbrueche
	z.uebergaben, z.abbrueche = nil, nil
	z.mu.Unlock()
	for _, a := range abs {
		a()
	}
	if len(us) > 0 {
		go func() {
			for _, u := range us {
				u.Schliesse()
			}
		}()
	}
}

// verwerfe gibt nichts mehr aus (die Quelle wurde geschwärzt oder weggeworfen), bricht das Rendern ab und beendet die
// Übergaben über das Portal.
func (z *ziehInhalt) verwerfe() {
	if z == nil {
		return
	}
	z.verworfen.Store(true)
	z.abgebrochen.Store(true)
	z.schliesse()
}

// ende ist DragSource.Ended: ohne Ablage braucht niemand die übrigen Kopien — es sei denn, das Ziel hat schon
// angefragt und wartet (Kritik C-1: sonst bekäme es still eine halbe Liste).
func (z *ziehInhalt) ende(abgelegt bool) {
	if !abgelegt && z.anfragen.Load() == 0 {
		z.abgebrochen.Store(true)
	}
}

// daten liefert den Inhalt des Typs mime, sobald er gerendert ist, höchstens nach ziehWarten.
func (z *ziehInhalt) daten(mime string) ([]byte, error) {
	z.anfragen.Add(1)
	select {
	case <-z.fertig:
	case <-time.After(ziehWarten):
		z.frist.Store(true)
		return nil, errors.New("ui: Rendern für das Ziehen dauert zu lange")
	}
	switch {
	case z.verworfen.Load():
		return nil, errors.New("ui: Inhalt des Ziehens verworfen")
	case mime == mimePortal || mime == mimePortalAlt:
		return z.portalSchluessel()
	case mime == mimePNG && z.png != nil:
		return z.png, nil
	case mime == mimeURIListe && len(z.uris) > 0:
		return z.uris, nil
	}
	return nil, fmt.Errorf("ui: kein Inhalt für %s", mime)
}

// ziehenVorschauen beginnt das Ziehen der Aufnahmen rels (relativ zur Ablage); die offene geht als Abzug des
// Fensterstands mit. Liefert, ob das Ziehen begann.
func (e *editor) ziehenVorschauen(rels []string) bool {
	if len(rels) == 0 || e.bib == nil || e.bib.Bibliothek == nil || e.zieh.ordner == "" {
		return false
	}
	if e.ziehenGesperrt() {
		e.meldeZiehenGesperrt()
		return false
	}
	if len(rels) > ziehGrenze {
		e.meldeNebenbei(fmt.Sprintf(i18n.T("At most %d captures can be dragged at once."), ziehGrenze), true)
		return false
	}
	ablage := e.bib.Bibliothek.Orte.Ablage
	auftraege := make([]mehrExportAuftrag, 0, len(rels))
	quellen := make([]string, 0, len(rels))
	var dok *document.Dokument
	for _, rel := range rels {
		abs := filepath.Join(ablage, filepath.FromSlash(rel))
		quellen = append(quellen, abs)
		a := mehrExportAuftrag{name: strings.TrimSuffix(filepath.Base(abs), filepath.Ext(abs)), abs: abs}
		if e.istOffen(abs) {
			dok = e.s.D
			if e.pfad != nil {
				quellen = append(quellen, e.pfad()) // die Datei, die den Stand trägt, kann anders heißen
			}
			e.s.TextBestaetigen()
			if d, err := e.s.D.Abzug(); err != nil {
				a.err = err
			} else {
				a.d = d
			}
		}
		auftraege = append(auftraege, a)
	}
	var symbol image.Image
	if v := e.unten.v; v != nil {
		if b, z := v.Bild(rels[0]); z == libview.Da && b != nil {
			symbol = ziehSymbol(b, len(rels))
		}
	}
	return e.ziehenAuftraege(auftraege, symbol, quellen, dok)
}

// meldeZiehenGesperrt sagt in der Fußzeile, warum ein Ziehen nicht beginnt (Kritik C-3, wie gesperrte Klicks F-759).
func (e *editor) meldeZiehenGesperrt() {
	e.meldeNebenbei(i18n.T("Dragging is not possible right now; wait until saving or loading has finished."), false)
}

// ziehenGesperrt gilt für jeden Auslöser eines Ziehens (Kritik #340 K-7): nicht während eines Zugs, des Ladens oder
// Speicherns, der Einstellungstafel, einer Arbeit der Bibliothek und der Ruhe nach dem Löschen.
func (e *editor) ziehenGesperrt() bool {
	return e.s.Zieht() || e.s.Ruht() || e.s.SpeichernLaeuft() || e.wechsel.laedt || e.tafelOffen() ||
		e.bibl.arbeitLaeuft || e.loeschRuht()
}

// ziehenBild beginnt das Ziehen des offenen Bilds am Griff der Fußzeile (ADR-0061 Teil c): ein Abzug des
// Fensterstands, auch ungespeichert; ohne Bibliothek nur als image/png.
func (e *editor) ziehenBild() bool {
	if e.bibl.offen {
		return false
	}
	if e.ziehenGesperrt() {
		e.meldeZiehenGesperrt()
		return false
	}
	e.s.TextBestaetigen()
	a := mehrExportAuftrag{name: strings.TrimSuffix(e.titel, filepath.Ext(e.titel))}
	if a.name == "" {
		a.name = "schnapp"
	}
	d, err := e.s.D.Abzug()
	if err != nil {
		diagnoseEditor("Ziehen: %v", err)
		return false
	}
	a.d = d
	var symbol image.Image
	if e.bildPixel != nil {
		symbol = ziehSymbol(e.bildPixel, 1)
	}
	var quellen []string
	if e.pfad != nil {
		if p := e.pfad(); p != "" {
			quellen = append(quellen, p)
		}
	}
	return e.ziehenAuftraege([]mehrExportAuftrag{a}, symbol, quellen, e.s.D)
}

// ziehenAuftraege bietet die Aufträge zum Ziehen an und rendert sie im Hintergrund. Ohne Ordner der Kopien gibt es
// keine text/uri-list, dann nur das PNG einer einzelnen Aufnahme. quellen sind die gezogenen Aufnahmen, dok das offene
// Dokument, wenn es darunter ist (sonst nil): Wird eine Quelle später geschwärzt oder weggeworfen, gehen die Kopien.
func (e *editor) ziehenAuftraege(auftraege []mehrExportAuftrag, symbol image.Image, quellen []string,
	dok *document.Dokument) bool {
	var mimes []string
	if e.zieh.ordner != "" {
		mimes = append(mimes, mimeURIListe, mimePortal, mimePortalAlt)
	}
	if len(auftraege) == 1 {
		mimes = append(mimes, mimePNG)
	}
	if len(mimes) == 0 {
		return false
	}
	inhalt := &ziehInhalt{fertig: make(chan struct{})}
	if err := starteZiehen(e.w, app.DragSource{MIMETypes: mimes, Data: inhalt.daten, Icon: symbol, Ended: inhalt.ende}); err != nil {
		diagnoseEditor("Ziehen: %v", err)
		return false
	}
	if vorher := e.zieh.letzter; vorher != nil {
		// Die Übergabe über das Portal endet mit dem nächsten Ziehen; das Ziel hat sie beim Ablegen abgeholt (autostop,
		// ADR-0061 Nachträge 5 und 6). Die Kopien selbst bleiben (Nachtrag 7).
		go vorher.schliesse()
	}
	e.zieh.letzter = inhalt
	for _, a := range e.zieh.ablagen { // Gio liefert nur das laufende Ziehen aus: Inhalte davor loslassen (V-5)
		a.inhalt = nil
	}
	if e.zieh.antwort == nil {
		// Puffer für mehrere: Jedes Ziehen meldet sein Ende, auch wenn ein neues beginnt, bevor das Fenster abholt.
		e.zieh.antwort = make(chan ziehEnde, 4)
	}
	jetzt := time.Now()
	ab := &ziehAblage{zeit: jetzt, quellen: quellen, dok: dok, inhalt: inhalt}
	if dok != nil {
		ab.stand = dok.SchwaerzStand()
	}
	e.zieh.ablagen = append(e.zieh.ablagen, ab)
	e.ziehAblagenBegrenzen(jetzt)
	ordner, ch, wecker := e.zieh.ordner, e.zieh.antwort, e.wecker
	go func() {
		if ordner != "" {
			raeumeAlteKopien(ordner, ziehAlter, jetzt) // auch in langen Sitzungen nichts älter als ziehAlter
		}
		ende := rendereZiehen(auftraege, ordner, inhalt)
		close(inhalt.fertig)
		ende.frist = inhalt.frist.Load()
		ende.ablage = ab
		ch <- ende
		if wecker != nil {
			wecker.Anfordern()
		}
	}()
	return true
}

// rendereZiehen rendert die Aufträge in Kopien unter ordner (eine Goroutine, ohne Zustand des Editors) und füllt
// inhalt; bei genau einer Aufnahme auch das PNG selbst.
func rendereZiehen(auftraege []mehrExportAuftrag, ordner string, inhalt *ziehInhalt) ziehEnde {
	var r ziehEnde
	if ordner != "" {
		err := ziehOrdnerBereit(ordner)
		if err == nil {
			// Eigener Zufallsordner je Ziehen (ADR-0061 Nachtrag 7): Eine dauerhafte Freigabe des Portals für einen Pfad
			// gibt nie eine spätere Kopie preis (Kritik A-4), und Kopien verschiedener Ziehen stören einander nicht.
			ordner, err = os.MkdirTemp(ordner, ziehUnterPraefix+"*")
		}
		if err != nil {
			diagnoseEditor("Ziehen: %v", err)
			if len(auftraege) != 1 {
				r.gescheitert = len(auftraege)
				return r
			}
			ordner = "" // eine Aufnahme: das angebotene PNG gibt es auch ohne Ordner (Kritik C-2)
		}
		r.unter = ordner
	}
	if ordner == "" { // ohne Bibliothek oder Ordner: nur das PNG
		for _, a := range auftraege {
			png, err := ziehPNG(a)
			switch {
			case errors.Is(err, errZuGross):
				r.zuGross++
			case err != nil:
				r.gescheitert++
				diagnoseEditor("Ziehen %s: %v", a.name, err)
			default:
				inhalt.png = png
			}
		}
		return r
	}
	var uris strings.Builder
	for _, a := range auftraege {
		if inhalt.abgebrochen.Load() {
			break
		}
		png, err := ziehPNG(a)
		switch {
		case errors.Is(err, errZuGross):
			r.zuGross++
			continue
		case err != nil:
			r.gescheitert++
			diagnoseEditor("Ziehen %s: %v", a.name, err)
			continue
		}
		if inhalt.verworfen.Load() { // Quelle inzwischen geschwärzt oder weggeworfen: nicht mehr schreiben (V-4)
			break
		}
		pfad, err := schreibeZiehKopie(ordner, a.name, png)
		if err == nil && inhalt.verworfen.Load() { // während des Schreibens verworfen: eigene Kopie gleich wieder weg
			_ = os.Remove(pfad)
			break
		}
		if err != nil {
			r.gescheitert++
			diagnoseEditor("Ziehen %s: %v", a.name, err)
			continue
		}
		r.kopien = append(r.kopien, pfad)
		inhalt.pfade = append(inhalt.pfade, pfad)
		uris.WriteString((&url.URL{Scheme: "file", Path: pfad}).String())
		uris.WriteString("\r\n")
		if len(auftraege) == 1 {
			inhalt.png = png
		}
	}
	inhalt.uris = []byte(uris.String())
	return r
}

// ziehOrdnerBereit legt den Ordner der Kopien an und prüft ihn (Kritik #340 K-4): ein echter Ordner (kein Verweis)
// des eigenen Benutzers, danach 0700. Sonst wird dort weder geschrieben noch geräumt.
func ziehOrdnerBereit(ordner string) error {
	if err := os.MkdirAll(ordner, 0o700); err != nil {
		return err
	}
	info, err := os.Lstat(ordner)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("ui: %s ist kein Ordner", filepath.Base(ordner))
	}
	if st, ok := info.Sys().(*syscall.Stat_t); ok && int(st.Uid) != os.Getuid() {
		return fmt.Errorf("ui: %s gehört einem anderen Benutzer", filepath.Base(ordner))
	}
	if info.Mode().Perm() != 0o700 {
		return os.Chmod(ordner, 0o700)
	}
	return nil
}

// ziehPNG rendert einen Auftrag als PNG wie der Export (Budget wie --export).
func ziehPNG(a mehrExportAuftrag) ([]byte, error) {
	if a.err != nil {
		return nil, a.err
	}
	d := a.d
	if d == nil {
		g, err := fileformat.Oeffne(a.abs)
		if err != nil {
			return nil, err
		}
		d = g.Dokument
	}
	if err := pruefeBudget(d); err != nil {
		return nil, errZuGross
	}
	var buf bytes.Buffer
	if err := export.Schreibe(d, export.PNG, &buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// schreibeZiehKopie legt name.png (bei Belegung name-2.png …) neu und nur für den Benutzer lesbar unter ordner an.
func schreibeZiehKopie(ordner, name string, png []byte) (string, error) {
	for i := 1; i <= maxNamensVersuche; i++ {
		n := name
		if i > 1 {
			n += "-" + strconv.Itoa(i)
		}
		pfad := filepath.Join(ordner, n+".png")
		err := export.SchreibeOhneErsetzenPrivat(pfad, func(w io.Writer) error {
			_, err := w.Write(png)
			return err
		})
		if err == nil {
			return pfad, nil
		}
		if !errors.Is(err, export.ErrZielVorhanden) && !errors.Is(err, fs.ErrExist) {
			return "", err
		}
	}
	return "", fmt.Errorf("%w: %s.png", fs.ErrExist, name)
}

// raeumeZiehOrdner entfernt den Unterordner unter eines Ziehens: nur, wenn er direkt in ordner liegt, mit
// ziehUnterPraefix beginnt und ein echter Ordner ist (kein Verweis, Kritik C-2); darin nur reguläre .png-Dateien, danach
// den Ordner, wenn er leer ist. Anderes bleibt liegen.
func raeumeZiehOrdner(ordner, unter string) {
	if filepath.Dir(unter) != ordner || !strings.HasPrefix(filepath.Base(unter), ziehUnterPraefix) {
		return
	}
	if info, err := os.Lstat(ordner); err != nil || !info.IsDir() {
		return
	}
	if info, err := os.Lstat(unter); err != nil || !info.IsDir() {
		return
	}
	eintraege, err := os.ReadDir(unter)
	if err != nil {
		return
	}
	for _, en := range eintraege {
		// Dazu Reste eines abgebrochenen Schreibens (export: .schnapp-export-*, Kritik 03.12. K-2).
		if en.Type().IsRegular() && (strings.HasSuffix(en.Name(), ".png") || strings.HasPrefix(en.Name(), ".schnapp-export-")) {
			_ = os.Remove(filepath.Join(unter, en.Name()))
		}
	}
	_ = os.Remove(unter) // nur leer
}

// raeumeAlteKopien räumt in ordner, was älter als alter ist (Start des Editors und jedes Ziehen): Unterordner der
// Ziehen über raeumeZiehOrdner und reguläre .png-Dateien direkt im Ordner (Kopien von Fassungen vor Nachtrag 7).
// Andere Dateien und Ordner bleiben.
func raeumeAlteKopien(ordner string, alter time.Duration, jetzt time.Time) {
	if info, err := os.Lstat(ordner); err != nil || !info.IsDir() { // kein Verweis (Kritik #340 K-4)
		return
	}
	eintraege, err := os.ReadDir(ordner)
	if err != nil {
		return
	}
	for _, en := range eintraege {
		info, err := en.Info()
		if err != nil || jetzt.Sub(info.ModTime()) <= alter {
			continue
		}
		switch {
		case en.Type().IsDir() && strings.HasPrefix(en.Name(), ziehUnterPraefix):
			raeumeZiehOrdner(ordner, filepath.Join(ordner, en.Name()))
		case en.Type().IsRegular() && strings.HasSuffix(en.Name(), ".png"):
			_ = os.Remove(filepath.Join(ordner, en.Name()))
		}
	}
}

// ziehAblagenBegrenzen markiert die Ziehen, die über ziehBehalten hinausgehen oder älter als ziehAlter sind, zum
// Räumen.
func (e *editor) ziehAblagenBegrenzen(jetzt time.Time) {
	n := len(e.zieh.ablagen)
	for i, a := range e.zieh.ablagen {
		if n-i > ziehBehalten || jetzt.Sub(a.zeit) > ziehAlter {
			a.weg = true
		}
	}
	e.ziehKopienPruefen()
}

// ziehKopienVerwerfen räumt die Kopien aller Ziehen, die eine der Aufnahmen abs mitnahmen (Papierkorb, F-1283).
func (e *editor) ziehKopienVerwerfen(abs ...string) {
	for _, a := range e.zieh.ablagen {
		for _, p := range abs {
			if e.ziehQuelle(a, p) {
				a.weg = true
				break
			}
		}
	}
	e.ziehKopienPruefen()
}

// ziehQuelle meldet, ob abs eine Quelle des Ziehens a ist, auch über einen Verweis (wie istOffen, F-657).
func (e *editor) ziehQuelle(a *ziehAblage, abs string) bool {
	if abs == "" {
		return false
	}
	if slices.Contains(a.quellen, abs) {
		return true
	}
	if e.bib == nil || e.bib.Bibliothek == nil {
		return false
	}
	r, ok := e.bib.Bibliothek.Relativ(abs)
	if !ok {
		return false
	}
	for _, q := range a.quellen {
		if rq, okq := e.bib.Bibliothek.Relativ(q); okq && rq == r {
			return true
		}
	}
	return false
}

// ziehKopienPruefen läuft in jedem Bild: Ist die offene Aufnahme Quelle eines Ziehens und seitdem neu geschwärzt
// (SchwaerzStand anders als beim Ziehen), gehen dessen Kopien, auch ungespeichert (F-1283). Gerenderte Ziehen, die
// zum Räumen markiert sind, räumt es im Hintergrund.
func (e *editor) ziehKopienPruefen() { e.ziehKopienRaeumen(false) }

// ziehKopienRaeumen ist ziehKopienPruefen; mit sofort räumt es im Aufruf (Schließen des Fensters: eine Goroutine
// käme nicht mehr dran).
func (e *editor) ziehKopienRaeumen(sofort bool) {
	if len(e.zieh.ablagen) == 0 {
		return
	}
	offen := ""
	if e.pfad != nil {
		offen = e.pfad()
	}
	var d *document.Dokument
	if e.s != nil {
		d = e.s.D
	}
	jetzt := ziehPruefStand{dok: d, pfad: offen, ablagen: len(e.zieh.ablagen)}
	if d != nil {
		jetzt.stand = d.SchwaerzStand()
	}
	vorher := e.zieh.geprueft
	pruefen := jetzt != vorher
	e.zieh.geprueft = jetzt
	// Pfadwechsel desselben Dokuments (Speichern als neue Aufnahme): jedes Ziehen mit dem alten Pfad bekommt den neuen,
	// auch eines, das die Aufnahme nicht offen zog (Verify 03.12. V-1).
	if d != nil && vorher.dok == d && vorher.pfad != "" && offen != "" && vorher.pfad != offen {
		for _, a := range e.zieh.ablagen {
			if !slices.Contains(a.quellen, offen) && e.ziehQuelle(a, vorher.pfad) {
				a.quellen = append(a.quellen, offen)
			}
		}
	}
	behalten := e.zieh.ablagen[:0]
	for _, a := range e.zieh.ablagen {
		switch {
		case a.weg || d == nil || !pruefen:
		case a.dok == d:
			// Dasselbe Dokument: unabhängig vom Pfad, der sich beim Speichern als neue Aufnahme ändert (Datei von außen,
			// einfaches Bild, Ausweichen; Kritik 03.12. K-1). Den neuen Pfad merken, damit der Papierkorb ihn findet.
			if offen != "" && !e.ziehQuelle(a, offen) {
				a.quellen = append(a.quellen, offen)
			}
			if d.SchwaerzStand() != a.stand {
				a.weg = true
			}
		case d.SchwaerzStand() != 0 && e.ziehQuelle(a, offen): // Dateizugriff zuletzt (V-2)
			// Neu geladen: jede Schwärzung seit dem Laden räumt. Ein fortgesetztes Dokument (verlaufmerker) trägt den
			// Stand von früher und räumt schon beim Wiedersehen — die sichere Richtung (ADR-0061 Nachtrag 8).
			a.weg = true
		}
		if a.weg {
			a.inhalt.verwerfe() // auch das PNG im Speicher und die Übergabe (Kritik 03.12. K-3)
		}
		if a.fertig && a.unter == "" && a.inhalt == nil {
			continue // ohne Kopien und ohne lieferbaren Inhalt: nichts mehr zu merken (Verify 03.12. V-5)
		}
		if a.weg && a.fertig {
			switch {
			case a.unter == "":
			case sofort:
				raeumeZiehOrdner(e.zieh.ordner, a.unter)
			default:
				go raeumeZiehOrdner(e.zieh.ordner, a.unter)
			}
			continue
		}
		behalten = append(behalten, a)
	}
	clear(e.zieh.ablagen[len(behalten):])
	e.zieh.ablagen = behalten
}

// ziehenAbwarten läuft beim Schließen: Laufendes Rendern hört nach der aktuellen Aufnahme auf; höchstens frist lang
// holt es die Antworten ab, damit ein zum Räumen markiertes Ziehen seine Kopien noch räumt (Kritik 03.12. K-2).
func (e *editor) ziehenAbwarten(frist time.Duration) {
	offen := 0
	for _, a := range e.zieh.ablagen {
		if !a.fertig {
			offen++
			if a.inhalt != nil && a.inhalt.anfragen.Load() == 0 {
				a.inhalt.abgebrochen.Store(true)
			}
		}
	}
	ende := time.After(frist)
	for ; offen > 0; offen-- {
		select {
		case r := <-e.zieh.antwort:
			if a := r.ablage; a != nil {
				a.unter, a.fertig = r.unter, true
			}
		case <-ende:
			return
		}
	}
}

// ziehenAbholen nimmt das Ergebnis des Renderns an; über dem Budget oder gescheitert sagt es die Fußzeile.
func (e *editor) ziehenAbholen() bool {
	select {
	case r := <-e.zieh.antwort: // nil-Kanal: default
		if a := r.ablage; a != nil {
			// Auch ohne Kopien bleibt das Ziehen gemerkt: Sein PNG im Speicher geht mit einer neuen Schwärzung (K-3).
			a.unter, a.fertig = r.unter, true
			e.ziehKopienPruefen() // inzwischen geschwärzt oder weggeworfen: gleich räumen
		}
		switch {
		case r.zuGross > 0:
			e.meldeNebenbei(fmt.Sprintf(i18n.N("%d capture is too large to drag.", "%d captures are too large to drag.",
				r.zuGross), r.zuGross), true)
		case r.frist:
			e.meldeNebenbei(i18n.T("Preparing the drag took too long; the target received nothing."), true)
		case r.gescheitert > 0:
			e.meldeNebenbei(fmt.Sprintf(i18n.N("Could not prepare %d capture for dragging.",
				"Could not prepare %d captures for dragging.", r.gescheitert), r.gescheitert), true)
		}
		return true
	default:
		return false
	}
}

// ziehOrdnerFuer liefert den Ordner der Kopien neben dem Vorschau-Cache der Bibliothek.
func ziehOrdnerFuer(vorschau string) string {
	if vorschau == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(vorschau), "drag")
}

// leisteZiehPfade liefert die Aufnahmen, die ein Ziehen an der Vorschau i der Leiste mitnimmt: alle markierten, wenn
// sie markiert ist, sonst nur sie (ADR-0061 Punkt 2).
func (e *editor) leisteZiehPfade(i int) []string {
	k := &e.unten
	if k.l == nil || i < 0 || i >= len(k.gezeigt) || k.gezeigt[i] == "" {
		return nil
	}
	return ziehPfade(k.gezeigt[i], k.l.Markierung().Enthaelt(k.gezeigt[i]), func() []string {
		return k.l.Markierung().Pfade(k.l.Eintraege())
	})
}

// bibZiehPfade ist leisteZiehPfade für die Kachel stelle der vollen Ansicht.
func (e *editor) bibZiehPfade(stelle int) []string {
	b := &e.bibl
	if b.r == nil || stelle < 0 || stelle >= len(b.r.Eintraege()) {
		return nil
	}
	rel := b.r.Eintraege()[stelle].Pfad
	return ziehPfade(rel, b.r.Markierung().Enthaelt(rel), func() []string {
		return b.r.Markierung().Pfade(b.r.Eintraege())
	})
}

// ziehPfade: die Markierung, wenn rel markiert ist, sonst rel allein.
func ziehPfade(rel string, markiert bool, markierung func() []string) []string {
	if markiert {
		if m := markierung(); len(m) > 0 {
			return m
		}
	}
	return []string{rel}
}

// bildGriff ist das Feld „Bild“ der Fußzeile als Griff: Ziehen über die Schwelle gibt das offene Bild an ein anderes
// Programm (ADR-0061 Punkt 2, Teil c), ein Klick darunter öffnet die gängigen Größen (ADR-0059 Nachtrag 6 Punkt 6).
// Auf der Leinwand gehört Ziehen den Werkzeugen.
type bildGriff struct {
	rahmen image.Rectangle // zuletzt gezeichnet, Fensterpixel
	ueber  bool            // Zeiger darüber (Hervorhebung)
	druck  ziehDruck
}

// griffAuswerten verarbeitet die Zeigerereignisse des Griffs.
func (e *editor) griffAuswerten(gtx layout.Context) {
	g := &e.griff
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: g, Kinds: pointer.Enter | pointer.Leave | pointer.Press |
			pointer.Drag | pointer.Release | pointer.Cancel})
		if !ok {
			return
		}
		pe, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		switch pe.Kind {
		case pointer.Enter:
			g.ueber = true
		case pointer.Leave:
			g.ueber = false
		case pointer.Press:
			if pe.Buttons == pointer.ButtonPrimary {
				g.druck = ziehDruck{an: true, start: pe.Position}
			}
		case pointer.Drag:
			if g.druck.ueberSchwelle(pe.Position, float32(gtx.Dp(ziehSchwelleDp))) {
				g.druck = ziehDruck{}
				e.ziehenBild()
			}
		case pointer.Release:
			// Loslassen unter der Schwelle ist ein Klick: die gängigen Größen (ADR-0059 Nachtrag 6 Punkt 6).
			if g.druck.an && !e.s.SpeichernLaeuft() && !e.bibl.offen && !e.tafelOffen() {
				e.menueOeffne(listeGroessen, false)
			}
			g.druck = ziehDruck{}
		case pointer.Cancel:
			g.druck = ziehDruck{}
		}
	}
}

// Ziehsymbol (ADR-0061 Nachtrag 3).
const (
	ziehSymbolPx      = 128 // längste Seite des Bilds im Symbol
	ziehSymbolVersatz = 6   // zweiter Rahmen hinter dem Bild, wenn mehrere gezogen werden
)

// ziehSymbol baut das Symbol unter dem Zeiger: bild auf höchstens ziehSymbolPx verkleinert (Kastenmittel), mit hellem
// Rand und 85 % Deckkraft; bei n > 1 liegt ein grauer Rahmen versetzt dahinter. Ohne Fläche nil.
func ziehSymbol(bild *image.NRGBA, n int) *image.NRGBA {
	if bild == nil || bild.Rect.Empty() {
		return nil
	}
	klein := verkleinere(bild, ziehSymbolPx)
	w, h := klein.Rect.Dx(), klein.Rect.Dy()
	versatz := 0
	if n > 1 {
		versatz = ziehSymbolVersatz
	}
	out := image.NewNRGBA(image.Rect(0, 0, w+versatz, h+versatz))
	rand := color.NRGBA{R: 240, G: 240, B: 240, A: 255}
	setze := func(x, y int, c color.NRGBA) {
		c.A = uint8(int(c.A) * 85 / 100)
		out.SetNRGBA(x, y, c)
	}
	if versatz > 0 {
		for y := versatz; y < h+versatz; y++ {
			for x := versatz; x < w+versatz; x++ {
				c := color.NRGBA{R: 128, G: 128, B: 128, A: 255}
				if x == versatz || y == versatz || x == w+versatz-1 || y == h+versatz-1 {
					c = rand
				}
				setze(x, y, c)
			}
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := klein.NRGBAAt(x, y)
			if x == 0 || y == 0 || x == w-1 || y == h-1 {
				c = rand
			}
			setze(x, y, c)
		}
	}
	return out
}

// symbolProben begrenzt die Proben je Zielpixel und Achse: das Symbol entsteht im Ereignisweg, auch aus einem
// 32768 px breiten Leinwandbild (Kritik #340 K-9).
const symbolProben = 4

// verkleinere passt bild in ein Quadrat der Seite grenze (nie größer), jedes Zielpixel ist das Mittel seines Kastens
// (vormultipliziert gemittelt, höchstens symbolProben² Proben).
func verkleinere(bild *image.NRGBA, grenze int) *image.NRGBA {
	sw, sh := bild.Rect.Dx(), bild.Rect.Dy()
	w, h := sw, sh
	if sw > grenze || sh > grenze {
		if sw >= sh {
			w, h = grenze, max(1, sh*grenze/sw)
		} else {
			w, h = max(1, sw*grenze/sh), grenze
		}
	}
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		y0, y1 := y*sh/h, max((y+1)*sh/h, y*sh/h+1)
		for x := 0; x < w; x++ {
			x0, x1 := x*sw/w, max((x+1)*sw/w, x*sw/w+1)
			var r, g, b, a, n uint64
			// aufgerundet: höchstens symbolProben Proben je Achse (Verify C)
			sy := max(1, (y1-y0+symbolProben-1)/symbolProben)
			sx := max(1, (x1-x0+symbolProben-1)/symbolProben)
			for yy := y0; yy < y1; yy += sy {
				for xx := x0; xx < x1; xx += sx {
					c := bild.NRGBAAt(bild.Rect.Min.X+xx, bild.Rect.Min.Y+yy)
					r += uint64(c.R) * uint64(c.A)
					g += uint64(c.G) * uint64(c.A)
					b += uint64(c.B) * uint64(c.A)
					a += uint64(c.A)
					n++
				}
			}
			if a == 0 {
				continue
			}
			out.SetNRGBA(x, y, color.NRGBA{R: uint8(r / a), G: uint8(g / a), B: uint8(b / a), A: uint8(a / n)})
		}
	}
	return out
}
