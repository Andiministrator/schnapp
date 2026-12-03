// SPDX-License-Identifier: GPL-3.0-or-later

package document

// Formen der Sprechblase (ADR-0051): eckig (wie bisher), abgerundet, Pille, Ellipse, Wolke (Nachtrag 3, wolke.go).
// Der Körper schließt den Text ein (koerperRahmen), sein Umriss ist ein Vieleck (Blasenkoerper), die Spitze sitzt
// generisch auf diesem Umriss (spitzeAufUmriss). Die eckige Form rechnet unverändert in sprechblase.go.

import (
	"math"
	"sync"
)

// Blasenform ist die Form des Körpers einer Sprechblase.
type Blasenform uint8

const (
	BlaseEckig      Blasenform = iota // Rechteck des Schilds (Nullwert, wie bisher)
	BlaseAbgerundet                   // Ecken mit BlasenRundung Schriftgraden
	BlasePille                        // Radius die halbe kürzere Seite (meist die halbe Höhe)
	BlaseEllipse                      // Ellipse um die Tinte
	BlaseWolke                        // Gedankenblase: Wolke aus Bögen, Kreise als Spitze (ADR-0051 Nachtrag 3)
)

// Blasenformen ist die Reihenfolge der Bedienung.
var Blasenformen = []Blasenform{BlaseEckig, BlaseAbgerundet, BlasePille, BlaseEllipse, BlaseWolke}

// blasenformNamen sind die Namen in Datei und tools.ini.
var blasenformNamen = [...]string{"rectangle", "rounded", "pill", "ellipse", "cloud"}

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
	case BlaseWolke: // Rahmen der gerechneten Wolke (gemerkt)
		return wolkeVon(g, grad).rahmen
	}
	return Rechteck{Min: m.Minus(Pt(hb, hh)), Max: m.Plus(Pt(hb, hh))}
}

// Blasenkoerper ist der Umriss des Körpers einer Sprechblase t als Vieleck im Uhrzeigersinn (y nach unten): bei
// eckiger Form oder ohne Spitze die vier Ecken von Grenzen (links oben zuerst), sonst die Rundung bzw. die Ellipse.
// Renderer, Editor und SVG-Export füllen ihn, wenn das Dreieck entfällt (ADR-0051 Punkt 4).
//
// Gedreht (ADR-0062) ist es der Umriss im ungedrehten Rahmen (lokalGrenzen, geometrie).
func Blasenkoerper(t Text) []Punkt {
	g := t.lokalGrenzen()
	if !t.rundeForm() {
		return []Punkt{g.Min, Pt(g.Max.X, g.Min.Y), g.Max, Pt(g.Min.X, g.Max.Y)}
	}
	return t.geometrie().umriss // gemerkt (F-1070); geteilt, also nur lesen
}

