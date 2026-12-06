// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// GIF in der Exporttafel (ADR-0067): Zahl der Farben, Dithering und die Palette als Farbfelder, die man festhält oder
// streicht; ein Klick in die Vorschau hält die Farbe darunter fest. Logik ohne Zeichnen; Zeichnen in
// exportgif_zeichnen.go.

import (
	"image"
	"image/color"
	"slices"
	"strconv"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/export"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/palette"
)

// listenStand ist die Aufnahme (Dokument des Fensters) und ihr Schwärzstand, für die feste und gestrichene Farben gelten.
type listenStand struct {
	dok      *document.Dokument
	schwaerz uint64
}

// gifVorgabe ist die Wahl für GIF; das Fenster merkt sie wie die Qualität des JPEG.
type gifVorgabe struct {
	farben    int  // 2 bis 256
	pngAn     bool // PNG mit Palette (ADR-0068 Punkt 1); aus: PNG mit allen Farben
	dithering bool
	fest, weg []color.NRGBA // festgehaltene bzw. gestrichene Farben (deckend), je höchstens palette.MaxListe
}

// kopie trennt die Listen vom Fenster (das Kodieren läuft in einer Goroutine).
func (g gifVorgabe) kopie() gifVorgabe {
	g.fest, g.weg = slices.Clone(g.fest), slices.Clone(g.weg)
	return g
}

// wahl ist die Wahl des Pakets palette.
func (g gifVorgabe) wahl() palette.Wahl {
	return palette.Wahl{Farben: g.farben, Fest: slices.Clone(g.fest), Weg: slices.Clone(g.weg), Dithering: g.dithering}
}

// feldZustand ist der Zustand eines Farbfelds der Palette.
type feldZustand int

const (
	feldFrei feldZustand = iota
	feldFest
	feldWeg
)

// gifFeld ist ein Farbfeld der Tafel: die Farben der jüngsten Palette, dahinter die gestrichenen.
type gifFeld struct {
	farbe   color.NRGBA
	zustand feldZustand
	durch   bool // die durchsichtige Farbe: nicht wählbar
}

// gifFelder sind die Felder in der Reihenfolge der Plätze (t.folge): die durchsichtige Farbe zuerst, dann jede Farbe
// an ihrem Platz. Festgehaltene und gestrichene Farben stehen immer da, auch wenn die Palette sie nicht (mehr) trägt.
func (t *exportTafel) gifFelder() []gifFeld {
	var f []gifFeld
	if t.durchsichtig {
		f = append(f, gifFeld{durch: true})
	}
	for _, c := range t.folge {
		z := feldFrei
		switch {
		case slices.Contains(t.v.gif.fest, c):
			z = feldFest
		case slices.Contains(t.v.gif.weg, c):
			z = feldWeg
		}
		f = append(f, gifFeld{farbe: c, zustand: z})
	}
	return f
}

// ordnePalette übernimmt eine neue Palette in die Plätze der Felder (F-1539): Eine Farbe, die bleibt, behält ihren
// Platz — vor allem die eben festgehaltene oder gestrichene, so trifft der nächste Klick an derselben Stelle dieselbe
// Farbe. Neue Farben füllen frei gewordene Plätze, der Rest kommt hinten dazu.
func (t *exportTafel) ordnePalette(p color.Palette) {
	t.durchsichtig = false
	var neu []color.NRGBA
	drin := map[color.NRGBA]bool{}
	nimm := func(c color.NRGBA) {
		if !drin[c] {
			drin[c] = true
			neu = append(neu, c)
		}
	}
	for _, c := range p {
		n := color.NRGBAModel.Convert(c).(color.NRGBA)
		if n.A == 0 {
			t.durchsichtig = true
			continue
		}
		nimm(n)
	}
	for _, c := range t.v.gif.fest {
		nimm(c)
	}
	for _, c := range t.v.gif.weg {
		nimm(c)
	}
	benutzt := map[color.NRGBA]bool{}
	folge := make([]color.NRGBA, len(t.folge))
	frei := make([]bool, len(t.folge))
	for i, c := range t.folge {
		if drin[c] && !benutzt[c] {
			folge[i], benutzt[c] = c, true
		} else {
			frei[i] = true
		}
	}
	rest := slices.DeleteFunc(neu, func(c color.NRGBA) bool { return benutzt[c] })
	for i := range folge {
		if frei[i] && len(rest) > 0 {
			folge[i], frei[i], rest = rest[0], false, rest[1:]
		}
	}
	// Frei gebliebene Plätze (Nullwert, durchsichtig, nie in drin) entfallen; die übrigen neuen Farben kommen hinten dazu.
	t.folge = append(slices.DeleteFunc(folge, func(c color.NRGBA) bool { return !drin[c] }), rest...)
}

