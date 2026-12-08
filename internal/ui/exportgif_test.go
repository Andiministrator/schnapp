// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"gioui.org/io/key"
	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/export"
	"github.com/Andiministrator/schnapp/internal/portal"
)

// gifTafel öffnet die Exporttafel mit einem bunten Kasten im Bild und schaltet auf GIF.
func gifTafel(t *testing.T) *menueLauf { return gifTafelIn(t, image.Pt(1200, 900)) }

// gifTafelIn ist gifTafel in einem Fenster der Größe fenster.
func gifTafelIn(t *testing.T, fenster image.Point) *menueLauf {
	t.Helper()
	l := neuerMenueLauf(t, fenster)
	gr := l.e.s.D.Groesse()
	if _, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(0, 0), document.Pt(float64(gr.X)/2, float64(gr.Y))),
		Fuellung: color.NRGBA{R: 230, G: 40, B: 40, A: 255}}); err != nil {
		t.Fatal(err)
	}
	l.taste("E", key.ModShortcut|key.ModShift)
	warteExport(t, l)
	l.e.ex.fokusAuf(ezFormat)
	for i := 0; l.e.ex.v.format != export.GIF && i < len(export.Formate); i++ {
		l.taste(key.NameLeftArrow, 0) // PNG → … → GIF (reihum rückwärts; seit WebP zwei Schritte)
	}
	if l.e.ex.v.format != export.GIF {
		t.Fatalf("Format %v", l.e.ex.v.format)
	}
	warteGIF(t, l)
	return l
}

// warteGIF wartet, bis die Kodierung zur jetzigen Wahl da ist.
func warteGIF(t *testing.T, l *menueLauf) {
	t.Helper()
	ende := time.Now().Add(10 * time.Second)
	for l.e.ex.kodiert == nil || l.e.ex.kodiert.gen != l.e.ex.gen {
		if time.Now().After(ende) {
			t.Fatal("GIF-Kodierung kommt nicht")
		}
		l.bild()
		time.Sleep(time.Millisecond)
	}
	l.setle()
}

// ADR-0067 Punkte 3 und 4: GIF zeigt Farben, Dithering und Palette; die Zahl der Farben begrenzt die Palette, das
// kodierte Bild ist die Vorschau; Tab führt über die drei Ziele.
func TestExporttafelGIF(t *testing.T) {
	l := gifTafel(t)
	ex := &l.e.ex
	if ex.kodiert.err != nil || ex.kodiert.bytes <= 0 || ex.kodiert.klein == nil || len(ex.palette) == 0 {
		t.Fatalf("GIF: %+v, Palette %d", ex.kodiert, len(ex.palette))
	}
	if ex.v.gif.farben != 256 || ex.v.gif.dithering {
		t.Errorf("Voreinstellung %+v", ex.v.gif)
	}
	if ex.rahmen[ezFarben].Empty() || ex.rahmen[ezDither].Empty() || ex.rahmen[ezPalette].Empty() || ex.rahmen[ezQualitaet] != (image.Rectangle{}) {
		t.Errorf("Felder %v", ex.rahmen)
	}
	l.taste(key.NameTab, 0) // Farben
	if ex.ziel != ezFarben {
		t.Fatalf("Ziel %d", ex.ziel)
	}
	if len(ex.palette) <= 2 {
		t.Fatalf("Testbild mit nur %d Farben", len(ex.palette))
	}
	l.tippe("2")
	if ex.v.gif.farben != 2 {
		t.Fatalf("Farben %d", ex.v.gif.farben)
	}
	warteGIF(t, l)
	if len(ex.palette) > 2 {
		t.Errorf("Palette %d bei 2 Farben", len(ex.palette))
	}
	l.taste(key.NameUpArrow, key.ModShift) // 2 → 12
	l.taste(key.NameUpArrow, 0)            // → 13
	l.taste(key.NameUpArrow, 0)            // → 14
	if ex.v.gif.farben != 14 {
		t.Errorf("Umschalt+↑: %d", ex.v.gif.farben)
	}
	l.taste(key.NameDeleteBackward, 0)
	l.taste(key.NameDeleteBackward, 0)
	if ex.bereit() || ex.fGueltig() {
		t.Error("leere Zahl gilt")
	}
	l.tippe("1")
	if ex.bereit() { // 1 Farbe ist zu wenig
		t.Error("1 Farbe gilt")
	}
	l.tippe("6")
	l.taste(key.NameTab, 0) // Dithering
	l.taste(key.NameSpace, 0)
	if ex.ziel != ezDither || !ex.v.gif.dithering {
		t.Errorf("Dithering: Ziel %d, an %v", ex.ziel, ex.v.gif.dithering)
	}
	warteGIF(t, l)
	l.taste(key.NameTab, 0) // Palette
	if ex.ziel != ezPalette {
		t.Fatalf("Ziel %d, Soll Palette", ex.ziel)
	}
	l.taste(key.NameEscape, 0)
	// Die Wahl bleibt im Fenster.
	l.taste("E", key.ModShortcut|key.ModShift)
	if ex.v.format != export.GIF || ex.v.gif.farben != 16 || !ex.v.gif.dithering {
		t.Errorf("gemerkt %+v", ex.v)
	}
	l.taste(key.NameEscape, 0)
}

