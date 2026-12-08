// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Logik der Exporttafel (ADR-0025 Nachtrag 5) ohne Zeichnen: Format, Qualität, Fokus und Tasten, Kodieren im
// Hintergrund mit Zähler (die jüngste Wahl gewinnt). Zeichnen und Ereignisse in exportvorschau.go.

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math"
	"slices"
	"strconv"
	"strings"

	"gioui.org/io/key"
	"gioui.org/widget"
	"golang.org/x/image/webp"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/export"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/palette"
)

// Ziele der Exporttafel (Tab-Folge); die Qualität zählt nur bei JPEG und verlustbehaftetem WebP, das Kästchen
// (ezSchalter: „Lossless“ bei WebP, „Reduce colors“ bei PNG) nur bei WebP und PNG, Farben, Dithering und Palette nur
// mit Palette (ADR-0025 Nachtrag 8).
const (
	ezFormat = iota
	ezSchalter
	ezQualitaet
	ezFarben
	ezDither
	ezPalette
	ezMetadaten   // Kästchen „Include metadata“ (ADR-0077 Punkt 5), in jedem Format
	ezEigenschaft // Knopf „Properties…“ öffnet die gleichnamige Tafel
	ezAbbrechen
	ezExportieren
	ezAnzahl
)

// exportVorgabe ist die Wahl der Tafel; das Fenster merkt sie (Punkt 4).
type exportVorgabe struct {
	format    export.Format
	qualitaet int // JPEG 1 bis 100
	webp      int // WebP: 0 verlustfrei (Voreinstellung), sonst Qualität 1 bis 100 (ADR-0068 Nachtrag 1)
	// webpVerlust ist die Qualität, die gilt, sobald „Lossless“ ausgeschaltet wird (Voreinstellung 90; ADR-0025
	// Nachtrag 8 Punkt 3); sie bleibt über das Ein- und Ausschalten gemerkt.
	webpVerlust int
	gif         gifVorgabe
}

// exportKodiert ist das Ergebnis eines Kodierens im Hintergrund.
type exportKodiert struct {
	gen     int
	bytes   int           // Dateigröße
	klein   image.Image   // so, wie es in die Datei geht (JPEG/GIF wieder gelesen), verkleinert; nil: das gerenderte zeigen
	palette color.Palette // Palette des GIF
	err     error
}

// exportAuftrag hält, was die Tafel zeigte, bis der Dateidialog antwortet: geschrieben wird dieser Abzug mit diesem
// Bild und dieser Wahl (Sitzungs-Kritik B-2, B-5).
type exportAuftrag struct {
	d    *document.Dokument
	bild image.Image
	v    exportVorgabe
	// angaben: Titel, Autor, Copyright, Beschreibung und Schlagworte, wenn „Include metadata“ gesetzt war (ADR-0077
	// Punkt 5); nil: keine.
	angaben *export.Angaben
}

// optionen sind die Optionen des Schreibens: Qualität nur, wenn die Tafel JPEG zeigte.
// f ist das Format, das tatsächlich geschrieben wird (der Dateidialog kann über die Endung ein anderes wählen als die
// Tafel): GIF bekommt immer die Palette der Tafel, PNG sie, wenn dort „Colors“ gesetzt ist (F-1544, ADR-0068 Punkt 1).
func (a *exportAuftrag) optionen(f export.Format, ohneGrenze bool) export.Optionen {
	o := export.Optionen{OhneGrenze: ohneGrenze}
	if a != nil {
		o.Angaben = a.angaben
	}
	if a != nil && a.v.format == export.JPG {
		o.Qualitaet = a.v.qualitaet
	}
	if a != nil && a.v.format == export.WEBP && f == export.WEBP {
		o.WebPQualitaet = a.v.webp // Qualität nur, wenn die Tafel WebP zeigte; sonst verlustfrei
	}
	if a != nil && f == export.GIF {
		o.GIF = a.v.gif.wahl()
	}
	// Die gemerkte Palette nur, wenn die Tafel PNG oder GIF zeigte — wie Qualität und WebP gilt keine verdeckte Wahl (F-1565).
	if a != nil && f == export.PNG && a.v.gif.pngAn && (a.v.format == export.PNG || a.v.format == export.GIF) {
		w := a.v.gif.wahl()
		o.PNGPalette = &w
	}
	return o
}

