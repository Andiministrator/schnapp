// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/export"
	"github.com/Andiministrator/schnapp/internal/portal"
)

// webTestbild ist ein Verlauf mit Rauschen: JPEG und Palette ändern daran die Dateigröße deutlich.
func webTestbild(b, h int) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, b, h))
	x := uint32(12345)
	for y := range h {
		for i := range b {
			x = x*1664525 + 1013904223
			m.SetNRGBA(i, y, color.NRGBA{R: uint8(i * 255 / b), G: uint8(y * 255 / h), B: uint8(x >> 24), A: 255})
		}
	}
	return m
}

// neuerWebLauf ist ein Lauf mit einem Bild der Größe b × h.
func neuerWebLauf(t *testing.T, fenster image.Point, b, h int) *menueLauf {
	t.Helper()
	l := neuerMenueLauf(t, fenster)
	d, err := document.Neu(webTestbild(b, h))
	if err != nil {
		t.Fatal(err)
	}
	l.e.s = canvas.NeueSitzung(d)
	l.e.bildNeu()
	l.setle()
	l.fokusiere(l.e)
	return l
}

// warteWeb wartet, bis die Tafel gerendert, die jüngste Wahl kodiert und das Original gemessen hat.
func warteWeb(t *testing.T, l *menueLauf) {
	t.Helper()
	warteWebLang(t, l, "Web-Vorschau", func() bool {
		w := &l.e.web
		return w.vorlage != nil && !w.veraltet() && !w.laeuft && w.orig != nil
	})
	l.setle()
}

// ADR-0069 Punkte 1, 2, 4 und 7: Strg+Alt+Umschalt+E öffnet die Tafel; rechts steht das kodierte Bild in voller
// Auflösung, links das Original mit seiner PNG-Größe; der Regler ändert die Größe; „Export…“ öffnet den Dialog mit
// dem Filter des Formats; die Wahl bleibt im Fenster getrennt von der Exporttafel.
func TestWebTafelAblauf(t *testing.T) {
	l := neuerWebLauf(t, image.Pt(1200, 800), 160, 120)
	var anfragen []portal.Anfrage
	alt := exportDialog
	exportDialog = func(_ context.Context, a portal.Anfrage) (portal.Ergebnis, error) {
		anfragen = append(anfragen, a)
		return portal.Ergebnis{}, portal.ErrAbgebrochen
	}
	t.Cleanup(func() { exportDialog = alt })
	l.e.titel = "aufnahme.png"

	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	w := &l.e.web
	if !w.offen || l.e.ex.offen || !l.e.tafelOffen() {
		t.Fatalf("Web-Tafel %v, Exporttafel %v", w.offen, l.e.ex.offen)
	}
	warteWeb(t, l)
	if w.v.format != webJPEG || w.letztes.err != nil || w.letztes.bytes <= 0 || w.orig.bytes <= 0 {
		t.Fatalf("Ergebnis %+v, Original %+v", w.letztes, w.orig)
	}
	if g := w.letztes.bild.Bounds().Size(); g != image.Pt(160, 120) {
		t.Errorf("rechte Hälfte nicht in voller Auflösung: %v", g)
	}
	q90 := w.letztes.bytes
	w.fokusAuf(wzWert)
	l.tippe("1")
	l.tippe("0")
	if w.v.qualitaet != 10 {
		t.Fatalf("Qualität %d", w.v.qualitaet)
	}
	warteWeb(t, l)
	if w.letztes.bytes >= q90 {
		t.Errorf("Qualität 10 nicht kleiner: %d gegen %d", w.letztes.bytes, q90)
	}
	w.fokusAuf(wzFormat)
	l.taste(key.NameRightArrow, 0) // JPEG → PNG mit Palette
	l.taste(key.NameRightArrow, 0) // → GIF
	if w.v.format != webGIF || w.v.farben != 256 {
		t.Fatalf("Format %v, Farben %d", w.v.format, w.v.farben)
	}
	l.taste(key.NameTab, 0) // Wert
	l.taste(key.NameHome, 0)
	if w.v.farben != 2 {
		t.Fatalf("Pos1: %d Farben", w.v.farben)
	}
	warteWeb(t, l)
	if p, ok := w.letztes.bild.(*image.Paletted); !ok || len(p.Palette) > 4 {
		t.Errorf("GIF mit 2 Farben: %T", w.letztes.bild)
	}
	l.taste(key.NameReturn, 0)
	warteWebLang(t, l, "Dialog", func() bool { return len(anfragen) > 0 })
	if len(anfragen) != 1 || anfragen[0].Aktuell != int(export.GIF) || !strings.HasSuffix(anfragen[0].Dateiname, ".gif") {
		t.Fatalf("Dialog %+v", anfragen)
	}
	if w.offen || w.vorlage != nil || w.letztes != nil {
		t.Error("Tafel nicht geschlossen oder Bilder nicht freigegeben")
	}
	l.setle()
	// Gemerkt im Fenster, die Exporttafel bleibt bei ihrer Wahl.
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	if w.v.format != webGIF || w.v.farben != 2 || l.e.ex.gesetzt {
		t.Errorf("gemerkt %+v, Exporttafel gesetzt %v", w.v, l.e.ex.gesetzt)
	}
	l.taste(key.NameEscape, 0)
	if w.offen || len(anfragen) != 1 {
		t.Error("Esc lässt die Tafel offen oder öffnet einen Dialog")
	}
}