// ADR-0067 Punkt 4: Klick auf ein Farbfeld schaltet frei → fest → gestrichen → frei; ein Klick in die Vorschau hält
// die Farbe darunter fest; per Tastatur wählen Pfeile das Feld, die Leertaste schaltet.
func TestExporttafelGIFPalette(t *testing.T) {
	l := gifTafel(t)
	ex := &l.e.ex
	felder := ex.gifFelder()
	i := slices.IndexFunc(felder, func(f gifFeld) bool { return !f.durch })
	if i < 0 || len(ex.felderR) != len(felder) {
		t.Fatalf("Felder %d, Rahmen %d", len(felder), len(ex.felderR))
	}
	c := felder[i].farbe
	l.klick(mittenPunkt(ex.felderR[i]))
	if !slices.Contains(ex.v.gif.fest, c) || ex.gifFelder()[i].zustand != feldFest {
		t.Fatalf("nach Klick 1: fest %v", ex.v.gif.fest)
	}
	warteGIF(t, l)
	j := slices.IndexFunc(ex.gifFelder(), func(f gifFeld) bool { return f.farbe == c })
	l.klick(mittenPunkt(ex.felderR[j]))
	if slices.Contains(ex.v.gif.fest, c) || !slices.Contains(ex.v.gif.weg, c) {
		t.Fatalf("nach Klick 2: fest %v, weg %v", ex.v.gif.fest, ex.v.gif.weg)
	}
	warteGIF(t, l)
	for _, p := range ex.palette {
		if p == c {
			t.Errorf("gestrichene Farbe %v noch in der Palette", c)
		}
	}
	felder = ex.gifFelder()
	j = slices.IndexFunc(felder, func(f gifFeld) bool { return f.farbe == c && f.zustand == feldWeg })
	if j < 0 {
		t.Fatal("gestrichene Farbe nicht als Feld")
	}
	l.klick(mittenPunkt(ex.felderR[j]))
	if len(ex.v.gif.weg) != 0 || len(ex.v.gif.fest) != 0 {
		t.Errorf("nach Klick 3: fest %v, weg %v", ex.v.gif.fest, ex.v.gif.weg)
	}
	warteGIF(t, l)

	// Pipette: oben links im Bild liegt der rote Kasten.
	l.klick(ex.bildR.Min.Add(image.Pt(2, 2)))
	if len(ex.v.gif.fest) != 1 || ex.v.gif.fest[0].R < 200 || ex.v.gif.fest[0].G > 80 {
		t.Errorf("Pipette: %v", ex.v.gif.fest)
	}
	warteGIF(t, l)

	// Tastatur: auf die Palette, zum zweiten Feld, Leertaste.
	ex.fokusAuf(ezPalette)
	ex.feldFokus = 0
	l.taste(key.NameRightArrow, 0)
	vorher := ex.gifFelder()[1]
	l.taste(key.NameSpace, 0)
	if !vorher.durch && ex.gifFelder()[1].zustand == vorher.zustand {
		t.Errorf("Leertaste schaltet nicht: %+v", vorher)
	}
	l.taste(key.NameEscape, 0)
}

