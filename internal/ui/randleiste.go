// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Breite des Rands (ADR-0021 Nachtrag 31 Punkt 7): unter „▸“ der Zeile Rand im Kopf der Farbe ein Regler 1 bis
// MaxRand mal Faktor mit − / + und darunter das Kästchen „Auto“ (an = automatische Breite). Ziehen am Regler ist ein
// Rückgängig-Schritt wie am Regler der Strichstärke. An und aus schaltet das Kästchen der Zeile Rand, die Farbe ihr
// Farbfeld (farbkopf.go). Die Logik steht in canvas (rand.go).

import (
	"fmt"
	"image"
	"math"

	"gioui.org/f32"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

// randEinzelDp ist die Höhe der Einzelheiten: Regler 26 + 6, Kästchen 26 + 6, 4 (zeichneRandEinzelheiten).
const randEinzelDp = 68

// randLeiste hält Knöpfe und Lagen; die Rahmen sind Inhaltskoordinaten der Leiste beim letzten Zeichnen (leer: nicht
// gezeigt), für Tests und den Zeiger.
type randLeiste struct {
	stufe       [2]widget.Clickable // − und +
	auto        widget.Clickable    // Kästchen „Auto“
	stufeRahmen [2]image.Rectangle
	autoRahmen  image.Rectangle
	regler      image.Rectangle // zugleich Ziel seiner Zeigerereignisse
	zieht       bool
	wertText    string // angezeigte Breite beim letzten Zeichnen (Tests)
}

// alle sind die gezeigten Knöpfe (fokussierterKnopf).
func (k *randLeiste) alle() []*widget.Clickable {
	if k.autoRahmen.Empty() {
		return nil
	}
	return []*widget.Clickable{&k.stufe[0], &k.stufe[1], &k.auto}
}

// leeren vergisst die Lagen vor dem Zeichnen (zeichneSeitenleiste).
func (k *randLeiste) leeren() {
	k.stufeRahmen, k.autoRahmen, k.regler, k.wertText = [2]image.Rectangle{}, image.Rectangle{}, image.Rectangle{}, ""
}

// randAuswerten verarbeitet − / +, „Auto“ und den Regler; während des Speicherns ruht das Bearbeiten.
func (e *editor) randAuswerten(gtx layout.Context) {
	k := &e.randL
	for j, dir := range []float64{-1, 1} {
		if k.stufe[j].Clicked(gtx) && e.seiteAn() {
			e.s.SetzeRandBreite(e.s.RandBreiteWirksam() + dir)
		}
	}
	if k.auto.Clicked(gtx) && e.seiteAn() {
		e.s.SchalteRandAuto()
	}
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &k.regler, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel})
		if !ok {
			return
		}
		pe, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		switch pe.Kind {
		case pointer.Press:
			if pe.Buttons != pointer.ButtonPrimary || k.zieht || !e.seiteAn() {
				continue
			}
			if e.s.BeginneRandZug() {
				k.zieht = true
				e.randZiehen(pe.Position)
			}
		case pointer.Drag, pointer.Release:
			if !k.zieht {
				continue
			}
			e.randZiehen(pe.Position)
			if pe.Kind == pointer.Release {
				e.s.BeendeBreiteZug()
				k.zieht = false
			}
		case pointer.Cancel:
			if k.zieht {
				e.s.BrecheBreiteZugAb()
				k.zieht = false
			}
		}
	}
}

// randZiehen setzt die Breite aus der Lage p (relativ zum Regler).
func (e *editor) randZiehen(p f32.Point) {
	r := e.randL.regler
	if r.Dx() <= 0 {
		return
	}
	e.s.RandZugSetze(canvas.RandAusRegler(float64(p.X)/float64(r.Dx()), e.s.RandMax()))
}

// zeichneRandEinzelheiten zeichnet Regler und „Auto“ ab y und liefert das neue y (nur bei eingeschaltetem Rand und
// aufgeklappter Zeile, zeichneSeitenleiste).
func (e *editor) zeichneRandEinzelheiten(gtx layout.Context, x, y, breite, spalte int) int {
	k := &e.randL
	b := e.s.RandBreiteWirksam()
	k.wertText = fmt.Sprintf(i18n.TK("status bar", "%d px"), int(math.Round(b)))
	y = e.zeichneWertRegler(gtx, &k.regler, &k.stufe, &k.stufeRahmen, i18n.TK("outline", "Width"),
		canvas.RandReglerLage(b, e.s.RandMax()), k.wertText, x, y, breite, spalte)
	hoch, q := gtx.Dp(26), gtx.Dp(18)
	kr := image.Rect(x+spalte, y+(hoch-q)/2, x+spalte+q, y+(hoch-q)/2+q)
	zeichneKaestchen(gtx, kr, e.s.Rand().Breite == 0)
	e.seiteText(gtx, i18n.TK("outline", "Auto"), 13, farbeText, image.Pt(kr.Max.X+gtx.Dp(8), y+gtx.Dp(4)),
		breite-spalte-q-gtx.Dp(8), 1)
	k.autoRahmen = image.Rect(x+spalte, y, x+breite, y+hoch)
	seiteKnopf(gtx, &k.auto, k.autoRahmen)
	return y + hoch + gtx.Dp(6) + gtx.Dp(4)
}
