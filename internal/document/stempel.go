// SPDX-License-Identifier: GPL-3.0-or-later

package document

// Stempel (ADR-0052): ein Zeichen aus dem eigenen Satz (icons.Stempel), mit oder ohne Plakette, im Bereich. Eine
// Rechnung (StempelTeile) für Renderer, Editor, SVG-Export und Budget; der Treffer ist der ganze Bereich.

import (
	"fmt"
	"image/color"

	"github.com/Andiministrator/schnapp/internal/icons"
)

// MinStempel ist die kleinste Seite eines Stempels in Pixeln des Originals.
const MinStempel = 4

// stempelZeichenAnteil ist die Größe des Zeichens auf einer runden Plakette, im Verhältnis zum Bereich.
const stempelZeichenAnteil = 0.6

// Stempel ist ein Stempelzeichen im Bereich; Grund mit A = 0 heißt „ohne Plakette“.
type Stempel struct {
	Ebene
	ID      int
	Name    string // Name des Zeichens (icons.Stempel); unbekannt: das Zeichen „question“, der Name bleibt
	Bereich Rechteck
	Farbe   color.NRGBA // das Zeichen
	Grund   color.NRGBA // die Plakette
	// Drehung in Grad im Uhrzeigersinn um die Mitte des Bereichs, in (−180, 180] (ADR-0062). StempelTeile bleiben im
	// ungedrehten Bereich.
	Drehung float64
}

func (s Stempel) Kennung() int { return s.ID }

// Grenzen ist der Bereich, gedreht das achsparallele Rechteck um den gedrehten Bereich (ADR-0062 Punkt 2).
func (s Stempel) Grenzen() Rechteck        { return DrehungVon(s).Huelle(s.Bereich) }
func (s Stempel) mitKennung(id int) Objekt { s.ID = id; return s }
func (s Stempel) mitEbene(e Ebene) Objekt  { s.Ebene = e; return s }

// Verschoben liefert s um d verschoben.
func (s Stempel) Verschoben(d Punkt) Stempel {
	s.Bereich = Rechteck{Min: s.Bereich.Min.Plus(d), Max: s.Bereich.Max.Plus(d)}
	return s
}

func (s Stempel) pruefe() error {
	b := s.Bereich
	if !endlich(b.Min.X, b.Min.Y, b.Max.X, b.Max.Y) || b.Breite() < MinStempel || b.Hoehe() < MinStempel ||
		!StempelNameGueltig(s.Name) {
		return fmt.Errorf("document: Stempel mit ungültigen Werten")
	}
	if err := pruefeDrehung(s.Drehung); err != nil {
		return err
	}
	return s.Ebene.pruefe()
}

// StempelNameGueltig meldet, ob name ein zulässiger Name eines Stempelzeichens ist: 1 bis MaxStempelName Zeichen aus
// a–z, 0–9 und „-“ (F-1095: keine Steuer- oder Bidi-Zeichen in Datei, Ebenenliste und tools.ini).
func StempelNameGueltig(name string) bool {
	if len(name) == 0 || len(name) > MaxStempelName {
		return false
	}
	for _, r := range name {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
			return false
		}
	}
	return true
}

// MaxStempelName ist die größte Länge eines Stempelnamens in Bytes.
const MaxStempelName = 64

// plaketteSchritte begrenzt die Schritte je Viertel der runden Plakette (F-1091): Die Plakette ist Fläche ohne Strich;
// 64 Schritte halten selbst riesige Stempel bei 256 Punkten, ohne dass ein Bogen bei üblicher Größe eckig wirkt.
const plaketteSchritte = 64

// PlaketteRund meldet, ob s eine runde Plakette zeigt (Grund sichtbar, Zeichen nicht „warning“): Der SVG-Export
// schreibt sie als <ellipse> (F-1091).
func PlaketteRund(s Stempel) bool {
	z, _ := icons.StempelNach(s.Name)
	return s.Grund.A > 0 && z.Plakette == icons.PlaketteKreis
}

// StempelTeil ist ein gefülltes Vieleck eines Stempels im Original: die Plakette (Grund) oder ein Teil des Zeichens.
type StempelTeil struct {
	Punkte []Punkt
	Grund  bool // in der Farbe der Plakette, sonst in der des Zeichens
}

// StempelTeile liefert Plakette (falls Grund sichtbar) und Zeichen von s als Vielecke im Original, alle gegen den
// Uhrzeigersinn gleich ausgerichtet. Seit F-1097 überlappen die Teile nicht mehr; die gleiche Ausrichtung sichert
// trotzdem, dass die Füllung nach Nicht-Null ihre Vereinigung ergibt.
func StempelTeile(s Stempel) []StempelTeil {
	z, _ := icons.StempelNach(s.Name)
	b := s.Bereich
	sx, sy := b.Breite()/icons.Raster, b.Hoehe()/icons.Raster
	abb := func(p icons.Punkt, anteil float64) Punkt {
		// anteil < 1: um die Mitte des Rasters verkleinert
		x := icons.Raster/2 + (p.X-icons.Raster/2)*anteil
		y := icons.Raster/2 + (p.Y-icons.Raster/2)*anteil
		return Pt(b.Min.X+x*sx, b.Min.Y+y*sy)
	}
	var teile []StempelTeil
	anteil := 1.0
	zeichen := z.Zeichen
	if s.Grund.A > 0 {
		switch z.Plakette {
		case icons.PlaketteDreieck:
			var pts []Punkt
			for _, p := range icons.WarnDreieck {
				pts = append(pts, abb(p, 1))
			}
			teile = append(teile, StempelTeil{Punkte: gleichGerichtet(pts), Grund: true})
		default:
			var umriss []Punkt
			for _, v := range ellipsenViertel(b, plaketteSchritte) {
				umriss = append(umriss, v[:len(v)-1]...)
			}
			teile = append(teile, StempelTeil{Punkte: gleichGerichtet(umriss), Grund: true})
			anteil = stempelZeichenAnteil
		}
	} else {
		zeichen = append(append([]icons.Teil{}, z.Rand...), z.Zeichen...)
	}
	for _, t := range zeichen {
		pts := make([]Punkt, len(t.Punkte))
		for i, p := range t.Punkte {
			pts[i] = abb(p, anteil)
		}
		teile = append(teile, StempelTeil{Punkte: gleichGerichtet(pts)})
	}
	return teile
}

// gleichGerichtet dreht v so, dass seine Fläche (y nach unten) positiv ist.
func gleichGerichtet(v []Punkt) []Punkt {
	a := 0.0
	for i, p := range v {
		q := v[(i+1)%len(v)]
		a += p.X*q.Y - q.X*p.Y
	}
	if a >= 0 {
		return v
	}
	r := make([]Punkt, len(v))
	for i, p := range v {
		r[len(v)-1-i] = p
	}
	return r
}

// StempelPunkte ist die Zahl der Punkte aller Teile von s (Trockenlauf).
func StempelPunkte(s Stempel) int {
	n := 0
	for _, t := range StempelTeile(s) {
		n += len(t.Punkte)
	}
	return n
}

// Enthaelt meldet, ob p im Bereich von s liegt (Treffer: der ganze Bereich, auch ohne Plakette); gedreht wird p in den
// ungedrehten Bereich zurückgedreht (ADR-0062 Punkt 2).
func (s Stempel) Enthaelt(p Punkt) bool { return s.Bereich.Enthaelt(DrehungVon(s).Lokal(p)) }
