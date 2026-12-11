// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"
	"math"
	"slices"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Treffer liefert die Kennung des obersten Objekts, das den Originalpunkt p trifft; toleranz ist in Pixeln des
// Originals (Fenster-Toleranz durch Zoom). Oben liegt, was zuletzt eingefügt wurde. Spotlights kommen erst nach allen
// übrigen Objekten an die Reihe (ADR-0053 Nachtrag 4): Ein Klick in ihren hellen Bereich trifft zuerst, was dort
// sonst liegt, auch unter dem Spotlight.
func Treffer(objekte []document.Objekt, p document.Punkt, toleranz float64) (int, bool) {
	return trefferMit(objekte, p, toleranz, nil, nil)
}

// trefferMit ist Treffer; greifbar meldet zusätzlich Spotlights, die überall greifbar sind (ihr heller Bereich liegt
// im Verborgenen, ADR-0053 Nachtrag 4 Punkt 2). nil: keines. Mit d trifft ein Pfeil dort, wo er in der Ansicht steht
// (ADR-0023 Nachtrag 25): Zeiger und Pfeil werden in die Ansicht umgerechnet.
func trefferMit(objekte []document.Objekt, p document.Punkt, toleranz float64, greifbar func(document.Kasten) bool,
	d *document.Dokument) (int, bool) {
	for i := len(objekte) - 1; i >= 0; i-- {
		if !istSpotlight(objekte[i]) && trifftIn(d, objekte[i], p, toleranz) {
			return objekte[i].Kennung(), true
		}
	}
	for i := len(objekte) - 1; i >= 0; i-- {
		if k, ok := objekte[i].(document.Kasten); ok && k.Aussen && trifft(k, p, toleranz) {
			return k.Kennung(), true
		}
	}
	// Dritte Runde: ein verborgenes Spotlight erst, wenn auch kein Spotlight getroffen ist (Verify #411 V-2).
	for i := len(objekte) - 1; greifbar != nil && i >= 0; i-- {
		if k, ok := objekte[i].(document.Kasten); ok && k.Aussen && greifbar(k) {
			return k.Kennung(), true
		}
	}
	return 0, false
}

// treffer ist Treffer über die greifbaren Objekte der Sitzung (sichtbareObjekte) am Originalpunkt q.
func (s *Sitzung) treffer(q document.Punkt) (int, bool) {
	return trefferMit(s.sichtbareObjekte(), q, s.toleranz(), nil, s.D)
}

// trifftIn ist trifft im Dokument d: ein Pfeil in der Ansicht (ADR-0023 Nachtrag 25), alles andere im Original.
func trifftIn(d *document.Dokument, o document.Objekt, p document.Punkt, tol float64) bool {
	if pf, ok := o.(document.Pfeil); ok && d != nil {
		return trifft(d.PfeilAnsicht(pf), d.ZuAnsicht(p), tol)
	}
	return trifft(o, p, tol)
}

// trefferKontext ist treffer für den Rechtsklick: Ein Spotlight, dessen heller Bereich ganz im Verborgenen liegt,
// trifft zusätzlich jeder Punkt im sichtbaren Bild, an dem sonst nichts liegt — so bleibt es auf der Leinwand
// erreichbar (Löschen, Ausblenden), ohne dem Linksklick den Auswahlrahmen auf freier Fläche zu nehmen (ADR-0053
// Nachtrag 4 Punkt 2, F-1110 a).
func (s *Sitzung) trefferKontext(q document.Punkt) (int, bool) {
	// Halboffen wie die Pixel: Ein Punkt auf der oberen oder linken Kante eines sichtbaren Bereichs gehört dazu, einer
	// auf der unteren oder rechten nicht (Sichtbar verlangt bei einem Rechteck der Breite 0 einen Punkt echt innen, K-3).
	imBild := s.D.Sichtbar(document.Rechteck{Min: q, Max: q.Plus(document.Pt(randEps, randEps))})
	return trefferMit(s.sichtbareObjekte(), q, s.toleranz(), func(k document.Kasten) bool {
		return imBild && !s.D.SpotlightBereichSichtbar(k)
	}, s.D)
}

// VerborgenesSpotlight meldet, ob die Hauptauswahl ein Spotlight ist, dessen heller Bereich ganz im Verborgenen liegt
// (ADR-0053 Nachtrag 4 Punkt 2). Der Rechtsklick greift es überall auf freier Fläche; sein Kontextmenü trägt dann auch
// die Einträge des Bilds, sonst wären „Ganzes Bild“, Einfügen und Export per Rechtsklick nicht mehr erreichbar (K-1).
func (s *Sitzung) VerborgenesSpotlight() bool {
	o, ok := s.D.Objekt(s.Auswahl)
	k, ist := o.(document.Kasten)
	return ok && ist && k.Aussen && !s.D.SpotlightBereichSichtbar(k)
}

