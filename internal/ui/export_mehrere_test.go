// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/portal"
)

// Export mehrerer markierter Aufnahmen in einen Ordner (ADR-0055).

// mitOrdnerDialog ersetzt den Ordnerdialog: Er liefert ordner und die Wahl format ("" = keine Wahl) bzw. err.
func mitOrdnerDialog(t *testing.T, ordner, format string, err error) *[]portal.Anfrage {
	t.Helper()
	var anfragen []portal.Anfrage
	alt := mehrExportDialog
	mehrExportDialog = func(_ context.Context, a portal.Anfrage) (portal.Ergebnis, error) {
		anfragen = append(anfragen, a)
		if err != nil {
			return portal.Ergebnis{}, err
		}
		e := portal.Ergebnis{URI: "file://" + ordner, Filter: -1}
		if format != "" {
			e.Auswahl = map[string]string{formatAuswahl: format}
		}
		return e, nil
	}
	t.Cleanup(func() { mehrExportDialog = alt })
	return &anfragen
}

// exportMehrereLauf exportiert die Stellen stellen der Ansicht und wartet aufs Ende.
func (l *leistenLauf) exportMehrere(rels ...string) {
	l.t.Helper()
	l.e.exportMehrereStarten(rels)
	l.warte(func() bool { return !l.e.mexp.dialog && !l.e.mexp.laeuft })
}

func dateienIn(t *testing.T, ordner string) []string {
	t.Helper()
	es, err := os.ReadDir(ordner)
	if err != nil {
		t.Fatal(err)
	}
	var namen []string
	for _, e := range es {
		namen = append(namen, e.Name())
	}
	slices.Sort(namen)
	return namen
}

func basis(abs string) string { return strings.TrimSuffix(filepath.Base(abs), filepath.Ext(abs)) }

