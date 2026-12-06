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

// Ziele der Exporttafel (Tab-Folge); die Qualität zählt nur bei JPEG, Farben, Dithering und Palette nur bei GIF.
const (
	ezFormat = iota
	ezQualitaet
	ezFarben
	ezDither
	ezPalette
	ezAbbrechen
	ezExportieren
	ezAnzahl
)

// exportVorgabe ist die Wahl der Tafel; das Fenster merkt sie (Punkt 4).
type exportVorgabe struct {
	format    export.Format
	qualitaet int // JPEG 1 bis 100
	webp      int // WebP: 0 verlustfrei (Voreinstellung), sonst Qualität 1 bis 100 (ADR-0068 Nachtrag 1)
	gif       gifVorgabe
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
}

// optionen sind die Optionen des Schreibens: Qualität nur, wenn die Tafel JPEG zeigte.
// f ist das Format, das tatsächlich geschrieben wird (der Dateidialog kann über die Endung ein anderes wählen als die
// Tafel): GIF bekommt immer die Palette der Tafel, PNG sie, wenn dort „Colors“ gesetzt ist (F-1544, ADR-0068 Punkt 1).
func (a *exportAuftrag) optionen(f export.Format, ohneGrenze bool) export.Optionen {
	o := export.Optionen{OhneGrenze: ohneGrenze}
	if a != nil && a.v.format == export.JPG {
		o.Qualitaet = a.v.qualitaet
	}
	if a != nil && a.v.format == export.WEBP && f == export.WEBP {
		o.WebPQualitaet = a.v.webp // Qualität nur, wenn die Tafel WebP zeigte; sonst verlustfrei
	}
	if a != nil && f == export.GIF {
		o.GIF = a.v.gif.wahl()
	}
	if a != nil && f == export.PNG && a.v.gif.pngAn {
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
}

// oeffne belegt die Tafel mit dem Abzug d; die Wahl des Fensters bleibt.
func (t *exportTafel) oeffne(d *document.Dokument) {
	if !t.gesetzt {
		t.v = exportVorgabe{format: export.PNG, qualitaet: export.JPGQualitaet, gif: gifVorgabe{farben: palette.MaxFarben}}
		t.gesetzt = true
	}
	t.roll = rollZustand{}
	t.fText, t.fNeu, t.palette, t.feldFokus = strconv.Itoa(t.v.gif.farben), true, nil, 0
	t.folge, t.durchsichtig = nil, false
	t.offen, t.ziel, t.d, t.vorlage, t.kodiert = true, ezExportieren, d, nil, nil
	t.gen++
	t.qText, t.qNeu = t.qTextFuer(), true
}

// mitQualitaet meldet, ob das Format die Zeile „Quality“ hat (JPEG, WebP).
func (t *exportTafel) mitQualitaet() bool {
	return t.v.format == export.JPG || t.v.format == export.WEBP
}

// qTextFuer ist der Text der Zeile „Quality“ zum Wert des Formats: bei WebP ohne Qualität „Lossless“.
func (t *exportTafel) qTextFuer() string {
	if t.v.format == export.WEBP {
		if t.v.webp == 0 {
			return i18n.T("Lossless")
		}
		return strconv.Itoa(t.v.webp)
	}
	return strconv.Itoa(t.v.qualitaet)
}

// ziele sind die Ziele der Tab-Folge.
func (t *exportTafel) ziele() []int {
	switch t.v.format {
	case export.JPG, export.WEBP:
		return []int{ezFormat, ezQualitaet, ezAbbrechen, ezExportieren}
	case export.GIF, export.PNG:
		if !t.mitPalette() {
			return []int{ezFormat, ezFarben, ezAbbrechen, ezExportieren}
		}
		if len(t.gifFelder()) > 0 {
			return []int{ezFormat, ezFarben, ezDither, ezPalette, ezAbbrechen, ezExportieren}
		}
		return []int{ezFormat, ezFarben, ezDither, ezAbbrechen, ezExportieren}
	}
	return []int{ezFormat, ezAbbrechen, ezExportieren}
}

// bereit meldet, ob exportiert werden kann (das Bild ist gerendert; die Dateigröße muss nicht fertig sein).
func (t *exportTafel) bereit() bool {
	return t.vorlage != nil && t.vorlage.err == nil && (!t.mitQualitaet() || t.qGueltig()) &&
		(!t.mitPalette() || t.fGueltig())
}

func (t *exportTafel) qGueltig() bool {
	if t.v.format == export.WEBP && t.v.webp == 0 && t.qText == i18n.T("Lossless") {
		return true
	}
	n, err := strconv.Atoi(t.qText)
	return err == nil && n >= 1 && n <= 100
}

// geaendert zählt die Wahl weiter: ein laufendes oder fertiges Kodieren gilt nicht mehr.
func (t *exportTafel) geaendert() {
	t.gen++
	t.kodiert = nil
}

// wechsleFormat schaltet das Format um d weiter (reihum).
func (t *exportTafel) wechsleFormat(d int) {
	n := len(export.Formate)
	t.v.format = export.Formate[((int(t.v.format)+d)%n+n)%n]
	t.qText, t.qNeu = t.qTextFuer(), true
	t.geaendert()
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
)

// taste verarbeitet eine gedrückte Taste.
func (t *exportTafel) taste(n key.Name, m key.Modifiers) exportFolge {
	schritt := func(d int) {
		if m.Contain(key.ModShift) {
			d *= 10
		}
		if t.v.format == export.WEBP {
			// „Lossless“ steht über 100: abwärts beginnt die Qualität bei 100, über 100 hinaus wieder verlustfrei
			// (wie „All“ bei den Farben des PNG, ADR-0068 Nachtrag 1).
			w := t.v.webp
			switch {
			case w == 0 && d < 0:
				w = 100
			case w == 0:
			case w+d > 100:
				w = 0
			default:
				w = max(1, w+d)
			}
			if w != t.v.webp {
				t.v.webp = w
				t.geaendert()
			}
			t.qText, t.qNeu = t.qTextFuer(), true
			return
		}
		t.setzeQualitaet(strconv.Itoa(min(100, max(1, t.v.qualitaet+d))))
		t.qNeu = true
	}
	if n != key.NameTab && n != key.NameEscape && n != key.NameReturn && n != key.NameEnter && t.gifTaste(n, m) {
		return efNichts
	}
	switch n {
	case key.NameEscape:
		return efSchliessen
	case key.NameReturn, key.NameEnter:
		if t.ziel == ezAbbrechen {
			return efSchliessen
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
			t.wechsleFormat(1)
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
			schritt(d)
		}
	case key.NameDeleteBackward:
		if t.ziel == ezQualitaet && t.v.format == export.WEBP && t.v.webp == 0 {
			break // „Lossless“ hat nichts zu löschen (wie „All“ beim PNG, Kritik B-5)
		}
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
