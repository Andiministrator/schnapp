// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"
	"math"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Feineinstellung der Bildeffekte in der rechten Leiste (ADR-0060 Nachtrag 7): Abschnitt „Image effects“, solange
// Auswählen ohne gewähltes Objekt aktiv ist. Werte ändern sich als ein Rückgängig-Schritt, Ziehen an einem Regler, der
// Scheibe oder im Farbwähler ist ein Zug am Dokument. Effekte über dem Budget nimmt die Sitzung nicht an (Punkt 5).

// EffektWert benennt einen Regler des Abschnitts.
type EffektWert int

const (
	EffektWertRahmen EffektWert = iota // Breite des Rahmens
	EffektWertEcken                    // Radius der Ecken
	EffektWertLaenge                   // Länge des Schlagschattens
	EffektWertWeich                    // Weichheit des Schlagschattens
)

// Bereiche der Regler bei Faktor 1 (ADR-0060 Nachtrag 7 Punkt 2), mal Faktor des Originals; Länge und Weich wie beim
// Schatten der Ebenen (SchattenLaengeRegler, SchattenWeichRegler).
const (
	EffektRahmenRegler = 40
	EffektEckenRegler  = 80
)

// bildeffektModus meldet, ob die Leiste die Bildeffekte zeigt: Auswählen, nichts gewählt, keine Texteingabe.
func (s *Sitzung) bildeffektModus() bool {
	return s.Werkzeug == WerkzeugAuswahl && s.Auswahl == 0 && s.zug != zugText
}

// effektFaktor ist der Faktor des Originals, mit dem Voreinstellungen und Regler der Bildeffekte rechnen (wie
// SchalteBildeffekt).
func (s *Sitzung) effektFaktor() int { return document.KantenFaktor(s.D.OriginalGroesse()) }

// effektFeldAktiv liefert das Farbziel der Bildeffekte, auf das der Farbwähler wirkt: das zuletzt gewählte, solange
// sein Effekt an ist, sonst das andere, wenn es an ist. ok=false außerhalb des Abschnitts oder ohne gewähltes Ziel.
func (s *Sitzung) effektFeldAktiv() (Farbfeld, bool) {
	if s.effektFeld == FeldVordergrund || !s.bildeffektModus() {
		return 0, false
	}
	e := s.D.Bildeffekte()
	an := func(f Farbfeld) bool {
		if f == FeldRahmen {
			return e.Rahmen > 0
		}
		return e.Schatten.An
	}
	if an(s.effektFeld) {
		return s.effektFeld, true
	}
	anders := FeldRahmen
	if s.effektFeld == FeldRahmen {
		anders = FeldBildschatten
	}
	if an(anders) {
		return anders, true
	}
	return 0, false
}

// setzeEffektFeld macht f (FeldRahmen, FeldBildschatten) zum Ziel des Farbwählers; nur im Abschnitt und wenn der
// Effekt an ist, nicht während eines Farbzugs.
func (s *Sitzung) setzeEffektFeld(f Farbfeld) bool {
	if s.farbZug || !s.bildeffektModus() {
		return false
	}
	e := s.D.Bildeffekte()
	if f == FeldRahmen && e.Rahmen == 0 || f == FeldBildschatten && !e.Schatten.An {
		return false
	}
	if s.effektFeld != f || s.AktivesFeld() != f {
		s.hsvGemerkt = false
	}
	s.effektFeld = f
	return true
}

// mitEffektFarbe liefert e mit der Farbe c im Farbziel f. Die Deckkraft ist mindestens 1/255 (ADR-0060 Nachtrag 8
// Punkt 1): ganz durchsichtig schaltete der Schatten sich ab (norm) und verlöre seine Werte, ein durchsichtiger Rahmen
// vergrößerte das Bild unsichtbar (Nachtrag 7 Punkt 3, Kritik K-1, D-1).
func mitEffektFarbe(e document.Bildeffekte, f Farbfeld, c color.NRGBA) document.Bildeffekte {
	c.A = max(c.A, 1)
	if f == FeldRahmen {
		e.RahmenFarbe = c
	} else {
		e.Schatten.Farbe = c
	}
	return e
}

