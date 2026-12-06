// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"errors"
	"image"
	"image/color"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/export"
)

// F-1554: Testlücken der Web- und Exporttafel (Sitzungs-Kritik A-8).

// webOffen öffnet die Web-Tafel in einem Fenster mit Bild b × h und wartet auf das erste Ergebnis.
func webOffen(t *testing.T, fenster image.Point, b, h int) (*menueLauf, *webTafel) {
	t.Helper()
	l := neuerWebLauf(t, fenster, b, h)
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	w := &l.e.web
	warteWeb(t, l)
	return l, w
}

// Strg+Rad über einer Hälfte zoomt zum Zeiger, das Rad allein verschiebt beide Hälften.
func TestWebRadZoomtUndVerschiebt(t *testing.T) {
	l, w := webOffen(t, image.Pt(1200, 800), 900, 700)
	halb, bild := l.e.webMasse()
	p := w.halb[1].r.Min.Add(image.Pt(100, 80))
	zoom0, mitte0 := w.ans.zoom, w.ans.wirksameMitte(halb, bild)
	l.rad(p, f32.Pt(0, -80), 0, key.ModShortcut) // nach oben = hineinzoomen
	if w.ans.zoom <= zoom0 {
		t.Errorf("Strg+Rad zoomt nicht hinein: %v → %v", zoom0, w.ans.zoom)
	}
	l.rad(p, f32.Pt(0, 160), 0, key.ModShortcut)
	if w.ans.zoom >= zoom0 {
		t.Errorf("Strg+Rad zoomt nicht hinaus: %v → %v", zoom0, w.ans.zoom)
	}
	w.ans = webAnsicht{zoom: 1}
	mitte0 = w.ans.wirksameMitte(halb, bild)
	l.rad(p, f32.Pt(0, 60), 0, 0)
	if m := w.ans.wirksameMitte(halb, bild); m.Y-mitte0.Y != 60 || m.X != mitte0.X || w.ans.zoom != 1 {
		t.Errorf("Rad verschiebt nicht um 60: Mitte %v → %v, Zoom %v", mitte0, m, w.ans.zoom)
	}
	// Umschalt+Rad verschiebt waagerecht.
	vor := w.ans.wirksameMitte(halb, bild)
	l.rad(p, f32.Pt(0, 40), 0, key.ModShift)
	if m := w.ans.wirksameMitte(halb, bild); m.X-vor.X != 40 || m.Y != vor.Y {
		t.Errorf("Umschalt+Rad: %v → %v", vor, m)
	}
	l.taste(key.NameEscape, 0)
}

// Zoom unter 100 % im Lauf: die Hälften zeigen das verkleinerte Bild (Ausschnitt größer als die Hälfte, Merker in
// Zielgröße), die Ansicht bleibt im Bild.
func TestWebZoomUnter100ImLauf(t *testing.T) {
	l, w := webOffen(t, image.Pt(1200, 800), 900, 700)
	w.setzeZoom(0.5, l.e.web.halb[0].r.Size(), image.Pt(900, 700))
	l.setle()
	halb, bild := l.e.webMasse()
	q, z := w.ans.ausschnitt(halb, bild)
	if w.ans.zoom != 0.5 || q.Dx() <= halb.X/2 {
		t.Fatalf("Zoom %v, Quelle %v bei Hälfte %v", w.ans.zoom, q, halb)
	}
	for i := range 2 {
		m := &w.merk[i]
		if !m.gesetzt || m.gross != z.Size() || m.quelle != q {
			t.Errorf("Hälfte %d: Merker gesetzt %v, Größe %v statt %v, Quelle %v statt %v", i, m.gesetzt, m.gross, z.Size(), m.quelle, q)
		}
	}
	if z.Dx() >= q.Dx() {
		t.Errorf("unter 100 %% nicht verkleinert: Ziel %v, Quelle %v", z, q)
	}
	l.taste(key.NameEscape, 0)
}

