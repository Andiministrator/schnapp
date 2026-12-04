// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

// Werkzeug Stempel (ADR-0052 Punkte 6 und 7): ein Druck setzt den gewählten Stempel mittig auf den Zeiger, Ziehen
// verschiebt ihn wie die Schritt-Nummer; die vier Eckgriffe halten das Seitenverhältnis. Das Zeichen und seine Größe
// gehören zum Stil des Werkzeugs; die Wahl eines Zeichens setzt auch dessen Standardfarben.

import (
	"image/color"
	"math"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/icons"
)

// StandardStempel ist das Zeichen und StandardStempelgroesse die Kantenlänge (Faktor 1) eines neuen Stempels.
const (
	StandardStempel        = "check"
	StandardStempelgroesse = 48
)

// stempelFarben sind die Standardfarben je Zeichen: Zeichen auf Plakette (ADR-0052 Punkt 2).
var stempelFarben = map[string]farbpaar{
	"check":       {vorn: Weiss, fuellung: color.NRGBA{R: 46, G: 158, B: 68, A: 255}},
	"cross":       {vorn: Weiss, fuellung: color.NRGBA{R: 217, G: 48, B: 37, A: 255}},
	"warning":     {vorn: color.NRGBA{R: 20, G: 20, B: 20, A: 255}, fuellung: color.NRGBA{R: 245, G: 197, B: 24, A: 255}},
	"info":        {vorn: Weiss, fuellung: color.NRGBA{R: 26, G: 115, B: 232, A: 255}},
	"question":    {vorn: Weiss, fuellung: color.NRGBA{R: 123, G: 79, B: 214, A: 255}},
	"exclamation": {vorn: Weiss, fuellung: color.NRGBA{R: 240, G: 138, B: 0, A: 255}},
	"star":        {vorn: Weiss, fuellung: color.NRGBA{R: 245, G: 166, B: 35, A: 255}},
	"plus":        {vorn: Weiss, fuellung: color.NRGBA{R: 46, G: 158, B: 68, A: 255}},
	"minus":       {vorn: Weiss, fuellung: color.NRGBA{R: 217, G: 48, B: 37, A: 255}},
	"heart":       {vorn: Weiss, fuellung: color.NRGBA{R: 224, G: 36, B: 94, A: 255}},
	"idea":        {vorn: color.NRGBA{R: 20, G: 20, B: 20, A: 255}, fuellung: color.NRGBA{R: 245, G: 197, B: 24, A: 255}},
	"flag":        {vorn: Weiss, fuellung: color.NRGBA{R: 26, G: 115, B: 232, A: 255}},
}

// StempelFarben liefert die Standardfarben des Zeichens name (Zeichen, Plakette); ein unbekanntes wie „question“.
func StempelFarben(name string) (vorn, grund color.NRGBA) {
	p, ok := stempelFarben[name]
	if !ok {
		p = stempelFarben["question"]
	}
	return p.vorn, p.fuellung
}

// neuerStempel ist ein Stempel im Stil st, mittig auf m.
func neuerStempel(st Stil, m document.Punkt) document.Stempel {
	h := st.Stempelgroesse / 2
	return document.Stempel{Name: st.Stempel, Bereich: document.R(m.Minus(document.Pt(h, h)), m.Plus(document.Pt(h, h))),
		Farbe: st.Farbe, Grund: st.Fuellung}
}

// gewaehlteStempel sind die gewählten Stempel, die Hauptauswahl zuerst (wie die übrigen Werte der Leiste bei
// Mehrfachauswahl, ADR-0039 Nachtrag 4).
func (s *Sitzung) gewaehlteStempel() []document.Stempel {
	var r []document.Stempel
	if o, ok := s.D.Objekt(s.Auswahl); ok {
		if v, ok := o.(document.Stempel); ok {
			r = append(r, v)
		}
	}
	for _, o := range s.gewaehlteObjekte() {
		if v, ok := o.(document.Stempel); ok && v.ID != s.Auswahl {
			r = append(r, v)
		}
	}
	return r
}

// Stempelzeichen ist das Zeichen, das die rechte Leiste zeigt: das der gewählten Stempel, "" wenn sie verschiedene
// tragen (keine Kachel hervorgehoben, F-1096), ohne gewählten Stempel das des Werkzeugs.
func (s *Sitzung) Stempelzeichen() string {
	st := s.gewaehlteStempel()
	if len(st) == 0 {
		return s.stilVon(WerkzeugStempel).Stempel
	}
	for _, v := range st[1:] {
		if v.Name != st[0].Name {
			return ""
		}
	}
	return st[0].Name
}