// effektePassen prüft den Wechsel zu e gegen das Budget (EffektePassen; ohne Prüfer passt alles): angenommen wird,
// was passt oder nicht teurer ist als der Stand vor einem laufenden Zug — über dem Budget lässt sich noch verkleinern
// (Kritik K-2), und im Zug zurück bis zum Stand davor (ADR-0060 Nachtrag 9 Punkt 2).
func (s *Sitzung) effektePassen(e document.Bildeffekte) bool {
	return s.EffektePassen == nil || s.EffektePassen(s.D.Groesse(), s.D.Skala(), s.D.BildeffekteOhneZug(), e)
}

// EffekteAbgelehnt meldet einmal, dass die letzte Änderung der Bildeffekte über dem Budget lag und nicht übernommen
// wurde (die Oberfläche sagt es in der Fußzeile).
func (s *Sitzung) EffekteAbgelehnt() bool {
	a := s.effekteAbgelehnt
	s.effekteAbgelehnt = false
	return a
}

// setzeEffekte setzt e als einen Rückgängig-Schritt. Liefert, ob sich das Dokument geändert hat.
func (s *Sitzung) setzeEffekte(e document.Bildeffekte) bool {
	if !s.KannBildeffekt() {
		return false
	}
	if !s.effektePassen(e) {
		s.effekteAbgelehnt = true
		return false
	}
	vor := s.D.Stand()
	if s.D.SetzeBildeffekte(e) != nil {
		return false
	}
	s.merkeAenderung(vor)
	return s.D.Stand() != vor
}

// EffektBereich ist das Ende des Reglers w (der Anfang ist EffektMin).
func (s *Sitzung) EffektBereich(w EffektWert) float64 {
	f := float64(s.effektFaktor())
	switch w {
	case EffektWertRahmen:
		return min(EffektRahmenRegler*f, document.MaxRahmen)
	case EffektWertEcken:
		return min(EffektEckenRegler*f, document.MaxEcken)
	case EffektWertLaenge:
		return min(SchattenLaengeRegler*f, document.MaxSchattenLaenge)
	}
	return min(SchattenWeichRegler*f, document.MaxSchattenWeich)
}

// EffektMin ist der kleinste Wert des Reglers w: Breite und Radius 1 (0 hieße aus, das schaltet das Kästchen),
// Länge und Weich 0.
func EffektMin(w EffektWert) float64 {
	if w == EffektWertRahmen || w == EffektWertEcken {
		return 1
	}
	return 0
}

// EffektWertVon ist der Wert des Reglers w in den aktuellen Effekten.
func (s *Sitzung) EffektWertVon(w EffektWert) float64 {
	e := s.D.Bildeffekte()
	switch w {
	case EffektWertRahmen:
		return float64(e.Rahmen)
	case EffektWertEcken:
		return float64(e.Ecken)
	case EffektWertLaenge:
		return e.Schatten.Laenge
	}
	return e.Schatten.Weich
}

// effektAn meldet, ob der Effekt hinter dem Regler w an ist (sonst wirkt der Regler nicht).
func (s *Sitzung) effektAn(w EffektWert) bool {
	e := s.D.Bildeffekte()
	switch w {
	case EffektWertRahmen:
		return e.Rahmen > 0
	case EffektWertEcken:
		return e.Ecken > 0
	}
	return e.Schatten.An
}

// mitEffektWert liefert e mit dem Wert v am Regler w, ganzzahlig gerundet und in den Grenzen des Reglers bzw. des
// Dokuments (größere Werte aus einer Datei bleiben, solange sie nicht wachsen).
func (s *Sitzung) mitEffektWert(e document.Bildeffekte, w EffektWert, v float64) document.Bildeffekte {
	v = math.Max(EffektMin(w), math.Round(v))
	switch w {
	case EffektWertRahmen:
		e.Rahmen = int(min(v, document.MaxRahmen))
	case EffektWertEcken:
		e.Ecken = int(min(v, document.MaxEcken))
	case EffektWertLaenge:
		e.Schatten.Laenge = min(v, document.MaxSchattenLaenge)
	default:
		e.Schatten.Weich = min(v, document.MaxSchattenWeich)
	}
	return e
}