// schliesseOhneFokus schließt die Tafel ohne Fokusbefehl (auch beim Wechsel der Aufnahme). Ein laufendes Rendern
// gehört dem Fenster (editor.vl); ein laufendes Kodieren bleibt gemerkt (laeuft, ergebnis), damit höchstens eins
// zugleich läuft — seine Antwort trägt eine alte Nummer (gen) und fällt weg (ADR-0057 Nachtrag 4).
func (t *exportTafel) schliesseOhneFokus() {
	t.fokusAuf(ezExportieren)
	t.offen, t.d, t.vorlage, t.vv, t.kodiert = false, nil, nil, tafelVorschau{}, nil
	t.reglerZ = false // wie die Web-Tafel: ein Zug endet mit der Tafel
}

// exportTafel ist der Zustand der Tafel „Export“.
type exportTafel struct {
	offen   bool
	v       exportVorgabe
	gesetzt bool
	ziel    int
	qText   string
	qNeu    bool
	knopf   [ezAnzahl]widget.Clickable
	kreuz   widget.Clickable

	d        *document.Dokument
	vorlage  *druckVorschau // gerendertes Bild (wie beim Drucken), nil bis fertig
	vv       tafelVorschau  // wartet auf das Rendern des Fensters (editor.vl)
	gen      int            // Zähler der Wahl; jedes Kodieren trägt den Stand, zu dem es gehört
	kodiert  *exportKodiert // passend zu gen, sonst nil
	laeuft   bool           // ein Kodieren läuft
	ergebnis chan exportKodiert
	rahmen   [ezAnzahl]image.Rectangle
	tafelR   image.Rectangle // Fensterpixel beim letzten Zeichnen (Tests)

	// GIF (ADR-0067)
	fText        string            // Zahl der Farben im Feld
	fNeu         bool              // der erste Tastendruck ersetzt sie
	palette      color.Palette     // jüngste Palette (bleibt stehen, bis die nächste kommt)
	folge        []color.NRGBA     // deckende Farben in der Reihenfolge der Felder (ordnePalette, F-1539)
	durchsichtig bool              // die Palette hat eine durchsichtige Farbe (erstes Feld)
	feldJe       int               // Farbfelder je Reihe beim letzten Zeichnen (↑/↓ springen eine Reihe)
	listenFuer   listenStand       // Aufnahme und Schwärzstand, für die feste und gestrichene Farben gelten (F-1541)
	feldFokus    int               // Farbfeld mit Tastaturfokus
	bildR        image.Rectangle   // Bild der Vorschau, Fensterpixel
	ecke         image.Point       // Lage der Tafel im Fenster beim letzten Zeichnen
	felderR      []image.Rectangle // Fensterpixel der Farbfelder beim letzten Zeichnen
	paletteZ     int               // Zeiger-Ziel der Palette (Tag)
	bildZ        int               // Zeiger-Ziel der Vorschau (Tag)
	roll         rollZustand       // Rollen des Inhalts, wenn er nicht in die Tafel passt (F-1543, tafelrollen.go)
	rechtsGez    int               // gezeichnete Höhe der rechten Spalte (Tests: gleich der gemessenen)
	rollGez      int               // Versatz des Rollens beim letzten Zeichnen (Zeigerlagen im Inhalt)

	// Regler der Qualität bzw. der Farben (ADR-0025 Nachtrag 8 Punkt 2)
	regler  image.Rectangle // Schiene, Fensterpixel beim letzten Zeichnen; zugleich Ziel seiner Zeigerereignisse
	reglerZ bool            // der Regler wird gezogen
}

