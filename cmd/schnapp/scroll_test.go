// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"io"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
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
	"github.com/Andiministrator/schnapp/internal/settings"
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
	zuZahl     int // Aufrufe von Schliesse (Soll höchstens 1, Kritik A-1)
	plakette   []sichtbar.Ziel
	hoehen     []int
	plaketteZu bool
	ueberlappt bool
	verborgen  int
	zuSehen    bool // nur bei ueberlappt gepflegt
	imBild     int  // Aufnahmen, während eine überlappende Plakette zu sehen war
	selbst     []bool
	nutzer     int // der Nutzer rollt selbst: so viele Pixel vor jeder Aufnahme ab der dritten (Overlay, erstes Bild)
	aufnahmen  int
	sprungNach int // vor dieser Aufnahme rollt der Nutzer einmal um sprung Pixel (zu weit)
	sprung     int
	skalaAb    int               // ab dieser Aufnahme meldet der Monitor Skala 1 statt 2 (Monitor geändert)
	fehlerAb   int               // ab dieser Aufnahme scheitert sie
	bewegeErr  error             // Bewege scheitert
	haengtAb   int               // ab diesem Rollschritt (1 = erster) wartet Rolle, bis ctx endet (hängendes Portal, F-1636)
	nachRolle  func(schritt int) // nach jedem Rollschritt (Signal mitten im Lauf, F-1636)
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
	w.aufnahmen++
	if w.nutzer > 0 && w.aufnahmen > 2 {
		d := w.nutzer
		if w.aufnahmen == w.sprungNach {
			d = w.sprung
		}
		if w.sprungNach > 0 && w.aufnahmen > w.sprungNach {
			d = 0 // danach still: der Lauf endet nach der Ruhe im Zustand „verloren“
		}
		w.off = min(w.off+d, w.seite.Rect.Dy()-sBereich.Dy())
	}
	if w.ueberlappt && w.zuSehen {
		w.imBild++
	}
	if w.fehlerAb > 0 && w.aufnahmen >= w.fehlerAb {
		return nil, errors.New("Aufnahme gescheitert")
	}
	skala := 2.0
	if w.skalaAb > 0 && w.aufnahmen >= w.skalaAb {
		skala = 1
	}
	return &capture.Bild{Pixel: w.monitor(), Skala: skala, Bildschirm: name}, nil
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

func (w *scrollWelt) Rolle(ctx context.Context, stufen int) error {
	if w.haengtAb > 0 && len(w.rasten)+1 >= w.haengtAb {
		<-ctx.Done()
		return ctx.Err()
	}
	if w.nachRolle != nil {
		defer w.nachRolle(len(w.rasten))
	}
	w.rasten = append(w.rasten, stufen)
	w.off = min(w.off+stufen*sProRasteTest, w.seite.Rect.Dy()-sBereich.Dy())
	return nil
}
func (w *scrollWelt) Bewege(_ context.Context, dx, dy float64) error {
	w.bewegt = append(w.bewegt, [2]float64{dx, dy})
	return w.bewegeErr
}
func (w *scrollWelt) Schliesse() { w.zu = true; w.zuZahl++ }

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
	herkunft []library.Herkunft // je Ablegen (ADR-0016 Nachtrag 18)
	klaenge  int
	rollErr  error
	selbst   bool // [capture] scroll-input = manual
	// verzoegert: der Auftrag hat --delay (Overlay-Modus ModusScrollVerzoegert)
	verzoegert bool
	editor     bool // Auftrag mit Editor nach der Aufnahme (F-1650)
	// zuBeimAblegen: War die Sitzung beim Ablegen schon zu (ADR-0073 Punkt 2, Kritik A-1)?
	zuBeimAblegen []bool
	gewartet      int // Aufrufe von warteNachDialog
}