// EffektStufe ändert den Wert am Regler w um einen ganzen Pixel in Richtung dir (− / + der Leiste) als einen
// Rückgängig-Schritt. Liefert, ob sich das Dokument geändert hat.
func (s *Sitzung) EffektStufe(w EffektWert, dir int) bool {
	if dir == 0 || !s.effektAn(w) {
		return false
	}
	return s.setzeEffekte(s.mitEffektWert(s.D.Bildeffekte(), w, math.Round(s.EffektWertVon(w))+float64(dir)))
}

// EffektRichtungStufe dreht die Richtung des Schlagschattens um einen Schritt (Pfeile an der Scheibe).
func (s *Sitzung) EffektRichtungStufe(dir int) bool {
	e := s.D.Bildeffekte()
	if !e.Schatten.An {
		return false
	}
	e.Schatten.Winkel = NaechsteSchattenRichtung(e.Schatten.Winkel, dir)
	return s.setzeEffekte(e)
}

// BeginneEffektZug beginnt das Ziehen an einem Regler oder der Scheibe der Bildeffekte: ein Zug am Dokument, beendet
// mit BeendeBreiteZug (ein Rückgängig-Schritt) oder BrecheBreiteZugAb (wie vorher).
func (s *Sitzung) BeginneEffektZug() bool {
	if s.Zieht() || !s.KannBildeffekt() || s.D.BeginneEffektZug() != nil {
		return false
	}
	s.merkeZugStil() // kein Werkzeug ist beteiligt; ein alter Merker darf beim Abbruch nichts herstellen
	s.breiteZug, s.breiteZugObj, s.breiteZugEffekt, s.schattenZugText = true, false, true, nil
	s.breiteZugVor = s.D.Stand()
	return true
}

// effektZugSetze setzt während eines Zugs über die Bildeffekte ihren Stand; über dem Budget bleibt der letzte passende
// (der Regler hält an, ADR-0060 Nachtrag 7 Punkt 5).
func (s *Sitzung) effektZugSetze(e document.Bildeffekte) {
	if !s.D.EffektZugLaeuft() {
		return
	}
	if !s.effektePassen(e) {
		s.effekteAbgelehnt = true
		return
	}
	_ = s.D.EffektZugSetze(e)
}

// EffektZiehe setzt im Zug den Regler w auf die Lage lage (0 bis 1 über die Breite des Reglers).
func (s *Sitzung) EffektZiehe(w EffektWert, lage float64) {
	if !s.breiteZugEffekt || !s.effektAn(w) {
		return
	}
	lo, hi := EffektMin(w), s.EffektBereich(w)
	v := lo + math.Max(0, math.Min(1, lage))*(hi-lo)
	s.effektZugSetze(s.mitEffektWert(s.D.Bildeffekte(), w, v))
}

// EffektRichtungZiehe setzt im Zug die Richtung des Schlagschattens zum Zeiger (dx, dy) von der Mitte der Scheibe
// (frei: ganze Grad, sonst 15°-Raster).
func (s *Sitzung) EffektRichtungZiehe(dx, dy float64, frei bool) {
	e := s.D.Bildeffekte()
	if !s.breiteZugEffekt || !e.Schatten.An {
		return
	}
	if w, ok := SchattenWinkelZu(dx, dy, frei); ok {
		e.Schatten.Winkel = w
		s.effektZugSetze(e)
	}
}

// EffektReglerLage ist die Lage (0 bis 1) des Werts am Regler w; Werte außerhalb stehen am Rand.
func (s *Sitzung) EffektReglerLage(w EffektWert) float64 {
	lo, hi := EffektMin(w), s.EffektBereich(w)
	if !(hi > lo) {
		return 0
	}
	return math.Max(0, math.Min(1, (s.EffektWertVon(w)-lo)/(hi-lo)))
}
