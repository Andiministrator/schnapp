// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/render"
)

// Vorschau der Bildeffekte auf der Leinwand (ADR-0060 Punkt 9): Rahmen und Schatten als ein Bild des Renderers
// (render.Effektrand) unter der Ansicht, die Ansicht samt Objekten an der inneren Kontur abgeschnitten. Beim
// Zuschneiden (Vollansicht) zeigt der Editor keine Effekte.

// effektVorschau merkt das Bild von Rahmen und Schatten bis zur nächsten Änderung von Ansichtsgröße oder Effekten.
type effektVorschau struct {
	schluessel effektSchluessel
	gebaut     bool
	da         bool          // es gibt Rahmen oder Schatten
	bild       paint.ImageOp // Rahmen und Schatten, Fläche ab (0, 0)
	ort        image.Point   // Lage des Bilds in Ansichtskoordinaten (oben links des Effektrahmens)
	innen      int           // Radius der inneren Kontur, 0 = eckig
	// bretter: Schachbrett unter der ganzen Effektfläche, damit Schatten und runde Ecken auf dem dunklen Grund zu sehen
	// sind (durchsichtig wie ein durchsichtiger Rand, ADR-0059 Punkt 4).
	bretter []randBrett
	// Große Flächen rechnet eine Goroutine (ADR-0060 Nachtrag 3, F-1240); bis ihr Bild da ist, fehlen Rahmen und
	// Schatten. Jede Rechnung hat ihren eigenen gepufferten Kanal: Eine überholte legt ihr Bild dort ab und endet, niemand
	// wartet auf sie, und sie verdrängt keine neuere Antwort.
	antwort chan *image.NRGBA
}

// effektSchluessel ist alles, wovon das Bild abhängt: Größe der Ansicht, Effekte und ob gerade zugeschnitten wird.
type effektSchluessel struct {
	groesse   image.Point
	effekte   document.Bildeffekte
	zuschnitt bool
}

// effektSofort ist die größte Effektfläche (Pixel), deren Vorschau der Editor im Bild rechnet; darüber rechnet eine
// Goroutine (gemessen: 1920×1080 mit den Voreinstellungen rund 7 ms, ADR-0060 Nachtrag 3).
var effektSofort = 4 << 20

// effektRechnen ist die Rechnung der Vorschau (für Tests austauschbar).
var effektRechnen = render.Effektrand

// effektPruefen baut die Vorschau neu, wenn sich ihr Schlüssel geändert hat, und holt das Bild einer Rechnung im
// Hintergrund ab (ohne Gio-Kontext, damit ein Test sie fährt).
func (e *editor) effektPruefen() {
	k := effektSchluessel{groesse: e.s.D.Groesse(), effekte: e.s.D.Bildeffekte(),
		zuschnitt: e.s.Werkzeug == canvas.WerkzeugZuschneiden}
	if e.effekt.gebaut && e.effekt.schluessel == k {
		e.effektAbholen()
		return
	}
	e.effekt = effektVorschau{schluessel: k, gebaut: true}
	if k.zuschnitt || k.effekte.Leer() {
		return
	}
	_, e.effekt.innen = document.EckRadien(k.groesse, k.effekte)
	r := document.EffektRahmenVon(k.groesse, k.effekte)
	e.effekt.bretter = randBretter([]image.Rectangle{r}, r)
	if !k.effekte.MitRahmen() && !k.effekte.Schatten.Sichtbar() {
		return
	}
	if r.Dx()*r.Dy() <= effektSofort {
		e.effektSetze(effektRechnen(k.groesse, k.effekte))
		return
	}
	ch, wecker, rechne := make(chan *image.NRGBA, 1), e.wecker, effektRechnen
	e.effekt.antwort = ch
	go func() {
		ch <- rechne(k.groesse, k.effekte)
		if wecker != nil {
			wecker.Anfordern()
		}
	}()
}

// effektAbholen nimmt das Bild der laufenden Rechnung im Hintergrund an; liefert, ob eines da war.
func (e *editor) effektAbholen() bool {
	if e.effekt.antwort == nil {
		return false
	}
	select {
	case b := <-e.effekt.antwort:
		e.effekt.antwort = nil
		e.effektSetze(b)
		return true
	default:
		return false
	}
}

// effektSetze übernimmt das Bild von Rahmen und Schatten in die Vorschau.
func (e *editor) effektSetze(b *image.NRGBA) {
	if b == nil {
		return
	}
	e.effekt.ort = b.Rect.Min
	b.Rect = b.Rect.Sub(b.Rect.Min)
	e.effekt.bild = paint.NewImageOp(b)
	e.effekt.da = true
}

// zeichneEffektrand malt Rahmen und Schatten (in Ansichtskoordinaten, also innerhalb der Abbildung der Leinwand) und
// öffnet den Ausschnitt der inneren Kontur; der Aufrufer schließt ihn mit dem zurückgegebenen Ende, nachdem Ansicht und
// Objekte gezeichnet sind.
func (e *editor) zeichneEffektrand(gtx layout.Context, filter paint.ImageFilter) (ende func()) {
	for _, rb := range e.effekt.bretter {
		rb.male(gtx.Ops)
	}
	if v := e.effekt; v.da {
		o := op.Offset(v.ort).Push(gtx.Ops)
		b := v.bild
		b.Filter = filter
		b.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		o.Pop()
	}
	if e.effekt.innen <= 0 {
		return func() {}
	}
	k := clip.UniformRRect(image.Rectangle{Max: e.s.D.Groesse()}, e.effekt.innen).Push(gtx.Ops)
	return k.Pop
}
