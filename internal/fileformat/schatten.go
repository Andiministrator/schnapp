// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"fmt"
	"image"
	"math"
	"strconv"
	"strings"

	"github.com/Andiministrator/schnapp/internal/document"
)

// leseSchatten liest s:schatten „WINKEL LÄNGE WEICH #RRGGBBAA“ (docs/format.md 8.5); ein unlesbarer oder ungültiger Wert
// ist kein Schatten (ADR-0021 Nachtrag 26 Punkt 6).
func leseSchatten(v string) document.Schatten {
	if len(v) > maxListeAttr { // gültig sind nur wenige Dutzend Zeichen (F-1035)
		return document.Schatten{}
	}
	teile := strings.Fields(v)
	if len(teile) != 4 {
		return document.Schatten{}
	}
	var werte [3]float64
	for i := range werte {
		f, ok := parseZahl(teile[i])
		if !ok {
			return document.Schatten{}
		}
		werte[i] = f
	}
	l := leser{a: map[string]string{"_f": teile[3]}}
	farbe := l.farbe("_f")
	if l.err != nil {
		return document.Schatten{}
	}
	s := document.Schatten{An: true, Winkel: document.NormWinkel(werte[0]), Laenge: werte[1], Weich: werte[2], Farbe: farbe}
	if !gueltigerSchatten(s) {
		return document.Schatten{}
	}
	return s
}

// gueltigerSchatten prüft die Grenzen aus document (Länge, Weich, endliche Werte).
func gueltigerSchatten(s document.Schatten) bool {
	return !math.IsNaN(s.Winkel) && !math.IsInf(s.Winkel, 0) && s.Laenge >= 0 && s.Laenge <= document.MaxSchattenLaenge &&
		s.Weich >= 0 && s.Weich <= document.MaxSchattenWeich
}

// schattenFilter schreibt vor einem Objekt mit sichtbarem Schatten dessen Filter (ADR-0021 Nachtrag 26 Punkt 5) und merkt
// die id für das filter-Attribut (ebene): Unschärfe der Deckung, Versatz, Farbe, darüber das Objekt. Die Fläche des
// Filters fasst Objekt, Versatz und Unschärfe großzügig (userSpaceOnUse, Koordinaten des Originals).
func (s *schreiber) schattenFilter(o document.Objekt) {
	sch := o.Ebenenwerte().Schatten
	if !document.SchattenWirkt(o) { // ein Spotlight wirft keinen (ADR-0053 Nachtrag 1, F-1103)
		return
	}
	s.schattenNr++
	s.schattenID = fmt.Sprintf("schatten-%d", s.schattenNr)
	g := o.Grenzen()
	switch v := o.(type) {
	case document.Pfeil:
		g = g.Vereint(v.Form().Huelle(v.Strich.Breite))
	case document.Text:
		if v.Spitze != nil {
			g = g.Vereint(v.Huelle())
		}
		// Schreibt der Export nur das Dreieck (Schild verborgen, F-692), darf die Fläche des Filters die Maße des
		// Schilds nicht verraten (F-842, wie F-728): nur das Dreieck mit den Schenkeln.
		// Gedreht rechnen beide lokal; die Fläche gilt im Original wie das geschriebene Dreieck (F-1377).
		if s.ohneText != nil && s.ohneText(v) {
			dr := document.DrehungVon(v)
			if a, sp, b, ok := v.Spitzendreieck(); ok {
				a, sp, b = dr.Gedreht(a), dr.Gedreht(sp), dr.Gedreht(b)
				g = document.R(a, sp).Vereint(document.R(sp, b))
				g = document.Rechteck{Min: g.Min.Minus(document.Pt(v.SchenkelBreite(), v.SchenkelBreite())),
					Max: g.Max.Plus(document.Pt(v.SchenkelBreite(), v.SchenkelBreite()))}
			} else if kreise, _ := v.Gedankenkreise(); len(kreise) > 0 {
				// Gedankenblase: nur die Kreise der Spitze (ADR-0051 Nachtrag 3).
				for i, k := range kreise {
					k.Mitte = dr.Gedreht(k.Mitte)
					if i == 0 {
						g = k.Rahmen()
					} else {
						g = g.Vereint(k.Rahmen())
					}
				}
				g = document.Rechteck{Min: g.Min.Minus(document.Pt(v.SchenkelBreite(), v.SchenkelBreite())),
					Max: g.Max.Plus(document.Pt(v.SchenkelBreite(), v.SchenkelBreite()))}
			}
		}
	}
	rand := sch.Rand() + 8
	v := sch.Versatz()
	v = document.Pt(math.Round(v.X*1e6)/1e6, math.Round(v.Y*1e6)/1e6) // kein 3.67e-16 aus cos(180°)
	s.WriteString(`<filter`)
	s.WriteString(` id="` + s.schattenID + `"`)
	s.WriteString(` filterUnits="userSpaceOnUse" color-interpolation-filters="sRGB"`)
	s.WriteString(fmt.Sprintf(` x="%s" y="%s" width="%s" height="%s">`, zahl(g.Min.X-rand), zahl(g.Min.Y-rand),
		zahl(g.Breite()+2*rand), zahl(g.Hoehe()+2*rand)))
	// Ohne Unschärfe kein feGaussianBlur: stdDeviation 0 legen ältere Fassungen der Spezifikation anders aus
	// (abgeschaltetes Primitiv statt durchgereichter Eingabe); der Versatz liest dann die Deckung direkt.
	quelle := ""
	if sch.Weich > 0 {
		s.WriteString(`<feGaussianBlur in="SourceAlpha" stdDeviation="` + zahl(sch.Weich/2) + `"/>`)
	} else {
		quelle = ` in="SourceAlpha"`
	}
	s.WriteString(`<feOffset` + quelle + ` dx="` + zahl(v.X) + `" dy="` + zahl(v.Y) + `" result="schatten"/>`)
	s.WriteString(fmt.Sprintf(`<feFlood flood-color="#%02x%02x%02x" flood-opacity="%s"/>`, sch.Farbe.R, sch.Farbe.G,
		sch.Farbe.B, zahl(float64(sch.Farbe.A)/255)))
	s.WriteString(`<feComposite in2="schatten" operator="in"/>`)
	s.WriteString(`<feMerge><feMergeNode/><feMergeNode in="SourceGraphic"/></feMerge></filter>`)
}

