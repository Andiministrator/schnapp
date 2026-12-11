// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/errprefix"
)

// ExportierePNG schreibt das sichtbare Bild als gewöhnliches PNG ohne Bearbeitungsdaten (zum Weitergeben).
func ExportierePNG(w io.Writer, sichtbar image.Image) (fehler error) {
	defer errprefix.Defer("fileformat", &fehler)
	return png.Encode(w, sichtbar)
}

// ExportiereJPG schreibt das sichtbare Bild als JPG (Qualität 1–100). Transparenz wird auf Weiß gelegt.
func ExportiereJPG(w io.Writer, sichtbar image.Image, qualitaet int) (fehler error) {
	defer errprefix.Defer("fileformat", &fehler)
	if qualitaet < 1 || qualitaet > 100 {
		return fmt.Errorf("fileformat: JPG-Qualität %d außerhalb 1–100", qualitaet)
	}
	b := sichtbar.Bounds()
	flach := image.NewRGBA(b)
	draw.Draw(flach, b, image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(flach, b, sichtbar, b.Min, draw.Over)
	return jpeg.Encode(w, flach, &jpeg.Options{Quality: qualitaet})
}

// intervalle liefert die sichtbaren Bereiche einer Achse (im Original), aus Zuschnitt und Streifen.
func intervalle(von, bis int, st []document.Streifen, zeilen bool) [][2]int {
	var res [][2]int
	start := von
	for _, s := range st {
		if s.Zeilen != zeilen || s.Bis <= von || s.Von >= bis {
			continue
		}
		if a := max(s.Von, von); a > start {
			res = append(res, [2]int{start, a})
		}
		start = max(start, min(s.Bis, bis))
	}
	if start < bis {
		res = append(res, [2]int{start, bis})
	}
	return res
}

// nahtArt ist der Name der Achse in den ids des SVG-Exports.
func nahtArt(zeilen bool) string {
	if zeilen {
		return "zeilen"
	}
	return "spalten"
}

// bandPfad schreibt ein Kantenband als Pfadangabe (M … L … Z).
func bandPfad(band []document.Punkt) string {
	var pfad strings.Builder
	for i, p := range band {
		if i == 0 {
			pfad.WriteString("M")
		} else {
			pfad.WriteString(" L")
		}
		pfad.WriteString(punkt(p))
	}
	pfad.WriteString(" Z")
	return pfad.String()
}

// KantenToleranz ist die größte Abweichung (Pixel, quer zur Naht), um die die Kanten im SVG-Export von denen des Renderers
// abweichen dürfen: Der Export lässt Stützpunkte weg, die weniger als das neben der Verbindung ihrer Nachbarn liegen
// (F-422, ADR-0023 Nachtrag 10). Unter einem halben Pixel, also nicht sichtbar.
const KantenToleranz = 0.4

// KantenToleranzFuer ist die Toleranz für den Faktor der Kanten (document.Dokument.KantenFaktor): Bei Faktor f zeigt
// die Ansicht das Bild um f verkleinert (Maße und Versätze der Kante wachsen mit f), also bleibt eine Abweichung von
// f · KantenToleranz unter einem halben Bildschirmpixel (Kritik B-10, F-422: bei 3840×2160 hielt die feste Toleranz das
// Ziel „höchstens 100 kB je Naht“ nicht).
func KantenToleranzFuer(faktor int) float64 { return KantenToleranz * float64(max(faktor, 1)) }

// naehteDefs schreibt die Kanten der Stauch-Nähte als Vorlagen (ADR-0023 Punkt 6, Nachträge 6, 7 und 10): die Vielecke
// des Renderers (document.Kantenband, in der Form des Dokuments), mit höchstens KantenToleranz Abweichung vereinfacht,
// ohne Filter. Je Achse steht einmal das Band bei Lage 0 über die ganze Länge in <defs>: je Breite ein Pfad, die Stücke
// der Schichten (document.KantenFlach, halbdurchsichtige mit fill-opacity) als <use> darauf in der
// Gruppe naht-zeilen bzw. naht-spalten, der Spalt (document.Spaltband) als Pfad spalt-zeilen bzw. spalt-spalten. Dazu
// die Maske spalt: weiß über die ganze Ansicht, je Naht der Spalt schwarz darin. Die Kacheln liegen unter dieser Maske
// (der Spalt bleibt leer, Bild und Objekte darin fallen weg), die Schichten darüber (naehteUse). Je Naht kostet das zwei
// kurze <use>-Zeilen statt aller Schichten über die ganze Bildbreite (F-183: vorher 41 MB nur für 1023 Nähte in
// 8192 px Breite). Ohne Naht schreibt es nichts und meldet false.
func (s *schreiber) naehteDefs(d *document.Dokument) bool {
	g := d.Groesse()
	naehte := d.Naehte()
	if len(naehte) == 0 {
		return false
	}
	spaltVon, spaltBis := document.Spaltband()
	beruehren := document.NaehteBeruehren(naehte, d.KantenFaktor())
	s.WriteString(`<defs>`)
	for _, zeilen := range []bool{false, true} {
		if !slices.ContainsFunc(naehte, func(n document.Naht) bool { return n.Zeilen == zeilen }) {
			continue
		}
		laenge := g.Y
		if zeilen {
			laenge = g.X
		}
		linie := document.NeueKantenlinie(d.Kante(), laenge, d.KantenFaktor()).Vereinfacht(KantenToleranzFuer(d.KantenFaktor())) // einmal je Achse (F-418, F-422)
		bei0 := document.Naht{Zeilen: zeilen}
		var band []document.Punkt
		// Die Stücke (document.KantenFlach) haben nur fünf verschiedene Breiten: Jede Breite steht einmal als Pfad ohne
		// Füllung (band-<Achse>-<Breite in Hundertsteln>) in <defs>, jedes Stück ist ein <use> darauf, quer verschoben und
		// mit Farbe und Deckkraft (F-422). Der Pfad ist das Band von 0 bis zur Breite, genau die Punkte von Kantenband.
		faktor := d.KantenFaktor()
		stuecke := document.KantenFlach()
		breiten := make([]int, len(stuecke))
		var bekannt []int
		for i, sch := range stuecke {
			breiten[i] = hundertstel(sch.Bis) - hundertstel(sch.Von)
			if slices.Contains(bekannt, breiten[i]) {
				continue
			}
			bekannt = append(bekannt, breiten[i])
			band = linie.Band(band, bei0, 0, float64(breiten[i])/100)
			s.WriteString(`<path`)
			s.attr("id", fmt.Sprintf("band-%s-%d", nahtArt(zeilen), breiten[i]))
			s.attr("d", bandPfad(band))
			s.WriteString(`/>`)
		}
		// Berühren sich Nähte (F-438), liegen Fasersaum und Abdunklung (naht-…) und der Schatten (schatten-…) in zwei
		// Gruppen: Die erste legt naehteUse unter die Maske, der Schatten bleibt im Spalt stehen.
		gruppe := func(id string, nimm func(document.Schicht) bool) {
			s.WriteString(`<g`)
			s.attr("id", id+nahtArt(zeilen))
			s.WriteString(`>`)
			for i, sch := range stuecke {
				if !nimm(sch) {
					continue
				}
				s.WriteString(`<use`)
				s.attr("href", fmt.Sprintf("#band-%s-%d", nahtArt(zeilen), breiten[i]))
				// Versatz wie in Kantenlinie.Band: Hundertstel mal Faktor
				quer := zahl(float64(hundertstel(sch.Von)*faktor) / 100)
				if zeilen {
					s.attr("y", quer)
				} else {
					s.attr("x", quer)
				}
				s.farbeSVG("fill", sch.Farbe)
				s.WriteString(`/>`)
			}
			s.WriteString(`</g>`)
		}
		if beruehren {
			gruppe("naht-", func(sch document.Schicht) bool { return !sch.ImSpalt() })
			gruppe("schatten-", document.Schicht.ImSpalt)
		} else {
			gruppe("naht-", func(document.Schicht) bool { return true })
		}
		s.WriteString(`<path`)
		s.attr("id", "spalt-"+nahtArt(zeilen))
		band = linie.Band(band, bei0, spaltVon, spaltBis)
		s.attr("d", bandPfad(band))
		s.attr("fill", "#000")
		s.WriteString(`/>`)
	}
	s.WriteString(`<mask id="spalt" maskUnits="userSpaceOnUse" x="0" y="0"`)
	s.attr("width", strconv.Itoa(g.X))
	s.attr("height", strconv.Itoa(g.Y))
	s.WriteString(`><rect`)
	s.attr("width", strconv.Itoa(g.X))
	s.attr("height", strconv.Itoa(g.Y))
	s.WriteString(` fill="#fff"/>`)
	s.nahtVerweise(naehte, "spalt-", false)
	s.WriteString(`</mask></defs>`)
	return true
}

// naehteUse legt die Schichten jeder Naht über die Kacheln (siehe naehteDefs).
//
// Berühren sich Nähte (document.NaehteBeruehren, F-438, ADR-0023 Nachtrag 9), liegen die Schichten neben dem Spalt unter
// derselben Maske wie die Kacheln, damit der Fasersaum einer Naht nicht im Spalt der anderen steht, und der Schatten
// darüber, ohne Maske.
func (s *schreiber) naehteUse(d *document.Dokument) {
	naehte := d.Naehte()
	if !document.NaehteBeruehren(naehte, d.KantenFaktor()) {
		s.nahtVerweise(naehte, "naht-", true)
		return
	}
	s.WriteString(`<g mask="url(#spalt)">`)
	s.nahtVerweise(naehte, "naht-", true)
	s.WriteString(`</g>`)
	s.nahtVerweise(naehte, "schatten-", false)
}

// nahtVerweise schreibt je Naht ein <use> auf die Vorlage praefix+Achse, verschoben auf die Lage der Naht; mitArt
// schreibt in der Arbeitsdatei die Achse dazu (s:naht).
func (s *schreiber) nahtVerweise(naehte []document.Naht, praefix string, mitArt bool) {
	for _, n := range naehte {
		s.WriteString(`<use`)
		s.attr("href", "#"+praefix+nahtArt(n.Zeilen))
		if n.Zeilen {
			s.attr("y", strconv.Itoa(n.Lage))
		} else {
			s.attr("x", strconv.Itoa(n.Lage))
		}
		if mitArt {
			s.attr("s:naht", nahtArt(n.Zeilen))
		}
		s.WriteString(`/>`)
	}
}

// ExportiereSVG schreibt die Ansicht als eigenständiges SVG. Je sichtbarer Kachel (Zuschnitt und Stauchen teilen
// die Ansicht in Rechtecke) steht ein verschachteltes <svg> mit viewBox, das nur den Pixelausschnitt dieser Kachel als
// eingebettetes PNG trägt und die Objekte als Vektoren zeigt. Weggeschnittene oder weggestauchte Bereiche sind in
// der Datei nicht enthalten (F-60) — anders als in der Arbeitsdatei, die nicht zerstörend das ganze Original mitführt.
// Betteten die Lupen mehr Pixel ein, als PruefeSVGExport zulässt, lehnt es vor dem Kodieren mit ErrLupenZuGross ab
// (ADR-0033 Nachtrag 5); ExportiereSVGOhneGrenze schreibt trotzdem (--ignore-limit).
func ExportiereSVG(w io.Writer, d *document.Dokument) (fehler error) {
	defer errprefix.Defer("fileformat", &fehler)
	if err := PruefeSVGExport(d); err != nil {
		return err
	}
	return exportiereSVG(w, d)
}

// ExportiereSVGOhneGrenze ist ExportiereSVG ohne die Grenze der eingebetteten Lupenpixel (--ignore-limit, wie das
// Rechenbudget beim Öffnen).
func ExportiereSVGOhneGrenze(w io.Writer, d *document.Dokument) (fehler error) {
	defer errprefix.Defer("fileformat", &fehler)
	return exportiereSVG(w, d)
}

func exportiereSVG(w io.Writer, d *document.Dokument) error {
	original := d.OriginalBild()
	var s schreiber
	s.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<svg xmlns="http://www.w3.org/2000/svg"`)
	s.attr("xmlns:s", ns)
	// Ausgabeskala: nur die Größe der Wurzel, die viewBox bleibt in Ansichtspixeln (ADR-0059 Nachtrag 3 Punkt 3).
	a := d.AusgabeGroesse()
	s.attr("width", strconv.Itoa(a.X))
	s.attr("height", strconv.Itoa(a.Y))
	// Bildeffekte (ADR-0060 Punkt 7): Die viewBox umfasst Rahmen und Schatten, die Inhalte behalten ihre Koordinaten.
	er := d.EffektRahmen()
	s.attr("viewBox", fmt.Sprintf("%d %d %d %d", er.Min.X, er.Min.Y, er.Dx(), er.Dy()))
	// Objekte, die ganz außerhalb aller sichtbaren Kacheln liegen (weggeschnitten oder weggestaucht), kommen nicht in
	// die Datei — sonst stünde etwa ein Text dort im Klartext im XML (F-66). Dieselbe Regel gilt im Renderer und im
	// Editor (Dokument.ObjektSichtbar, ADR-0023 Punkt 7).
	// Ausgeblendete Ebenen und solche mit Deckkraft 0 % fehlen, wie im Renderer: nichts Unsichtbares geht im Klartext
	// hinaus (ADR-0032 Punkt 4, F-585).
	// Eine Sprechblase, von der nur das Dreieck sichtbar ist, kommt ohne Text und Striche (F-692).
	s.ohneText = func(t document.Text) bool { schrift, _ := d.TextSichtbar(t); return !schrift }
	schichten := exportSchichten(d)
	s.WriteString(`><defs>`)
	for i, sch := range schichten {
		if sch.ansicht {
			continue
		}
		s.WriteString(`<g`)
		s.attr("id", kachelObjekteID(i))
		s.WriteString(`>`)
		s.objekteListe(d, sch.objekte, nil)
		s.WriteString(`</g>`)
	}
	s.WriteString(`</defs>`)
	effektGruppen := s.effekteAuf(d)
	// Gibt es Nähte, liegen die Kacheln unter der Maske, die den Spalt jeder Naht leer lässt (ADR-0023 Nachtrag 7).
	maske := s.naehteDefs(d)
	if maske {
		s.WriteString(`<g mask="url(#spalt)">`)
	}
	if err := s.kacheln(d, original, kachelObjekteID(0), true, true); err != nil {
		return err
	}
	for i, sch := range schichten {
		switch {
		case sch.ansicht:
			// Pfeile über einer Naht in Ansichtskoordinaten (ADR-0023 Nachtrag 25), wie eine Kachel auf die Ansicht
			// beschnitten: Ohne Naht gibt es keine Maske, und Rahmen oder Bildschatten machen die viewBox größer als
			// die Ansicht (Verify 85a9d74f W-1).
			g := d.Groesse()
			s.WriteString(`<svg`)
			s.attr("x", "0")
			s.attr("y", "0")
			s.attr("width", strconv.Itoa(g.X))
			s.attr("height", strconv.Itoa(g.Y))
			s.attr("viewBox", fmt.Sprintf("0 0 %d %d", g.X, g.Y))
			s.WriteString(`>`)
			s.objekteListe(d, sch.objekte, nil)
			s.WriteString(`</svg>`)
		case i > 0: // eine weitere Folge in den Kacheln, ohne Bild darunter
			if err := s.kacheln(d, original, kachelObjekteID(i), false, true); err != nil {
				return err
			}
		}
	}
	if maske {
		s.WriteString(`</g>`)
		s.naehteUse(d)
	}
	s.WriteString(strings.Repeat(`</g>`, effektGruppen))
	s.WriteString("</svg>\n")
	_, err := io.WriteString(w, s.String())
	return err
}

// exportSchicht ist eine Folge von Objekten in Zeichenreihenfolge: in den Kacheln (Original-Koordinaten, je Kachel
// abgeschnitten) oder, mit ansicht, Pfeile über einer Naht in Ansichtskoordinaten (Dokument.PfeilAnsicht, ADR-0023
// Nachtrag 25), die über Nähte hinweg ihre Enden verbinden.
type exportSchicht struct {
	ansicht bool
	objekte []document.Objekt
}

// exportSchichten teilt die exportierten Objekte (exportiert) in Schichten, die Reihenfolge bleibt. Die erste ist immer
// eine in den Kacheln (auch leer, mit dem Bild darunter); ohne Pfeil über einer Naht ist es nur sie, wie vor Nachtrag 25.
func exportSchichten(d *document.Dokument) []exportSchicht {
	r := []exportSchicht{{}}
	for _, o := range d.ObjekteOhneZug() { // ein laufender Zug zählt nicht (F-409)
		if !exportiert(d, o) {
			continue
		}
		ansicht := false
		if pf, ok := o.(document.Pfeil); ok && d.PfeilUeberNaht(pf) {
			ansicht, o = true, d.PfeilAnsicht(pf)
		}
		if r[len(r)-1].ansicht != ansicht {
			r = append(r, exportSchicht{ansicht: ansicht})
		}
		r[len(r)-1].objekte = append(r[len(r)-1].objekte, o)
	}
	return r
}

// kachelObjekteID ist die Kennung der Objektgruppe der Schicht i in den defs; die erste heißt wie bisher „objekte“.
func kachelObjekteID(i int) string {
	if i == 0 {
		return "objekte"
	}
	return "objekte-" + strconv.Itoa(i)
}

// kacheln schreibt die sichtbaren Bereiche der Ansicht als verschachtelte svg-Elemente: mit bild Leinwand und
// Bildteil, mit objekte darüber die Gruppe id. Jede Kachel schneidet ab, was über sie hinausreicht.
func (s *schreiber) kacheln(d *document.Dokument, original *image.NRGBA, id string, bild, objekte bool) error {
	if !bild && !objekte {
		return nil
	}
	z := d.Zuschnitt()
	st := d.Streifen()
	ay := 0
	for _, zy := range intervalle(z.Min.Y, z.Max.Y, st, true) {
		ax := 0
		for _, zx := range intervalle(z.Min.X, z.Max.X, st, false) {
			b, h := zx[1]-zx[0], zy[1]-zy[0]
			// Mit Rand (ADR-0059 Punkt 6) reicht eine Kachel über das Original hinaus: Eingebettet wird nur ihr Schnitt
			// mit dem Original, darunter liegt ein Rechteck in der Leinwandfarbe.
			kr := image.Rect(zx[0], zy[0], zx[1], zy[1])
			bildteil := kr.Intersect(original.Rect)
			var kachel bytes.Buffer
			if bild && !bildteil.Empty() {
				if err := png.Encode(&kachel, original.SubImage(bildteil)); err != nil {
					return err
				}
			}
			s.WriteString(`<svg`)
			s.attr("x", strconv.Itoa(ax))
			s.attr("y", strconv.Itoa(ay))
			s.attr("width", strconv.Itoa(b))
			s.attr("height", strconv.Itoa(h))
			// viewBox ab 0,0 und Verschiebung per transform statt viewBox in Original-Koordinaten (F-225). Die Lage
			// des Zuschnitts im Original steht damit weiter in transform, im x/y des Bilds und in den Koordinaten der
			// Objekte (Original-Koordinaten); entfernt sind nur Programm-Namensraum und Bearbeitungsattribute.
			s.attr("viewBox", fmt.Sprintf("0 0 %d %d", b, h))
			s.WriteString(`><g`)
			s.attr("transform", fmt.Sprintf("translate(%d %d)", -zx[0], -zy[0]))
			s.WriteString(`>`)
			if l := d.Leinwand(); bild && l.A > 0 && kr != bildteil {
				s.WriteString(`<rect`)
				s.attr("x", strconv.Itoa(zx[0]))
				s.attr("y", strconv.Itoa(zy[0]))
				s.attr("width", strconv.Itoa(b))
				s.attr("height", strconv.Itoa(h))
				s.farbeSVG("fill", l)
				s.WriteString(`/>`)
			}
			if bild && !bildteil.Empty() {
				s.WriteString(`<image`)
				s.attr("x", strconv.Itoa(bildteil.Min.X))
				s.attr("y", strconv.Itoa(bildteil.Min.Y))
				s.attr("width", strconv.Itoa(bildteil.Dx()))
				s.attr("height", strconv.Itoa(bildteil.Dy()))
				s.attr("href", "data:image/png;base64,"+base64.StdEncoding.EncodeToString(kachel.Bytes()))
				s.WriteString(`/>`)
			}
			if objekte {
				s.WriteString(`<use`)
				s.attr("href", "#"+id)
				s.WriteString(`/>`)
			}
			s.WriteString(`</g></svg>`)
			ax += b
		}
		ay += zy[1] - zy[0]
	}
	return nil
}

// exportiert meldet, ob der SVG-Export o schreibt: sichtbar in einer Kachel, Ebene nicht ausgeblendet, Deckkraft über 0
// (ADR-0032 Punkt 4, F-585; wie der Renderer).
// Eine Sprechblase kommt nur, wenn Schrift oder Schild oder ihr Dreieck sichtbar ist (document.TextSichtbar, F-692);
// ist nur das Dreieck sichtbar, schreibt der Export nur dessen Pfad (schreiber.ohneText).
func exportiert(d *document.Dokument, o document.Objekt) bool {
	e := o.Ebenenwerte()
	if !d.ObjektSichtbar(o) || e.Ausgeblendet || e.Deckkraft() <= 0 {
		return false
	}
	if t, ok := o.(document.Text); ok {
		// Auch ohne Spitze: Seit dem Rand reicht die Reichweite um dessen Breite über Schild und Tinte; ragt nur der Rand
		// ins Bild, schriebe der Export sonst eine leere Gruppe in der Randfarbe (Kritik #429 K-7, F-1347).
		schrift, dreieck := d.TextSichtbar(t)
		return schrift || dreieck
	}
	return true
}

// hundertstel rundet v auf ganze Hundertstel (wie document.Kantenlinie.Band).
func hundertstel(v float64) int { return int(math.Round(v * 100)) }
