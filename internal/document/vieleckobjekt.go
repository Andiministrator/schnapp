// SPDX-License-Identifier: GPL-3.0-or-later

package document

// Objekt Vieleck (ADR-0065, Karte #437): eine geschlossene Form aus Ecken mit Füllung und eckigem Strich. Die Rechnung
// für Fläche und Treffer teilt es mit den Bereichen in Form (vieleck.go: Windungszahl); den Strich zerlegt der Renderer
// (render.ZerlegeVieleck) mit der Gehrung, die VieleckGehrung hier festlegt, damit Grenzen und Zeichnen übereinstimmen.

import (
	"fmt"
	"image/color"
	"math"
	"slices"
)

// MaxVieleckEcken begrenzt die Ecken eines Vielecks (ADR-0065 Punkt 1); alle Vielecke zählen außerdem zur Grenze der
// Freihand-Punkte einer Datei (MaxFreihandGesamt).
const MaxVieleckEcken = 1024

// VieleckGehrungsGrenze ist der Grenzwert der Gehrung (ADR-0065 Punkt 2, wie SVG stroke-miterlimit): Reicht die Spitze
// einer Ecke weiter als dieses Vielfache der halben Strichbreite vom Eckpunkt, wird die Ecke abgeschrägt.
const VieleckGehrungsGrenze = 4.0

// Vieleck ist eine geschlossene Form im Original (ADR-0065): Ecken zeigt auf die Ecken; wie der Zug der Freihand wird es
// nie durchgeschrieben, sondern neu gesetzt (MitEcken). Fuellung mit Deckkraft 0 heißt keine Füllung.
type Vieleck struct {
	Ebene
	ID       int
	Ecken    *[]Punkt
	Strich   Strich
	Fuellung color.NRGBA
}

// NeuesVieleck liefert ein Vieleck mit einer eigenen Kopie der Ecken (auf 1/100 px gerundet).
func NeuesVieleck(ecken []Punkt, s Strich, f color.NRGBA) Vieleck {
	return Vieleck{Strich: s, Fuellung: f}.MitEcken(ecken)
}

// Punkte liefert die Ecken (nicht verändern; nil ohne Ecken).
func (v Vieleck) Punkte() []Punkt {
	if v.Ecken == nil {
		return nil
	}
	return *v.Ecken
}

// MitEcken liefert v mit einer eigenen Kopie von pts, jede Lage auf 1/100 px gerundet (wie Freihand.MitPunkten: die
// Datei trägt die Ecken als Abstände in Hundertsteln verlustfrei).
func (v Vieleck) MitEcken(pts []Punkt) Vieleck {
	k := make([]Punkt, len(pts))
	for i, p := range pts {
		k[i] = aufHundertstel(p)
	}
	v.Ecken = &k
	return v
}

// Verschoben liefert v um d verschoben (neue Ecken, d und jede Lage auf 1/100 px gerundet wie Freihand.Verschoben).
func (v Vieleck) Verschoben(d Punkt) Vieleck {
	d = aufHundertstel(d)
	if d == (Punkt{}) {
		return v
	}
	pts := slices.Clone(v.Punkte())
	for i := range pts {
		pts[i] = aufHundertstel(pts[i].Plus(d))
	}
	v.Ecken = &pts
	return v
}

// MitEcke liefert v mit der Ecke i an p (Punktgriff, ADR-0065 Punkt 4); i außerhalb lässt v unverändert.
func (v Vieleck) MitEcke(i int, p Punkt) Vieleck {
	pts := slices.Clone(v.Punkte())
	if i < 0 || i >= len(pts) {
		return v
	}
	pts[i] = aufHundertstel(p)
	v.Ecken = &pts
	return v
}

func (v Vieleck) Kennung() int             { return v.ID }
func (v Vieleck) mitKennung(id int) Objekt { v.ID = id; return v }
func (v Vieleck) mitEbene(e Ebene) Objekt  { v.Ebene = e; return v }

