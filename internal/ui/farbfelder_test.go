// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Paletten (ADR-0021 Nachtrag 29 Punkt 3, Karte #317; vorher eigene Farbfelder, Nachtrag 24, Karte #364).

import (
	"image"
	"image/color"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// farbfelderDatei leitet das Speichern der Paletten in eine eigene Datei um und liefert ihren Pfad.
func farbfelderDatei(t *testing.T) string {
	t.Helper()
	pfad := filepath.Join(t.TempDir(), "colors.ini")
	alt := aenderePaletten
	aenderePaletten = func(eigene string, aend func(settings.Farbdatei, bool) settings.Farbdatei) (settings.Farbdatei, error) {
		return settings.AenderePalettenDatei(pfad, eigene, aend)
	}
	t.Cleanup(func() { aenderePaletten = alt })
	return pfad
}

// gelesen liest die Datei der Paletten zurück.
func gelesen(t *testing.T, pfad string) settings.Farbdatei {
	t.Helper()
	f, da, warn := settings.LadePalettenDatei(pfad, "Custom")
	if !da || len(warn) != 0 {
		t.Fatalf("Datei: da %v, Warnungen %q", da, warn)
	}
	return f
}

// waehleListe öffnet die Liste i über ihren Knopf und klickt den Eintrag mit dem Text text.
func (l *menueLauf) waehleEintrag(t *testing.T, text string) {
	t.Helper()
	for i, en := range l.e.menueEintraege() {
		if en.text == text {
			l.klick(mittenPunkt(l.e.menue.rahmen[i]))
			return
		}
	}
	t.Fatalf("Eintrag %q fehlt", text)
}

// Ohne Datei zeigt die Leiste Standard (die bisherigen eingebauten Farbfelder vorn), ohne „+“; ein Klick setzt die
// Farbe.
func TestPaletteStandardOhneDatei(t *testing.T) {
	farbfelderDatei(t)
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	f := &l.e.seite.ff
	if k, i := f.paletteWahl(); k != canvas.PaletteStandard || i >= 0 {
		t.Fatalf("Wahl ohne Datei: %q %d", k, i)
	}
	if !slices.Equal(l.e.paletteFarben()[:7], canvas.StandardFarbfelder) || !f.plusRahmen.Empty() {
		t.Fatalf("Standard: %v, „+“ %v", l.e.paletteFarben(), f.plusRahmen)
	}
	l.klick(mittenPunkt(f.rahmen[4])) // Weiß
	if got := l.e.s.AktuelleFarbe(); got != canvas.StandardFarbfelder[4] {
		t.Fatalf("Klick auf Weiß: %v", got)
	}
	// Rechtsklick an einer eingebauten: Menü mit grauen Einträgen und Erklärung, nichts geändert.
	l.rechtsklick(mittenPunkt(f.rahmen[0]))
	if !l.e.menue.offen || l.e.menue.welches != listePalettenMenue {
		t.Fatal("Rechtsklick öffnet kein Menü")
	}
	for _, en := range l.e.menueEintraege() {
		if en.an || !strings.Contains(en.erklaerung, "Built-in palette") {
			t.Errorf("Eintrag %q an eingebauter Palette: an %v, Erklärung %q", en.text, en.an, en.erklaerung)
		}
	}
}

// Auswahl und Menü „⋯“: Kontrastreich wählen, als neue Palette speichern (Namensfeld, Enter übernimmt einen Namen),
// Farbe hinzufügen, ersetzen, verschieben, entfernen, umbenennen und löschen — jede Änderung steht sofort in der Datei.
func TestPaletteVerwalten(t *testing.T) {
	pfad := farbfelderDatei(t)
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	f := &l.e.seite.ff
	l.klick(mittenPunkt(f.feldRahmen))
	l.waehleEintrag(t, "High contrast")
	if k, _ := f.paletteWahl(); k != canvas.PaletteKontrastreich || gelesen(t, pfad).Gewaehlt != "builtin:high-contrast" {
		t.Fatalf("Wahl %q, Datei %q", k, gelesen(t, pfad).Gewaehlt)
	}
	kontrast, _ := canvas.EingebautePaletteVon(canvas.PaletteKontrastreich)
	l.klick(mittenPunkt(f.mehrRahmen))
	l.waehleEintrag(t, "Save as new palette…")
	if f.umbenennen != "High contrast" || f.name.rahmen.Empty() || !l.fokus(&f.name) {
		t.Fatalf("Namensfeld: %q, Rahmen %v, Fokus %v", f.umbenennen, f.name.rahmen, l.fokus(&f.name))
	}
	l.tippe("Web")
	l.taste(key.NameReturn, 0)
	d := gelesen(t, pfad)
	if f.umbenennen != "" || len(d.Paletten) != 1 || d.Paletten[0].Name != "Web" || d.Gewaehlt != "own:Web" ||
		!slices.Equal(d.Paletten[0].Farben, kontrast.Farben) {
		t.Fatalf("nach dem Speichern: Feld %q, Datei %+v", f.umbenennen, d)
	}
	// Volle Palette: kein „+“.
	if !f.plusRahmen.Empty() {
		t.Errorf("„+“ an voller Palette %v", f.plusRahmen)
	}
	// Entfernen per Entf, dann „+“ nimmt die aktuelle Farbe auf.
	weg := d.Paletten[0].Farben[0]
	l.fokusiere(&f.knoepfe[0])
	n := len(l.e.s.D.Objekte())
	l.taste(key.NameDeleteForward, 0)
	if d := gelesen(t, pfad); slices.Contains(d.Paletten[0].Farben, weg) || len(l.e.s.D.Objekte()) != n {
		t.Fatalf("nach Entf: %v, Objekte %d", d.Paletten[0].Farben, len(l.e.s.D.Objekte()))
	}
	neu := color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xFF}
	l.e.s.SetzeHex(canvas.HexText(neu))
	l.setle()
	l.klick(mittenPunkt(f.plusRahmen))
	if d := gelesen(t, pfad); d.Paletten[0].Farben[7] != neu {
		t.Fatalf("nach „+“: %v", d.Paletten[0].Farben)
	}
	// Rechtsklick: nach links, ersetzen, entfernen.
	l.rechtsklick(mittenPunkt(f.rahmen[7]))
	l.waehleEintrag(t, "Move left")
	if d := gelesen(t, pfad); d.Paletten[0].Farben[6] != neu {
		t.Fatalf("nach links: %v", d.Paletten[0].Farben)
	}
	ersatz := color.NRGBA{R: 0xAB, A: 0xFF}
	l.e.s.SetzeHex(canvas.HexText(ersatz))
	l.setle()
	l.rechtsklick(mittenPunkt(f.rahmen[6]))
	l.waehleEintrag(t, "Replace with current color")
	if d := gelesen(t, pfad); d.Paletten[0].Farben[6] != ersatz || slices.Contains(d.Paletten[0].Farben, neu) {
		t.Fatalf("ersetzt: %v", d.Paletten[0].Farben)
	}
	l.rechtsklick(mittenPunkt(f.rahmen[6]))
	l.waehleEintrag(t, "Remove")
	if d := gelesen(t, pfad); len(d.Paletten[0].Farben) != 7 || slices.Contains(d.Paletten[0].Farben, ersatz) {
		t.Fatalf("entfernt: %v", d.Paletten[0].Farben)
	}
	// Umbenennen, Esc verwirft; dann übernehmen.
	l.klick(mittenPunkt(f.mehrRahmen))
	l.waehleEintrag(t, "Rename…")
	l.tippe("Weg")
	l.taste(key.NameEscape, 0)
	if d := gelesen(t, pfad); d.Paletten[0].Name != "Web" || f.umbenennen != "" {
		t.Fatalf("Esc: %q, Feld %q", d.Paletten[0].Name, f.umbenennen)
	}
	l.klick(mittenPunkt(f.mehrRahmen))
	l.waehleEintrag(t, "Rename…")
	l.tippe("Netz")
	l.taste(key.NameReturn, 0)
	if d := gelesen(t, pfad); d.Paletten[0].Name != "Netz" || d.Gewaehlt != "own:Netz" {
		t.Fatalf("umbenannt: %+v", d)
	}
	// Löschen: zurück auf Standard.
	l.klick(mittenPunkt(f.mehrRahmen))
	l.waehleEintrag(t, "Delete")
	if d := gelesen(t, pfad); len(d.Paletten) != 0 || d.Gewaehlt != "" {
		t.Fatalf("gelöscht: %+v", d)
	}
	if k, _ := f.paletteWahl(); k != canvas.PaletteStandard {
		t.Errorf("nach dem Löschen gezeigt: %q", k)
	}
}

