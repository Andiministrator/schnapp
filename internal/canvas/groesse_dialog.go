// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"math"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Dialoge „Image size…“ und „Margin…“ (ADR-0059 Nachtrag 6 Punkte 5 und 7): die Rechnungen ohne Oberfläche. Die
// Felder und Tasten stehen in internal/ui (groessentafel_logik.go); hier steht, was aus einer Eingabe folgt.

// --- Bildgröße ---

// Bildgroesse ist der Stand des Dialogs „Image size…“: die Größe mit Bildeffekten (Grundlage aller Pixelangaben) und
// die gewählte Skala.
type Bildgroesse struct {
	Grund image.Point    // EffektGroesse des Dokuments
	Skala document.Skala // gewählt, immer gültig
}

// NeueBildgroesse beginnt den Dialog mit der Skala des Dokuments.
func (s *Sitzung) NeueBildgroesse() Bildgroesse {
	return Bildgroesse{Grund: s.D.EffektGroesse(), Skala: s.D.Skala()}
}

// Ausgabe ist die Größe nach außen mit der gewählten Skala (begrenzt wie document.AusgabeGroesseVon).
func (b Bildgroesse) Ausgabe() image.Point { return document.AusgabeGroesseVon(b.Grund, b.Skala) }

// Begrenzt meldet, ob MaxSeite oder MaxPixel die Ausgabe kleiner machen, als die Skala sagt (der Dialog nennt dann die
// wirkliche Größe, Nachtrag 6 Punkt 5).
func (b Bildgroesse) Begrenzt() bool {
	m := b.Skala.Millionstel()
	return b.Ausgabe() != image.Pt(max(1, (b.Grund.X*m+500_000)/1_000_000), max(1, (b.Grund.Y*m+500_000)/1_000_000))
}

// MitBreite setzt die Skala so, dass die Ausgabe w Pixel breit wird; ok = false außerhalb der Grenzen (Stand bleibt).
func (b *Bildgroesse) MitBreite(w int) bool { return b.mitLaenge(w, false) }

// MitHoehe setzt die Skala so, dass die Ausgabe h Pixel hoch wird; ok = false außerhalb der Grenzen.
func (b *Bildgroesse) MitHoehe(h int) bool { return b.mitLaenge(h, true) }

func (b *Bildgroesse) mitLaenge(w int, senkrecht bool) bool {
	sk, ok := document.SkalaFuer(b.Grund, w, senkrecht)
	if !ok || !sk.Gueltig() {
		return false
	}
	b.Skala = sk
	return true
}

// MitHundertstel setzt die Skala auf p Hundertstel Prozent (6665 = 66,65 %); ok = false außerhalb der Grenzen.
func (b *Bildgroesse) MitHundertstel(p int) bool {
	if p < document.MinSkala*100 || p > document.MaxSkala*100 {
		return false
	}
	b.Skala = document.SkalaMillionstel(p * 100)
	return true
}

// Hundertstel ist die gewählte Skala in Hundertstel Prozent, gerundet (Anzeige des Prozentfelds).
func (b Bildgroesse) Hundertstel() int { return int(math.Round(b.Skala.Prozent() * 100)) }

// ReglerLage ist die Lage des Reglers (0 bis 1, logarithmisch von MinSkala bis MaxSkala).
func (b Bildgroesse) ReglerLage() float64 {
	lo, hi := math.Log(document.MinSkala), math.Log(document.MaxSkala)
	return min(1, max(0, (math.Log(b.Skala.Prozent())-lo)/(hi-lo)))
}

// MitReglerLage setzt die Skala aus der Lage f des Reglers, auf ganze Prozent gerundet.
func (b *Bildgroesse) MitReglerLage(f float64) {
	lo, hi := math.Log(document.MinSkala), math.Log(document.MaxSkala)
	p := int(math.Round(math.Exp(lo + min(1, max(0, f))*(hi-lo))))
	b.Skala = document.SkalaProzent(min(document.MaxSkala, max(document.MinSkala, p)))
}

// --- Rand ---

// Seiten des Rands in der Reihenfolge der Felder: oben, rechts, unten, links (wie CSS).
const (
	SeiteOben = iota
	SeiteRechts
	SeiteUnten
	SeiteLinks
	Seiten
)

// RandStand ist der Stand des Dialogs „Margin…“ zu Beginn: der Rand je Seite und ob die Seite einen Rand haben kann
// (am Bildrand oder schon mit Rand; eine weggeschnittene Seite nicht, ADR-0059 Punkt 3).
type RandStand struct {
	Breite [Seiten]int
	Frei   [Seiten]bool
	Farbe  color.NRGBA
}

