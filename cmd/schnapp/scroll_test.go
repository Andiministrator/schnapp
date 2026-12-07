// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/capture"
	sichtbar "github.com/Andiministrator/schnapp/internal/countdown"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/library"
	"github.com/Andiministrator/schnapp/internal/portal"
	"github.com/Andiministrator/schnapp/internal/scroll"
	"github.com/Andiministrator/schnapp/internal/selection"
	"github.com/Andiministrator/schnapp/internal/stitch"
	"github.com/Andiministrator/schnapp/internal/ui"
)

// Monitor 120×100, Bereich darin 20..100 × 10..90 (80×80); die Seite unter dem Bereich ist 400 Zeilen lang und wird
// je Raste um 16 Zeilen gerollt.
const (
	sMonB, sMonH = 120, 100
	sSeite       = 400
)

// sProRasteTest: Zeilen je Raste.
var sProRasteTest = 16

var sBereich = image.Rect(20, 10, 100, 90)

type scrollWelt struct {
	off        int
	seite      *image.NRGBA
	optionen   []capture.Optionen
	bewegt     [][2]float64
	rasten     []int
	zu         bool
	plakette   []sichtbar.Ziel
	hoehen     []int
	plaketteZu bool
	ueberlappt bool
	verborgen  int
	zuSehen    bool // nur bei ueberlappt gepflegt
	imBild     int  // Aufnahmen, während eine überlappende Plakette zu sehen war
}

func neueScrollWelt() *scrollWelt {
	s := image.NewNRGBA(image.Rect(0, 0, sBereich.Dx(), sSeite))
	for y := 0; y < sSeite; y++ {
		for x := 0; x < sBereich.Dx(); x++ {
			s.SetNRGBA(x, y, color.NRGBA{uint8(y*7 + x), uint8(y >> 8), uint8(y), 255})
		}
	}
	return &scrollWelt{seite: s}
}

// monitor: grauer Monitor, im Bereich der sichtbare Ausschnitt der Seite.
func (w *scrollWelt) monitor() *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, sMonB, sMonH))
	for i := range m.Pix {
		m.Pix[i] = 90
	}
	for y := 0; y < sBereich.Dy(); y++ {
		copy(m.Pix[(sBereich.Min.Y+y)*m.Stride+sBereich.Min.X*4:], w.seite.Pix[(w.off+y)*w.seite.Stride:(w.off+y+1)*w.seite.Stride])
	}
	return m
}

func (w *scrollWelt) Bildschirm(_ context.Context, name string, opt capture.Optionen) (*capture.Bild, error) {
	w.optionen = append(w.optionen, opt)
	if w.ueberlappt && w.zuSehen {
		w.imBild++
	}
	return &capture.Bild{Pixel: w.monitor(), Skala: 2, Bildschirm: name}, nil
}
func (w *scrollWelt) AktiverBildschirm(context.Context, capture.Optionen) (*capture.Bild, error) {
	return nil, errors.New("nicht gebraucht")
}
func (w *scrollWelt) Alle(context.Context, capture.Optionen) (*capture.Bild, error) {
	return nil, errors.New("nicht gebraucht")
}
func (w *scrollWelt) Fenster(context.Context, capture.Optionen) (*capture.Bild, error) {
	return nil, errors.New("nicht gebraucht")
}
func (w *scrollWelt) Close() error { return nil }

func (w *scrollWelt) Rolle(_ context.Context, stufen int) error {
	w.rasten = append(w.rasten, stufen)
	w.off = min(w.off+stufen*sProRasteTest, w.seite.Rect.Dy()-sBereich.Dy())
	return nil
}
func (w *scrollWelt) Bewege(_ context.Context, dx, dy float64) error {
	w.bewegt = append(w.bewegt, [2]float64{dx, dy})
	return nil
}
func (w *scrollWelt) Schliesse() { w.zu = true }

// plaketteAttrappe ist die Plakette der Welt (eigener Typ: Close gibt es schon für die Quelle).
type plaketteAttrappe struct{ w *scrollWelt }

func (p plaketteAttrappe) Hoehe(px int)     { p.w.hoehen = append(p.w.hoehen, px) }
func (p plaketteAttrappe) Beendet() bool    { return false }
func (p plaketteAttrappe) Close()           { p.w.plaketteZu = true }
func (p plaketteAttrappe) Ueberlappt() bool { return p.w.ueberlappt }
func (p plaketteAttrappe) Verbirg()         { p.w.verborgen++; p.w.zuSehen = false }
func (p plaketteAttrappe) Zeig()            { p.w.zuSehen = true }

type scrollLauf struct {
	w        *scrollWelt
	an       anschluesse
	erg      ui.OverlayErgebnis
	abgelegt []*document.Dokument
	klaenge  int
	rollErr  error
}

