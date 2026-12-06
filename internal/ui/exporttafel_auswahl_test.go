// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/export"
)

// ADR-0025 Nachtrag 8 (Karte #486): Auswahlliste „Format“ in Export- und Web-Tafel, Regler mit Wertfeld für Qualität
// und Farben, Kästchen für Dithering, „Lossless“ und „Reduce colors“.

// exportTafelOffen öffnet die Exporttafel und wartet auf die Vorschau.
func exportTafelOffen(t *testing.T, fenster image.Point) *menueLauf {
	t.Helper()
	l := neuerMenueLauf(t, fenster)
	l.taste("E", key.ModShortcut|key.ModShift)
	warteExport(t, l)
	return l
}

// Klick auf das Feld „Format“ klappt die Liste der Menü-Mechanik am Feld auf, das gewählte Format ist markiert; ein
// Klick auf einen Eintrag wählt ihn, die Liste schließt, die Tafel behält den Fokus und kodiert neu.
func TestExporttafelFormatListeKlick(t *testing.T) {
	l := exportTafelOffen(t, image.Pt(1200, 900))
	ex := &l.e.ex
	l.klick(mittenPunkt(ex.rahmen[ezFormat]))
	m := &l.e.menue
	en := l.e.menueEintraege()
	if !m.offen || m.welches != listeTafelWahl || len(en) != len(export.Formate) || ex.ziel != ezFormat {
		t.Fatalf("Liste: offen %v, welche %d, Einträge %d, Ziel %d", m.offen, m.welches, len(en), ex.ziel)
	}
	for i, f := range export.Formate {
		if en[i].text != formatName(f) || en[i].aktiv != (f == export.PNG) || en[i].tu == nil || !en[i].an {
			t.Errorf("Eintrag %d: %+v", i, en[i])
		}
	}
	if a := l.e.listenAnker(listeTafelWahl); a != ex.rahmen[ezFormat] || a.Empty() {
		t.Errorf("Liste hängt nicht am Feld: %v gegen %v", a, ex.rahmen[ezFormat])
	}
	if r := m.rahmen[0]; r.Min.Y < ex.rahmen[ezFormat].Max.Y-1 && r.Max.Y > ex.rahmen[ezFormat].Min.Y+1 {
		t.Errorf("erster Eintrag %v deckt das Feld %v", r, ex.rahmen[ezFormat])
	}
	gen := ex.gen
	l.klick(mittenPunkt(m.rahmen[1])) // JPEG
	if m.offen || ex.v.format != export.JPG || !ex.offen || ex.gen == gen {
		t.Fatalf("Klick auf JPEG: Liste %v, Format %v, Tafel %v", m.offen, ex.v.format, ex.offen)
	}
	if !l.fokus(ex) {
		t.Error("nach der Wahl hat die Tafel den Fokus nicht")
	}
	warteExport(t, l)
	if ex.kodiert.klein == nil || ex.rahmen[ezQualitaet].Empty() {
		t.Errorf("JPEG kodiert nicht neu: %+v, Qualität %v", ex.kodiert, ex.rahmen[ezQualitaet])
	}
	l.taste(key.NameEscape, 0)
	if ex.offen {
		t.Error("Esc schließt die Tafel nicht")
	}
}

