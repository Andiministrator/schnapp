// SPDX-License-Identifier: GPL-3.0-or-later

package document

// Gedankenblase (ADR-0051 Nachtrag 3, Karte #408): Der Körper ist eine Wolke aus Kreisbögen, deren Mitten auf einer
// Ellipse um die Tinte liegen; die Spitze sind ein bis drei kleiner werdende Kreise vom Körper zur Spitze statt eines
// Dreiecks. Eine Rechnung für Renderer, Editor, SVG-Export, Treffer und Sichtbarkeit.

import (
	"math"
	"sync"
)

// Kreis ist ein Kreis der Spitze einer Gedankenblase (Original).
type Kreis struct {
	Mitte  Punkt
	Radius float64
}

// Rahmen ist das umschließende Rechteck des Kreises.
func (k Kreis) Rahmen() Rechteck {
	return Rechteck{Min: k.Mitte.Minus(Pt(k.Radius, k.Radius)), Max: k.Mitte.Plus(Pt(k.Radius, k.Radius))}
}

const (
	// wolkeSehne ist der angestrebte Abstand benachbarter Bogenmitten in Schriftgraden.
	wolkeSehne = 2.2
	// wolkeFlach und wolkeSchmal sind die kleinsten Verhältnisse der Halbachsen der Ellipse (Höhe zu Breite bzw. Breite
	// zu Höhe): Eine lange Zeile ergäbe sonst eine sehr flache, ein einzelnes Zeichen eine sehr schmale Wolke.
	wolkeFlach  = 0.3
	wolkeSchmal = 0.8
	// wolkeRadius ist der Radius eines Bogens im Verhältnis zum längsten Abstand benachbarter Mitten: knapp über der
	// Hälfte, damit sich Nachbarn schneiden und die Bögen deutlich hervortreten (Bogen rund 130°).
	wolkeRadius = 0.55
	// wolkeViertelMin und wolkeViertelMax begrenzen die Bögen je Viertel der Ellipse: mindestens acht, höchstens 48
	// Bögen; ein größerer Körper bekommt größere Bögen statt mehr.
	wolkeViertelMin = 2
	wolkeViertelMax = 12
	// wolkeBogenMax begrenzt die Schritte je Bogen (Sehne ≤ 0,02 px bis rund 8 px Radius, darüber gröber).
	wolkeBogenMax = 16
	// kreisViertelMax begrenzt die Schritte je Viertel eines Kreises der Spitze.
	kreisViertelMax = 16
	// gedankenLuft ist der kleinste Abstand zwischen Körper und Kreisen und zwischen den Kreisen in Schriftgraden.
	gedankenLuft = 0.15
)

// gedankenRadien sind die Radien der Kreise der Spitze in Schriftgraden, vom Körper zur Spitze; der letzte sitzt mit
// seiner Mitte auf der Spitze. Ist der Weg zu kurz, fallen die großen (körpernahen) zuerst weg.
var gedankenRadien = [3]float64{0.45, 0.3, 0.18}

// wolke ist die gerechnete Geometrie eines Wolken-Körpers (nur lesen: geteilt zwischen Aufrufern).
type wolke struct {
	umriss []Punkt   // geschlossen, im Uhrzeigersinn (y nach unten)
	teile  [][]Punkt // konvexe Teile, deren Vereinigung genau die Fläche von umriss ist (Sichtbarkeit): das Vieleck
	// der Bogenmitten, je Bogen ein Fächer von seiner Mitte (über 180° in zwei Hälften) und je Fuge ein Dreieck
	rahmen Rechteck // umschließendes Rechteck von umriss
}

type wolkenSchluessel struct {
	g    Rechteck
	grad float64
}

// wolkenMerker hält die zuletzt gerechneten Wolken (Klasse F-1070): Grenzen fragt je Bild sehr oft. Der Schlüssel
// (Schild, Grad) bestimmt das Ergebnis ganz; über wolkenMerkerGrenze Einträgen fängt er neu an.
var wolkenMerker = struct {
	mu sync.Mutex
	m  map[wolkenSchluessel]*wolke
}{}

// wolkenMerkerGrenze begrenzt den Merker (F-1082): Eine Wolke hat mit ihren Teilen höchstens rund 1 800 Punkte
// (gemessen, 48 Bögen), rund 29 KiB; 512 Einträge sind höchstens rund 15 MiB.
const wolkenMerkerGrenze = 512