// Das Exportieren schreibt die Wahl der Tafel: Optionen aus exportVorgabe (PNG mit Palette: PNG mit Palette).
func TestWebVorgabeOptionen(t *testing.T) {
	v := webVorgabe{format: webPNG8, qualitaet: 50, farben: 16, dithering: true}
	ev := v.exportVorgabe()
	o := (&exportAuftrag{v: ev}).optionen(export.PNG, false)
	if ev.format != export.PNG || o.PNGPalette == nil || o.PNGPalette.Farben != 16 || !o.PNGPalette.Dithering || o.Qualitaet != 0 {
		t.Errorf("PNG mit Palette: %+v, %+v", ev, o)
	}
	v.format = webJPEG
	o = (&exportAuftrag{v: v.exportVorgabe()}).optionen(export.JPG, false)
	if o.Qualitaet != 50 || o.PNGPalette != nil {
		t.Errorf("JPEG: %+v", o)
	}
	v.format = webGIF
	o = (&exportAuftrag{v: v.exportVorgabe()}).optionen(export.GIF, false)
	if o.GIF.Farben != 16 || !o.GIF.Dithering {
		t.Errorf("GIF: %+v", o)
	}
	if lo, hi := (webVorgabe{format: webGIF}).bereich(); lo != 2 || hi != 256 {
		t.Errorf("Bereich GIF %d–%d", lo, hi)
	}
	if got := (webVorgabe{format: webJPEG}).mitWert(500).qualitaet; got != 100 {
		t.Errorf("Qualität begrenzt: %d", got)
	}
}

