// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/color"
	"strconv"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/export"
)

// Rollen der Exporttafel (ADR-0067 Nachtrag 2, F-1543): In niedrigen Fenstern rollt der Inhalt zwischen Kopf und Fuß,
// jedes Bedienelement bleibt erreichbar.

// vieleFarben hält viele Farben fest, damit die Farbfelder mehrere Reihen füllen.
func vieleFarben(l *menueLauf) {
	for i := range 90 {
		l.e.ex.halteFarbe(color.NRGBA{R: uint8(i * 2), G: uint8(255 - i*2), B: uint8(i * 3 % 256), A: 255})
	}
	l.setle()
}

// exportSicht ist der sichtbare Inhalt der Tafel in Fensterpixeln (zwischen Kopf und Fuß; Maßstab 1).
func exportSicht(l *menueLauf) image.Rectangle {
	r := l.e.ex.tafelR
	r.Min.Y += tafelKopfDp
	r.Max.Y -= tafelFussDp
	return r
}

func TestExporttafelRolltBeiGIFInNiedrigemFenster(t *testing.T) {
	for _, h := range []int{420, 300, 240} {
		t.Run(strconv.Itoa(h), func(t *testing.T) { exporttafelGIFRollt(t, h) })
	}
}

func exporttafelGIFRollt(t *testing.T, hoehe int) {
	l := gifTafelIn(t, image.Pt(700, hoehe))
	ex := &l.e.ex
	vieleFarben(l)
	warteGIF(t, l)
	sicht := exportSicht(l)
	if ex.tafelR.Dy() > hoehe {
		t.Fatalf("Tafel %v höher als das Fenster", ex.tafelR)
	}
	if ex.roll.rollMax <= 0 {
		t.Fatalf("Inhalt rollt nicht, obwohl er nicht passt (rollMax %d)", ex.roll.rollMax)
	}
	if len(ex.felderR) < 30 {
		t.Fatalf("zu wenige Farbfelder: %d", len(ex.felderR))
	}
	// Jedes Farbfeld wird per Tastatur erreicht und liegt danach im sichtbaren Inhalt.
	ex.fokusAuf(ezPalette)
	for i := range ex.felderR {
		ex.feldFokus = i
		l.setle()
		if !ex.felderR[i].In(sicht) {
			t.Fatalf("Farbfeld %d (%v) nach dem Rollen außerhalb des Inhalts %v (rollen %d)", i, ex.felderR[i], sicht, ex.roll.rollen)
		}
	}
	// Ganz unten gerollt, holt der Fokus auf ein Wahlfeld oben es zurück ins Bild.
	ex.roll.rollen = ex.roll.rollMax
	l.setle()
	if ex.rahmen[ezFarben].In(sicht) && hoehe < 400 {
		t.Fatalf("Farbenfeld %v bleibt trotz Rollen im Bild (rollMax %d, Sicht %v)", ex.rahmen[ezFarben], ex.roll.rollMax, sicht)
	}
	ex.fokusAuf(ezFarben)
	l.setle()
	if !ex.rahmen[ezFarben].In(sicht) || (hoehe < 400 && ex.roll.rollen >= ex.roll.rollMax) {
		t.Errorf("Fokus auf Farben rollte nicht ins Bild: %v, Versatz %d", ex.rahmen[ezFarben], ex.roll.rollen)
	}
	// Die Knöpfe im Fuß stehen fest.
	if !ex.rahmen[ezExportieren].In(ex.tafelR) || ex.rahmen[ezExportieren].Min.Y < sicht.Max.Y {
		t.Errorf("Export-Knopf %v nicht im Fuß", ex.rahmen[ezExportieren])
	}
}