// Neue leere Palette: Namensfeld, nur „+“; ein schon vergebener Name bleibt rot stehen.
func TestPaletteNeuLeer(t *testing.T) {
	pfad := farbfelderDatei(t)
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	f := &l.e.seite.ff
	for range 2 {
		l.klick(mittenPunkt(f.mehrRahmen))
		l.waehleEintrag(t, "New empty palette…")
		l.taste(key.NameReturn, 0) // Name bleibt
	}
	d := gelesen(t, pfad)
	if len(d.Paletten) != 2 || d.Paletten[0].Name != "Palette" || d.Paletten[1].Name != "Palette 2" ||
		len(d.Paletten[1].Farben) != 0 || f.rahmen[0] != (image.Rectangle{}) || f.plusRahmen.Empty() {
		t.Fatalf("zwei leere: %+v, „+“ %v", d, f.plusRahmen)
	}
	l.klick(mittenPunkt(f.mehrRahmen))
	l.waehleEintrag(t, "Rename…")
	l.tippe("Palette")
	l.taste(key.NameReturn, 0)
	if !f.name.fehler || f.umbenennen != "Palette 2" {
		t.Errorf("vergebener Name: Fehler %v, Feld %q", f.name.fehler, f.umbenennen)
	}
	// Die Fußzeile sagt, warum (F-1649, Mutant PU8: Umbenannt lehnt selbst ab, nur ohne Grund).
	if !strings.Contains(l.e.meldung.Text, "already exists") {
		t.Errorf("vergebener Name ohne Meldung: %q", l.e.meldung.Text)
	}
}