// koerperUmriss ist der Umriss der Form f im Körperrahmen k.
func koerperUmriss(f Blasenform, k Rechteck, grad float64) []Punkt {
	switch f {
	case BlaseEllipse: // höchstens blasenViertelMax Schritte je Viertel (F-1070)
		var pts []Punkt
		for _, v := range ellipsenViertel(k, blasenViertelMax) {
			pts = append(pts, v[:len(v)-1]...)
		}
		return pts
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

// blasenSchluessel bestimmt die Geometrie einer runden Blase vollständig: Form, Körperrahmen, Grad und Spitze.
type blasenSchluessel struct {
	f      Blasenform
	k      Rechteck
	grad   float64
	spitze Punkt
}

// blasenGeometrie ist die gerechnete Geometrie einer runden Blase (nur lesen: geteilt zwischen Aufrufern).
type blasenGeometrie struct {
	umriss, blase  []Punkt
	basis1, basis2 Punkt
	ok             bool
	// Nur Wolke: konvexe Teile des Körpers (Sichtbarkeit) und die Kreise der Spitze mit ihren Umrissen.
	teile        [][]Punkt
	kreise       []Kreis
	kreisUmrisse [][]Punkt
}

// blasenMerker hält die zuletzt gerechneten Geometrien runder Blasen (F-1070, Klasse F-1023): Spitzendreieck,
// Sprechblase, Enthaelt und die Sichtbarkeit fragen je Bild mehrfach nach, und ein Ellipsen-Körper hat bis zu 512
// Punkte. Der Schlüssel bestimmt das Ergebnis ganz, also braucht der Merker keine Benachrichtigung; über
// blasenMerkerGrenze Einträgen fängt er neu an. Die Sperre schützt Aufrufe aus mehreren Goroutinen.
var blasenMerker = struct {
	mu sync.Mutex
	m  map[blasenSchluessel]*blasenGeometrie
}{}

// blasenMerkerGrenze begrenzt den Merker: höchstens 2048 Blasen zu je höchstens 2 · 512 Punkten (Umriss und Blase),
// rund 32 MiB im schlimmsten Fall. Eine Gedankenblase teilt Umriss und Teile mit dem wolkenMerker und trägt selbst nur
// die Umrisse ihrer Kreise (höchstens 3 · 64 Punkte, F-1082).
const blasenMerkerGrenze = 2048

// blasenViertelMax begrenzt die Schritte je Viertel einer Ellipsen-Blase (F-1070): Bis zu einer Halbachse von rund
// 1000 px bleibt die Sehne unter 0,02 px wie bei der Ellipse des Kastens, darüber wird der Bogen gröber (bei 30 000 px
// rund 0,6 px). Die abgerundeten Formen haben 13 Punkte je Ecke (RundesRechteck).
const blasenViertelMax = 128

// geometrie liefert die Geometrie der runden Blase t (rundeForm muss gelten), gedreht im ungedrehten Rahmen (ADR-0062).
func (t Text) geometrie() *blasenGeometrie {
	t = t.lokal()
	k := t.lokalGrenzen()
	key := blasenSchluessel{t.Blasenform, k, t.Schriftgrad, *t.Spitze}
	blasenMerker.mu.Lock()
	if g, ok := blasenMerker.m[key]; ok {
		blasenMerker.mu.Unlock()
		return g
	}
	blasenMerker.mu.Unlock()
	var g *blasenGeometrie
	if t.Blasenform == BlaseWolke {
		// Gedankenblase (ADR-0051 Nachtrag 3): kein Dreieck, Kreise zwischen Körper und Spitze.
		sch := t.schild()
		w := wolkeVon(sch, t.Schriftgrad)
		g = &blasenGeometrie{umriss: w.umriss, blase: w.umriss, teile: w.teile}
		m := Pt((sch.Min.X+sch.Max.X)/2, (sch.Min.Y+sch.Max.Y)/2)
		g.kreise = gedankenKreise(w.umriss, m, *t.Spitze, t.Schriftgrad)
		for _, kr := range g.kreise {
			g.kreisUmrisse = append(g.kreisUmrisse, KreisUmriss(kr))
		}
	} else {
		g = &blasenGeometrie{umriss: koerperUmriss(t.Blasenform, k, t.Schriftgrad)}
		m := Pt((k.Min.X+k.Max.X)/2, (k.Min.Y+k.Max.Y)/2)
		g.basis1, g.basis2, g.blase, g.ok = spitzeAufUmriss(g.umriss, m, *t.Spitze, t.Schriftgrad)
		if !g.ok {
			g.blase = g.umriss
		}
	}
	blasenMerker.mu.Lock()
	if blasenMerker.m == nil || len(blasenMerker.m) >= blasenMerkerGrenze {
		blasenMerker.m = map[blasenSchluessel]*blasenGeometrie{}
	}
	blasenMerker.m[key] = g
	blasenMerker.mu.Unlock()
	return g
}

// BlasenPunkte ist die Zahl der Punkte des Körpers einer runden Blase (0 sonst), bei der Wolke samt den Kreisen der
// Spitze: Renderer zählen sie im Trockenlauf wie die Punkte einer Ellipse (F-1070).
func BlasenPunkte(t Text) int {
	if !t.rundeForm() {
		return 0
	}
	g := t.geometrie()
	n := len(g.umriss)
	for _, u := range g.kreisUmrisse {
		n += len(u)
	}
	return n
}

// ImKoerper meldet, ob p im Körper der runden Blase t liegt oder höchstens tol von seinem Umriss entfernt (Treffer,
// F-1071); false für eckige Blasen und Texte ohne Spitze (dort gilt der Rahmen). Gedreht wird p zurückgedreht.
func (t Text) ImKoerper(p Punkt, tol float64) bool {
	if !t.rundeForm() {
		return false
	}
	p = DrehungVon(t).Lokal(p)
	u := t.geometrie().umriss
	return imVieleck(u, p) || abstandZumUmriss(u, p) <= tol
}

// koerperSichtbar meldet, ob der Körper der runden Blase t einen sichtbaren Bereich mit positiver Fläche schneidet
// (F-1069): Die Ecken des Körperrahmens liegen außerhalb des Körpers und zählen nicht. Je senkrechtem sichtbaren
// Abschnitt rechnet sie einmal die Ausdehnung des (konvexen) Körpers in y und hält sie gegen die waagerechten
// Abschnitte: Abschnitte · Punkte statt Stücke · Punkte (F-1075, Verify V-1).
//
// Die Wolke ist nicht konvex: Sie prüft ihre konvexen Teile (Vieleck der Bogenmitten, je Bogen ein Fächer und je Fuge
// ein Dreieck, ADR-0051 Nachtrag 3 Punkt 2), deren Vereinigung genau ihre Fläche ist.
//
// Gedreht (ADR-0062) prüft sie die gedrehten Teile (konvexSichtbar).
func (d *Dokument) koerperSichtbar(t Text) bool {
	g := t.geometrie()
	teile := g.teile
	if teile == nil {
		teile = [][]Punkt{g.umriss}
	}
	if dr := DrehungVon(t); !dr.Null() {
		teile = dr.Vielecke(teile)
		return d.konvexSichtbar(teile, dr.Huelle(t.lokal().lokalGrenzen()))
	}
	k := t.lokalGrenzen()
	ys := d.abbY.abschnitte(k.Min.Y, k.Max.Y)
	if len(ys) == 0 {
		return false
	}
	for _, x := range d.abbX.abschnitte(k.Min.X, k.Max.X) {
		for _, u := range teile {
			lo, hi, ok := ausdehnungInStreifen(u, float64(x.a), float64(x.b))
			if !ok {
				continue
			}
			for _, y := range ys { // höchstens so viele wie Nähte plus eins, sortiert
				if lo < float64(y.b) && hi > float64(y.a) {
					return true
				}
			}
		}
	}
	return false
}

// ausdehnungInStreifen liefert die Ausdehnung des konvexen Vielecks v in y innerhalb des senkrechten Streifens
// a < x < b; ok ist false, wenn v den Streifen nicht mit positiver Breite schneidet (nur berührt oder verfehlt).
func ausdehnungInStreifen(v []Punkt, a, b float64) (lo, hi float64, ok bool) {
	xmin, xmax := math.Inf(1), math.Inf(-1)
	for _, p := range v {
		xmin, xmax = math.Min(xmin, p.X), math.Max(xmax, p.X)
	}
	l, r := math.Max(a, xmin), math.Min(b, xmax)
	if !(r > l) {
		return 0, 0, false
	}
	lo, hi = math.Inf(1), math.Inf(-1)
	nimm := func(y float64) { lo, hi = math.Min(lo, y), math.Max(hi, y) }
	for i, p := range v {
		if p.X >= l && p.X <= r {
			nimm(p.Y)
		}
		q := v[(i+1)%len(v)]
		for _, x := range []float64{l, r} { // Schnitt der Kante mit den Rändern des Streifens
			if (p.X-x)*(q.X-x) < 0 {
				nimm(p.Y + (q.Y-p.Y)*(x-p.X)/(q.X-p.X))
			}
		}
	}
	return lo, hi, hi > lo
}

// BlasenSichtAufwand ist die Zahl der Schritte, die die Sichtbarkeitsprüfung des Körpers von t kostet (Punkte mal
// senkrechte Abschnitte im Körperrahmen); 0 für eckige Blasen. Der Trockenlauf zählt sie (F-1075).
func (d *Dokument) BlasenSichtAufwand(t Text) int {
	if !t.rundeForm() || t.Hintergrund.A == 0 {
		return 0
	}
	k := t.Grenzen()
	g := t.geometrie()
	n := len(g.umriss)
	if g.teile != nil {
		n = 0
		for _, u := range g.teile {
			n += len(u)
		}
	}
	return n * max(1, len(d.abbX.abschnitte(k.Min.X, k.Max.X)))
}
