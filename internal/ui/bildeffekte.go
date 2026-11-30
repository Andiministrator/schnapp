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
	da         bool             // bild wird gezeigt
	hat        bool             // bild ist gesetzt (auch wenn es gerade nicht gezeigt wird, etwa beim Zuschneiden)
	bild       paint.ImageOp    // Rahmen und Schatten, Fläche ab (0, 0)
	ort        image.Point      // Lage des Bilds in Ansichtskoordinaten (oben links des Effektrahmens)
	fuer       effektSchluessel // Schlüssel, zu dem bild gehört
	innen      int              // Radius der inneren Kontur, 0 = eckig
	// bretter: Schachbrett unter der ganzen Effektfläche, damit Schatten und runde Ecken auf dem dunklen Grund zu sehen
	// sind (durchsichtig wie ein durchsichtiger Rand, ADR-0059 Punkt 4).
	bretter []randBrett
	// Große Flächen rechnet eine Goroutine (ADR-0060 Nachtrag 3, F-1240), höchstens eine zugleich (F-1253): Ändert sich
	// der Schlüssel, während sie läuft, startet beim Abholen ihres (überholten) Bilds die Rechnung des dann aktuellen
	// Schlüssels — Zwischenstände eines schnellen Wechsels werden nie gerechnet. Bis das neue Bild da ist, bleibt das
	// alte stehen, solange die Ansicht gleich groß ist.
	antwort chan effektAntwort
}

// effektSchluessel ist alles, wovon das Bild abhängt: Größe der Ansicht, Effekte und ob gerade zugeschnitten wird.
type effektSchluessel struct {
	groesse   image.Point
	effekte   document.Bildeffekte
	zuschnitt bool
}

// effektAntwort ist das Bild einer Rechnung im Hintergrund mit dem Schlüssel, für den sie lief.
type effektAntwort struct {
	schluessel effektSchluessel
	bild       *image.NRGBA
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
	alt := e.effekt
	e.effekt = effektVorschau{schluessel: k, gebaut: true, antwort: alt.antwort}
	// Das Bild wandert nur mit, wenn es wieder gezeigt werden kann: gleiche Größe der Ansicht und ein Schlüssel mit Rahmen
	// oder Schatten bzw. beim Zuschneiden (V-2, Verify 72db1250); sonst gibt es den Speicher frei.
	if alt.hat && alt.fuer.groesse == k.groesse &&
		(k.zuschnitt || k.effekte.MitRahmen() || k.effekte.Schatten.Sichtbar()) {
		e.effekt.hat, e.effekt.bild, e.effekt.ort, e.effekt.fuer = true, alt.bild, alt.ort, alt.fuer
	}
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
		e.effektSetze(effektRechnen(k.groesse, k.effekte), k)
		return
	}
	// Das zuletzt gerechnete Bild bleibt bis zum neuen stehen (F-1253; mitgenommen nur bei gleicher Größe, siehe oben);
	// gehört es schon zu diesem Schlüssel, ist nichts zu rechnen (V-1, Verify 72db1250).
	e.effekt.da = e.effekt.hat
	if e.effekt.hat && e.effekt.fuer == k {
		return
	}
	e.effektStarten()
}

// effektImHintergrund meldet, ob der aktuelle Schlüssel ein Bild aus dem Hintergrund braucht, das noch fehlt.
func (e *editor) effektImHintergrund() bool {
	k := e.effekt.schluessel
	if k.zuschnitt || (!k.effekte.MitRahmen() && !k.effekte.Schatten.Sichtbar()) {
		return false
	}
	r := document.EffektRahmenVon(k.groesse, k.effekte)
	return r.Dx()*r.Dy() > effektSofort && !(e.effekt.hat && e.effekt.fuer == k)
}

// effektStarten startet die Rechnung des aktuellen Schlüssels, wenn keine läuft; sonst kommt sie nach deren Ende dran.
func (e *editor) effektStarten() {
	if e.effekt.antwort != nil {
		return
	}
	k := e.effekt.schluessel
	ch, wecker, rechne := make(chan effektAntwort, 1), e.wecker, effektRechnen
	e.effekt.antwort = ch
	go func() {
		ch <- effektAntwort{schluessel: k, bild: rechne(k.groesse, k.effekte)}
		if wecker != nil {
			wecker.Anfordern()
		}
	}()
}

// effektAbholen nimmt das Bild der laufenden Rechnung im Hintergrund an; liefert, ob eines übernommen wurde. Ein
// überholtes Bild verwirft es und startet die Rechnung des aktuellen Schlüssels, wenn er eine braucht.
func (e *editor) effektAbholen() bool {
	if e.effekt.antwort == nil {
		return false
	}
	select {
	case a := <-e.effekt.antwort:
		e.effekt.antwort = nil
		if a.schluessel == e.effekt.schluessel {
			e.effektSetze(a.bild, a.schluessel)
			return true
		}
		// Beim Zuschneiden zeigt die Vorschau nichts; ein Bild zum selben Schlüssel ohne Zuschneiden bleibt aber für danach
		// (F-1268, Verify 85018d14 V-1), statt verworfen und neu gerechnet zu werden.
		if ohne := e.effekt.schluessel; ohne.zuschnitt {
			ohne.zuschnitt = false
			if a.schluessel == ohne {
				e.effektSetze(a.bild, a.schluessel)
				e.effekt.da = false
				return true
			}
		}
		if e.effektImHintergrund() {
			e.effektStarten()
		}
		return false
	default:
		return false
	}
}

// effektSetze übernimmt das Bild von Rahmen und Schatten zum Schlüssel k in die Vorschau.
func (e *editor) effektSetze(b *image.NRGBA, k effektSchluessel) {
	if b == nil {
		return
	}
	e.effekt.ort = b.Rect.Min
	b.Rect = b.Rect.Sub(b.Rect.Min)
	e.effekt.bild = paint.NewImageOp(b)
	e.effekt.da, e.effekt.hat = true, true
	e.effekt.fuer = k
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
