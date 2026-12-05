// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/capture"
	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0054: Farbe vom Bildschirm über KWin. Die Attrappe ersetzt capture.FarbeVomBildschirm; tor hält die Antwort an,
// bis der Test sie freigibt.
func mitBildschirmFarbe(t *testing.T, antwort func() (color.NRGBA, error)) (aufrufe *atomic.Int32, tor chan struct{}) {
	t.Helper()
	aufrufe = new(atomic.Int32)
	tor = make(chan struct{}, 4)
	alt := farbeVomBildschirm
	farbeVomBildschirm = func(ctx context.Context) (color.NRGBA, error) {
		aufrufe.Add(1)
		select {
		case <-tor:
		case <-ctx.Done():
			return color.NRGBA{}, ctx.Err()
		}
		return antwort()
	}
	t.Cleanup(func() { farbeVomBildschirm = alt })
	return aufrufe, tor
}

// bildschirmFarbeWarte wartet, bis die Antwort abgeholt ist.
func (l *menueLauf) bildschirmFarbeWarte(t *testing.T) {
	t.Helper()
	if l.e.wache == nil { // nachEreignis fragt die Signalwache (wie rettung_pfade_test.go)
		l.e.weitereSignale = make(chan struct{}, 1)
		l.e.wache = canvas.NeueSignalwache(make(chan os.Signal), func() {}, func(os.Signal, bool) {})
		t.Cleanup(l.e.wache.Ende)
	}
	if l.e.wecker == nil { // nachEreignis fordert nach jeder Antwort ein Bild an
		l.e.wecker = canvas.NeuerWecker(func() {}, time.Hour, time.Hour)
		t.Cleanup(l.e.wecker.Ende)
	}
	l.warteBis(t, "Antwort der Farbwahl", func() bool { l.e.nachEreignis(); l.setle(); return !l.e.bfarbe.laeuft }) // echter Weg (F-1133)
}

func TestBildschirmFarbeUebernimmt(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	aufrufe, tor := mitBildschirmFarbe(t, func() (color.NRGBA, error) { return color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}, nil })
	feld := l.e.s.AktivesFeld()
	l.e.s.SchaltePipette()
	l.taste("P", key.ModShortcut|key.ModShift)
	if !l.e.bfarbe.laeuft || l.e.s.PipetteLaeuft() {
		t.Fatalf("Start: läuft %v, Pipette im Bild %v", l.e.bfarbe.laeuft, l.e.s.PipetteLaeuft())
	}
	if en := l.e.menueEintraegeVon(menueBearbeiten); func() bool {
		for _, x := range en {
			if x.akt == aktBildschirmFarbe {
				return x.an
			}
		}
		return true
	}() {
		t.Error("Menüeintrag an, während die Farbwahl läuft")
	}
	l.e.bildschirmFarbeStarten() // ein zweiter Start tut nichts
	l.warteBis(t, "erster Aufruf", func() bool { return aufrufe.Load() >= 1 })
	time.Sleep(50 * time.Millisecond) // ein zweiter Aufruf hätte jetzt begonnen
	if n := aufrufe.Load(); n != 1 {
		t.Errorf("%d Aufrufe, Soll 1", n)
	}
	tor <- struct{}{}
	l.bildschirmFarbeWarte(t)
	if c := l.e.s.Farbe(feld); c != (color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}) {
		t.Errorf("Farbe des Felds %v", c)
	}
	if !strings.Contains(l.e.meldung.Text, "#123456") || l.e.meldung.Fehler {
		t.Errorf("Meldung %+v", l.e.meldung)
	}
	if z := l.e.s.Zuletzt(); len(z) == 0 || z[0] != (color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}) {
		t.Errorf("zuletzt benutzt %v", z)
	}
}

