// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"math"

	"github.com/Andiministrator/schnapp/internal/document"
)

// FeldArt ist die Art eines Felds der Fußzeile (ADR-0031 Punkt 4, Nachtrag 14), in der Reihenfolge von links nach
// rechts: Angaben, Ansichtsschalter, Zoom.
type FeldArt int

const (
	FeldBild      FeldArt = iota // Größe des sichtbaren Bilds, ob gestaucht, Ausgabegröße
	FeldZeiger                   // Zeigerort im Bild
	FeldAuswahl                  // Größe der gewählten Objekte
	FeldStand                    // ungesichert oder gespeichert
	FeldEinrasten                // Schalter Einrasten an Objekten
	FeldNavigator                // Schalter Navigator
	FeldLeiste                   // Schalter Leiste der letzten Aufnahmen (setzt die Oberfläche ein, sie kennt die Leiste)
	FeldZoom                     // Zoom (anklickbar, Liste)
)

// FussFeld ist ein Feld der Fußzeile ohne Text: Die Oberfläche setzt den Text in der Sprache (ADR-0014).
type FussFeld struct {
	Art         FeldArt
	Groesse     image.Point // FeldAuswahl, FeldBild
	Ort         image.Point // FeldZeiger (ganze Pixel des Originals)
	Zoom        int         // FeldZoom, Prozent
	Gestaucht   bool        // FeldBild
	Ausgabe     image.Point // FeldBild: Ausgabegröße, wenn sie von der Ansicht abweicht (ADR-0059 Nachtrag 3), sonst 0
	Ungesichert bool        // FeldStand
	Klickbar    bool        // Zoom, Bild: klappt eine Liste auf
	Schalter    bool        // Ansichtsschalter (Symbolknopf)
	An          bool        // Schalter: eingeschaltet (für die Oberfläche maßgeblich ist der Menüeintrag, editor.fussFelder)
	// Dreht: FeldAuswahl während des Ziehens am Drehgriff; Drehung ist dann der Winkel in Grad (ADR-0062 Punkt 5).
	Dreht   bool
	Drehung float64
}

// ZeigerOrt rechnet einen Zeigerort in Ansichtskoordinaten in den Ort im Original um (die Koordinaten der Objekte und
// der Auswahlgröße; bei Zuschnitt oder Stauchen also nicht der Ort in der Ansicht). Beim Zuschneiden zeigt die
// Leinwand die Vollansicht, dann gilt deren Fläche. false: Der Zeiger liegt nicht über dem gezeigten Bild (F-513).
func (s *Sitzung) ZeigerOrt(a document.Punkt) (image.Point, bool) {
	f := s.Bildflaeche()
	if !(a.X >= float64(f.Min.X) && a.Y >= float64(f.Min.Y) && a.X < float64(f.Max.X) && a.Y < float64(f.Max.Y)) {
		return image.Point{}, false
	}
	var o document.Punkt
	if s.zuschnittModus() {
		v := s.D.VollVersatz()
		o = s.D.VollZuOriginal(a.Plus(document.Pt(float64(v.X), float64(v.Y))))
	} else {
		o = s.D.ZuOriginal(a)
	}
	return image.Pt(int(math.Floor(o.X)), int(math.Floor(o.Y))), true
}

// FussFelder liefert die Felder der Fußzeile ohne FeldLeiste; zeiger ist der Zeigerort in Ansichtskoordinaten (nil:
// Zeiger nicht über dem Bild); das Feld zeigt den Ort im Original (ZeigerOrt). Ein Feld fehlt, wenn es nichts zu sagen
// hat: Auswahl ohne gewähltes Objekt, Zeiger außerhalb. Farbe und Schriftgrad stehen im Farbpaar und in der rechten
// Leiste, nicht hier (ADR-0031 Nachtrag 14).
func (s *Sitzung) FussFelder(zeiger *document.Punkt) []FussFeld {
	// Feld Bild: Klick öffnet die gängigen Größen, Ziehen gibt das Bild weiter (ADR-0059 Nachtrag 6 Punkt 6).
	f := []FussFeld{{Art: FeldBild, Groesse: s.D.Groesse(), Gestaucht: s.KannZurueckholen(), Ausgabe: s.ausgabeFeld(),
		Klickbar: true}}
	if zeiger != nil {
		if ort, ok := s.ZeigerOrt(*zeiger); ok {
			f = append(f, FussFeld{Art: FeldZeiger, Ort: ort})
		}
	}
	if g, ok := s.auswahlRahmen(); ok {
		if o, ein := s.D.Objekt(s.Auswahl); ein && s.AnzahlGewaehlt() == 1 && document.WinkelVon(o) != 0 {
			g = gestalt(document.Lokal(o)) // ein gedrehtes Objekt: seine eigene Größe, nicht die Hülle (F-1391)
		}
		w, dreht := s.DrehWinkel()
		f = append(f, FussFeld{Art: FeldAuswahl, Groesse: image.Pt(int(math.Round(g.Max.X-g.Min.X)),
			int(math.Round(g.Max.Y-g.Min.Y))), Dreht: dreht, Drehung: w})
	}
	return append(f,
		FussFeld{Art: FeldStand, Ungesichert: s.Ungesichert()},
		FussFeld{Art: FeldEinrasten, Schalter: true, An: s.EinrastenAn()},
		FussFeld{Art: FeldNavigator, Schalter: true, An: s.NavigatorAn()},
		FussFeld{Art: FeldZoom, Zoom: int(math.Round(s.Abb.Zoom * 100)), Klickbar: true},
	)
}

// auswahlRahmen ist der gemeinsame Rahmen (Gestalt) aller gewählten Objekte; false ohne Auswahl.
func (s *Sitzung) auswahlRahmen() (document.Rechteck, bool) {
	var r document.Rechteck
	da := false
	for _, id := range s.Gewaehlt() {
		o, ok := s.D.Objekt(id)
		if !ok {
			continue
		}
		g := gestaltIn(s.D, o)
		if !da {
			r, da = g, true
			continue
		}
		r.Min.X, r.Min.Y = min(r.Min.X, g.Min.X), min(r.Min.Y, g.Min.Y)
		r.Max.X, r.Max.Y = max(r.Max.X, g.Max.X), max(r.Max.Y, g.Max.Y)
	}
	return r, da
}

// ausgabeFeld ist die Ausgabegröße für das Feld Bild, wenn sie von der Ansicht abweicht (Skala, ADR-0059 Nachtrag 3
// Punkt 5; Rahmen oder Schatten, ADR-0060 Punkt 3a), sonst der Nullwert.
func (s *Sitzung) ausgabeFeld() image.Point {
	if a := s.D.AusgabeGroesse(); a != s.D.Groesse() {
		return a
	}
	return image.Point{}
}
