// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Logik der Tafel „Export for web“ (ADR-0069) ohne Zeichnen: Format und Regler, gemeinsame Ansicht beider Hälften
// (Zoom, Mitte, Ausschnitt), Tastatur, gedrosseltes Kodieren. Zeichnen und Ereignisse in webexport.go.

import (
	"bytes"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math"
	"slices"
	"strconv"
	"strings"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/op/paint"
	"gioui.org/widget"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/webp"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/export"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/palette"
)

// webFormat ist ein Format der Tafel (ADR-0069 Punkt 4); WebP mit Qualität und verlustfrei seit Karte #479
// (ADR-0068 Nachtrag 1 Punkt 3).
type webFormat int

const (
	webJPEG webFormat = iota
	webPNG8
	webGIF
	webWebP
	webWebPLos // WebP verlustfrei: ohne Regler
	webFormatAnzahl
)

// name ist der Name in der Oberfläche.
func (f webFormat) name() string {
	switch f {
	case webPNG8:
		return i18n.T("PNG with palette")
	case webGIF:
		return "GIF"
	case webWebP:
		return "WebP"
	case webWebPLos:
		return i18n.T("WebP lossless")
	}
	return "JPEG"
}

// export ist das Format der Datei.
func (f webFormat) export() export.Format {
	switch f {
	case webPNG8:
		return export.PNG
	case webGIF:
		return export.GIF
	case webWebP, webWebPLos:
		return export.WEBP
	}
	return export.JPG
}

// webVorgabe ist die Wahl der Tafel; das Fenster merkt sie getrennt von der Exporttafel (ADR-0069 Punkt 7).
type webVorgabe struct {
	format    webFormat
	qualitaet int // JPEG 1 bis 100
	webp      int // WebP 1 bis 100
	farben    int // PNG mit Palette und GIF: 2 bis 256
	dithering bool
}

// webStandard ist die Wahl beim ersten Öffnen.
func webStandard() webVorgabe {
	return webVorgabe{format: webJPEG, qualitaet: export.JPGQualitaet, webp: webpStandard, farben: palette.MaxFarben}
}

// webpStandard ist die Qualität des verlustbehafteten WebP beim ersten Öffnen.
const webpStandard = 80

// mitPalette meldet, ob das Format eine Palette hat (Farben und Dithering).
func (f webFormat) mitPalette() bool { return f == webPNG8 || f == webGIF }

// mitRegler meldet, ob das Format einen Regler hat (alle außer WebP verlustfrei).
func (f webFormat) mitRegler() bool { return f != webWebPLos }

// qualitaetsFormat meldet, ob der Regler eine Qualität ist (JPEG, WebP).
func (f webFormat) qualitaetsFormat() bool {
	return f == webJPEG || f == webWebP
}

// exportVorgabe übersetzt die Wahl in die der Exporttafel (gemeinsame Optionen über exportAuftrag.optionen).
func (v webVorgabe) exportVorgabe() exportVorgabe {
	ev := exportVorgabe{format: v.format.export(), qualitaet: v.qualitaet}
	if v.format == webWebP {
		ev.webp = v.webp // webWebPLos: 0, verlustfrei
	}
	if v.format.mitPalette() {
		ev.gif = gifVorgabe{farben: v.farben, pngAn: v.format == webPNG8, dithering: v.dithering}
	}
	return ev
}

// bereich ist der Bereich des Reglers: Qualität bei JPEG, sonst Farben.
func (v webVorgabe) bereich() (lo, hi int) {
	if !v.format.mitPalette() {
		return 1, 100
	}
	return 2, palette.MaxFarben
}

// wert ist der Wert des Reglers.
func (v webVorgabe) wert() int {
	switch v.format {
	case webJPEG:
		return v.qualitaet
	case webWebP, webWebPLos:
		return v.webp
	}
	return v.farben
}