// randEps macht aus einem Punkt ein Rechteck, das Sichtbar halboffen prüft (trefferKontext).
const randEps = 1e-6

func trifft(o document.Objekt, p document.Punkt, tol float64) bool {
	if dr := document.DrehungVon(o); !dr.Null() {
		// Gedreht (ADR-0062 Punkt 2): der Punkt zurückgedreht gegen das ungedrehte Objekt (die Drehung ist starr, die
		// Toleranz bleibt).
		return trifft(document.Lokal(o), dr.Lokal(p), tol)
	}
	switch v := o.(type) {
	case document.Pfeil:
		// Schaft und Köpfe wie gezeichnet (document.Pfeil.Form, ADR-0021 Nachtrag 19).
		f := v.Form()
		hw := v.Strich.Breite / 2
		for i := 1; i < len(f.Schaft); i++ {
			if abstandZurStrecke(p, f.Schaft[i-1], f.Schaft[i]) <= hw+tol {
				return true
			}
		}
		if len(f.Schaft) == 1 && p.Minus(f.Schaft[0]).Laenge() <= hw+tol {
			return true
		}
		for _, k := range f.Koepfe {
			if imVieleck(p, k.Umriss(hw), tol) {
				return true
			}
		}
		return false
	case document.Kasten:
		if v.Aussen { // Spotlight: im hellen Bereich oder auf dem Rand, nicht in der dunklen Fläche (ADR-0053 Punkt 5)
			innen := v
			innen.Aussen, innen.Fuellung = false, color.NRGBA{A: 255}
			return trifft(innen, p, tol)
		}
		if v.Ellipse() { // ADR-0047 Punkt 3: mit Füllung im Oval, sonst auf dem Strich
			return trifftEllipse(v, p, tol)
		}
		r := v.Bereich
		halb := v.Strich.Breite/2 + tol
		aussen := document.Rechteck{Min: r.Min.Minus(document.Pt(halb, halb)), Max: r.Max.Plus(document.Pt(halb, halb))}
		if !aussen.Enthaelt(p) {
			return false
		}
		if v.Fuellung.A > 0 {
			return true
		}
		innen := document.Rechteck{Min: r.Min.Plus(document.Pt(halb, halb)), Max: r.Max.Minus(document.Pt(halb, halb))}
		return innen.Min.X >= innen.Max.X || innen.Min.Y >= innen.Max.Y || !innen.Enthaelt(p)
	case document.Lupe: // Quelle, Ziel oder Verbindungslinie (ADR-0033 Punkt 8)
		_, ok := lupenTeil(v, p, tol)
		return ok
	case document.Vieleck: // mit Füllung innen (Windungszahl), sonst am Strich (ADR-0065 Punkt 2)
		return v.Fuellung.A > 0 && v.Enthaelt(p) || v.AmStrich(p, tol)
	case document.Freihand: // auf dem Strich (ADR-0049)
		pts, hw := v.Punkte(), v.Strich.Breite/2
		if v.Flaeche { // Fläche (ADR-0063 Nachtrag 4): innen oder am Umriss
			if document.VieleckEnthaelt(pts, p) {
				return true
			}
			pts, hw = append(slices.Clone(pts), pts[0]), 0
		}
		if !v.Grenzen().Enthaelt(p) && len(pts) > 0 {
			r := v.Grenzen()
			if p.X < r.Min.X-tol || p.X > r.Max.X+tol || p.Y < r.Min.Y-tol || p.Y > r.Max.Y+tol {
				return false
			}
		}
		for i := 1; i < len(pts); i++ {
			if abstandZurStrecke(p, pts[i-1], pts[i]) <= hw+tol {
				return true
			}
		}
		return false
	case document.Stempel: // der ganze Bereich (ADR-0052 Punkt 6)
		b := v.Bereich
		return document.Rechteck{Min: b.Min.Minus(document.Pt(tol, tol)), Max: b.Max.Plus(document.Pt(tol, tol))}.Enthaelt(p)
	case document.Nummer:
		if p.Minus(v.Mitte).Laenge() <= v.Radius+tol {
			return true
		}
		// Ziffern, die über den Kreis hinausragen (ab drei Stellen), zählen mit (F-172).
		if z, ok := document.NummerTinte(v); ok {
			return document.Rechteck{Min: z.Min.Minus(document.Pt(tol, tol)), Max: z.Max.Plus(document.Pt(tol, tol))}.Enthaelt(p)
		}
		return false
	case document.Text:
		if v.Spitze != nil && v.Blasenform != document.BlaseEckig {
			// Runde Blase (F-1071): der Körper statt seines Rahmens, dessen Ecken leer sind; Dreieck und Spitze wie unten,
			// bei der Gedankenblase die Kreise der Spitze (ADR-0051 Nachtrag 3).
			return v.ImKoerper(p, tol) || v.Enthaelt(p) || p.Minus(*v.Spitze).Laenge() <= tol || v.ImGedankenkreis(p, tol)
		}
		g := v.Grenzen()
		if (document.Rechteck{Min: g.Min.Minus(document.Pt(tol, tol)), Max: g.Max.Plus(document.Pt(tol, tol))}).Enthaelt(p) {
			return true
		}
		// Sprechblase: das Dreieck bis zur Spitze zählt mit (ADR-0021 Nachtrag 13 Punkt 4), die Spitze selbst mit Toleranz.
		return v.Spitze != nil && (v.Enthaelt(p) || p.Minus(*v.Spitze).Laenge() <= tol)
	default:
		g := o.Grenzen()
		return document.Rechteck{Min: g.Min.Minus(document.Pt(tol, tol)), Max: g.Max.Plus(document.Pt(tol, tol))}.Enthaelt(p)
	}
}

