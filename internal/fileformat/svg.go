// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/fonts"
)

// FormatVersion ist die höchste Version des SVG-Blocks, die dieser Stand liest und schreibt (ADR-0006, ADR-0008).
// Ältere Versionen müssen lesbar bleiben. Geschrieben wird die kleinste Version, die den Inhalt trägt (schreibVersion):
// 2 nur mit einer Lupe (ADR-0033 Punkt 5), einer Sprechblasen-Spitze (ADR-0021 Nachtrag 13 Punkt 7), einem Pfeil,
// dessen Spitzen von der Voreinstellung abweichen (ADR-0021 Nachtrag 20), einem gemusterten Strich (ADR-0021
// Nachtrag 25) oder einem Schatten (ADR-0021 Nachtrag 26), sonst 1 — Dateien ohne all das bleiben für ältere Leser lesbar.
// 3 nur mit Freihand (ADR-0049), 4 nur mit einem Stempel (ADR-0052), 5 nur mit einem Spotlight (ADR-0053), 6 nur mit
// einem Rand (Zuschnitt über das Original hinaus, ADR-0059), 7 nur mit einer Ausgabeskala außer 100 % (ADR-0059
// Nachtrag 3), 8 nur mit Bildeffekten (ADR-0060), 10 nur mit einem Rand an einem Objekt (ADR-0021 Nachtrag 31,
// versionRand in rand.go), 11 nur mit einem gedrehten Objekt (ADR-0062 Nachtrag 1, versionDrehung in drehwinkel.go), 12
// nur mit einer Freihand-Fläche (ADR-0063 Nachtrag 4, versionFlaeche in flaeche.go), 13 nur mit einem
// Vieleck (ADR-0065 Punkt 6, versionVieleck in vieleck.go), 14 nur mit einer Ausgabeskala mit Nachkommastellen (ADR-0059
// Nachtrag 6, versionSkalaGenau), 15 nur mit Titel, Copyright oder Beschreibung in s:meta (ADR-0077 Punkt 2,
// versionEigenschaften);
// die vollständige Liste steht an den Konstanten darunter und in docs/format.md §12 Regel 7.
const FormatVersion = 15

// versionLupe ist die erste Formatversion mit dem Objekttyp „lupe“ (ADR-0033 Punkt 5); versionSpitze die erste mit
// dem Attribut s:spitze am Text (ADR-0021 Nachtrag 13 Punkt 7); versionPfeilKoepfe die erste mit s:ende/s:anfang am
// Pfeil (ADR-0021 Nachtrag 20); versionStrichart die erste mit s:strichart an Pfeil, Kasten und Lupe (ADR-0021
// Nachtrag 25); versionSchatten die erste mit s:schatten an jeder Ebene (ADR-0021 Nachtrag 26 Punkt 6); versionGruppe
// die erste mit s:gruppe (ADR-0044 Punkt 6); versionEllipse die erste mit s:form am Kasten (ADR-0047 Punkt 6);
// versionMischung die erste mit s:mischung an jeder Ebene (ADR-0048 Punkt 7). Alle sind Version 2. versionFreihand ist
// die erste mit dem Objekttyp „freihand“ (ADR-0049 Punkt 6): Version 3. versionStempel ist die erste mit dem
// Objekttyp „stempel“ (ADR-0052 Punkt 4): Version 4. versionSpotlight ist die erste mit s:aussen am Kasten (ADR-0053
// Punkt 8): Version 5. versionLeinwand ist die erste, in der s:zuschnitt über das Original hinausreichen darf, mit
// s:leinwand an s:ansicht (ADR-0059 Punkt 6): Version 6. versionSkala ist die erste mit s:skala an s:ansicht (ADR-0059
// Nachtrag 3 Punkt 6): Version 7. versionEffekte ist die erste mit s:rahmen, s:ecken und s:bildschatten an s:ansicht
// (ADR-0060 Punkt 8): Version 8. versionUmbruch ist die erste, in der s:umbruch am Text gilt (ADR-0021 Nachtrag 30
// Punkt 7): Version 9.
const (
	versionLupe        = 2
	versionSpitze      = 2
	versionPfeilKoepfe = 2
	versionStrichart   = 2
	versionSchatten    = 2
	versionGruppe      = 2
	versionEllipse     = 2
	versionMischung    = 2
	versionFreihand    = 3
	versionStempel     = 4
	versionSpotlight   = 5
	versionLeinwand    = 6
	versionSkala       = 7
	versionEffekte     = 8
	versionUmbruch     = 9
	// versionSkalaGenau ist die erste, in der s:skala Nachkommastellen tragen darf (ADR-0059 Nachtrag 6 Punkt 3).
	versionSkalaGenau = 14
	// versionEigenschaften ist die erste mit s:titel, s:copyright und s:beschreibung an s:meta (ADR-0077 Punkt 2).
	versionEigenschaften = 15
)

// dokumentVersion ist die Version, die der Schreiber für d angibt: die der Objekte (schreibVersion), mit Rand oder
// Leinwandfarbe mindestens versionLeinwand (ADR-0059 Punkt 6, Nachtrag 1), mit einer Ausgabeskala außer 100 %
// versionSkala (Nachtrag 3), mit Bildeffekten versionEffekte (ADR-0060 Punkt 8).
func dokumentVersion(d *document.Dokument) int {
	v := schreibVersion(d.ObjekteOhneZug())
	if d.HatRand() || d.Leinwand().A > 0 { // die Farbe gehört zum Inhalt, auch ohne Rand (F-1223)
		v = max(v, versionLeinwand)
	}
	if sk := d.Skala(); !sk.Eins() {
		v = max(v, versionSkala)
		if _, ganz := sk.Ganz(); !ganz { // Nachkommastellen: Version 14 (ADR-0059 Nachtrag 6 Punkt 3)
			v = max(v, versionSkalaGenau)
		}
	}
	if !d.BildeffekteOhneZug().Leer() { // ein laufender Zug zählt nicht (ADR-0060 Nachtrag 7 Punkt 4)
		v = max(v, versionEffekte)
	}
	if e := d.Eigenschaften(); e.Titel != "" || e.Copyright != "" || e.Beschreibung != "" { // s:autor gibt es seit 1
		v = max(v, versionEigenschaften)
	}
	return v
}

// schreibVersion ist die Version, die der Schreiber für die Objekte objekte angibt.
func schreibVersion(objekte []document.Objekt) int {
	if hatVieleck(objekte) { // ein Vieleck braucht Version 13 (ADR-0065 Punkt 6)
		return versionVieleck
	}
	if hatFlaeche(objekte) { // eine Freihand-Fläche braucht Version 12 (ADR-0063 Nachtrag 4)
		return versionFlaeche
	}
	if hatDrehung(objekte) { // ein gedrehtes Objekt braucht Version 11 (ADR-0062 Nachtrag 1)
		return versionDrehung
	}
	if hatRand(objekte) { // ein Rand an einem Objekt braucht Version 10 (ADR-0021 Nachtrag 31 Punkt 6)
		return versionRand
	}
	for _, o := range objekte { // ein Textfeld mit fester Breite braucht Version 9 (ADR-0021 Nachtrag 30 Punkt 7)
		if t, ok := o.(document.Text); ok && t.BreiteGrenze > 0 {
			return versionUmbruch
		}
	}
	for _, o := range objekte { // die höchste zuerst: das Spotlight braucht Version 5 (ADR-0053 Punkt 8)
		if k, ok := o.(document.Kasten); ok && k.Aussen {
			return versionSpotlight
		}
	}
	for _, o := range objekte { // der Stempel braucht Version 4 (ADR-0052 Punkt 4)
		if _, ok := o.(document.Stempel); ok {
			return versionStempel
		}
	}
	for _, o := range objekte { // ein neuer Objekttyp braucht Version 3 (ADR-0049 Punkt 6)
		if _, ok := o.(document.Freihand); ok {
			return versionFreihand
		}
	}
	gruppen := wirksameGruppen(objekte)
	for _, o := range objekte {
		if o.Ebenenwerte().Schatten.An {
			return versionSchatten
		}
		if gruppen[o.Ebenenwerte().Gruppe] {
			return versionGruppe
		}
		if o.Ebenenwerte().Mischung != document.MischNormal {
			return versionMischung
		}
		switch v := o.(type) {
		case document.Lupe:
			return versionLupe
		case document.Text:
			if v.Spitze != nil { // s:form steht nur mit Spitze (ADR-0051 Nachtrag 1)
				return versionSpitze
			}
		case document.Pfeil:
			if v.Ende != document.KopfDreieck || v.KopfAnfang() != document.KopfKeine {
				return versionPfeilKoepfe
			}
			if v.Strich.Art != document.StrichVoll {
				return versionStrichart
			}
		case document.Kasten:
			if v.Form != document.FormRechteck {
				return versionEllipse
			}
			if v.Strich.Art != document.StrichVoll {
				return versionStrichart
			}
		}
	}
	return 1
}

// wirksameGruppen sind die Gruppen mit mindestens zwei Mitgliedern (ADR-0044 Punkt 1): Nur sie stehen in der Datei;
// die Kennung eines einzelnen Restmitglieds bleibt weg und hebt die Formatversion nicht (F-962).
func wirksameGruppen(objekte []document.Objekt) map[int]bool {
	n := map[int]int{}
	for _, o := range objekte {
		if g := o.Ebenenwerte().Gruppe; g != 0 {
			n[g]++
		}
	}
	r := map[int]bool{}
	for g, k := range n {
		if k >= 2 {
			r[g] = true
		}
	}
	return r
}

