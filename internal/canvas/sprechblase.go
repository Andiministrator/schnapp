// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import "github.com/Andiministrator/schnapp/internal/document"

// Werkzeug Sprechblase (ADR-0021 Nachtrag 13, Karte #194): ein Text mit Spitze. Aufziehen setzt die Spitze auf den
// Druckpunkt und den Text auf den Ort des Loslassens, danach läuft die Texteingabe wie beim Text-Werkzeug; ein Klick
// ohne Zug setzt den Text an die Klickstelle mit der Standard-Spitze. Farbpaar und Stil sind die des Text-Werkzeugs
// (paarSchluessel).

// SpitzeVersatz ist der Abstand der Standard-Spitze von der linken unteren Ecke des Schilds in Schriftgraden, nach
// links und nach unten (ADR-0021 Nachtrag 13 Punkt 5).
const SpitzeVersatz = 3.0

// paarSchluessel ist das Werkzeug, dessen Farbpaar w benutzt: die Sprechblase teilt das Paar „Text“ (ADR-0021
// Nachtrag 11 Punkt 2 und Nachtrag 13 Punkt 5).
func paarSchluessel(w Werkzeug) Werkzeug {
	if w == WerkzeugSprechblase {
		return WerkzeugText
	}
	return w
}

// neueBlase ist der Text einer neuen Sprechblase am Ort ort mit der Spitze spitze (Original), im Stil des Werkzeugs
// und noch ohne Inhalt.
func (s *Sitzung) neueBlase(spitze, ort document.Punkt) document.Text {
	t := document.Text{Ort: ort, Schriftgrad: s.Stil.Schriftgrad, Farbe: s.Stil.Farbe, Hintergrund: s.Stil.Fuellung}
	s.Stil.aufText(&t)
	t.Blasenform = s.Stil.Blasenform // nur Sprechblasen tragen eine Form (ADR-0051 Nachtrag 1, F-1074)
	t.Spitze = &spitze               // ein eigener Zeiger je Objekt: Objekte sind Werte, Rückgängig teilt keinen
	return t
}

// StandardSpitze ist die Spitze, die ein Klick (und der Schalter „Spitze“) für t setzt: SpitzeVersatz Schriftgrade
// links und unter der linken unteren Ecke des Schilds, auf das sichtbare Bild begrenzt (Original). Ergibt das nach dem
// Begrenzen kein Dreieck (das Schild sitzt in der Bildecke), kommt die nächste Ecke an die Reihe: rechts unten, links
// oben, rechts oben (F-634); geht keine, bleibt es bei der ersten. Gerechnet wird nach der Form von t (Rahmen des
// Körpers, bei der Gedankenblase Kreise statt Dreieck, ADR-0051 Nachtrag 3).
func (s *Sitzung) StandardSpitze(t document.Text) document.Punkt {
	g := t.Grenzen()
	v := SpitzeVersatz * t.Schriftgrad
	ecken := [4]document.Punkt{
		document.Pt(g.Min.X-v, g.Max.Y+v), document.Pt(g.Max.X+v, g.Max.Y+v),
		document.Pt(g.Min.X-v, g.Min.Y-v), document.Pt(g.Max.X+v, g.Min.Y-v),
	}
	var erste document.Punkt
	for i, p := range ecken {
		p = s.D.ZuOriginal(s.klemmeAnsicht(s.D.ZuAnsicht(p)))
		if i == 0 {
			erste = p
		}
		t.Spitze = &p
		if t.SpitzeGezeichnet() { // Dreieck oder Kreise der Gedankenblase (ADR-0051 Nachtrag 3)
			return p
		}
	}
	return erste
}

