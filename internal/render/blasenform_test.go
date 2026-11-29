// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0051 Punkt 4: Liegt die Spitze im Körper einer runden Blase, füllt der Renderer den Körper, nicht das Rechteck:
// die Ecke des Rahmens bleibt Bild.
func TestBlasenformOhneDreieckKoerper(t *testing.T) {
	d := musterDokument(t, 200, 120)
	orig := d.Original()
	rot := color.NRGBA{R: 255, A: 255}
	tx := document.Text{Ort: document.Pt(40, 30), Inhalt: "Hallo", Schriftgrad: 20, Farbe: color.NRGBA{A: 255},
		Hintergrund: rot, Blasenform: document.BlaseEllipse}
	g0 := tx.Grenzen()
	innen := g0.Min.Plus(g0.Max).Mal(0.5).Plus(document.Pt(5, 0))
	tx.Spitze = &innen
	hinzu(t, d, tx)
	b := bild(t, d)
	g := tx.Grenzen()
	ecke := g.Min.Plus(document.Pt(1, 1))
	if got, want := b.NRGBAAt(int(ecke.X), int(ecke.Y)), orig.NRGBAAt(int(ecke.X), int(ecke.Y)); got != want {
		t.Errorf("Ecke des Rahmens %v, Soll Bild %v", got, want)
	}
	m := g.Min.Plus(g.Max).Mal(0.5)
	if got := b.NRGBAAt(int(m.X), int(g.Min.Y)+3); got != rot {
		t.Errorf("oben in der Ellipse %v, Soll Füllung", got)
	}
}