// ADR-0054 Nachtrag 2: Ein Klick auf die Pipette wählt vom ganzen Bildschirm, Umschalt+Klick genau aus dem Bild; ein
// Klick bei laufender Pipette im Bild beendet sie.
func TestPipetteKlickWaehltVomBildschirm(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	_, tor := mitBildschirmFarbe(t, func() (color.NRGBA, error) { return color.NRGBA{}, capture.ErrAbgebrochen })
	p := mittenPunkt(l.e.seite.fw.pipRahmen)
	l.klick(p)
	if !l.e.bfarbe.laeuft || l.e.s.PipetteLaeuft() || !l.e.bfarbe.ausPipette {
		t.Fatalf("Klick: läuft %v, Pipette im Bild %v, aus Pipette %v", l.e.bfarbe.laeuft, l.e.s.PipetteLaeuft(),
			l.e.bfarbe.ausPipette)
	}
	vorher := l.e.meldung
	farbe := l.e.s.Farbe(l.e.s.AktivesFeld())
	tor <- struct{}{}
	l.bildschirmFarbeWarte(t)
	if l.e.meldung != vorher || l.e.s.Farbe(l.e.s.AktivesFeld()) != farbe || l.e.s.PipetteLaeuft() {
		t.Errorf("Abbruch ändert etwas: %+v, Pipette %v", l.e.meldung, l.e.s.PipetteLaeuft())
	}
	// Umschalt+Klick ist die Pipette im Bild, ein weiterer Klick beendet sie, ohne KWin zu fragen.
	l.klickMit(p, key.ModShift)
	if !l.e.s.PipetteLaeuft() || l.e.bfarbe.laeuft {
		t.Fatalf("Umschalt+Klick: Pipette im Bild %v, Farbwahl %v", l.e.s.PipetteLaeuft(), l.e.bfarbe.laeuft)
	}
	l.klick(p)
	if l.e.s.PipetteLaeuft() || l.e.bfarbe.laeuft {
		t.Errorf("Klick bei laufender Pipette: Pipette %v, Farbwahl %v", l.e.s.PipetteLaeuft(), l.e.bfarbe.laeuft)
	}
}

// Ohne KWins Farbwähler startet ein Klick auf die Pipette die Pipette im Bild, sagt es einmal und merkt es sich;
// Menü und Kürzel melden den Fehler weiter (ADR-0054 Nachtrag 2 Punkt 3).
func TestPipetteOhneKWinFarbwahl(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	aufrufe, tor := mitBildschirmFarbe(t, func() (color.NRGBA, error) { return color.NRGBA{}, capture.ErrKeinFarbwaehler })
	p := mittenPunkt(l.e.seite.fw.pipRahmen)
	l.klick(p)
	tor <- struct{}{}
	l.bildschirmFarbeWarte(t)
	if !l.e.s.PipetteLaeuft() || !l.e.bfarbe.ohne || l.e.meldung.Fehler || l.e.meldung.Text == "" {
		t.Fatalf("Rückfall: Pipette %v, ohne %v, Meldung %+v", l.e.s.PipetteLaeuft(), l.e.bfarbe.ohne, l.e.meldung)
	}
	l.taste(key.NameEscape, 0)
	l.e.s.BeendePipette()
	l.klick(p)
	if !l.e.s.PipetteLaeuft() || l.e.bfarbe.laeuft || aufrufe.Load() != 1 {
		t.Errorf("zweiter Klick: Pipette %v, Farbwahl %v, Aufrufe %d", l.e.s.PipetteLaeuft(), l.e.bfarbe.laeuft,
			aufrufe.Load())
	}
	l.e.s.BeendePipette()
	l.maus(pointer.Move, p, 0)
	l.setle()
	if h := l.e.hinweis(); h != "Pick a color from the image." {
		t.Errorf("Hinweis ohne Farbwähler %q", h)
	}
	// Das Kürzel fragt KWin weiter und meldet den Fehler.
	l.taste("P", key.ModShortcut|key.ModShift)
	tor <- struct{}{}
	l.bildschirmFarbeWarte(t)
	if !l.e.meldung.Fehler || l.e.s.PipetteLaeuft() {
		t.Errorf("Kürzel ohne Farbwähler: Meldung %+v, Pipette %v", l.e.meldung, l.e.s.PipetteLaeuft())
	}
	// Gelingt die Farbwahl später, gilt der Klick wieder dem Bildschirm (Kritik #450/#458 B-7).
	gelingt := true
	_, tor2 := mitBildschirmFarbe(t, func() (color.NRGBA, error) {
		if gelingt {
			return color.NRGBA{R: 9, A: 255}, nil
		}
		return color.NRGBA{}, nil
	})
	l.taste("P", key.ModShortcut|key.ModShift)
	tor2 <- struct{}{}
	l.bildschirmFarbeWarte(t)
	if l.e.bfarbe.ohne {
		t.Error("„ohne“ bleibt nach gelungener Farbwahl stehen")
	}
}