// mitWert setzt den Wert des Reglers, begrenzt auf den Bereich.
func (v webVorgabe) mitWert(n int) webVorgabe {
	lo, hi := v.bereich()
	n = min(hi, max(lo, n))
	switch v.format {
	case webJPEG:
		v.qualitaet = n
	case webWebP:
		v.webp = n
	case webWebPLos:
	default:
		v.farben = n
	}
	return v
}

// Ziele der Tafel (Tab-Folge); Dithering nur mit Palette.
const (
	wzFormat = iota
	wzWert
	wzDither
	wzZoom
	wzMetadaten   // Kästchen „Include metadata“ in der Fußzeile (ADR-0077 Punkt 5)
	wzEigenschaft // Knopf „Properties…“
	wzAbbrechen
	wzExportieren
	wzAnzahl
)

// webKodiert ist das Ergebnis eines Kodierens: Dateigröße und das Bild so, wie es in die Datei geht, in voller
// Auflösung (ADR-0069 Punkt 2).
type webKodiert struct {
	gen   int
	bytes int
	bild  image.Image
	err   error
}

// webOriginal ist die Größe des Originals als PNG mit allen Farben.
type webOriginal struct {
	nr    int // Öffnung der Tafel, zu der es gehört
	bytes int
	err   error
}

// webAnsicht ist die gemeinsame Ansicht beider Hälften (ADR-0069 Punkt 3): Zoom (1 = 100 %) und Mitte in Bildpixeln.
type webAnsicht struct {
	einpassen bool
	zoom      float64
	mitte     f32.Point
}

// webHalbe ist das Ziel der Zeigerereignisse einer Hälfte.
type webHalbe struct {
	r      image.Rectangle // Fensterpixel beim letzten Zeichnen
	zieht  bool
	letzte f32.Point
}

// webMerker hält den Ausschnitt einer Hälfte, damit er nicht in jedem Bild neu gerechnet und hochgeladen wird.
type webMerker struct {
	bild    image.Image
	quelle  image.Rectangle
	ziel    image.Point
	op      paint.ImageOp
	gross   image.Point // Größe des Bilds in op
	gesetzt bool
}

// webTafel ist der Zustand der Tafel „Export for web“.
type webTafel struct {
	offen   bool
	v       webVorgabe
	gesetzt bool
	ziel    int
	wText   string // Wert im Feld beim Tippen
	wNeu    bool   // der erste Tastendruck ersetzt den Wert
	knopf   [wzAnzahl]widget.Clickable
	kreuz   widget.Clickable
	regler  image.Rectangle // Schiene des Reglers, Fensterpixel; zugleich Ziel seiner Zeigerereignisse
	reglerZ bool            // der Regler wird gezogen
	halb    [2]webHalbe
	ans     webAnsicht
	merk    [2]webMerker
	rahmen  [wzAnzahl]image.Rectangle
	tafelR  image.Rectangle
	roll    rollZustand // Rollen des Inhalts in niedrigen Fenstern (F-1553)

	nr       int // Zähler der Öffnungen
	genOffen int // gen beim Öffnen: ältere Ergebnisse fallen weg
	d        *document.Dokument
	vorlage  *druckVorschau
	vv       tafelVorschau
	gen      int
	letztes  *webKodiert // jüngstes fertiges Ergebnis (bleibt beim Ziehen stehen, ADR-0069 Punkt 5)
	laeuft   bool
	ergebnis chan webKodiert
	orig     *webOriginal
	origLauf bool
	origCh   chan webOriginal
}

// oeffne belegt die Tafel mit dem Abzug d; die Wahl des Fensters bleibt, die Ansicht beginnt bei 100 %.
func (t *webTafel) oeffne(d *document.Dokument) {
	if !t.gesetzt {
		t.v, t.gesetzt = webStandard(), true
	}
	t.nr++
	t.offen, t.d, t.vorlage, t.letztes, t.orig = true, d, nil, nil, nil
	t.ziel, t.wNeu, t.wText = wzExportieren, true, strconv.Itoa(t.v.wert())
	t.ans = webAnsicht{zoom: 1}
	t.merk = [2]webMerker{}
	t.halb = [2]webHalbe{}
	t.reglerZ = false
	t.roll = rollZustand{}
	t.gen++
	t.genOffen = t.gen
}