// beendeBlase beendet das Aufziehen einer Sprechblase: Der Text (bei einem Klick ohne Zug erst jetzt, an der
// Klickstelle mit der Standard-Spitze) bleibt im Zug des Dokuments, und die Texteingabe beginnt.
func (s *Sitzung) beendeBlase() {
	s.spitzeStandard = s.neuID == 0
	if s.neuID == 0 {
		t := document.Text{Ort: s.original(s.start), Schriftgrad: s.Stil.Schriftgrad, Farbe: s.Stil.Farbe,
			Hintergrund: s.Stil.Fuellung}
		s.Stil.aufText(&t)
		t.Blasenform = s.Stil.Blasenform // ADR-0051 Nachtrag 1; vor der Standard-Spitze, die nach der Form rechnet
		sp := s.StandardSpitze(t)
		t.Spitze = &sp
		id, err := s.D.BeginneNeuenZug(s.mitStilSchatten(t))
		if err != nil {
			return
		}
		s.neuID = id
	}
	s.zug, s.textID, s.textNeu = zugText, s.neuID, true
	s.waehleNur(s.neuID)
}

// spitzeText ist der Text, dessen Spitze der Schalter der rechten Leiste ändert: der in der Eingabe, sonst der
// gewählte (false: keiner, oder die Ebene ist gesperrt oder ausgeblendet).
func (s *Sitzung) spitzeText() (document.Text, bool) {
	o, ok := s.D.Objekt(s.stilObjektID())
	if !ok {
		return document.Text{}, false
	}
	t, ist := o.(document.Text)
	return t, ist && o.Ebenenwerte().Bearbeitbar()
}

// KannSpitze meldet, ob der Schalter „Spitze“ wirkt: Ein Text ist gewählt oder in der Eingabe, oder ohne ihn ist das
// Textwerkzeug gewählt (dann schaltet er zwischen Text und Sprechblase, ADR-0021 Nachtrag 30 Punkt 1).
func (s *Sitzung) KannSpitze() bool {
	_, ok := s.spitzeText()
	return (ok || s.spitzeWerkzeug()) && !s.Zieht() && !s.gesperrt()
}

// spitzeWerkzeug meldet, ob der Schalter „Spitze“ dem Werkzeug gilt: kein Text gewählt, Werkzeug Text oder Sprechblase.
func (s *Sitzung) spitzeWerkzeug() bool {
	_, ok := s.spitzeText()
	return !ok && s.Auswahl == 0 && (s.Werkzeug == WerkzeugText || s.Werkzeug == WerkzeugSprechblase)
}

// SpitzeAn meldet, ob der gewählte Text eine Spitze hat; ohne ihn, ob das Werkzeug Sprechblasen setzt.
func (s *Sitzung) SpitzeAn() bool {
	if s.spitzeWerkzeug() {
		return s.Werkzeug == WerkzeugSprechblase
	}
	t, ok := s.spitzeText()
	return ok && t.Spitze != nil
}

// SchalteSpitze schaltet die Spitze des gewählten Texts um: aus → Standard-Spitze, an → keine. Ein Rückgängig-Schritt;
// in der Texteingabe gehört es zur Eingabe. Liefert, ob sich das Dokument geändert hat.
func (s *Sitzung) SchalteSpitze() bool {
	if s.spitzeWerkzeug() && !s.Zieht() && !s.gesperrt() {
		// Ohne Text wählt der Schalter die Art neuer Texte (ADR-0021 Nachtrag 30 Punkt 1); das Dokument bleibt.
		if s.Werkzeug == WerkzeugSprechblase {
			s.SetzeWerkzeug(WerkzeugText)
		} else {
			s.SetzeWerkzeug(WerkzeugSprechblase)
		}
		return false
	}
	t, ok := s.spitzeText()
	if !ok || s.Zieht() || s.gesperrt() {
		return false
	}
	if t.Spitze == nil {
		// Die Form der Blase kommt aus dem Stil des Werkzeugs (ADR-0051 Nachtrag 1, F-1074), vor der Standard-Spitze,
		// die nach der Form rechnet (Körper und Kreise der Gedankenblase sind größer als das Schild).
		t.Blasenform = s.stilVon(WerkzeugSprechblase).Blasenform
		p := s.StandardSpitze(t)
		t.Spitze = &p
	} else {
		t.Spitze = nil
		t.Blasenform = document.BlaseEckig // ohne Spitze keine Form: die Datei bleibt bei Version 1
	}
	if s.zug == zugText {
		_ = s.D.ZugSetze(t)
		return false
	}
	vor := s.D.Stand()
	ok = s.D.Ersetzen(t) == nil
	s.merkeAenderung(vor)
	return ok
}