// oeffne belegt die Tafel mit dem Abzug d; die Wahl des Fensters bleibt.
func (t *exportTafel) oeffne(d *document.Dokument) {
	if !t.gesetzt {
		t.v = exportVorgabe{format: export.PNG, qualitaet: export.JPGQualitaet, webpVerlust: export.JPGQualitaet,
			gif: gifVorgabe{farben: palette.MaxFarben}}
		t.gesetzt = true
	}
	t.roll = rollZustand{}
	t.reglerZ = false
	t.fText, t.fNeu, t.palette, t.feldFokus = strconv.Itoa(t.v.gif.farben), true, nil, 0
	t.folge, t.durchsichtig = nil, false
	t.offen, t.ziel, t.d, t.vorlage, t.kodiert = true, ezExportieren, d, nil, nil
	t.gen++
	t.qText, t.qNeu = t.qTextFuer(), true
}

// mitQualitaet meldet, ob das Format die Zeile „Quality“ hat (JPEG, WebP ohne „Lossless“).
func (t *exportTafel) mitQualitaet() bool {
	return t.v.format == export.JPG || (t.v.format == export.WEBP && t.v.webp != 0)
}

// mitSchalter meldet, ob das Format ein Kästchen hat: „Lossless“ bei WebP, „Reduce colors“ bei PNG (ADR-0025
// Nachtrag 8 Punkt 3).
func (t *exportTafel) mitSchalter() bool {
	return t.v.format == export.WEBP || t.v.format == export.PNG
}

// schalterAn ist der Zustand des Kästchens.
func (t *exportTafel) schalterAn() bool {
	if t.v.format == export.WEBP {
		return t.v.webp == 0
	}
	return t.v.gif.pngAn
}

// schalte schaltet das Kästchen um: bei WebP verlustfrei ↔ Qualität (die zuletzt gewählte, sonst 90), bei PNG alle
// Farben ↔ Palette.
func (t *exportTafel) schalte() {
	switch t.v.format {
	case export.WEBP:
		if t.v.webp == 0 {
			t.v.webp = t.v.webpVerlust
			if t.v.webp < 1 || t.v.webp > 100 {
				t.v.webp = export.JPGQualitaet
			}
		} else {
			t.v.webpVerlust, t.v.webp = t.v.webp, 0
		}
		t.qText, t.qNeu = t.qTextFuer(), true
		t.geaendert()
	case export.PNG:
		t.pngPalette(!t.v.gif.pngAn)
		t.fText, t.fNeu = strconv.Itoa(t.v.gif.farben), true
	}
}

// qTextFuer ist der Text des Wertfelds „Quality“ zum Wert des Formats.
func (t *exportTafel) qTextFuer() string {
	if t.v.format == export.WEBP {
		return strconv.Itoa(t.v.webp)
	}
	return strconv.Itoa(t.v.qualitaet)
}

// ziele sind die Ziele der Tab-Folge.
func (t *exportTafel) ziele() []int {
	zs := []int{ezFormat}
	if t.mitSchalter() {
		zs = append(zs, ezSchalter)
	}
	if t.mitQualitaet() {
		zs = append(zs, ezQualitaet)
	}
	if t.mitPalette() {
		zs = append(zs, ezFarben, ezDither)
		if len(t.gifFelder()) > 0 {
			zs = append(zs, ezPalette)
		}
	}
	// Fußzeile (ADR-0077 Punkt 5): beide nur, wenn sie zuletzt gezeichnet waren (Platz, kein Vorschaufehler)
	if !t.rahmen[ezMetadaten].Empty() {
		zs = append(zs, ezMetadaten)
	}
	if !t.rahmen[ezEigenschaft].Empty() {
		zs = append(zs, ezEigenschaft)
	}
	return append(zs, ezAbbrechen, ezExportieren)
}

