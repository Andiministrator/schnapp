// SPDX-License-Identifier: GPL-3.0-or-later

package icons

import "math"

// Stempel (ADR-0052): eigene Zeichen auf dem Raster 24, gefüllte Vielecke wie die Symbole der Oberfläche, aber kräftiger
// (Strich 3,5), weil sie als Beschriftung im Bild stehen. Das Paket kennt keine Farben; die Standardfarben stehen in
// canvas.

// Plakette ist die Form hinter einem Stempelzeichen.
type Plakette uint8

const (
	PlaketteKreis   Plakette = iota // Kreis, der den Bereich füllt
	PlaketteDreieck                 // Dreieck mit der Spitze oben (WarnDreieck), Zeichen unverkleinert
)

// Stempelzeichen ist ein Stempel: Name (stabil, in Datei und tools.ini), Zeichen und Form der Plakette. Rand sind
// Teile, die nur ohne Plakette gezeichnet werden (der Rahmen der Warnung, der sonst die Plakette ist).
type Stempelzeichen struct {
	Name     string
	Zeichen  []Teil
	Rand     []Teil
	Plakette Plakette
}

// stempelStrich ist die Strichbreite der Stempelzeichen in Einheiten.
const stempelStrich = 3.5

// dickZug ist ein offener Linienzug der Breite stempelStrich als **ein** Vieleck: eckige Enden, Gehrung an den
// Gelenken. Überlappende Einzelstriche zählten an deckungsgleichen Kanten die Kantenglättung doppelt (F-1097).
func dickZug(p ...float64) Teil {
	n := len(p) / 2
	pt := func(i int) Punkt { return Punkt{p[2*i], p[2*i+1]} }
	h := stempelStrich / 2
	richtung := func(i int) Punkt { // Einheitsvektor der Strecke i → i+1
		a, b := pt(i), pt(i+1)
		l := math.Hypot(b.X-a.X, b.Y-a.Y)
		return Punkt{(b.X - a.X) / l, (b.Y - a.Y) / l}
	}
	// versatz liefert den Punkt am Gelenk i auf der Seite s (+1 links, −1 rechts der Laufrichtung), mit Gehrung.
	versatz := func(i int, s float64) Punkt {
		switch i {
		case 0:
			d := richtung(0)
			return Punkt{pt(0).X - d.X*h - s*d.Y*h, pt(0).Y - d.Y*h + s*d.X*h}
		case n - 1:
			d := richtung(n - 2)
			return Punkt{pt(i).X + d.X*h - s*d.Y*h, pt(i).Y + d.Y*h + s*d.X*h}
		}
		d1, d2 := richtung(i-1), richtung(i)
		n1 := Punkt{-d1.Y, d1.X}
		n2 := Punkt{-d2.Y, d2.X}
		m := Punkt{n1.X + n2.X, n1.Y + n2.Y}
		k := h / (m.X*n1.X + m.Y*n1.Y) // Gehrung: Abstand h von beiden versetzten Kanten
		return Punkt{pt(i).X + s*m.X*k, pt(i).Y + s*m.Y*k}
	}
	var links, rechts []Punkt
	for i := range n {
		links = append(links, versatz(i, 1))
		rechts = append(rechts, versatz(i, -1))
	}
	for i := len(rechts) - 1; i >= 0; i-- {
		links = append(links, rechts[i])
	}
	for i := range links {
		links[i] = Punkt{math.Round(links[i].X*1000) / 1000, math.Round(links[i].Y*1000) / 1000}
	}
	return Teil{Punkte: links}
}

// kreuzVieleck ist ein Kreuz aus zwei Balken der Breite stempelStrich um (cx, cy), halbe Länge l (mit Endkante), um
// winkel gedreht, als **ein** Zwölfeck (F-1097).
func kreuzVieleck(cx, cy, l, winkel float64) Teil {
	h := stempelStrich / 2
	lokal := []Punkt{{-h, -l}, {h, -l}, {h, -h}, {l, -h}, {l, h}, {h, h}, {h, l}, {-h, l}, {-h, h}, {-l, h}, {-l, -h}, {-h, -h}}
	c, s := math.Cos(winkel), math.Sin(winkel)
	var pt []Punkt
	for _, q := range lokal {
		pt = append(pt, Punkt{math.Round((cx+q.X*c-q.Y*s)*1000) / 1000, math.Round((cy+q.X*s+q.Y*c)*1000) / 1000})
	}
	return Teil{Punkte: pt}
}

// stern ist ein fünfzackiger Stern um (cx, cy) mit Außenradius ra und Innenradius ri, eine Zacke oben.
func stern(cx, cy, ra, ri float64) Teil {
	var p []float64
	for i := range 10 {
		r := ra
		if i%2 == 1 {
			r = ri
		}
		w := -math.Pi/2 + float64(i)*math.Pi/5
		p = append(p, math.Round((cx+r*math.Cos(w))*100)/100, math.Round((cy+r*math.Sin(w))*100)/100)
	}
	return vieleck(p...)
}

