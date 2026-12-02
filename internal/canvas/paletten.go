// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

// Eingebaute Paletten, Farben aus dem Bild und gut sichtbare Farben (ADR-0021 Nachtrag 29, Karte #317). Die eigenen
// Paletten liegen in colors.ini (settings.Farbdatei); hier steht, was ohne Datei gilt und was aus dem Bild kommt.

import (
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/Andiministrator/schnapp/internal/document"
)

// EingebautePalette ist eine unveränderliche Palette mit festem Schlüssel (in colors.ini „builtin:<Schlüssel>“).
type EingebautePalette struct {
	Schluessel string
	Farben     []color.NRGBA
}

// Schlüssel der eingebauten Paletten; PaletteBild ist dynamisch (BildFarben).
const (
	PaletteStandard      = "standard"
	PaletteKontrastreich = "high-contrast"
	PaletteGedeckt       = "muted"
	PalettePastell       = "pastel"
	PaletteGraustufen    = "grayscale"
	PaletteBild          = "image"
)

func hex(r, g, b uint8) color.NRGBA { return color.NRGBA{R: r, G: g, B: b, A: 0xFF} }

// EingebautePaletten sind die festen Paletten in der Reihenfolge der Auswahl, je acht Farben. Standard sind die
// bisherigen eingebauten Farbfelder (StandardFarbfelder) und ein mittleres Grau.
var EingebautePaletten = []EingebautePalette{
	{PaletteStandard, append(slices.Clone(StandardFarbfelder), hex(0x8A, 0x90, 0x99))},
	{PaletteKontrastreich, []color.NRGBA{hex(0xE6, 0x00, 0x00), hex(0xFF, 0xD4, 0x00), hex(0x00, 0xA8, 0xFF),
		hex(0xFF, 0x00, 0xA8), hex(0x00, 0xC8, 0x53), hex(0xFF, 0xFF, 0xFF), hex(0x00, 0x00, 0x00), hex(0xFF, 0x6D, 0x00)}},
	{PaletteGedeckt, []color.NRGBA{hex(0xB5, 0x52, 0x4B), hex(0xC9, 0xA5, 0x4A), hex(0x5E, 0x7F, 0xA6),
		hex(0x8A, 0x6A, 0x9E), hex(0x5D, 0x8C, 0x6C), hex(0xD8, 0xD2, 0xC4), hex(0x4A, 0x4F, 0x55), hex(0xB8, 0x7A, 0x4B)}},
	{PalettePastell, []color.NRGBA{hex(0xF4, 0xA6, 0xA6), hex(0xFF, 0xD8, 0xA8), hex(0xFF, 0xF1, 0xA8),
		hex(0xB9, 0xE6, 0xC3), hex(0xA8, 0xD8, 0xF0), hex(0xC3, 0xC3, 0xF4), hex(0xE8, 0xB9, 0xE6), hex(0xE6, 0xE6, 0xE6)}},
	{PaletteGraustufen, []color.NRGBA{hex(0x00, 0x00, 0x00), hex(0x26, 0x26, 0x26), hex(0x4D, 0x4D, 0x4D),
		hex(0x73, 0x73, 0x73), hex(0x99, 0x99, 0x99), hex(0xBF, 0xBF, 0xBF), hex(0xE6, 0xE6, 0xE6), hex(0xFF, 0xFF, 0xFF)}},
}

// EingebautePaletteVon liefert die eingebaute Palette zum Schlüssel (nicht PaletteBild).
func EingebautePaletteVon(schluessel string) (EingebautePalette, bool) {
	i := slices.IndexFunc(EingebautePaletten, func(p EingebautePalette) bool { return p.Schluessel == schluessel })
	if i < 0 {
		return EingebautePalette{}, false
	}
	return EingebautePaletten[i], true
}

