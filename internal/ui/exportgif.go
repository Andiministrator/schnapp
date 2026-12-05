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

	"github.com/Andiministrator/schnapp/internal/export"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/palette"
)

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

// gifFelder sind die Felder in Reihenfolge: Palette (durchsichtige zuerst, wie sie kommt), dann gestrichene.
func (t *exportTafel) gifFelder() []gifFeld {
	var f []gifFeld
	for _, c := range t.palette {
		n := color.NRGBAModel.Convert(c).(color.NRGBA)
		if n.A == 0 {
			f = append(f, gifFeld{farbe: n, durch: true})
			continue
		}
		z := feldFrei
		if slices.Contains(t.v.gif.fest, n) {
			z = feldFest
		}
		f = append(f, gifFeld{farbe: n, zustand: z})
	}
	for _, w := range t.v.gif.weg {
		f = append(f, gifFeld{farbe: w, zustand: feldWeg})
	}
	return f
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
		case key.NameLeftArrow, key.NameUpArrow:
			t.feldFokus = max(0, min(len(f)-1, t.feldFokus-1))
			return true
		case key.NameRightArrow, key.NameDownArrow:
			t.feldFokus = max(0, min(len(f)-1, t.feldFokus+1))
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
	if t.v.format == export.PNG {
		t.pngPalette(true)
	}
}
