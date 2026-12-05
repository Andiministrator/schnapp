// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import "github.com/Andiministrator/schnapp/internal/document"

// Kontextmenü der Leinwand (ADR-0038 Punkt 2): Der Rechtsklick wählt das Ziel, die Oberfläche zeigt die Einträge dazu.

// KontextBei bereitet das Kontextmenü am Fensterpunkt p vor: Eine laufende Texteingabe wird bestätigt, das Objekt unter
// dem Zeiger gewählt (dieselbe Trefferregel wie das Auswählen, gleich welches Werkzeug aktiv ist), sonst die Auswahl
// aufgehoben; Pipette und Bereichsmodus der Texterkennung enden. offen: das Menü darf aufgehen (nicht während eines
// Zugs, des Speicherns oder der Ruhe beim Wechsel);
// objekt: es gilt einem Objekt. Zuschneiden und Stauchen wählen keine Objekte (ohneGriffe), dort gilt es dem Bild und
// die Auswahl bleibt.
func (s *Sitzung) KontextBei(p document.Punkt) (offen, objekt bool) {
	// Kritik K-5: ein Druck auf die Leinwand bestätigt nur eine Texteingabe, nicht den offenen Rahmen.
	// Pipette und Bereichsmodus der Texterkennung enden wie mit Esc: Sonst wirkte der nächste Linksklick als Pipette auf
	// das per Rechtsklick gewählte Objekt bzw. zöge einen Bereich hinter dem Menü (Kritik K-3 #313a); keine alte
	// Ablehnungsmeldung wiederholen (K-5).
	if !s.kontextVorbereiten() {
		return false, false
	}
	if ohneGriffe(s.Werkzeug) {
		return true, false // die Auswahl bleibt, wie bei KontextAnker (K-7)
	}
	if id, ok := s.trefferKontext(s.original(p)); ok {
		// Ein schon gewähltes wird Hauptauswahl, die übrigen bleiben gewählt (ADR-0039 Punkt 3, F-898); ein anderes
		// steht danach allein, auch wenn es früher Hauptauswahl war (F-895).
		s.waehleHaupt(id)
		s.lupenTeil = LupeGanz
		return true, true
	}
	s.waehleNur(0)
	return true, false
}

// KontextAnker ist der Fensterpunkt, an dem das Kontextmenü per Tastatur (Umschalt+F10) aufgeht: die Mitte des gewählten
// Objekts, sonst die Mitte der Leinwand; objekt meldet, ob es einem Objekt gilt (ADR-0038 Punkt 6).
func (s *Sitzung) KontextAnker() (p document.Punkt, objekt bool) {
	if o, ok := s.D.Objekt(s.Auswahl); ok && !ohneGriffe(s.Werkzeug) {
		g := o.Grenzen()
		m := document.Pt((g.Min.X+g.Max.X)/2, (g.Min.Y+g.Max.Y)/2)
		return s.Abb.ZuFenster(s.D.ZuAnsicht(m)), true
	}
	return document.Pt(float64(s.fenster.X)/2, float64(s.fenster.Y)/2), false
}

// kontextVorbereiten ist der gemeinsame Anfang jedes Kontextmenüs: Nicht während eines Zugs, des Speicherns oder der
// Ruhe; eine Texteingabe wird bestätigt, Pipette und Bereichsmodus enden, keine alte Ablehnung wird wiederholt.
func (s *Sitzung) kontextVorbereiten() bool {
	if s.Zieht() || s.gesperrt() {
		return false
	}
	s.textBestaetigen()
	s.VieleckUebernehmen() // Rechtsklick schließt die Form wie Umschalt+F10 (ADR-0065 Nachtrag 1 Punkt 6, Verify V-2)
	s.pipette = false
	s.BeendeTextBereich()
	s.abgelehnt = AblehnungKeine
	return true
}

// KontextEbene bereitet das Kontextmenü einer Zeile der Ebenenliste vor (ADR-0032 Nachtrag 3 Punkt 1): Werkzeug
// Auswählen; ist id schon gewählt, wird es Hauptauswahl und die übrigen bleiben gewählt, sonst steht es allein (wie ein
// Klick in die Liste). offen: das Menü darf aufgehen; es gilt dann dem Objekt.
func (s *Sitzung) KontextEbene(id int) bool {
	if _, ok := s.D.Objekt(id); !ok || !s.kontextVorbereiten() {
		return false
	}
	if _, ok := s.D.Objekt(id); !ok { // eine leere Texteingabe war die Zeile und ist weg
		return false
	}
	if s.Werkzeug != WerkzeugAuswahl {
		s.SetzeWerkzeug(WerkzeugAuswahl)
	}
	if s.IstGewaehlt(id) {
		s.setzeAuswahl(id, s.Gewaehlt())
	} else {
		s.waehleNur(id)
	}
	s.mf.anker, s.mf.ankerGen = id, s.mf.gen
	s.lupenTeil = LupeGanz
	return true
}

// KontextGruppe bereitet das Kontextmenü der Kopfzeile eines Gruppenkastens vor: die ganze Gruppe gewählt.
func (s *Sitzung) KontextGruppe(g int) bool {
	if !s.kontextVorbereiten() || !s.WaehleGruppe(g) {
		return false
	}
	s.lupenTeil = LupeGanz
	return true
}

// KontextBild bereitet das Kontextmenü der Zeile „Bild“ vor: keine Auswahl, das Menü gilt dem Bild.
func (s *Sitzung) KontextBild() bool {
	if !s.kontextVorbereiten() {
		return false
	}
	s.waehleNur(0)
	return true
}