// ADR-0067 Punkt 1: „Export…“ mit GIF öffnet den Dialog mit Filter 4; geschrieben wird ein GIF mit der Palette der
// Tafel.
func TestExporttafelGIFSchreibt(t *testing.T) {
	l := gifTafel(t)
	ziel := filepath.Join(t.TempDir(), "bild")
	var anfragen []portal.Anfrage
	alt := exportDialog
	exportDialog = func(_ context.Context, a portal.Anfrage) (portal.Ergebnis, error) {
		anfragen = append(anfragen, a)
		return portal.Ergebnis{URI: "file://" + ziel, Filter: 4}, nil
	}
	t.Cleanup(func() { exportDialog = alt })
	l.e.ex.fokusAuf(ezFarben)
	l.tippe("2")
	warteGIF(t, l)
	l.taste(key.NameReturn, 0)
	ende := time.Now().Add(10 * time.Second)
	for time.Now().Before(ende) {
		if _, err := os.Stat(ziel + ".gif"); err == nil && !l.e.exportOffen {
			break
		}
		l.bild()
		time.Sleep(time.Millisecond)
	}
	if len(anfragen) != 1 || anfragen[0].Aktuell != 4 || len(anfragen[0].Filter) != len(export.Formate) {
		t.Fatalf("Dialog %+v", anfragen)
	}
	b, err := os.ReadFile(ziel + ".gif")
	if err != nil {
		t.Fatalf("kein GIF: %v (Meldung %q)", err, l.e.meldung.Text)
	}
	g, err := gif.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if p, ok := g.(*image.Paletted); !ok || len(p.Palette) > 2 {
		t.Errorf("Palette %T", g)
	}
}

// ADR-0067 Punkt 1: Export mehrerer kennt „gif“.
func TestFormatAusGIF(t *testing.T) {
	if f := formatAus(map[string]string{formatAuswahl: "gif"}); f != export.GIF {
		t.Errorf("gif → %v", f)
	}
	if formatName(export.GIF) != "GIF" {
		t.Error("Name")
	}
}