func neuerScrollLauf(t *testing.T) *scrollLauf {
	t.Helper()
	alt, altRuhe := scrollTakt, beruhigen
	t.Cleanup(func() { scrollTakt, beruhigen = alt, altRuhe })
	scrollTakt = func() scroll.Takt {
		tk := scroll.Voreinstellung(stitch.Grenzen{Hoehe: document.MaxSeite, Pixel: document.MaxPixel})
		tk.Abstand = time.Millisecond
		tk.Hoechstens = 50 * time.Millisecond
		return tk
	}
	beruhigen = 0
	l := &scrollLauf{w: neueScrollWelt()}
	// Aufgezogen von oben links nach unten rechts: Der Zeiger steht an der letzten Zeile/Spalte des Bereichs.
	l.erg = ui.OverlayErgebnis{Monitor: 0, Bereich: sBereich, Zeiger: image.Pt(99, 89), ZeigerBekannt: true}
	l.an = anschluesse{
		quelle:   func() (capture.Quelle, error) { return l.w, nil },
		monitore: func() ([]ui.Monitor, error) { return []ui.Monitor{{Name: "S", Breite: sMonB, Hoehe: sMonH}}, nil },
		overlay: func(_ []ui.MonitorBild, m selection.Modus, beiErgebnis func(ui.OverlayErgebnis)) (ui.OverlayErgebnis, error) {
			if m != selection.ModusScroll {
				t.Errorf("Overlay-Modus %v", m)
			}
			if beiErgebnis != nil {
				beiErgebnis(l.erg)
			}
			return l.erg, nil
		},
		ablegen: func(d *document.Dokument) (string, library.Stand, error) {
			l.abgelegt = append(l.abgelegt, d)
			return "/ablage/2026-12/lang.png", library.Stand{}, nil
		},
		letzterPfad: t.TempDir() + "/last-area.json",
		klang:       func(io.Writer) { l.klaenge++ },
		rollen: func(context.Context, io.Writer) (scrollRoller, error) {
			if l.rollErr != nil {
				return nil, l.rollErr
			}
			return l.w, nil
		},
		plakette: func(z sichtbar.Ziel) (scrollAnzeige, error) {
			l.w.plakette = append(l.w.plakette, z)
			return plaketteAttrappe{l.w}, nil
		},
	}
	return l
}

func (l *scrollLauf) fuehre() (int, string, string) {
	var aus, fehler bytes.Buffer
	code := l.an.Ausfuehren(Auftrag{Modus: ModusScroll, Klang: true}, &aus, &fehler)
	return code, aus.String(), fehler.String()
}

// Ganzer Lauf: Zeiger in die Mitte (logische Pixel), Plakette über dem Bereich, Aufnahmen ohne Mauszeiger, die ganze
// Seite im Dokument, ein Auslöseton am Ende, Sitzung und Plakette zu.
func TestScrollAufnahme(t *testing.T) {
	i18n.Setze(nil)
	l := neuerScrollLauf(t)
	code, aus, fehler := l.fuehre()
	if code != exitOK || aus != "/ablage/2026-12/lang.png\n" {
		t.Fatalf("Code %d, aus %q, fehler %q", code, aus, fehler)
	}
	if len(l.abgelegt) != 1 {
		t.Fatalf("%d Dokumente", len(l.abgelegt))
	}
	o := l.abgelegt[0].Original()
	if o.Bounds() != image.Rect(0, 0, sBereich.Dx(), sSeite) {
		t.Fatalf("Ergebnis %v, erwartet die ganze Seite %d×%d", o.Bounds(), sBereich.Dx(), sSeite)
	}
	for y := 0; y < sSeite; y++ {
		if !bytes.Equal(o.Pix[y*o.Stride:y*o.Stride+sBereich.Dx()*4], l.w.seite.Pix[y*l.w.seite.Stride:(y+1)*l.w.seite.Stride]) {
			t.Fatalf("Zeile %d weicht von der Seite ab", y)
		}
	}
	// Mitte (60, 50) minus Zeiger (99, 89), bei Skala 2 in logischen Pixeln.
	if len(l.w.bewegt) != 1 || l.w.bewegt[0] != [2]float64{-19.5, -19.5} {
		t.Errorf("Zeigerbewegung %v", l.w.bewegt)
	}
	if len(l.w.plakette) != 1 || l.w.plakette[0] != (sichtbar.Ziel{Monitor: "S", Bereich: sBereich}) || !l.w.plaketteZu {
		t.Errorf("Plakette %v, zu %v", l.w.plakette, l.w.plaketteZu)
	}
	for i, o := range l.w.optionen[1:] { // die erste Aufnahme ist die des Overlays
		if o.Mauszeiger {
			t.Errorf("Aufnahme %d mit Mauszeiger", i+1)
		}
	}
	if l.klaenge != 1 || !l.w.zu {
		t.Errorf("%d Auslösetöne, Sitzung zu %v", l.klaenge, l.w.zu)
	}
	if last := l.w.hoehen[len(l.w.hoehen)-1]; last != sSeite {
		t.Errorf("Plakette zeigte zuletzt %d", last)
	}
}