// ADR-0069 Punkt 3: beide Hälften denselben Ausschnitt; die Mitte bleibt im Bild, ein kleines Bild steht mittig,
// Strg+Rad hält den Punkt unter dem Zeiger.
func TestWebAnsicht(t *testing.T) {
	halb, bild := image.Pt(200, 100), image.Pt(1000, 500)
	a := webAnsicht{zoom: 1, mitte: f32.Pt(0, 0)}
	q, z := a.ausschnitt(halb, bild)
	if q != image.Rect(0, 0, 200, 100) || z != image.Rect(0, 0, 200, 100) {
		t.Errorf("oben links: Quelle %v, Ziel %v", q, z)
	}
	a.mitte = f32.Pt(5000, 5000)
	if q, _ = a.ausschnitt(halb, bild); q != image.Rect(800, 400, 1000, 500) {
		t.Errorf("unten rechts: %v", q)
	}
	klein := image.Pt(50, 40)
	q, z = webAnsicht{zoom: 2, mitte: f32.Pt(0, 0)}.ausschnitt(halb, klein)
	if q != image.Rect(0, 10, 50, 40) && q.Dx() != 50 {
		t.Errorf("klein Quelle %v", q)
	}
	if z.Min.X != 50 || z.Dx() != 100 {
		t.Errorf("kleines Bild nicht mittig: %v", z)
	}
	var w webTafel
	w.ans = webAnsicht{zoom: 1, mitte: f32.Pt(500, 250)}
	p := f32.Pt(150, 30)
	vor := w.ans.wirksameMitte(halb, bild).Add(f32.Pt((p.X-100)/1, (p.Y-50)/1))
	w.zoomZu(2, p, halb, bild)
	m := w.ans.wirksameMitte(halb, bild)
	nach := m.Add(f32.Pt((p.X-100)/2, (p.Y-50)/2))
	if d := vor.Sub(nach); d.X*d.X+d.Y*d.Y > 0.01 || w.ans.zoom != 2 {
		t.Errorf("Punkt unter dem Zeiger wandert: %v → %v, Zoom %v", vor, nach, w.ans.zoom)
	}
	w.ans.einpassen = true
	if z := w.ans.zoomFuer(halb, bild); z != 0.2 {
		t.Errorf("Einpassen %v", z)
	}
	w.zoomStufe(1, halb, bild) // 20 % → 25 %
	if w.ans.einpassen || w.ans.zoom != 0.25 {
		t.Errorf("Stufe nach Einpassen: %v %v", w.ans.einpassen, w.ans.zoom)
	}
	w.zoomStufe(-1, halb, bild)
	if w.ans.zoom != 0.25 {
		t.Errorf("unter der kleinsten Stufe: %v", w.ans.zoom)
	}
	w.tippe("1", halb, bild)
	if w.ans.zoom != 1 {
		t.Errorf("Taste 1: %v", w.ans.zoom)
	}
	// Ausschnitt unter 100 %: verkleinert auf die Zielgröße, ab 100 % in Bildpixeln.
	b := webTestbild(1000, 500)
	if g := ausschnittBild(b, image.Rect(0, 0, 1000, 500), image.Pt(200, 100)).Bounds().Size(); g != image.Pt(200, 100) {
		t.Errorf("verkleinert %v", g)
	}
	if g := ausschnittBild(b, image.Rect(10, 10, 60, 30), image.Pt(200, 80)).Bounds().Size(); g != image.Pt(50, 20) {
		t.Errorf("Bildpixel %v", g)
	}
}

// ADR-0069 Punkt 5: Während ein Kodieren läuft, startet kein zweites; danach genau eins mit der jüngsten Wahl, und
// bis dahin bleibt das letzte Ergebnis stehen.
func TestWebKodierenGedrosselt(t *testing.T) {
	l := neuerWebLauf(t, image.Pt(1200, 800), 80, 60)
	frei := make(chan struct{})
	var laeufe, zugleich, hoechst atomic.Int32
	alt := webKodierer
	webKodierer = func(gen int, d *document.Dokument, b image.Image, v webVorgabe, og bool) webKodiert {
		laeufe.Add(1)
		n := zugleich.Add(1)
		for {
			h := hoechst.Load()
			if n <= h || hoechst.CompareAndSwap(h, n) {
				break
			}
		}
		select {
		case <-frei:
		case <-time.After(10 * time.Second):
		}
		zugleich.Add(-1)
		return webKodiert{gen: gen, bytes: v.qualitaet, bild: b}
	}
	t.Cleanup(func() { webKodierer = alt })
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	w := &l.e.web
	warteWebLang(t, l, "Rendern", func() bool { return w.vorlage != nil && w.laeuft })
	w.fokusAuf(wzWert)
	for range 5 {
		l.taste(key.NameDownArrow, 0)
	}
	if laeufe.Load() != 1 || w.letztes != nil {
		t.Fatalf("während des ersten Laufs: %d Läufe, letztes %+v", laeufe.Load(), w.letztes)
	}
	frei <- struct{}{} // erstes endet (alte Wahl), zweites startet mit der jüngsten
	warteWebLang(t, l, "zweiter Lauf", func() bool { return laeufe.Load() == 2 })
	if w.letztes == nil || w.letztes.bytes != 90 || !w.veraltet() {
		t.Errorf("altes Ergebnis steht nicht: %+v", w.letztes)
	}
	frei <- struct{}{}
	warteWebLang(t, l, "jüngste Wahl", func() bool { return !w.veraltet() })
	if w.letztes.bytes != 85 || laeufe.Load() != 2 || hoechst.Load() != 1 {
		t.Errorf("Ergebnis %d, Läufe %d, zugleich %d", w.letztes.bytes, laeufe.Load(), hoechst.Load())
	}
	l.taste(key.NameEscape, 0)
}