// ns ist der Namensraum der Schnapp-Attribute. Er kennzeichnet das Format, nicht den Rechner oder Nutzer.
const ns = "urn:x-schnapp:1"

// maxTiefe ist die größte Verschachtelungstiefe des SVG beim Lesen (docs/format.md, Abschnitt Limits).
const maxTiefe = 64

// Metadaten stehen im SVG-Block; die Bibliothek baut ihren Index daraus neu auf (ADR-0016). Keine Pfade, keine
// Rechner- oder Nutzernamen (Kernprinzip 3); den Autor trägt nur ein, wer ihn einstellt.
type Metadaten struct {
	Autor       string
	Erstellt    time.Time // in UTC gespeichert, sekundengenau
	Quelle      string    // Quellprogramm, wenn bekannt (nur bei Fenster-Aufnahmen verlässlich)
	Schlagworte []string
	Bearbeitet  bool
}

// --- Schreiben ---

// schreiber baut SVG-Text. Mit rundlauf (Arbeitsdatei, snAP-Block) stehen die Bearbeitungsattribute im Namensraum
// ns dabei, damit die Datei wieder lesbar ist; ohne (Export, ADR-0025 Punkt 4, F-225) fehlen Namensraum und alle
// Attribute mit Präfix `s:` — der Export ist ein gewöhnliches SVG ohne Spuren des Programms.
type schreiber struct {
	strings.Builder
	rundlauf bool
	// lupenBilder: schon eingebettete Bilder der Lupen und ihre id (ADR-0033 Nachtrag 5), nur im Export.
	lupenBilder map[lupenSchluessel]string
	// ohneText: Text ohne `<text>` und Striche schreiben (nur Schild bzw. Dreieck), nur im Export: eine Sprechblase,
	// von der nur das Dreieck sichtbar ist (F-692). nil schreibt jeden Text ganz.
	ohneText func(document.Text) bool
	// schattenNr zählt die Filter der Schatten, schattenID ist der Filter des Objekts, das gerade geschrieben wird
	// (ADR-0021 Nachtrag 26 Punkt 5); ebene setzt ihn als filter-Attribut.
	schattenNr int
	schattenID string
	// lupenFormNr zählt die clipPath der Lupen mit Form (ADR-0050 Punkt 7), nur im Export.
	lupenFormNr int
	// gruppen sind die wirksamen Gruppen des Dokuments (wirksameGruppen), gesetzt in objekte.
	gruppen map[int]bool
	// ohneAngaben: keine s:-Attribute, sonst wie rundlauf (der Rand eines Spotlights ist Darstellung, kein zweites
	// Objekt; ADR-0053 Nachtrag 1, F-1106: rundlauf = false hätte den gemusterten Rand in Stücken geschrieben).
	ohneAngaben bool
}

func (s *schreiber) attr(name, wert string) {
	if (!s.rundlauf || s.ohneAngaben) && (strings.HasPrefix(name, "s:") || name == "xmlns:s") {
		return
	}
	s.WriteString(" " + name + `="`)
	xml.EscapeText(s, []byte(wert))
	s.WriteString(`"`)
}

func zahl(f float64) string         { return strconv.FormatFloat(f, 'g', -1, 64) }
func punkt(p document.Punkt) string { return zahl(p.X) + "," + zahl(p.Y) }

// farbeHex schreibt #rrggbbaa (exakt, für die Daten).
func farbeHex(c color.NRGBA) string { return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A) }

// farbeSVG schreibt Farbe und Deckkraft für die Darstellung.
func (s *schreiber) farbeSVG(art string, c color.NRGBA) {
	if c.A == 0 {
		s.attr(art, "none")
		return
	}
	s.attr(art, fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B))
	if c.A != 255 {
		s.attr(art+"-opacity", zahl(float64(c.A)/255))
	}
}

// kastenOhneFlaeche schreibt einen Kasten mit Breite oder Höhe 0 (etwa ein Griff, der eine Kante auf die gegenüberliegende
// zieht): Der Renderer zeichnet ihn als Balken (document.EckigerRahmen, Strichbreite über die Länge), ein `<rect>` mit Maß
// 0 aber ist im SVG unsichtbar (Kritik A-5). Darum trägt eine Gruppe die Daten und ein gefüllter Pfad die Darstellung;
// die Daten (s:bereich usw.) sind dieselben wie beim Rechteck, der Leser unterscheidet die Elemente nicht.
func (s *schreiber) kastenOhneFlaeche(o document.Kasten) {
	s.WriteString(`<g`)
	s.attr("s:typ", "kasten")
	s.ebene(o.Ebenenwerte())
	s.attr("s:bereich", punkt(o.Bereich.Min)+" "+punkt(o.Bereich.Max))
	s.attr("s:strich", strich(o.Strich))
	s.attr("s:fuellung", farbeHex(o.Fuellung))
	s.attr("s:eckradius", zahl(o.Eckradius))
	s.kastenForm(o)
	s.strichart(o.Strich)
	s.WriteString(`>`)
	if o.Strich.Breite > 0 && o.Strich.Farbe.A > 0 {
		s.WriteString(`<path`)
		var pfad strings.Builder
		for _, r := range document.EckigerRahmen(o.Bereich, o.Strich.Breite) {
			pfad.WriteString("M" + punkt(r.Min) + " L" + punkt(document.Pt(r.Max.X, r.Min.Y)) + " L" + punkt(r.Max) +
				" L" + punkt(document.Pt(r.Min.X, r.Max.Y)) + " Z")
		}
		s.attr("d", pfad.String())
		s.farbeSVG("fill", o.Strich.Farbe)
		s.WriteString(`/>`)
	}
	s.WriteString(`</g>`)
}

// kastenForm schreibt s:form, nur bei einer anderen Form als dem Rechteck (ADR-0047 Punkt 6).
func (s *schreiber) kastenForm(o document.Kasten) {
	if o.Form == document.FormEllipse {
		s.attr("s:form", "ellipse")
	}
}

// kasten schreibt einen Kasten (ohne Aussen) als <rect>, <ellipse> oder, ohne Fläche bzw. gemustert, als <g>; gedreht
// als <g> mit der Darstellung in der gedrehten Gruppe (kastenGedreht, ADR-0062).
func (s *schreiber) kasten(o document.Kasten) {
	if !document.DrehungVon(o).Null() {
		s.kastenGedreht(o)
		return
	}
	b := o.Bereich
	if b.Breite() == 0 || b.Hoehe() == 0 {
		s.kastenOhneFlaeche(o)
		return
	}
	if o.Strich.Art != document.StrichVoll && !s.rundlauf {
		s.kastenGemustert(o)
		return
	}
	if o.Ellipse() {
		s.ellipse(o)
		return
	}
	s.WriteString(`<rect`)
	s.attr("s:typ", "kasten")
	s.ebene(o.Ebenenwerte())
	s.attr("s:bereich", punkt(b.Min)+" "+punkt(b.Max))
	s.attr("s:strich", strich(o.Strich))
	s.attr("s:fuellung", farbeHex(o.Fuellung))
	s.attr("s:eckradius", zahl(o.Eckradius))
	s.strichart(o.Strich)
	s.attr("x", zahl(b.Min.X))
	s.attr("y", zahl(b.Min.Y))
	s.attr("width", zahl(b.Breite()))
	s.attr("height", zahl(b.Hoehe()))
	// Rundung wie der Renderer: gleiche Begrenzung (nie elliptisch) und runde Ecken des Strichs (F-108).
	s.attr("rx", zahl(document.WirksamerEckradius(o.Eckradius, b.Breite(), b.Hoehe())))
	s.farbeSVG("fill", o.Fuellung)
	s.farbeSVG("stroke", o.Strich.Farbe)
	s.attr("stroke-width", zahl(o.Strich.Breite))
	if document.WirksamerEckradius(o.Eckradius, b.Breite(), b.Hoehe()) == 0 {
		s.attr("stroke-linejoin", "miter") // spitze Außenecken wie der Renderer (F-498)
	} else {
		s.attr("stroke-linejoin", "round")
	}
	s.strichNaeherung(o.Strich, false)
	s.WriteString(`/>`)
}

// ellipse schreibt einen Kasten mit Form Ellipse als `<ellipse>` (ADR-0047 Punkt 6): dieselben Daten wie das Rechteck,
// der Leser unterscheidet die Elemente nicht. Der Strich ist SVGs eigener (in der Arbeitsdatei bei einem Muster
// genähert wie beim Kasten); gemustert im Export schreibt kastenGemustert die Stücke.
func (s *schreiber) ellipse(o document.Kasten) {
	b := o.Bereich
	s.WriteString(`<ellipse`)
	s.attr("s:typ", "kasten")
	s.ebene(o.Ebenenwerte())
	s.attr("s:bereich", punkt(b.Min)+" "+punkt(b.Max))
	s.attr("s:strich", strich(o.Strich))
	s.attr("s:fuellung", farbeHex(o.Fuellung))
	s.attr("s:eckradius", zahl(o.Eckradius))
	s.kastenForm(o)
	s.strichart(o.Strich)
	s.attr("cx", zahl((b.Min.X+b.Max.X)/2))
	s.attr("cy", zahl((b.Min.Y+b.Max.Y)/2))
	s.attr("rx", zahl(b.Breite()/2))
	s.attr("ry", zahl(b.Hoehe()/2))
	s.farbeSVG("fill", o.Fuellung)
	s.farbeSVG("stroke", o.Strich.Farbe)
	s.attr("stroke-width", zahl(o.Strich.Breite))
	s.strichNaeherung(o.Strich, false)
	s.WriteString(`/>`)
}