// Freigabe verweigert: nichts abgelegt, Exit 3; ohne Portal: Exit 1 mit Hinweis.
func TestScrollOhneFreigabe(t *testing.T) {
	i18n.Setze(nil)
	for _, f := range []struct {
		err  error
		code int
		text string
	}{
		{portal.ErrAbgebrochen, exitAbgebrochen, "not allowed"},
		{portal.ErrKeinPortal, exitFehler, "desktop portal"},
		{portal.ErrZuVielFreigabe, exitFehler, "more than pointer"},
	} {
		l := neuerScrollLauf(t)
		l.rollErr = f.err
		code, _, fehler := l.fuehre()
		if code != f.code || !strings.Contains(fehler, f.text) || len(l.abgelegt) != 0 || l.klaenge != 0 {
			t.Errorf("%v: Code %d, fehler %q, %d abgelegt, %d Töne", f.err, code, fehler, len(l.abgelegt), l.klaenge)
		}
	}
}

// Ohne Plakette (kein layer-shell) läuft die Aufnahme trotzdem bis zum Seitenende.
func TestScrollOhnePlakette(t *testing.T) {
	i18n.Setze(nil)
	l := neuerScrollLauf(t)
	l.an.plakette = func(sichtbar.Ziel) (scrollAnzeige, error) { return nil, errors.New("kein layer-shell") }
	if code, _, fehler := l.fuehre(); code != exitOK || len(l.abgelegt) != 1 ||
		l.abgelegt[0].Original().Bounds().Dy() != sSeite {
		t.Fatalf("Code %d, fehler %q", code, fehler)
	}
}

// Zu weit gerollt (eine Raste größer als der Bereich): Hinweis, das erste Bild wird abgelegt.
func TestScrollKeineUeberlappung(t *testing.T) {
	i18n.Setze(nil)
	l := neuerScrollLauf(t)
	l.w.seite = image.NewNRGBA(image.Rect(0, 0, sBereich.Dx(), 4000))
	for y := 0; y < 4000; y++ {
		for x := 0; x < sBereich.Dx(); x++ {
			l.w.seite.SetNRGBA(x, y, color.NRGBA{uint8(y*7 + x), uint8(y >> 8), uint8(y), 255})
		}
	}
	alt := sProRasteTest
	sProRasteTest = 200
	defer func() { sProRasteTest = alt }()
	code, _, fehler := l.fuehre()
	if code != exitOK || !strings.Contains(fehler, "did not overlap") || len(l.abgelegt) != 1 ||
		l.abgelegt[0].Original().Bounds().Dy() != sBereich.Dy() {
		t.Fatalf("Code %d, fehler %q", code, fehler)
	}
}

// Überlappt die Plakette den Bereich (kein Platz daneben), ist sie bei keiner Aufnahme zu sehen.
func TestScrollPlaketteUeberlappt(t *testing.T) {
	i18n.Setze(nil)
	l := neuerScrollLauf(t)
	l.w.ueberlappt = true
	l.an.plakette = func(z sichtbar.Ziel) (scrollAnzeige, error) { l.w.zuSehen = true; return plaketteAttrappe{l.w}, nil }
	if code, _, fehler := l.fuehre(); code != exitOK {
		t.Fatalf("Code %d, fehler %q", code, fehler)
	}
	if l.w.imBild != 0 || l.w.verborgen == 0 {
		t.Errorf("%d Aufnahmen mit Plakette im Bild, %d mal verborgen", l.w.imBild, l.w.verborgen)
	}
}

// F-1620: Die Zeilen unter dem Zeiger: zeigerHalb logische Pixel um die Zeigerzeile, höchstens ein Achtel der Höhe,
// an das Bild geklemmt.
func TestZeigerBand(t *testing.T) {
	for _, f := range []struct {
		y, hoehe int
		skala    float64
		von, bis int
	}{
		{500, 1000, 1, 460, 540},
		{500, 1000, 1.5, 440, 560},
		{500, 1000, 2, 420, 580},  // 80 px wären mehr, ein Achtel ist 125: 80
		{150, 300, 1, 113, 187},   // ein Achtel von 300 ist 37
		{10, 1000, 1, 0, 50},      // oben geklemmt
		{995, 1000, 1, 955, 1000}, // unten geklemmt
	} {
		if von, bis := zeigerBand(f.y, f.hoehe, f.skala); von != f.von || bis != f.bis {
			t.Errorf("zeigerBand(%d, %d, %v) = [%d, %d), erwartet [%d, %d)", f.y, f.hoehe, f.skala, von, bis, f.von, f.bis)
		}
	}
}