// „Aus dem Bild“ zeigt die Farben der Aufnahme, ohne „+“; als neue Palette gespeichert wird sie änderbar.
func TestPaletteAusDemBild(t *testing.T) {
	pfad := farbfelderDatei(t)
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	f := &l.e.seite.ff
	// Das Testbild ist durchsichtig: zwei Flächen hineinmalen, bevor die Palette rechnet.
	img := l.e.s.D.OriginalBild()
	for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
		for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
			c := color.NRGBA{R: 200, G: 30, B: 30, A: 255}
			if x >= img.Rect.Dx()/2 {
				c = color.NRGBA{R: 20, G: 40, B: 200, A: 255}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	l.klick(mittenPunkt(f.feldRahmen))
	l.waehleEintrag(t, "From image")
	bild := l.e.s.BildFarben()
	if len(bild) != 2 || !slices.Equal(l.e.paletteFarben(), bild) || !f.plusRahmen.Empty() {
		t.Fatalf("Aus dem Bild: %v, Leiste %v, „+“ %v", bild, l.e.paletteFarben(), f.plusRahmen)
	}
	l.klick(mittenPunkt(f.mehrRahmen))
	l.waehleEintrag(t, "Save as new palette…")
	l.taste(key.NameReturn, 0)
	if d := gelesen(t, pfad); len(d.Paletten) != 1 || d.Paletten[0].Name != "From image" || !slices.Equal(d.Paletten[0].Farben, bild) {
		t.Errorf("Kopie: %+v", d)
	}
}

// Ein Fehler beim Schreiben lässt die Paletten, wie sie sind, und sagt es in der Statuszeile.
func TestFarbfelderFehlerBleibt(t *testing.T) {
	alt := aenderePaletten
	aenderePaletten = func(string, func(settings.Farbdatei, bool) settings.Farbdatei) (settings.Farbdatei, error) {
		return settings.Farbdatei{}, settings.ErrFarbenGesperrt
	}
	t.Cleanup(func() { aenderePaletten = alt })
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	f := &l.e.seite.ff
	l.klick(mittenPunkt(f.mehrRahmen))
	l.waehleEintrag(t, "New empty palette…")
	if len(f.datei.Paletten) != 0 || f.umbenennen != "" || !l.e.meldung.Fehler {
		t.Errorf("nach Fehler: %+v, Feld %q, Meldung %+v", f.datei, f.umbenennen, l.e.meldung)
	}
}

// Laden: Warnungen auf die Fehlerausgabe, die gemerkte Palette gilt.
func TestFarbfelderLaden(t *testing.T) {
	alt := ladePaletten
	t.Cleanup(func() { ladePaletten = alt })
	e := testEditor(t)
	ladePaletten = func(string) (settings.Farbdatei, bool, []string) {
		return settings.Farbdatei{Gewaehlt: "own:A", Paletten: []settings.Palette{{Name: "A", Farben: []color.NRGBA{{R: 1, A: 255}}}}}, true, nil
	}
	e.farbfelderLaden()
	if !e.seite.ff.geladen || !slices.Equal(e.paletteFarben(), []color.NRGBA{{R: 1, A: 255}}) {
		t.Errorf("gemerkte Palette: %v", e.paletteFarben())
	}
	ladePaletten = func(string) (settings.Farbdatei, bool, []string) {
		return settings.Farbdatei{Gewaehlt: "own:fehlt"}, true, nil
	}
	e.farbfelderLaden()
	if k, _ := e.seite.ff.paletteWahl(); k != canvas.PaletteStandard {
		t.Errorf("fehlende gemerkte Palette: %q", k)
	}
}

func TestFarbfeldHinweise(t *testing.T) {
	farbfelderDatei(t)
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	f := &l.e.seite.ff
	l.fokusiere(&f.knoepfe[1])
	if h := l.e.hinweis(); !strings.HasPrefix(h, "Color #") {
		t.Errorf("Hinweis am Feld einer eingebauten Palette: %q", h)
	}
	l.klick(mittenPunkt(f.mehrRahmen))
	l.waehleEintrag(t, "Save as new palette…")
	l.taste(key.NameReturn, 0)
	l.fokusiere(&f.knoepfe[1])
	if h := l.e.hinweis(); !strings.Contains(h, "Right-click for more") {
		t.Errorf("Hinweis am Feld einer eigenen Palette: %q", h)
	}
}

// „Erweitert“ (ADR-0021 Nachtrag 29 Punkt 5): zu als Voreinstellung, ein Klick klappt auf und merkt es in der Datei;
// „Gut sichtbar hier“ und „Aus dem Bild“ setzen ihre Farbe.
func TestPaletteErweitert(t *testing.T) {
	pfad := farbfelderDatei(t)
	l := neuerMenueLauf(t, image.Pt(1200, 1100))
	f := &l.e.seite.ff
	img := l.e.s.D.OriginalBild()
	for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
		for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 20, G: 20, B: 30, A: 255})
		}
	}
	if f.datei.Erweitert || !f.sichtRahm[0].Empty() {
		t.Fatal("„Erweitert“ von Anfang an offen")
	}
	l.fokusiere(&f.erwKopf)
	if h := l.e.hinweis(); !strings.Contains(h, "More ways") {
		t.Errorf("Hinweis am Kopf %q", h)
	}
	l.klick(mittenPunkt(f.erwRahmen))
	if !f.datei.Erweitert || !gelesen(t, pfad).Erweitert || f.sichtRahm[2].Empty() || f.bildRahmen[0].Empty() {
		t.Fatalf("aufgeklappt: %v, Datei %v, Lagen %v %v", f.datei.Erweitert, gelesen(t, pfad).Erweitert, f.sichtRahm, f.bildRahmen)
	}
	l.klick(mittenPunkt(f.sichtRahm[0]))
	if got := l.e.s.AktuelleFarbe(); got != l.e.s.SichtbareFarben()[0] || canvas.HSVAus(got).V != 1 {
		t.Errorf("Gegenfarbe auf dunklem Bild: %v", got)
	}
	l.klick(mittenPunkt(f.sichtRahm[2]))
	if got := l.e.s.AktuelleFarbe(); got != (color.NRGBA{A: 255}) {
		t.Errorf("Dunkel: %v", got)
	}
	l.klick(mittenPunkt(f.bildRahmen[0]))
	if got := l.e.s.AktuelleFarbe(); got != (color.NRGBA{R: 20, G: 20, B: 30, A: 255}) {
		t.Errorf("Aus dem Bild: %v", got)
	}
	l.fokusiere(&f.bildKn[0])
	if h := l.e.hinweis(); !strings.Contains(h, "from the image") {
		t.Errorf("Hinweis %q", h)
	}
	l.klick(mittenPunkt(f.erwRahmen))
	if f.datei.Erweitert || gelesen(t, pfad).Erweitert || !f.sichtRahm[0].Empty() {
		t.Error("zugeklappt bleibt offen")
	}
}