// ebene schreibt die Angaben der Ebene (ADR-0032 Punkt 9, docs/format.md 8.5): die Daten nur, wo sie von der
// Voreinstellung abweichen, und für Betrachter display="none" bzw. opacity. Der Export lässt ausgeblendete Objekte
// vorher weg (behalten), dort steht nur opacity.
func (s *schreiber) ebene(e document.Ebene) {
	if e.Name != "" {
		s.attr("s:name", e.Name)
	}
	if e.Ausgeblendet {
		s.attr("s:ausgeblendet", "true")
		s.attr("display", "none")
	}
	if e.Gesperrt {
		s.attr("s:gesperrt", "true")
	}
	if p := e.Deckkraft(); p < 100 {
		s.attr("s:deckkraft", strconv.Itoa(p))
		s.attr("opacity", zahl(float64(p)/100))
	}
	if sch := e.Schatten; sch.An { // ADR-0021 Nachtrag 26 Punkt 6, docs/format.md 8.5
		s.attr("s:schatten", zahl(sch.Winkel)+" "+zahl(sch.Laenge)+" "+zahl(sch.Weich)+" "+farbeHex(sch.Farbe))
	}
	if s.gruppen[e.Gruppe] { // ADR-0044 Punkt 6, docs/format.md 8.5; nur wirksame (F-962)
		s.attr("s:gruppe", strconv.Itoa(e.Gruppe))
	}
	if e.Mischung != document.MischNormal { // ADR-0048 Punkt 7, docs/format.md 8.5
		s.attr("s:mischung", e.Mischung.Name())
		s.attr("style", "mix-blend-mode:"+e.Mischung.Name())
	}
	if s.schattenID != "" {
		s.attr("filter", "url(#"+s.schattenID+")")
		s.schattenID = ""
	}
}

// leseEbene übernimmt s:name, s:ausgeblendet, s:gesperrt, s:deckkraft und (ab Version 2) s:schatten, s:gruppe und
// s:mischung. Alle sind
// freiwillig: fehlend oder ungültig heißt kein Name, sichtbar, offen, deckend, kein Schatten — kein Schaden (wie
// s:schrift).
func leseEbene(a map[string]string, version int) document.Ebene {
	var e document.Ebene
	if n := a["name"]; document.EbenenNameGueltig(n) {
		e.Name = n
	}
	e.Ausgeblendet = a["ausgeblendet"] == "true"
	e.Gesperrt = a["gesperrt"] == "true"
	if p, ok := parseGanz(a["deckkraft"]); ok && p >= 0 && p <= 100 {
		e = e.MitDeckkraft(p)
	}
	if v, da := a["schatten"]; da && version >= versionSchatten {
		e.Schatten = leseSchatten(v)
	}
	if g, ok := parseGanz(a["gruppe"]); ok && g >= 1 && g <= document.MaxGruppe && version >= versionGruppe {
		e.Gruppe = g
	}
	if m, ok := document.MischartAus(a["mischung"]); ok && version >= versionMischung {
		e.Mischung = m
	}
	return e
}

func strich(st document.Strich) string { return farbeHex(st.Farbe) + " " + zahl(st.Breite) }

// svgSchrift ist die Schrift der Beschriftungen im SVG: Renderer und Editor setzen Go Regular und Go Bold (Familie „Go“);
// ein Betrachter ohne diese Schrift fällt auf eine serifenlose Schrift zurück (F-108).
const svgSchrift = "Go, Go Regular, sans-serif"

// svgSchriftFuer ist font-family für einen Text der Familie name (leer = Go): die Familie als CSS-Zeichenkette vor Go
// und sans-serif (ADR-0021 Nachtrag 10 Punkt 8).
func svgSchriftFuer(name string) string {
	if name == "" {
		return svgSchrift
	}
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(name) + "', " + svgSchrift
}

// Stil und Ausrichtung als Wörter der Arbeitsdatei (docs/format.md 8.3).
func textStilText(t document.Text) string {
	var w []string
	for _, x := range []struct {
		an   bool
		wort string
	}{{t.Fett, "bold"}, {t.Kursiv, "italic"}, {t.Unterstrichen, "underline"}, {t.Durchgestrichen, "strike"}} {
		if x.an {
			w = append(w, x.wort)
		}
	}
	return strings.Join(w, " ")
}

func ausrichtungText(a document.Ausrichtung) string {
	switch a {
	case document.AusrichtungMitte:
		return "center"
	case document.AusrichtungRechts:
		return "right"
	}
	return ""
}

// textAnker liefert text-anchor und den Anteil des Zeilenvorschubs, um den das x einer Zeile vom Anfang aus nach rechts
// rückt (Mitte 0,5, rechts 1). Links: kein Attribut, x am Zeilenanfang. Eine Rechnung für Export und Arbeitsdatei.
func textAnker(a document.Ausrichtung) (string, float64) {
	switch a {
	case document.AusrichtungMitte:
		return "middle", 0.5
	case document.AusrichtungRechts:
		return "end", 1
	}
	return "", 0
}

// maxListeAttr begrenzt Attribute, die mit strings.Fields in Wörter zerlegt werden (F-1035).
const maxListeAttr = 256

// leseTextStil übernimmt s:schrift, s:stil und s:ausrichtung. Alle drei sind freiwillig: fehlend, ungültig oder
// unbekannt heißt Go, normal, links — kein Schaden (wie s:kante); unbekannte Stil-Wörter werden übergangen.
func leseTextStil(t *document.Text, a map[string]string) {
	if n := a["schrift"]; n != fonts.Go && fonts.NameGueltig(n) {
		t.Schrift = n
	}
	stil := a["stil"]
	if len(stil) > maxListeAttr { // kein gültiger Wert ist so lang; nicht in unbegrenzt viele Wörter zerlegen (F-1035)
		stil = stil[:maxListeAttr]
	}
	for _, w := range strings.Fields(stil) {
		switch w {
		case "bold":
			t.Fett = true
		case "italic":
			t.Kursiv = true
		case "underline":
			t.Unterstrichen = true
		case "strike":
			t.Durchgestrichen = true
		}
	}
	switch a["ausrichtung"] {
	case "center":
		t.Ausrichtung = document.AusrichtungMitte
	case "right":
		t.Ausrichtung = document.AusrichtungRechts
	}
}

// objekte schreibt die Objekte in Original-Koordinaten; mit behalten != nil nur die, für die behalten true liefert
// (Export: nur Objekte, die in die Ansicht reichen).
func (s *schreiber) objekte(d *document.Dokument, behalten func(document.Objekt) bool) {
	s.gruppen = wirksameGruppen(d.ObjekteOhneZug())
	s.objekteListe(d, d.ObjekteOhneZug(), behalten) // ein laufender Zug zählt nicht (F-409)
}