// Grenzen der Bildfarben (ADR-0021 Nachtrag 29 Punkt 6).
const (
	bildFarbenProben  = 1 << 16 // höchstens so viele Pixel werden gelesen
	bildFarbenNah     = 48      // RGB-Abstand, unter dem zwei Farben zusammenfallen
	BildFarbenGrenze  = 8       // so viele Farben liefert BildFarben höchstens
	bildFarbenRaster  = 4       // Bit je Kanal beim Zählen
	bildFarbenEimer   = 1 << (3 * bildFarbenRaster)
	bildFarbenAnteil  = 200 // eine Farbe zählt erst ab 1/200 der Proben (kein Rauschen)
	sichtbarRandPixel = 8   // so weit um das Objekt zählt das Bild unter ihm mit
)

// BildFarben sind bis zu BildFarbenGrenze häufigste Farben von img im Bereich r: höchstens bildFarbenProben Pixel in
// gleichmäßigem Raster, je Kanal auf 4 Bit gezählt, je Eimer der Mittelwert, nahe Farben zusammengefasst, nach
// Häufigkeit; Durchsichtiges zählt nicht. Ohne Zufall: gleiche Eingabe, gleiche Farben.
func BildFarben(img *image.NRGBA, r image.Rectangle) []color.NRGBA {
	r = r.Intersect(img.Rect)
	if r.Empty() {
		return nil
	}
	schritt := 1
	for (r.Dx()/schritt)*(r.Dy()/schritt) > bildFarbenProben {
		schritt++
	}
	type eimer struct {
		n          int
		sr, sg, sb int
	}
	zaehl := make([]eimer, bildFarbenEimer)
	proben := 0
	for y := r.Min.Y; y < r.Max.Y; y += schritt {
		for x := r.Min.X; x < r.Max.X; x += schritt {
			i := img.PixOffset(x, y)
			p := img.Pix[i : i+4 : i+4]
			if p[3] < 0x80 {
				continue
			}
			proben++
			k := int(p[0]>>(8-bildFarbenRaster))<<(2*bildFarbenRaster) | int(p[1]>>(8-bildFarbenRaster))<<bildFarbenRaster |
				int(p[2]>>(8-bildFarbenRaster))
			e := &zaehl[k]
			e.n++
			e.sr += int(p[0])
			e.sg += int(p[1])
			e.sb += int(p[2])
		}
	}
	type kandidat struct {
		c color.NRGBA
		n int
	}
	var ks []kandidat
	for _, e := range zaehl {
		if e.n == 0 || e.n*bildFarbenAnteil < proben {
			continue
		}
		ks = append(ks, kandidat{color.NRGBA{R: uint8(e.sr / e.n), G: uint8(e.sg / e.n), B: uint8(e.sb / e.n), A: 0xFF}, e.n})
	}
	slices.SortStableFunc(ks, func(a, b kandidat) int {
		if a.n != b.n {
			return b.n - a.n
		}
		return int(farbSchluessel(a.c)) - int(farbSchluessel(b.c))
	})
	var aus []color.NRGBA
	for _, k := range ks {
		if slices.ContainsFunc(aus, func(c color.NRGBA) bool { return farbAbstand(c, k.c) < bildFarbenNah }) {
			continue
		}
		aus = append(aus, k.c)
		if len(aus) == BildFarbenGrenze {
			break
		}
	}
	return aus
}

func farbSchluessel(c color.NRGBA) uint32 { return uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B) }

// farbAbstand ist der euklidische Abstand zweier Farben in RGB.
func farbAbstand(a, b color.NRGBA) float64 {
	dr, dg, db := float64(a.R)-float64(b.R), float64(a.G)-float64(b.G), float64(a.B)-float64(b.B)
	return math.Sqrt(dr*dr + dg*dg + db*db)
}

// BildFarben sind die häufigsten Farben der Ansicht ohne Rand und ohne gestauchte Streifen (Palette „Aus dem Bild“),
// einmal je Stand des Dokuments gerechnet (ADR-0021 Nachtrag 29 Punkt 6, Kritik #317 K-7).
func (s *Sitzung) BildFarben() []color.NRGBA {
	m := s.ansichtMerker()
	if !m.farbenDa {
		m.farben, m.farbenDa = BildFarben(m.bild, s.D.BildInAnsicht()), true
	}
	return m.farben
}