// Bild der Tafel mit GIF ohne Fenster (Sichtprobe mit SCHNAPP_BILD_ORDNER): Farbfelder stehen in der Tafel.
func TestExporttafelGIFGezeichnet(t *testing.T) {
	l := gifTafel(t)
	ex := &l.e.ex
	ex.halteFarbe(color.NRGBA{R: 20, G: 120, B: 220, A: 255})
	warteGIF(t, l)
	if i := slices.IndexFunc(ex.gifFelder(), func(f gifFeld) bool { return !f.durch && f.zustand == feldFrei }); i >= 0 {
		ex.schalteFeld(i)
		ex.schalteFeld(i) // gestrichen
	}
	warteGIF(t, l)
	bild := headlessBild(t, l.fenst, func(gtx layout.Context) { l.e.frame(gtx) })
	for _, r := range ex.felderR {
		if !r.In(ex.tafelR) {
			t.Errorf("Farbfeld %v außerhalb der Tafel %v", r, ex.tafelR)
		}
	}
	if o := os.Getenv("SCHNAPP_BILD_ORDNER"); o != "" {
		f, err := os.Create(filepath.Join(o, "exporttafel-gif.png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, bild); err != nil {
			t.Fatal(err)
		}
	}
}

// ADR-0068 Punkt 1, ADR-0025 Nachtrag 8 Punkt 3: PNG zeigt das Kästchen „Reduce colors“ (aus: alle Farben); an zeigt es
// „Colors“ mit Regler, Dithering und Farbfelder. Mit Palette ist die Vorschau das wieder gelesene PNG mit höchstens so
// vielen Farben, und die Tab-Folge führt über Dithering und Farbfelder. Die Zahl bleibt in 2 bis 256; alle Farben gibt es
// nur über das Kästchen.
func TestExporttafelPNGPalette(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 900))
	ex := &l.e.ex
	l.taste("E", key.ModShortcut|key.ModShift)
	warteExport(t, l)
	if ex.v.format != export.PNG || ex.mitPalette() || ex.schalterAn() || ex.rahmen[ezSchalter].Empty() {
		t.Fatalf("Start: %+v", ex.v)
	}
	if ex.rahmen[ezFarben] != (image.Rectangle{}) || ex.rahmen[ezDither] != (image.Rectangle{}) || len(ex.ziele()) != 6 { // mit Metadaten und Properties (ADR-0077)
		t.Errorf("ohne Palette: Farben %v, Dithering %v, Ziele %v", ex.rahmen[ezFarben], ex.rahmen[ezDither], ex.ziele())
	}
	l.taste(key.NameTab, key.ModShift) // Abbrechen
	l.taste(key.NameTab, key.ModShift) // Properties…
	l.taste(key.NameTab, key.ModShift) // Include metadata
	l.taste(key.NameTab, key.ModShift) // Kästchen
	if ex.ziel != ezSchalter {
		t.Fatalf("Ziel %d, Soll Kästchen", ex.ziel)
	}
	l.taste(key.NameSpace, 0)
	if !ex.v.gif.pngAn || ex.v.gif.farben != 256 || ex.rahmen[ezFarben].Empty() || ex.regler.Empty() {
		t.Fatalf("Leertaste: %+v, Farben %v, Regler %v", ex.v.gif, ex.rahmen[ezFarben], ex.regler)
	}
	l.taste(key.NameTab, 0) // Farben
	l.tippe("2")
	warteGIF(t, l)
	if ex.kodiert.palette == nil || len(ex.kodiert.palette) > 2 || ex.kodiert.klein == nil {
		t.Errorf("PNG mit Palette: %d Farben", len(ex.kodiert.palette))
	}
	if len(ex.ziele()) != 9 { // mit Metadaten und Properties (ADR-0077)
		t.Errorf("Ziele %v", ex.ziele())
	}
	// Optionen des Auftrags tragen die Palette.
	a := &exportAuftrag{v: ex.v}
	if o := a.optionen(export.PNG, false); o.PNGPalette == nil || o.PNGPalette.Farben != 2 {
		t.Errorf("Optionen %+v", o)
	}
	ex.setzeFarben("256")
	ex.fNeu = true
	l.taste(key.NameUpArrow, 0)
	if !ex.v.gif.pngAn || ex.v.gif.farben != 256 || ex.fText != "256" || !ex.fGueltig() {
		t.Errorf("↑ über 256 bleibt bei 256 mit Palette: %+v %q", ex.v.gif, ex.fText)
	}
	ex.fokusAuf(ezSchalter)
	l.taste(key.NameSpace, 0)
	if ex.v.gif.pngAn || ex.mitPalette() {
		t.Errorf("Kästchen aus: %+v", ex.v.gif)
	}
	if o := (&exportAuftrag{v: ex.v}).optionen(export.PNG, false); o.PNGPalette != nil {
		t.Error("alle Farben mit Palette")
	}
	l.taste(key.NameEscape, 0)
}

// F-1538 (Kritik sk2-b B-1): Die Felder zeigen die berechnete Palette, nicht die bis zur Zweierpotenz aufgefüllte
// Farbtabelle des GIF (bei 5 Farben keine 8 Felder mit schwarzen Fülleinträgen).
func TestExporttafelGIFKrummeZahl(t *testing.T) {
	l := gifTafel(t)
	ex := &l.e.ex
	ex.fokusAuf(ezFarben)
	l.tippe("5")
	warteGIF(t, l)
	if len(ex.palette) > 5 || len(ex.gifFelder()) > 5 {
		t.Errorf("Palette %d, Felder %d bei 5 Farben", len(ex.palette), len(ex.gifFelder()))
	}
	l.taste(key.NameEscape, 0)
}