// objekteListe schreibt die Objekte der Liste wie objekte (Gruppen aus s.gruppen); der SVG-Export schreibt so Teile der
// Objekte in eigene Schichten (Pfeile über einer Naht in der Ansicht, ADR-0023 Nachtrag 25).
func (s *schreiber) objekteListe(d *document.Dokument, liste []document.Objekt, behalten func(document.Objekt) bool) {
	s.WriteString(`<g`)
	s.attr("s:ebene", "objekte")
	s.WriteString(`>`)
	for _, o := range liste {
		if behalten != nil && !behalten(o) {
			continue
		}
		s.schattenFilter(o)
		switch o := o.(type) {
		case document.Pfeil:
			s.WriteString(`<g`)
			s.attr("s:typ", "pfeil")
			s.ebene(o.Ebenenwerte())
			s.attr("s:a", punkt(o.A))
			s.attr("s:b", punkt(o.B))
			s.attr("s:k", punkt(o.K))
			s.attr("s:strich", strich(o.Strich))
			// Freiwillig, fehlen bei Voreinstellung (Dreieck bei B, keine bei A; docs/format.md 8.1); sonst Version 2.
			if o.Ende != document.KopfDreieck {
				s.attr("s:ende", o.Ende.Name())
			}
			if a := o.KopfAnfang(); a != document.KopfKeine {
				s.attr("s:anfang", a.Name())
			}
			s.strichart(o.Strich)
			s.randAttr(o)
			s.WriteString(`>`)
			s.randDarstellung(o, false)
			s.pfeilDarstellung(o)
			s.WriteString(`</g>`)
		case document.Vieleck: // ADR-0065 Punkt 6 (vieleck.go)
			s.vieleck(o)
		case document.Freihand: // ADR-0049 Punkt 6
			s.WriteString(`<g`)
			s.attr("s:typ", "freihand")
			s.ebene(o.Ebenenwerte())
			s.attr("s:punkte", strings.Join(punkteRelativ(o.Punkte()), " "))
			s.attr("s:strich", strich(o.Strich))
			s.strichart(o.Strich)
			s.randAttr(o)
			if o.Flaeche { // geschlossene Fläche (ADR-0063 Nachtrag 4, Version 12)
				s.attr("s:flaeche", "true")
				s.WriteString(`>`)
				s.flaecheDarstellung(o)
				s.WriteString(`</g>`)
				break
			}
			s.WriteString(`>`)
			s.randDarstellung(o, false)
			s.freihandDarstellung(o)
			s.WriteString(`</g>`)
		case document.Stempel:
			// Stempel (ADR-0052 Punkt 4): Angaben am <g>, Darstellung Plakette und ein Pfad je Farbe (stempelDarstellung).
			b := o.Bereich
			s.WriteString(`<g`)
			s.attr("s:typ", "stempel")
			s.ebene(o.Ebenenwerte())
			s.attr("s:zeichen", o.Name) // s:name ist der Name der Ebene (8.5)
			s.attr("s:bereich", punkt(b.Min)+" "+punkt(b.Max))
			s.attr("s:farbe", farbeHex(o.Farbe))
			s.attr("s:grund", farbeHex(o.Grund))
			s.drehungAttr(o)
			s.WriteString(`>`)
			zu := s.drehungAuf(o) // ADR-0062: Darstellung ungedreht in der gedrehten Gruppe
			s.stempelDarstellung(o)
			zu()
			s.WriteString(`</g>`)
		case document.Kasten:
			if o.Aussen { // Spotlight (ADR-0053 Punkt 8)
				s.spotlight(d, o)
				break
			}
			s.kasten(o)
		case document.Text:
			s.WriteString(`<g`)
			s.attr("s:typ", "text")
			s.ebene(o.Ebenenwerte())
			s.attr("s:ort", punkt(o.Ort))
			s.attr("s:inhalt", o.Inhalt)
			s.attr("s:grad", zahl(o.Schriftgrad))
			s.attr("s:farbe", farbeHex(o.Farbe))
			s.attr("s:hintergrund", farbeHex(o.Hintergrund))
			s.attr("s:umbruch", zahl(o.BreiteGrenze))
			if o.Spitze != nil {
				s.attr("s:spitze", punkt(*o.Spitze))
			}
			if o.Spitze != nil && o.Blasenform != document.BlaseEckig { // ADR-0051 Punkt 5, Nachtrag 1
				s.attr("s:form", o.Blasenform.Name())
			}
			// Schrift, Stil und Ausrichtung nur, wo sie von der Voreinstellung abweichen (docs/format.md 8.3).
			if o.Schrift != "" && o.Schrift != fonts.Go { // Go ist die Voreinstellung (Sitzungs-QA B-11)
				s.attr("s:schrift", o.Schrift)
			}
			if st := textStilText(o); st != "" {
				s.attr("s:stil", st)
			}
			if a := ausrichtungText(o.Ausrichtung); a != "" {
				s.attr("s:ausrichtung", a)
			}
			s.randAttr(o)
			s.drehungAttr(o)
			s.WriteString(`>`)
			// Nur die Spitze (Dreieck bzw. Kreise der Gedankenblase) ist sichtbar: weder Körper noch Schild in die Datei,
			// sonst stünden deren Lage und Maße darin (F-728, F-1079).
			nurSpitze := s.ohneText != nil && s.ohneText(o)
			// Gedreht (ADR-0062): die Darstellung im ungedrehten Rahmen (Spitzendreieck, Sprechblase, Blasenkoerper,
			// Gedankenkreise, Zeilen und Striche rechnen dort) in der gedrehten Gruppe. Bei nur sichtbarer Spitze keine
			// Gruppe: deren Mitte ist die Mitte des Schilds und verriete mit der Basis des Dreiecks seine Maße (F-1376);
			// Dreieck und Kreise stehen dann schon gedreht in der Datei (spitzeDr).
			zu := func() {}
			spitzeDr := document.NeueDrehung(0, document.Punkt{})
			if nurSpitze {
				spitzeDr = document.DrehungVon(o)
			} else {
				zu = s.drehungAuf(o)
			}
			s.randDarstellung(o, nurSpitze)
			if a, sp, b, ok := o.Spitzendreieck(); ok {
				// Sprechblase (ADR-0021 Nachtrag 13 Punkte 2 und 3): ein Pfad aus Schild und Dreieck in der Füllfarbe,
				// ohne Füllung nur die beiden Schenkel als Linie in der Schriftfarbe (wie document.Sprechblase im Renderer).
				s.WriteString(`<path`)
				if o.Hintergrund.A > 0 && nurSpitze {
					// Nur das Dreieck ist sichtbar: auch der Umriss des Schilds bleibt draußen, sonst stünden dessen
					// Breite und Höhe (ungefähre Länge und Zeilenzahl des Texts) in der Datei (F-728).
					s.attr("d", "M"+punkt(spitzeDr.Gedreht(a))+" L"+punkt(spitzeDr.Gedreht(sp))+" L"+punkt(spitzeDr.Gedreht(b))+" Z")
					s.farbeSVG("fill", o.Hintergrund)
					s.attr("stroke-linejoin", "miter")
				} else if o.Hintergrund.A > 0 {
					var pfad strings.Builder
					for i, p := range document.Sprechblase(o) {
						if i == 0 {
							pfad.WriteString("M" + punkt(p))
						} else {
							pfad.WriteString(" L" + punkt(p))
						}
					}
					s.attr("d", pfad.String()+" Z")
					s.farbeSVG("fill", o.Hintergrund)
					s.attr("stroke-linejoin", "miter")
				} else {
					s.attr("d", "M"+punkt(spitzeDr.Gedreht(a))+" L"+punkt(spitzeDr.Gedreht(sp))+" L"+punkt(spitzeDr.Gedreht(b)))
					s.attr("fill", "none")
					s.farbeSVG("stroke", o.Farbe)
					s.attr("stroke-width", zahl(o.SchenkelBreite()))
					s.attr("stroke-linecap", "round")
					s.attr("stroke-linejoin", "round")
				}
				s.WriteString(`/>`)
			} else if o.Hintergrund.A > 0 && !nurSpitze && o.Spitze != nil && o.Blasenform != document.BlaseEckig {
				// Runde Blase ohne Dreieck (Spitze zu nah) und Gedankenblase: der Körper (ADR-0051 Punkt 4).
				var pfad strings.Builder
				for i, p := range document.Blasenkoerper(o) {
					if i == 0 {
						pfad.WriteString("M" + punkt(p))
					} else {
						pfad.WriteString(" L" + punkt(p))
					}
				}
				s.WriteString(`<path`)
				s.attr("d", pfad.String()+" Z")
				s.farbeSVG("fill", o.Hintergrund)
				s.WriteString(`/>`)
			} else if o.Hintergrund.A > 0 && !nurSpitze {
				g := document.Lokal(o).Grenzen() // ungedreht in der gedrehten Gruppe
				s.WriteString(`<rect`)
				s.attr("x", zahl(g.Min.X))
				s.attr("y", zahl(g.Min.Y))
				s.attr("width", zahl(g.Breite()))
				s.attr("height", zahl(g.Hoehe()))
				s.farbeSVG("fill", o.Hintergrund)
				s.WriteString(`/>`)
			}
			// Gedankenblase (ADR-0051 Nachtrag 3): die Kreise der Spitze, gefüllt oder in der Schriftfarbe umrandet.
			kreise, _ := o.Gedankenkreise()
			for _, k := range kreise {
				m := spitzeDr.Gedreht(k.Mitte)
				s.WriteString(`<circle`)
				s.attr("cx", zahl(m.X))
				s.attr("cy", zahl(m.Y))
				s.attr("r", zahl(k.Radius))
				if o.Hintergrund.A > 0 {
					s.farbeSVG("fill", o.Hintergrund)
				} else {
					s.attr("fill", "none")
					s.farbeSVG("stroke", o.Farbe)
					s.attr("stroke-width", zahl(o.SchenkelBreite()))
				}
				s.WriteString(`/>`)
			}
			if nurSpitze {
				zu()
				s.WriteString(`</g>`) // nur das Dreieck ist sichtbar: kein Text im Klartext (F-692)
				break
			}
			s.WriteString(`<text`)
			s.attr("xml:space", "preserve") // sonst falten Betrachter mehrere und führende Leerzeichen (F-343)
			s.attr("font-family", svgSchriftFuer(o.Schrift))
			s.attr("font-size", zahl(o.Schriftgrad))
			// Gewicht und Stil nach dem Schnitt, den Renderer und Editor wirklich setzen (fehlt der verlangte, steht der
			// Ersatz, ADR-0021 Nachtrag 10 Punkt 4), nicht nach dem verlangten (F-577).
			schnitt := o.Schriftdatei().Schnitt
			if schnitt&fonts.Fett != 0 {
				s.attr("font-weight", "bold")
			}
			if schnitt&fonts.Kursiv != 0 {
				s.attr("font-style", "italic")
			}
			// Export und Darstellung der Arbeitsdatei verankern jede Zeile an Mitte bzw. rechtem Ende: Setzt ein
			// Betrachter eine andere Schrift, bleibt die Ausrichtung erhalten (F-577, F-607).
			wort, anker := textAnker(o.Ausrichtung)
			if wort != "" {
				s.attr("text-anchor", wort)
			}
			s.farbeSVG("fill", o.Farbe)
			s.WriteString(`>`)
			for _, zeile := range o.Zeilen() { // Anfang nach der Ausrichtung (ADR-0021 Nachtrag 10 Punkt 6)
				s.WriteString(`<tspan`)
				s.attr("x", zahl(zeile.X+anker*zeile.Vorschub))
				s.attr("y", zahl(zeile.Grundlinie))
				s.WriteString(`>`)
				xml.EscapeText(s, []byte(zeile.Text)) // sichtbar wie im Renderer: Tabulator als vier Leerzeichen (F-343); s:inhalt behält das Original
				s.WriteString(`</tspan>`)
			}
			s.WriteString(`</text>`)
			for _, st := range o.Striche() { // als Rechtecke, nicht text-decoration (Punkt 7)
				s.WriteString(`<rect`)
				s.attr("x", zahl(st.Min.X))
				s.attr("y", zahl(st.Min.Y))
				s.attr("width", zahl(st.Breite()))
				s.attr("height", zahl(st.Hoehe()))
				s.farbeSVG("fill", o.Farbe)
				s.WriteString(`/>`)
			}
			zu()
			s.WriteString(`</g>`)
		case document.Nummer:
			s.WriteString(`<g`)
			s.attr("s:typ", "nummer")
			s.ebene(o.Ebenenwerte())
			s.attr("s:mitte", punkt(o.Mitte))
			s.attr("s:wert", strconv.Itoa(o.Wert))
			s.attr("s:radius", zahl(o.Radius))
			s.attr("s:farbe", farbeHex(o.Farbe))
			s.randAttr(o)
			s.drehungAttr(o)
			s.WriteString(`>`)
			zu := s.drehungAuf(o) // ADR-0062: die Ziffern drehen mit
			s.randDarstellung(o, false)
			s.WriteString(`<circle`)
			s.attr("cx", zahl(o.Mitte.X))
			s.attr("cy", zahl(o.Mitte.Y))
			s.attr("r", zahl(o.Radius))
			s.farbeSVG("fill", o.Farbe)
			s.WriteString(`/><text`)
			s.attr("x", zahl(o.Mitte.X))
			s.attr("y", zahl(o.Grundlinie()))
			s.attr("font-family", svgSchrift)
			s.attr("font-size", zahl(o.Radius*1.2))
			s.attr("font-weight", "bold")
			s.attr("text-anchor", "middle")
			s.attr("fill", "#ffffff")
			s.WriteString(`>` + strconv.Itoa(o.Wert) + `</text>`)
			zu()
			s.WriteString(`</g>`)
		case document.Lupe:
			s.lupe(d, o)
		}
	}
	s.WriteString(`</g>`)
}