// Per Tastatur: Leertaste, Enter und Alt+↓ am Formatfeld öffnen die Liste mit Fokus auf dem gewählten Format; ↓ und
// Enter wählen; Esc schließt erst die Liste (Fokus zurück an die Tafel), dann die Tafel. ←/→ wechseln ohne Liste.
func TestExporttafelFormatListeTasten(t *testing.T) {
	l := exportTafelOffen(t, image.Pt(1200, 900))
	ex := &l.e.ex
	m := &l.e.menue
	ex.fokusAuf(ezFormat)
	l.taste(key.NameSpace, 0)
	if !m.offen || m.welches != listeTafelWahl || !m.perTasteOffen || m.cursor != 0 || !l.fokus(&m.eintraege[0]) {
		t.Fatalf("Leertaste: offen %v, welche %d, Cursor %d", m.offen, m.welches, m.cursor)
	}
	l.taste(key.NameDownArrow, 0)
	l.taste(key.NameDownArrow, 0)
	// Enter in der Liste: Schon im selben Bild geht der Fokus an die Tafel (menueSchliesse), nicht erst über das
	// Zurückholen im nächsten Bild (dazwischen gehörte er dem Feldknopf bzw. der Leinwand; wie TestTafelAuswahlliste).
	l.r.Queue(key.Event{Name: key.NameReturn, State: key.Press})
	l.bild()
	if !l.fokus(ex) {
		t.Error("nach Enter in der Liste liegt der Fokus nicht sofort bei der Tafel")
	}
	l.setle()
	if m.offen || ex.v.format != export.SVG || !ex.offen || !l.fokus(ex) || ex.ziel != ezFormat {
		t.Fatalf("↓↓ Enter: Liste %v, Format %v, Tafel %v, Ziel %d", m.offen, ex.v.format, ex.offen, ex.ziel)
	}
	l.taste(key.NameReturn, 0) // Enter am Formatfeld öffnet die Liste, exportiert nicht
	if !m.offen || m.cursor != 2 || l.e.exportOffen {
		t.Fatalf("Enter: Liste %v, Cursor %d, Dialog %v", m.offen, m.cursor, l.e.exportOffen)
	}
	l.taste(key.NameEscape, 0)
	if m.offen || !ex.offen || !l.fokus(ex) {
		t.Fatalf("Esc in der Liste: Liste %v, Tafel %v", m.offen, ex.offen)
	}
	l.taste(key.NameDownArrow, key.ModAlt)
	if !m.offen || m.welches != listeTafelWahl {
		t.Fatal("Alt+↓ öffnet die Liste nicht")
	}
	l.taste(key.NameEscape, 0)
	l.taste(key.NameRightArrow, 0)
	if m.offen || ex.v.format != export.PDF {
		t.Errorf("→ ohne Liste: Liste %v, Format %v", m.offen, ex.v.format)
	}
	l.taste(key.NameDownArrow, key.ModAlt|key.ModShift) // Alt mit Umschalt: ebenso die Liste
	l.taste(key.NameEscape, 0)
	ex.fokusAuf(ezExportieren)
	l.taste(key.NameDownArrow, key.ModAlt) // Alt+↓ anderswo: nichts
	if m.offen || ex.v.format != export.PDF {
		t.Errorf("Alt+↓ am Knopf: Liste %v, Format %v", m.offen, ex.v.format)
	}
	l.taste(key.NameEscape, 0)
	if ex.offen {
		t.Error("zweites Esc schließt die Tafel nicht")
	}
}

// Schließt die Tafel bei offener Liste (Klick auf das Kreuz ist hinter der Liste nicht erreichbar, also über den Weg
// des Codes), schließt die Liste mit.
func TestExporttafelSchliesstListe(t *testing.T) {
	l := exportTafelOffen(t, image.Pt(1200, 900))
	l.klick(mittenPunkt(l.e.ex.rahmen[ezFormat]))
	if !l.e.menue.offen {
		t.Fatal("Liste nicht offen")
	}
	l.e.exportTafelSchliessen(l.gtx())
	l.setle()
	if l.e.menue.offen || l.e.ex.offen {
		t.Errorf("Liste %v, Tafel %v", l.e.menue.offen, l.e.ex.offen)
	}
}

// reglerZug drückt am Anteil a des Reglers r, zieht zum Anteil b und lässt los.
func reglerZug(l *menueLauf, r image.Rectangle, a, b float64) {
	pa := image.Pt(r.Min.X+int(a*float64(r.Dx()-1)), (r.Min.Y+r.Max.Y)/2)
	pb := image.Pt(r.Min.X+int(b*float64(r.Dx()-1)), (r.Min.Y+r.Max.Y)/2)
	l.maus(pointer.Move, pa, 0)
	l.setle()
	l.maus(pointer.Press, pa, pointer.ButtonPrimary)
	l.setle()
	l.maus(pointer.Move, pb, pointer.ButtonPrimary)
	l.setle()
	l.maus(pointer.Release, pb, 0)
	l.setle()
}

