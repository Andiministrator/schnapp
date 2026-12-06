// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Export nach der Tafel: Palette, Liste und verdeckte Wahl (Sitzungs-Kritik 06.12.2026, F-1564 bis F-1566).

import (
	"context"
	"image"
	"image/color"
	"image/gif"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/export"
	"github.com/Andiministrator/schnapp/internal/portal"
)

// F-1564 [S]: festgehaltene Farbe → „Export…“ → Dialog offen → alles schwärzen → Dialog bestätigt .gif. Die Farbe des
// inzwischen geschwärzten Bilds darf nicht in der Palette der Datei stehen.
func TestExportNachSchwaerzenOhneFesteFarben(t *testing.T) {
	l := neuerWebLauf(t, image.Pt(1200, 900), 160, 120)
	l.taste("E", key.ModShortcut|key.ModShift)
	warteExport(t, l)
	ex := &l.e.ex
	ex.fokusAuf(ezFormat)
	for i := 0; ex.v.format != export.GIF && i < len(export.Formate); i++ {
		l.taste(key.NameLeftArrow, 0)
	}
	warteGIF(t, l)
	gr := l.e.s.D.Groesse()
	b := ex.vorlage.bild
	bb := b.Bounds()
	c := color.NRGBAModel.Convert(b.At(bb.Min.X+bb.Dx()*5/8, bb.Min.Y+bb.Dy()/2)).(color.NRGBA)
	t.Logf("Farbe im Bild: %+v", c)
	if c == (color.NRGBA{A: 255}) || c.A < 255 {
		t.Fatalf("Testbild dort schwarz oder durchsichtig (%+v): Probe sagt nichts", c)
	}
	ex.halteFarbe(c)
	warteGIF(t, l)
	ziel := filepath.Join(t.TempDir(), "aus.gif")
	weiter := make(chan struct{})
	alt := exportDialog
	exportDialog = func(_ context.Context, a portal.Anfrage) (portal.Ergebnis, error) {
		<-weiter
		return portal.Ergebnis{URI: "file://" + ziel, Filter: int(export.GIF)}, nil
	}
	t.Cleanup(func() { exportDialog = alt })
	l.e.titel = "aufnahme.png"
	ex.fokusAuf(ezExportieren)
	l.taste(key.NameReturn, 0)
	if !l.e.exportOffen || l.e.tafelOffen() {
		t.Fatalf("Dialog %v, Tafel %v", l.e.exportOffen, l.e.tafelOffen())
	}
	if err := l.e.s.D.Schwaerzen(image.Rect(0, 0, gr.X, gr.Y), document.Schwaerzung{Farbe: color.NRGBA{A: 255}}); err != nil {
		t.Fatal(err)
	}
	l.setle()
	close(weiter)
	ende := time.Now().Add(20 * time.Second)
	for time.Now().Before(ende) {
		l.bild()
		if _, err := os.Stat(ziel); err == nil && !l.e.exportOffen {
			break
		}
		time.Sleep(time.Millisecond)
	}
	f, err := os.Open(ziel)
	if err != nil {
		t.Fatalf("keine Datei: %v (Meldung %+v)", err, l.e.meldung)
	}
	defer f.Close()
	g, err := gif.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	p := g.(*image.Paletted)
	benutzt := map[uint8]bool{}
	for _, i := range p.Pix {
		benutzt[i] = true
	}
	for i, pc := range p.Palette {
		n := color.NRGBAModel.Convert(pc).(color.NRGBA)
		if n == c {
			t.Errorf("festgehaltene Farbe %+v des geschwärzten Bilds steht in der Palette der Datei (Eintrag %d, von Pixeln benutzt: %v)", c, i, benutzt[uint8(i)])
		}
	}
	t.Logf("Palette der Datei: %d Einträge, benutzt %d", len(p.Palette), len(benutzt))
}

// F-1566: uebernimm schließt mit den Tafeln auch eine offene Liste der Formate.
func TestUebernimmSchliesstFormatliste(t *testing.T) {
	l := exportTafelOffen(t, image.Pt(1200, 900))
	l.klick(mittenPunkt(l.e.ex.rahmen[ezFormat]))
	if !l.e.menue.offen {
		t.Fatal("Liste nicht offen")
	}
	l.e.uebernimm(Geoeffnet{Titel: "neu.png", Dokument: freiTestDokument(t), Rettung: &leistenRettung{}})
	l.setle()
	if l.e.menue.offen {
		t.Errorf("Tafel zu (%v), Liste listeTafelWahl noch offen (welches %d, Einträge %d)", l.e.ex.offen,
			l.e.menue.welches, len(l.e.menueEintraege()))
	}
}

// F-1565: Tafel zeigte JPEG, „Reduce colors“ von früher gemerkt, Dialog wählt .png: ohne Palette. Zeigte sie PNG oder
// GIF, gilt die Palette.
func TestPNGPaletteNurAusDerTafel(t *testing.T) {
	a := &exportAuftrag{v: exportVorgabe{format: export.JPG, qualitaet: 90, gif: gifVorgabe{farben: 2, pngAn: true}}}
	if o := a.optionen(export.PNG, false); o.PNGPalette != nil {
		t.Errorf("Tafel zeigte JPEG, .png aus dem Dialog wird mit Palette (%d Farben) geschrieben", o.PNGPalette.Farben)
	}
	for _, f := range []export.Format{export.PNG, export.GIF} {
		a.v.format = f
		if o := a.optionen(export.PNG, false); o.PNGPalette == nil {
			t.Errorf("Tafel zeigte %v: .png ohne die gewählte Palette", f)
		}
	}
}

// Die Web-Tafel schließt eine offene Liste der Formate mit (Kritik A-5b, wie TestExporttafelSchliesstListe).
func TestWebTafelSchliesstListe(t *testing.T) {
	l := neuerWebLauf(t, image.Pt(1200, 900), 300, 200)
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	w := &l.e.web
	warteWebLang(t, l, "Rendern", func() bool { return w.vorlage != nil })
	l.setle()
	l.klick(mittenPunkt(w.rahmen[wzFormat]))
	if !l.e.menue.offen || l.e.menue.welches != listeTafelWahl {
		t.Fatal("Liste nicht offen")
	}
	l.e.webTafelSchliessen(l.gtx())
	l.setle()
	if l.e.menue.offen || w.offen {
		t.Errorf("Liste %v, Tafel %v", l.e.menue.offen, w.offen)
	}
}

// F-1559: Der Testeditor hat einen Kontext für Dialoge wie das Fenster (EditorMit setzt ihn); ein Export ohne Attrappe
// darf nicht an nil scheitern.
func TestNeuerEditorHatExportKontext(t *testing.T) {
	if testEditor(t).exportCtx == nil {
		t.Error("Testeditor ohne exportCtx")
	}
}
