// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"fmt"
	"image"
	"image/color"
)

// Leinwand erweitern (ADR-0059): Der Zuschnitt darf über das Original hinausreichen; was dort in der Ansicht liegt, ist
// Rand. Die Abbildung zwischen Original und Ansicht bleibt dieselbe Rechnung (zwischen zwei Nähten eine Verschiebung,
// über das Original hinaus fortgesetzt). Den Rand füllt die Leinwandfarbe (Nullwert durchsichtig); Schwärzungen,
// Streifen und der Kantenfaktor bleiben am Original.

// Leinwand liefert die Farbe des Rands (ADR-0059 Punkt 2); Alpha 0 heißt durchsichtig.
func (d *Dokument) Leinwand() color.NRGBA { return d.leinwand }

// HatRand meldet, ob der Zuschnitt über das Original hinausreicht.
func (d *Dokument) HatRand() bool { return !d.zuschnitt.In(d.original.Rect) }

// LeinwandRahmen ist das kleinste Rechteck um Original und Zuschnitt (Koordinaten des Originals): die Fläche der
// Vollansicht beim Zuschneiden und der Rahmen, bis an den ein Spotlight abdunkelt (ADR-0059 Punkte 3 und 5).
func (d *Dokument) LeinwandRahmen() image.Rectangle { return d.original.Rect.Union(d.zuschnitt) }

// LeinwandFlaeche ist LeinwandRahmen als Rechteck der Objekte.
func (d *Dokument) LeinwandFlaeche() Rechteck {
	r := d.LeinwandRahmen()
	return R(Pt(float64(r.Min.X), float64(r.Min.Y)), Pt(float64(r.Max.X), float64(r.Max.Y)))
}

// Raender liefert die Bereiche der Ansicht, die Rand sind (höchstens vier, überlappungsfrei, ohne leere): links und
// rechts über die ganze Höhe, oben und unten dazwischen. Streifen liegen im Original und berühren den Rand nicht.
func (d *Dokument) Raender() []image.Rectangle {
	return raenderVon(d.original.Rect, d.zuschnitt, d.Groesse())
}

// VollRaender liefert dieselben Bereiche in der Vollansicht (Werkzeug Zuschneiden, ADR-0023 Nachtrag 5): dort ist der
// Rand, was LeinwandRahmen außerhalb des Originals zeigt.
func (d *Dokument) VollRaender() []image.Rectangle {
	return raenderVon(d.original.Rect, d.LeinwandRahmen(), d.VollGroesse())
}

// BildInAnsicht ist der Bereich der Ansicht, in dem Pixel des Originals liegen: die Ansicht ohne den Rand (ADR-0059).
// Streifen liegen darin; der Bereich ist nie leer (pruefeAnsicht verlangt sichtbare Pixel des Originals).
func (d *Dokument) BildInAnsicht() image.Rectangle {
	g, o, z := d.Groesse(), d.original.Rect, d.zuschnitt
	return image.Rect(max(0, o.Min.X-z.Min.X), max(0, o.Min.Y-z.Min.Y), g.X-max(0, z.Max.X-o.Max.X),
		g.Y-max(0, z.Max.Y-o.Max.Y))
}

// raenderVon: Ausschnitt z des Originals o, Ansicht der Größe g.
func raenderVon(o, z image.Rectangle, g image.Point) []image.Rectangle {
	l, r := max(0, o.Min.X-z.Min.X), max(0, z.Max.X-o.Max.X)
	t, u := max(0, o.Min.Y-z.Min.Y), max(0, z.Max.Y-o.Max.Y)
	var rs []image.Rectangle
	for _, k := range []image.Rectangle{
		image.Rect(0, 0, l, g.Y), image.Rect(g.X-r, 0, g.X, g.Y),
		image.Rect(l, 0, g.X-r, t), image.Rect(l, g.Y-u, g.X-r, g.Y),
	} {
		if !k.Empty() {
			rs = append(rs, k)
		}
	}
	return rs
}

type leinwandAendern struct{ alt, neu color.NRGBA }

func (b leinwandAendern) ausfuehren(d *Dokument)    { d.leinwand = b.neu }
func (b leinwandAendern) zuruecknehmen(d *Dokument) { d.leinwand = b.alt }

// SetzeLeinwand setzt die Farbe des Rands als einen Rückgängig-Schritt (Menüeintrag „Canvas“, ADR-0059 Punkt 3).
// Dieselbe Farbe noch einmal ist kein Schritt. Ganz durchsichtige Farben gelten als eine (Alpha 0).
func (d *Dokument) SetzeLeinwand(c color.NRGBA) error {
	if d.zug != nil {
		return ErrZugLaeuft
	}
	c = leinwandNorm(c)
	if c == d.leinwand {
		return nil
	}
	d.fuehreAus(leinwandAendern{d.leinwand, c})
	return nil
}

// leinwandNorm macht jede ganz durchsichtige Farbe zum Nullwert.
func leinwandNorm(c color.NRGBA) color.NRGBA {
	if c.A == 0 {
		return color.NRGBA{}
	}
	return c
}