// Grenzen ist die Hülle des Strichs: die Ecken um die halbe Strichbreite neben jeder Seite und die Spitzen bzw.
// Abschrägungen der Gehrung (VieleckGehrung); ohne Strich die Hülle der Ecken.
func (v Vieleck) Grenzen() Rechteck {
	pts := VieleckOhneDoppel(v.Punkte())
	if len(pts) == 0 {
		return Rechteck{}
	}
	r := VieleckHuelle(pts)
	hw := v.Strich.Breite / 2
	if !(hw > 0) || len(pts) < 2 {
		return aufgeweitet(r, v.Strich.Breite)
	}
	n := len(pts)
	for k := range n {
		a, p, b := pts[(k+n-1)%n], pts[k], pts[(k+1)%n]
		for _, q := range VieleckGehrung(a, p, b, hw) {
			r = r.Vereint(Rechteck{Min: q, Max: q})
		}
	}
	if v.Strich.Art == StrichGepunktet {
		// An jeder Ecke liegt eine Scheibe vom Radius hw (VieleckAbschnitte); an einer abgeschrägten Ecke reicht sie über
		// die Abschrägung hinaus (ADR-0065 Nachtrag 2, F-1468).
		r = r.Vereint(aufgeweitet(VieleckHuelle(pts), v.Strich.Breite))
	}
	return r
}

// VieleckGehrung liefert die äußeren Punkte des Strichs der halben Breite hw an der Ecke p zwischen den Seiten a→p und
// p→b: die Spitze der Gehrung, oder über VieleckGehrungsGrenze bzw. bei einer Kehrtwende die beiden Enden der
// Abschrägung (senkrecht um hw neben p); bei einer geraden Ecke die beiden Seitenpunkte. Auf der Innenseite reicht der
// Strich nie weiter als diese Punkte (Grenzen).
func VieleckGehrung(a, p, b Punkt, hw float64) []Punkt {
	d1, d2 := p.Minus(a), b.Minus(p)
	l1, l2 := d1.Laenge(), d2.Laenge()
	if l1 == 0 || l2 == 0 {
		return []Punkt{p}
	}
	d1, d2 = d1.Mal(1/l1), d2.Mal(1/l2)
	n1, n2 := Pt(-d1.Y, d1.X), Pt(-d2.Y, d2.X)
	cos := d1.X*d2.X + d1.Y*d2.Y
	sin := d1.X*d2.Y - d1.Y*d2.X
	seite := 1.0 // Außenseite: entgegen der Drehrichtung
	if sin > 0 {
		seite = -1
	}
	a1, a2 := p.Plus(n1.Mal(seite*hw)), p.Plus(n2.Mal(seite*hw))
	if 1+cos < 1e-9 {
		return []Punkt{a1, a2}
	}
	g := n1.Plus(n2).Mal(hw / (1 + cos)) // Gehrung links, Länge hw/cos(Knick/2)
	if g.Laenge() > VieleckGehrungsGrenze*hw*(1+1e-12) {
		return []Punkt{a1, a2, p.Minus(n1.Mal(seite * hw)), p.Minus(n2.Mal(seite * hw))}
	}
	return []Punkt{p.Plus(g.Mal(seite)), p.Minus(g.Mal(seite)), a1, a2}
}

// VieleckOhneDoppel liefert pts ohne Ecken, die mit ihrer Vorgängerin zusammenfallen (auch die letzte mit der ersten).
func VieleckOhneDoppel(pts []Punkt) []Punkt {
	var r []Punkt
	for _, p := range pts {
		if len(r) == 0 || r[len(r)-1] != p {
			r = append(r, p)
		}
	}
	for len(r) > 1 && r[0] == r[len(r)-1] {
		r = r[:len(r)-1]
	}
	return r
}

func (v Vieleck) pruefe() error {
	pts := v.Punkte()
	if len(pts) < 3 || len(pts) > MaxVieleckEcken {
		return fmt.Errorf("document: Vieleck mit %d Ecken (3 bis %d)", len(pts), MaxVieleckEcken)
	}
	for _, p := range pts {
		if !endlich(p.X, p.Y) {
			return fmt.Errorf("document: Vieleck mit ungültigen Koordinaten")
		}
	}
	if !VieleckFormGueltig(pts) { // drei verschiedene Ecken, nicht auf einer Geraden (ADR-0065 Nachtrag 2)
		return fmt.Errorf("document: Vieleck ohne drei verschiedene Ecken abseits einer Geraden")
	}
	if err := v.Ebene.pruefe(); err != nil {
		return err
	}
	return v.Strich.pruefe()
}

