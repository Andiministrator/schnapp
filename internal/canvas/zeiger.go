// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import "github.com/Andiministrator/schnapp/internal/document"

// ZeigerArt ist die Form des Mauszeigers über der Leinwand (Karte #323, ADR-0021 Nachtrag 18). Die Oberfläche bildet
// sie auf die Zeiger des Systems ab; die Entscheidung fällt hier, ohne Gio, nach denselben Regeln wie Druecken.
type ZeigerArt int

const (
	ZeigerStandard    ZeigerArt = iota // Pfeil
	ZeigerFadenkreuz                   // Zeichenwerkzeuge, Pipette, Bereich für Text aus dem Bild
	ZeigerText                         // Text, Sprechblase
	ZeigerVerschieben                  // über einem greifbaren Objekt bzw. beim Verschieben (vier Pfeile)
	ZeigerGreifen                      // über einem Punktgriff: Pfeilende, Bogen, Spitze der Sprechblase
	ZeigerGreifend                     // Ansicht wird gezogen
	ZeigerNWSO                         // Größe ändern, Diagonale links oben – rechts unten
	ZeigerNOSW                         // Größe ändern, Diagonale rechts oben – links unten
	ZeigerNS                           // Größe ändern, senkrecht
	ZeigerOW                           // Größe ändern, waagerecht
	ZeigerDrehen                       // Drehgriff (ADR-0062 Punkt 5)
)

// griffZeiger ist der Zeiger zu einem Griff: Ecken und Kanten zeigen die Richtung, in der sie die Größe ändern,
// Punktgriffe die greifende Hand.
func griffZeiger(a GriffArt) ZeigerArt {
	switch a {
	case GriffNW, GriffSO, GriffQuelleNW, GriffQuelleSO, GriffZielNW, GriffZielSO:
		return ZeigerNWSO
	case GriffNO, GriffSW, GriffQuelleNO, GriffQuelleSW, GriffZielNO, GriffZielSW:
		return ZeigerNOSW
	case GriffN, GriffS:
		return ZeigerNS
	case GriffO, GriffW:
		return ZeigerOW
	case GriffAnfang, GriffEnde, GriffBogen, GriffSpitze:
		return ZeigerGreifen
	}
	if _, ok := EckeVon(a); ok { // Ecke eines Vielecks (ADR-0065 Punkt 4)
		return ZeigerGreifen
	}
	return ZeigerStandard
}

// werkzeugZeiger ist der Zeiger des Werkzeugs, wo kein Griff und kein Objekt etwas anderes sagen.
func (s *Sitzung) werkzeugZeiger() ZeigerArt {
	switch s.Werkzeug {
	case WerkzeugAuswahl:
		return ZeigerStandard
	case WerkzeugText, WerkzeugSprechblase:
		return ZeigerText
	}
	return ZeigerFadenkreuz
}

// Zeiger liefert die Form des Zeigers am Fensterpunkt p (nil: kein Zeiger über der Leinwand). Ein laufender Zug
// behält seine Form, auch wenn der Zeiger dabei den Griff verlässt.
func (s *Sitzung) Zeiger(p *document.Punkt) ZeigerArt {
	switch {
	case s.leertaste && p != nil && !s.pan && !s.gesperrt() && !s.tb.zieht && s.zug == keinZug:
		// Leertaste gehalten: ein Druck verschiebt die Ansicht, vor Pipette und Werkzeug (ADR-0039 Nachtrag 1); beim
		// Ziehen selbst greift die Hand unten (zugAnsicht).
		return ZeigerGreifen
	case s.pipette || s.TextBereichLaeuft():
		return ZeigerFadenkreuz
	case s.gesperrt():
		return s.werkzeugZeiger() // Speichern oder Laden: Griffe und Objekte reagieren nicht (Kritik K-5)
	case s.pan && s.bewegt, s.zug == zugAnsicht && s.bewegt:
		return ZeigerGreifend
	case s.zug == zugAnsicht && s.leertaste: // gedrückt, noch unter der Ziehschwelle
		return ZeigerGreifen
	case s.zug == zugGriff:
		return drehZeiger(s.griff, document.WinkelVon(s.startObj)) // dreht mit dem Objekt (ADR-0062 Punkt 5)
	case s.zug == zugZuschnitt:
		return griffZeiger(s.griff)
	case s.zug == zugDrehen:
		return ZeigerDrehen
	case s.zug == zugBereich && s.ber.art == bereichGriffZug: // Werkzeug Bereich (ADR-0063)
		return griffZeiger(s.ber.griff)
	case s.zug == zugBereich && s.ber.art == bereichVerschieben:
		return ZeigerVerschieben
	case s.zug == zugObjekt, s.zug == zugMehrere: // auch beim Ziehen mehrerer gewählter (F-898)
		return ZeigerVerschieben
	case s.zug != keinZug, p == nil:
		return s.werkzeugZeiger()
	}
	q := s.original(*p)
	if s.drehgriffTrifft(*p) {
		return ZeigerDrehen
	}
	if sel, ok := s.D.Objekt(s.Auswahl); ok && !ohneGriffe(s.Werkzeug) && sel.Ebenenwerte().Bearbeitbar() {
		if art, ok := griffTrefferIn(s.D, sel, q, s.toleranz()); ok {
			return drehZeiger(art, document.WinkelVon(sel))
		}
	}
	if s.Werkzeug == WerkzeugZuschneiden {
		if art, ok := s.zuschnittGriff(*p); ok {
			return griffZeiger(art)
		}
	}
	if s.Werkzeug == WerkzeugBereich {
		if z, ok := s.bereichZeiger(*p); ok {
			return z
		}
	}
	if s.Werkzeug != WerkzeugAuswahl {
		return s.werkzeugZeiger()
	}
	if _, ok := s.treffer(q); ok {
		return ZeigerVerschieben
	}
	return ZeigerStandard
}