// bildFarbenMerker hält das Ansichtsbild eines Dokumentstands und was daraus gerechnet ist.
type bildFarbenMerker struct {
	bild      *image.NRGBA
	stand     uint64
	dok       *document.Dokument
	farben    []color.NRGBA
	farbenDa  bool
	sicht     []color.NRGBA // SichtbareFarben zur Auswahl sichtFuer
	sichtFuer int
	sichtDa   bool
}

// ansichtMerker liefert den Merker zum aktuellen Stand; ein neuer Stand baut das Ansichtsbild neu.
func (s *Sitzung) ansichtMerker() *bildFarbenMerker {
	m := &s.bildFarben
	if st := s.D.Stand(); m.bild == nil || m.dok != s.D || m.stand != st {
		*m = bildFarbenMerker{bild: s.D.Ansichtsbild(), stand: st, dok: s.D}
	}
	return m
}

// SichtbareFarben sind drei Farben, die sich vom Bild unter dem gewählten Objekt (ohne Auswahl: der Ansicht) abheben
// (ADR-0021 Nachtrag 29 Punkt 5): die Gegenfarbe zum mittleren Farbton, Weiß und Schwarz. Gerechnet in der Ansicht
// (ohne Streifen und Rand), gemerkt je Stand und Auswahl.
func (s *Sitzung) SichtbareFarben() []color.NRGBA {
	m := s.ansichtMerker()
	if m.sichtDa && m.sichtFuer == s.Auswahl {
		return m.sicht
	}
	r := s.D.BildInAnsicht()
	if o, ok := s.D.Objekt(s.Auswahl); ok {
		g := o.Grenzen()
		a, b := s.D.ZuAnsicht(g.Min), s.D.ZuAnsicht(g.Max)
		q := image.Rect(int(math.Floor(a.X)), int(math.Floor(a.Y)), int(math.Ceil(b.X)), int(math.Ceil(b.Y)))
		if q = q.Inset(-sichtbarRandPixel).Intersect(r); !q.Empty() {
			r = q
		}
	}
	m.sicht = []color.NRGBA{Gegenfarbe(mittelFarbe(m.bild, r)), Weiss, hex(0, 0, 0)}
	m.sichtFuer, m.sichtDa = s.Auswahl, true
	return m.sicht
}

// mittelFarbe ist der Mittelwert der deckenden Pixel von img in r (höchstens bildFarbenProben gelesen); ohne solche
// ein mittleres Grau.
func mittelFarbe(img *image.NRGBA, r image.Rectangle) color.NRGBA {
	r = r.Intersect(img.Rect)
	schritt := 1
	for (r.Dx()/schritt)*(r.Dy()/schritt) > bildFarbenProben {
		schritt++
	}
	var n, sr, sg, sb int
	for y := r.Min.Y; y < r.Max.Y; y += schritt {
		for x := r.Min.X; x < r.Max.X; x += schritt {
			i := img.PixOffset(x, y)
			if img.Pix[i+3] < 0x80 {
				continue
			}
			n++
			sr += int(img.Pix[i])
			sg += int(img.Pix[i+1])
			sb += int(img.Pix[i+2])
		}
	}
	if n == 0 {
		return hex(0x80, 0x80, 0x80)
	}
	return color.NRGBA{R: uint8(sr / n), G: uint8(sg / n), B: uint8(sb / n), A: 0xFF}
}

// gegenfarbeGrau ist der Farbton der Gegenfarbe zu einem fast grauen Grund (kein Farbton): Magenta.
const gegenfarbeGrau = 320.0

// Gegenfarbe ist eine voll gesättigte Farbe, die sich von c abhebt: Farbton gegenüber (bei fast Grauem Magenta),
// auf dunklem Grund hell, auf hellem Grund dunkler.
func Gegenfarbe(c color.NRGBA) color.NRGBA {
	hsv := HSVAus(c)
	ton := math.Mod(hsv.H+180, 360)
	if hsv.S < 0.15 {
		ton = gegenfarbeGrau
	}
	hell := 0.2126*float64(c.R)+0.7152*float64(c.G)+0.0722*float64(c.B) < 140
	v := 0.55
	if hell {
		v = 1
	}
	return HSV{H: ton, S: 1, V: v}.Farbe(0xFF)
}
