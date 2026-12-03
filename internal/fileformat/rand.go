// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"fmt"
	"image"
	"math"
	"strings"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Rand eines Objekts im SVG (ADR-0021 Nachtrag 31 Punkt 6): die Angabe s:rand am Objekt, ab Version 10, und vor der
// Darstellung des Objekts eine Gruppe in der Randfarbe. Die Gruppe trägt die Deckkraft als opacity, damit Überlappungen
// nicht doppelt decken; ihre Elemente sind die Gestalt um die Randbreite gewachsen — Flächen gefüllt und mit der
// doppelten Breite gestrichen (runde Ecken), Striche mit der halben Breite plus Randbreite. Das ist dieselbe Fläche wie
// die Teile des Renderers (render.ZerlegeRand), in SVG-Elementen ausgedrückt.

// versionRand ist die erste Formatversion mit s:rand (ADR-0021 Nachtrag 31 Punkt 6).
const versionRand = 10

// randText ist der Wert von s:rand: Farbe, mit gesetzter Breite dahinter.
func randText(r document.Rand) string {
	v := farbeHex(r.Farbe)
	if r.Breite > 0 {
		v += " " + zahl(r.Breite)
	}
	return v
}

// randAttr schreibt s:rand, wenn o einen sichtbaren Rand trägt.
func (s *schreiber) randAttr(o document.Objekt) {
	if r, ok := document.RandVon(o); ok && r.An() {
		s.attr("s:rand", randText(r))
	}
}

// hatRand meldet, ob eines der Objekte einen Rand schreibt (Version 10).
func hatRand(objekte []document.Objekt) bool {
	for _, o := range objekte {
		if r, ok := document.RandVon(o); ok && r.An() {
			return true
		}
	}
	return false
}

// leseRand liest s:rand an o (ab Version 10; davor übergangen). Eine ungültige Angabe fällt weg (kein Schaden, der Rand
// fehlt); eine Breite über MaxRand mal Faktor des Bilds wird darauf begrenzt (ADR-0021 Nachtrag 31 Punkt 10).
func (l *leser) leseRand(o document.Objekt) document.Objekt {
	v, da := l.a["rand"]
	if !da || l.version < versionRand {
		return o
	}
	r, ok := randAusText(v, l.groesse)
	if !ok {
		return o
	}
	if neu, ok := document.MitRand(o, r); ok {
		return neu
	}
	return o
}

// randAusText liest den Wert von s:rand; g ist die Größe des Originals (für die Obergrenze der Breite).
func randAusText(v string, g image.Point) (document.Rand, bool) {
	f, b, mitBreite := strings.Cut(v, " ")
	c, ok := farbeAusText(f)
	if !ok {
		return document.Rand{}, false
	}
	r := document.Rand{Farbe: c}
	if mitBreite {
		w, ok := parseZahl(b)                                                 // Syntax 5.2 wie jede Zahl des Formats
		if !ok || math.IsNaN(w) || math.IsInf(w, 0) || w < document.MinRand { // §8.11: mindestens 0,01 (F-1346)
			return document.Rand{}, false
		}
		r.Breite = math.Min(w, document.MaxRand*float64(document.KantenFaktor(g)))
	}
	return r, true
}

// randDarstellung schreibt die Gruppe des Rands von o vor dessen Darstellung. nurSpitze: von der Sprechblase ist nur
// die Spitze sichtbar, der Rand umgibt nur sie (wie im Renderer; Lage und Maße des Schilds bleiben draußen, F-728).
func (s *schreiber) randDarstellung(o document.Objekt, nurSpitze bool) {
	r, ok := document.RandVon(o)
	b := document.RandBreite(o)
	if !ok || !r.An() || !(b > 0) {
		return
	}
	s.WriteString(`<g`)
	if r.Farbe.A < 255 {
		s.attr("opacity", zahl(float64(r.Farbe.A)/255))
	}
	farbe := fmt.Sprintf("#%02x%02x%02x", r.Farbe.R, r.Farbe.G, r.Farbe.B)
	s.attr("fill", farbe)
	s.attr("stroke", farbe)
	s.attr("stroke-linejoin", "round")
	s.attr("stroke-linecap", "round")
	s.WriteString(`>`)
	switch v := o.(type) {
	case document.Pfeil:
		s.randPfeil(v, b)
	case document.Freihand:
		hw := v.Strich.Breite / 2
		if v.Strich.Art == document.StrichVoll || s.rundlauf {
			s.randLinie(v.Punkte(), hw+b, false)
		} else {
			s.randMuster(document.StrichAbschnitte(v.Punkte(), v.Strich.Art, v.Strich.Breite), hw, b)
		}
	case document.Nummer:
		s.randKreis(v.Mitte, v.Radius+b)
	case document.Text:
		gestalt := document.TextGestalt(v, nurSpitze)
		if nurSpitze { // ohne gedrehte Gruppe geschrieben (F-1376): die Spitze schon gedreht
			gestalt = document.DrehungVon(v).Vielecke(gestalt)
		}
		for _, g := range gestalt {
			if v.Hintergrund.A > 0 {
				s.randFlaeche(g, b)
			} else {
				s.randRing(g, b) // ohne Füllung ein Rahmen um das leere Schild (Punkt 3)
			}
		}
	}
	s.WriteString(`</g>`)
}

