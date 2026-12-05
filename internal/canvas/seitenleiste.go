// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"slices"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Inhalt der rechten Leiste ohne Gio (ADR-0031 Punkt 3, Nachtrag 3): Die Oberfläche setzt die Texte, hier steht nur,
// was die Leiste zeigt.

// SeitenHinweis ist ein Hinweis unter den Eigenschaften (Nebentext), ohne Text: Die Oberfläche übersetzt ihn.
type SeitenHinweis int

const (
	SeitenHinweisKeiner     SeitenHinweis = iota
	SeitenHinweisNichts                   // Auswählen ohne gewähltes Objekt: nichts ausgewählt
	SeitenHinweisEndgueltig               // Schwärzen, Verpixeln: Pixel werden beim Speichern endgültig überschrieben
	SeitenHinweisOriginal                 // Zuschneiden, Stauchen: das Weggenommene bleibt in der Arbeitsdatei
	SeitenHinweisKeineNaht                // Stauchen ohne Naht: die Kantenform wirkt erst mit einer Naht
	SeitenHinweisWeich                    // Weichzeichnen: endgültig, aber nicht sicher; für Geheimes Schwärzen (ADR-0058)
)

// SeitenInhalt beschreibt die rechte Leiste.
type SeitenInhalt struct {
	// Auswahl: Der Kopf nennt das gewählte Objekt („Auswahl: Pfeil“), sonst das Werkzeug („Werkzeug: Text“). Werkzeug
	// ist dann das Werkzeug, das diese Art Objekt zeichnet; sein Name ist der Name der Art.
	Auswahl        bool
	Werkzeug       Werkzeug
	Farbe          bool // Abschnitt Farbe: Werkzeug oder Objekt hat eine Farbe
	OhneSchatten   bool // keine Zeile Schatten der Ebenen: Spotlights (ADR-0053 Nachtrag 1) und Bildeffekte (deren Schlagschatten hat eine eigene Zeile, ADR-0031 Nachtrag 17 Punkt 12)
	Strich         bool // Strichstärke wählbar (Pfeil, Kasten; ADR-0021 Nachtrag 7)
	Text           bool // Schrift, Größe, Stil und Ausrichtung wählbar (Text; ADR-0021 Nachtrag 10)
	Kante          bool // Kantenform wählbar (Stauchen)
	KanteAn        bool // die Knöpfe der Kantenform wirken (KannKanteWechseln)
	Spitze         bool // Schalter „Spitze“ (gewählter Text oder Sprechblase, ADR-0021 Nachtrag 13 Punkt 6)
	FesteBreite    bool // Kästchen „Fixed width“ (gewählter Text oder Sprechblase, ADR-0021 Nachtrag 30 Punkt 5)
	Vergroesserung bool // Vergrößerung wählbar (gewählte Lupe, ADR-0033 Punkt 8)
	Pfeilform      bool // Spitzenart und Enden wählbar (Werkzeug oder gewählter Pfeil, ADR-0021 Nachtrag 19)
	Freihand       bool // Kästchen „Freehand“ (Werkzeug Textmarker, auch mit gewähltem Textmarker, ADR-0049 Punkt 5)
	Lupenform      bool // Form der Lupe wählbar (Werkzeug oder gewählte Lupe, ADR-0050 Punkt 9)
	Blasenform     bool // Form der Sprechblase wählbar (Werkzeug Sprechblase oder gewählter Text mit Spitze, ADR-0051)
	Stempel        bool // Zeichen und Größe des Stempels (Werkzeug Stempel oder gewählter Stempel, ADR-0052)
	// Bildeffekte: Abschnitt „Image effects“ (Auswählen ohne Auswahl, ADR-0060 Nachtrag 7 Punkt 1). Farbe steht dann
	// immer (die Zeilen Rahmen und Schatten im Kopf der Farbe schalten die Effekte, ADR-0031 Nachtrag 17 Teil c);
	// EffektFarbe heißt, dass ein Farbziel der Bildeffekte gewählt ist — nur dann wirkt der Farbwähler.
	Bildeffekte, EffektFarbe bool
	// Anzahl ist die Zahl der gewählten Objekte, wenn mehrere gewählt sind (sonst 0): Der Kopf nennt sie, und die
	// Abschnitte sind die aller gewählten Arten (ADR-0039 Nachtrag 4 Punkt 4); Werkzeug ist das der Hauptauswahl.
	Anzahl  int
	Hinweis SeitenHinweis
	// Kästchen „More options“ (ADR-0031 Nachtrag 18, Karte #371): MehrOptionen zeigt es (das Werkzeug hat seltene
	// Einstellungen), Mehr ist sein Zustand. Strichart, KopfAnfang und TextSelten (Unterstrichen, Durchgestrichen,
	// Ausrichtung) sind die seltenen Zeilen; ist Mehr aus, sind sie, FesteBreite und die Form der Lupe aus.
	MehrOptionen, Mehr                bool
	Strichart, KopfAnfang, TextSelten bool
	// Drehung: Feld „Rotation“ mit ↺ ↻ und 0° (ADR-0062 Punkt 5): ein gewähltes Objekt dreht, mit Winkel oder über
	// seine Punkte (bei mehreren gewählten eines davon; Nachtrag 11). DrehungAn: Feld und Knöpfe wirken (bearbeitbar,
	// nichts läuft; Teil b, Nachtrag 4).
	Drehung, DrehungAn bool
	// Bereich: Abschnitt „Area“ mit Form und Handlungen (Werkzeug Bereich, ADR-0063 Punkt 3).
	Bereich bool
	// Ausschnitt: Das gewählte Objekt ist ein Ausschnitt (Lupe ohne Linie und Rahmen, Strich 0; ADR-0063 Nachtrag 7);
	// der Kopf nennt ihn so statt „Magnifier“ (F-1452).
	Ausschnitt bool
}