// svgArbeitsdatei erzeugt das SVG des snAP-Blocks: Original (Verweis auf snAO) und Objekte in Original-Koordinaten,
// Ansicht und Metadaten in <metadata>.
func svgArbeitsdatei(d *document.Dokument, m Metadaten) []byte {
	o := image.Rectangle{Max: d.OriginalGroesse()}
	s := schreiber{rundlauf: true}
	s.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<svg xmlns="http://www.w3.org/2000/svg"`)
	s.attr("xmlns:s", ns)
	s.attr("s:format", strconv.Itoa(dokumentVersion(d))) // dieselbe Objektliste wie s.objekte
	s.attr("width", strconv.Itoa(o.Dx()))
	s.attr("height", strconv.Itoa(o.Dy()))
	s.attr("viewBox", fmt.Sprintf("0 0 %d %d", o.Dx(), o.Dy()))
	s.WriteString(`><metadata><s:meta`)
	// Titel, Autor, Copyright, Beschreibung kommen aus dem Dokument (ADR-0077 Punkt 2); m.Autor zählt nicht.
	e := d.Eigenschaften()
	if e.Titel != "" {
		s.attr("s:titel", e.Titel)
	}
	if e.Autor != "" {
		s.attr("s:autor", e.Autor)
	}
	if e.Copyright != "" {
		s.attr("s:copyright", e.Copyright)
	}
	if e.Beschreibung != "" {
		s.attr("s:beschreibung", e.Beschreibung)
	}
	if !m.Erstellt.IsZero() {
		s.attr("s:erstellt", m.Erstellt.UTC().Truncate(time.Second).Format(time.RFC3339))
	}
	if m.Quelle != "" {
		s.attr("s:quelle", m.Quelle)
	}
	s.attr("s:bearbeitet", strconv.FormatBool(m.Bearbeitet))
	s.WriteString(`>`)
	for _, w := range m.Schlagworte {
		s.WriteString(`<s:schlagwort>`)
		xml.EscapeText(&s, []byte(w))
		s.WriteString(`</s:schlagwort>`)
	}
	s.WriteString(`</s:meta><s:ansicht`)
	z := d.Zuschnitt()
	s.attr("s:zuschnitt", fmt.Sprintf("%d %d %d %d", z.Min.X, z.Min.Y, z.Max.X, z.Max.Y))
	s.attr("s:kante", d.Kante().Name()) // Form der Stauch-Kante (ADR-0023 Nachtrag 6, docs/format.md 7.1)
	if l := d.Leinwand(); l.A > 0 {     // auch ohne Rand: ein späterer Rand bekommt sie (ADR-0059 Nachtrag 1, F-1223)
		s.attr("s:leinwand", fmt.Sprintf("#%02x%02x%02x%02x", l.R, l.G, l.B, l.A))
	}
	if p := d.Skala(); !p.Eins() { // Ausgabeskala (ADR-0059 Nachtrag 3 Punkt 6, Nachtrag 6 Punkt 3)
		s.attr("s:skala", p.Text())
	}
	s.bildeffekte(d.BildeffekteOhneZug()) // ADR-0060 Punkt 8; ein laufender Zug zählt nicht (Nachtrag 7 Punkt 4)
	s.WriteString(`>`)
	for _, st := range d.Streifen() {
		s.WriteString(`<s:streifen`)
		s.attr("s:zeilen", strconv.FormatBool(st.Zeilen))
		s.attr("s:von", strconv.Itoa(st.Von))
		s.attr("s:bis", strconv.Itoa(st.Bis))
		s.WriteString(`/>`)
	}
	s.WriteString(`</s:ansicht></metadata><image`)
	s.attr("x", "0")
	s.attr("y", "0")
	s.attr("width", strconv.Itoa(o.Dx()))
	s.attr("height", strconv.Itoa(o.Dy()))
	s.attr("href", "schnapp:original") // steht im Block snAO
	s.WriteString(`/>`)
	s.objekte(d, nil)
	s.WriteString("</svg>\n")
	return []byte(s.String())
}

// --- Lesen ---

// inhalt ist, was das SVG eines snAP-Blocks beschreibt.
type inhalt struct {
	breite, hoehe int
	zuschnitt     image.Rectangle
	streifen      []document.Streifen
	kante         document.Kante       // s:kante; fehlt es oder ist es unbekannt, KanteZacken (ADR-0023 Nachtrag 6)
	leinwand      color.NRGBA          // s:leinwand ab Version 6; fehlt es oder ist es ungültig, durchsichtig (ADR-0059)
	skala         document.Skala       // s:skala ab Version 7; fehlt es oder ist es ungültig, 100 % (ADR-0059 Nachtrag 3)
	effekte       document.Bildeffekte // s:rahmen, s:ecken, s:bildschatten ab Version 8; ungültig: nicht gesetzt (ADR-0060)
	objekte       []document.Objekt
	meta          Metadaten
	// eigenschaften aus s:meta: s:autor immer, s:titel, s:copyright, s:beschreibung ab Version 15 (ADR-0077 Punkt 2)
	eigenschaften document.Eigenschaften
}

func attrs(e xml.StartElement) map[string]string {
	m := map[string]string{}
	for _, a := range e.Attr {
		if a.Name.Space == ns {
			m[a.Name.Local] = a.Value
		} else if a.Name.Space == "" {
			m["svg:"+a.Name.Local] = a.Value
		}
	}
	return m
}

type leser struct {
	a       map[string]string
	err     error
	version int // Formatversion der Datei; 0 = unbekannt (nur für Angaben, die erst ab einer Version gelten)
	// freiRest zählt die Freihand-Punkte, die der Leser der ganzen Datei noch annimmt (document.MaxFreihandGesamt,
	// F-1049); nil = ohne Zählung (Werte außerhalb einer Datei).
	freiRest *int
	groesse  image.Point // Größe des Originals (s:width, s:height), für die Obergrenze der Randbreite
}

func (l *leser) fehler(format string, args ...any) {
	if l.err == nil {
		l.err = fmt.Errorf("%w: "+format, append([]any{ErrBeschaedigt}, args...)...)
	}
}

func (l *leser) text(name string) string {
	v, ok := l.a[name]
	if !ok {
		l.fehler("Attribut %s fehlt", name)
	}
	return v
}

// dezimal prüft die Schreibweise einer Zahl nach docs/format.md 5.2: nur Ziffern, Punkt, Minus und Exponent (`e`/`E`),
// ein Plus nur als Vorzeichen des Exponenten (`1e+06`, wie der Schreiber es mit %g erzeugt). Hexadezimale Gleitkomma-
// zahlen, Unterstriche, `+7`, `Inf` und `NaN` fallen hier heraus, obwohl strconv sie annähme.
func dezimal(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c >= '0' && c <= '9', c == '.', c == '-', c == 'e', c == 'E':
		case c == '+' && i > 0 && (s[i-1] == 'e' || s[i-1] == 'E'):
		default:
			return false
		}
	}
	return true
}

// parseZahl liest eine Zahl in der Schreibweise von dezimal; ok ist falsch bei NaN, Inf und anderer Schreibweise.
func parseZahl(s string) (float64, bool) {
	if !dezimal(s) {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	return f, err == nil && !math.IsNaN(f) && !math.IsInf(f, 0)
}

// parseGanz liest eine ganze Zahl: optionales Minus, Ziffern, kein Plus (docs/format.md 5.2).
func parseGanz(s string) (int, bool) {
	if s == "" || s[0] == '+' {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
}

func (l *leser) zahl(name string) float64 {
	f, ok := parseZahl(l.text(name))
	if !ok {
		l.fehler("Zahl %s ungültig", name)
	}
	return f
}

func (l *leser) ganz(name string) int {
	n, ok := parseGanz(l.text(name))
	if !ok {
		l.fehler("Ganzzahl %s ungültig", name)
	}
	return n
}

func (l *leser) punkt(name string) document.Punkt {
	x, y, ok := strings.Cut(l.text(name), ",")
	fx, ok1 := parseZahl(x)
	fy, ok2 := parseZahl(y)
	if !ok || !ok1 || !ok2 {
		l.fehler("Punkt %s ungültig", name)
	}
	return document.Pt(fx, fy)
}

// punkte liest eine Liste von Punkten, durch einzelne Leerzeichen getrennt (docs/format.md 8.9), höchstens
// document.MaxFreihandPunkte; mehr oder ein ungültiger Punkt beschädigen die Datei.
func (l *leser) punkte(name string) []document.Punkt {
	return l.punkteZahl(name, 2, document.MaxFreihandPunkte)
}

// punkteZahl ist punkte mit mindestens min und höchstens max Punkten (s:ecken des Vielecks: 3 bis
// document.MaxVieleckEcken, ADR-0065 Punkt 6); die Punkte zählen zur Gesamtgrenze wie die der Freihand.
func (l *leser) punkteZahl(name string, min, max int) []document.Punkt {
	text := l.text(name)
	// Erst zählen, dann teilen: strings.Split legt sonst ein Feld je Leerzeichen an (F-1035).
	n := strings.Count(text, " ") + 1
	if n < min || n > max {
		l.fehler("Punkte %s: %d (%d bis %d)", name, n, min, max)
		return nil
	}
	if l.freiRest != nil {
		// Vor dem Teilen und Anlegen abziehen (F-1049): die Summe über alle Striche, nicht nur je Strich.
		if *l.freiRest -= n; *l.freiRest < 0 {
			l.fehler("mehr als %d Freihand-Punkte in der Datei", document.MaxFreihandGesamt)
			return nil
		}
	}
	teile := strings.Split(text, " ")
	pts := make([]document.Punkt, 0, len(teile))
	// Der erste Punkt steht absolut, jeder weitere als Abstand zu seinem Vorgänger (F-1045). Die Summe läuft ungerundet
	// weiter; auf 1/100 px rundet jede Lage document.NeuerFreihand: so sammelt sich kein Rundungsfehler an.
	var sx, sy float64
	for _, t := range teile {
		x, y, ok := strings.Cut(t, ",")
		fx, ok1 := parseZahl(x)
		fy, ok2 := parseZahl(y)
		if !ok || !ok1 || !ok2 {
			l.fehler("Punkte %s ungültig", name)
			return nil
		}
		sx, sy = sx+fx, sy+fy
		if math.IsInf(sx, 0) || math.IsInf(sy, 0) {
			l.fehler("Punkte %s ungültig", name)
			return nil
		}
		pts = append(pts, document.Pt(sx, sy))
	}
	return pts
}

// punkteRelativ schreibt Punkte für s:punkte (docs/format.md 8.9): der erste absolut, die übrigen als Abstand zum
// Vorgänger, alle in ganzen Hundertsteln, gerechnet aus den auf 1/100 px gerundeten Lagen (kein Fehler sammelt sich an).
// Freihand-Punkte liegen schon auf Hundertsteln (document.Freihand.MitPunkten), die Rundung hier ändert dann nichts.
func punkteRelativ(pts []document.Punkt) []string {
	hundertstel := func(f float64) int64 { return int64(math.Round(f * 100)) }
	teile := make([]string, len(pts))
	var vx, vy int64
	for i, p := range pts {
		x, y := hundertstel(p.X), hundertstel(p.Y)
		teile[i] = hundertstelText(x-vx) + "," + hundertstelText(y-vy)
		vx, vy = x, y
	}
	return teile
}

// freihandDarstellung zeichnet den freien Strich für Betrachter: ein Pfad mit runden Enden und Ecken, gemustert im
// Export als ausdrückliche Stücke wie der Pfeilschaft (ADR-0021 Nachtrag 25), in der Arbeitsdatei als Näherung.
func (s *schreiber) freihandDarstellung(o document.Freihand) {
	pts := o.Punkte()
	if o.Strich.Art != document.StrichVoll && !s.rundlauf {
		s.musterSVG(document.StrichAbschnitte(pts, o.Strich.Art, o.Strich.Breite), o.Strich.Breite, o.Strich.Farbe)
		return
	}
	s.WriteString(`<path`)
	s.attr("d", freihandPfad(pts))
	s.attr("fill", "none")
	s.farbeSVG("stroke", o.Strich.Farbe)
	s.attr("stroke-width", zahl(o.Strich.Breite))
	s.attr("stroke-linecap", "round")
	s.attr("stroke-linejoin", "round")
	s.strichNaeherung(o.Strich, true)
	s.WriteString(`/>`)
}

// freihandPfad schreibt den Linienzug als Pfad für Betrachter: `M` mit dem ersten Punkt, `l` mit den übrigen relativ zum
// Vorgänger, dieselben Zahlen wie s:punkte (F-1036, F-1045). Die Darstellung ist informativ.
func freihandPfad(pts []document.Punkt) string {
	teile := punkteRelativ(pts)
	if len(teile) == 0 {
		return ""
	}
	d := "M" + teile[0]
	if len(teile) > 1 {
		d += "l" + strings.Join(teile[1:], " ")
	}
	return d
}

// hundertstelText schreibt n/100 in der kürzesten Form (-210 → -2.1).
func hundertstelText(n int64) string { return strconv.FormatFloat(float64(n)/100, 'f', -1, 64) }

func (l *leser) farbe(name string) color.NRGBA {
	c, ok := farbeAusText(l.text(name))
	if !ok {
		l.fehler("Farbe %s ungültig", name)
	}
	return c
}

// farbeAusText liest eine Farbe der Syntax 5.2: genau `#` und acht Hexziffern, in beiden Schreibweisen; kein Leerraum,
// kein Vorzeichen.
func farbeAusText(v string) (color.NRGBA, bool) {
	if len(v) != 9 || v[0] != '#' {
		return color.NRGBA{}, false
	}
	n, err := strconv.ParseUint(v[1:], 16, 32)
	if err != nil {
		return color.NRGBA{}, false
	}
	return color.NRGBA{R: uint8(n >> 24), G: uint8(n >> 16), B: uint8(n >> 8), A: uint8(n)}, true
}

func (l *leser) strich(name string) document.Strich {
	f, b, _ := strings.Cut(l.text(name), " ")
	l.a["_f"], l.a["_b"] = f, b
	return document.Strich{Farbe: l.farbe("_f"), Breite: l.zahl("_b")}
}

// strichart liest s:strichart (ADR-0021 Nachtrag 25): erst ab Version 2; fehlend, unbekannt oder in Version 1 voll
// (docs/format.md 11, Regel 3).
func (l *leser) strichart() document.Strichart {
	if l.version < versionStrichart {
		return document.StrichVoll
	}
	a, _ := document.StrichartAus(l.a["strichart"])
	return a
}

// strichMitArt ist strich samt s:strichart.
func (l *leser) strichMitArt(name string) document.Strich {
	st := l.strich(name)
	st.Art = l.strichart()
	return st
}

// bereich liest eine Fläche `x0,y0 x1,y1` (docs/format.md 5.2); die Ordnung der Ecken prüft das Objekt.
func (l *leser) bereich(name string) document.Rechteck {
	min, max, _ := strings.Cut(l.text(name), " ")
	l.a["_min"], l.a["_max"] = min, max
	return document.Rechteck{Min: l.punkt("_min"), Max: l.punkt("_max")}
}

func (l *leser) objekt(typ string) document.Objekt {
	o := l.objektOhneEbene(typ)
	if o == nil {
		return nil
	}
	switch typ {
	case "kasten", "text", "nummer", "stempel": // s:drehung nur an diesen (ADR-0062 Punkt 4)
		o = l.leseDrehung(o)
	}
	return l.leseRand(document.MitEbene(o, leseEbene(l.a, l.version)))
}

func (l *leser) objektOhneEbene(typ string) document.Objekt {
	switch typ {
	case "pfeil":
		// s:ende und s:anfang gibt es erst ab Version 2 (ADR-0021 Nachtrag 20); fehlend oder unbekannt: Dreieck bei B,
		// keine bei A. In Version 1 sind sie unbekannter Inhalt (docs/format.md 11, Regel 3).
		p := document.Pfeil{A: l.punkt("a"), B: l.punkt("b"), K: l.punkt("k"), Strich: l.strich("strich")}
		if l.version >= versionPfeilKoepfe {
			ende, anfang := document.KopfDreieck, document.KopfKeine
			if v, da := l.a["ende"]; da {
				if k, ok := document.KopfartAus(v); ok {
					ende = k
				}
			}
			if v, da := l.a["anfang"]; da {
				if k, ok := document.KopfartAus(v); ok {
					anfang = k
				}
			}
			p = p.MitKoepfen(anfang, ende)
		}
		p.Strich.Art = l.strichart()
		return p
	case "stempel": // ADR-0052 Punkt 4; ein unbekannter Name bleibt und zeigt das Zeichen „question“ (Punkt 3)
		return document.Stempel{Name: l.text("zeichen"), Bereich: l.bereich("bereich"), Farbe: l.farbe("farbe"),
			Grund: l.farbe("grund")}
	case "kasten":
		k := document.Kasten{Bereich: l.bereich("bereich"), Strich: l.strichMitArt("strich"), Fuellung: l.farbe("fuellung"),
			Eckradius: l.zahl("eckradius")}
		// s:form gibt es erst ab Version 2 (ADR-0047 Punkt 6); ein unbekannter Wert ist ein Rechteck (Regel 3, §11).
		if l.version >= versionEllipse && l.a["form"] == "ellipse" {
			k.Form = document.FormEllipse
		}
		// s:aussen gibt es erst ab Version 5 (ADR-0053 Punkt 8); davor ist es unbekannter Inhalt (Regel 3, §11).
		k.Aussen = l.version >= versionSpotlight && l.a["aussen"] == "true"
		return k
	case "text":
		t := document.Text{Ort: l.punkt("ort"), Inhalt: l.text("inhalt"), Schriftgrad: l.zahl("grad"),
			Farbe: l.farbe("farbe"), Hintergrund: l.farbe("hintergrund"), BreiteGrenze: l.zahl("umbruch")}
		if l.version < versionUmbruch { // vor Version 9 gespeichert, aber ohne Wirkung (ADR-0021 Nachtrag 30 Punkt 7)
			t.BreiteGrenze = 0
		}
		leseTextStil(&t, l.a)
		// s:spitze gibt es erst ab Version 2 (ADR-0021 Nachtrag 13 Punkt 7); in Version 1 ist es unbekannter Inhalt,
		// ignoriert (docs/format.md 11, Regel 3).
		if _, da := l.a["spitze"]; da && l.version >= versionSpitze {
			sp := l.punkt("spitze")
			t.Spitze = &sp
			// s:form, fehlend oder unbekannt: eckig (ADR-0051 Punkt 5); nur mit Spitze (Nachtrag 1).
			if f, ok := document.BlasenformAus(l.a["form"]); ok {
				t.Blasenform = f
			}
		}
		return t
	case "nummer":
		return document.Nummer{Mitte: l.punkt("mitte"), Wert: l.ganz("wert"), Radius: l.zahl("radius"),
			Farbe: l.farbe("farbe")}
	case "lupe":
		lu := document.Lupe{Quelle: l.bereich("quelle"), Ziel: l.bereich("ziel"), Strich: l.strichMitArt("strich")}
		// s:form: fehlend oder unbekannt heißt Rechteck (ADR-0050 Punkt 8). Eine Lupe in Version 1 ist ohnehin beschädigt,
		// eine Prüfung der Version entfällt hier.
		if f, ok := document.LupenformAus(l.a["form"]); ok {
			lu.Form = f
		}
		return lu
	case "vieleck": // ADR-0065 Punkt 6 (vieleck.go)
		return l.leseVieleck()
	case "freihand": // ADR-0049 Punkt 6
		return l.leseFlaeche(document.NeuerFreihand(l.punkte("punkte"), l.strichMitArt("strich")))
	}
	// Unbekannte Objekttypen aus neueren Fassungen: als Fehler melden statt still verlieren.
	l.fehler("unbekannter Objekttyp %q", typ)
	return nil
}

// leseSVG liest das SVG eines snAP-Blocks streng: nur die eigenen Attribute zählen, Darstellungselemente werden
// übergangen, Verweise werden nie aufgelöst.
func leseSVG(r io.Reader) (*inhalt, error) {
	dec := xml.NewDecoder(io.LimitReader(r, maxSVG))
	dec.Strict = true
	var (
		in              inhalt
		tiefe, elemente int
		version         = -1
		freiRest        = document.MaxFreihandGesamt
		hatZuschnitt    bool
		inSchlagwort    bool
		inObjekt        int        // Tiefe des aktuellen Objekts, 0 = keins
		eltern          []xml.Name // Vorfahren des aktuellen Elements
	)
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%w: SVG: %v", ErrBeschaedigt, err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			tiefe++
			if elemente++; elemente > maxElemente || tiefe > maxTiefe {
				return nil, fmt.Errorf("%w: SVG zu groß oder zu tief", ErrZuGross)
			}
			elternteil := xml.Name{}
			if len(eltern) > 0 {
				elternteil = eltern[len(eltern)-1]
			}
			eltern = append(eltern, t.Name)
			if inObjekt > 0 {
				continue // Darstellung eines Objekts
			}
			l := &leser{a: attrs(t), version: version, freiRest: &freiRest, groesse: image.Pt(in.breite, in.hoehe)}
			// Ein Element mit s:typ ist ein Objekt (docs/format.md 8); die Strukturelemente tragen es nie, auch nicht
			// leer. Ein leeres s:typ ist ebenfalls beschädigt, nicht „kein Objekt“.
			_, hatTyp := l.a["typ"]
			strukturell := tiefe == 1 || t.Name.Space == ns && (t.Name.Local == "meta" || t.Name.Local == "ansicht" ||
				t.Name.Local == "streifen" && elternteil == (xml.Name{Space: ns, Local: "ansicht"}) ||
				t.Name.Local == "schlagwort" && elternteil == (xml.Name{Space: ns, Local: "meta"}))
			if hatTyp && strukturell {
				return nil, fmt.Errorf("%w: s:typ an einem Strukturelement (%s)", ErrBeschaedigt, t.Name.Local)
			}
			if hatTyp && l.a["typ"] == "" {
				return nil, fmt.Errorf("%w: leeres s:typ", ErrBeschaedigt)
			}
			switch {
			case t.Name.Local == "svg" && tiefe == 1:
				// Die Version entscheidet vor jedem Inhalt (docs/format.md 11, Regel 2, F-387): eine neuere Fassung
				// darf nicht an ihren unbekannten Objekten als beschädigt scheitern; Version 0 gab es nie.
				version = l.ganz("format")
				if l.err != nil {
					return nil, l.err
				}
				if version < 1 {
					return nil, fmt.Errorf("%w: Formatversion %d ungültig", ErrBeschaedigt, version)
				}
				if version > FormatVersion {
					return nil, fmt.Errorf("%w: %d > %d", ErrFormatNeuer, version, FormatVersion)
				}
				in.breite, in.hoehe = l.ganz("svg:width"), l.ganz("svg:height")
			case tiefe == 1:
				return nil, fmt.Errorf("%w: Wurzel ist kein svg", ErrBeschaedigt)
			case t.Name.Space == ns && t.Name.Local == "meta":
				in.meta = Metadaten{Autor: l.a["autor"], Quelle: l.a["quelle"], Bearbeitet: l.a["bearbeitet"] == "true"}
				in.eigenschaften = document.Eigenschaften{Autor: l.a["autor"]}
				if version >= versionEigenschaften {
					in.eigenschaften.Titel, in.eigenschaften.Copyright = l.a["titel"], l.a["copyright"]
					in.eigenschaften.Beschreibung = l.a["beschreibung"]
				} else {
					// Vor Version 15 war s:autor freier Text ohne Grenze: bereinigen und kürzen statt „beschädigt“
					// (Kritik 08.12. K-5, docs/format.md Abschnitt 6).
					in.eigenschaften.Autor = document.KuerzeZeile(in.eigenschaften.Bereinige().Autor)
				}
				if err := document.PruefeEigenschaften(in.eigenschaften); err != nil {
					l.fehler("%v", err)
				}
				if e := l.a["erstellt"]; e != "" {
					zeit, err := time.Parse(time.RFC3339, e)
					if err != nil {
						l.fehler("Datum ungültig")
					}
					in.meta.Erstellt = zeit
				}
			case t.Name.Space == ns && t.Name.Local == "schlagwort" && elternteil == (xml.Name{Space: ns, Local: "meta"}):
				inSchlagwort = true
				in.meta.Schlagworte = append(in.meta.Schlagworte, "")
			case t.Name.Space == ns && t.Name.Local == "ansicht":
				// vier ganze Zahlen, einzelne Leerzeichen, nichts davor oder danach (docs/format.md 5.2)
				var z [4]int
				zText := l.text("zuschnitt")
				var teile []string
				if strings.Count(zText, " ") == 3 { // erst zählen, dann teilen (F-1035)
					teile = strings.Split(zText, " ")
				}
				if len(teile) != 4 {
					l.fehler("Zuschnitt ungültig")
				} else {
					for i, teil := range teile {
						var ok bool
						if z[i], ok = parseGanz(teil); !ok {
							l.fehler("Zuschnitt ungültig")
						}
					}
				}
				in.zuschnitt, hatZuschnitt = image.Rect(z[0], z[1], z[2], z[3]), true
				// Ein Rand (Zuschnitt über das Original hinaus) gehört zu Version 6 (ADR-0059 Punkt 6): in einer
				// älteren Datei beschädigt, wie bisher.
				if version < versionLeinwand && l.err == nil && !in.zuschnitt.In(image.Rect(0, 0, in.breite, in.hoehe)) {
					l.fehler("Zuschnitt außerhalb des Bilds vor Formatversion %d", versionLeinwand)
				}
				// Leinwandfarbe ist Darstellung: fehlt sie, ist sie ungültig oder steht sie in einer älteren Version,
				// gilt durchsichtig.
				if version >= versionLeinwand {
					in.leinwand, _ = farbeAusText(l.a["leinwand"])
				}
				// Ausgabeskala ist ebenso Darstellung (ADR-0059 Nachtrag 3 Punkt 6): fehlt sie, ist sie ungültig oder
				// steht sie in einer älteren Version, gilt 100 %. Nachkommastellen erst ab Version 14 (Nachtrag 6 Punkt 3).
				if p, ok := document.SkalaAusText(l.a["skala"], version < versionSkalaGenau); ok &&
					version >= versionSkala && p.Gueltig() {
					in.skala = p
				}
				// Bildeffekte sind ebenso Darstellung (ADR-0060 Punkt 8).
				if version >= versionEffekte {
					in.effekte = leseBildeffekte(l.a)
				}
				// Form der Kante: Fehlt sie (ältere Dateien) oder ist sie unbekannt (neuere Form), gilt zigzag — kein
				// Schaden, die Kante ist Darstellung (docs/format.md 7.1, Regel 3 in 11).
				in.kante, _ = document.KanteAus(l.a["kante"])
			case t.Name.Space == ns && t.Name.Local == "streifen" && elternteil == (xml.Name{Space: ns, Local: "ansicht"}):
				in.streifen = append(in.streifen, document.Streifen{Zeilen: l.text("zeilen") == "true",
					Von: l.ganz("von"), Bis: l.ganz("bis")})
			case hatTyp:
				// Die Lupe gibt es erst ab Version 2 (ADR-0033 Punkt 5): In einer Datei der Version 1 ist sie ein
				// unbekannter Objekttyp, wie für einen Leser dieser Version.
				if l.a["typ"] == "lupe" && version < versionLupe {
					return nil, fmt.Errorf("%w: Objekttyp \"lupe\" erst ab Formatversion %d", ErrBeschaedigt, versionLupe)
				}
				if l.a["typ"] == "freihand" && version < versionFreihand {
					return nil, fmt.Errorf("%w: Objekttyp \"freihand\" erst ab Formatversion %d", ErrBeschaedigt, versionFreihand)
				}
				if l.a["typ"] == "stempel" && version < versionStempel {
					return nil, fmt.Errorf("%w: Objekttyp \"stempel\" erst ab Formatversion %d", ErrBeschaedigt, versionStempel)
				}
				if l.a["typ"] == "vieleck" && version < versionVieleck {
					return nil, fmt.Errorf("%w: Objekttyp \"vieleck\" erst ab Formatversion %d", ErrBeschaedigt, versionVieleck)
				}
				if o := l.objekt(l.a["typ"]); o != nil {
					in.objekte = append(in.objekte, o)
				}
				inObjekt = tiefe
			}
			if l.err != nil {
				return nil, l.err
			}
		case xml.EndElement:
			if inObjekt == tiefe {
				inObjekt = 0
			}
			inSchlagwort = false
			eltern = eltern[:len(eltern)-1]
			tiefe--
		case xml.CharData:
			if inSchlagwort {
				in.meta.Schlagworte[len(in.meta.Schlagworte)-1] += string(t)
			}
		}
	}
	switch {
	case version < 1:
		return nil, fmt.Errorf("%w: Formatversion fehlt", ErrBeschaedigt)
	case !hatZuschnitt:
		return nil, fmt.Errorf("%w: Ansicht fehlt", ErrBeschaedigt)
	}
	return &in, nil
}