// bereit meldet, ob exportiert werden kann (das Bild ist gerendert; die Dateigröße muss nicht fertig sein).
func (t *exportTafel) bereit() bool {
	return t.vorlage != nil && t.vorlage.err == nil && (!t.mitQualitaet() || t.qGueltig()) &&
		(!t.mitPalette() || t.fGueltig()) && !webpZuGross(t.v.format, t.vorlage.bild)
}

// webpZuGross meldet, ob f WebP ist und das gerenderte Bild über der Grenze des Kodierers liegt: Die Tafel zeigt dann
// die Meldung, „Export…“ bleibt grau, statt erst nach dem Dateidialog zu scheitern (Kritik A-5 zum Abschluss
// Sprint 15).
func webpZuGross(f export.Format, bild image.Image) bool {
	return f == export.WEBP && bild != nil && !export.WebPPasst(bild.Bounds().Size(), 0)
}

func (t *exportTafel) qGueltig() bool {
	n, err := strconv.Atoi(t.qText)
	return err == nil && n >= 1 && n <= 100
}

// geaendert zählt die Wahl weiter: ein laufendes oder fertiges Kodieren gilt nicht mehr.
func (t *exportTafel) geaendert() {
	t.gen++
	t.kodiert = nil
}

// setzeFormat wählt das Format f (Auswahlliste, ADR-0025 Nachtrag 8 Punkt 1).
func (t *exportTafel) setzeFormat(f export.Format) {
	if f == t.v.format {
		return
	}
	t.v.format = f
	t.qText, t.qNeu = t.qTextFuer(), true
	t.fText, t.fNeu = strconv.Itoa(t.v.gif.farben), true
	t.geaendert()
}

// wechsleFormat schaltet das Format um d weiter (reihum; ←/→ und ↑/↓ am Feld, ohne die Liste).
func (t *exportTafel) wechsleFormat(d int) {
	n := len(export.Formate)
	t.setzeFormat(export.Formate[((int(t.v.format)+d)%n+n)%n])
}

// setzeQualitaet übernimmt den Text der Qualität, wenn er gilt.
func (t *exportTafel) setzeQualitaet(s string) {
	t.qText = s
	n, err := strconv.Atoi(s)
	if err != nil || !t.qGueltig() {
		return
	}
	ziel := &t.v.qualitaet
	if t.v.format == export.WEBP {
		ziel = &t.v.webp
	}
	if n != *ziel {
		*ziel = n
		t.geaendert()
	}
}

// reglerZiel ist das Wertfeld, zu dem der Regler gehört (ezQualitaet, ezFarben; -1: keiner).
func (t *exportTafel) reglerZiel() int {
	switch {
	case t.mitQualitaet():
		return ezQualitaet
	case t.mitPalette():
		return ezFarben
	}
	return -1
}

// reglerBereich ist der Bereich des Reglers: Qualität 1 bis 100, Farben 2 bis 256.
func (t *exportTafel) reglerBereich() (lo, hi int) {
	if t.reglerZiel() == ezFarben {
		return palette.MinFarben, palette.MaxFarben
	}
	return 1, 100
}

// reglerWert ist der Wert, den der Regler zeigt.
func (t *exportTafel) reglerWert() int {
	switch {
	case t.reglerZiel() == ezFarben:
		return t.v.gif.farben
	case t.v.format == export.WEBP:
		return t.v.webp
	}
	return t.v.qualitaet
}

// reglerLage ist die Lage des Werts auf dem Regler (0 bis 1).
func (t *exportTafel) reglerLage() float64 {
	lo, hi := t.reglerBereich()
	return float64(min(hi, max(lo, t.reglerWert()))-lo) / float64(hi-lo)
}

// setzeReglerWert setzt den Wert des Reglers, begrenzt auf den Bereich; das Wertfeld folgt.
func (t *exportTafel) setzeReglerWert(n int) {
	lo, hi := t.reglerBereich()
	n = min(hi, max(lo, n))
	if t.reglerZiel() == ezFarben {
		t.setzeFarben(strconv.Itoa(n))
		t.fNeu = true
		return
	}
	t.setzeQualitaet(strconv.Itoa(n))
	t.qNeu = true
}

