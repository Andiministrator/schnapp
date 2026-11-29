// SPDX-License-Identifier: GPL-3.0-or-later

package document

// Formen der Lupe (ADR-0050): Rechteck, abgerundet, Ellipse — für Quelle und Ziel gleich. Die Rahmen sind Kästen
// derselben Form ohne Füllung (Rahmen), der Inhalt zeigt nur Zielpixel in der Form (ZielEnthaelt, LupenQuelle.Abtasten),
// die Linie endet am Rand der Form (Linie).

import "math"

// Lupenform ist die Form beider Rechtecke einer Lupe.
type Lupenform uint8

const (
	LupeRechteck   Lupenform = iota // eckig wie bisher (Nullwert)
	LupeAbgerundet                  // Ecken mit dem Radius LupenRundung · kürzere Seite
	LupeEllipse                     // eingeschriebene Ellipse wie beim Kasten (ADR-0047)
)

// Lupenformen ist die Reihenfolge der Bedienung.
var Lupenformen = []Lupenform{LupeRechteck, LupeAbgerundet, LupeEllipse}

// lupenformNamen sind die Namen in Datei und tools.ini (englisch wie s:strichart).
var lupenformNamen = [...]string{"rectangle", "rounded", "ellipse"}

// Name ist der Name der Form in Datei und tools.ini; eine unbekannte Form heißt „rectangle“.
func (f Lupenform) Name() string {
	if int(f) < len(lupenformNamen) {
		return lupenformNamen[f]
	}
	return lupenformNamen[0]
}

// LupenformAus liefert die Form zum Namen s.
func LupenformAus(s string) (Lupenform, bool) {
	for i, n := range lupenformNamen {
		if n == s {
			return Lupenform(i), true
		}
	}
	return LupeRechteck, false
}

// LupenRundung ist der Eckradius der abgerundeten Lupe als Anteil der kürzeren Seite jedes Rechtecks (ADR-0050 Punkt 2):
// Quelle und Ziel bleiben so bei gleicher Vergrößerung ähnliche Figuren.
const LupenRundung = 0.2

// lupenEckradius ist der wirksame Eckradius der abgerundeten Form im Rechteck r (WirksamerEckradius).
func lupenEckradius(r Rechteck) float64 {
	return WirksamerEckradius(LupenRundung*math.Min(r.Breite(), r.Hoehe()), r.Breite(), r.Hoehe())
}

// RahmenEckig meldet, ob der Rahmen um r eckig gezeichnet wird: beim Rechteck und bei einer abgerundeten Form, deren
// Radius unter einem halben Pixel wegfällt (WirksamerEckradius, Kritik #322 K-2). Renderer, Editor und SVG-Export
// nehmen dann den eckigen Weg der Lupe, nicht den des Kastens, der im Editor auf ganze Pixel rundet.
func (l Lupe) RahmenEckig(r Rechteck) bool {
	return l.Form == LupeRechteck || l.Form == LupeAbgerundet && lupenEckradius(r) == 0
}

// Rahmen ist der Rahmen um r (Quelle oder Ziel) als Kasten derselben Form ohne Füllung (ADR-0050 Punkt 3): Renderer,
// Editor und SVG-Export zeichnen ihn über den Weg des Kastens.
func (l Lupe) Rahmen(r Rechteck) Kasten {
	k := Kasten{Bereich: r, Strich: l.Strich}
	switch l.Form {
	case LupeAbgerundet:
		k.Eckradius = lupenEckradius(r)
	case LupeEllipse:
		k.Form = FormEllipse
	}
	return k
}

// formEnthaelt meldet, ob p in der Form f im Rechteck r liegt (Rand eingeschlossen).
func formEnthaelt(f Lupenform, r Rechteck, p Punkt) bool {
	if !(p.X >= r.Min.X && p.X <= r.Max.X && p.Y >= r.Min.Y && p.Y <= r.Max.Y) {
		return false
	}
	switch f {
	case LupeEllipse:
		return EllipseEnthaelt(r, p)
	case LupeAbgerundet:
		rad := lupenEckradius(r)
		if rad == 0 {
			return true
		}
		hb, hh := r.Breite()/2, r.Hoehe()/2
		dx := math.Max(math.Abs(p.X-(r.Min.X+hb))-(hb-rad), 0)
		dy := math.Max(math.Abs(p.Y-(r.Min.Y+hh))-(hh-rad), 0)
		return dx*dx+dy*dy <= rad*rad
	}
	return true
}

// ZielEnthaelt meldet, ob p (Original) in der Form des Ziels liegt: Nur solche Zielpixel zeigen Inhalt (ADR-0050 Punkt 4).
func (l Lupe) ZielEnthaelt(p Punkt) bool { return formEnthaelt(l.Form, l.Ziel, p) }

// austritt ist der Anteil von d, nach dem die Strecke vom Mittelpunkt von r in Richtung d den Rand der Form f in r
// verlässt (ADR-0050 Punkt 5). d ist nicht null.
func austritt(f Lupenform, r Rechteck, d Punkt) float64 {
	hb, hh := r.Breite()/2, r.Hoehe()/2
	if f == LupeEllipse && hb > 0 && hh > 0 {
		return 1 / math.Hypot(d.X/hb, d.Y/hh)
	}
	t := math.Inf(1)
	if d.X != 0 {
		t = math.Min(t, hb/math.Abs(d.X))
	}
	if d.Y != 0 {
		t = math.Min(t, hh/math.Abs(d.Y))
	}
	if f != LupeAbgerundet {
		return t
	}
	rad := lupenEckradius(r)
	px, py := math.Abs(d.X*t), math.Abs(d.Y*t)
	if rad == 0 || px <= hb-rad || py <= hh-rad {
		return t // auf einer geraden Seite
	}
	// In der Ecke: Schnitt mit dem Viertelkreis um c (größere Lösung von |t·d − c|² = rad²).
	c := Pt(math.Copysign(hb-rad, d.X), math.Copysign(hh-rad, d.Y))
	a := d.X*d.X + d.Y*d.Y
	b := -2 * (d.X*c.X + d.Y*c.Y)
	cc := c.X*c.X + c.Y*c.Y - rad*rad
	disk := b*b - 4*a*cc
	if disk < 0 {
		return t
	}
	return (-b + math.Sqrt(disk)) / (2 * a)
}