// pfeilDarstellung schreibt die sichtbare Gestalt eines Pfeils (ADR-0021 Nachtrag 19): ohne Kopf die Kurve als Strich mit
// runden Enden; mit Kopf den gekürzten Schaft als Strich mit geraden Enden, je Kopf ein gefülltes Vieleck und an einem
// Ende ohne Kopf eine halbe Scheibe.
//
// Kopf und halbe Scheibe reichen um pfeilFuge (höchstens die Länge des Schafts) in den Schaft zurück: SVG-Renderer glätten
// jede Form für sich, an einer gemeinsamen Kante bliebe eine helle Fuge (F-826). Damit eine durchscheinende Farbe die
// Überlappung nicht doppelt deckt, steht sie dann deckend in einer Gruppe mit opacity — wie im Renderer, der den Pfeil
// in einer Füllung zeichnet.
func (s *schreiber) pfeilDarstellung(o document.Pfeil) {
	f := o.Form()
	hw := o.Strich.Breite / 2
	farbe := o.Strich.Farbe
	if o.Strich.Art != document.StrichVoll && !s.rundlauf {
		s.pfeilGemustert(o, f)
		return
	}
	if len(f.Koepfe) == 0 {
		s.WriteString(`<path`)
		s.attr("d", "M"+punkt(o.A)+" Q"+punkt(o.K)+" "+punkt(o.B))
		s.attr("fill", "none")
		s.farbeSVG("stroke", farbe)
		s.attr("stroke-width", zahl(o.Strich.Breite))
		s.attr("stroke-linecap", "round")
		s.strichNaeherung(o.Strich, true)
		s.WriteString(`/>`)
		return
	}
	if farbe.A > 0 && farbe.A < 255 {
		s.WriteString(`<g`)
		s.attr("opacity", zahl(float64(farbe.A)/255))
		s.WriteString(`>`)
		farbe.A = 255
		defer s.WriteString(`</g>`)
	}
	fuge := 0.0
	if f.TB > f.TA {
		fuge = min(pfeilFuge, linienLaenge(f.Schaft))
		a, k, b := o.Teilstueck(f.TA, f.TB)
		s.WriteString(`<path`)
		s.attr("d", "M"+punkt(a)+" Q"+punkt(k)+" "+punkt(b))
		s.attr("fill", "none")
		s.farbeSVG("stroke", farbe)
		s.attr("stroke-width", zahl(o.Strich.Breite))
		s.strichNaeherung(o.Strich, false)
		s.WriteString(`/>`)
		if len(f.Koepfe) == 1 && len(f.Schaft) >= 2 { // das andere Ende rund
			ende, nach := f.Schaft[0], f.Schaft[1]
			if f.Koepfe[0].AmAnfang {
				ende, nach = f.Schaft[len(f.Schaft)-1], f.Schaft[len(f.Schaft)-2]
			}
			s.halbeScheibe(ende, nach, hw, fuge, farbe)
		}
	}
	for _, k := range f.Koepfe {
		u := k.Umriss(hw)
		if fuge > 0 {
			// Zurück in den Schaft: entgegen der Richtung nach außen, die zur Schaftnormalen n gehört (links(r) = n).
			n := k.SchaftNormale
			zurueck := document.Pt(-n.Y, n.X).Mal(fuge)
			u = append(append([]document.Punkt{u[0].Plus(zurueck)}, u...), u[len(u)-1].Plus(zurueck))
		}
		d := "M" + punkt(u[0])
		for _, q := range u[1:] {
			d += " L" + punkt(q)
		}
		s.WriteString(`<path`)
		s.attr("d", d+" Z")
		s.farbeSVG("fill", farbe)
		s.WriteString(`/>`)
	}
}