func TestBildschirmFarbeFehler(t *testing.T) {
	for _, fall := range []struct {
		err  error
		text string
	}{
		{fmt.Errorf("x: %w", capture.ErrKeinFarbwaehler), "no color picker"},
		{capture.ErrFarbwahlLaeuft, "already in progress"},
		{fmt.Errorf("capture: pick: %w", context.DeadlineExceeded), "took too long"}, // F-1138
		{fmt.Errorf("Bus weg"), "Could not pick a color"},
	} {
		l := neuerMenueLauf(t, image.Pt(1200, 800))
		_, tor := mitBildschirmFarbe(t, func() (color.NRGBA, error) { return color.NRGBA{}, fall.err })
		l.e.bildschirmFarbeStarten()
		tor <- struct{}{}
		l.bildschirmFarbeWarte(t)
		if !strings.Contains(l.e.meldung.Text, fall.text) || !l.e.meldung.Fehler || strings.Contains(l.e.meldung.Text, "capture:") ||
			strings.Contains(l.e.meldung.Text, "x:") {
			t.Errorf("%v: Meldung %+v (übersetzt, ohne Präfix, F-1140)", fall.err, l.e.meldung)
		}
	}
}

// Kommt die Antwort, während Bearbeiten ruht, wird nichts übernommen und die Fußzeile sagt es; Schließen bricht ab.
func TestBildschirmFarbeRuhtUndAbbruch(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	_, tor := mitBildschirmFarbe(t, func() (color.NRGBA, error) { return color.NRGBA{R: 1, A: 255}, nil })
	feld := l.e.s.AktivesFeld()
	farbe := l.e.s.Farbe(feld)
	l.e.bildschirmFarbeStarten()
	l.e.s.SetzeRuhe(true)
	tor <- struct{}{}
	l.bildschirmFarbeWarte(t)
	l.e.s.SetzeRuhe(false)
	if l.e.s.Farbe(feld) != farbe || !l.e.meldung.Fehler || !strings.Contains(l.e.meldung.Text, "not applied") {
		t.Errorf("ruhend übernommen oder ohne Meldung: %v, %+v", l.e.s.Farbe(feld), l.e.meldung)
	}
	// Ruht das Bearbeiten schon beim Start, beginnt nichts.
	l.e.s.SetzeRuhe(true)
	l.e.bildschirmFarbeStarten()
	l.e.s.SetzeRuhe(false)
	if l.e.bfarbe.laeuft {
		t.Error("Start trotz Ruhe")
	}
	// Während des Speicherns beginnt nichts (Kritik #360 M6).
	if _, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(1, 1), document.Pt(5, 5))}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.e.s.SpeichernJetzt(); err != nil {
		t.Fatal(err)
	}
	l.e.bildschirmFarbeStarten()
	l.e.s.SpeichernEnde(false, nil)
	if l.e.bfarbe.laeuft {
		t.Error("Start während des Speicherns")
	}
	// Abbrechen (Schließen): der Aufruf endet über den Kontext, ohne Fehlermeldung (Kritik #360 M5).
	meldung := l.e.meldung
	l.e.bildschirmFarbeStarten()
	l.e.bildschirmFarbeAbbrechen()
	l.bildschirmFarbeWarte(t)
	if l.e.s.Farbe(feld) != farbe || l.e.meldung != meldung {
		t.Errorf("nach Abbruch Farbe %v, Meldung %+v", l.e.s.Farbe(feld), l.e.meldung)
	}
}

// F-1133: Die Goroutine weckt die Schleife, nachdem sie die Antwort abgelegt hat.
func TestBildschirmFarbeWeckt(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	_, tor := mitBildschirmFarbe(t, func() (color.NRGBA, error) { return color.NRGBA{R: 9, A: 255}, nil })
	l.e.wecker = canvas.NeuerWecker(func() {}, time.Hour, time.Hour)
	t.Cleanup(l.e.wecker.Ende)
	l.e.bildschirmFarbeStarten()
	tor <- struct{}{}
	l.warteBis(t, "Antwort abgelegt", func() bool { return len(l.e.bfarbe.antwort) == 1 })
	l.warteBis(t, "geweckt", func() bool { return l.e.wecker.Offen() })
	l.bildschirmFarbeWarte(t)
}

// F-1135: Wechselt die Aufnahme zwischen Start und Antwort, wird die Farbe verworfen.
func TestBildschirmFarbeNachWechselVerworfen(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	_, tor := mitBildschirmFarbe(t, func() (color.NRGBA, error) { return color.NRGBA{R: 7, G: 7, B: 7, A: 255}, nil })
	l.e.bildschirmFarbeStarten()
	alt := l.e.s
	l.e.bfarbe.sitzung = &canvas.Sitzung{} // als hätte uebernimm eine neue Sitzung gesetzt
	vorher := l.e.meldung
	tor <- struct{}{}
	l.bildschirmFarbeWarte(t)
	if alt.Farbe(alt.AktivesFeld()) == (color.NRGBA{R: 7, G: 7, B: 7, A: 255}) || l.e.meldung != vorher {
		t.Errorf("nach Wechsel übernommen oder gemeldet: %+v", l.e.meldung)
	}
}