func neuerScrollLauf(t *testing.T) *scrollLauf {
	t.Helper()
	alt, altRuhe, altWarte := scrollTakt, beruhigen, warteNachDialog
	t.Cleanup(func() { scrollTakt, beruhigen, warteNachDialog = alt, altRuhe, altWarte })
	scrollTakt = func() scroll.Takt {
		tk := scroll.Voreinstellung(stitch.Grenzen{Hoehe: document.MaxSeite, Pixel: document.MaxPixel})
		tk.Abstand = time.Millisecond
		tk.Hoechstens = 50 * time.Millisecond
		tk.SelbstAbstand, tk.SelbstRuhe, tk.SelbstStart = time.Millisecond, 30*time.Millisecond, 60*time.Millisecond
		return tk
	}
	beruhigen = 0
	l := &scrollLauf{w: neueScrollWelt()}
	warteNachDialog = func() { l.gewartet++ }
	// Aufgezogen von oben links nach unten rechts: Der Zeiger steht an der letzten Zeile/Spalte des Bereichs.
	l.erg = ui.OverlayErgebnis{Monitor: 0, Bereich: sBereich, Zeiger: image.Pt(99, 89), ZeigerBekannt: true}
	l.an = anschluesse{
		quelle:   func(capture.Erkannt) (capture.Quelle, error) { return l.w, nil },
		monitore: func() ([]ui.Monitor, error) { return []ui.Monitor{{Name: "S", Breite: sMonB, Hoehe: sMonH}}, nil },
		overlay: func(_ []ui.MonitorBild, m selection.Modus, beiErgebnis func(ui.OverlayErgebnis)) (ui.OverlayErgebnis, error) {
			// F-1619: Der Weg zum Rollen steht vor der Bereichswahl fest; nach einer Ablehnung oder ohne Portal sagt
			// schon das Overlay „selbst rollen“.
			rueckfall := l.an.rollen == nil || errors.Is(l.rollErr, portal.ErrAbgebrochen) ||
				errors.Is(l.rollErr, portal.ErrKeinZeiger) || errors.Is(l.rollErr, portal.ErrKeinPortal)
			soll := selection.ModusScroll
			switch {
			case l.selbst || rueckfall:
				soll = selection.ModusScrollSelbst
			case l.verzoegert:
				soll = selection.ModusScrollVerzoegert
			}
			if m != soll {
				t.Errorf("Overlay-Modus %v, erwartet %v", m, soll)
			}
			if beiErgebnis != nil {
				beiErgebnis(l.erg)
			}
			return l.erg, nil
		},
		ablegen: func(d *document.Dokument, h library.Herkunft) (string, library.Stand, error) {
			l.abgelegt = append(l.abgelegt, d)
			l.herkunft = append(l.herkunft, h)
			l.zuBeimAblegen = append(l.zuBeimAblegen, l.w.zu)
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
		plakette: func(z sichtbar.Ziel, selbst bool) (scrollAnzeige, error) {
			l.w.plakette = append(l.w.plakette, z)
			l.w.selbst = append(l.w.selbst, selbst)
			return plaketteAttrappe{l.w}, nil
		},
	}
	return l
}

func (l *scrollLauf) fuehre() (int, string, string) {
	var aus, fehler bytes.Buffer
	code := l.an.Ausfuehren(Auftrag{Modus: ModusScroll, Klang: true, SelbstRollen: l.selbst, Editor: l.editor}, &aus, &fehler)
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
	if l.herkunft[0] != (library.Herkunft{Bildschirm: "S"}) { // {screen}: der Monitor der Bereichswahl
		t.Errorf("Herkunft %+v", l.herkunft[0])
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
	if l.klaenge != 1 || !l.w.zu || l.w.zuZahl != 1 || len(l.zuBeimAblegen) != 1 || !l.zuBeimAblegen[0] {
		t.Errorf("%d Auslösetöne, Sitzung zu %v (%d-mal geschlossen, beim Ablegen zu %v)", l.klaenge, l.w.zu, l.w.zuZahl,
			l.zuBeimAblegen)
	}
	if l.gewartet != 1 {
		t.Errorf("%d-mal nach dem Dialog gewartet, Soll 1", l.gewartet)
	}
	if last := l.w.hoehen[len(l.w.hoehen)-1]; last != sSeite {
		t.Errorf("Plakette zeigte zuletzt %d", last)
	}
}

// Mehr als den Zeiger gewährt: Fehler mit Rat, nichts abgelegt (ADR-0073 Punkt 2).
func TestScrollZuVielFreigabe(t *testing.T) {
	i18n.Setze(nil)
	l := neuerScrollLauf(t)
	l.rollErr = portal.ErrZuVielFreigabe
	code, _, fehler := l.fuehre()
	if code != exitFehler || !strings.Contains(fehler, "more than pointer") || len(l.abgelegt) != 0 || l.klaenge != 0 {
		t.Errorf("Code %d, fehler %q, %d abgelegt, %d Töne", code, fehler, len(l.abgelegt), l.klaenge)
	}
}

// Freigabe verweigert oder kein Portal: Rückfall, der Nutzer rollt selbst (ADR-0073 Punkt 3, Nachtrag 6) — Hinweis,
// Plakette mit Maus, kein Zeiger bewegt; der Nutzer rollt die ganze Seite, sie wird abgelegt.
func TestScrollRueckfallSelbst(t *testing.T) {
	i18n.Setze(nil)
	for _, f := range []struct {
		err  error
		text string
	}{
		{portal.ErrAbgebrochen, "not allowed: scroll the page yourself"},
		{portal.ErrKeinPortal, "RemoteDesktop): scroll the page yourself"},
	} {
		l := neuerScrollLauf(t)
		l.rollErr = f.err
		l.w.nutzer = 30
		code, _, fehler := l.fuehre()
		if code != exitOK || !strings.Contains(fehler, f.text) || len(l.abgelegt) != 1 || l.klaenge != 1 {
			t.Fatalf("%v: Code %d, fehler %q, %d abgelegt, %d Töne", f.err, code, fehler, len(l.abgelegt), l.klaenge)
		}
		if b := l.abgelegt[0].Original().Bounds(); b.Dy() != sSeite {
			t.Errorf("%v: Höhe %d, erwartet %d", f.err, b.Dy(), sSeite)
		}
		if len(l.w.selbst) != 1 || !l.w.selbst[0] || len(l.w.bewegt) != 0 || len(l.w.rasten) != 0 {
			t.Errorf("%v: Plakette selbst %v, Zeiger bewegt %v, Rasten %v", f.err, l.w.selbst, l.w.bewegt, l.w.rasten)
		}
	}
}

// [capture] scroll-input = manual: kein Portal, Overlay-Hinweis „selbst rollen“, Plakette mit Maus; zu schnell
// gerollt endet mit dem Bisherigen und dem Rat, langsamer zu rollen.
func TestScrollSelbst(t *testing.T) {
	i18n.Setze(nil)
	l := neuerScrollLauf(t)
	l.selbst = true
	l.w.nutzer = 30
	l.an.rollen = func(context.Context, io.Writer) (scrollRoller, error) {
		t.Error("Portal gefragt, obwohl der Nutzer selbst rollt")
		return nil, portal.ErrKeinPortal
	}
	code, _, fehler := l.fuehre()
	if code != exitOK || len(l.abgelegt) != 1 || l.abgelegt[0].Original().Bounds().Dy() != sSeite || fehler != "" {
		t.Fatalf("Code %d, fehler %q, %d abgelegt", code, fehler, len(l.abgelegt))
	}
	if len(l.w.selbst) != 1 || !l.w.selbst[0] {
		t.Errorf("Plakette selbst %v", l.w.selbst)
	}
	l = neuerScrollLauf(t)
	l.selbst = true
	l.w.nutzer = 30
	l.w.sprungNach, l.w.sprung = 4, 500 // erst zwei Schritte, dann weiter als der Bereich hoch ist
	code, _, fehler = l.fuehre()
	if want := "Scrolling capture stopped: a part did not overlap with the previous one (scrolled too far at once, or the content moved). The result so far was kept.\n"; code != exitOK || fehler != want || len(l.abgelegt) != 1 {
		t.Errorf("zu schnell: Code %d, fehler %q, %d abgelegt", code, fehler, len(l.abgelegt))
	}
	// Eingestellt und nicht gerollt: das eine Bild wird abgelegt (anders als nach einer Ablehnung).
	l = neuerScrollLauf(t)
	l.selbst = true
	if code, _, fehler := l.fuehre(); code != exitOK || fehler != "" || len(l.abgelegt) != 1 {
		t.Errorf("nicht gerollt: Code %d, fehler %q, %d abgelegt", code, fehler, len(l.abgelegt))
	}
}

// Kritik K-1, K-4: Nach Ablehnung (auch ohne gewährten Zeiger) oder ohne Portal, und der Nutzer rollt nicht: nichts
// abgelegt, kein Ton, Exit 3 wie vor dem Rückfall.
func TestScrollRueckfallOhneRollen(t *testing.T) {
	i18n.Setze(nil)
	for _, err := range []error{portal.ErrAbgebrochen, portal.ErrKeinZeiger, portal.ErrKeinPortal} {
		l := neuerScrollLauf(t)
		l.rollErr = err
		code, _, fehler := l.fuehre()
		if code != exitAbgebrochen || !strings.HasSuffix(fehler, "Nothing was scrolled, so nothing was captured.\n") ||
			len(l.abgelegt) != 0 || l.klaenge != 0 {
			t.Errorf("%v: Code %d, fehler %q, %d abgelegt, %d Töne", err, code, fehler, len(l.abgelegt), l.klaenge)
		}
	}
	l := neuerScrollLauf(t)
	l.an.rollen = nil // ohne Fernsteuerung im Bau: wie ohne Portal
	if code, _, fehler := l.fuehre(); code != exitAbgebrochen || !strings.Contains(fehler, "RemoteDesktop") {
		t.Errorf("ohne rollen: Code %d, fehler %q", code, fehler)
	}
}

// Kritik K-3: [capture] scroll-input = manual macht aus --scroll einen Auftrag zum Selbstrollen, sonst nicht.
func TestPlaneSelbstRollen(t *testing.T) {
	e := settings.Voreinstellungen()
	if plane(Aufruf{Modus: ModusScroll}, e).SelbstRollen {
		t.Error("Voreinstellung portal rollt selbst")
	}
	e.Rollen = settings.RollenManuell
	if !plane(Aufruf{Modus: ModusScroll}, e).SelbstRollen {
		t.Error("manual wirkt nicht")
	}
	if plane(Aufruf{Modus: ModusBereich}, e).SelbstRollen {
		t.Error("SelbstRollen ohne --scroll")
	}
}

// Ohne Plakette (kein layer-shell) läuft die Aufnahme trotzdem bis zum Seitenende.
func TestScrollOhnePlakette(t *testing.T) {
	i18n.Setze(nil)
	l := neuerScrollLauf(t)
	l.an.plakette = func(sichtbar.Ziel, bool) (scrollAnzeige, error) { return nil, errors.New("kein layer-shell") }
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
	l.an.plakette = func(z sichtbar.Ziel, _ bool) (scrollAnzeige, error) {
		l.w.zuSehen = true
		return plaketteAttrappe{l.w}, nil
	}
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

// Kritik K-3 (KM2): Die Plakette bekommt den Schalter „selbst“ weitergereicht.
func TestPlakettenOptionen(t *testing.T) {
	leer := func(string) string { return "" }
	if !plakettenOptionen(true, leer).Selbst || plakettenOptionen(false, leer).Selbst {
		t.Error("Selbst nicht weitergereicht")
	}
}

// F-1636: Hängt das Portal beim Rollen, endet der Lauf nach rollFrist und legt das Bild bis dahin ab.
func TestScrollPortalHaengt(t *testing.T) {
	i18n.Setze(nil)
	l := neuerScrollLauf(t)
	alt := rollFrist
	rollFrist = 50 * time.Millisecond
	t.Cleanup(func() { rollFrist = alt })
	l.w.haengtAb = 3
	fertig := make(chan struct{})
	var code int
	var fehler string
	go func() {
		defer close(fertig)
		code, _, fehler = l.fuehre()
	}()
	select {
	case <-fertig:
	case <-time.After(20 * time.Second):
		t.Fatal("Lauf hängt mit dem Portal")
	}
	if code != exitOK || !strings.Contains(fehler, "stopped early") || len(l.abgelegt) != 1 || len(l.w.rasten) != 2 {
		t.Fatalf("Code %d, fehler %q, %d abgelegt, %d Rollschritte", code, fehler, len(l.abgelegt), len(l.w.rasten))
	}
	if h := l.abgelegt[0].Original().Bounds().Dy(); h <= sBereich.Dy() || h >= sSeite {
		t.Errorf("Höhe %d: erwartet das Bild bis zum Hängen", h)
	}
}

// F-1636: Ein Signal während des Laufs beendet ihn wie Esc; das Bild bis dahin wird abgelegt.
func TestScrollSignalBeendet(t *testing.T) {
	i18n.Setze(nil)
	l := neuerScrollLauf(t)
	alt := scrollKontext
	t.Cleanup(func() { scrollKontext = alt })
	var abbrechen context.CancelFunc
	var angemeldet []os.Signal
	abgemeldet := false
	scrollKontext = func(ctx context.Context, s ...os.Signal) (context.Context, func()) {
		angemeldet = s
		ctx, abbrechen = context.WithCancel(ctx)
		return ctx, func() { abgemeldet = true }
	}
	l.w.nachRolle = func(schritt int) {
		if schritt == 1 {
			abbrechen()
		}
	}
	code, aus, fehler := l.fuehre()
	if code != exitFehler || aus != "/ablage/2026-12/lang.png\n" || len(l.abgelegt) != 1 || len(l.w.rasten) != 2 || !abgemeldet {
		t.Fatalf("Code %d, fehler %q, %d abgelegt, %d Rollschritte, abgemeldet %v", code, fehler, len(l.abgelegt),
			len(l.w.rasten), abgemeldet)
	}
	if h := l.abgelegt[0].Original().Bounds().Dy(); h <= sBereich.Dy() || h >= sSeite {
		t.Errorf("Höhe %d: erwartet das Bild bis zum Signal", h)
	}
	if !slices.Equal(angemeldet, signaleDerWache) {
		t.Errorf("Signale %v", angemeldet)
	}
}

// F-1636: scrollKontext endet mit einem angemeldeten Signal (SIGUSR1 an den eigenen Testprozess).
func TestScrollKontextSignal(t *testing.T) {
	ctx, ab := scrollKontext(context.Background(), syscall.SIGUSR1)
	defer ab()
	if err := syscall.Kill(os.Getpid(), syscall.SIGUSR1); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("Kontext endet nicht mit dem Signal")
	}
}

// F-1643: Ein deckendes Ergebnis geht ohne Kopie weiter; ein durchscheinendes wird richtig umgerechnet.
func TestAlsNRGBA(t *testing.T) {
	b := image.NewRGBA(image.Rect(0, 0, 3, 2))
	for i := range b.Pix {
		b.Pix[i] = 0xff
	}
	b.Pix[0], b.Pix[1] = 10, 20
	n := alsNRGBA(b)
	if &n.Pix[0] != &b.Pix[0] || n.Rect != b.Rect || n.NRGBAAt(0, 0) != (color.NRGBA{10, 20, 255, 255}) {
		t.Fatalf("deckend: geteilt %v, %v", &n.Pix[0] == &b.Pix[0], n.NRGBAAt(0, 0))
	}
	b.Pix[3], b.Pix[0], b.Pix[1], b.Pix[2] = 0x80, 0x40, 0x40, 0x40 // vormultipliziert: halbe Deckkraft, Grau 0x80
	n = alsNRGBA(b)
	if &n.Pix[0] == &b.Pix[0] || n.NRGBAAt(0, 0) != (color.NRGBA{0x7f, 0x7f, 0x7f, 0x80}) {
		t.Errorf("durchscheinend: %v", n.NRGBAAt(0, 0))
	}
}

// F-1647: Schon ignorierte Signale (nohup) meldet scrollKontext nicht an, sie bleiben ignoriert; ohne ein anzumeldendes
// Signal kommt der Kontext unverändert zurück (NotifyContext ohne Signale finge alle).
func TestScrollKontextIgnoriert(t *testing.T) {
	signal.Ignore(syscall.SIGUSR2)
	t.Cleanup(func() { signal.Reset(syscall.SIGUSR2) })
	ctx, ab := scrollKontext(context.Background(), syscall.SIGUSR2)
	if ctx != context.Background() {
		t.Error("ignoriertes Signal angemeldet")
	}
	ab()
	if !signal.Ignored(syscall.SIGUSR2) {
		t.Error("Ignorieren aufgehoben")
	}
}

// F-1650 (Sitzungskritik 09.12. K-1, K-5): Nach einem Signal öffnet sich kein Editor, und stderr nennt das Signal.
func TestScrollSignalOhneEditor(t *testing.T) {
	i18n.Setze(nil)
	l := neuerScrollLauf(t)
	alt := scrollKontext
	t.Cleanup(func() { scrollKontext = alt })
	var abbrechen context.CancelFunc
	scrollKontext = func(ctx context.Context, _ ...os.Signal) (context.Context, func()) {
		ctx, abbrechen = context.WithCancel(ctx)
		return ctx, func() {}
	}
	l.w.nachRolle = func(schritt int) {
		if schritt == 1 {
			abbrechen()
		}
	}
	geoeffnet := 0
	l.an.bearbeiten = func(abgelegt) error { geoeffnet++; return nil }
	var gemeldet []string
	l.an.melde = func(text string) { gemeldet = append(gemeldet, text) } // Kritik 11.12. K-2
	l.editor = true
	code, aus, fehler := l.fuehre()
	if len(gemeldet) != 1 || !strings.Contains(gemeldet[0], "Interrupted by a signal") {
		t.Errorf("gemeldet %q", gemeldet)
	}
	if code != exitFehler || geoeffnet != 0 || aus != "/ablage/2026-12/lang.png\n" ||
		!strings.Contains(fehler, "Interrupted by a signal after /ablage/2026-12/lang.png") {
		t.Fatalf("Code %d, Editor %d-mal, aus %q, fehler %q", code, geoeffnet, aus, fehler)
	}
}
