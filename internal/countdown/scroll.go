// SPDX-License-Identifier: GPL-3.0-or-later

package countdown

import (
	"image"
	"math"
	"time"

	"github.com/Andiministrator/schnapp/internal/wlwire"
)

// Größen der Scroll-Plakette in logischen Pixeln, die größte zuerst: Fehlt außerhalb des Bereichs der Platz, wird sie
// kleiner (ADR-0073 Punkt 7). KleinsteDp trägt fünf Ziffern (32 768) noch lesbar.
const (
	MittlereDp = 96
	KleinsteDp = 64
)

// scrollSeiten sind die Größen, die LageScroll der Reihe nach versucht.
var scrollSeiten = []int{PlaketteDp, MittlereDp, KleinsteDp}

// mindestAbstandDp ist der kleinste Abstand der Scroll-Plakette vom Bereich: Bei gebrochener Skala rundet der
// Compositor die Lage auf physische Pixel, ein Pixel der Plakette darf dabei nicht in den Bereich fallen.
const mindestAbstandDp = 2

// maxJeAbruf begrenzt die Ereignisse, die Beendet auf einmal abholt (Beendet blockiert nicht, auch wenn der
// Compositor ohne Pause sendet).
const maxJeAbruf = 256

// ScrollLage ist der Platz der Scroll-Plakette in logischen Pixeln des Ausgangs.
type ScrollLage struct {
	Plakette image.Rectangle // quadratisch
	// Ueberlappt: Es gab keinen Platz außerhalb des Bereichs (samt mindestAbstandDp); die Plakette steht dann in der
	// kleinsten Größe in der Ecke mit dem geringsten Überlapp und muss vor jeder Aufnahme verborgen werden.
	Ueberlappt bool
}

// LageScroll sucht der Plakette einen Platz außerhalb des Bereichs (physische Pixel, mit skala in logische des Ausgangs
// der Größe ausgang umgerechnet, wie Lage): je Größe (PlaketteDp, MittlereDp, KleinsteDp) zuerst mit NebenDp Abstand,
// dann mit mindestAbstandDp, je rechts, links, unter, über dem Bereich, an seiner Mitte ausgerichtet und an den Ausgang
// geklemmt. Eine Ecke des Ausgangs außerhalb des Bereichs ist darin enthalten: Alles außerhalb eines Rechtecks liegt
// ganz links, rechts, darüber oder darunter, und die Klemme schiebt die Plakette dort bis in die Ecke. Passt nichts
// (Bereich fast so groß wie der Ausgang), steht die kleinste Plakette in der Ecke mit dem geringsten Überlapp (unten
// rechts, unten links, oben rechts, oben links bei Gleichstand) und Ueberlappt ist gesetzt. Ohne Bereich gilt der ganze
// Ausgang als Bereich.
func LageScroll(bereich image.Rectangle, skala float64, ausgang image.Point) ScrollLage {
	voll := image.Rectangle{Max: ausgang}
	lb := voll
	if !bereich.Empty() && skala > 0 {
		lb = image.Rect(
			int(math.Floor(float64(bereich.Min.X)/skala)), int(math.Floor(float64(bereich.Min.Y)/skala)),
			int(math.Ceil(float64(bereich.Max.X)/skala)), int(math.Ceil(float64(bereich.Max.Y)/skala)),
		)
	}
	klemme := func(a, lo, hi int) int { return max(lo, min(a, hi)) }
	mitte := image.Pt((lb.Min.X+lb.Max.X)/2, (lb.Min.Y+lb.Max.Y)/2)
	for _, s := range scrollSeiten {
		x := klemme(mitte.X-s/2, voll.Min.X, voll.Max.X-s)
		y := klemme(mitte.Y-s/2, voll.Min.Y, voll.Max.Y-s)
		for _, g := range []int{NebenDp, mindestAbstandDp} {
			for _, p := range []image.Point{
				{lb.Max.X + g, y},     // rechts
				{lb.Min.X - g - s, y}, // links
				{x, lb.Max.Y + g},     // darunter
				{x, lb.Min.Y - g - s}, // darüber
			} {
				// Jeder Platz liegt nach Bauart g außerhalb des Bereichs; zu prüfen bleibt nur, ob er im Ausgang liegt.
				q := image.Rectangle{Min: p, Max: p.Add(image.Pt(s, s))}
				if q.In(voll) {
					return ScrollLage{Plakette: q}
				}
			}
		}
	}
	s := KleinsteDp
	sperr := lb.Inset(-mindestAbstandDp)
	var best image.Rectangle
	bestUeber := -1
	for _, p := range []image.Point{
		{voll.Max.X - s, voll.Max.Y - s}, // unten rechts
		{voll.Min.X, voll.Max.Y - s},     // unten links
		{voll.Max.X - s, voll.Min.Y},     // oben rechts
		{voll.Min.X, voll.Min.Y},         // oben links
	} {
		q := image.Rectangle{Min: p, Max: p.Add(image.Pt(s, s))}
		u := q.Intersect(sperr)
		ueber := u.Dx() * u.Dy()
		if bestUeber < 0 || ueber < bestUeber {
			best, bestUeber = q, ueber
		}
	}
	return ScrollLage{Plakette: best, Ueberlappt: bestUeber > 0}
}