// objektWerkzeug ist das Werkzeug, das o zeichnet (false: keines, etwa eine unbekannte Art).
func objektWerkzeug(o document.Objekt) (Werkzeug, bool) {
	switch v := o.(type) {
	case document.Pfeil:
		if v.Multipliziert() { // ein multiplizierender Pfeil ist ein Textmarker (ADR-0048 Punkt 2)
			return WerkzeugTextmarker, true
		}
		if istLinie(v) { // ein Pfeil ohne Spitzen ist eine Linie (ADR-0031 Nachtrag 20 Punkt 3)
			return WerkzeugLinie, true
		}
		return WerkzeugPfeil, true
	case document.Freihand:
		if v.Multipliziert() { // freier Textmarker (ADR-0049 Punkt 5)
			return WerkzeugTextmarker, true
		}
		return WerkzeugFreihand, true
	case document.Kasten:
		if v.Aussen { // ein Kasten mit Füllung außen ist ein Spotlight (ADR-0053 Punkt 1)
			return WerkzeugSpotlight, true
		}
		if v.Form == document.FormEllipse {
			return WerkzeugEllipse, true
		}
		return WerkzeugKasten, true
	case document.Text:
		if v.Spitze != nil { // ein Text mit Spitze ist eine Sprechblase (ADR-0021 Nachtrag 13)
			return WerkzeugSprechblase, true
		}
		return WerkzeugText, true
	case document.Nummer:
		return WerkzeugNummer, true
	case document.Lupe:
		return WerkzeugLupe, true
	case document.Vieleck: // ADR-0065
		return WerkzeugVieleck, true
	case document.Stempel:
		return WerkzeugStempel, true
	}
	return WerkzeugAuswahl, false
}

// istFlaeche meldet, ob o eine Freihand-Fläche ist (Abdeckung eines Lassos, ADR-0063 Nachtrag 4): gefüllt in der Farbe
// des Strichs, ohne Strich — Strichstärke, Strichart und „More options“ wirken dort nicht (F-1416, Nachtrag 7).
func istFlaeche(o document.Objekt) bool {
	f, ok := o.(document.Freihand)
	return ok && f.Flaeche
}

// istAusschnitt meldet, ob o ein Ausschnitt ist: eine Lupe ohne Linie und Rahmen (Strich 0, ADR-0063 Nachtrag 7).
// Bekommt sie eine Strichbreite, ist sie wieder eine Lupe.
func istAusschnitt(o document.Objekt) bool {
	l, ok := o.(document.Lupe)
	return ok && l.Strich.Breite == 0
}

// istLinie meldet, ob p eine Linie ist: ohne Spitze an beiden Enden (ADR-0031 Nachtrag 20 Punkt 3). Das Format kennt
// keine eigene Art; die Linie ist der Pfeil, den ADR-0021 Nachtrag 20 schon „beide keine“ nennt.
func istLinie(p document.Pfeil) bool {
	return p.Ende == document.KopfKeine && p.KopfAnfang() == document.KopfKeine
}

// werkzeugVon ist das Werkzeug, dessen Stil und Leiste für o gelten: objektWerkzeug, nur gilt ein Pfeil ohne Spitzen bei
// aktivem Werkzeug Pfeil als Pfeil (ADR-0031 Nachtrag 21 Punkt 1, F-1432). Sonst landeten Breite und Farbe des Werkzeugs
// Pfeil mit „keine/keine“ (Leiste, ältere tools.ini) im Stil der Linie, und eine Spitze am eben gezeichneten Objekt kehrte
// nicht ins Werkzeug zurück.
func (s *Sitzung) werkzeugVon(o document.Objekt) (Werkzeug, bool) {
	w, ok := objektWerkzeug(o)
	if ok && w == WerkzeugLinie && s.Werkzeug == WerkzeugPfeil {
		return WerkzeugPfeil, true
	}
	return w, ok
}