// Die Schwelle, ab der die Ebenen von selbst einklappen, rechnet Palette und „Erweitert“ mit (ADR-0021 Nachtrag 24
// Punkt 7, F-839): Bleiben sie offen, passt die Leiste ohne Rollen.
func TestEbenenSchwelleMitPalette(t *testing.T) {
	farbfelderDatei(t)
	l := neuerMenueLauf(t, image.Pt(1200, 700))
	for _, erweitert := range []bool{false, true} {
		l.e.seite.ff.datei.Erweitert = erweitert
		gefunden := false
		for h := 700; h <= 1400; h += 2 {
			l.fenst = image.Pt(1200, h)
			l.setle()
			if l.e.ebenen.autoZu {
				continue
			}
			gefunden = true
			if r := l.e.seite.roll.rollMax; r != 0 {
				t.Errorf("Erweitert %v: bei %d px offen, aber die Leiste rollt um %d", erweitert, h, r)
			}
			break
		}
		if !gefunden {
			t.Errorf("Erweitert %v: Ebenen bleiben bis 1400 px eingeklappt", erweitert)
		}
	}
}

// „+“ an einer eigenen Palette: grau mit Hinweis, solange die aktuelle Farbe schon darin steht (FF4, FF8).
func TestPalettePlusVorhandeneFarbe(t *testing.T) {
	farbfelderDatei(t)
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	f := &l.e.seite.ff
	l.klick(mittenPunkt(f.mehrRahmen))
	l.waehleEintrag(t, "New empty palette…")
	l.taste(key.NameReturn, 0)
	rot := color.NRGBA{R: 0xD0, A: 0xFF}
	l.e.s.SetzeHex(canvas.HexText(rot))
	l.setle()
	if !l.e.kannFarbfeldHinzu() || !strings.Contains(l.e.farbfeldPlusText(), "Adds the current color") {
		t.Fatalf("neue Farbe: „+“ %v, Hinweis %q", l.e.kannFarbfeldHinzu(), l.e.farbfeldPlusText())
	}
	l.klick(mittenPunkt(f.plusRahmen))
	if l.e.kannFarbfeldHinzu() {
		t.Error("„+“ an, obwohl die Farbe schon in der Palette steht")
	}
	l.fokusiere(&f.plus)
	if h := l.e.hinweis(); !strings.Contains(h, "already in this palette") {
		t.Errorf("Hinweis an „+“: %q", h)
	}
}