// wolkeVon liefert die Wolke um das Schild g (gemerkt).
func wolkeVon(g Rechteck, grad float64) *wolke {
	key := wolkenSchluessel{g, grad}
	wolkenMerker.mu.Lock()
	if w, ok := wolkenMerker.m[key]; ok {
		wolkenMerker.mu.Unlock()
		return w
	}
	wolkenMerker.mu.Unlock()
	w := rechneWolke(g, grad)
	wolkenMerker.mu.Lock()
	if wolkenMerker.m == nil || len(wolkenMerker.m) >= wolkenMerkerGrenze {
		wolkenMerker.m = map[wolkenSchluessel]*wolke{}
	}
	wolkenMerker.m[key] = w
	wolkenMerker.mu.Unlock()
	return w
}

// rechneWolke baut die Wolke um das Schild g (ADR-0051 Nachtrag 3 Punkt 2): Ausgang ist die Ellipse der Form
// „ellipse“, die Halbachsen nicht flacher als wolkeFlach und nicht schmaler als wolkeSchmal; sie wächst in Schritten
// von 8 %, bis das Vieleck der Bogenmitten die Tinte (g ohne Innenabstand) ganz einschließt. Die Bögen liegen
// außerhalb dieses Vielecks, die Wolke enthält es also.
func rechneWolke(g Rechteck, grad float64) *wolke {
	d := TextInnenabstand * grad
	m := Pt((g.Min.X+g.Max.X)/2, (g.Min.Y+g.Max.Y)/2)
	p, q := math.Max(0, g.Breite()/2-d), math.Max(0, g.Hoehe()/2-d)
	tinte := [4]Punkt{m.Plus(Pt(-p, -q)), m.Plus(Pt(p, -q)), m.Plus(Pt(p, q)), m.Plus(Pt(-p, q))}
	a0, b0 := math.Sqrt2*p+d, math.Sqrt2*q+d
	a0, b0 = math.Max(a0, wolkeSchmal*b0), math.Max(b0, wolkeFlach*a0)
	var mitten []Punkt
	var a, b float64
	for i, s := 0, 1.0; i < 40; i, s = i+1, s*1.08 {
		a, b = a0*s, b0*s
		mitten = wolkenMitten(m, a, b, grad)
		drin := true
		for _, t := range tinte {
			if !imVieleck(mitten, t) {
				drin = false
				break
			}
		}
		if drin {
			break
		}
	}
	n := len(mitten)
	cmax := 0.0
	for i := range n {
		cmax = math.Max(cmax, mitten[(i+1)%n].Minus(mitten[i]).Laenge())
	}
	rho := wolkeRadius * cmax
	// Fugen: äußerer Schnittpunkt benachbarter Kreise.
	fugen := make([]Punkt, n)
	for i := range n {
		c1, c2 := mitten[i], mitten[(i+1)%n]
		e := c2.Minus(c1)
		c := e.Laenge()
		mm := c1.Plus(e.Mal(0.5))
		nv := Pt(e.Y/c, -e.X/c)
		if nv.X*(mm.X-m.X)+nv.Y*(mm.Y-m.Y) < 0 {
			nv = nv.Mal(-1)
		}
		fugen[i] = mm.Plus(nv.Mal(math.Sqrt(math.Max(0, rho*rho-c*c/4))))
	}
	w := &wolke{teile: [][]Punkt{mitten}}
	for i := range n {
		ci := mitten[i]
		von, bis := fugen[(i+n-1)%n], fugen[i]
		w0 := math.Atan2(von.Y-ci.Y, von.X-ci.X)
		w1 := math.Atan2(bis.Y-ci.Y, bis.X-ci.X)
		// Außen ist die Normale der Ellipse in der Mitte; der Bogen ist der, der sie enthält.
		aussen := math.Atan2((ci.Y-m.Y)/(b*b), (ci.X-m.X)/(a*a))
		spann := winkelMod(w1 - w0)
		richtung := 1.0
		if winkelMod(aussen-w0) > spann {
			richtung, spann = -1, 2*math.Pi-spann
		}
		schritte := bogenSchritte(rho, spann)
		bogen := []Punkt{ci, von}
		w.umriss = append(w.umriss, von)
		for k := 1; k < schritte; k++ {
			t := w0 + richtung*spann*float64(k)/float64(schritte)
			pt := Pt(ci.X+rho*math.Cos(t), ci.Y+rho*math.Sin(t))
			w.umriss = append(w.umriss, pt)
			bogen = append(bogen, pt)
		}
		bogen = append(bogen, bis)
		if spann > math.Pi*0.999 {
			// Über 180° ist der Fächer nicht konvex (am engen Ende der Ellipse): zwei Hälften, jede unter 180°.
			h := len(bogen) / 2
			w.teile = append(w.teile, bogen[:h+1], append([]Punkt{ci}, bogen[h:]...))
		} else {
			w.teile = append(w.teile, bogen)
		}
		w.teile = append(w.teile, []Punkt{ci, bis, mitten[(i+1)%n]})
	}
	// Fallen die Mitten in Gleitkommazahlen zusammen (winziger Schriftgrad), teilt die Fuge durch null (F-1080).
	for _, pt := range w.umriss {
		if math.IsNaN(pt.X+pt.Y) || math.IsInf(pt.X+pt.Y, 0) { // nur NaN/Inf, nicht MaxKoordinate (F-1086)
			return entarteteWolke(g)
		}
	}
	w.rahmen = Rechteck{Min: w.umriss[0], Max: w.umriss[0]}
	for _, pt := range w.umriss[1:] {
		w.rahmen = w.rahmen.Vereint(Rechteck{Min: pt, Max: pt})
	}
	return w
}