// pfeilWerkzeug meldet, ob w Pfeile anlegt, deren Spitzen die Leiste zeigt (Pfeil; die Linie nur als gewähltes Objekt,
// ADR-0031 Nachtrag 20 Punkt 3).
func pfeilWerkzeug(w Werkzeug) bool { return w == WerkzeugPfeil || w == WerkzeugLinie }

// farbWerkzeug meldet, ob ein Werkzeug eine Beschriftungsfarbe verwendet.
func farbWerkzeug(w Werkzeug) bool {
	return w == WerkzeugPfeil || w == WerkzeugLinie || w == WerkzeugKasten || w == WerkzeugText || w == WerkzeugNummer || w == WerkzeugLupe ||
		w == WerkzeugSprechblase || w == WerkzeugEllipse || w == WerkzeugTextmarker || w == WerkzeugFreihand ||
		w == WerkzeugStempel || w == WerkzeugSpotlight || w == WerkzeugVieleck
}

// textWerkzeug meldet, ob w Text setzt (Text, Sprechblase): Schrift, Größe, Stil und Ausrichtung gelten dafür.
func textWerkzeug(w Werkzeug) bool { return w == WerkzeugText || w == WerkzeugSprechblase }

// strichWerkzeug meldet, ob ein Werkzeug einen Strich zeichnet (Pfeil, Kasten, Ellipse, Lupe, Textmarker).
func strichWerkzeug(w Werkzeug) bool {
	return w == WerkzeugPfeil || w == WerkzeugLinie || w == WerkzeugKasten || w == WerkzeugEllipse || w == WerkzeugLupe ||
		w == WerkzeugTextmarker || w == WerkzeugFreihand || w == WerkzeugSpotlight || w == WerkzeugVieleck
}

// formWerkzeug meldet, ob die Leiste für w den Abschnitt „Shape“ der Lupe zeigt (Lupe, Spotlight; ADR-0053 Punkt 7).
func formWerkzeug(w Werkzeug) bool { return w == WerkzeugLupe || w == WerkzeugSpotlight }

// Seitenleiste liefert den Inhalt der rechten Leiste. Ein gewähltes Objekt geht dem Werkzeug vor: Seine Farbe ändert
// die Farbwahl (SetzeFarbe färbt es um). Ohne Objekt zeigt Auswählen keine Farbe, denn sie wirkte auf nichts.
func (s *Sitzung) Seitenleiste() SeitenInhalt {
	i := s.seitenleisteRoh()
	i.Strichart, i.KopfAnfang, i.TextSelten = i.Strich, i.Pfeilform, i.Text
	if i.Auswahl {
		i.Drehung = s.DrehungZeigen()
		i.DrehungAn = s.KannDrehungSetzen()
	}
	ws, spotlight := s.mehrWerkzeuge(i)
	i.MehrOptionen = len(ws) > 0
	for _, w := range ws {
		i.Mehr = i.Mehr || s.stilVon(w).MehrOptionen
	}
	if i.MehrOptionen && !i.Mehr {
		i.Strichart, i.KopfAnfang, i.TextSelten, i.FesteBreite = false, false, false, false
		if !spotlight { // beim Spotlight ist die Form die Sache selbst (ADR-0053 Punkt 7)
			i.Lupenform = false
		}
	}
	return i
}

// mehrWerkzeuge sind die Werkzeuge, deren Zustand „More options“ die Leiste zeigt (Kritik 03.12. K-7): das der
// Einstellungen bzw. des gewählten Objekts, bei mehreren gewählten die aller gewählten Arten mit seltenen Einstellungen
// (Strich oder Text). spotlight meldet, ob ein Spotlight dabei ist.
func (s *Sitzung) mehrWerkzeuge(i SeitenInhalt) (ws []Werkzeug, spotlight bool) {
	nimm := func(w Werkzeug, flaeche bool) {
		spotlight = spotlight || w == WerkzeugSpotlight
		if (strichWerkzeug(w) && !flaeche || textWerkzeug(w)) && !slices.Contains(ws, paarSchluessel(w)) {
			ws = append(ws, paarSchluessel(w))
		}
	}
	if i.Auswahl && s.stilMehrere() {
		for _, g := range s.gewaehlteObjekte() {
			if w, ok := s.werkzeugVon(g); ok {
				nimm(w, istFlaeche(g))
			}
		}
		return ws, spotlight
	}
	o, _ := s.D.Objekt(s.Auswahl)
	nimm(i.Werkzeug, i.Auswahl && istFlaeche(o))
	return ws, spotlight
}

