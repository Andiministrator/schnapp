// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Zeichnen und Zeiger der GIF-Teile der Exporttafel (ADR-0067 Punkt 4): Farbfelder der Palette unter der Vorschau,
// Pipette in der Vorschau. Logik in exportgif.go.

import (
	"image"
	"image/color"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	xdraw "golang.org/x/image/draw"
)

// Maße der Farbfelder in dp.
const (
	gifFeldDp     = 12
	gifFeldLuecke = 2
)

// verkleinertScharf ist verkleinert ohne Mischen (nächster Nachbar): Die Vorschau eines GIF zeigt nur Farben der
// Palette.
func verkleinertScharf(b image.Image) image.Image {
	g := b.Bounds().Size()
	f := min(1, float64(dtKleinMaxPx)/float64(max(g.X, g.Y, 1)))
	k := image.NewNRGBA(image.Rect(0, 0, max(1, int(float64(g.X)*f+0.5)), max(1, int(float64(g.Y)*f+0.5))))
	xdraw.NearestNeighbor.Scale(k, k.Bounds(), b, b.Bounds(), xdraw.Src, nil)
	return k
}

// gifFelderHoehe ist die Höhe der Farbfelder (ohne Überschrift) bei der Breite breite.
func (e *editor) gifFelderHoehe(gtx layout.Context, breite int) int {
	n := len(e.ex.gifFelder())
	if n == 0 {
		return gtx.Dp(gifFeldDp)
	}
	schritt := gtx.Dp(gifFeldDp + gifFeldLuecke)
	je := max(1, (breite+gtx.Dp(gifFeldLuecke))/schritt)
	return ((n+je-1)/je)*schritt - gtx.Dp(gifFeldLuecke)
}

// zeichneGifFelder zeichnet die Farbfelder in r (Tafelkoordinaten) und meldet das Zeigerziel an; ecke ist die Lage der
// Tafel im Fenster.
func (e *editor) zeichneGifFelder(gtx layout.Context, r image.Rectangle, ecke image.Point) {
	t := &e.ex
	felder := t.gifFelder()
	t.felderR = t.felderR[:0]
	seite, schritt := gtx.Dp(gifFeldDp), gtx.Dp(gifFeldDp+gifFeldLuecke)
	je := max(1, (r.Dx()+gtx.Dp(gifFeldLuecke))/schritt)
	t.feldJe = je
	for i, f := range felder {
		p := r.Min.Add(image.Pt((i%je)*schritt, (i/je)*schritt))
		q := image.Rectangle{Min: p, Max: p.Add(image.Pt(seite, seite))}
		t.felderR = append(t.felderR, q.Add(ecke))
		if f.durch {
			h := seite / 2
			paint.FillShape(gtx.Ops, schachHell, clip.Rect(q).Op())
			paint.FillShape(gtx.Ops, schachDunkel, clip.Rect(image.Rect(q.Min.X, q.Min.Y, q.Min.X+h, q.Min.Y+h)).Op())
			paint.FillShape(gtx.Ops, schachDunkel, clip.Rect(image.Rect(q.Min.X+h, q.Min.Y+h, q.Max.X, q.Max.Y)).Op())
		} else {
			paint.FillShape(gtx.Ops, f.farbe, clip.Rect(q).Op())
		}
		paint.FillShape(gtx.Ops, farbeLinie, clip.Stroke{Path: clip.Rect(q).Path(), Width: float32(gtx.Dp(1))}.Op())
		switch f.zustand {
		case feldFest: // orangener Rahmen und ein Punkt in der Ecke
			paint.FillShape(gtx.Ops, farbeAkzent, clip.Stroke{Path: clip.Rect(q.Inset(-gtx.Dp(1))).Path(), Width: float32(gtx.Dp(2))}.Op())
			d := max(2, seite/3)
			paint.FillShape(gtx.Ops, farbeAkzent, clip.Rect(image.Rect(q.Max.X-d, q.Min.Y, q.Max.X, q.Min.Y+d)).Op())
		case feldWeg: // Kreuz in Kontrastfarbe
			zeichneKreuz(gtx, q, seite/2, kontrast(f.farbe))
		}
		if t.ziel == ezPalette && i == t.feldFokus {
			t.roll.fokus = q // Tafelkoordinaten ohne Versatz: der Fokus rollt ins Bild (F-1543)
			paint.FillShape(gtx.Ops, farbeAkzent, clip.Stroke{Path: clip.Rect(q.Inset(-gtx.Dp(3))).Path(), Width: float32(gtx.Dp(2))}.Op())
		}
	}
	ha := clip.Rect(r).Push(gtx.Ops)
	pointer.CursorPointer.Add(gtx.Ops)
	event.Op(gtx.Ops, &t.paletteZ)
	ha.Pop()
}

// kontrast ist Schwarz oder Weiß, je nachdem, was auf c besser zu sehen ist.
func kontrast(c color.NRGBA) color.NRGBA {
	if int(c.R)*299+int(c.G)*587+int(c.B)*114 > 128*1000 {
		return color.NRGBA{A: 255}
	}
	return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
}

// gifZeigerAuswerten holt Klicks auf Farbfelder und in die Vorschau (Pipette) ab; p sind Fensterpixel.
func (e *editor) gifZeigerAuswerten(gtx layout.Context, ecke image.Point) {
	t := &e.ex
	for _, tag := range []event.Tag{&t.paletteZ, &t.bildZ} {
		for {
			ev, ok := gtx.Event(pointer.Filter{Target: tag, Kinds: pointer.Press})
			if !ok {
				break
			}
			pe, ok := ev.(pointer.Event)
			if !ok || pe.Kind != pointer.Press || !pe.Buttons.Contain(pointer.ButtonPrimary) {
				continue
			}
			p := image.Pt(int(pe.Position.X), int(pe.Position.Y)).Add(ecke)
			if tag == &t.bildZ {
				t.pipette(p)
				continue
			}
			for i, q := range t.felderR {
				if p.In(q) {
					t.fokusAuf(ezPalette)
					t.feldFokus = i
					t.schalteFeld(i)
					break
				}
			}
		}
	}
}

// bildZiel meldet die Vorschau als Ziel der Pipette an (nur bei GIF); b in Tafelkoordinaten.
func (e *editor) bildZiel(gtx layout.Context, b image.Rectangle) {
	ha := clip.Rect(b).Push(gtx.Ops)
	pointer.CursorCrosshair.Add(gtx.Ops)
	event.Op(gtx.Ops, &e.ex.bildZ)
	ha.Pop()
}