// pruefeRand prüft die Grenzen eines Zuschnitts mit Rand (ADR-0059 Punkt 1): Er schneidet das Original mit positiver
// Fläche, und die Ansicht (Größe g) ist höchstens MaxSeite breit und hoch und höchstens MaxPixel groß. Die Koordinaten
// werden vor jeder Rechnung begrenzt, damit keine Differenz überläuft.
func (d *Dokument) pruefeRand(z image.Rectangle) error {
	o := d.original.Rect
	if z.Min.X < o.Min.X-MaxSeite || z.Min.Y < o.Min.Y-MaxSeite || z.Max.X > o.Max.X+MaxSeite || z.Max.Y > o.Max.Y+MaxSeite {
		return fmt.Errorf("document: Zuschnitt %v zu weit außerhalb des Bilds %v", z, o)
	}
	if z.Intersect(o).Empty() {
		return fmt.Errorf("document: Zuschnitt %v trifft das Bild %v nicht", z, o)
	}
	return nil
}

// pruefeVollansicht prüft die Vollansicht des Zuschneidens (Original und Zuschnitt, mit den Streifen st) gegen die
// Grenzen der Ansicht; sonst fordert ein Zuschnitt über eine Ecke hinaus bis zum Vierfachen an (ADR-0059 Nachtrag 2,
// F-1227). Ohne Rand ist sie das Original selbst und immer in den Grenzen.
func (d *Dokument) pruefeVollansicht(z image.Rectangle, st []Streifen) error {
	u := d.original.Rect.Union(z)
	x, y := baueAbbildung(u, st, false).groesse(), baueAbbildung(u, st, true).groesse()
	if pruefeAnsichtsGroesse(x, y) != nil {
		return fmt.Errorf("%w: Vollansicht %dx%d", ErrBildGroesse, x, y)
	}
	return nil
}

// pruefeAnsichtsGroesse prüft die Größe der Ansicht gegen die Grenzen eines Originals (ADR-0059 Punkt 1).
func pruefeAnsichtsGroesse(x, y int) error {
	if x > MaxSeite || y > MaxSeite || x*y > MaxPixel {
		return fmt.Errorf("%w: Ansicht %dx%d", ErrBildGroesse, x, y)
	}
	return nil
}

// MitRand liefert den Zuschnitt, erweitert um s Pixel an jeder Seite, die am Rand des Originals liegt oder schon
// darüber hinausreicht, und ob er die Grenzen hält (ADR-0059 Punkt 3). Eine weggeschnittene Seite bleibt, wie sie ist:
// Ein Rand soll nie verborgenen Inhalt wieder zeigen. ok = false auch, wenn keine Seite in Frage kommt.
func (d *Dokument) MitRand(s int) (image.Rectangle, bool) {
	o, z := d.original.Rect, d.zuschnitt
	n := z
	if z.Min.X <= o.Min.X {
		n.Min.X -= s
	}
	if z.Max.X >= o.Max.X {
		n.Max.X += s
	}
	if z.Min.Y <= o.Min.Y {
		n.Min.Y -= s
	}
	if z.Max.Y >= o.Max.Y {
		n.Max.Y += s
	}
	if s < 1 || n == z {
		return n, false
	}
	return n, d.pruefeAnsicht(n, d.streifen) == nil // dieselben Grenzen wie SetzeZuschnitt
}

// PruefeZuschnitt prüft einen Zuschnitt mit den jetzigen Streifen gegen dieselben Grenzen wie SetzeZuschnitt, ohne ihn
// zu setzen (Dialog „Margin…“, ADR-0059 Nachtrag 6 Punkt 7).
func (d *Dokument) PruefeZuschnitt(z image.Rectangle) error {
	return d.pruefeAnsicht(z.Canon(), d.streifen)
}

type randSetzen struct {
	ansicht    ansichtAendern
	altL, neuL color.NRGBA
}

func (b randSetzen) ausfuehren(d *Dokument) {
	b.ansicht.ausfuehren(d)
	d.leinwand = b.neuL
}

func (b randSetzen) zuruecknehmen(d *Dokument) {
	b.ansicht.zuruecknehmen(d)
	d.leinwand = b.altL
}

// SetzeRand setzt Zuschnitt und Leinwandfarbe in einem Rückgängig-Schritt (Dialog „Margin…“, ADR-0059 Nachtrag 6
// Punkt 7); dieselben Grenzen wie SetzeZuschnitt. Ändert sich nichts, ist es kein Schritt.
func (d *Dokument) SetzeRand(z image.Rectangle, c color.NRGBA) error {
	if d.zug != nil {
		return ErrZugLaeuft
	}
	z, c = z.Canon(), leinwandNorm(c)
	if err := d.pruefeAnsicht(z, d.streifen); err != nil {
		return err
	}
	if z == d.zuschnitt && c == d.leinwand {
		return nil
	}
	d.fuehreAus(randSetzen{ansichtAendern{d.zuschnitt, z, d.streifen, d.streifen}, d.leinwand, c})
	return nil
}