// F-1139: Die Pipette nennt Umschalt+Klick in der Fußzeile (Fokus, Einklappen und Hervorhebung: die Tests darunter, F-1149).
func TestPipettenHinweis(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	l.maus(pointer.Move, mittenPunkt(l.e.seite.fw.pipRahmen), 0)
	l.setle()
	l.setle() // Hovered gilt ab dem Bild nach dem Zeigerereignis
	if h := l.e.hinweis(); !strings.Contains(h, "Shift+click") || !strings.Contains(h, "Ctrl+Shift+P") {
		t.Errorf("Hinweis %q", h)
	}
}

// Kritik #360 M4: Schließen bricht eine laufende Farbwahl ab (der Kontext des Aufrufs endet).
func TestZerstoertBrichtFarbwahlAb(t *testing.T) {
	e := testEditor(t)
	beendet := make(chan error, 1)
	alt := farbeVomBildschirm
	farbeVomBildschirm = func(ctx context.Context) (color.NRGBA, error) {
		<-ctx.Done()
		beendet <- ctx.Err()
		return color.NRGBA{}, ctx.Err()
	}
	t.Cleanup(func() { farbeVomBildschirm = alt })
	e.bildschirmFarbeStarten()
	_ = e.zerstoert(nil)
	select {
	case err := <-beendet:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Ende mit %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Error("Farbwahl läuft nach dem Schließen weiter")
	}
}

// F-1149 (VX8): Auch mit Tastaturfokus, ohne Zeiger, nennt die Pipette Umschalt+Klick in der Fußzeile.
func TestPipettenHinweisMitFokus(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	l.maus(pointer.Move, image.Pt(5, 500), 0) // Zeiger weit weg
	l.fokusiere(&l.e.seite.fw.pipette)
	l.setle()
	if !l.fokus(&l.e.seite.fw.pipette) {
		t.Fatal("Pipette ohne Fokus")
	}
	if h := l.e.hinweis(); !strings.Contains(h, "Ctrl+Shift+P") {
		t.Errorf("Hinweis mit Fokus %q", h)
	}
}

// F-1149 (VX9): Klappt die rechte Leiste ein, gilt der Hinweis der Pipette nicht weiter.
func TestPipettenHinweisWegMitLeiste(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	l.maus(pointer.Move, mittenPunkt(l.e.seite.fw.pipRahmen), 0)
	l.setle()
	l.setle()
	if h := l.e.hinweis(); !strings.Contains(h, "Ctrl+Shift+P") {
		t.Fatalf("Hinweis vorher %q", h)
	}
	l.taste("B", key.ModShortcut|key.ModShift) // rechte Leiste einklappen
	if l.e.seiteSichtbar(l.gtx()) {
		t.Fatal("Leiste noch sichtbar")
	}
	if h := l.e.hinweis(); strings.Contains(h, "Ctrl+Shift+P") {
		t.Errorf("Hinweis nach dem Einklappen %q", h)
	}
}

// F-1149 (VX7): Während die Farbwahl über KWin läuft, ist die Pipette hervorgehoben wie die Pipette im Bild.
func TestPipetteHervorgehobenWaehrendFarbwahl(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	_, tor := mitBildschirmFarbe(t, func() (color.NRGBA, error) { return color.NRGBA{}, capture.ErrAbgebrochen })
	r := l.e.seite.fw.pipRahmen
	auswahl := func() int {
		b := headlessBild(t, l.fenst, func(gtx layout.Context) { l.e.frame(gtx) })
		return zaehleFarbe(b.SubImage(r).(*image.RGBA), farbeAuswahl)
	}
	vorher := auswahl()
	l.e.bildschirmFarbeStarten()
	waehrend := auswahl()
	if waehrend < r.Dx()*r.Dy()/2 || vorher >= waehrend/2 {
		t.Errorf("Pipette %v: hervorgehobene Pixel vorher %d, während %d", r, vorher, waehrend)
	}
	tor <- struct{}{}
	l.bildschirmFarbeWarte(t)
	if n := auswahl(); n >= waehrend/2 {
		t.Errorf("nach der Farbwahl noch %d hervorgehobene Pixel", n)
	}
}