// schliesseOhneFokus schließt die Tafel und gibt Bilder und Ausschnitte frei; laufendes Kodieren endet für sich, seine
// Antwort trägt einen alten Zähler und fällt weg.
func (t *webTafel) schliesseOhneFokus() {
	t.offen, t.d, t.vorlage, t.vv, t.letztes, t.orig = false, nil, nil, tafelVorschau{}, nil, nil
	t.merk = [2]webMerker{}
	t.halb = [2]webHalbe{}
	t.reglerZ = false
	t.roll = rollZustand{}
	t.ziel = wzExportieren
	t.gen++
}

// kodierBereit meldet, ob die Tafel kodieren kann (das Bild ist gerendert, der Wert gültig). Auch über der WebP-Grenze:
// Dann zeigt das Ergebnis die Meldung (Verify V-1 zum Abschluss Sprint 15, F-1583).
func (t *webTafel) kodierBereit() bool {
	return t.vorlage != nil && t.vorlage.err == nil && (!t.v.format.mitRegler() || t.wGueltig())
}

// bereit meldet, ob exportiert werden kann: kodierbar und nicht WebP über der Grenze (F-1573).
func (t *webTafel) bereit() bool {
	return t.kodierBereit() && !webpZuGross(t.v.format.export(), t.vorlage.bild)
}

// veraltet meldet, ob das gezeigte Ergebnis nicht zur jetzigen Wahl gehört.
func (t *webTafel) veraltet() bool { return t.letztes == nil || t.letztes.gen != t.gen }

// geaendert zählt die Wahl weiter; das letzte Ergebnis bleibt bis zum nächsten stehen.
func (t *webTafel) geaendert() { t.gen++ }

// setzeV übernimmt eine neue Wahl, wenn sie sich unterscheidet.
func (t *webTafel) setzeV(v webVorgabe) {
	if v != t.v {
		t.v = v
		t.geaendert()
	}
	if t.ziel != wzWert || t.wNeu {
		t.wText = strconv.Itoa(t.v.wert())
	}
}

// ziele sind die Ziele der Tab-Folge.
func (t *webTafel) ziele() []int {
	switch {
	case !t.v.format.mitRegler():
		return t.mitFuss(wzFormat, wzZoom)
	case !t.v.format.mitPalette():
		return t.mitFuss(wzFormat, wzWert, wzZoom)
	}
	return t.mitFuss(wzFormat, wzWert, wzDither, wzZoom)
}

func (t *webTafel) fokusAuf(z int) {
	if t.ziel == wzWert && z != wzWert {
		t.wText = strconv.Itoa(t.v.wert())
	}
	t.ziel, t.wNeu = z, true
}

// setzeFormat wählt das Format f (Auswahlliste, ADR-0025 Nachtrag 8 Punkt 1).
func (t *webTafel) setzeFormat(f webFormat) {
	v := t.v
	v.format = f
	t.setzeV(v)
	t.wText = strconv.Itoa(t.v.wert())
}

// wechsleFormat schaltet das Format um d weiter (reihum; ←/→ und ↑/↓ am Feld, ohne die Liste).
func (t *webTafel) wechsleFormat(d int) {
	n := int(webFormatAnzahl)
	t.setzeFormat(webFormat(((int(t.v.format)+d)%n + n) % n))
}