// ausschnittBild liest Palette und YCbCr richtig und rechnet mit dem Versatz des Bilds (Bounds.Min ≠ 0).
func TestAusschnittBildPalettedYCbCrMitVersatz(t *testing.T) {
	pal := color.Palette{color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 0, 255, 255}}
	p := image.NewPaletted(image.Rect(5, 7, 9, 11), pal)
	for y := 7; y < 11; y++ {
		for x := 5; x < 9; x++ {
			p.SetColorIndex(x, y, uint8((x+y)%2))
		}
	}
	k := ausschnittBild(p, image.Rect(1, 1, 3, 3), image.Pt(10, 10)) // 2×2 ab (6, 8), nicht vergrößert
	if k.Bounds().Size() != image.Pt(2, 2) {
		t.Fatalf("Größe %v", k.Bounds().Size())
	}
	for y := range 2 {
		for x := range 2 {
			want := color.NRGBAModel.Convert(p.At(6+x, 8+y)).(color.NRGBA)
			if got := k.NRGBAAt(x, y); got != want {
				t.Errorf("Paletted (%d,%d): %v statt %v", x, y, got, want)
			}
		}
	}
	y := image.NewYCbCr(image.Rect(3, 3, 11, 11), image.YCbCrSubsampleRatio420)
	for i := range y.Y {
		y.Y[i] = uint8(i * 3)
	}
	for i := range y.Cb {
		y.Cb[i], y.Cr[i] = 100, 160
	}
	k = ausschnittBild(y, image.Rect(2, 2, 6, 6), image.Pt(20, 20))
	for yy := range 4 {
		for x := range 4 {
			want := color.NRGBAModel.Convert(y.At(5+x, 5+yy)).(color.NRGBA)
			if got := k.NRGBAAt(x, yy); got != want {
				t.Errorf("YCbCr (%d,%d): %v statt %v", x, yy, got, want)
			}
		}
	}
	// verkleinert: Zielgröße, kein Absturz bei Versatz
	if g := ausschnittBild(y, image.Rect(0, 0, 8, 8), image.Pt(4, 4)).Bounds().Size(); g != image.Pt(4, 4) {
		t.Errorf("verkleinert %v", g)
	}
}

// kodiereWeb meldet einen Fehler des Kodierers und einen unlesbaren Strom, ohne ein Bild zu liefern.
func TestKodiereWebFehlerzweige(t *testing.T) {
	alt := exportKodierer
	t.Cleanup(func() { exportKodierer = alt })
	b := webTestbild(20, 10)
	boese := errors.New("kaputt")
	exportKodierer = func(*document.Dokument, image.Image, export.Format, io.Writer, export.Optionen) error { return boese }
	if r := kodiereWeb(7, nil, b, webStandard(), false); !errors.Is(r.err, boese) || r.bild != nil || r.gen != 7 || r.bytes != 0 {
		t.Errorf("Fehler des Kodierers: %+v", r)
	}
	exportKodierer = func(_ *document.Dokument, _ image.Image, _ export.Format, w io.Writer, _ export.Optionen) error {
		_, err := w.Write([]byte("kein Bild"))
		return err
	}
	for _, f := range []webFormat{webJPEG, webPNG8, webGIF, webWebP} {
		v := webStandard()
		v.format = f
		r := kodiereWeb(3, nil, b, v, false)
		if r.err == nil || r.bild != nil || r.bytes != len("kein Bild") {
			t.Errorf("%v: unlesbarer Strom ergibt %+v", f.name(), r)
		}
	}
}

// Das Ergebnis des Fehlers erscheint in der Tafel (rot im Titel) und sperrt „Export…“ nicht dauerhaft: der Lauf endet.
func TestWebTafelZeigtKodierfehler(t *testing.T) {
	alt := webKodierer
	t.Cleanup(func() { webKodierer = alt })
	webKodierer = func(gen int, _ *document.Dokument, _ image.Image, _ webVorgabe, _ bool) webKodiert {
		return webKodiert{gen: gen, err: errors.New("kaputt")}
	}
	l := neuerWebLauf(t, image.Pt(1200, 800), 80, 60)
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	w := &l.e.web
	warteWebLang(t, l, "Fehlerergebnis", func() bool { return w.letztes != nil })
	if w.letztes.err == nil || w.laeuft {
		t.Errorf("Ergebnis %+v, läuft %v", w.letztes, w.laeuft)
	}
	l.taste(key.NameEscape, 0)
}

// Die Größe des Originals aus einer früheren Öffnung (Tafel während der Messung geschlossen) gilt nicht für die neue.
func TestWebAltesOriginalVerworfen(t *testing.T) {
	l := neuerWebLauf(t, image.Pt(1200, 800), 80, 60)
	frei := make(chan struct{}, 2)
	var laeufe atomic.Int32
	alt := webOriginalGroesse
	webOriginalGroesse = func(*document.Dokument, image.Image, bool) (int, error) {
		n := laeufe.Add(1)
		select {
		case <-frei:
		case <-time.After(10 * time.Second):
		}
		return int(n) * 1000, nil
	}
	t.Cleanup(func() { webOriginalGroesse = alt })
	w := &l.e.web
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	warteWebLang(t, l, "erste Messung", func() bool { return laeufe.Load() == 1 })
	l.taste(key.NameEscape, 0)
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	warteWebLang(t, l, "Rendern", func() bool { return w.vorlage != nil })
	frei <- struct{}{} // die alte Messung endet (1000)
	warteWebLang(t, l, "zweite Messung", func() bool { return laeufe.Load() == 2 })
	if w.orig != nil {
		t.Errorf("Größe der früheren Öffnung übernommen: %+v", w.orig)
	}
	frei <- struct{}{}
	warteWebLang(t, l, "eigene Größe", func() bool { return w.orig != nil })
	if w.orig.bytes != 2000 {
		t.Errorf("Größe %d statt 2000", w.orig.bytes)
	}
	l.taste(key.NameEscape, 0)
}