// ZeigeScroll baut die Plakette der Scroll-Aufnahme über dem Ziel auf (ADR-0073 Punkte 5 und 7): Sie zeigt die
// bisherige Höhe in Pixeln (Hoehe), steht immer außerhalb von z.Bereich (LageScroll), hat keinen Rahmen und nimmt die
// Tastatur exklusiv, damit Esc ankommt. Ein Klick auf die Plakette oder Esc beendet (Beendet). Findet sie keinen Platz
// außerhalb, meldet Ueberlappt true; dann verbirgt der Aufrufer sie vor jeder Aufnahme (Verbirg) und zeigt sie danach
// wieder (Zeig). Ein Fehler heißt: nichts ist zu sehen.
func ZeigeScroll(z Ziel, opt Optionen) (*Anzeige, error) {
	v, err := verbinde()
	if err != nil {
		return nil, err
	}
	a := &Anzeige{v: v, reduziert: opt.Reduziert, diagnose: opt.Diagnose, scroll: true, selbst: opt.Selbst}
	if a.diagnose == nil {
		a.diagnose = func(string, ...any) {}
	}
	if err := a.aufbauen(z, 0); err != nil {
		a.Close()
		return nil, err
	}
	return a, nil
}

// Ueberlappt meldet, dass die Plakette den Bereich überdeckt (ScrollLage.Ueberlappt): vor jeder Aufnahme Verbirg,
// danach Zeig.
func (a *Anzeige) Ueberlappt() bool { return a.ueberlappt }

// Hoehe zeigt px als bisherige Höhe. Ist gerade kein Puffer frei (der Compositor hält beide), holt Beendet das Bild
// nach, sobald er einen freigibt; während die Plakette verborgen ist, zeichnet erst Zeig.
func (a *Anzeige) Hoehe(px int) {
	a.hoehe = px
	a.nachziehen()
}

// nachziehen zeichnet die gemeldete Höhe, wenn sie noch nicht zu sehen ist und ein Puffer frei ist.
func (a *Anzeige) nachziehen() {
	if a.weg || a.verborgen || a.hoehe == a.gezeigt || !a.pufferFrei() {
		return
	}
	gezeichnet, err := a.zeichneBild(a.scrollBild(a.hoehe))
	if err != nil {
		a.verloren(err)
		return
	}
	if gezeichnet {
		a.gezeigt = a.hoehe
	}
}

func (a *Anzeige) pufferFrei() bool { return a.puffer[0].frei || a.puffer[1].frei }

// Beendet holt die anstehenden Ereignisse ab, ohne zu warten, und meldet, ob die Plakette angeklickt oder Esc gedrückt
// wurde; danach bleibt es true. Geht die Verbindung verloren, bleibt es bei false (der Aufrufer bricht über seinen
// Kontext ab).
func (a *Anzeige) Beendet() bool {
abholen:
	for i := 0; i < maxJeAbruf && !a.weg; i++ {
		select {
		case e := <-a.ein:
			if err := a.ereignis(e); err != nil {
				a.verloren(err)
			}
		case err := <-a.tot:
			a.verloren(err)
		default:
			break abholen
		}
	}
	a.nachziehen()
	return a.klick || a.esc
}

