// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"

	"github.com/Andiministrator/schnapp/internal/document"
)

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
	Abschaltbar bool        // die Zeile hat ein Kästchen: es schaltet zwischen der Farbe und „keine“ (Punkt 3)
	Gesperrt    bool        // das Kästchen steht, lässt sich aber nicht schalten (letztes Sichtbares, Punkt 10 c)
	Teils       bool        // mehrere gewählt: bei einem Teil an, bei einem Teil aus (Kästchen halb, Punkt 6)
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
		if s.RandTraeger() { // mehrere verschiedener Art, einer trägt einen Rand (ADR-0021 Nachtrag 31)
			z = append(z, zeile(FeldRand, ZielRand, true))
		}
		if s.Fuellbar() {
			z = append(z, zeile(FeldFuellung, ZielFuellung, true))
		}
	case w == WerkzeugKasten || w == WerkzeugEllipse || w == WerkzeugVieleck:
		// Rand und Füllung nicht beide aus: das Kästchen des letzten sichtbaren ist gesperrt (ADR-0031 Nachtrag 17
		// Punkt 10 c, Q-6); aus lässt es sich immer wieder einschalten.
		rand, fl := zeile(FeldVordergrund, ZielRand, true), zeile(FeldFuellung, ZielFuellung, true)
		rand.Gesperrt = rand.An && !fl.An
		fl.Gesperrt = fl.An && !rand.An
		z = append(z, rand, fl)
	case w == WerkzeugTextmarker:
		z = append(z, zeile(FeldVordergrund, ZielFuellung, false))
	case w == WerkzeugPfeil || w == WerkzeugLinie || w == WerkzeugFreihand || w == WerkzeugNummer: // Füllung · Rand (ADR-0021 Nachtrag 31)
		z = append(z, zeile(FeldVordergrund, ZielFuellung, false))
		if s.RandTraeger() {
			z = append(z, zeile(FeldRand, ZielRand, true))
		}
	case w == WerkzeugText || w == WerkzeugSprechblase: // Schrift · Rand · Füllung
		z = append(z, zeile(FeldVordergrund, ZielSchrift, false))
		if s.RandTraeger() {
			z = append(z, zeile(FeldRand, ZielRand, true))
		}
		z = append(z, zeile(FeldFuellung, ZielFuellung, true))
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
	return s.mitTeils(z)
}

// mitTeils setzt bei mehreren gewählten Teils je Zeile: ein Teil der Träger hat die Farbe (bzw. den Schatten) an, ein
// Teil aus (ADR-0031 Nachtrag 17 Punkt 6, Kritik #428 K-2). Über alle Träger gerechnet, nicht über die zweite Farbe:
// zwei deckende verschiedene Füllungen neben einer ausgeschalteten wären sonst „nicht teils“.
func (s *Sitzung) mitTeils(z []FarbZeile) []FarbZeile {
	if !s.stilMehrere() {
		return z
	}
	os := s.gewaehlteObjekte()
	for i := range z {
		if !z[i].Abschaltbar {
			continue
		}
		if z[i].Feld == FeldSchatten {
			an, aus := false, false
			for _, o := range os {
				if istSpotlight(o) { // trägt keinen Schatten (ADR-0053 Nachtrag 1)
					continue
				}
				if o.Ebenenwerte().Schatten.An {
					an = true
				} else {
					aus = true
				}
			}
			z[i].Teils = an && aus
			continue
		}
		an, aus := false, false
		for _, o := range os {
			c, ok := objektFarbe(o, z[i].Feld)
			if !ok {
				continue
			}
			if c.A > 0 {
				an = true
			} else {
				aus = true
			}
		}
		z[i].Teils = an && aus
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
	if !gefunden || !z.Abschaltbar || z.Gesperrt {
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
	if s.stilMehrere() { // je Objekt nur die Deckkraft, der Farbton jedes Objekts bleibt (Q-1, wie „Keine“ seit F-948)
		aus := z.An
		alpha := func(c color.NRGBA) color.NRGBA {

			if aus {
				c.A = 0
			} else if c.A == 0 {
				c.A = 255
			}
			return c
		}
		return s.setzeMehrere(func(o document.Objekt) (document.Objekt, bool) {
			c, ok := objektFarbe(o, f)
			if f == FeldRand && c == (color.NRGBA{}) { // ohne Rand: die gemerkte Farbe seines Werkzeugs (F-1348)
				w, _ := s.werkzeugVon(o)
				c = s.randStartFarbe(w)
			}
			return UmgefaerbtIn(o, f, alpha(c)), ok
		}, func(w Werkzeug) {
			s.aendereStil(w, func(st *Stil) {
				switch f {
				case FeldFuellung:
					st.Fuellung = alpha(st.Fuellung)
				case FeldRand:
					st.Rand.Farbe = alpha(st.Rand.Farbe)
				default:
					st.Farbe = alpha(st.Farbe)
				}
			})
		})
	}
	if s.farbAlpha == nil {
		s.farbAlpha = map[farbAlphaSchluessel]uint8{}
	}
	key := farbAlphaSchluessel{s.zielWerkzeug(), f}
	c := z.Farbe
	if f == FeldRand && c == (color.NRGBA{}) {
		// Ein Objekt ohne Rand (Nullwert) nimmt beim Einschalten die gemerkte Farbe des Werkzeugs, zuerst Weiß
		// (ADR-0021 Nachtrag 31 Punkt 7), nicht Schwarz.
		c = s.randStartFarbe(s.zielWerkzeug())
	}
	if z.An {
		s.farbAlpha[key], c.A = c.A, 0
	} else {
		c.A = 255 // ohne Merker deckend (Q-5)
		if a, ok := s.farbAlpha[key]; ok && a > 0 {
			c.A = a
		}
		delete(s.farbAlpha, key) // der Merker gilt einmal: danach zählt die Farbe, die das Ziel zuletzt hatte (Q-5)
	}
	// Das aktive Feld des Wählers bleibt samt gemerktem Farbton und Farbziel der Bildeffekte (Q-4).
	vorher, vorherSchatten, vorherEffekt, hsv, gemerkt := s.feld, s.feldSchattenID, s.effektFeld, s.hsv, s.hsvGemerkt
	if !s.SetzeFeld(f) {
		return false
	}
	alt := s.Farbe(f)
	s.SetzeFarbe(c)
	geaendert := s.Farbe(f) != alt // auch ohne Objekt (Stil) und in der Texteingabe (Q-3)
	s.feld, s.feldSchattenID, s.effektFeld, s.hsv, s.hsvGemerkt = vorher, vorherSchatten, vorherEffekt, hsv, gemerkt
	return geaendert
}