// bildeffekte schreibt die Bildeffekte als Attribute an s:ansicht (ADR-0060 Punkt 8, docs/format.md 7.6): nur, was
// gesetzt ist.
func (s *schreiber) bildeffekte(e document.Bildeffekte) {
	if e.Rahmen > 0 {
		s.attr("s:rahmen", strconv.Itoa(e.Rahmen)+" "+farbeHex(e.RahmenFarbe))
	}
	if e.Ecken > 0 {
		s.attr("s:ecken", strconv.Itoa(e.Ecken))
	}
	if sch := e.Schatten; sch.An {
		s.attr("s:bildschatten", zahl(sch.Winkel)+" "+zahl(sch.Laenge)+" "+zahl(sch.Weich)+" "+farbeHex(sch.Farbe))
	}
}

// leseBildeffekte liest s:rahmen „BREITE #RRGGBBAA“, s:ecken „RADIUS“ und s:bildschatten (Schreibweise wie s:schatten)
// von s:ansicht. Jedes fehlende oder ungültige Attribut gilt als nicht gesetzt (ADR-0060 Punkt 8).
func leseBildeffekte(a map[string]string) document.Bildeffekte {
	var e document.Bildeffekte
	if v := a["rahmen"]; len(v) <= maxListeAttr {
		if teile := strings.Fields(v); len(teile) == 2 {
			l := leser{a: map[string]string{"_f": teile[1]}}
			farbe := l.farbe("_f")
			if b, ok := parseGanz(teile[0]); ok && l.err == nil && b >= 1 && b <= document.MaxRahmen {
				e.Rahmen, e.RahmenFarbe = b, farbe
			}
		}
	}
	if r, ok := parseGanz(a["ecken"]); ok && r >= 1 && r <= document.MaxEcken {
		e.Ecken = r
	}
	if v, da := a["bildschatten"]; da {
		e.Schatten = leseSchatten(v)
	}
	return e
}