// pfeilFuge ist, wie weit Kopf und halbe Scheibe eines Pfeils im SVG in den Schaft zurückreichen (Pixel des Originals):
// ein ganzes Pixel, damit jedes Pixel an der Kante von einer der beiden Formen ganz gedeckt ist (F-826).
const pfeilFuge = 1.0

// linienLaenge ist die Länge des Linienzugs pts.
func linienLaenge(pts []document.Punkt) float64 {
	l := 0.0
	for i := 1; i < len(pts); i++ {
		l += pts[i].Minus(pts[i-1]).Laenge()
	}
	return l
}

// halbeScheibe schreibt die runde Kappe am Ende ende eines Strichs der halben Breite hw, dessen Nachbarpunkt nach ist;
// sie reicht um fuge in den Strich zurück (pfeilDarstellung).
func (s *schreiber) halbeScheibe(ende, nach document.Punkt, hw, fuge float64, farbe color.NRGBA) {
	d := ende.Minus(nach)
	l := d.Laenge()
	if l < 1e-9 || !(hw > 0) {
		return
	}
	r := d.Mal(1 / l)
	n := document.Pt(-r.Y, r.X)
	von, bis := ende.Minus(n.Mal(hw)), ende.Plus(n.Mal(hw))
	zurueck := r.Mal(-fuge)
	// Von rechts (−n) über die Außenseite ende + r·hw nach links (+n) wächst der Winkel immer: SVG-Flag 1.
	pfad := "M" + punkt(von.Plus(zurueck)) + " L" + punkt(von) + " A" + zahl(hw) + " " + zahl(hw) + " 0 0 1 " + punkt(bis) +
		" L" + punkt(bis.Plus(zurueck)) + " Z"
	if fuge <= 0 {
		pfad = "M" + punkt(von) + " A" + zahl(hw) + " " + zahl(hw) + " 0 0 1 " + punkt(bis) + " Z"
	}
	s.WriteString(`<path`)
	s.attr("d", pfad)
	s.farbeSVG("fill", farbe)
	s.WriteString(`/>`)
}