// tippe nimmt Ziffern in den Wert; sonst zoomen „+“, „-“, „0“ (einpassen) und „1“ (100 %).
func (t *webTafel) tippe(s string, halb image.Point, bild image.Point) {
	if t.ziel != wzWert {
		for _, r := range s {
			switch r {
			case '+', '=':
				t.zoomStufe(1, halb, bild)
			case '-':
				t.zoomStufe(-1, halb, bild)
			case '0':
				t.ans.einpassen = true
			case '1':
				t.setzeZoom(1, halb, bild)
			}
		}
		return
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return
		}
	}
	alt := t.wText
	if t.wNeu {
		alt, t.wNeu = "", false
	}
	if len(alt)+len(s) > 3 {
		return
	}
	t.wText = alt + s
	n, err := strconv.Atoi(t.wText)
	if lo, hi := t.v.bereich(); err == nil && n >= lo && n <= hi {
		v := t.v.mitWert(n)
		if v != t.v {
			t.v = v
			t.geaendert()
		}
	}
}

// wGueltig meldet, ob der Text im Feld einen gültigen Wert ergibt.
func (t *webTafel) wGueltig() bool {
	n, err := strconv.Atoi(t.wText)
	lo, hi := t.v.bereich()
	return err == nil && n >= lo && n <= hi
}

// taste verarbeitet eine gedrückte Taste; halb ist die Größe einer Hälfte, bild die des Bilds (beides Pixel).
func (t *webTafel) taste(n key.Name, m key.Modifiers, halb, bild image.Point) exportFolge {
	if m.Contain(key.ModAlt) { // Alt+↓ am Formatfeld öffnet die Liste (ADR-0025 Nachtrag 8 Punkt 1), sonst nichts
		if n == key.NameDownArrow && t.ziel == wzFormat {
			return efListe
		}
		return efNichts
	}
	if (n == key.NameReturn || n == key.NameEnter || n == key.NameSpace) && !slices.Contains(t.ziele(), t.ziel) {
		t.fokusAuf(wzFormat) // Ziel weggefallen: sichtbar zurück, Taste wirkt nicht (F-1639, wie die Exporttafel)
		return efNichts
	}
	switch n {
	case key.NameEscape:
		return efSchliessen
	case key.NameReturn, key.NameEnter:
		switch t.ziel {
		case wzAbbrechen:
			return efSchliessen
		case wzFormat:
			return efListe
		case wzMetadaten:
			return efMetadaten
		case wzEigenschaft:
			return efEigenschaften
		}
		if !t.bereit() {
			return efNichts // ungültiger Wert: nicht den letzten gültigen schreiben (Kritik A-4)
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
		case wzFormat:
			return efListe
		case wzDither:
			v := t.v
			v.dithering = !v.dithering
			t.setzeV(v)
		case wzZoom:
			t.zoomStufe(1, halb, bild)
		case wzMetadaten:
			return efMetadaten
		case wzEigenschaft:
			return efEigenschaften
		case wzAbbrechen:
			return efSchliessen
		case wzExportieren:
			return efExportieren
		}
	case key.NameLeftArrow, key.NameRightArrow, key.NameUpArrow, key.NameDownArrow:
		d := 1
		if n == key.NameLeftArrow || n == key.NameDownArrow {
			d = -1
		}
		switch t.ziel {
		case wzFormat:
			if n == key.NameUpArrow || n == key.NameDownArrow {
				d = -d // hoch = voriges Format
			}
			t.wechsleFormat(d)
		case wzWert:
			if m.Contain(key.ModShift) {
				d *= 10
			}
			t.setzeV(t.v.mitWert(t.v.wert() + d))
			t.wText, t.wNeu = strconv.Itoa(t.v.wert()), true
		case wzDither:
			v := t.v
			v.dithering = !v.dithering
			t.setzeV(v)
		case wzZoom:
			t.zoomStufe(d, halb, bild)
		}
	case key.NameHome, key.NameEnd:
		if t.ziel == wzWert {
			lo, hi := t.v.bereich()
			w := lo
			if n == key.NameEnd {
				w = hi
			}
			t.setzeV(t.v.mitWert(w))
			t.wText, t.wNeu = strconv.Itoa(t.v.wert()), true
		}
	case key.NameDeleteBackward:
		if t.ziel == wzWert {
			s := t.wText
			if t.wNeu {
				s, t.wNeu = "", false
			} else if s != "" {
				s = s[:len(s)-1]
			}
			t.wText = s
			if t.wGueltig() {
				w, _ := strconv.Atoi(s)
				t.setzeV(t.v.mitWert(w))
			}
		}
	}
	return efNichts
}