// Zeig macht die mit Verbirg durchsichtig gewordene Scroll-Plakette wieder sichtbar und klickbar (nur ZeigeScroll;
// beim Countdown ohne Wirkung): Eingaberegion wieder die ganze Fläche, die aktuelle Höhe neu gezeichnet oder, ist kein
// Puffer frei, das zuletzt gezeichnete Bild wieder angehängt (Beendet holt die neue Höhe dann nach).
func (a *Anzeige) Zeig() {
	if !a.scroll || !a.verborgen {
		return
	}
	a.verborgen = false
	if a.weg {
		return
	}
	n := func() *wlwire.Nachricht { return new(wlwire.Nachricht) }
	err := a.mitFrist(time.Second, func() error {
		if err := a.v.Sende(a.plakette.surface, opSurfaceSetInputRegion, n().U32(0)); err != nil { // null: alles
			return err
		}
		if a.ganzzahlig > 0 { // Verbirg setzte die Skala für den 1×1-Puffer auf 1
			if err := a.v.Sende(a.plakette.surface, opSurfaceSetBufferScale, n().U32(uint32(a.ganzzahlig))); err != nil {
				return err
			}
		}
		if a.pufferFrei() {
			return nil
		}
		return a.zeige(a.plakette.surface, a.puffer[a.letzter].id, image.Pt(a.seite, a.seite), 0)
	})
	if err != nil {
		a.verloren(err)
		return
	}
	if a.pufferFrei() {
		a.gezeigt = -1 // erzwingt das Neuzeichnen
		a.nachziehen()
	}
}

// ScrollPlakette zeichnet die Plakette der Scroll-Aufnahme in seite × seite physischen Pixeln (vormultipliziert): Grund
// wie beim Countdown, ohne Ring; die Höhe px in den Ziffern des Countdowns (so klein, dass auch fünf und mehr Stellen
// hineinpassen) und darunter ein Pfeil nach unten in orange-500 (es rollt).
func ScrollPlakette(seite, px int) *image.RGBA {
	img, p, mx := scrollGrund(seite, px)
	hw := math.Max(0.75, p*0.022)
	y0, y1, w := p*0.62, p*0.80, p*0.07
	pfeil := strich([]punkt{{mx, y0}, {mx, y1}}, hw)
	pfeil = append(pfeil, strich([]punkt{{mx - w, y1 - w}, {mx, y1}, {mx + w, y1 - w}}, hw)...)
	fuelle(img, orange500, pfeil...)
	return img
}

// ScrollPlaketteSelbst ist die Plakette, wenn der Nutzer selbst rollt (ADR-0073 Punkt 3, Nachtrag 6): wie
// ScrollPlakette, statt des Pfeils eine Maus mit Rad in orange-500 — „du rollst“.
func ScrollPlaketteSelbst(seite, px int) *image.RGBA {
	img, p, mx := scrollGrund(seite, px)
	hw := math.Max(0.75, p*0.018)
	b, y0, y1 := p*0.075, p*0.58, p*0.86 // halbe Breite, oben, unten des Körpers
	r := b * 0.9                         // Rundung oben und unten
	koerper := []punkt{{mx - b, y0 + r}, {mx - b*0.6, y0 + r*0.2}, {mx, y0}, {mx + b*0.6, y0 + r*0.2}, {mx + b, y0 + r},
		{mx + b, y1 - r}, {mx + b*0.6, y1 - r*0.2}, {mx, y1}, {mx - b*0.6, y1 - r*0.2}, {mx - b, y1 - r}, {mx - b, y0 + r}}
	maus := strich(koerper, hw)
	maus = append(maus, strich([]punkt{{mx, y0 + p*0.04}, {mx, y0 + p*0.09}}, hw*1.4)...) // Rad
	fuelle(img, orange500, maus...)
	return img
}

// scrollGrund zeichnet Grund und Ziffern der Scroll-Plakette; p ist die Seite als Kommazahl, mx die Mitte.
func scrollGrund(seite, px int) (img *image.RGBA, p, mx float64) {
	img = image.NewRGBA(image.Rect(0, 0, seite, seite))
	p = float64(seite)
	rand := math.Max(1, math.Round(p/PlaketteDp))
	radius := p * 0.07
	fuelle(img, grau700, rundesRechteck(0, 0, p, p, radius))
	fuelle(img, grau900, rundesRechteck(rand, rand, p-rand, p-rand, math.Max(0, radius-rand)))

	zuege, breite := setzeZiffern(ziffernVon(px))
	u := math.Min(p*0.24/zifferHoehe, p*0.74/breite)
	mx = p / 2
	ox, oy := mx-breite*u/2, p*0.40-zifferHoehe*u/2
	var pfade [][]punkt
	for _, z := range zuege {
		v := make([]punkt, len(z))
		for i, q := range z {
			v[i] = punkt{ox + q.x*u, oy + q.y*u}
		}
		pfade = append(pfade, strich(v, zifferStrich*u/2)...)
	}
	fuelle(img, grau100, pfade...)
	return img, p, mx
}

// scrollBild ist die Plakette mit Höhe px in der Art dieser Anzeige (Pfeil oder Maus).
func (a *Anzeige) scrollBild(px int) *image.RGBA {
	if a.selbst {
		return ScrollPlaketteSelbst(a.seite, px)
	}
	return ScrollPlakette(a.seite, px)
}
