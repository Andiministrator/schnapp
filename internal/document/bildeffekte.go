// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"fmt"
	"image"
	"image/color"
	"math"
)

// Bildeffekte (ADR-0060): Rahmen, abgerundete Ecken und Schlagschatten um das ganze Bild, als Angabe am Dokument. Sie
// wirken auf alles, was ein Bild nach außen gibt (render.Bild), nach der Ansicht und vor der Ausgabeskala; Maße in
// Ansichtspixeln.

// Bildeffekte sind die Effekte um das ganze Bild; der Nullwert heißt keine.
type Bildeffekte struct {
	Rahmen      int         // Breite des Rahmens außen um die Ansicht, 0 = keiner
	RahmenFarbe color.NRGBA // Farbe des Rahmens mit Deckkraft
	Ecken       int         // Radius der äußeren Kontur, 0 = eckig
	Schatten    Schatten    // Schlagschatten von Bild und Rahmen (An schaltet)
}

// Grenzen der Bildeffekte (ADR-0060 Punkt 1, docs/format.md §10 max_border, max_corner_radius).
const (
	MaxRahmen = 500
	MaxEcken  = 4000
)

// Voreinstellungen beim Einschalten im Menü Bild, bei Faktor 1 (ADR-0060 Punkt 10).
const (
	StandardRahmen = 4
	StandardEcken  = 12
)

// StandardRahmenFarbe ist die Farbe eines neu eingeschalteten Rahmens: dunkelgrau, deckend.
var StandardRahmenFarbe = color.NRGBA{R: 0x33, G: 0x33, B: 0x33, A: 0xFF}

// StandardBildschatten ist der Schlagschatten beim Einschalten zum Faktor f: nach rechts unten, Länge 6, Weich 16,
// Schwarz 50 %, auf die Grenzen des Schattens begrenzt (ab Faktor 13 wäre Weich sonst über MaxSchattenWeich und der
// Schalter täte still nichts; K-4 aus Kritik 88ed9135).
func StandardBildschatten(f float64) Schatten {
	f = max(f, 1)
	return Schatten{An: true, Winkel: 135, Laenge: min(6*f, MaxSchattenLaenge), Weich: min(16*f, MaxSchattenWeich),
		Farbe: color.NRGBA{A: 128}}
}

// Leer meldet, ob keine Wirkung gesetzt ist.
func (e Bildeffekte) Leer() bool { return e.Rahmen == 0 && e.Ecken == 0 && !e.Schatten.Sichtbar() }

// MitRahmen meldet, ob ein sichtbarer Rahmen gesetzt ist (Breite und Deckkraft).
func (e Bildeffekte) MitRahmen() bool { return e.Rahmen > 0 && e.RahmenFarbe.A > 0 }

// norm bringt die Effekte in ihre gespeicherte Form: ohne Breite keine Farbe, ein ausgeschalteter oder ganz
// durchsichtiger Schatten ist der Nullwert. So vergleicht == zwei gleich wirkende Effekte als gleich.
func (e Bildeffekte) norm() Bildeffekte {
	if e.Rahmen == 0 {
		e.RahmenFarbe = color.NRGBA{}
	}
	if !e.Schatten.Sichtbar() { // aus oder ganz durchsichtig: kein Schatten, auch nicht in der Datei
		e.Schatten = Schatten{}
	} else {
		e.Schatten.Winkel = NormWinkel(e.Schatten.Winkel)
	}
	return e
}

// PruefeBildeffekte prüft e gegen die Grenzen (ADR-0060 Punkt 1).
func PruefeBildeffekte(e Bildeffekte) error {
	if e.Rahmen < 0 || e.Rahmen > MaxRahmen || e.Ecken < 0 || e.Ecken > MaxEcken {
		return fmt.Errorf("document: Bildeffekte ungültig (Rahmen %d, Ecken %d)", e.Rahmen, e.Ecken)
	}
	return e.Schatten.pruefe()
}

// Bildeffekte liefert die Effekte um das ganze Bild (ADR-0060).
func (d *Dokument) Bildeffekte() Bildeffekte { return d.effekte }

