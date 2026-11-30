// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"fmt"
	"image"
	"math"
)

// Ausgabeskala (ADR-0059 Nachtrag 3): Die Bildgröße ist eine Angabe am Dokument in ganzen Prozent. Sie wirkt auf alles,
// was ein Bild nach außen gibt (render.Bild); der Editor zeigt weiter Ansichtspixel.

// MinSkala und MaxSkala begrenzen die Ausgabeskala in Prozent (docs/format.md §10 min_scale, max_scale).
const (
	MinSkala = 10
	MaxSkala = 400
)

// Skala ist die Ausgabeskala in Prozent (100 = unverändert).
func (d *Dokument) Skala() int {
	if d.skala == 0 {
		return 100
	}
	return d.skala
}

// SkalaGueltig meldet, ob p eine zulässige Ausgabeskala ist (MinSkala bis MaxSkala).
func SkalaGueltig(p int) bool { return p >= MinSkala && p <= MaxSkala }

// pruefeSkala prüft p; 0 gilt als 100 % (Nullwert).
func pruefeSkala(p int) error {
	if p != 0 && !SkalaGueltig(p) {
		return fmt.Errorf("document: Skala %d %% außerhalb %d bis %d", p, MinSkala, MaxSkala)
	}
	return nil
}

// skalaNorm speichert 100 % als Nullwert.
func skalaNorm(p int) int {
	if p == 100 {
		return 0
	}
	return p
}

type skalaAendern struct{ alt, neu int }

func (b skalaAendern) ausfuehren(d *Dokument)    { d.skala = b.neu }
func (b skalaAendern) zuruecknehmen(d *Dokument) { d.skala = b.alt }

// SetzeSkala setzt die Ausgabeskala als einen Rückgängig-Schritt; dieselbe Skala noch einmal ist kein Schritt.
func (d *Dokument) SetzeSkala(p int) error {
	if d.zug != nil {
		return ErrZugLaeuft
	}
	if err := pruefeSkala(p); err != nil {
		return err
	}
	p = skalaNorm(p)
	if p == d.skala {
		return nil
	}
	d.fuehreAus(skalaAendern{d.skala, p})
	return nil
}

// AusgabeGroesse ist die Größe des Bilds nach außen: die Ansicht mal Skala (AusgabeGroesseVon).
func (d *Dokument) AusgabeGroesse() image.Point { return AusgabeGroesseVon(d.Groesse(), d.Skala()) }

// AusgabeFaktor ist das Verhältnis der Ausgabegröße zur Ansicht in der Breite (1 bei 100 %): die wirksame Skala nach
// der Begrenzung. PDF und Drucken nehmen damit die Auflösung mal, damit die Seite so groß bleibt wie bei 100 %
// (ADR-0059 Nachtrag 3 Punkt 3).
func (d *Dokument) AusgabeFaktor() float64 {
	g := d.Groesse()
	if g.X <= 0 {
		return 1
	}
	return float64(d.AusgabeGroesse().X) / float64(g.X)
}

// AusgabeGroesseVon rechnet die Ansichtsgröße g mit der Skala p in Prozent um: je Achse gerundet, mindestens 1 Pixel.
// Überschritte das MaxSeite oder MaxPixel, wird es unter Erhalt des Seitenverhältnisses auf die Grenze verkleinert
// (ADR-0059 Nachtrag 3 Punkt 1): Jede Ansicht bleibt so mit jeder Skala erlaubt.
func AusgabeGroesseVon(g image.Point, p int) image.Point {
	if p == 100 || g.X <= 0 || g.Y <= 0 {
		return g
	}
	f := float64(p) / 100
	gx, gy := float64(g.X), float64(g.Y)
	if gr := min(MaxSeite/gx, MaxSeite/gy, math.Sqrt(MaxPixel/(gx*gy))); f > gr {
		f = gr
		x, y := max(1, int(math.Floor(gx*f))), max(1, int(math.Floor(gy*f)))
		for x*y > MaxPixel { // Rundung am Rand der Fläche
			if x >= y {
				x--
			} else {
				y--
			}
		}
		return image.Pt(min(x, MaxSeite), min(y, MaxSeite))
	}
	return image.Pt(max(1, int(math.Round(gx*f))), max(1, int(math.Round(gy*f))))
}