// Regler der JPEG-Qualität: Druck setzt den Wert, Ziehen ändert ihn laufend, das Wertfeld folgt, und das Bild der
// jüngsten Wahl wird kodiert.
func TestExporttafelReglerQualitaet(t *testing.T) {
	l := exportTafelOffen(t, image.Pt(1200, 900))
	ex := &l.e.ex
	ex.setzeFormat(export.JPG)
	warteExport(t, l)
	r := ex.regler
	if r.Empty() || ex.rahmen[ezQualitaet].Empty() || r.Overlaps(ex.rahmen[ezQualitaet]) || !r.In(ex.tafelR) {
		t.Fatalf("Regler %v, Feld %v, Tafel %v", r, ex.rahmen[ezQualitaet], ex.tafelR)
	}
	if lage := ex.reglerLage(); lage < 0.88 || lage > 0.91 {
		t.Errorf("Lage bei 90: %v", lage)
	}
	pa := image.Pt(r.Min.X, (r.Min.Y+r.Max.Y)/2)
	l.maus(pointer.Move, pa, 0)
	l.setle()
	l.maus(pointer.Press, pa, pointer.ButtonPrimary)
	l.setle()
	if ex.v.qualitaet != 1 || ex.qText != "1" || ex.ziel != ezQualitaet || !ex.reglerZ {
		t.Fatalf("Druck links: %d %q, Ziel %d", ex.v.qualitaet, ex.qText, ex.ziel)
	}
	pm := image.Pt((r.Min.X+r.Max.X)/2, pa.Y)
	l.maus(pointer.Move, pm, pointer.ButtonPrimary)
	l.setle()
	if ex.v.qualitaet < 48 || ex.v.qualitaet > 52 || ex.qText != ex.qTextFuer() {
		t.Errorf("Ziehen zur Mitte: %d %q", ex.v.qualitaet, ex.qText)
	}
	pr := image.Pt(r.Max.X+40, pa.Y) // über das Ende hinaus: 100
	l.maus(pointer.Move, pr, pointer.ButtonPrimary)
	l.setle()
	l.maus(pointer.Release, pr, 0)
	l.setle()
	if ex.v.qualitaet != 100 || ex.reglerZ {
		t.Fatalf("über das Ende: %d, zieht %v", ex.v.qualitaet, ex.reglerZ)
	}
	warteExport(t, l)
	if ex.kodiert.gen != ex.gen || ex.kodiert.err != nil {
		t.Errorf("nicht neu kodiert: %+v gegen gen %d", ex.kodiert, ex.gen)
	}
	q100 := ex.kodiert.bytes
	reglerZug(l, ex.regler, 0.5, 0.05)
	warteExport(t, l)
	if ex.v.qualitaet > 10 || ex.kodiert.bytes >= q100 {
		t.Errorf("Qualität %d, Größe %d gegen %d bei 100", ex.v.qualitaet, ex.kodiert.bytes, q100)
	}
	// Der Pfeil am Wertfeld bleibt: ±1, Umschalt ±10.
	l.taste(key.NameUpArrow, key.ModShift)
	if ex.v.qualitaet < 11 || ex.qText != ex.qTextFuer() {
		t.Errorf("Umschalt+↑: %d %q", ex.v.qualitaet, ex.qText)
	}
	l.taste(key.NameEscape, 0)
}