// entarteteWolke ist die Wolke eines Schilds, auf dem die Bogenmitten in Gleitkommazahlen zusammenfallen (winziger
// Schriftgrad, F-1080): das Rechteck des Schilds, damit Grenzen, Sichtbarkeit und Merker endlich bleiben.
func entarteteWolke(g Rechteck) *wolke {
	u := []Punkt{g.Min, Pt(g.Max.X, g.Min.Y), g.Max, Pt(g.Min.X, g.Max.Y)}
	return &wolke{umriss: u, teile: [][]Punkt{u}, rahmen: g}
}

// wolkenMitten verteilt die Bogenmitten auf der Ellipse um m mit den Halbachsen a, b: je Viertel gleich viele, im
// gleichen Abstand entlang des Bogens, die erste auf dem Scheitel (so ist die Wolke achsensymmetrisch).
func wolkenMitten(m Punkt, a, b, grad float64) []Punkt {
	viertel := ellipsenViertel(Rechteck{Min: m.Minus(Pt(a, b)), Max: m.Plus(Pt(a, b))}, 128)
	l := 0.0
	v0 := viertel[0]
	for i := 1; i < len(v0); i++ {
		l += v0[i].Minus(v0[i-1]).Laenge()
	}
	q := min(max(int(math.Ceil(l/(wolkeSehne*grad))), wolkeViertelMin), wolkeViertelMax)
	mitten := make([]Punkt, 0, 4*q)
	for _, v := range viertel {
		cum := make([]float64, len(v))
		for i := 1; i < len(v); i++ {
			cum[i] = cum[i-1] + v[i].Minus(v[i-1]).Laenge()
		}
		gesamt := cum[len(v)-1]
		k := 0
		for j := range q {
			ziel := gesamt * float64(j) / float64(q)
			for k < len(v)-2 && cum[k+1] < ziel {
				k++
			}
			st := cum[k+1] - cum[k]
			if j == 0 || st == 0 {
				mitten = append(mitten, v[k])
				continue
			}
			mitten = append(mitten, v[k].Plus(v[k+1].Minus(v[k]).Mal((ziel-cum[k])/st)))
		}
	}
	return mitten
}

// winkelMod bringt w nach [0, 2π).
func winkelMod(w float64) float64 {
	w = math.Mod(w, 2*math.Pi)
	if w < 0 {
		w += 2 * math.Pi
	}
	return w
}

// bogenSchritte ist die Zahl der Schritte für einen Bogen mit Radius r und Winkel spann: Sehne ≤ 0,02 px, mindestens 2,
// höchstens wolkeBogenMax.
func bogenSchritte(r, spann float64) int {
	if !(r > 0) {
		return 2
	}
	x := 1 - ellipseSehne/r
	if x <= -1 {
		return 2
	}
	return min(max(int(math.Ceil(spann/(2*math.Acos(x)))), 2), wolkeBogenMax)
}