// SetzeStempelzeichen wählt das Zeichen name für folgende Stempel und setzt das Farbpaar des Werkzeugs auf dessen
// Standardfarben; gewählte Stempel (mehrere in einem Rückgängig-Schritt) bekommen Zeichen und Farben (ADR-0052 Punkt 7).
func (s *Sitzung) SetzeStempelzeichen(name string) bool {
	if _, ok := icons.StempelNach(name); !ok || s.Zieht() || s.gesperrt() {
		return false
	}
	vorn, grund := StempelFarben(name)
	s.aendereStil(WerkzeugStempel, func(st *Stil) { st.Stempel, st.Farbe, st.Fuellung = name, vorn, grund })
	var neu []document.Objekt
	for _, o := range s.gewaehlteObjekte() {
		if v, ok := o.(document.Stempel); ok && o.Ebenenwerte().Bearbeitbar() {
			v.Name, v.Farbe, v.Grund = name, vorn, grund
			neu = append(neu, v)
		}
	}
	if len(neu) == 0 {
		return false
	}
	vor := s.D.Stand()
	ok := s.D.ErsetzeMehrere(neu) == nil
	s.merkeAenderung(vor)
	return ok
}

// StempelGroessenStufe ändert die Größe um eine Stufe (richtung +1/−1, je 8 px mal Faktor) für folgende Stempel und
// gewählte (um ihre Mitte, ein Rückgängig-Schritt).
func (s *Sitzung) StempelGroessenStufe(richtung int) bool {
	if s.Zieht() || s.gesperrt() {
		return false
	}
	schritt := 8 * s.faktor() * float64(richtung)
	s.aendereStil(WerkzeugStempel, func(st *Stil) { // Untergrenze mal Faktor (F-1094)
		st.Stempelgroesse = math.Max(document.MinStempel*s.faktor(), math.Min(document.MaxSchrift, st.Stempelgroesse+schritt))
	})
	var neu, alt []document.Objekt
	for _, o := range s.gewaehlteObjekte() {
		if v, ok := o.(document.Stempel); ok && o.Ebenenwerte().Bearbeitbar() {
			alt = append(alt, o)
			b := v.Bereich
			m := b.Min.Plus(b.Max).Mal(0.5)
			k := math.Max(document.MinStempel, math.Min(b.Breite(), b.Hoehe())+schritt) / math.Min(b.Breite(), b.Hoehe())
			h := document.Pt(b.Breite()*k/2, b.Hoehe()*k/2)
			v.Bereich = document.R(m.Minus(h), m.Plus(h))
			neu = append(neu, v)
		}
	}
	if len(neu) == 0 {
		return true
	}
	for i := range neu { // keiner verlässt das sichtbare Bild (F-1395, Kritik K-1)
		if !s.bleibtSichtbar(alt[i], neu[i]) {
			return false
		}
	}
	vor := s.D.Stand()
	ok := s.D.ErsetzeMehrere(neu) == nil
	s.merkeAenderung(vor)
	return ok
}

// Stempelgroesse ist die Größe, die die Leiste zeigt: die kürzere Seite der gewählten Stempel (0, wenn sie
// verschieden sind: „gemischt“, F-1096), ohne gewählten Stempel die des Werkzeugs.
func (s *Sitzung) Stempelgroesse() float64 {
	st := s.gewaehlteStempel()
	if len(st) == 0 {
		return s.stilVon(WerkzeugStempel).Stempelgroesse
	}
	kurz := func(v document.Stempel) float64 { return math.Min(v.Bereich.Breite(), v.Bereich.Hoehe()) }
	for _, v := range st[1:] {
		if kurz(v) != kurz(st[0]) {
			return 0
		}
	}
	return kurz(st[0])
}

// zieheStempelGriff liefert v mit der Ecke art an p: Die gegenüberliegende Ecke bleibt, das Seitenverhältnis auch,
// die kürzere Seite mindestens document.MinStempel (ADR-0052 Punkt 6).
func zieheStempelGriff(v document.Stempel, art GriffArt, p document.Punkt) document.Stempel {
	i := map[GriffArt]int{GriffNW: 0, GriffNO: 1, GriffSO: 2, GriffSW: 3}
	ecke, ok := i[art]
	if !ok {
		return v
	}
	b := v.Bereich
	fest, sx, sy := gegenueber(b, ecke)
	d := p.Minus(fest)
	k := math.Max(math.Abs(d.X)/b.Breite(), math.Abs(d.Y)/b.Hoehe())
	k = math.Max(k, document.MinStempel/math.Min(b.Breite(), b.Hoehe()))
	v.Bereich = document.R(fest, fest.Plus(document.Pt(richtung(d.X, sx)*b.Breite()*k, richtung(d.Y, sy)*b.Hoehe()*k)))
	return v
}

// stempelGriffe sind die vier Ecken.
func stempelGriffe(v document.Stempel) []Griff {
	r := v.Bereich
	return []Griff{{GriffNW, r.Min}, {GriffNO, document.Pt(r.Max.X, r.Min.Y)}, {GriffSO, r.Max}, {GriffSW, document.Pt(r.Min.X, r.Max.Y)}}
}