// Scheitert das Umbenennen beim Schreiben, bleibt das Namensfeld offen und rot (FF6).
func TestPaletteUmbenennenFehlerBleibt(t *testing.T) {
	pfad := farbfelderDatei(t)
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	f := &l.e.seite.ff
	l.klick(mittenPunkt(f.mehrRahmen))
	l.waehleEintrag(t, "New empty palette…")
	l.taste(key.NameReturn, 0)
	alt := aenderePaletten
	aenderePaletten = func(string, func(settings.Farbdatei, bool) settings.Farbdatei) (settings.Farbdatei, error) {
		return settings.Farbdatei{}, settings.ErrFarbenGesperrt
	}
	t.Cleanup(func() { aenderePaletten = alt })
	l.klick(mittenPunkt(f.mehrRahmen))
	l.waehleEintrag(t, "Rename…")
	l.tippe("Neu")
	l.taste(key.NameReturn, 0)
	if f.umbenennen != "Palette" || !f.name.fehler || !l.e.meldung.Fehler {
		t.Errorf("nach Fehler: Feld %q, rot %v, Meldung %+v", f.umbenennen, f.name.fehler, l.e.meldung)
	}
	if d := gelesen(t, pfad); d.Paletten[0].Name != "Palette" {
		t.Errorf("Datei: %+v", d)
	}
}