// reglerLage ist die Lage des Werts auf dem Regler (0 bis 1).
func (t *webTafel) reglerLage() float64 {
	lo, hi := t.v.bereich()
	return float64(t.v.wert()-lo) / float64(hi-lo)
}

// reglerZu setzt den Wert aus der Lage x (0 bis 1) auf dem Regler.
func (t *webTafel) reglerZu(x float64) {
	lo, hi := t.v.bereich()
	x = min(1, max(0, x))
	t.setzeV(t.v.mitWert(lo + int(math.Round(x*float64(hi-lo)))))
	t.wText, t.wNeu = strconv.Itoa(t.v.wert()), true
}

// zoomFuer ist der wirksame Zoom in einer Hälfte der Größe halb für ein Bild der Größe bild.
func (a webAnsicht) zoomFuer(halb, bild image.Point) float64 {
	if !a.einpassen {
		return a.zoom
	}
	if bild.X <= 0 || bild.Y <= 0 || halb.X <= 0 || halb.Y <= 0 {
		return 1
	}
	return min(1, float64(halb.X)/float64(bild.X), float64(halb.Y)/float64(bild.Y))
}

// zoomText ist der Zoom für die Oberfläche.
func (t *webTafel) zoomText(halb, bild image.Point) string {
	p := strconv.Itoa(int(math.Round(t.ans.zoomFuer(halb, bild)*100))) + " %"
	if t.ans.einpassen {
		return i18n.T("Fit") + " (" + p + ")"
	}
	return p
}

// setzeZoom setzt den Zoom z; die Mitte bleibt.
func (t *webTafel) setzeZoom(z float64, halb, bild image.Point) {
	if t.ans.einpassen {
		t.ans.mitte = f32.Pt(float32(bild.X)/2, float32(bild.Y)/2)
	}
	// Untere Grenze: die kleinste Stufe, oder der Einpass-Zoom, wenn das Bild erst darunter passt (Kritik A-3).
	unten := min(float64(canvas.ZoomStufen[0])/100, (webAnsicht{einpassen: true}).zoomFuer(halb, bild))
	t.ans.einpassen, t.ans.zoom = false, min(float64(canvas.ZoomStufen[len(canvas.ZoomStufen)-1])/100,
		max(unten, z))
	t.ans.mitte = t.ans.begrenzt(halb, bild)
}

// zoomStufe geht eine Stufe von canvas.ZoomStufen weiter (d = ±1); über der letzten bzw. unter der ersten bleibt er.
func (t *webTafel) zoomStufe(d int, halb, bild image.Point) {
	z := t.ans.zoomFuer(halb, bild) * 100
	stufen := canvas.ZoomStufen
	neu := z
	if d > 0 {
		for _, s := range stufen {
			if float64(s) > z+0.01 {
				neu = float64(s)
				break
			}
		}
	} else {
		for i := len(stufen) - 1; i >= 0; i-- {
			if float64(stufen[i]) < z-0.01 {
				neu = float64(stufen[i])
				break
			}
		}
	}
	t.setzeZoom(neu/100, halb, bild)
}

// zoomZu zoomt um den Faktor f, wobei der Bildpunkt unter p (Pixel in der Hälfte) stehen bleibt.
func (t *webTafel) zoomZu(f float64, p f32.Point, halb, bild image.Point) {
	z := t.ans.zoomFuer(halb, bild)
	m := t.ans.wirksameMitte(halb, bild)
	q := f32.Pt(m.X+(p.X-float32(halb.X)/2)/float32(z), m.Y+(p.Y-float32(halb.Y)/2)/float32(z))
	t.setzeZoom(z*f, halb, bild)
	z2 := t.ans.zoom
	t.ans.mitte = f32.Pt(q.X-(p.X-float32(halb.X)/2)/float32(z2), q.Y-(p.Y-float32(halb.Y)/2)/float32(z2))
	t.ans.mitte = t.ans.begrenzt(halb, bild)
}