// RandJetzt liefert den Rand des Dokuments je Seite.
func (s *Sitzung) RandJetzt() RandStand {
	o, z := s.D.OriginalGroesse(), s.D.Zuschnitt()
	or := image.Rectangle{Max: o}
	return RandStand{
		Breite: [Seiten]int{max(0, or.Min.Y-z.Min.Y), max(0, z.Max.X-or.Max.X), max(0, z.Max.Y-or.Max.Y),
			max(0, or.Min.X-z.Min.X)},
		Frei:  [Seiten]bool{z.Min.Y <= or.Min.Y, z.Max.X >= or.Max.X, z.Max.Y >= or.Max.Y, z.Min.X <= or.Min.X},
		Farbe: s.D.Leinwand(),
	}
}

// RandZuschnitt ist der Zuschnitt mit dem Rand r je Seite; eine nicht freie Seite bleibt, wie sie ist.
func (s *Sitzung) RandZuschnitt(r [Seiten]int) image.Rectangle {
	jetzt := s.RandJetzt()
	o := image.Rectangle{Max: s.D.OriginalGroesse()}
	z := s.D.Zuschnitt()
	if jetzt.Frei[SeiteOben] {
		z.Min.Y = o.Min.Y - r[SeiteOben]
	}
	if jetzt.Frei[SeiteRechts] {
		z.Max.X = o.Max.X + r[SeiteRechts]
	}
	if jetzt.Frei[SeiteUnten] {
		z.Max.Y = o.Max.Y + r[SeiteUnten]
	}
	if jetzt.Frei[SeiteLinks] {
		z.Min.X = o.Min.X - r[SeiteLinks]
	}
	return z
}

// RandGroesse ist die Größe der Ansicht mit dem Rand r: Außerhalb des Originals ist die Abbildung eine Verschiebung,
// jede Seite ändert die Größe um ihren Unterschied.
func (s *Sitzung) RandGroesse(r [Seiten]int) image.Point {
	jetzt, g := s.RandJetzt(), s.D.Groesse()
	for i := range Seiten {
		if !jetzt.Frei[i] {
			continue
		}
		d := r[i] - jetzt.Breite[i]
		if i == SeiteOben || i == SeiteUnten {
			g.Y += d
		} else {
			g.X += d
		}
	}
	return g
}

// RandMoeglich meldet, ob der Rand r in die Grenzen der Ansicht passt (ADR-0059 Punkt 1); kein Wert darf negativ sein.
func (s *Sitzung) RandMoeglich(r [Seiten]int) bool {
	for _, v := range r {
		if v < 0 || v > document.MaxSeite {
			return false
		}
	}
	return s.D.PruefeZuschnitt(s.RandZuschnitt(r)) == nil
}

// KannRandSetzen meldet, ob der Dialog „Margin…“ geöffnet werden kann: kein Zug, kein Speichern, mindestens eine Seite
// frei.
func (s *Sitzung) KannRandSetzen() bool {
	if s.zug != keinZug || s.gesperrt() {
		return false
	}
	for _, f := range s.RandJetzt().Frei {
		if f {
			return true
		}
	}
	return false
}

// SetzeRand setzt den Rand je Seite und die Leinwandfarbe als einen Rückgängig-Schritt (document.SetzeRand). Liefert,
// ob sich etwas geändert hat; Beschriftungen, die ein kleinerer Rand verbirgt, meldet die Ansicht (F-1483).
func (s *Sitzung) SetzeRand(r [Seiten]int, c color.NRGBA) bool {
	s.RahmenUebernehmen() // ein offener Rahmen wird übernommen, nicht still verloren (ADR-0023 Nachtrag 24, Kritik K-3)
	if !s.KannRandSetzen() || !s.RandMoeglich(r) {
		return false
	}
	z := s.RandZuschnitt(r)
	if z == s.D.Zuschnitt() && c == s.D.Leinwand() {
		return false
	}
	ansicht := z != s.D.Zuschnitt()
	vor, verborgen := s.D.Stand(), s.vorAnsicht()
	if s.D.SetzeRand(z, c) != nil || s.D.Stand() == vor {
		return false
	}
	s.merkeAenderung(vor)
	if ansicht {
		s.ansichtGeaendert(verborgen)
	} else {
		s.bildAenderung++ // das Leinwandbild trägt die Farbe des Rands
	}
	return true
}