// ADR-0069 Punkte 1 und 3: Ziehen in einer Hälfte verschiebt die gemeinsame Ansicht; der Regler setzt den Wert; hinter
// der Tafel kein Wechsel der Aufnahme.
func TestWebZiehenUndRegler(t *testing.T) {
	l := neuerWebLauf(t, image.Pt(1200, 800), 900, 700)
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	w := &l.e.web
	warteWebLang(t, l, "Rendern", func() bool { return w.vorlage != nil })
	l.setle()
	if w.halb[0].r.Empty() || w.halb[1].r.Empty() || w.halb[0].r.Size() != w.halb[1].r.Size() ||
		w.halb[0].r.Min.Y != w.halb[1].r.Min.Y {
		t.Fatalf("Hälften %v %v", w.halb[0].r, w.halb[1].r)
	}
	halb, bild := l.e.webMasse()
	vor := w.ans.wirksameMitte(halb, bild)
	a := w.halb[1].r.Min.Add(w.halb[1].r.Size().Div(2))
	b := a.Add(image.Pt(-100, -50))
	l.maus(pointer.Move, a, 0)
	l.setle()
	l.maus(pointer.Press, a, pointer.ButtonPrimary)
	l.setle()
	l.maus(pointer.Move, b, pointer.ButtonPrimary)
	l.setle()
	l.maus(pointer.Release, b, 0)
	l.setle()
	if nach := w.ans.wirksameMitte(halb, bild); nach.Sub(vor) != f32.Pt(100, 50) {
		t.Errorf("Ziehen um (−100, −50): Mitte %v → %v", vor, nach)
	}
	r := w.regler
	if r.Empty() {
		t.Fatal("kein Regler")
	}
	p := image.Pt(r.Max.X-1, r.Min.Y+r.Dy()/2)
	l.maus(pointer.Move, p, 0)
	l.setle()
	l.maus(pointer.Press, p, pointer.ButtonPrimary)
	l.setle()
	l.maus(pointer.Release, p, 0)
	l.setle()
	if w.v.qualitaet < 99 || w.ziel != wzWert {
		t.Errorf("Regler rechts: Qualität %d, Ziel %d", w.v.qualitaet, w.ziel)
	}
	if l.e.wechselAnfrage("/irgendwo/aufnahme.png") {
		t.Error("Wechsel hinter der Web-Tafel")
	}
	l.taste(key.NameEscape, 0)
}

// Schmales Fenster: die Hälften stehen übereinander und bleiben in der Tafel (ADR-0069 Punkt 2).
func TestWebTafelSchmal(t *testing.T) {
	l := neuerWebLauf(t, image.Pt(480, 420), 40, 30)
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	w := &l.e.web
	warteWebLang(t, l, "Rendern", func() bool { return w.vorlage != nil })
	l.setle()
	h0, h1 := w.halb[0].r, w.halb[1].r
	if h0.Empty() || h1.Empty() || h1.Min.Y <= h0.Max.Y-1 || !h0.In(w.tafelR) || !h1.In(w.tafelR) {
		t.Errorf("Hälften %v %v in %v", h0, h1, w.tafelR)
	}
	for z, r := range w.rahmen {
		if !r.Empty() && !r.In(w.tafelR) {
			t.Errorf("Ziel %d %v außerhalb der Tafel %v", z, r, w.tafelR)
		}
	}
	if w.regler.Empty() || !w.regler.In(w.tafelR) {
		t.Errorf("Regler %v", w.regler)
	}
	w.v.format = webGIF
	l.setle()
	if r := w.rahmen[wzDither]; r.Empty() || !r.In(w.tafelR) || r.Overlaps(w.rahmen[wzFormat]) || r.Overlaps(w.regler) {
		t.Errorf("Dithering schmal: %v, Format %v, Regler %v", r, w.rahmen[wzFormat], w.regler)
	}
	l.taste(key.NameEscape, 0)
}

