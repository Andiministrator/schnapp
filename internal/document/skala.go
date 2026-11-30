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

// AusgabeGroesse ist die Größe des Bilds nach außen: die Ansicht mit Bildeffekten (EffektGroesse, ADR-0060) mal Skala
// (AusgabeGroesseVon).
func (d *Dokument) AusgabeGroesse() image.Point {
	return AusgabeGroesseVon(d.EffektGroesse(), d.Skala())
}

// AusgabeFaktor ist das Verhältnis der Ausgabegröße zum Bild mit Effekten in der Breite (1 bei 100 %): die wirksame
// Skala nach der Begrenzung. PDF und Drucken nehmen damit die Auflösung mal, damit die Seite so groß bleibt wie bei
// 100 % (ADR-0059 Nachtrag 3 Punkt 3, ADR-0060 Punkt 5).
func (d *Dokument) AusgabeFaktor() float64 {
	g := d.EffektGroesse()
	if g.X <= 0 {
		return 1
	}
	return float64(d.AusgabeGroesse().X) / float64(g.X)
}

// AusgabeGroesseVon rechnet die Ansichtsgröße g mit der Skala p in Prozent um: je Achse ganzzahlig gerundet, Halbe
// aufwärts ((g·p + 50) / 100, docs/format.md 7.5), mindestens 1 Pixel. Überschritte das MaxSeite oder MaxPixel, wird es
// unter Erhalt des Seitenverhältnisses auf die größte Größe in den Grenzen verkleinert (ADR-0059 Nachtrag 3 Punkt 1,
// Nachtrag 4 Punkt 3): Jede Ansicht bleibt so mit jeder Skala erlaubt. Die Grenze gilt auch bei 100 %: Bildeffekte
// können eine Ansicht an der Grenze darüber heben (ADR-0060 Punkt 4).
func AusgabeGroesseVon(g image.Point, p int) image.Point {
	if g.X <= 0 || g.Y <= 0 {
		return g
	}
	x, y := g.X, g.Y
	if p != 100 {
		x, y = max(1, (g.X*p+50)/100), max(1, (g.Y*p+50)/100)
	}
	if x <= MaxSeite && y <= MaxSeite && x*y <= MaxPixel {
		return image.Pt(x, y)
	}
	gx, gy := float64(g.X), float64(g.Y)
	f := min(float64(p)/100, MaxSeite/gx, MaxSeite/gy, math.Sqrt(MaxPixel/(gx*gy)))
	// Abgerundet bleibt x·y ≤ gx·gy·f² ≤ MaxPixel; ein Fehler der Gleitkommarechnung bliebe weit unter einem Pixel.
	// Hebt max(1, …) eine Achse auf 1, ist die andere höchstens MaxSeite: auch dann in der Grenze.
	return image.Pt(min(MaxSeite, max(1, int(math.Floor(gx*f)))), min(MaxSeite, max(1, int(math.Floor(gy*f)))))
}