// reglerZu setzt den Wert aus der Lage x (0 bis 1) auf dem Regler (Druck und Ziehen, ADR-0025 Nachtrag 8 Punkt 2).
func (t *exportTafel) reglerZu(x float64) {
	lo, hi := t.reglerBereich()
	x = min(1, max(0, x))
	t.setzeReglerWert(lo + int(math.Round(x*float64(hi-lo))))
}

func (t *exportTafel) fokusAuf(z int) {
	if t.ziel == ezQualitaet && z != ezQualitaet {
		t.qText = t.qTextFuer()
	}
	if t.ziel == ezFarben && z != ezFarben {
		t.fText = strconv.Itoa(t.v.gif.farben)
	}
	t.ziel, t.qNeu, t.fNeu = z, true, true
}

// tippe nimmt Ziffern in die Qualität; der erste Tastendruck ersetzt den Wert.
func (t *exportTafel) tippe(s string) {
	if t.ziel == ezFarben {
		t.tippeFarben(s)
		return
	}
	if t.ziel != ezQualitaet {
		return
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return
		}
	}
	alt := t.qText
	if t.qNeu {
		alt, t.qNeu = "", false
	}
	if len(alt)+len(s) > 3 {
		return
	}
	t.setzeQualitaet(alt + s)
}

// exportFolge sagt, was eine Taste über die Tafel hinaus auslöst.
type exportFolge int

const (
	efNichts exportFolge = iota
	efSchliessen
	efExportieren
	efListe         // die Auswahlliste des Formats öffnen (ADR-0025 Nachtrag 8 Punkt 1)
	efMetadaten     // „Include metadata“ umschalten (ADR-0077 Punkt 5; der Schalter gehört dem Fenster)
	efEigenschaften // die Tafel „Properties…“ öffnen
)

// taste verarbeitet eine gedrückte Taste.
func (t *exportTafel) taste(n key.Name, m key.Modifiers) exportFolge {
	if m.Contain(key.ModAlt) { // Alt+↓ am Formatfeld öffnet die Liste, sonst wirkt Alt mit keiner Taste der Tafel
		if n == key.NameDownArrow && t.ziel == ezFormat {
			return efListe
		}
		return efNichts
	}
	if n != key.NameTab && n != key.NameEscape && n != key.NameReturn && n != key.NameEnter && t.gifTaste(n, m) {
		return efNichts
	}
	if (n == key.NameReturn || n == key.NameEnter || n == key.NameSpace) && !slices.Contains(t.ziele(), t.ziel) {
		// Das Ziel ist weggefallen (Vorschaufehler, kein Platz für die Fußzeile): sichtbar zurück aufs Format, die
		// Taste wirkt nicht — sonst schaltete sie „Include metadata“ ungesehen um (F-1639).
		t.fokusAuf(ezFormat)
		return efNichts
	}
	switch n {
	case key.NameEscape:
		return efSchliessen
	case key.NameReturn, key.NameEnter:
		switch t.ziel {
		case ezAbbrechen:
			return efSchliessen
		case ezFormat:
			return efListe
		case ezMetadaten:
			return efMetadaten
		case ezEigenschaft:
			return efEigenschaften
		}
		return efExportieren
	case key.NameTab:
		zs := t.ziele()
		i := 0
		for j, z := range zs {
			if z == t.ziel {
				i = j
			}
		}
		d := 1
		if m.Contain(key.ModShift) {
			d = -1
		}
		t.fokusAuf(zs[((i+d)%len(zs)+len(zs))%len(zs)])
	case key.NameSpace:
		switch t.ziel {
		case ezFormat:
			return efListe
		case ezSchalter:
			t.schalte()
		case ezMetadaten:
			return efMetadaten
		case ezEigenschaft:
			return efEigenschaften
		case ezAbbrechen:
			return efSchliessen
		case ezExportieren:
			return efExportieren
		}
	case key.NameLeftArrow, key.NameRightArrow, key.NameUpArrow, key.NameDownArrow:
		d := 1
		if n == key.NameLeftArrow || n == key.NameDownArrow {
			d = -1
		}
		switch t.ziel {
		case ezFormat:
			if n == key.NameUpArrow || n == key.NameDownArrow {
				d = -d // hoch = voriges Format
			}
			t.wechsleFormat(d)
		case ezQualitaet:
			if m.Contain(key.ModShift) {
				d *= 10
			}
			t.setzeReglerWert(t.reglerWert() + d)
		}
	case key.NameHome, key.NameEnd:
		if t.ziel == ezQualitaet {
			lo, hi := t.reglerBereich()
			t.setzeReglerWert(map[bool]int{true: lo, false: hi}[n == key.NameHome])
		}
	case key.NameDeleteBackward:
		if t.ziel == ezQualitaet {
			s := t.qText
			if t.qNeu {
				s, t.qNeu = "", false
			} else if s != "" {
				s = s[:len(s)-1]
			}
			t.setzeQualitaet(s)
		}
	}
	return efNichts
}

