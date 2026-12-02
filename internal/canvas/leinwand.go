// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Leinwand erweitern (ADR-0059 Punkt 3): Menü Bild → „Add margin“ erweitert den Zuschnitt an den Seiten am Bildrand über
// das Original hinaus (document.MitRand), „Canvas: …“ wechselt die Farbe des Rands reihum. Beides ist je ein
// Rückgängig-Schritt; den Rand verkleinert das Werkzeug Zuschneiden, „Ganzes Bild“ nimmt ihn zurück.

// RandMin ist der kleinste Schritt von „Add margin“ bei Faktor 1 (Pixel je Seite), RandTeiler der Anteil der kürzeren
// Seite der Ansicht (ein Zehntel).
const (
	RandMin    = 8
	RandTeiler = 10
)

// Leinwandfarben sind die Farben des Rands in der Reihenfolge von WechsleLeinwand: durchsichtig, weiß, schwarz.
var Leinwandfarben = []color.NRGBA{{}, {R: 255, G: 255, B: 255, A: 255}, {A: 255}}

// RandSchritt ist die Breite, um die „Add margin“ jede Seite erweitert: ein Zehntel der kürzeren Seite der Ansicht,
// mindestens RandMin mal Faktor des Originals.
func RandSchritt(d *document.Dokument) int {
	g := d.Groesse()
	return max(RandMin*document.KantenFaktor(d.OriginalGroesse()), min(g.X, g.Y)/RandTeiler)
}

// randErweitert liefert den Zuschnitt nach „Add margin“: um RandSchritt erweitert, oder um so viel weniger, wie die
// Grenzen der Ansicht verlangen (ADR-0059 Punkt 1, größter Schritt per Halbierung). ok = false, wenn kein Pixel mehr
// geht.
func (s *Sitzung) randErweitert() (image.Rectangle, bool) {
	schritt := RandSchritt(s.D)
	if z, ok := s.D.MitRand(schritt); ok {
		return z, true
	}
	lo, hi := 0, schritt // MitRand(lo) geht (oder lo = 0), MitRand(hi) nicht
	for hi-lo > 1 {
		m := (lo + hi) / 2
		if _, ok := s.D.MitRand(m); ok {
			lo = m
		} else {
			hi = m
		}
	}
	if lo < 1 {
		return image.Rectangle{}, false
	}
	return s.D.MitRand(lo)
}

// KannRandErweitern meldet, ob ErweitereRand etwas ändern würde (Menüeintrag „Add margin“ an oder grau).
func (s *Sitzung) KannRandErweitern() bool {
	if s.zug != keinZug || s.gesperrt() {
		return false
	}
	_, ok := s.randErweitert()
	return ok
}

// ErweitereRand erweitert den Zuschnitt an den Seiten am Bildrand (randErweitert) als einen Rückgängig-Schritt. Liefert, ob
// sich etwas geändert hat.
func (s *Sitzung) ErweitereRand() bool {
	s.RahmenUebernehmen() // ein offener Rahmen wird übernommen, nicht still verloren (ADR-0023 Nachtrag 24, Kritik K-3)
	if !s.KannRandErweitern() {
		return false
	}
	z, _ := s.randErweitert()
	vor, verborgen := s.D.Stand(), s.vorAnsicht()
	if s.D.SetzeZuschnitt(z) != nil {
		return false
	}
	s.merkeAenderung(vor)
	s.ansichtGeaendert(verborgen)
	return true
}

// KannLeinwandWechseln meldet, ob WechsleLeinwand etwas tut: mit Rand, oder ohne Rand, solange die Farbe nicht
// durchsichtig ist — sonst bliebe sie stehen und hielte die Datei auf Version 6 (ADR-0059 Nachtrag 2, F-1228). Ohne
// Rand und durchsichtig grau: Ein nur angesehenes Bild gälte sonst als geändert (wie F-426). Nicht während eines Zugs
// oder des Speicherns.
func (s *Sitzung) KannLeinwandWechseln() bool {
	return s.zug == keinZug && !s.gesperrt() && (s.D.HatRand() || s.D.Leinwand().A > 0)
}

// NaechsteLeinwand ist die Farbe nach c in Leinwandfarben; eine andere Farbe (aus einer Datei) führt auf die erste.
func NaechsteLeinwand(c color.NRGBA) color.NRGBA {
	for i, f := range Leinwandfarben {
		if f == c {
			return Leinwandfarben[(i+1)%len(Leinwandfarben)]
		}
	}
	return Leinwandfarben[0]
}

// WechsleLeinwand setzt die Farbe des Rands reihum (NaechsteLeinwand) als einen Rückgängig-Schritt. Zurück kommen die
// neue Farbe und ob sie gesetzt wurde.
func (s *Sitzung) WechsleLeinwand() (color.NRGBA, bool) {
	s.RahmenUebernehmen() // ein offener Rahmen wird übernommen, nicht still verloren (ADR-0023 Nachtrag 24, Kritik K-3)
	if !s.KannLeinwandWechseln() {
		return s.D.Leinwand(), false
	}
	vor := s.D.Stand()
	if s.D.SetzeLeinwand(NaechsteLeinwand(s.D.Leinwand())) != nil {
		return s.D.Leinwand(), false
	}
	s.merkeAenderung(vor)
	s.bildAenderung++ // das Leinwandbild trägt die Farbe des Rands
	return s.D.Leinwand(), true
}

// Raender liefert die Bereiche der Bildfläche (Ansichtskoordinaten wie Bildflaeche), die Rand sind: in der Ansicht
// document.Raender, beim Zuschneiden die der Vollansicht, um VollVersatz verschoben. Der Editor zeigt einen
// durchsichtigen Rand dort als Schachbrett (ADR-0059 Punkt 4).
func (s *Sitzung) Raender() []image.Rectangle {
	if !s.zuschnittModus() {
		return s.D.Raender()
	}
	v := s.D.VollVersatz()
	rs := s.D.VollRaender()
	for i := range rs {
		rs[i] = rs[i].Sub(v)
	}
	return rs
}
