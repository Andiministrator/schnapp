// SPDX-License-Identifier: GPL-3.0-or-later

package document

// Spotlight (ADR-0053): ein Kasten mit Aussen, dessen Füllung außerhalb seines Umrisses bis an den Rand des Bilds liegt.
// Eine Rechnung der Fläche für Renderer, Editor und SVG-Export.

import "math"

// KastenUmriss ist der Umriss des Kastens k im Original: die Ellipse (ADR-0047), das Rechteck mit wirksamem Eckradius
// oder die vier Ecken. Ein Bereich ohne Fläche liefert die vier (zusammenfallenden) Ecken.
func KastenUmriss(k Kasten) []Punkt {
	b := R(k.Bereich.Min, k.Bereich.Max)
	if k.Ellipse() {
		return EllipsenUmriss(b)
	}
	return RundesRechteck(b, k.Eckradius)
}

// flaecheVorzeichen ist die doppelte vorzeichenbehaftete Fläche des geschlossenen Linienzugs pts (Schnürsenkelformel).
func flaecheVorzeichen(pts []Punkt) float64 {
	s := 0.0
	for i, p := range pts {
		q := pts[(i+1)%len(pts)]
		s += p.X*q.Y - q.X*p.Y
	}
	return s
}

// SpotlightFlaeche ist die abgedunkelte Fläche eines Spotlights mit dem Umriss umriss (KastenUmriss) über dem Rechteck
// rahmen (ADR-0053 Punkt 3): ein Ring aus rahmen vereint mit der Hülle des Umrisses und der Umriss in Gegenrichtung.
// Nach der Regel „nonzero“ gefüllt ist die Windungszahl im Umriss 0 und überall sonst ±1; die Hülle gehört zum äußeren
// Ring, damit kein Teil des Umrisses außerhalb liegt (dort wäre die Windungszahl sonst ∓1 und die Fläche gefüllt).
// Ein Umriss ohne Fläche ist kein Loch: Dann liefert die Funktion nur den äußeren Ring.
func SpotlightFlaeche(rahmen Rechteck, umriss []Punkt) [][]Punkt {
	r := R(rahmen.Min, rahmen.Max)
	for _, p := range umriss {
		r = r.Vereint(Rechteck{Min: p, Max: p})
	}
	aussen := []Punkt{r.Min, Pt(r.Max.X, r.Min.Y), r.Max, Pt(r.Min.X, r.Max.Y)} // positive Fläche (y nach unten: im Uhrzeigersinn)
	f := flaecheVorzeichen(umriss)
	if len(umriss) < 3 || f == 0 {
		return [][]Punkt{aussen}
	}
	loch := make([]Punkt, len(umriss))
	if f > 0 { // gleiche Richtung wie aussen: umkehren
		for i, p := range umriss {
			loch[len(umriss)-1-i] = p
		}
	} else {
		copy(loch, umriss)
	}
	return [][]Punkt{aussen, loch}
}

// SpotlightEnthaelt meldet, ob p im hellen Bereich des Spotlights k liegt (Rand eingeschlossen): der Treffer
// (ADR-0053 Punkt 5).
func SpotlightEnthaelt(k Kasten, p Punkt) bool {
	b := R(k.Bereich.Min, k.Bereich.Max)
	if k.Ellipse() {
		return EllipseEnthaelt(b, p)
	}
	if !(p.X >= b.Min.X && p.X <= b.Max.X && p.Y >= b.Min.Y && p.Y <= b.Max.Y) {
		return false
	}
	rad := WirksamerEckradius(k.Eckradius, b.Breite(), b.Hoehe())
	if rad == 0 {
		return true
	}
	hb, hh := b.Breite()/2, b.Hoehe()/2
	dx := max(math.Abs(p.X-(b.Min.X+hb))-(hb-rad), 0)
	dy := max(math.Abs(p.Y-(b.Min.Y+hh))-(hh-rad), 0)
	return dx*dx+dy*dy <= rad*rad
}

// SpotlightForm ist die Form des Spotlights k in den Worten der Lupe (ADR-0053 Punkt 7): Ellipse, abgerundet (ein
// wirksamer Eckradius) oder Rechteck.
func SpotlightForm(k Kasten) Lupenform {
	b := R(k.Bereich.Min, k.Bereich.Max)
	switch {
	case k.Form == FormEllipse:
		return LupeEllipse
	case WirksamerEckradius(k.Eckradius, b.Breite(), b.Hoehe()) > 0:
		return LupeAbgerundet
	}
	return LupeRechteck
}

// MitSpotlightForm liefert k mit der Form f: Ellipse; abgerundet mit dem Eckradius LupenRundung · kürzere Seite (wie
// die Lupe, danach ein fester Radius wie beim Kasten); Rechteck ohne Eckradius.
func MitSpotlightForm(k Kasten, f Lupenform) Kasten {
	k.Form, k.Eckradius = FormRechteck, 0
	switch f {
	case LupeEllipse:
		k.Form = FormEllipse
	case LupeAbgerundet:
		b := R(k.Bereich.Min, k.Bereich.Max)
		k.Eckradius = LupenRundung * math.Min(b.Breite(), b.Hoehe())
	}
	return k
}

// SchattenWirkt meldet, ob der Schatten der Ebene von o gezeichnet wird: sichtbar und nicht an einem Spotlight. Ein
// Spotlight wirft keinen Schatten (ADR-0053 Nachtrag 1, F-1103 bis F-1105): Seine Fläche reicht bis an den Bildrand,
// ein Schatten liefe dort hell aus und kostete je Zug ein Bild über das ganze Bild.
func SchattenWirkt(o Objekt) bool {
	if k, ok := o.(Kasten); ok && k.Aussen {
		return false
	}
	return o.Ebenenwerte().Schatten.Sichtbar()
}