// Anteil am Original.
func TestWebAnteilText(t *testing.T) {
	for _, f := range []struct {
		n, von int
		soll   string
	}{{50, 100, "50 %"}, {1, 1000, "0.1 %"}, {150, 100, "150 %"}, {1, 0, ""}} {
		if got := anteilText(f.n, f.von); got != f.soll {
			t.Errorf("%d/%d: %q, Soll %q", f.n, f.von, got, f.soll)
		}
	}
}

// Bild der Tafel ohne Fenster (Sichtprobe mit SCHNAPP_BILD_ORDNER): breit nebeneinander, schmal übereinander; GIF mit
// 8 Farben rechts, eingepasst.
func TestWebTafelGezeichnet(t *testing.T) {
	for _, f := range []struct {
		name    string
		fenster image.Point
	}{{"web-breit.png", image.Pt(1200, 800)}, {"web-schmal.png", image.Pt(520, 640)}} {
		l := neuerWebLauf(t, f.fenster, 600, 400)
		l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
		w := &l.e.web
		w.v = webVorgabe{format: webGIF, qualitaet: 90, farben: 8, dithering: true}
		w.wText = "8"
		w.geaendert()
		warteWeb(t, l)
		bild := headlessBild(t, l.fenst, func(gtx layout.Context) { l.e.frame(gtx) })
		if o := os.Getenv("SCHNAPP_BILD_ORDNER"); o != "" {
			d, err := os.Create(filepath.Join(o, f.name))
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(d, bild); err != nil {
				t.Fatal(err)
			}
			d.Close()
		}
		l.taste(key.NameEscape, 0)
	}
}

// ADR-0069 Punkt 1: Hinter der offenen Web-Tafel kein Wechsel und kein Abholen des Einfügens; kommt doch ein Wechsel
// durch (uebernimm), schließt er die Tafel und gibt ihre Bilder frei.
func TestWebTafelSperren(t *testing.T) {
	l := neuerLeistenLauf(t, image.Pt(1200, 800), 3)
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	w := &l.e.web
	warteWebLang(t, l.menueLauf, "Rendern", func() bool { return w.vorlage != nil })
	if !w.offen || l.e.wechselAnfrage(l.pfade[0]) {
		t.Fatalf("Wechsel bei offener Web-Tafel angenommen (offen %v)", w.offen)
	}
	antwort := make(chan einfuegeErgebnis, 1)
	antwort <- einfuegeErgebnis{}
	l.e.einf.laeuft, l.e.einf.antwort = true, antwort
	l.e.einfuegenAbholen()
	if len(antwort) != 1 || !l.e.einf.laeuft {
		t.Error("Einfügen hinter der Web-Tafel abgeholt")
	}
	l.e.einf.laeuft, l.e.einf.antwort = false, nil
	w.offen = false // Sperre aus, Zustand bleibt: uebernimm muss ihn abräumen
	if !l.e.wechselAnfrage(l.pfade[0]) {
		t.Fatal("Wechsel ohne Tafel nicht möglich")
	}
	l.ruhig()
	if w.d != nil || w.vorlage != nil || w.offen {
		t.Error("Wechsel lässt den Abzug der Web-Tafel liegen")
	}
}