// randPfeil schreibt den Rand eines Pfeils: der Schaft als Linienzug mit halber Breite hw+b, an Enden mit Kopf gerade
// (die Kante liegt im gewachsenen Kopf), an freien Enden rund; jeder Kopf als Fläche, um b gewachsen.
func (s *schreiber) randPfeil(v document.Pfeil, b float64) {
	if !(v.Strich.Breite > 0) {
		return
	}
	f := v.Form()
	hw := v.Strich.Breite / 2
	schaft := len(f.Schaft) >= 2 && f.TB > f.TA
	if v.Strich.Art != document.StrichVoll && !s.rundlauf && schaft {
		s.randMuster(document.StrichAbschnitte(f.Schaft, v.Strich.Art, v.Strich.Breite), hw, b)
	} else if schaft {
		s.randLinie(f.Schaft, hw+b, len(f.Koepfe) > 0)
		anfang, ende := true, true // freie Enden: runde Kappe
		for _, k := range f.Koepfe {
			if k.AmAnfang {
				anfang = false
			} else {
				ende = false
			}
		}
		if len(f.Koepfe) > 0 { // der Schaft ist gerade gestrichen: freie Enden einzeln rund
			if anfang {
				s.randKreis(f.Schaft[0], hw+b)
			}
			if ende {
				s.randKreis(f.Schaft[len(f.Schaft)-1], hw+b)
			}
		}
	}
	for _, k := range f.Koepfe {
		s.randFlaeche(k.Umriss(hw), b)
		if v.Strich.Art == document.StrichGepunktet && schaft && !s.rundlauf {
			s.randKreis(k.Schaftende, hw+b) // die halbe Scheibe hinter dem Kopf (render.ZerlegePfeil), aufgerundet
		}
	}
}

// randMuster schreibt den Rand eines gemusterten Strichs: jeder Strich mit halber Breite hw+b und geraden Enden, deren
// Kante um b gewachsen ist; jeder Punkt als Scheibe vom Radius hw+b.
func (s *schreiber) randMuster(m document.Strichmuster, hw, b float64) {
	for _, z := range m.Striche {
		if len(z) < 2 {
			continue
		}
		s.randLinie(z, hw+b, true)
		for _, e := range [][2]document.Punkt{{z[0], z[1]}, {z[len(z)-1], z[len(z)-2]}} {
			d := e[0].Minus(e[1])
			l := d.Laenge()
			if l < 1e-9 {
				continue
			}
			n := document.Pt(-d.Y/l, d.X/l).Mal(hw)
			s.randLinie([]document.Punkt{e[0].Minus(n), e[0].Plus(n)}, b, false)
		}
	}
	for _, p := range m.Punkte {
		s.randKreis(p, hw+b)
	}
}

// randPunkt rundet einen Punkt der Darstellung auf 1/100 Pixel (wie die Darstellung des Stempels, F-1091): Die
// Darstellung ist informativ, volle Genauigkeit machte das SVG nur länger.
func randPunkt(p document.Punkt) string {
	return punkt(document.Pt(math.Round(p.X*100)/100, math.Round(p.Y*100)/100))
}

func vieleckPfad(pts []document.Punkt, zu bool) string {
	var d strings.Builder
	for i, p := range pts {
		if i == 0 {
			d.WriteString("M" + randPunkt(p))
		} else {
			d.WriteString(" L" + randPunkt(p))
		}
	}
	if zu {
		d.WriteString(" Z")
	}
	return d.String()
}

// randLinie: Linienzug mit halber Breite hw, gerade (butt) oder rund an den Enden.
func (s *schreiber) randLinie(pts []document.Punkt, hw float64, gerade bool) {
	if len(pts) == 0 {
		return
	}
	s.WriteString(`<path`)
	s.attr("d", vieleckPfad(pts, false))
	s.attr("fill", "none")
	s.attr("stroke-width", zahl(2*hw))
	if gerade {
		s.attr("stroke-linecap", "butt")
	}
	s.WriteString(`/>`)
}

// randFlaeche: Vieleck gefüllt, mit 2b gestrichen.
func (s *schreiber) randFlaeche(pts []document.Punkt, b float64) {
	if len(pts) < 3 {
		return
	}
	s.WriteString(`<path`)
	s.attr("d", vieleckPfad(pts, true))
	s.attr("stroke-width", zahl(2*b))
	s.WriteString(`/>`)
}

// randRing: Umriss des Vielecks, mit b gestrichen (halb innen, halb außen), ohne Fläche.
func (s *schreiber) randRing(pts []document.Punkt, b float64) {
	if len(pts) < 3 {
		return
	}
	s.WriteString(`<path`)
	s.attr("d", vieleckPfad(pts, true))
	s.attr("fill", "none")
	s.attr("stroke-width", zahl(b))
	s.WriteString(`/>`)
}

func (s *schreiber) randKreis(m document.Punkt, r float64) {
	s.WriteString(`<circle`)
	s.attr("cx", zahl(math.Round(m.X*100)/100))
	s.attr("cy", zahl(math.Round(m.Y*100)/100))
	s.attr("r", zahl(math.Round(r*100)/100))
	s.attr("stroke", "none")
	s.WriteString(`/>`)
}