type effekteAendern struct{ alt, neu Bildeffekte }

func (b effekteAendern) ausfuehren(d *Dokument)    { d.effekte = b.neu }
func (b effekteAendern) zuruecknehmen(d *Dokument) { d.effekte = b.alt }

// SetzeBildeffekte setzt die Effekte als einen Rückgängig-Schritt; gleich wirkende Effekte noch einmal sind kein
// Schritt.
func (d *Dokument) SetzeBildeffekte(e Bildeffekte) error {
	if d.zug != nil {
		return ErrZugLaeuft
	}
	if err := PruefeBildeffekte(e); err != nil {
		return err
	}
	e = e.norm()
	if e == d.effekte {
		return nil
	}
	d.fuehreAus(effekteAendern{d.effekte, e})
	return nil
}

// BeginneEffektZug beginnt einen Zug über die Bildeffekte (Ziehen an einem Regler der rechten Leiste, ADR-0060
// Nachtrag 7 Punkt 4): EffektZugSetze ändert sie ohne Schritt, BeendeZug macht daraus einen Rückgängig-Schritt,
// BrecheZugAb stellt sie wie vorher her.
func (d *Dokument) BeginneEffektZug() error {
	if d.zug != nil {
		return ErrZugLaeuft
	}
	alt := d.effekte
	d.zug = &zug{effekte: &alt}
	return nil
}

// EffektZugSetze setzt während eines Zugs über die Bildeffekte ihren Stand (geprüft und in gespeicherter Form).
func (d *Dokument) EffektZugSetze(e Bildeffekte) error {
	if d.zug == nil || d.zug.effekte == nil {
		return ErrKeinZug
	}
	if err := PruefeBildeffekte(e); err != nil {
		return err
	}
	d.effekte = e.norm()
	return nil
}

// EffektZugLaeuft meldet, ob ein Zug über die Bildeffekte läuft.
func (d *Dokument) EffektZugLaeuft() bool { return d.zug != nil && d.zug.effekte != nil }

// beendeEffektZug legt den Zug als einen Schritt in den Verlauf, keinen, wenn die Effekte gleich blieben.
func (d *Dokument) beendeEffektZug(alt Bildeffekte) {
	neu := d.effekte
	if neu == alt {
		return
	}
	d.effekte = alt
	d.fuehreAus(effekteAendern{alt, neu})
}

// BildeffekteOhneZug liefert die Effekte des Stands Stand(): Ein laufender Zug über sie zählt nicht, wie bei
// ObjekteOhneZug (F-409) — Rettungskopie und Speichern tragen nie einen Wert, den Esc noch verwerfen kann.
func (d *Dokument) BildeffekteOhneZug() Bildeffekte {
	if d.EffektZugLaeuft() {
		return *d.zug.effekte
	}
	return d.effekte
}

// SchattenVersatz ist der Versatz eines Schattens in ganzen Pixeln (gerundet wie im Renderer).
func SchattenVersatz(s Schatten) image.Point {
	v := s.Versatz()
	return image.Pt(int(math.Round(v.X)), int(math.Round(v.Y)))
}

// SchattenRadius ist, wie weit die Unschärfe eines Schattens über seine Form hinausreicht: ⌈1,5 · Weich⌉ + 1 (drei σ).
func SchattenRadius(s Schatten) int { return int(math.Ceil(1.5*s.Weich)) + 1 }

// EffektKontur ist die äußere Kontur von Bild und Rahmen in Ansichtskoordinaten: die Ansicht der Größe g, um den
// Rahmen erweitert.
func EffektKontur(g image.Point, e Bildeffekte) image.Rectangle {
	return image.Rectangle{Max: g}.Inset(-e.Rahmen)
}