// Ein Ergebnis aus einer früheren Öffnung (die Tafel wurde während des Kodierens geschlossen) zeigt die neue nicht.
func TestWebAltesErgebnisVerworfen(t *testing.T) {
	l := neuerWebLauf(t, image.Pt(1200, 800), 80, 60)
	frei := make(chan struct{}, 2)
	var laeufe atomic.Int32
	alt := webKodierer
	webKodierer = func(gen int, d *document.Dokument, b image.Image, v webVorgabe, og bool) webKodiert {
		laeufe.Add(1)
		select {
		case <-frei:
		case <-time.After(10 * time.Second):
		}
		return webKodiert{gen: gen, bytes: 1, bild: b}
	}
	t.Cleanup(func() { webKodierer = alt })
	w := &l.e.web
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	warteWebLang(t, l, "erster Lauf", func() bool { return w.laeuft })
	l.taste(key.NameEscape, 0)
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	warteWebLang(t, l, "Rendern", func() bool { return w.vorlage != nil })
	frei <- struct{}{} // der alte Lauf endet
	warteWebLang(t, l, "zweiter Lauf", func() bool { return laeufe.Load() == 2 })
	if w.letztes != nil {
		t.Errorf("Ergebnis der früheren Öffnung gezeigt: %+v", w.letztes)
	}
	frei <- struct{}{}
	warteWebLang(t, l, "eigenes Ergebnis", func() bool { return w.letztes != nil })
	l.taste(key.NameEscape, 0)
}

// ADR-0068 Nachtrag 1 Punkt 3: In der Web-Tafel „WebP“ mit Regler und „WebP lossless“ ohne; rechts das wieder
// gelesene WebP in voller Auflösung.
func TestWebTafelWebP(t *testing.T) {
	l := neuerWebLauf(t, image.Pt(1200, 800), 120, 80)
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	w := &l.e.web
	warteWeb(t, l)
	w.fokusAuf(wzFormat)
	for i := 0; w.v.format != webWebP && i < int(webFormatAnzahl); i++ {
		l.taste(key.NameRightArrow, 0)
	}
	if w.v.format != webWebP || w.v.wert() != webpStandard || w.rahmen[wzDither] != (image.Rectangle{}) {
		t.Fatalf("WebP: Format %v, Wert %d, Dithering %v", w.v.format, w.v.wert(), w.rahmen[wzDither])
	}
	warteWeb(t, l)
	if w.letztes.err != nil || w.letztes.bild.Bounds().Size() != image.Pt(120, 80) || w.regler.Empty() {
		t.Fatalf("WebP-Ergebnis %+v, Regler %v", w.letztes, w.regler)
	}
	q80 := w.letztes.bytes
	w.fokusAuf(wzWert)
	l.tippe("5")
	warteWeb(t, l)
	if w.v.webp != 5 || w.letztes.bytes >= q80 {
		t.Errorf("Qualität 5: %d, Größe %d gegen %d", w.v.webp, w.letztes.bytes, q80)
	}
	if ev := w.v.exportVorgabe(); ev.format != export.WEBP || ev.webp != 5 {
		t.Errorf("Vorgabe %+v", ev)
	}
	w.fokusAuf(wzFormat)
	l.taste(key.NameRightArrow, 0) // → WebP verlustfrei
	warteWeb(t, l)
	if w.v.format != webWebPLos || !w.regler.Empty() || slices.Contains(w.ziele(), wzWert) {
		t.Fatalf("verlustfrei: Format %v, Regler %v, Ziele %v", w.v.format, w.regler, w.ziele())
	}
	if ev := w.v.exportVorgabe(); ev.webp != 0 {
		t.Errorf("verlustfrei mit Qualität %d", ev.webp)
	}
	l.taste(key.NameEscape, 0)
}

// warteWebLang wartet höchstens 60 s: Rendern und Kodieren laufen unter -race im CI-Runner um ein Vielfaches langsamer
// als lokal (die 10 s von warteBis reichten dort nicht sicher, CI zu d7f16c55).
func warteWebLang(t *testing.T, l *menueLauf, was string, fertig func() bool) {
	t.Helper()
	ende := time.Now().Add(60 * time.Second)
	for !fertig() && time.Now().Before(ende) {
		l.bild()
		time.Sleep(time.Millisecond)
	}
	if !fertig() {
		t.Fatal(was + " endet nicht")
	}
}