// Zwei Aufnahmen als PNG (ohne Wahl im Dialog), eine schon vorhandene Datei bleibt, die neue heißt „-2“.
func TestExportMehrerePNG(t *testing.T) {
	l := bibLauf(t, 3)
	ordner := t.TempDir()
	anfragen := mitOrdnerDialog(t, ordner, "", nil)
	vorhanden := filepath.Join(ordner, basis(l.pfade[0])+".png")
	if err := os.WriteFile(vorhanden, []byte("alt"), 0o600); err != nil {
		t.Fatal(err)
	}
	l.exportMehrere(l.rel(0), l.rel(2))
	soll := []string{basis(l.pfade[0]) + "-2.png", basis(l.pfade[0]) + ".png", basis(l.pfade[2]) + ".png"}
	slices.Sort(soll)
	if got := dateienIn(t, ordner); !slices.Equal(got, soll) {
		t.Fatalf("Dateien %q, soll %q", got, soll)
	}
	if b, _ := os.ReadFile(vorhanden); string(b) != "alt" {
		t.Error("vorhandene Datei ersetzt")
	}
	f, err := os.Open(filepath.Join(ordner, basis(l.pfade[2])+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := png.Decode(f); err != nil {
		t.Errorf("kein PNG: %v", err)
	}
	m := l.e.meldung
	if !strings.Contains(m.Text, "Exported 2 captures as PNG to “"+filepath.Base(ordner)+"”") || m.Fehler ||
		strings.Contains(m.Text, ordner) {
		t.Errorf("Meldung %+v", m)
	}
	if len(*anfragen) != 1 || len((*anfragen)[0].Auswahl) != 1 || (*anfragen)[0].Auswahl[0].Vorgabe != "png" ||
		!strings.Contains((*anfragen)[0].Titel, "2 captures") {
		t.Errorf("Anfrage %+v", *anfragen)
	}
}

// Die Wahl im Dialog bestimmt das Format.
func TestExportMehrereFormatWahl(t *testing.T) {
	for _, f := range []struct {
		wahl, endung, name string
	}{{"jpg", ".jpg", "JPEG"}, {"svg", ".svg", "SVG"}, {"png", ".png", "PNG"}, {"unbekannt", ".png", "PNG"}} {
		l := bibLauf(t, 3)
		ordner := t.TempDir()
		mitOrdnerDialog(t, ordner, f.wahl, nil)
		l.exportMehrere(l.rel(0), l.rel(2))
		got := dateienIn(t, ordner)
		if len(got) != 2 || filepath.Ext(got[0]) != f.endung || filepath.Ext(got[1]) != f.endung {
			t.Errorf("%s: Dateien %q", f.wahl, got)
		}
		if !strings.Contains(l.e.meldung.Text, " as "+f.name+" ") {
			t.Errorf("%s: Meldung %q", f.wahl, l.e.meldung.Text)
		}
	}
}

// Ein Ordner in der Ablage (auch über einen Verweis) wird abgelehnt, nichts geschrieben.
func TestExportMehrereNichtInDieBibliothek(t *testing.T) {
	l := bibLauf(t, 3)
	ablage := l.e.bib.Bibliothek.Orte.Ablage
	verweis := filepath.Join(t.TempDir(), "verweis")
	if err := os.Symlink(ablage, verweis); err != nil {
		t.Fatal(err)
	}
	for _, ordner := range []string{ablage, filepath.Dir(l.pfade[0]), verweis} {
		vorher := dateienIn(t, filepath.Dir(l.pfade[0]))
		mitOrdnerDialog(t, ordner, "", nil)
		l.exportMehrere(l.rel(0), l.rel(2))
		if !strings.Contains(l.e.meldung.Text, "outside the library") || !l.e.meldung.Fehler {
			t.Errorf("%s: Meldung %+v", ordner, l.e.meldung)
		}
		if got := dateienIn(t, filepath.Dir(l.pfade[0])); !slices.Equal(got, vorher) {
			t.Errorf("%s: in die Ablage geschrieben: %q", ordner, got)
		}
	}
}

// Die offene Aufnahme wird mit dem Stand des Fensters exportiert, auch ungespeichert.
func TestExportMehrereOffeneMitStandDesFensters(t *testing.T) {
	l := bibLauf(t, 3)
	ordner := t.TempDir()
	mitOrdnerDialog(t, ordner, "", nil)
	rot := color.NRGBA{R: 255, A: 255}
	gr := l.e.s.D.Groesse()
	if _, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(0, 0), document.Pt(float64(gr.X), float64(gr.Y))),
		Fuellung: rot}); err != nil {
		t.Fatal(err)
	}
	l.exportMehrere(l.rel(1)) // die offene
	f, err := os.Open(filepath.Join(ordner, basis(l.pfade[1])+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	bild, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if bild.Bounds().Size() != image.Pt(gr.X, gr.Y) {
		t.Errorf("Größe %v, Fenster zeigt %v", bild.Bounds().Size(), gr)
	}
	if c := color.NRGBAModel.Convert(bild.At(gr.X/2, gr.Y/2)).(color.NRGBA); c != rot {
		t.Errorf("Mitte %v, nicht der ungespeicherte Stand", c)
	}
}

// Fehlt eine Datei, zählt die Meldung sie als gescheitert; über dem Budget als übersprungen.
func TestExportMehrereFehlerUndBudget(t *testing.T) {
	l := bibLauf(t, 3)
	ordner := t.TempDir()
	mitOrdnerDialog(t, ordner, "", nil)
	rel0, rel2 := l.rel(0), l.rel(2)
	if err := os.Remove(l.pfade[0]); err != nil {
		t.Fatal(err)
	}
	l.exportMehrere(rel0, rel2)
	m := l.e.meldung
	if !strings.Contains(m.Text, "Exported 1 capture as PNG") || !strings.Contains(m.Text, "Could not export 1 of 2") ||
		!m.Fehler || strings.Contains(m.Text, l.pfade[0]) {
		t.Errorf("Meldung %+v", m)
	}
	// Budget: über dem Rechenbudget wird übersprungen und gezählt, nicht geschrieben.
	alt := pruefeBudget
	pruefeBudget = func(*document.Dokument) error { return errors.New("render: zu teuer") }
	t.Cleanup(func() { pruefeBudget = alt })
	leer := t.TempDir()
	mitOrdnerDialog(t, leer, "", nil)
	l.exportMehrere(l.rel(1), l.rel(2))
	m = l.e.meldung
	if !strings.Contains(m.Text, "2 were skipped") || strings.Contains(m.Text, "Exported") || !m.Fehler {
		t.Errorf("Budget: Meldung %+v", m)
	}
	if got := dateienIn(t, leer); len(got) != 0 {
		t.Errorf("Budget: geschrieben %q", got)
	}
}

// Abbruch im Dialog tut nichts; ein zweiter Start während eines laufenden meldet die Sperre.
func TestExportMehrereAbbruchUndSperre(t *testing.T) {
	l := bibLauf(t, 3)
	mitOrdnerDialog(t, "", "", portal.ErrAbgebrochen)
	l.e.melde("vorher", false)
	l.exportMehrere(l.rel(0), l.rel(2))
	if l.e.meldung.Text != "vorher" || l.e.mexp.dialog || l.e.mexp.laeuft {
		t.Errorf("Abbruch: %+v %+v", l.e.meldung, l.e.mexp)
	}
	l.e.mexp.laeuft = true
	l.e.exportMehrereStarten([]string{l.rel(0)})
	if !strings.Contains(l.e.meldung.Text, "export is still running") || l.e.mexp.dialog {
		t.Errorf("Sperre: %+v", l.e.meldung)
	}
	l.e.mexp.laeuft = false
}

// Esc hält zwischen zwei Aufnahmen an; die übrigen werden nicht geschrieben.
func TestExportMehrereEsc(t *testing.T) {
	l := bibLauf(t, 3)
	ordner := t.TempDir()
	mitOrdnerDialog(t, ordner, "", nil)
	tor := make(chan struct{})
	angekommen := make(chan string, 4)
	alt := schreibeNeu
	schreibeNeu = func(pfad string, f func(io.Writer) error) error {
		angekommen <- pfad
		<-tor
		return alt(pfad, f)
	}
	t.Cleanup(func() { schreibeNeu = alt })
	l.e.exportMehrereStarten([]string{l.rel(0), l.rel(2)})
	l.warte(func() bool { return l.e.mexp.laeuft })
	<-angekommen
	l.taste(key.NameEscape, 0)
	if !strings.Contains(l.e.meldung.Text, "Stopping the export") {
		t.Errorf("Esc: %+v", l.e.meldung)
	}
	close(tor)
	l.warte(func() bool { return !l.e.mexp.laeuft })
	if got := dateienIn(t, ordner); len(got) != 1 {
		t.Errorf("Dateien %q", got)
	}
	if !strings.Contains(l.e.meldung.Text, "Export stopped after 1 of 2") {
		t.Errorf("Meldung %+v", l.e.meldung)
	}
}

// Das Zerstören hält an und wartet auf die laufende Aufnahme.
func TestExportMehrereAbwarten(t *testing.T) {
	l := bibLauf(t, 3)
	ordner := t.TempDir()
	mitOrdnerDialog(t, ordner, "", nil)
	tor := make(chan struct{})
	angekommen := make(chan string, 4)
	alt := schreibeNeu
	schreibeNeu = func(pfad string, f func(io.Writer) error) error {
		angekommen <- pfad
		<-tor
		return alt(pfad, f)
	}
	t.Cleanup(func() { schreibeNeu = alt })
	l.e.exportMehrereStarten([]string{l.rel(0), l.rel(2)})
	l.warte(func() bool { return l.e.mexp.laeuft })
	<-angekommen
	fertig := make(chan struct{})
	go func() { l.e.exportMehrereAbwarten(exportMehrereFrist); close(fertig) }()
	l.warte(func() bool { return l.e.mexp.abbruch.Load() })
	close(tor)
	<-fertig
	select {
	case p := <-angekommen:
		t.Errorf("nach dem Schließen noch geschrieben: %s", p)
	default:
	}
}

// Über das Kontextmenü der markierten Vorschauen in der Leiste; Esc an der Leinwand hält an.
func TestExportMehrereAusDerLeiste(t *testing.T) {
	l := neuerLeistenLauf(t, image.Pt(1200, 800), 4)
	ordner := t.TempDir()
	mitOrdnerDialog(t, ordner, "jpg", nil)
	tor := make(chan struct{})
	angekommen := make(chan string, 4)
	alt := schreibeNeu
	schreibeNeu = func(pfad string, f func(io.Writer) error) error {
		angekommen <- pfad
		<-tor
		return alt(pfad, f)
	}
	t.Cleanup(func() { schreibeNeu = alt })
	l.klickMit(l.kachel(0), key.ModShortcut)
	l.klickMit(l.kachel(2), key.ModShortcut)
	l.klickMit(l.kachel(3), key.ModShortcut)
	l.rechtsklick(l.kachel(2))
	l.eintragKlick(aktVorschauExport)
	l.warte(func() bool { return l.e.mexp.laeuft })
	<-angekommen
	l.fokusiere(l.e)
	l.taste(key.NameEscape, 0)
	if !strings.Contains(l.e.meldung.Text, "Stopping the export") {
		t.Errorf("Esc an der Leinwand: %+v", l.e.meldung)
	}
	if l.e.unten.l.Markierung().Anzahl() != 3 {
		t.Errorf("Esc hob die Markierung auf, statt den Export anzuhalten")
	}
	close(tor)
	l.warte(func() bool { return !l.e.mexp.laeuft })
	if got := dateienIn(t, ordner); len(got) != 1 || filepath.Ext(got[0]) != ".jpg" {
		t.Errorf("Dateien %q", got)
	}
	if !strings.Contains(l.e.meldung.Text, "Export stopped after 1 of 3") || !strings.Contains(l.e.meldung.Text, "as JPEG") {
		t.Errorf("Meldung %+v", l.e.meldung)
	}
}