// WarnDreieck ist das Dreieck der Warnung: Plakette mit Plakette und Rahmen ohne sie. Mit dieser Plakette steht das
// Zeichen unverkleinert (das „!“ liegt schon im Inneren des Dreiecks).
var WarnDreieck = [3]Punkt{{12, 1.5}, {23, 21}, {1, 21}}

// dreieckRing ist der Rahmen des Dreiecks d mit der Breite b: drei Trapeze zwischen d und dem um b nach innen
// versetzten Dreieck (Streckung um den Inkreismittelpunkt).
func dreieckRing(d [3]Punkt, b float64) []Teil {
	seite := func(p, q Punkt) float64 { return math.Hypot(q.X-p.X, q.Y-p.Y) }
	la, lb, lc := seite(d[1], d[2]), seite(d[2], d[0]), seite(d[0], d[1])
	u := la + lb + lc
	m := Punkt{(la*d[0].X + lb*d[1].X + lc*d[2].X) / u, (la*d[0].Y + lb*d[1].Y + lc*d[2].Y) / u}
	flaecheD := math.Abs((d[1].X-d[0].X)*(d[2].Y-d[0].Y)-(d[2].X-d[0].X)*(d[1].Y-d[0].Y)) / 2
	k := (flaecheD/(u/2) - b) / (flaecheD / (u / 2))
	var innen [3]Punkt
	for i, p := range d {
		innen[i] = Punkt{math.Round((m.X+(p.X-m.X)*k)*100) / 100, math.Round((m.Y+(p.Y-m.Y)*k)*100) / 100}
	}
	var t []Teil
	for i := range 3 {
		j := (i + 1) % 3
		t = append(t, Teil{Punkte: []Punkt{d[i], d[j], innen[j], innen[i]}})
	}
	return t
}

// Stempel sind alle Stempelzeichen in der Reihenfolge der Leiste.
var Stempel = []Stempelzeichen{
	{Name: "check", Zeichen: teile(dickZug(4, 12.5, 9.5, 18, 20, 6.5))},
	{Name: "cross", Zeichen: teile(kreuzVieleck(12, 12, 6*math.Sqrt2+stempelStrich/2, math.Pi/4))},
	{Name: "warning", Zeichen: teile(flaeche(10.7, 10.3, 2.6, 4.7), flaeche(10.7, 15.6, 2.6, 2.2)),
		Rand: dreieckRing(WarnDreieck, 3), Plakette: PlaketteDreieck},
	{Name: "info", Zeichen: teile(flaeche(10.25, 4, 3.5, 3.5), flaeche(10.25, 9.5, 3.5, 10.5))},
	{Name: "question", Zeichen: teile(dickZug(7, 7.5, 7, 4, 17, 4, 17, 11, 12, 11, 12, 15),
		flaeche(10.25, 17.5, 3.5, 3.5))},
	{Name: "exclamation", Zeichen: teile(flaeche(10.25, 3.5, 3.5, 11.5), flaeche(10.25, 17, 3.5, 3.5))},
	{Name: "star", Zeichen: teile(stern(12, 12.8, 10, 4.2))},
	{Name: "plus", Zeichen: teile(kreuzVieleck(12, 12, 8, 0))},
	{Name: "minus", Zeichen: teile(flaeche(4, 10.25, 16, 3.5))},
	{Name: "heart", Zeichen: teile(vieleck(12, 21, 3, 12, 3, 7, 6.5, 3.5, 9.5, 3.5, 12, 6, 14.5, 3.5, 17.5, 3.5, 21, 7,
		21, 12))},
	{Name: "idea", Zeichen: teile(vieleck(8.5, 2.5, 15.5, 2.5, 19, 6, 19, 10.5, 15.5, 14.5, 8.5, 14.5, 5, 10.5, 5, 6),
		flaeche(8.5, 16, 7, 2), flaeche(9.5, 19.5, 5, 2))},
	{Name: "flag", Zeichen: teile(flaeche(4.5, 2.5, 3, 19), vieleck(7.5, 3, 20, 3, 16.5, 8, 20, 13, 7.5, 13))},
}

// StempelNach liefert das Zeichen zum Namen; ok ist false für einen unbekannten Namen (dann das Zeichen „question“,
// ADR-0052 Punkt 3).
func StempelNach(name string) (Stempelzeichen, bool) {
	for _, s := range Stempel {
		if s.Name == name {
			return s, true
		}
	}
	for _, s := range Stempel {
		if s.Name == "question" {
			return s, false
		}
	}
	return Stempelzeichen{}, false
}

// StempelWerkzeug ist das Symbol des Werkzeugs: ein Stempel mit Griff, Fuß und Abdruck in Akzentfarbe.
var StempelWerkzeug = Symbol{"stamp", teile(flaeche(9.5, 2, 5, 8), flaeche(5, 10, 14, 3), flaeche(3, 13, 18, 4),
	akzent(flaeche(3, 19.5, 18, 2.5)))}