// verschiebe rückt die Ansicht um d Pixel der Hälfte (Ziehen: der Inhalt folgt dem Zeiger).
func (t *webTafel) verschiebe(d f32.Point, halb, bild image.Point) {
	if t.ans.einpassen {
		return
	}
	z := float32(t.ans.zoom)
	// Von der gezeichneten Mitte aus: die gespeicherte kann außerhalb der Grenzen liegen (Start oben links).
	t.ans.mitte = t.ans.begrenzt(halb, bild).Sub(f32.Pt(d.X/z, d.Y/z))
	t.ans.mitte = t.ans.begrenzt(halb, bild)
}

// begrenzt hält die Mitte so, dass der Ausschnitt im Bild bleibt; ein Bild kleiner als die Hälfte steht mittig.
func (a webAnsicht) begrenzt(halb, bild image.Point) f32.Point {
	z := a.zoomFuer(halb, bild)
	m := a.mitte
	achse := func(c float32, h, b int) float32 {
		s := float64(h) / z / 2 // halbe sichtbare Breite in Bildpixeln
		if 2*s >= float64(b) {
			return float32(b) / 2
		}
		return float32(min(float64(b)-s, max(s, float64(c))))
	}
	return f32.Pt(achse(m.X, halb.X, bild.X), achse(m.Y, halb.Y, bild.Y))
}

// wirksameMitte ist die Mitte, die gezeichnet wird.
func (a webAnsicht) wirksameMitte(halb, bild image.Point) f32.Point {
	if a.einpassen {
		return f32.Pt(float32(bild.X)/2, float32(bild.Y)/2)
	}
	return a.begrenzt(halb, bild)
}

// ausschnitt liefert den sichtbaren Teil des Bilds (ganze Bildpixel) und wo er in der Hälfte liegt (Pixel der
// Hälfte). Beide Hälften rechnen mit derselben Ansicht und derselben Bildgröße, also denselben Ausschnitt.
func (a webAnsicht) ausschnitt(halb, bild image.Point) (quelle, ziel image.Rectangle) {
	z := a.zoomFuer(halb, bild)
	m := a.wirksameMitte(halb, bild)
	sx, sy := float64(halb.X)/z/2, float64(halb.Y)/z/2
	x0 := max(0, int(math.Floor(float64(m.X)-sx)))
	y0 := max(0, int(math.Floor(float64(m.Y)-sy)))
	x1 := min(bild.X, int(math.Ceil(float64(m.X)+sx)))
	y1 := min(bild.Y, int(math.Ceil(float64(m.Y)+sy)))
	quelle = image.Rect(x0, y0, x1, y1)
	lage := func(b float64, c float32, h int) int {
		return int(math.Round((b-float64(c))*z + float64(h)/2))
	}
	ziel = image.Rect(lage(float64(x0), m.X, halb.X), lage(float64(y0), m.Y, halb.Y),
		lage(float64(x1), m.X, halb.X), lage(float64(y1), m.Y, halb.Y))
	return quelle, ziel
}

// ausschnittBild bringt den Ausschnitt quelle von b auf ein Bild, das die GPU zeichnen kann: ab 100 % in
// Bildpixeln (Gio vergrößert mit nächstem Nachbarn), darunter auf die Größe ziel verkleinert (ADR-0069 Punkt 3).
func ausschnittBild(b image.Image, quelle image.Rectangle, ziel image.Point) *image.NRGBA {
	if quelle.Empty() || ziel.X <= 0 || ziel.Y <= 0 {
		return image.NewNRGBA(image.Rect(0, 0, 1, 1))
	}
	quelle = quelle.Add(b.Bounds().Min)
	if ziel.X >= quelle.Dx() && ziel.Y >= quelle.Dy() {
		k := image.NewNRGBA(image.Rect(0, 0, quelle.Dx(), quelle.Dy()))
		xdraw.Copy(k, image.Point{}, b, quelle, xdraw.Src, nil)
		return k
	}
	k := image.NewNRGBA(image.Rect(0, 0, ziel.X, ziel.Y))
	xdraw.ApproxBiLinear.Scale(k, k.Bounds(), b, quelle, xdraw.Src, nil)
	return k
}

