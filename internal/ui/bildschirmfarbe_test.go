// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/capture"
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
	l.warteBis(t, "Antwort der Farbwahl", func() bool { l.e.bildschirmFarbeAbholen(); l.setle(); return !l.e.bfarbe.laeuft })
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

func TestBildschirmFarbeUmschaltKlickAufPipette(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	_, tor := mitBildschirmFarbe(t, func() (color.NRGBA, error) { return color.NRGBA{}, capture.ErrAbgebrochen })
	p := mittenPunkt(l.e.seite.fw.pipRahmen)
	l.klickMit(p, key.ModShift)
	if !l.e.bfarbe.laeuft || l.e.s.PipetteLaeuft() {
		t.Fatalf("Umschalt+Klick: läuft %v, Pipette im Bild %v", l.e.bfarbe.laeuft, l.e.s.PipetteLaeuft())
	}
	vorher := l.e.meldung
	farbe := l.e.s.Farbe(l.e.s.AktivesFeld())
	tor <- struct{}{}
	l.bildschirmFarbeWarte(t)
	if l.e.meldung != vorher || l.e.s.Farbe(l.e.s.AktivesFeld()) != farbe {
		t.Errorf("Abbruch ändert etwas: %+v", l.e.meldung)
	}
	// Ein Klick ohne Umschalt ist weiter die Pipette im Bild.
	l.klick(p)
	if !l.e.s.PipetteLaeuft() || l.e.bfarbe.laeuft {
		t.Errorf("Klick: Pipette im Bild %v, Farbwahl %v", l.e.s.PipetteLaeuft(), l.e.bfarbe.laeuft)
	}
}

func TestBildschirmFarbeFehler(t *testing.T) {
	for _, fall := range []struct {
		err  error
		text string
	}{
		{fmt.Errorf("x: %w", capture.ErrKeinFarbwaehler), "no color picker"},
		{capture.ErrFarbwahlLaeuft, "capture: color picking"},
		{fmt.Errorf("Bus weg"), "Could not pick a color"},
	} {
		l := neuerMenueLauf(t, image.Pt(1200, 800))
		_, tor := mitBildschirmFarbe(t, func() (color.NRGBA, error) { return color.NRGBA{}, fall.err })
		l.e.bildschirmFarbeStarten()
		tor <- struct{}{}
		l.bildschirmFarbeWarte(t)
		if !strings.Contains(l.e.meldung.Text, fall.text) || !l.e.meldung.Fehler {
			t.Errorf("%v: Meldung %+v", fall.err, l.e.meldung)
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
	// Abbrechen (Schließen): der Aufruf endet über den Kontext, ohne Meldung als Fehler.
	l.e.bildschirmFarbeStarten()
	l.e.bildschirmFarbeAbbrechen()
	l.bildschirmFarbeWarte(t)
	if l.e.s.Farbe(feld) != farbe {
		t.Errorf("nach Abbruch Farbe %v", l.e.s.Farbe(feld))
	}
}