// stempelDarstellung schreibt Plakette und Zeichen des Stempels o: die runde Plakette als <ellipse>, sonst ein Pfad,
// das Zeichen als ein Pfad aus allen Teilen (gleich gerichtet, die Füllregel nonzero ergibt ihre Vereinigung: eine
// durchscheinende Farbe deckt Überlappungen nicht doppelt, F-1090). Punkte auf Hundertstel gerundet (F-1091).
func (s *schreiber) stempelDarstellung(o document.Stempel) {
	h := func(v float64) string { return zahl(math.Round(v*100) / 100) }
	pfad := func(teile []document.StempelTeil, grund bool) string {
		var b strings.Builder
		for _, t := range teile {
			if t.Grund != grund {
				continue
			}
			for i, p := range t.Punkte {
				if i == 0 {
					b.WriteString("M")
				} else {
					b.WriteString("L")
				}
				b.WriteString(h(p.X) + "," + h(p.Y))
			}
			b.WriteString("Z")
		}
		return b.String()
	}
	teile := document.StempelTeile(o)
	if o.Grund.A > 0 {
		if document.PlaketteRund(o) {
			b := o.Bereich
			s.WriteString(`<ellipse`)
			s.attr("cx", h((b.Min.X+b.Max.X)/2))
			s.attr("cy", h((b.Min.Y+b.Max.Y)/2))
			s.attr("rx", h(b.Breite()/2))
			s.attr("ry", h(b.Hoehe()/2))
		} else {
			s.WriteString(`<path`)
			s.attr("d", pfad(teile, true))
		}
		s.farbeSVG("fill", o.Grund)
		s.WriteString(`/>`)
	}
	if d := pfad(teile, false); d != "" {
		s.WriteString(`<path`)
		s.attr("d", d)
		s.farbeSVG("fill", o.Farbe)
		s.WriteString(`/>`)
	}
}