// EffektRahmenVon ist das Rechteck um Bild, Rahmen und Schatten in Ansichtskoordinaten (ADR-0060 Punkt 3a); ohne
// Rahmen und Schatten die Ansicht selbst.
func EffektRahmenVon(g image.Point, e Bildeffekte) image.Rectangle {
	k := EffektKontur(g, e)
	if !e.Schatten.Sichtbar() {
		return k
	}
	return k.Union(k.Add(SchattenVersatz(e.Schatten)).Inset(-SchattenRadius(e.Schatten)))
}

// EffektRahmen ist EffektRahmenVon für die Ansicht des Dokuments.
func (d *Dokument) EffektRahmen() image.Rectangle { return EffektRahmenVon(d.Groesse(), d.effekte) }

// EffektGroesse ist die Größe des Bilds mit Effekten, vor der Ausgabeskala.
func (d *Dokument) EffektGroesse() image.Point { return d.EffektRahmen().Size() }

// EffektVersatz ist die Lage der Ansicht im Bild mit Effekten (oben links), in Ansichtspixeln (ADR-0060 Punkt 6).
func (d *Dokument) EffektVersatz() image.Point { return d.EffektRahmen().Min.Mul(-1) }

// EckRadien liefert die wirksamen Radien der äußeren und der inneren Kontur für die Ansicht der Größe g (ADR-0060
// Punkt 2): außen höchstens die halbe kürzere Seite der Kontur, innen außen minus Rahmen, nicht unter 0 und höchstens
// die halbe kürzere Seite der Ansicht.
func EckRadien(g image.Point, e Bildeffekte) (aussen, innen int) {
	k := EffektKontur(g, e)
	aussen = min(e.Ecken, k.Dx()/2, k.Dy()/2)
	innen = min(max(aussen-e.Rahmen, 0), g.X/2, g.Y/2)
	return aussen, innen
}

// RundDeckung ist der Anteil des Pixels (x, y) (ganze Pixel, Fläche [x, x+1)×[y, y+1)), der im Rechteck r mit dem
// Eckradius rad liegt: 0 oder 1 außerhalb der Ecken, in den Ecken über 8×8 Abtastpunkte (ADR-0060 Punkt 2). Renderer
// und Editor rechnen damit.
func RundDeckung(r image.Rectangle, rad, x, y int) float64 {
	if x < r.Min.X || x >= r.Max.X || y < r.Min.Y || y >= r.Max.Y {
		return 0
	}
	if rad <= 0 {
		return 1
	}
	// Mittelpunkt der zuständigen Ecke; liegt das Pixel nicht in einem Eckquadrat, ist es ganz drin.
	var cx, cy float64
	switch {
	case x < r.Min.X+rad:
		cx = float64(r.Min.X + rad)
	case x >= r.Max.X-rad:
		cx = float64(r.Max.X - rad)
	default:
		return 1
	}
	switch {
	case y < r.Min.Y+rad:
		cy = float64(r.Min.Y + rad)
	case y >= r.Max.Y-rad:
		cy = float64(r.Max.Y - rad)
	default:
		return 1
	}
	rr := float64(rad) * float64(rad)
	// Abkürzung ohne anderes Ergebnis (ADR-0060 Nachtrag 3): Liegt der fernste Abtastpunkt im Kreis, liegen alle
	// darin; liegt schon der nächste außerhalb, keiner. Nur Pixel auf dem Bogen tasten ab.
	nah := func(p, c float64) (fern, nahe float64) {
		a, b := p+1.0/16-c, p+15.0/16-c
		fern = max(math.Abs(a), math.Abs(b))
		switch {
		case a > 0:
			nahe = a
		case b < 0:
			nahe = -b
		}
		return fern, nahe
	}
	fx, nx := nah(float64(x), cx)
	fy, ny := nah(float64(y), cy)
	if fx*fx+fy*fy <= rr {
		return 1
	}
	if nx*nx+ny*ny > rr {
		return 0
	}
	n := 0
	for j := range 8 {
		py := float64(y) + (float64(j)+0.5)/8 - cy
		for i := range 8 {
			px := float64(x) + (float64(i)+0.5)/8 - cx
			if px*px+py*py <= rr {
				n++
			}
		}
	}
	return float64(n) / 64
}