// F-1539 (B-2): Dreimal an derselben Stelle geklickt: fest → gestrichen → frei, für dieselbe Farbe.
func TestExporttafelGIFKlickStelle(t *testing.T) {
	l := gifTafel(t)
	ex := &l.e.ex
	felder := ex.gifFelder()
	i := len(felder) - 1
	if i < 2 || felder[i].durch {
		t.Fatalf("Felder %d", len(felder))
	}
	c := felder[i].farbe
	p := mittenPunkt(ex.felderR[i])
	for n, soll := range []feldZustand{feldFest, feldWeg, feldFrei} {
		l.klick(p)
		warteGIF(t, l)
		j := slices.IndexFunc(ex.gifFelder(), func(f gifFeld) bool { return f.farbe == c })
		if soll == feldFrei {
			if len(ex.v.gif.fest) != 0 || len(ex.v.gif.weg) != 0 {
				t.Errorf("Klick %d: fest %v, weg %v", n+1, ex.v.gif.fest, ex.v.gif.weg)
			}
			break
		}
		if j != i || ex.gifFelder()[i].zustand != soll {
			t.Fatalf("Klick %d: Farbe an Platz %d (Soll %d), Zustand %v", n+1, j, i, ex.gifFelder()[min(i, len(ex.gifFelder())-1)].zustand)
		}
	}
	l.taste(key.NameEscape, 0)
}

// F-1541 (B-4, [S]-Anteil): Festgehaltene Farben gelten nicht für die nächste Aufnahme und nicht nach einer neuen
// Schwärzung.
func TestExporttafelGIFListenJeAufnahme(t *testing.T) {
	l := gifTafel(t)
	ex := &l.e.ex
	ex.halteFarbe(color.NRGBA{R: 18, G: 52, B: 86, A: 255})
	l.taste(key.NameEscape, 0)
	l.taste("E", key.ModShortcut|key.ModShift)
	if len(ex.v.gif.fest) != 1 {
		t.Fatalf("gleiche Aufnahme: fest %v", ex.v.gif.fest)
	}
	l.taste(key.NameEscape, 0)
	if err := l.e.s.D.Schwaerzen(image.Rect(0, 0, 4, 4), document.Schwaerzung{Farbe: color.NRGBA{A: 255}}); err != nil {
		t.Fatal(err)
	}
	l.taste("E", key.ModShortcut|key.ModShift)
	if len(ex.v.gif.fest) != 0 {
		t.Errorf("nach Schwärzen: fest %v", ex.v.gif.fest)
	}
	ex.halteFarbe(color.NRGBA{R: 18, G: 52, B: 86, A: 255})
	l.taste(key.NameEscape, 0)
	l.e.uebernimm(Geoeffnet{Titel: "neu.png", Dokument: freiTestDokument(t), Rettung: &leistenRettung{}})
	l.setle()
	l.taste("E", key.ModShortcut|key.ModShift)
	if len(ex.v.gif.fest) != 0 {
		t.Errorf("nach Wechsel: fest %v", ex.v.gif.fest)
	}
	l.taste(key.NameEscape, 0)
}

// F-1544 (B-7), ADR-0025 Nachtrag 8 Punkt 3: Bei PNG schaltet ein Klick auf das Kästchen „Reduce colors“ zwischen allen
// Farben und Palette; eine ungültige Zahl gilt nicht; die Palette gilt auch, wenn der Dialog über die Endung GIF wählt.
func TestExporttafelPNGFarbenBedienung(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 900))
	ex := &l.e.ex
	l.taste("E", key.ModShortcut|key.ModShift)
	warteExport(t, l)
	l.klick(mittenPunkt(ex.rahmen[ezSchalter]))
	if !ex.v.gif.pngAn || ex.ziel != ezSchalter {
		t.Fatalf("Klick auf das Kästchen schaltet nicht an: %+v, Ziel %d", ex.v.gif, ex.ziel)
	}
	l.klick(mittenPunkt(ex.rahmen[ezFarben]))
	l.taste(key.NameDeleteBackward, 0)
	l.tippe("1")
	if ex.fGueltig() || ex.bereit() || ex.v.gif.farben != 256 {
		t.Errorf("1 Farbe gilt: %+v", ex.v.gif)
	}
	l.taste(key.NameTab, 0)
	if ex.fText != "256" {
		t.Errorf("nach Tab mit ungültiger Zahl: %q", ex.fText)
	}
	ex.setzeFarben("3")
	a := &exportAuftrag{v: ex.v}
	if o := a.optionen(export.GIF, false); o.GIF.Farben != 3 {
		t.Errorf("Dialog wählt GIF: %+v", o.GIF)
	}
	l.klick(mittenPunkt(ex.rahmen[ezSchalter]))
	if ex.v.gif.pngAn || ex.rahmen[ezFarben] != (image.Rectangle{}) {
		t.Error("zweiter Klick schaltet nicht zurück auf alle Farben")
	}
	l.taste(key.NameEscape, 0)
}