// Regler der Farben bei GIF: 2 bis 256, Druck in der Mitte setzt etwa 129, die Palette folgt.
func TestExporttafelReglerFarben(t *testing.T) {
	l := gifTafel(t)
	ex := &l.e.ex
	if ex.regler.Empty() || ex.rahmen[ezFarben].Empty() {
		t.Fatalf("Regler %v, Feld %v", ex.regler, ex.rahmen[ezFarben])
	}
	reglerZug(l, ex.regler, 0.4, 0)
	if ex.v.gif.farben != 2 || ex.fText != "2" || ex.ziel != ezFarben {
		t.Fatalf("nach links: %d %q, Ziel %d", ex.v.gif.farben, ex.fText, ex.ziel)
	}
	warteGIF(t, l)
	if len(ex.palette) > 2 {
		t.Errorf("Palette %d bei 2 Farben", len(ex.palette))
	}
	reglerZug(l, ex.regler, 0.2, 0.5)
	if n := ex.v.gif.farben; n < 125 || n > 133 {
		t.Errorf("Mitte: %d", n)
	}
	// Pos1 und Ende am Wertfeld springen an die Grenzen; über 256 hinaus bleibt es bei 256 (alle Farben gibt es bei
	// PNG nur über das Kästchen).
	l.taste(key.NameHome, 0)
	if ex.v.gif.farben != 2 || ex.fText != "2" {
		t.Errorf("Pos1: %d %q", ex.v.gif.farben, ex.fText)
	}
	l.taste(key.NameEnd, 0)
	l.taste(key.NameUpArrow, key.ModShift)
	if ex.v.gif.farben != 256 || ex.fText != "256" || !ex.fGueltig() {
		t.Errorf("Ende, Umschalt+↑: %d %q", ex.v.gif.farben, ex.fText)
	}
	l.taste(key.NameEscape, 0)
}

// Kästchen „Dithering“: Klick und Leertaste schalten; Pfeile schalten ein Kästchen nicht (ADR-0025 Nachtrag 8 Punkt 3).
func TestExporttafelKaestchenDithering(t *testing.T) {
	l := gifTafel(t)
	ex := &l.e.ex
	r := ex.rahmen[ezDither]
	if r.Empty() || r.Overlaps(ex.rahmen[ezFarben]) || r.Overlaps(ex.regler) {
		t.Fatalf("Kästchen %v, Farben %v, Regler %v", r, ex.rahmen[ezFarben], ex.regler)
	}
	gen := ex.gen
	l.klick(mittenPunkt(r))
	if !ex.v.gif.dithering || ex.ziel != ezDither || ex.gen == gen {
		t.Fatalf("Klick: an %v, Ziel %d", ex.v.gif.dithering, ex.ziel)
	}
	l.taste(key.NameRightArrow, 0)
	if !ex.v.gif.dithering {
		t.Error("→ schaltet das Kästchen")
	}
	l.taste(key.NameSpace, 0)
	if ex.v.gif.dithering {
		t.Error("Leertaste schaltet nicht")
	}
	l.taste(key.NameEscape, 0)
}

// Web-Tafel: dasselbe Feld „Format“ mit Liste; Klick und Taste wählen, Esc schließt erst die Liste.
func TestWebTafelFormatListe(t *testing.T) {
	l := neuerWebLauf(t, image.Pt(1200, 800), 160, 120)
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	w := &l.e.web
	warteWeb(t, l)
	m := &l.e.menue
	l.klick(mittenPunkt(w.rahmen[wzFormat]))
	en := l.e.menueEintraege()
	if !m.offen || m.welches != listeTafelWahl || len(en) != int(webFormatAnzahl) || !en[0].aktiv || w.ziel != wzFormat {
		t.Fatalf("Liste: offen %v, Einträge %d, Ziel %d", m.offen, len(en), w.ziel)
	}
	if a := l.e.listenAnker(listeTafelWahl); a != w.rahmen[wzFormat] {
		t.Errorf("Anker %v gegen %v", a, w.rahmen[wzFormat])
	}
	l.klick(mittenPunkt(m.rahmen[int(webGIF)]))
	if m.offen || w.v.format != webGIF || !w.offen || !l.fokus(w) || w.rahmen[wzDither].Empty() {
		t.Fatalf("Klick auf GIF: Liste %v, Format %v, Dithering %v", m.offen, w.v.format, w.rahmen[wzDither])
	}
	warteWeb(t, l)
	l.taste(key.NameSpace, 0)
	if !m.offen || m.cursor != int(webGIF) {
		t.Fatalf("Leertaste: offen %v, Cursor %d", m.offen, m.cursor)
	}
	l.taste(key.NameDownArrow, 0)
	l.r.Queue(key.Event{Name: key.NameReturn, State: key.Press})
	l.bild()
	if !l.fokus(w) {
		t.Error("nach Enter in der Liste liegt der Fokus nicht sofort bei der Web-Tafel")
	}
	l.setle()
	if m.offen || w.v.format != webWebP || !l.fokus(w) {
		t.Fatalf("↓ Enter: Liste %v, Format %v", m.offen, w.v.format)
	}
	l.taste(key.NameDownArrow, key.ModAlt)
	if !m.offen {
		t.Fatal("Alt+↓ öffnet nicht")
	}
	l.taste(key.NameEscape, 0)
	if m.offen || !w.offen {
		t.Fatalf("Esc: Liste %v, Tafel %v", m.offen, w.offen)
	}
	l.taste(key.NameReturn, 0) // Enter am Formatfeld öffnet die Liste, exportiert nicht
	if !m.offen || l.e.exportOffen {
		t.Fatalf("Enter: Liste %v, Dialog %v", m.offen, l.e.exportOffen)
	}
	l.taste(key.NameEscape, 0)
	l.taste(key.NameLeftArrow, 0)
	if w.v.format != webGIF {
		t.Errorf("← ohne Liste: %v", w.v.format)
	}
	l.taste(key.NameEscape, 0)
	if w.offen {
		t.Error("zweites Esc schließt nicht")
	}
}