func TestExporttafelRolltBeiPNGMitPalette(t *testing.T) {
	l := gifTafelIn(t, image.Pt(700, 420))
	ex := &l.e.ex
	ex.fokusAuf(ezFormat)
	for i := 0; ex.v.format != export.PNG && i < len(export.Formate); i++ {
		l.taste(key.NameRightArrow, 0) // GIF → WebP → PNG
	}
	if ex.v.format != export.PNG {
		t.Fatalf("Format %v", ex.v.format)
	}
	ex.pngPalette(true)
	vieleFarben(l)
	warteGIF(t, l)
	if ex.roll.rollMax <= 0 || !ex.mitPalette() {
		t.Fatalf("PNG mit Palette rollt nicht: rollMax %d", ex.roll.rollMax)
	}
	sicht := exportSicht(l)
	ex.fokusAuf(ezPalette)
	ex.feldFokus = len(ex.felderR) - 1
	l.setle()
	if r := ex.felderR[len(ex.felderR)-1]; !r.In(sicht) {
		t.Errorf("letztes Farbfeld %v außerhalb %v", r, sicht)
	}
	// Auch das Wahlfeld Dithering ist beim Zurückspringen wieder im Bild.
	ex.fokusAuf(ezDither)
	l.setle()
	if r := ex.rahmen[ezDither]; !r.In(sicht) {
		t.Errorf("Dithering %v außerhalb %v", r, sicht)
	}
}

func TestExporttafelMausradRollt(t *testing.T) {
	l := gifTafelIn(t, image.Pt(700, 420))
	ex := &l.e.ex
	vieleFarben(l)
	warteGIF(t, l)
	if ex.roll.rollMax <= 0 {
		t.Fatal("passt ohne Rollen")
	}
	p := exportSicht(l).Min.Add(image.Pt(60, 60))
	l.r.Queue(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(float32(p.X), float32(p.Y)),
		Scroll: f32.Pt(0, 80)})
	l.setle()
	if ex.roll.rollen <= 0 {
		t.Fatalf("Mausrad rollte nicht: %d", ex.roll.rollen)
	}
	vor := ex.roll.rollen
	l.taste(key.NamePageUp, 0)
	if ex.roll.rollen >= vor {
		t.Errorf("Bild auf rollte nicht zurück: %d → %d", vor, ex.roll.rollen)
	}
	for range 6 {
		l.taste(key.NamePageDown, 0)
	}
	if ex.roll.rollen != ex.roll.rollMax {
		t.Errorf("Bild ab erreicht das Ende nicht: %d von %d", ex.roll.rollen, ex.roll.rollMax)
	}
}

// Ein Klick auf ein ins Bild gerolltes Farbfeld trifft genau dieses Feld.
func TestExporttafelKlickAufGerolltesFarbfeld(t *testing.T) {
	l := gifTafelIn(t, image.Pt(700, 420))
	ex := &l.e.ex
	vieleFarben(l)
	warteGIF(t, l)
	ex.roll.rollen = ex.roll.rollMax
	l.setle()
	sicht := exportSicht(l)
	n := len(ex.felderR) - 1
	r := ex.felderR[n]
	if !r.In(sicht) {
		t.Fatalf("letztes Feld %v nicht im Bild %v", r, sicht)
	}
	vorher := ex.gifFelder()[n].zustand
	l.klick(mittenPunkt(r))
	if ex.feldFokus != n || ex.gifFelder()[n].zustand == vorher {
		t.Errorf("Klick traf Feld %d (Zustand %v → %v)", ex.feldFokus, vorher, ex.gifFelder()[n].zustand)
	}
}

// Ein hohes Fenster rollt nicht.
// Die Höhe, nach der die Tafel bemessen wird, ist die Höhe, die das Zeichnen braucht (keine Pauschale, F-1543).
func TestExporttafelHoeheGemessenWieGezeichnet(t *testing.T) {
	for _, b := range []int{400, 700, 1200} { // 400: der Regler steht unter dem Wertfeld (ADR-0025 Nachtrag 8)
		l := gifTafelIn(t, image.Pt(b, 900))
		vieleFarben(l)
		warteGIF(t, l)
		ex := &l.e.ex
		W := ex.tafelR.Dx()
		_, rx, _, _ := vorschauSpalten(l.gtx(), W, dtSeiteDp)
		if g, m := ex.rechtsGez, l.e.exportRechtsHoehe(l.gtx(), W, rx); g != m || g <= 0 {
			t.Errorf("%d breit: gezeichnet %d, gemessen %d", b, g, m)
		}
	}
}

func TestExporttafelRolltNichtImHohenFenster(t *testing.T) {
	for _, b := range []int{700, 1200} {
		l := gifTafelIn(t, image.Pt(b, 900))
		vieleFarben(l)
		warteGIF(t, l)
		if l.e.ex.roll.rollMax > 0 {
			t.Errorf("rollt im 900 dp hohen Fenster (%d breit): %d", b, l.e.ex.roll.rollMax)
		}
	}
}