// SchalteMehrOptionen schaltet das Kästchen „More options“ der Werkzeuge, deren Einstellungen die Leiste zeigt (bei
// einer Auswahl die der Objekte); gemerkt im Stil der Werkzeuge (tools.ini), kein Rückgängig-Schritt.
func (s *Sitzung) SchalteMehrOptionen() {
	i := s.Seitenleiste()
	if !i.MehrOptionen {
		return
	}
	ws, _ := s.mehrWerkzeuge(s.seitenleisteRoh())
	for _, w := range ws {
		s.aendereStil(w, func(z *Stil) { z.MehrOptionen = !i.Mehr })
	}
}

// seitenleisteRoh ist der Inhalt der Leiste ohne die Regeln des Kästchens „More options“.
func (s *Sitzung) seitenleisteRoh() SeitenInhalt {
	if s.Auswahl != 0 {
		if o, ok := s.D.Objekt(s.Auswahl); ok {
			if w, ok := s.werkzeugVon(o); ok {
				i := SeitenInhalt{Auswahl: true, Werkzeug: w, Farbe: true,
					Strich: strichWerkzeug(w) && !istFlaeche(o), Text: textWerkzeug(w), Spitze: textWerkzeug(w), Vergroesserung: w == WerkzeugLupe,
					Pfeilform: pfeilWerkzeug(w), Lupenform: formWerkzeug(w),
					// Das Kästchen gehört dem Werkzeug Textmarker; es bleibt, solange ein Textmarker gewählt ist, also auch
					// nach einem Strich, der sich selbst wählt (F-1039).
					Freihand: s.Werkzeug == WerkzeugTextmarker && w == WerkzeugTextmarker}
				i.Blasenform = w == WerkzeugSprechblase
				i.FesteBreite = textWerkzeug(w)
				i.Stempel = w == WerkzeugStempel
				i.Ausschnitt = istAusschnitt(o)
				i.OhneSchatten = w == WerkzeugSpotlight
				if s.stilMehrere() { // Abschnitte aller gewählten Arten; Spitze und Vergrößerung bleiben der Hauptauswahl
					i.Anzahl = s.AnzahlGewaehlt()
					for _, g := range s.gewaehlteObjekte() {
						if gw, ok := s.werkzeugVon(g); ok {
							i.Strich = i.Strich || strichWerkzeug(gw) && !istFlaeche(g)
							i.Text = i.Text || textWerkzeug(gw)
							i.Pfeilform = i.Pfeilform || pfeilWerkzeug(gw)
							i.Lupenform = i.Lupenform || formWerkzeug(gw)
							i.Blasenform = i.Blasenform || gw == WerkzeugSprechblase
							i.Stempel = i.Stempel || gw == WerkzeugStempel
							i.OhneSchatten = i.OhneSchatten && gw == WerkzeugSpotlight
						}
					}
				}
				return i
			}
		}
	}
	i := SeitenInhalt{Werkzeug: s.Werkzeug, Farbe: farbWerkzeug(s.Werkzeug),
		Strich: strichWerkzeug(s.Werkzeug), Text: textWerkzeug(s.Werkzeug), Pfeilform: s.Werkzeug == WerkzeugPfeil,
		Freihand: s.Werkzeug == WerkzeugTextmarker, Lupenform: formWerkzeug(s.Werkzeug),
		Spitze:     s.spitzeWerkzeug(), // Text oder Sprechblase für neue Texte (ADR-0021 Nachtrag 30 Punkt 1)
		Blasenform: s.Werkzeug == WerkzeugSprechblase, Stempel: s.Werkzeug == WerkzeugStempel,
		OhneSchatten: s.Werkzeug == WerkzeugSpotlight}
	switch s.Werkzeug {
	case WerkzeugAuswahl:
		i.Hinweis = SeitenHinweisNichts
		if s.bildeffektModus() {
			_, i.EffektFarbe = s.effektFeldAktiv()
			i.Farbe = true
			i.Bildeffekte, i.OhneSchatten = true, true
		}
	case WerkzeugSchwaerzen, WerkzeugVerpixeln:
		i.Hinweis = SeitenHinweisEndgueltig
	case WerkzeugWeichzeichnen:
		i.Hinweis = SeitenHinweisWeich
	case WerkzeugBereich:
		i.Bereich = true
	case WerkzeugZuschneiden:
		i.Hinweis = SeitenHinweisOriginal
	case WerkzeugStauchen:
		i.Kante, i.KanteAn = true, s.KannKanteWechseln()
		i.Hinweis = SeitenHinweisOriginal
		if len(s.D.Naehte()) == 0 {
			i.Hinweis = SeitenHinweisKeineNaht
		}
	}
	return i
}
