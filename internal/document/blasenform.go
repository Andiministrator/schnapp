// SPDX-License-Identifier: GPL-3.0-or-later

package document

// Formen der Sprechblase (ADR-0051): eckig (wie bisher), abgerundet, Pille, Ellipse. Der Körper schließt den Text ein
// (koerperRahmen), sein Umriss ist ein Vieleck (Blasenkoerper), die Spitze sitzt generisch auf diesem Umriss
// (spitzeAufUmriss). Die eckige Form rechnet unverändert in sprechblase.go.

import "math"

// Blasenform ist die Form des Körpers einer Sprechblase.
type Blasenform uint8

const (
	BlaseEckig      Blasenform = iota // Rechteck des Schilds (Nullwert, wie bisher)
	BlaseAbgerundet                   // Ecken mit BlasenRundung Schriftgraden
	BlasePille                        // Radius die halbe Höhe
	BlaseEllipse                      // Ellipse um die Tinte
)

// Blasenformen ist die Reihenfolge der Bedienung.
var Blasenformen = []Blasenform{BlaseEckig, BlaseAbgerundet, BlasePille, BlaseEllipse}

// blasenformNamen sind die Namen in Datei und tools.ini.
var blasenformNamen = [...]string{"rectangle", "rounded", "pill", "ellipse"}

// Name ist der Name der Form; eine unbekannte heißt „rectangle“.
func (f Blasenform) Name() string {
	if int(f) < len(blasenformNamen) {
		return blasenformNamen[f]
	}
	return blasenformNamen[0]
}

// BlasenformAus liefert die Form zum Namen s.
func BlasenformAus(s string) (Blasenform, bool) {
	for i, n := range blasenformNamen {
		if n == s {
			return Blasenform(i), true
		}
	}
	return BlaseEckig, false
}

// BlasenRundung ist der Eckradius der abgerundeten Blase in Schriftgraden (ADR-0051 Punkt 2): Die Ecke schneidet so
// nicht in die Tinte, die um TextInnenabstand eingerückt ist (Tiefe der Ecke auf der Diagonale 0,41 · Radius).
const BlasenRundung = 0.75

// pillenRand ist die Luft zwischen der Ecke der Tinte und dem Halbkreis der Pille in Schriftgraden.
const pillenRand = 0.1

// rundeForm meldet, ob t eine Sprechblase mit einer anderen Form als eckig ist: nur dann gilt der Körper.
func (t Text) rundeForm() bool { return t.Spitze != nil && t.Blasenform != BlaseEckig }

// koerperRahmen ist der Rahmen des Körpers um das Schild g (ADR-0051 Punkt 2), so dass die Form die Tinte (g ohne den
// Innenabstand d) einschließt.
func koerperRahmen(f Blasenform, g Rechteck, grad float64) Rechteck {
	d := TextInnenabstand * grad
	m := Pt((g.Min.X+g.Max.X)/2, (g.Min.Y+g.Max.Y)/2)
	hb, hh := g.Breite()/2, g.Hoehe()/2
	switch f {
	case BlasePille:
		// Halbkreis mit Radius hh; die Ecke der Tinte (hb−d, hh−d) liegt darin mit pillenRand Schriftgraden Luft, wenn
		// der Mittelpunkt des Halbkreises höchstens sqrt((hh−rand)² − (hh−d)²) waagerecht vor ihr liegt. Die Luft deckt
		// auch die Sehnen des abgetasteten Bogens (RundesRechteck).
		q := math.Max(0, hh-d)
		rr := math.Max(0, hh-pillenRand*grad)
		w := hb - d + hh - math.Sqrt(math.Max(0, rr*rr-q*q))
		hb = math.Max(hb, w)
	case BlaseEllipse:
		p, q := math.Max(0, hb-d), math.Max(0, hh-d)
		hb, hh = math.Sqrt2*p+d, math.Sqrt2*q+d
	}
	return Rechteck{Min: m.Minus(Pt(hb, hh)), Max: m.Plus(Pt(hb, hh))}
}

// Blasenkoerper ist der Umriss des Körpers einer Sprechblase t als Vieleck im Uhrzeigersinn (y nach unten): bei
// eckiger Form oder ohne Spitze die vier Ecken von Grenzen (links oben zuerst), sonst die Rundung bzw. die Ellipse.
// Renderer, Editor und SVG-Export füllen ihn, wenn das Dreieck entfällt (ADR-0051 Punkt 4).
func Blasenkoerper(t Text) []Punkt {
	g := t.Grenzen()
	if !t.rundeForm() {
		return []Punkt{g.Min, Pt(g.Max.X, g.Min.Y), g.Max, Pt(g.Min.X, g.Max.Y)}
	}
	return koerperUmriss(t.Blasenform, g, t.Schriftgrad)
}