// schalteFeld schaltet das Feld i reihum: frei → fest → gestrichen → frei (ADR-0067 Punkt 4).
func (t *exportTafel) schalteFeld(i int) {
	f := t.gifFelder()
	if i < 0 || i >= len(f) || f[i].durch {
		return
	}
	g := &t.v.gif
	c := f[i].farbe
	switch f[i].zustand {
	case feldFrei:
		if len(g.fest) >= palette.MaxListe {
			return
		}
		g.fest = append(g.fest, c)
	case feldFest:
		g.fest = slices.DeleteFunc(g.fest, func(x color.NRGBA) bool { return x == c })
		if len(g.weg) < palette.MaxListe {
			g.weg = append(g.weg, c)
		}
	case feldWeg:
		g.weg = slices.DeleteFunc(g.weg, func(x color.NRGBA) bool { return x == c })
	}
	t.geaendert()
}

// halteFarbe hält die Farbe c fest (Pipette in der Vorschau); eine gestrichene gleiche Farbe ist danach nicht mehr
// gestrichen. Durchsichtiges (unter 50 %) hält nichts fest.
func (t *exportTafel) halteFarbe(c color.NRGBA) {
	if c.A < 128 {
		return
	}
	c.A = 255
	g := &t.v.gif
	g.weg = slices.DeleteFunc(g.weg, func(x color.NRGBA) bool { return x == c })
	if !slices.Contains(g.fest, c) && len(g.fest) < palette.MaxListe {
		g.fest = append(g.fest, c)
	}
	if !slices.Contains(t.folge, c) {
		t.folge = append(t.folge, c)
	}
	t.geaendert()
}

// pipette hält die Farbe am Punkt p (Fensterpixel) fest, wenn p im Bild der Vorschau liegt; Rückgabe: ob ja.
func (t *exportTafel) pipette(p image.Point) bool {
	if !t.mitPalette() || t.vorlage == nil || t.vorlage.bild == nil || !p.In(t.bildR) || t.bildR.Empty() {
		return false
	}
	b := t.vorlage.bild
	g := b.Bounds()
	x := g.Min.X + (p.X-t.bildR.Min.X)*g.Dx()/t.bildR.Dx()
	y := g.Min.Y + (p.Y-t.bildR.Min.Y)*g.Dy()/t.bildR.Dy()
	t.halteFarbe(color.NRGBAModel.Convert(b.At(x, y)).(color.NRGBA))
	return true
}

func (t *exportTafel) fGueltig() bool {
	n, err := strconv.Atoi(t.fText)
	return err == nil && n >= palette.MinFarben && n <= palette.MaxFarben
}

// setzeFarben übernimmt den Text der Zahl der Farben, wenn er gilt.
func (t *exportTafel) setzeFarben(s string) {
	t.fText = s
	if t.fGueltig() {
		n, _ := strconv.Atoi(s)
		if n != t.v.gif.farben {
			t.v.gif.farben = n
			t.geaendert()
		}
	}
}

// mitPalette meldet, ob das gewählte Format eine Palette hat (GIF immer, PNG nach Wahl).
func (t *exportTafel) mitPalette() bool {
	return t.v.format == export.GIF || (t.v.format == export.PNG && t.v.gif.pngAn)
}