// exportKodierer kodiert in den Speicher; Naht für Tests.
var exportKodierer = export.Kodiere

// kodiereVorschau kodiert das gerenderte Bild b (bzw. d bei SVG) im Format f und liefert Größe und das Bild so, wie
// es in die Datei geht: bei JPEG wieder gelesen und verkleinert, sonst nil (die Tafel zeigt das gerenderte).
func kodiereVorschau(gen int, d *document.Dokument, b image.Image, v exportVorgabe, ohneGrenze bool) exportKodiert {
	var buf bytes.Buffer
	opt := export.Optionen{Qualitaet: v.qualitaet, OhneGrenze: ohneGrenze}
	if v.format == export.WEBP {
		opt.WebPQualitaet = v.webp
	}
	if v.format == export.GIF {
		opt.GIF = v.gif.wahl()
	}
	mitPalette := v.format == export.PNG && v.gif.pngAn
	if mitPalette {
		w := v.gif.wahl()
		opt.PNGPalette = &w
	}
	var pal color.Palette
	opt.PaletteAus = &pal
	if err := exportKodierer(d, b, v.format, &buf, opt); err != nil {
		return exportKodiert{gen: gen, err: err}
	}
	r := exportKodiert{gen: gen, bytes: buf.Len()}
	switch v.format {
	case export.JPG:
		if j, err := jpeg.Decode(&buf); err == nil {
			r.klein = verkleinert(j)
		}
	case export.PNG:
		if !mitPalette {
			break
		}
		if g, err := png.Decode(&buf); err == nil {
			r.klein = verkleinertScharf(g)
		}
		r.palette = pal
	case export.GIF:
		if g, err := gif.Decode(&buf); err == nil {
			r.klein = verkleinertScharf(g)
		}
		r.palette = pal // berechnet, ohne die Fülleinträge des GIF (F-1538)
	case export.WEBP:
		if v.webp == 0 {
			break // verlustfrei: das gerenderte Bild ist das der Datei
		}
		if w, err := webp.Decode(&buf); err == nil {
			r.klein = verkleinert(w)
		}
	}
	return r
}

// groesseText setzt eine Dateigröße in B, kB oder MB (Teilung durch 1000; kB ganzzahlig, MB mit einer Nachkommastelle).
func groesseText(n int) string {
	switch {
	case n < 1000:
		return strconv.Itoa(n) + " B"
	case n < 1000*1000:
		return strconv.Itoa((n+500)/1000) + " kB"
	}
	m := strconv.FormatFloat(float64(n)/1e6, 'f', 1, 64)
	return strings.Replace(m, ".", i18n.TK("decimal separator", "."), 1) + " MB"
}
