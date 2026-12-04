// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"fmt"
	"image/color"
	"math"
)

// Rand ist die Umrandung eines Objekts (ADR-0021 Nachtrag 31, Karten #429, #430): außen um die ganze Gestalt, unter
// der Füllung. Ihn tragen Pfeil (auch als Linie), Freihand, Text (Schild, mit Spitze Körper und Spitze) und Nummer
// (Kreis); Textmarker nicht. Nullwert: kein Rand.
type Rand struct {
	Farbe color.NRGBA // Deckkraft 0: kein Rand
	// Breite in Pixeln des Originals; 0 heißt automatisch (RandAuto).
	Breite float64
}

// MaxRand ist die größte einstellbare Breite in Pixeln bei Faktor 1 (Regler der Leiste); mal KantenFaktor des Bilds.
const MaxRand = 16

// MinRand ist die kleinste gesetzte Breite (0 heißt automatisch): Eine Breite nahe 0 zeichnete nur die Gestalt selbst
// in der Randfarbe unter das Objekt, ein Farbsaum an den geglätteten Kanten (Kritik #429 K-6, F-1346).
const MinRand = 0.01

// An meldet, ob der Rand gezeichnet wird.
func (r Rand) An() bool { return r.Farbe.A > 0 }

func (r Rand) pruefe() error {
	if !groesse(r.Breite) || r.Breite < 0 || r.Breite > 0 && r.Breite < MinRand {
		return fmt.Errorf("document: Randbreite ungültig: %v", r.Breite)
	}
	return nil
}

// RandVon liefert den Rand von o und ob o einen tragen kann (Pfeil, Freihand, Text, Nummer; Textmarker nicht).
func RandVon(o Objekt) (Rand, bool) {
	switch v := o.(type) {
	case Pfeil:
		return v.Rand, !v.Multipliziert()
	case Freihand:
		return v.Rand, !v.Multipliziert() && !v.Flaeche // die Fläche hat keinen Rand (ADR-0063 Nachtrag 4)
	case Text:
		return v.Rand, true
	case Nummer:
		return v.Rand, true
	}
	return Rand{}, false
}

// MitRand liefert o mit dem Rand r (false: o trägt keinen Rand, o unverändert).
func MitRand(o Objekt, r Rand) (Objekt, bool) {
	switch v := o.(type) {
	case Pfeil:
		if v.Multipliziert() {
			return o, false
		}
		v.Rand = r
		return v, true
	case Freihand:
		if v.Multipliziert() || v.Flaeche {
			return o, false
		}
		v.Rand = r
		return v, true
	case Text:
		v.Rand = r
		return v, true
	case Nummer:
		v.Rand = r
		return v, true
	}
	return o, false
}

// RandAuto ist die automatische Breite des Rands von o (ADR-0021 Nachtrag 31 Punkt 2): Pfeil, Linie und Freihand
// Strich/3, Text Schriftgrad/12, Nummer Durchmesser/16, jeweils auf ganze Pixel gerundet und mindestens 1.
func RandAuto(o Objekt) float64 {
	var b float64
	switch v := o.(type) {
	case Pfeil:
		b = v.Strich.Breite / 3
	case Freihand:
		b = v.Strich.Breite / 3
	case Text:
		b = v.Schriftgrad / 12
	case Nummer:
		b = 2 * v.Radius / 16
	default:
		return 0
	}
	return math.Max(1, math.Round(b))
}

// RandBreite ist die wirksame Breite des Rands von o in Pixeln des Originals; 0 ohne Rand.
func RandBreite(o Objekt) float64 {
	r, ok := RandVon(o)
	if !ok || !r.An() {
		return 0
	}
	if r.Breite > 0 {
		return r.Breite
	}
	return RandAuto(o)
}

// TextGestalt sind die Umrisse, die die Gestalt des Texts v ausmachen (Original): mit Spitze der Körper samt Dreieck
// (Sprechblase) bzw. ohne Dreieck der Körper, sonst das Schild; dazu die Kreise einer Gedankenblase. nurSpitze: nur
// das Dreieck und die Kreise (wie Renderer und Editor dann zeichnen). Gedreht (ADR-0062) im ungedrehten Rahmen: Die
// Rechnungen darunter rechnen alle dort.
func TextGestalt(v Text, nurSpitze bool) [][]Punkt {
	var g [][]Punkt
	sa, sp, sb, dreieck := v.Spitzendreieck()
	switch {
	case nurSpitze:
		if dreieck {
			g = append(g, []Punkt{sa, sp, sb})
		}
	case dreieck:
		g = append(g, Sprechblase(v))
	case v.Spitze != nil && v.Blasenform != BlaseEckig:
		g = append(g, Blasenkoerper(v))
	default:
		r := v.lokalGrenzen()
		g = append(g, []Punkt{r.Min, Pt(r.Max.X, r.Min.Y), r.Max, Pt(r.Min.X, r.Max.Y)})
	}
	_, kreise := v.Gedankenkreise()
	return append(g, kreise...)
}