// VieleckFormGueltig meldet, ob die Ecken pts eine Fläche umschließen können (ADR-0065 Nachtrag 2, F-1470): nach dem
// Runden auf 1/100 px mindestens drei paarweise verschiedene Ecken, die nicht alle auf einer Geraden liegen. A, B, A, B
// oder drei Punkte auf einer Strecke sind kein Vieleck (eine doppelt überstrichene Strecke ohne Fläche). Gerechnet in
// ganzen Hundertsteln, ohne Rundungsfehler.
func VieleckFormGueltig(pts []Punkt) bool {
	type ganz struct{ x, y int64 }
	h := func(p Punkt) ganz {
		q := aufHundertstel(p)
		return ganz{int64(math.Round(q.X * 100)), int64(math.Round(q.Y * 100))}
	}
	if len(pts) < 3 {
		return false
	}
	a := h(pts[0])
	var b ganz
	hatB := false
	for _, p := range pts[1:] {
		q := h(p)
		if !hatB {
			if q != a {
				b, hatB = q, true
			}
			continue
		}
		if (b.x-a.x)*(q.y-a.y)-(q.x-a.x)*(b.y-a.y) != 0 {
			return true // drei Ecken abseits einer Geraden sind auch paarweise verschieden
		}
	}
	return false
}

// gleichesVieleck vergleicht zwei Vielecke dem Wert nach (Ecken statt Adresse, wie Freihand).
func gleichesVieleck(a, b Vieleck) bool {
	if !slices.Equal(a.Punkte(), b.Punkte()) {
		return false
	}
	a.Ecken, b.Ecken = nil, nil
	return a == b
}

// Enthaelt meldet, ob p in der Fläche des Vielecks liegt (Windungszahl ungleich 0, ADR-0065 Punkt 1).
func (v Vieleck) Enthaelt(p Punkt) bool { return VieleckEnthaelt(v.Punkte(), p) }

// AmStrich meldet, ob p höchstens tol plus die halbe Strichbreite von einer Seite entfernt liegt.
func (v Vieleck) AmStrich(p Punkt, tol float64) bool {
	pts := v.Punkte()
	w := v.Strich.Breite/2 + tol
	for i := range pts {
		if abstandStrecke(p, pts[i], pts[(i+1)%len(pts)]) <= w {
			return true
		}
	}
	return false
}

// VieleckAbschnitte teilt den Strich eines Vielecks nach Strichart (ADR-0065 Punkt 2): je Seite ein Abschnitt von Ecke
// zu Ecke mit halbem Strich bzw. Punkt an jeder Ecke wie beim eckigen Rahmen (rahmenMuster); Striche über eine Ecke
// werden ein Linienzug. Zu viele Stücke ergeben den vollen geschlossenen Zug (Ersatz).
func VieleckAbschnitte(ecken []Punkt, a Strichart, w float64) Strichmuster {
	pts := VieleckOhneDoppel(ecken)
	if len(pts) < 2 {
		return Strichmuster{Striche: [][]Punkt{pts}, Ersatz: true}
	}
	abschnitte := make([][]Punkt, len(pts))
	for i := range pts {
		abschnitte[i] = []Punkt{pts[i], pts[(i+1)%len(pts)]}
	}
	return rahmenMuster(abschnitte, a, w)
}

// vieleckEckenGesamt zählt die Ecken aller Vielecke in objekte (Gesamtgrenze mit Freihand, ADR-0065 Punkt 1).
func vieleckEckenGesamt(objekte []Objekt) int {
	n := 0
	for _, o := range objekte {
		if v, ok := o.(Vieleck); ok {
			n += len(v.Punkte())
		}
	}
	return n
}