// Esc im Reglerzug schließt die Tafel und beendet den Zug; die nächste Öffnung beginnt ohne gezogenen Regler.
func TestWebEscImReglerzug(t *testing.T) {
	l, w := webOffen(t, image.Pt(1200, 800), 80, 60)
	r := w.regler
	p := image.Pt(r.Min.X+r.Dx()/4, r.Min.Y+r.Dy()/2)
	l.maus(pointer.Move, p, 0)
	l.setle()
	l.maus(pointer.Press, p, pointer.ButtonPrimary)
	l.setle()
	if !w.reglerZ {
		t.Fatal("Vorbedingung: Regler wird nicht gezogen")
	}
	l.taste(key.NameEscape, 0)
	if w.offen || w.reglerZ {
		t.Errorf("nach Esc: offen %v, Reglerzug %v", w.offen, w.reglerZ)
	}
	l.maus(pointer.Release, p, 0)
	l.setle()
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	if w.reglerZ {
		t.Error("neue Öffnung mit gezogenem Regler")
	}
	l.taste(key.NameEscape, 0)
}

// TestWebTafelSperren über den echten Weg: Esc schließt, danach ist der Wechsel frei und der Abzug freigegeben.
func TestWebTafelSperrenNachEsc(t *testing.T) {
	l := neuerLeistenLauf(t, image.Pt(1200, 800), 3)
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	w := &l.e.web
	warteWebLang(t, l.menueLauf, "Rendern", func() bool { return w.vorlage != nil })
	if l.e.wechselAnfrage(l.pfade[0]) {
		t.Fatal("Wechsel bei offener Web-Tafel angenommen")
	}
	l.taste(key.NameEscape, 0)
	if w.offen || w.d != nil || w.vorlage != nil {
		t.Fatalf("Esc schließt die Tafel nicht richtig: offen %v", w.offen)
	}
	if !l.e.wechselAnfrage(l.pfade[0]) {
		t.Error("Wechsel nach dem Schließen mit Esc nicht möglich")
	}
	l.ruhig()
}

// Das Mausrad über der Vorschau und über einem Farbfeld der Exporttafel rollt den Inhalt (und die Leinwand dahinter
// bleibt stehen).
func TestExporttafelRadUeberVorschauUndFarbfeld(t *testing.T) {
	l := gifTafelIn(t, image.Pt(700, 420))
	ex := &l.e.ex
	vieleFarben(l)
	warteGIF(t, l)
	if ex.roll.rollMax <= 0 || ex.bildR.Empty() || len(ex.felderR) == 0 {
		t.Fatalf("Vorbedingung: rollMax %d, Vorschau %v, Felder %d", ex.roll.rollMax, ex.bildR, len(ex.felderR))
	}
	leinwand := l.e.s.Abb
	sicht := exportSicht(l)
	rad := func(p image.Point) {
		l.r.Queue(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(float32(p.X), float32(p.Y)),
			Scroll: f32.Pt(0, 80)})
		l.setle()
	}
	ex.roll.rollen = 0
	rad(mittenPunkt(ex.bildR.Intersect(sicht)))
	if ex.roll.rollen <= 0 {
		t.Errorf("Rad über der Vorschau %v rollte nicht", ex.bildR)
	}
	ex.roll.rollen = ex.roll.rollMax / 2
	l.setle()
	var feld image.Rectangle
	for _, r := range ex.felderR {
		if r.In(sicht) {
			feld = r
			break
		}
	}
	if feld.Empty() {
		t.Fatal("kein Farbfeld im Bild")
	}
	vor := ex.roll.rollen
	rad(mittenPunkt(feld))
	if ex.roll.rollen <= vor {
		t.Errorf("Rad über dem Farbfeld %v rollte nicht: %d → %d", feld, vor, ex.roll.rollen)
	}
	if l.e.s.Abb != leinwand {
		t.Errorf("Leinwand hinter der Tafel bewegt: %+v → %+v", leinwand, l.e.s.Abb)
	}
}