// effekteAuf schreibt die Bildeffekte des SVG-Exports (ADR-0060 Punkt 7) vor die Kacheln: Filter des Schattens und
// Maske der inneren Kontur in <defs>, dann die Gruppe mit dem Schatten, den Rahmen als Pfad (evenodd) und die
// Gruppe mit der Maske. Zurück kommt die Zahl der offenen Gruppen, die der Export nach den Kacheln schließt.
func (s *schreiber) effekteAuf(d *document.Dokument) int {
	e := d.Bildeffekte()
	if e.Leer() {
		return 0
	}
	g := d.Groesse()
	k := document.EffektKontur(g, e)
	aussen, innen := document.EckRadien(g, e)
	ansicht := image.Rectangle{Max: g}
	s.WriteString(`<defs>`)
	if innen > 0 {
		// Eine Maske statt clip-path: Sie wirkt auf die Gruppe als Ganzes. Ein clip-path schneidet in rsvg (cairo) jede
		// Ebene für sich geglättet, übereinanderliegende Kanten deckten dann doppelt.
		s.WriteString(fmt.Sprintf(`<mask id="bildkontur" maskUnits="userSpaceOnUse" x="0" y="0" width="%d" height="%d">`,
			g.X, g.Y))
		s.WriteString(`<path fill="#fff" d="` + rundesRechteck(ansicht, innen) + `"/></mask>`)
	}
	sch := e.Schatten
	if sch.Sichtbar() {
		r := document.EffektRahmenVon(g, e)
		v := document.SchattenVersatz(sch) // ganze Pixel wie im Renderer
		s.WriteString(`<filter id="bildschatten" filterUnits="userSpaceOnUse" color-interpolation-filters="sRGB"`)
		s.WriteString(fmt.Sprintf(` x="%d" y="%d" width="%d" height="%d">`, r.Min.X, r.Min.Y, r.Dx(), r.Dy()))
		// Erst versetzen, dann weichzeichnen (K-1 aus Kritik 88ed9135): Die Filterfläche ist genau der Effektrahmen;
		// in umgekehrter Reihenfolge fehlte oben/links, was die Unschärfe außerhalb der Fläche gehabt hätte, und der
		// Schnitt wanderte mit dem Versatz ins Bild. Der Renderer versetzt ebenfalls zuerst (schattenUnter).
		if sch.Weich > 0 {
			s.WriteString(fmt.Sprintf(`<feOffset in="SourceAlpha" dx="%d" dy="%d"/>`, v.X, v.Y))
			s.WriteString(`<feGaussianBlur stdDeviation="` + zahl(sch.Weich/2) + `" result="schatten"/>`)
		} else {
			s.WriteString(fmt.Sprintf(`<feOffset in="SourceAlpha" dx="%d" dy="%d" result="schatten"/>`, v.X, v.Y))
		}
		s.WriteString(fmt.Sprintf(`<feFlood flood-color="#%02x%02x%02x" flood-opacity="%s"/>`, sch.Farbe.R, sch.Farbe.G,
			sch.Farbe.B, zahl(float64(sch.Farbe.A)/255)))
		s.WriteString(`<feComposite in2="schatten" operator="in"/>`)
		s.WriteString(`<feMerge><feMergeNode/><feMergeNode in="SourceGraphic"/></feMerge></filter>`)
	}
	s.WriteString(`</defs>`)
	offen := 0
	if sch.Sichtbar() {
		s.WriteString(`<g filter="url(#bildschatten)">`)
		offen++
	}
	if e.MitRahmen() {
		s.WriteString(`<path fill-rule="evenodd" d="` + rundesRechteck(k, aussen) + " " + rundesRechteck(ansicht, innen) + `"`)
		s.farbeSVG("fill", e.RahmenFarbe)
		s.WriteString(`/>`)
	}
	if innen > 0 {
		s.WriteString(`<g mask="url(#bildkontur)">`)
		offen++
	}
	return offen
}

// rundesRechteck ist der Pfad des Rechtecks r mit dem Eckradius rad (0 = eckig), im Uhrzeigersinn ab oben links.
func rundesRechteck(r image.Rectangle, rad int) string {
	x0, y0, x1, y1 := r.Min.X, r.Min.Y, r.Max.X, r.Max.Y
	if rad <= 0 {
		return fmt.Sprintf("M%d %dH%dV%dH%dZ", x0, y0, x1, y1, x0)
	}
	b := fmt.Sprintf("A%d %d 0 0 1 ", rad, rad)
	return fmt.Sprintf("M%d %dH%d"+b+"%d %dV%d"+b+"%d %dH%d"+b+"%d %dV%d"+b+"%d %dZ",
		x0+rad, y0, x1-rad, x1, y0+rad, y1-rad, x1-rad, y1, x0+rad, x0, y1-rad, y0+rad, x0+rad, y0)
}