// trifftEllipse: mit Füllung im Umriss (oder höchstens halbe Strichbreite plus tol davon), ohne Füllung nur in diesem
// Abstand vom Umriss (ADR-0047 Punkt 3).
func trifftEllipse(k document.Kasten, p document.Punkt, tol float64) bool {
	halb := k.Strich.Breite/2 + tol
	r := k.Bereich
	aussen := document.Rechteck{Min: r.Min.Minus(document.Pt(halb, halb)), Max: r.Max.Plus(document.Pt(halb, halb))}
	if !aussen.Enthaelt(p) {
		return false
	}
	if k.Fuellung.A > 0 && document.EllipseEnthaelt(r, p) {
		return true
	}
	u := document.EllipsenUmriss(r)
	for i := range u {
		if abstandZurStrecke(p, u[i], u[(i+1)%len(u)]) <= halb {
			return true
		}
	}
	return false
}

// imVieleck meldet, ob p im einfachen Vieleck u liegt oder höchstens tol von seinem Rand.
func imVieleck(p document.Punkt, u []document.Punkt, tol float64) bool {
	innen := false
	for i, j := 0, len(u)-1; i < len(u); j, i = i, i+1 {
		a, b := u[i], u[j]
		if (a.Y > p.Y) != (b.Y > p.Y) && p.X < (b.X-a.X)*(p.Y-a.Y)/(b.Y-a.Y)+a.X {
			innen = !innen
		}
		if abstandZurStrecke(p, a, b) <= tol {
			return true
		}
	}
	return innen
}

func abstandZurStrecke(p, a, b document.Punkt) float64 {
	ab := b.Minus(a)
	l2 := ab.X*ab.X + ab.Y*ab.Y
	if l2 == 0 {
		return p.Minus(a).Laenge()
	}
	t := ((p.X-a.X)*ab.X + (p.Y-a.Y)*ab.Y) / l2
	t = math.Max(0, math.Min(1, t))
	return p.Minus(a.Plus(ab.Mal(t))).Laenge()
}

// Verschiebe liefert das um d verschobene Objekt (gleiche Kennung). Unbekannte Arten bleiben unverändert.
func Verschiebe(o document.Objekt, d document.Punkt) document.Objekt {
	switch v := o.(type) {
	case document.Pfeil:
		v.A, v.B, v.K = v.A.Plus(d), v.B.Plus(d), v.K.Plus(d)
		return v
	case document.Kasten:
		v.Bereich = document.Rechteck{Min: v.Bereich.Min.Plus(d), Max: v.Bereich.Max.Plus(d)}
		return v
	case document.Text:
		v.Ort = v.Ort.Plus(d)
		if v.Spitze != nil { // Schild und Spitze gemeinsam; ein neuer Zeiger, der alte gehört dem Rückgängig-Stand
			sp := v.Spitze.Plus(d)
			v.Spitze = &sp
		}
		return v
	case document.Nummer:
		v.Mitte = v.Mitte.Plus(d)
		return v
	case document.Stempel:
		return v.Verschoben(d)
	case document.Freihand: // ein neuer Zug, der alte gehört dem Rückgängig-Stand
		return v.Verschoben(d)
	case document.Vieleck: // ebenso neue Ecken (ADR-0065 Punkt 4)
		return v.Verschoben(d)
	case document.Lupe: // beide Rechtecke; einen Teil allein verschiebt zieheLupenTeil
		v.Quelle = document.Rechteck{Min: v.Quelle.Min.Plus(d), Max: v.Quelle.Max.Plus(d)}
		v.Ziel = document.Rechteck{Min: v.Ziel.Min.Plus(d), Max: v.Ziel.Max.Plus(d)}
		return v
	}
	return o
}