// F-836: Entf entfernt ein Feld und ein Klick auf ein späteres folgt im selben Bild. tasten läuft vor der Leiste; der
// Klick gilt der Farbe, die beim Klicken dort stand, nicht dem nachgerückten Nachbarn.
func TestFarbfelderEntfernenUndKlickImSelbenBild(t *testing.T) {
	farbfelderDatei(t)
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	f := &l.e.seite.ff
	l.klick(mittenPunkt(f.mehrRahmen))
	l.waehleEintrag(t, "Save as new palette…")
	l.taste(key.NameReturn, 0)
	vorher := slices.Clone(l.e.paletteFarben())
	l.fokusiere(&f.knoepfe[0])
	spaeteres := mittenPunkt(f.rahmen[2])
	l.r.Queue(key.Event{Name: key.NameDeleteForward, State: key.Press})
	l.maus(pointer.Move, spaeteres, 0)
	l.maus(pointer.Press, spaeteres, pointer.ButtonPrimary)
	l.maus(pointer.Release, spaeteres, 0)
	l.setle()
	if len(l.e.paletteFarben()) != len(vorher)-1 {
		t.Fatalf("%d Farben, Soll %d", len(l.e.paletteFarben()), len(vorher)-1)
	}
	if got := l.e.s.AktuelleFarbe(); got != vorher[2] {
		t.Errorf("der Klick setzte %v, an der Stelle stand %v (Nachbar %v)", got, vorher[2], vorher[3])
	}
}

// eigenePaletteLeer legt über „⋯“ eine leere eigene Palette an und schließt das Namensfeld.
func (l *menueLauf) eigenePaletteLeer(t *testing.T) {
	t.Helper()
	f := &l.e.seite.ff
	l.klick(mittenPunkt(f.mehrRahmen))
	l.waehleEintrag(t, "New empty palette…")
	l.taste(key.NameReturn, 0)
}

// Kritik #317 K-1: Ein Klick auf „+“ übernimmt den getippten Palettennamen, statt ihn zu verwerfen.
func TestPaletteNameUeberPlus(t *testing.T) {
	pfad := farbfelderDatei(t)
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	f := &l.e.seite.ff
	l.klick(mittenPunkt(f.mehrRahmen))
	l.waehleEintrag(t, "New empty palette…")
	l.tippe("Kunde A")
	l.klick(mittenPunkt(f.plusRahmen))
	if d := gelesen(t, pfad); d.Index("Kunde A") < 0 || f.umbenennen != "" {
		t.Errorf("nach Klick auf „+“: %+v, Feld %q", d.Paletten, f.umbenennen)
	}
}

// Kritik #317 K-2: Entf an „+“, „⋯“ oder der Auswahl löscht kein Objekt der Leinwand.
func TestPaletteEntfLoeschtKeinObjekt(t *testing.T) {
	farbfelderDatei(t)
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	f := &l.e.seite.ff
	l.eigenePaletteLeer(t)
	n := len(l.e.s.D.Objekte())
	for _, c := range []any{&f.plus, &f.mehr, &f.feld, &f.erwKopf} {
		l.fokusiere(c)
		l.taste(key.NameDeleteForward, 0)
		if len(l.e.s.D.Objekte()) != n {
			t.Fatalf("Entf an %T löschte ein Objekt", c)
		}
	}
}

// Kritik #317 K-3: An einer vollen eigenen Palette sagt der Hinweis eines Felds, dass sie voll ist.
func TestPaletteVollHinweis(t *testing.T) {
	farbfelderDatei(t)
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	f := &l.e.seite.ff
	l.klick(mittenPunkt(f.mehrRahmen))
	l.waehleEintrag(t, "Save as new palette…") // Standard: acht Farben
	l.taste(key.NameReturn, 0)
	l.fokusiere(&f.knoepfe[0])
	if h := l.e.hinweis(); !strings.Contains(h, "Palette full (8 colors)") {
		t.Errorf("Hinweis %q", h)
	}
}

