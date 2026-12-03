// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image/color"
	"math"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Rand eines Objekts (ADR-0021 Nachtrag 31, Karten #429, #430): eine Umrandung außen um die ganze Gestalt, als eine
// Deckung in der Randfarbe unter dem Objekt, in derselben Ebene. Die Gestalt sind die Teile, mit denen Renderer und
// Editor das Objekt füllen; der Rand ist die Vereinigung jedes Teils mit seinem Umriss, gestrichen mit der doppelten
// Randbreite (runde Ecken) — also die Gestalt um die Randbreite nach außen gewachsen. Striche wachsen dabei als ein
// Linienstrich mit halber Breite plus Randbreite (dieselbe Fläche), nicht Teil für Teil: Gewachsene Nachbarteile hätten
// fast gleiche Außenkanten, deren Kantenglättung sich zu einer gezackten Kante addierte. Renderer und Editor füllen
// dieselben Teile (ZerlegeRand); alle laufen gleich herum, eine Füllung deckt ihre Vereinigung einmal. Der SVG-Export
// drückt dieselbe Fläche in Elementen aus (fileformat/rand.go).

// RandZerlegung sind die Teile des Rands eines Objekts (Original).
type RandZerlegung struct {
	Farbe color.NRGBA
	Teile [][]document.Punkt // in einer Füllung, gleich herum
	// Kreise (Schritt-Nummer): Mitte und Radius, gefüllt in derselben Füllung wie die Teile.
	Kreise []document.Kreis
	// Huelle umschließt Teile und Kreise (für die Suche nach sichtbaren Bereichen).
	Huelle document.Rechteck
	// ls ist der Linienstrich eines vollen Strichs ohne Köpfe (Freihand, Linie): sein Rand ist der Strich mit
	// halber Breite hw + Randbreite; er läuft dann über die Bereichssuche des Strichs (strichJeStueckMit) mit Suche.
	ls    linienStrich
	Suche float64
}

// Leer meldet, ob es nichts zu zeichnen gibt.
func (r RandZerlegung) Leer() bool { return len(r.Teile) == 0 && len(r.Kreise) == 0 }

// ZerlegeRand zerlegt den Rand von o (ADR-0021 Nachtrag 31 Punkt 2). Ohne Rand (aus oder Objekt ohne Rand) ist die
// Zerlegung leer. nurSpitze: von einer Sprechblase ist nur die Spitze sichtbar (Dokument.NurSpitzeSichtbar), der Rand
// umgibt dann nur das, was gezeichnet wird.
func ZerlegeRand(o document.Objekt, nurSpitze bool) RandZerlegung {
	r, ok := document.RandVon(o)
	b := document.RandBreite(o)
	if !ok || !r.An() || !(b > 0) {
		return RandZerlegung{}
	}
	z := RandZerlegung{Farbe: r.Farbe}
	switch v := o.(type) {
	case document.Pfeil:
		if !(v.Strich.Breite > 0) {
			return RandZerlegung{}
		}
		hw := v.Strich.Breite / 2
		f := v.Form()
		schaft := len(f.Schaft) >= 2 && f.TB > f.TA
		voll := v.Strich.Art == document.StrichVoll
		if schaft && voll && len(f.Koepfe) == 0 {
			// Linie: der Rand ist der Strich mit halber Breite hw + b (Vereinigung der Teile um b gewachsen, genau).
			z.mitStrich(f.Schaft, hw+b)
			break
		}
		if schaft && voll {
			// Schaft mit geraden Enden, halbe Breite hw + b; freie Enden rund (die Kappe um b gewachsen), Enden mit Kopf
			// gerade: ihre Kante liegt im gewachsenen Kopf. Ein Linienstrich statt jedes Teil einzeln gewachsen: Die
			// gewachsenen Teile lägen mit fast gleichen Außenkanten übereinander, ihre Kantenglättung addierte sich zu
			// einer gezackten Kante.
			z.Teile = append(z.Teile, zerlegeLinie(f.Schaft, false, hw+b, false).teile...)
			anfang, ende := true, true
			for _, k := range f.Koepfe {
				if k.AmAnfang {
					anfang = false
				} else {
					ende = false
				}
			}
			if anfang {
				z.Kreise = append(z.Kreise, document.Kreis{Mitte: f.Schaft[0], Radius: hw + b})
			}
			if ende {
				z.Kreise = append(z.Kreise, document.Kreis{Mitte: f.Schaft[len(f.Schaft)-1], Radius: hw + b})
			}
		} else if schaft {
			ls := randMusterLinie(document.StrichAbschnitte(f.Schaft, v.Strich.Art, v.Strich.Breite), hw, b)
			if len(f.Koepfe) == 0 { // gemusterte Linie: über die Bereichssuche wie der Strich (F-1343)
				z.ls, z.Teile, z.Suche = ls, ls.teile, hw+b+1
				break
			}
			z.Teile = append(z.Teile, ls.teile...)
		}
		for _, k := range f.Koepfe {
			z.Teile = append(z.Teile, gewachsen([][]document.Punkt{k.Umriss(hw)}, b)...)
			if schaft && v.Strich.Art == document.StrichGepunktet {
				// Die halbe Scheibe hinter dem Kopf (ZerlegePfeil), um b gewachsen, aufgerundet zur ganzen Scheibe: ihre
				// vordere Hälfte liegt im gewachsenen Kopf.
				z.Kreise = append(z.Kreise, document.Kreis{Mitte: k.Schaftende, Radius: hw + b})
			}
		}
	case document.Freihand:
		if !(v.Strich.Breite > 0) {
			return RandZerlegung{}
		}
		if v.Strich.Art == document.StrichVoll {
			z.mitStrich(v.Punkte(), v.Strich.Breite/2+b)
			break
		}
		// Gemustert über die Bereichssuche wie der Strich: Über vielen Nähten kopierte sonst jeder Bereich alle Teile
		// (Kritik #429 K-3, F-1343).
		hw := v.Strich.Breite / 2
		z.ls = randMusterLinie(document.StrichAbschnitte(v.Punkte(), v.Strich.Art, v.Strich.Breite), hw, b)
		z.Teile, z.Suche = z.ls.teile, hw+b+1
	case document.Nummer:
		z.Kreise = []document.Kreis{{Mitte: v.Mitte, Radius: v.Radius + b}}
	case document.Text:
		gestalt := document.TextGestalt(v, nurSpitze)
		if v.Hintergrund.A > 0 {
			z.Teile = gewachsen(gestalt, b)
		} else {
			// Ohne Füllung ein Rahmen um das leere Schild (Punkt 3): der Ring um den Umriss, so breit wie der Rand
			// (halb innen, halb außen), nicht die ganze Fläche.
			for _, g := range gestalt {
				z.Teile = append(z.Teile, neuerLinienStrich(g, true, b/2).teile...)
			}
		}
	default:
		return RandZerlegung{}
	}
	z.Huelle = randHuelle(z)
	return z
}

// mitStrich setzt den Rand als Linienstrich der halben Breite hw um pts.
func (z *RandZerlegung) mitStrich(pts []document.Punkt, hw float64) {
	z.ls = neuerLinienStrich(pts, false, hw)
	z.Teile = z.ls.teile
	z.Suche = hw + 1
}

// randMusterLinie ist der Rand eines gemusterten Strichs (halbe Breite hw) als ein Linienstrich mit Lücken wie
// musterLinie: jeder Strich mit halber Breite hw + b und geraden Enden, an jedem Ende als Gelenk die Kante des geraden
// Endes um b gewachsen (eine Kapsel), jeder Punkt eine Scheibe vom Radius hw + b. Das ist die Vereinigung der Teile des
// Musters um b gewachsen; als Linienstrich läuft er über dieselbe Bereichssuche wie der Strich (strichJeStueckMit).
func randMusterLinie(m document.Strichmuster, hw, b float64) linienStrich {
	var ls linienStrich
	dazu := func(sub linienStrich) {
		if len(ls.pts) > 0 {
			ls.strecke = append(ls.strecke, -1)
		}
		bt := len(ls.teile)
		ls.teile = append(ls.teile, sub.teile...)
		ls.pts = append(ls.pts, sub.pts...)
		for _, i := range sub.strecke {
			ls.strecke = append(ls.strecke, i+bt)
		}
		for k, g := range sub.gelenk {
			if g >= 0 {
				g += bt
			}
			ls.gelenk = append(ls.gelenk, g)
			ls.gefaltet = append(ls.gefaltet, k < len(sub.gefaltet) && sub.gefaltet[k])
		}
	}
	for _, st := range m.Striche {
		sub := zerlegeLinie(st, false, hw+b, false)
		n := len(sub.pts)
		if n < 2 {
			continue // ein Strich ohne Länge ist keiner (musterLinie)
		}
		for _, e := range [][3]int{{0, 1, 0}, {n - 1, n - 2, n - 1}} {
			p, q := sub.pts[e[0]], sub.pts[e[1]]
			d := p.Minus(q)
			nrm := document.Pt(-d.Y, d.X).Mal(hw / d.Laenge())
			sub.gelenk[e[2]] = len(sub.teile)
			sub.teile = append(sub.teile, kapsel(p.Minus(nrm), p.Plus(nrm), b))
		}
		dazu(sub)
	}
	for _, p := range m.Punkte {
		dazu(zerlegeLinie([]document.Punkt{p}, false, hw+b, true))
	}
	return ls
}

// kapsel ist die Strecke a–c um r gewachsen (Rechteck mit Halbkreisen an den Enden) als ein Vieleck.
func kapsel(a, c document.Punkt, r float64) []document.Punkt {
	d := c.Minus(a)
	l := d.Laenge()
	if !(l > 0) {
		return kreis(a, r)
	}
	u := d.Mal(1 / l)
	n := document.Pt(-u.Y, u.X)
	k := max(4, kreisEcken(r)/2)
	pts := make([]document.Punkt, 0, 2*(k+1))
	for i := 0; i <= k; i++ { // um c von +n über +u nach −n
		w := math.Pi * float64(i) / float64(k)
		pts = append(pts, c.Plus(n.Mal(r*math.Cos(w))).Plus(u.Mal(r*math.Sin(w))))
	}
	for i := 0; i <= k; i++ { // um a von −n über −u nach +n
		w := math.Pi * float64(i) / float64(k)
		pts = append(pts, a.Minus(n.Mal(r*math.Cos(w))).Minus(u.Mal(r*math.Sin(w))))
	}
	return pts
}

// AlleTeile sind Teile und Kreise als Vielecke (die Kreise wie der Renderer sie füllt), für eine Füllung im Editor.
func (r RandZerlegung) AlleTeile() [][]document.Punkt {
	alle := append([][]document.Punkt{}, r.Teile...)
	for _, k := range r.Kreise {
		alle = append(alle, kreis(k.Mitte, k.Radius))
	}
	return alle
}

// gewachsen liefert die Teile samt ihrem Umriss, gestrichen mit halber Breite b (je Teil das Teil selbst und die Teile
// des geschlossenen Linienstrichs um es).
func gewachsen(teile [][]document.Punkt, b float64) [][]document.Punkt {
	var aus [][]document.Punkt
	for _, t := range teile {
		if len(t) < 3 {
			continue
		}
		aus = append(aus, t)
		aus = append(aus, neuerLinienStrich(t, true, b).teile...)
	}
	return aus
}

func randHuelle(z RandZerlegung) document.Rechteck {
	var h document.Rechteck
	erst := true
	dazu := func(r document.Rechteck) {
		if erst {
			h, erst = r, false
			return
		}
		h = h.Vereint(r)
	}
	for _, t := range z.Teile {
		for _, p := range t {
			dazu(document.Rechteck{Min: p, Max: p})
		}
	}
	for _, k := range z.Kreise {
		dazu(k.Rahmen())
	}
	return h
}

// rand zeichnet den Rand von o unter das Objekt (in derselben Ebene, vor objekt). Die Teile zählen im Trockenlauf wie
// die einer Ellipse; gefüllt wird je sichtbarem Bereich und auf ihn beschnitten wie das Objekt (Punkt 5).
func (z zeichner) randZeichnen(o document.Objekt) {
	nurSpitze := false
	if t, ok := o.(document.Text); ok {
		nurSpitze = z.d.NurSpitzeSichtbar(t)
	}
	// Gedreht (ADR-0062 Punkt 3): zerlegt im ungedrehten Rahmen, danach jeder Punkt gedreht.
	rz := ZerlegeRand(document.Lokal(o), nurSpitze).gedreht(document.DrehungVon(o))
	if rz.Leer() {
		return
	}
	punkte := len(rz.Kreise)
	for _, t := range rz.Teile {
		punkte += len(t)
	}
	z.ellipsenKosten(punkte)
	if len(rz.ls.teile) > 0 {
		z.strichJeStueckMit(rz.ls, document.Strich{Farbe: rz.Farbe, Breite: 2 * (rz.Suche - 1)}, rz.Suche)
		return
	}
	z.jeStueck(document.Rechteck{Min: rz.Huelle.Min.Minus(document.Pt(1, 1)), Max: rz.Huelle.Max.Plus(document.Pt(1, 1))},
		func(zs zeichner, abb func(document.Punkt) document.Punkt) {
			if zs.abgebrochen() { // Trockenlauf über dem Budget: die übrigen Bereiche nicht mehr kopieren (F-1343)
				return
			}
			teile := make([][]document.Punkt, len(rz.Teile))
			for i, t := range rz.Teile {
				teile[i] = make([]document.Punkt, len(t))
				for j, p := range t {
					teile[i][j] = abb(p)
				}
			}
			kreise := make([]kreisform, len(rz.Kreise))
			for i, k := range rz.Kreise {
				kreise[i] = kreisform{abb(k.Mitte), k.Radius}
			}
			zs.fuelle(teile, kreise, rz.Farbe)
		})
}