// gedankenKreise setzt die Kreise der Spitze s zwischen den Körper mit dem Umriss u (Mitte m) und s (ADR-0051
// Nachtrag 3 Punkt 3): auf der Strecke vom letzten Austritt des Strahls m→s aus dem Umriss bis s, in gleichen Lücken,
// der letzte Kreis mit der Mitte auf s. Ab einem Weg von 2,5 Schriftgraden wachsen die Radien mit, höchstens auf das
// Doppelte. Passen drei nicht (Lücke kleiner als gedankenLuft oder ein Kreis zu nah am Körper), versucht sie zwei, dann
// einen; leer, wenn s im Körper liegt oder auch einer nicht passt.
func gedankenKreise(u []Punkt, m, s Punkt, grad float64) []Kreis {
	n := len(u)
	if n < 3 || imVieleck(u, s) {
		return nil
	}
	d := s.Minus(m)
	bestT := -1.0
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
		if t > 0 && t <= 1 && v >= 0 && v <= 1 && t > bestT {
			bestT = t
		}
	}
	if bestT < 0 {
		return nil
	}
	c := m.Plus(d.Mal(bestT))
	l := s.Minus(c).Laenge()
	if !(l > 0) {
		return nil
	}
	richtung := s.Minus(c).Mal(1 / l)
	f := math.Min(math.Max(l/(2.5*grad), 1), 2)
	luft := gedankenLuft * grad
	for k := 3; k >= 1; k-- {
		rs := gedankenRadien[3-k:]
		belegt := -rs[len(rs)-1] * grad * f
		for _, r := range rs {
			belegt += 2 * r * grad * f
		}
		lueck := (l - belegt) / float64(k)
		if lueck < luft {
			continue
		}
		kreise := make([]Kreis, 0, k)
		pos := 0.0
		passt := true
		for i, r := range rs {
			r *= grad * f
			pos += lueck + r
			if i == len(rs)-1 {
				pos = l // auf der Spitze, ohne Rundungsrest
			}
			mitte := c.Plus(richtung.Mal(pos))
			if i == len(rs)-1 {
				mitte = s
			}
			if imVieleck(u, mitte) || abstandZumUmriss(u, mitte) < r+luft/2 {
				passt = false
				break
			}
			kreise = append(kreise, Kreis{Mitte: mitte, Radius: r})
			pos += r
		}
		if passt {
			return kreise
		}
	}
	return nil
}

// KreisUmriss ist der abgetastete Umriss des Kreises k im Uhrzeigersinn (höchstens kreisViertelMax Schritte je
// Viertel): Renderer und Editor füllen bzw. umranden genau dieses Vieleck.
func KreisUmriss(k Kreis) []Punkt {
	var pts []Punkt
	for _, v := range ellipsenViertel(k.Rahmen(), kreisViertelMax) {
		pts = append(pts, v[:len(v)-1]...)
	}
	return pts
}

// Gedankenkreise sind die Kreise der Spitze einer Gedankenblase mit ihren Umrissen (KreisUmriss), vom Körper zur
// Spitze; leer für jede andere Blase und wenn kein Kreis passt (gemerkt, nur lesen). Gedreht (ADR-0062) im ungedrehten
// Rahmen (geometrie).
func (t Text) Gedankenkreise() ([]Kreis, [][]Punkt) {
	if t.Spitze == nil || t.Blasenform != BlaseWolke {
		return nil, nil
	}
	g := t.geometrie()
	return g.kreise, g.kreisUmrisse
}

// SpitzeGezeichnet meldet, ob die Spitze von t gezeichnet wird: als Dreieck oder als Kreise der Gedankenblase.
func (t Text) SpitzeGezeichnet() bool {
	if _, _, _, ok := t.Spitzendreieck(); ok {
		return true
	}
	k, _ := t.Gedankenkreise()
	return len(k) > 0
}

// ImGedankenkreis meldet, ob p in einem Kreis der Spitze liegt oder höchstens tol von ihm entfernt (Treffer); gedreht
// wird p zurückgedreht.
func (t Text) ImGedankenkreis(p Punkt, tol float64) bool {
	p = DrehungVon(t).Lokal(p)
	kreise, _ := t.Gedankenkreise()
	for _, k := range kreise {
		if p.Minus(k.Mitte).Laenge() <= k.Radius+tol {
			return true
		}
	}
	return false
}

// WolkenUmriss ist der Umriss der Wolke um das Schild g bei Schriftgrad grad und ihr Rahmen (nur lesen): für das
// Symbol des Knopfs in der Leiste.
func WolkenUmriss(g Rechteck, grad float64) ([]Punkt, Rechteck) {
	w := wolkeVon(g, grad)
	return w.umriss, w.rahmen
}

// gedankenRahmen ist das umschließende Rechteck aller Kreise; ok ist false ohne Kreise.
func gedankenRahmen(kreise []Kreis) (Rechteck, bool) {
	if len(kreise) == 0 {
		return Rechteck{}, false
	}
	r := kreise[0].Rahmen()
	for _, k := range kreise[1:] {
		r = r.Vereint(k.Rahmen())
	}
	return r, true
}