// koerperUmriss ist der Umriss der Form f im Körperrahmen k.
func koerperUmriss(f Blasenform, k Rechteck, grad float64) []Punkt {
	switch f {
	case BlaseEllipse:
		return EllipsenUmriss(k)
	case BlasePille:
		return RundesRechteck(k, math.Min(k.Breite(), k.Hoehe())/2)
	case BlaseAbgerundet:
		return RundesRechteck(k, BlasenRundung*grad)
	}
	return []Punkt{k.Min, Pt(k.Max.X, k.Min.Y), k.Max, Pt(k.Min.X, k.Max.Y)}
}

// spitzeAufUmriss setzt das Dreieck der Spitze s auf den geschlossenen Umriss u (im Uhrzeigersinn) mit der Mitte m
// (ADR-0051 Punkt 3): Basis mittig am Schnitt des Strahls m→s mit dem Umriss, SpitzeBasis Schriftgrade entlang des
// Umrisses, höchstens ein Achtel des Umfangs. blase ist der Umriss mit dem Dreieck anstelle des Bogens zwischen den
// Basispunkten. ok ist false, wenn s im Umriss oder näher als SpitzeAbstand Schriftgrade an ihm liegt.
func spitzeAufUmriss(u []Punkt, m, s Punkt, grad float64) (basis1, basis2 Punkt, blase []Punkt, ok bool) {
	n := len(u)
	if n < 3 || imVieleck(u, s) || abstandZumUmriss(u, s) < SpitzeAbstand*grad {
		return
	}
	// Bogenlänge bis zu jeder Ecke.
	cum := make([]float64, n+1)
	for i := range n {
		cum[i+1] = cum[i] + u[(i+1)%n].Minus(u[i]).Laenge()
	}
	umfang := cum[n]
	if !(umfang > 0) {
		return
	}
	// Schnitt des Strahls m→s mit einer Kante: kleinstes t > 0.
	d := s.Minus(m)
	c, bestT := -1.0, math.Inf(1)
	for i := range n {
		a, b := u[i], u[(i+1)%n]
		e := b.Minus(a)
		nenner := d.X*e.Y - d.Y*e.X
		if nenner == 0 {
			continue
		}
		w := a.Minus(m)
		t := (w.X*e.Y - w.Y*e.X) / nenner
		v := (w.X*d.Y - w.Y*d.X) / nenner
		if t > 0 && v >= 0 && v <= 1 && t < bestT {
			bestT, c = t, cum[i]+v*(cum[i+1]-cum[i])
		}
	}
	if c < 0 {
		return
	}
	breite := math.Min(SpitzeBasis*grad, umfang/8)
	if !(breite > 0) {
		return
	}
	punktBei := func(l float64) (Punkt, int) { // Punkt bei Bogenlänge l (modulo Umfang) und Index der Kante
		l = math.Mod(l, umfang)
		if l < 0 {
			l += umfang
		}
		i := 0
		for i < n-1 && cum[i+1] < l {
			i++
		}
		laenge := cum[i+1] - cum[i]
		if laenge == 0 {
			return u[i], i
		}
		return u[i].Plus(u[(i+1)%n].Minus(u[i]).Mal((l - cum[i]) / laenge)), i
	}
	p1, i1 := punktBei(c - breite/2)
	p2, i2 := punktBei(c + breite/2)
	// Umlauf ab p2 über die Ecken nach i2 bis zur Ecke i1, dann p1 und die Spitze.
	blase = append(blase, p2)
	for k := (i2 + 1) % n; ; k = (k + 1) % n {
		blase = append(blase, u[k])
		if k == i1 {
			break
		}
	}
	blase = append(blase, p1, s)
	return p1, p2, blase, true
}

// abstandZumUmriss ist der kleinste Abstand von p zu den Kanten des geschlossenen Umrisses u.
func abstandZumUmriss(u []Punkt, p Punkt) float64 {
	best := math.Inf(1)
	for i := range u {
		a, b := u[i], u[(i+1)%len(u)]
		e := b.Minus(a)
		l2 := e.X*e.X + e.Y*e.Y
		t := 0.0
		if l2 > 0 {
			t = math.Max(0, math.Min(1, ((p.X-a.X)*e.X+(p.Y-a.Y)*e.Y)/l2))
		}
		best = math.Min(best, p.Minus(a.Plus(e.Mal(t))).Laenge())
	}
	return best
}
