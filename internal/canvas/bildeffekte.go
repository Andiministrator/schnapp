// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Bildeffekte (ADR-0060 Punkt 10): Menü Bild → „Border“, „Rounded corners“ und „Drop shadow“ schalten je einen Effekt
// um das ganze Bild ein oder aus, je ein Rückgängig-Schritt. Einschalten setzt die Voreinstellung mal Faktor des
// Originals, Ausschalten den Nullwert.

// Bildeffekt benennt einen der drei Effekte des Menüs.
type Bildeffekt int

const (
	EffektRahmen Bildeffekt = iota
	EffektEcken
	EffektSchatten
)

// BildeffektAn meldet, ob der Effekt gesetzt ist (Haken im Menü).
func (s *Sitzung) BildeffektAn(w Bildeffekt) bool {
	e := s.D.Bildeffekte()
	switch w {
	case EffektRahmen:
		return e.Rahmen > 0
	case EffektEcken:
		return e.Ecken > 0
	default:
		return e.Schatten.An
	}
}

// KannBildeffekt meldet, ob SchalteBildeffekt etwas tun darf: kein Zug (auch an einem Regler), kein Speichern.
func (s *Sitzung) KannBildeffekt() bool { return s.zug == keinZug && !s.Zieht() && !s.gesperrt() }

// SchalteBildeffekt schaltet den Effekt w um als einen Rückgängig-Schritt. Zurück kommen, ob er danach an ist, und ob
// sich etwas geändert hat.
func (s *Sitzung) SchalteBildeffekt(w Bildeffekt) (an, ok bool) {
	s.RahmenUebernehmen() // ein offener Rahmen wird übernommen, nicht still verloren (ADR-0023 Nachtrag 24, Kritik K-3)
	an = s.BildeffektAn(w)
	if !s.KannBildeffekt() {
		return an, false
	}
	f := document.KantenFaktor(s.D.OriginalGroesse())
	e := s.D.Bildeffekte()
	switch w {
	case EffektRahmen:
		if an {
			e.Rahmen, e.RahmenFarbe = 0, document.Bildeffekte{}.RahmenFarbe
		} else {
			e.Rahmen, e.RahmenFarbe = document.StandardRahmen*f, document.StandardRahmenFarbe
		}
	case EffektEcken:
		if an {
			e.Ecken = 0
		} else {
			e.Ecken = document.StandardEcken * f
		}
	default:
		if an {
			e.Schatten = document.Schatten{}
		} else {
			e.Schatten = document.StandardBildschatten(float64(f))
		}
	}
	if !s.setzeEffekte(e) { // über dem Budget nicht (ADR-0060 Nachtrag 7 Punkt 5)
		return an, false
	}
	return !an, true
}

// EffektFlaeche ist die Fläche, die das Bild mit Effekten in Ansichtskoordinaten deckt (ADR-0060 Punkt 9): außer beim
// Zuschneiden der Effektrahmen, sonst die Bildfläche. Einpassen und Editor richten sich danach.
func (s *Sitzung) EffektFlaeche() image.Rectangle {
	if s.zuschnittModus() {
		return s.Bildflaeche()
	}
	return s.D.EffektRahmen()
}