// Bilder der Tafeln ohne Fenster (Sichtprobe mit SCHNAPP_BILD_ORDNER): JPEG mit Regler, PNG mit „Reduce colors“,
// WebP, die offene Liste der Formate, schmal mit dem Regler unter dem Wertfeld, und die Web-Tafel mit Liste.
func TestExporttafelAuswahlGezeichnet(t *testing.T) {
	speichere := func(name string, b *image.RGBA) {
		o := os.Getenv("SCHNAPP_BILD_ORDNER")
		if o == "" {
			return
		}
		f, err := os.Create(filepath.Join(o, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, b); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []struct {
		name   string
		format export.Format
		png    bool
		liste  bool
		breite int
	}{
		{"exporttafel-486-jpeg.png", export.JPG, false, false, 1200},
		{"exporttafel-486-png.png", export.PNG, true, false, 1200},
		{"exporttafel-486-webp.png", export.WEBP, false, false, 1200},
		{"exporttafel-486-liste.png", export.PNG, false, true, 1200},
		{"exporttafel-486-schmal.png", export.GIF, false, false, 400},
	} {
		l := exportTafelOffen(t, image.Pt(f.breite, 900))
		ex := &l.e.ex
		ex.setzeFormat(f.format)
		if f.png {
			ex.pngPalette(true)
		}
		warteExport(t, l)
		if f.liste {
			l.klick(mittenPunkt(ex.rahmen[ezFormat]))
		}
		if f.breite < 500 {
			if !l.e.exportReglerUnten(l.gtx(), ex.tafelR.Dx()) || ex.regler.Min.Y < ex.rahmen[ezFarben].Max.Y {
				t.Errorf("schmal: Regler %v nicht unter dem Feld %v", ex.regler, ex.rahmen[ezFarben])
			}
		} else if ex.reglerZiel() >= 0 && (ex.regler.Empty() || ex.regler.Min.Y != ex.rahmen[ezQualitaet].Min.Y &&
			ex.regler.Min.Y != ex.rahmen[ezFarben].Min.Y) {
			t.Errorf("%s: Regler %v nicht neben dem Wertfeld", f.name, ex.regler)
		}
		speichere(f.name, headlessBild(t, l.fenst, func(gtx layout.Context) { l.e.frame(gtx) }))
	}
	l := neuerWebLauf(t, image.Pt(1200, 800), 160, 120)
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	warteWeb(t, l)
	l.klick(mittenPunkt(l.e.web.rahmen[wzFormat]))
	speichere("webtafel-486-liste.png", headlessBild(t, l.fenst, func(gtx layout.Context) { l.e.frame(gtx) }))
}