// farbenText ist der Text des Felds „Colors“: bei PNG ohne Palette „All“.
func (t *exportTafel) farbenText() string {
	if t.v.format == export.PNG && !t.v.gif.pngAn && t.fNeu {
		return i18n.T("All")
	}
	return t.fText
}

// pngPalette schaltet bei PNG die Palette an oder aus.
func (t *exportTafel) pngPalette(an bool) {
	if t.v.gif.pngAn != an {
		t.v.gif.pngAn = an
		t.geaendert()
	}
}

// gifTaste verarbeitet die Tasten der GIF-Ziele (auch PNG mit Palette); Rückgabe: ob sie eine war.
func (t *exportTafel) gifTaste(n key.Name, m key.Modifiers) bool {
	switch t.ziel {
	case ezFarben:
		switch n {
		case key.NameUpArrow, key.NameDownArrow, key.NameLeftArrow, key.NameRightArrow:
			d := 1
			if n == key.NameDownArrow || n == key.NameLeftArrow {
				d = -1
			}
			if m.Contain(key.ModShift) {
				d *= 10
			}
			png := t.v.format == export.PNG
			switch {
			case png && !t.v.gif.pngAn: // „All“: nach unten beginnt die Palette mit 256
				if d < 0 {
					t.setzeFarben(strconv.Itoa(palette.MaxFarben))
					t.pngPalette(true)
				}
			case png && d > 0 && t.v.gif.farben+d > palette.MaxFarben: // über 256 hinaus: „All“
				t.setzeFarben(strconv.Itoa(palette.MaxFarben))
				t.pngPalette(false)
			default:
				t.setzeFarben(strconv.Itoa(min(palette.MaxFarben, max(palette.MinFarben, t.v.gif.farben+d))))
			}
			t.fNeu = true
			return true
		case key.NameDeleteBackward:
			if t.v.format == export.PNG && !t.v.gif.pngAn { // „All“ hat nichts zu löschen (F-1544)
				return true
			}
			s := t.fText
			if t.fNeu {
				s, t.fNeu = "", false
			} else if s != "" {
				s = s[:len(s)-1]
			}
			t.setzeFarben(s)
			return true
		}
	case ezDither:
		switch n {
		case key.NameSpace, key.NameUpArrow, key.NameDownArrow, key.NameLeftArrow, key.NameRightArrow:
			t.v.gif.dithering = !t.v.gif.dithering
			t.geaendert()
			return true
		}
	case ezPalette:
		f := t.gifFelder()
		switch n {
		case key.NameLeftArrow, key.NameRightArrow, key.NameUpArrow, key.NameDownArrow, key.NameHome, key.NameEnd:
			d := map[key.Name]int{key.NameLeftArrow: -1, key.NameRightArrow: 1, key.NameUpArrow: -max(1, t.feldJe),
				key.NameDownArrow: max(1, t.feldJe), key.NameHome: -len(f), key.NameEnd: len(f)}[n]
			t.feldFokus = max(0, min(len(f)-1, t.feldFokus+d)) // ↑/↓ eine Reihe, Pos1/Ende an die Enden (F-1544)
			return true
		case key.NameSpace:
			t.schalteFeld(t.feldFokus)
			t.feldFokus = max(0, min(len(t.gifFelder())-1, t.feldFokus))
			return true
		}
	}
	return false
}

// tippeFarben nimmt Ziffern in die Zahl der Farben; der erste Tastendruck ersetzt den Wert.
func (t *exportTafel) tippeFarben(s string) {
	for _, r := range s {
		if r < '0' || r > '9' {
			return
		}
	}
	alt := t.fText
	if t.fNeu {
		alt, t.fNeu = "", false
	}
	if len(alt)+len(s) > 3 {
		return
	}
	t.setzeFarben(alt + s)
	if t.v.format == export.PNG && t.fGueltig() { // erst eine gültige Zahl schaltet die Palette an (F-1544)
		t.pngPalette(true)
	}
}