// fuer liefert den gemerkten Ausschnitt oder rechnet ihn neu.
func (m *webMerker) fuer(b image.Image, quelle image.Rectangle, ziel image.Point) (paint.ImageOp, image.Point) {
	if !m.gesetzt || m.bild != b || m.quelle != quelle || m.ziel != ziel {
		k := ausschnittBild(b, quelle, ziel)
		m.bild, m.quelle, m.ziel, m.gesetzt = b, quelle, ziel, true
		m.op, m.gross = paint.NewImageOp(k), k.Bounds().Size()
		m.op.Filter = paint.FilterNearest
	}
	return m.op, m.gross
}

// webKodierer ist kodiereWeb; Naht für Tests.
var webKodierer = kodiereWeb

// kodiereWeb kodiert das gerenderte Bild b mit der Wahl v und liest es wieder (volle Auflösung).
func kodiereWeb(gen int, d *document.Dokument, b image.Image, v webVorgabe, ohneGrenze bool) webKodiert {
	ev := v.exportVorgabe()
	f := v.format.export()
	var buf bytes.Buffer
	if err := exportKodierer(d, b, f, &buf, (&exportAuftrag{v: ev}).optionen(f, ohneGrenze)); err != nil {
		return webKodiert{gen: gen, err: err}
	}
	r := webKodiert{gen: gen, bytes: buf.Len()}
	var err error
	switch f {
	case export.JPG:
		r.bild, err = jpeg.Decode(&buf)
	case export.PNG:
		r.bild, err = png.Decode(&buf)
	case export.GIF:
		r.bild, err = gif.Decode(&buf)
	case export.WEBP:
		r.bild, err = webp.Decode(&buf)
	}
	if err != nil {
		r.err = err
	}
	return r
}

// zaehler zählt geschriebene Bytes (Größe des Originals ohne Puffer).
type zaehler int

func (z *zaehler) Write(p []byte) (int, error) { *z += zaehler(len(p)); return len(p), nil }

// webOriginalGroesse kodiert b als PNG mit allen Farben und zählt nur die Bytes; Naht für Tests.
var webOriginalGroesse = func(d *document.Dokument, b image.Image, ohneGrenze bool) (int, error) {
	var z zaehler
	err := exportKodierer(d, b, export.PNG, &z, export.Optionen{OhneGrenze: ohneGrenze})
	return int(z), err
}

// anteilText ist der Anteil n/von in Prozent (ganzzahlig, unter 1 % mit einer Nachkommastelle).
func anteilText(n, von int) string {
	if von <= 0 {
		return ""
	}
	p := float64(n) * 100 / float64(von)
	if p < 1 {
		s := strconv.FormatFloat(p, 'f', 1, 64)
		return strings.Replace(s, ".", i18n.TK("decimal separator", "."), 1) + " %"
	}
	return strconv.Itoa(int(math.Round(p))) + " %"
}

// mitFuss hängt die Ziele der Fußzeile an zs: „Include metadata“, „Properties…“ (nur wenn zuletzt gezeichnet,
// ADR-0077 Punkt 5), Abbrechen, Exportieren.
func (t *webTafel) mitFuss(zs ...int) []int {
	if !t.rahmen[wzMetadaten].Empty() {
		zs = append(zs, wzMetadaten)
	}
	if !t.rahmen[wzEigenschaft].Empty() {
		zs = append(zs, wzEigenschaft)
	}
	return append(zs, wzAbbrechen, wzExportieren)
}
