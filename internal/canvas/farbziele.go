// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import "image/color"

// Zeilen des kompakten Farbabschnitts (ADR-0031 Nachtrag 17): je Farbziel, das das Werkzeug bzw. das gewählte Objekt
// setzen kann, eine Zeile mit Kästchen, Name und Farbfeld. Benannt nach der Regel „Rand = Umrandung, Füllung = Fläche
// innen“ (Punkt 2), dazu das Zeichen selbst bei Text und Stempel.

// FarbzielName ist der Name einer Zeile.
type FarbzielName int

const (
	ZielRand       FarbzielName = iota // Umrandung (Rechteck, Ellipse, Lupe, Spotlight)
	ZielFuellung                       // Fläche innen; bei Pfeil, Freihand, Textmarker und Nummer das Objekt selbst
	ZielSchrift                        // Buchstaben von Text und Sprechblase
	ZielZeichen                        // Symbol des Stempels
	ZielAbdunklung                     // Fläche außerhalb eines Spotlights
	ZielSchatten                       // Schatten der Ebene bzw. der Bildeffekte
	ZielRahmen                         // Rahmen der Bildeffekte
	ZielFarbe                          // mehrere gewählte verschiedener Art: die gemeinsame Farbe
)

// FarbZeile ist eine Zeile des Farbabschnitts.
type FarbZeile struct {
	Feld        Farbfeld
	Name        FarbzielName
	Abschaltbar bool        // das Kästchen schaltet zwischen der Farbe und „keine“ (Punkt 3)
	An          bool        // Kästchen an: die Farbe ist sichtbar (Deckkraft > 0) bzw. der Schatten/Effekt an
	Farbe       color.NRGBA // Farbe des Felds (auch aus: der Farbton bleibt, nur die Deckkraft ist 0)
}

// FarbZeilen liefert die Zeilen des Farbabschnitts in ihrer Reihenfolge; leer, wenn es keine Farbe gibt.
func (s *Sitzung) FarbZeilen() []FarbZeile {
	if s.bildeffektModus() { // Bildeffekte: Rahmen und Schatten um das ganze Bild (ADR-0060 Nachtrag 7)
		e := s.D.Bildeffekte()
		return []FarbZeile{
			{Feld: FeldRahmen, Name: ZielRahmen, Abschaltbar: true, An: s.BildeffektAn(EffektRahmen), Farbe: e.RahmenFarbe},
			{Feld: FeldBildschatten, Name: ZielSchatten, Abschaltbar: true, An: s.BildeffektAn(EffektSchatten), Farbe: e.Schatten.Farbe},
		}
	}
	if !s.Seitenleiste().Farbe {
		return nil
	}
	zeile := func(f Farbfeld, n FarbzielName, abschaltbar bool) FarbZeile {
		c := s.Farbe(f)
		return FarbZeile{Feld: f, Name: n, Abschaltbar: abschaltbar, An: c.A > 0, Farbe: c}
	}
	var z []FarbZeile
	w, art := s.FarbzielArt()
	switch {
	case !art:
		z = append(z, zeile(FeldVordergrund, ZielFarbe, false))
		if s.Fuellbar() {
			z = append(z, zeile(FeldFuellung, ZielFuellung, true))
		}
	case w == WerkzeugKasten || w == WerkzeugEllipse:
		z = append(z, zeile(FeldVordergrund, ZielRand, true), zeile(FeldFuellung, ZielFuellung, true))
	case w == WerkzeugPfeil || w == WerkzeugFreihand || w == WerkzeugTextmarker || w == WerkzeugNummer:
		z = append(z, zeile(FeldVordergrund, ZielFuellung, false))
	case w == WerkzeugText || w == WerkzeugSprechblase:
		z = append(z, zeile(FeldVordergrund, ZielSchrift, false), zeile(FeldFuellung, ZielFuellung, true))
	case w == WerkzeugStempel:
		z = append(z, zeile(FeldVordergrund, ZielZeichen, false), zeile(FeldFuellung, ZielFuellung, true))
	case w == WerkzeugLupe:
		z = append(z, zeile(FeldVordergrund, ZielRand, false))
	case w == WerkzeugSpotlight: // kein Schatten (ADR-0053 Nachtrag 1)
		return []FarbZeile{zeile(FeldVordergrund, ZielRand, true), zeile(FeldFuellung, ZielAbdunklung, true)}
	default:
		z = append(z, zeile(FeldVordergrund, ZielFarbe, false))
	}
	if !s.Seitenleiste().OhneSchatten {
		sch := s.Schatten()
		z = append(z, FarbZeile{Feld: FeldSchatten, Name: ZielSchatten, Abschaltbar: true, An: sch.An, Farbe: s.Farbe(FeldSchatten)})
	}
	return z
}

// farbAlphaSchluessel ist Werkzeug und Feld, deren Deckkraft vor dem Ausschalten gemerkt wird.
type farbAlphaSchluessel struct {
	w Werkzeug
	f Farbfeld
}

// SchalteFarbziel schaltet das Kästchen der Zeile mit dem Feld f (ADR-0031 Nachtrag 17 Punkt 3): eine Farbe zwischen
// sichtbar und „keine“ (die Deckkraft vor dem Ausschalten wird je Werkzeug und Feld gemerkt, sonst deckend), den
// Schatten bzw. einen Bildeffekt an und aus. Das aktive Feld des Farbwählers bleibt. Ein Rückgängig-Schritt, in der
// Texteingabe Teil der Eingabe. Liefert, ob sich etwas geändert hat.
func (s *Sitzung) SchalteFarbziel(f Farbfeld) bool {
	if s.Zieht() || s.gesperrt() {
		return false
	}
	var z FarbZeile
	gefunden := false
	for _, x := range s.FarbZeilen() {
		if x.Feld == f {
			z, gefunden = x, true
		}
	}
	if !gefunden || !z.Abschaltbar {
		return false
	}
	switch f {
	case FeldSchatten:
		return s.SchalteSchatten()
	case FeldRahmen:
		_, ok := s.SchalteBildeffekt(EffektRahmen)
		return ok
	case FeldBildschatten:
		_, ok := s.SchalteBildeffekt(EffektSchatten)
		return ok
	}
	if s.farbAlpha == nil {
		s.farbAlpha = map[farbAlphaSchluessel]uint8{}
	}
	key := farbAlphaSchluessel{s.zielWerkzeug(), f}
	c := z.Farbe
	if z.An {
		s.farbAlpha[key], c.A = c.A, 0
	} else {
		c.A = 255
		if a, ok := s.farbAlpha[key]; ok && a > 0 {
			c.A = a
		}
	}
	vorher, vorherSchatten := s.feld, s.feldSchattenID
	if !s.SetzeFeld(f) {
		return false
	}
	ok := s.SetzeFarbe(c)
	s.feld, s.feldSchattenID = vorher, vorherSchatten
	return ok
}