// Kritik #317 K-4 und K-5: Hat ein zweites Fenster die Palette gelöscht, meldet „+“ einen Fehler statt Erfolg; ein
// anderes Fenster, das eine andere Palette wählt, ändert die Wahl dieses Fensters nicht.
func TestPaletteZweitesFenster(t *testing.T) {
	pfad := farbfelderDatei(t)
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	f := &l.e.seite.ff
	l.eigenePaletteLeer(t)
	l.eigenePaletteLeer(t) // „Palette 2“ gewählt
	// Zweites Fenster: wählt Pastell und löscht „Palette 2“.
	if _, err := settings.AenderePalettenDatei(pfad, "Custom", func(d settings.Farbdatei, _ bool) settings.Farbdatei {
		d.Gewaehlt = "builtin:pastel"
		n, _ := d.Geloescht("Palette 2")
		return n
	}); err != nil {
		t.Fatal(err)
	}
	l.e.s.SetzeHex("#123456")
	l.setle()
	l.klick(mittenPunkt(f.plusRahmen))
	if !l.e.meldung.Fehler || !strings.Contains(l.e.meldung.Text, "another window") {
		t.Errorf("Meldung %+v", l.e.meldung)
	}
	// Dieses Fenster wählt „Palette“; das zweite wählt Graustufen; eine Farbe hier lässt die eigene Wahl stehen.
	l.klick(mittenPunkt(f.feldRahmen))
	l.waehleEintrag(t, "Palette")
	if _, err := settings.AenderePalettenDatei(pfad, "Custom", func(d settings.Farbdatei, _ bool) settings.Farbdatei {
		d.Gewaehlt = "builtin:grayscale"
		return d
	}); err != nil {
		t.Fatal(err)
	}
	l.klick(mittenPunkt(f.plusRahmen))
	if name, eigen := f.eigenePalette(); !eigen || name != "Palette" {
		t.Errorf("Wahl nach Änderung im zweiten Fenster: %q %v", name, eigen)
	}
	if gelesen(t, pfad).Paletten[0].Farben[0] != (color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xFF}) {
		t.Errorf("Farbe nicht in „Palette“: %+v", gelesen(t, pfad))
	}
}

// Kritik #317 K-8: Die Leertaste öffnet die Auswahl der Palette wie Enter (Fokus auf der gezeigten Palette).
func TestPaletteLeertaste(t *testing.T) {
	farbfelderDatei(t)
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	f := &l.e.seite.ff
	l.fokusiere(&f.feld)
	l.taste(key.NameSpace, 0)
	if !l.e.menue.offen || l.e.menue.welches != listePalette || !l.e.menue.perTasteOffen {
		t.Fatalf("Leertaste an „Palette“: offen %v, Liste %d, per Taste %v", l.e.menue.offen, l.e.menue.welches, l.e.menue.perTasteOffen)
	}
	if en := l.e.menueEintraege(); l.e.menue.cursor < 0 || !en[l.e.menue.cursor].aktiv {
		t.Errorf("Cursor %d nicht auf der gezeigten Palette", l.e.menue.cursor)
	}
}

// Kritik #317 K-9: Klappt die Leiste ein, während das Namensfeld offen ist, endet das Umbenennen ohne Übernahme.
func TestPaletteNamensfeldEndetBeimEinklappen(t *testing.T) {
	pfad := farbfelderDatei(t)
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	f := &l.e.seite.ff
	l.eigenePaletteLeer(t)
	l.klick(mittenPunkt(f.mehrRahmen))
	l.waehleEintrag(t, "Rename…")
	l.tippe("Halb")
	l.taste("B", key.ModShortcut|key.ModShift)
	l.setle()
	l.taste("B", key.ModShortcut|key.ModShift)
	l.setle()
	if f.umbenennen != "" || f.feldRahmen.Empty() {
		t.Errorf("nach Ein- und Ausklappen: Feld %q, Auswahl %v", f.umbenennen, f.feldRahmen)
	}
	if d := gelesen(t, pfad); d.Paletten[0].Name != "Palette" {
		t.Errorf("Name übernommen: %q", d.Paletten[0].Name)
	}
}

// Nebenbefund zu K-8: Auch an der Strichart öffnet die Leertaste die Liste wie Enter.
func TestStrichartLeertaste(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	mehrOptionenAn(l.e.s) // die seltenen Zeilen zeigen (ADR-0031 Nachtrag 18)
	l.setle()
	l.e.s.Auswahl = 0
	l.e.s.SetzeWerkzeug(canvas.WerkzeugKasten)
	l.setle()
	l.fokusiere(&l.e.strichart.feld)
	l.taste(key.NameSpace, 0)
	if !l.e.menue.offen || l.e.menue.welches != listeStrichart || !l.e.menue.perTasteOffen {
		t.Errorf("Leertaste an der Strichart: offen %v, Liste %d, per Taste %v", l.e.menue.offen, l.e.menue.welches, l.e.menue.perTasteOffen)
	}
}