// F-1544 (B-7): Per Tastatur springen ↑/↓ eine Reihe der Farbfelder, Pos1/Ende an die Enden.
func TestGIFPaletteTastenReihen(t *testing.T) {
	ex := &exportTafel{ziel: ezPalette, feldJe: 4}
	ex.v.format = export.GIF
	for i := range 10 {
		ex.folge = append(ex.folge, color.NRGBA{R: uint8(i), A: 255})
	}
	for _, f := range []struct {
		n    key.Name
		soll int
	}{{key.NameDownArrow, 4}, {key.NameDownArrow, 8}, {key.NameDownArrow, 9}, {key.NameUpArrow, 5}, {key.NameHome, 0},
		{key.NameRightArrow, 1}, {key.NameEnd, 9}, {key.NameLeftArrow, 8}} {
		ex.gifTaste(f.n, 0)
		if ex.feldFokus != f.soll {
			t.Fatalf("%v: Feld %d, Soll %d", f.n, ex.feldFokus, f.soll)
		}
	}
}

// F-196, ADR-0025 Nachtrag 9: Unter dem Dokumenten-Portal entsteht genau die gewählte Datei ohne Endung, keine mit.
func TestExportUnterDokumentenPortalOhneEndung(t *testing.T) {
	l := gifTafel(t)
	laufdir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", laufdir)
	ordner := filepath.Join(laufdir, "doc", "ab12cd34")
	if err := os.MkdirAll(ordner, 0o700); err != nil {
		t.Fatal(err)
	}
	ziel := filepath.Join(ordner, "bild")
	alt := exportDialog
	exportDialog = func(_ context.Context, a portal.Anfrage) (portal.Ergebnis, error) {
		return portal.Ergebnis{URI: "file://" + ziel, Filter: 4}, nil
	}
	t.Cleanup(func() { exportDialog = alt })
	l.e.ex.fokusAuf(ezFarben)
	l.tippe("2")
	warteGIF(t, l)
	l.taste(key.NameReturn, 0)
	ende := time.Now().Add(10 * time.Second)
	for time.Now().Before(ende) {
		if _, err := os.Stat(ziel); err == nil && !l.e.exportOffen {
			break
		}
		l.bild()
		time.Sleep(time.Millisecond)
	}
	b, err := os.ReadFile(ziel)
	if err != nil {
		t.Fatalf("keine Datei ohne Endung: %v (Meldung %q)", err, l.e.meldung.Text)
	}
	if _, err := gif.Decode(bytes.NewReader(b)); err != nil {
		t.Errorf("Filter GIF, aber kein GIF: %v", err)
	}
	if _, err := os.Stat(ziel + ".gif"); err == nil {
		t.Error("Endung wurde angehängt")
	}
}

// ADR-0025 Nachtrag 9 Punkt 2: current_name trägt die Endung des vorgewählten Filters, für alle Formate.
func TestExportDateinameTraegtEndungJeFormat(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 900))
	anfragen := make(chan portal.Anfrage, 1)
	alt := exportDialog
	exportDialog = func(_ context.Context, an portal.Anfrage) (portal.Ergebnis, error) {
		anfragen <- an
		return portal.Ergebnis{}, portal.ErrAbgebrochen
	}
	t.Cleanup(func() { exportDialog = alt })
	for _, f := range export.Formate {
		l.e.exportOffen = false
		l.e.exportStartenMit(f)
		select {
		case a := <-anfragen:
			if !strings.HasSuffix(a.Dateiname, f.Endung()) || a.Aktuell != int(f) {
				t.Errorf("Format %v: Dateiname %q, Aktuell %d", f, a.Dateiname, a.Aktuell)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("Format %v: kein Dialog", f)
		}
		l.bild() // die Antwort (Abbruch) verbrauchen
	}
}
