// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

// Mehrfachauswahl (ADR-0039): Auswahl ist die Hauptauswahl (Griffe, rechte Leiste, Farbe, Texteingabe wirken auf sie),
// mehr hält die weiteren gewählten Objekte. Umschalt+Klick schaltet ein Objekt, ein Rahmen im Bild wählt die ganz
// enthaltenen, Strg+A alle; gemeinsam verschieben, löschen, doppeln, ausrichten und verteilen laufen als je ein Schritt.

import (
	"math"
	"slices"

	"github.com/Andiministrator/schnapp/internal/document"
)

// mehrfach ist der Zustand der Mehrfachauswahl in der Sitzung.
type mehrfach struct {
	// mehr sind die weiteren gewählten Kennungen; sie gelten nur, solange Auswahl == fuer. Jede Stelle im Paket setzt die
	// Auswahl über setzeAuswahl bzw. waehleNur (F-895), die mehr neu setzen; fuer schützt nur noch vor einer Zuweisung
	// von außen (Tests, Oberfläche), nach der die weiteren hinfällig sind.
	mehr []int
	fuer int
	// Rahmen (zugRahmen): Ecken in Fensterpunkten; dazu: mit Umschalt begonnen, die bisherige Auswahl bleibt.
	rahmenA, rahmenB document.Punkt
	dazu             bool
	// vorHaupt, vorMehr: die Auswahl vor dem Rahmen; Abbrechen (Esc) stellt sie her (F-898).
	vorHaupt int
	vorMehr  []int
	// Zug über mehrere (zugMehrere): ihre Stände beim Drücken; klick ist das angeklickte Objekt, das ohne Bewegung allein
	// gewählt bleibt.
	startObjs []document.Objekt
	klick     int
	// gen zählt jede Änderung von mehr; merker hält Gewaehlt für einen Stand von Dokument und Auswahl (F-944: die Leiste
	// fragt je Bild Dutzende Male, die Ebenenliste je Zeile).
	gen    int
	merker auswahlMerker
	// anker ist die Zeile der Ebenenliste, ab der Umschalt+Klick den Bereich wählt (letzter Klick ohne Umschalt, F-946);
	// er gilt nur, solange seit dem Setzen die Auswahl nicht anders geändert wurde (ankerGen == gen, F-954).
	anker, ankerGen int
	// geschaltet sind die Objekte, die Strg+H bzw. Strg+L (schaltArt) zuletzt als Gruppe ausgeblendet bzw. gesperrt
	// hat; der nächste Druck schaltet genau sie zurück, solange die Auswahl seither nicht anders geändert wurde
	// (schaltGen == gen), und stellt die Auswahl von davor her (schaltVorHaupt, schaltVorMehr; F-958, F-964, F-966).
	geschaltet                []int
	schaltArt                 Ebenenschalter
	schaltGen, schaltVorHaupt int
	schaltVorMehr             []int
}

// auswahlMerker ist Gewaehlt zu einem Schlüssel aus Stand des Dokuments, Hauptauswahl, fuer und gen.
type auswahlMerker struct {
	gilt             bool
	stand            uint64
	haupt, fuer, gen int
	ids              []int
	menge            map[int]bool
}

// waehlbar meldet, ob das Objekt id gewählt sein kann: vorhanden, sichtbar, nicht gesperrt (wie Treffer).
func (s *Sitzung) waehlbar(id int) bool {
	o, ok := s.D.Objekt(id)
	return ok && s.D.ObjektSichtbar(o) && o.Ebenenwerte().Bearbeitbar()
}

// weitere sind die gewählten Objekte außer der Hauptauswahl, soweit sie noch wählbar sind. Eine Hauptauswahl, die selbst
// nicht wählbar ist (gesperrt oder ausgeblendet, etwa per Ebenenliste gewählt), steht allein (F-896).
func (s *Sitzung) weitere() []int {
	if !s.waehlbar(s.Auswahl) {
		return nil
	}
	return s.weitereRoh()
}

// weitereRoh sind die noch wählbaren weiteren, ohne die Hauptauswahl zu prüfen (bereinigeAuswahl).
func (s *Sitzung) weitereRoh() []int {
	if s.Auswahl == 0 || s.mf.fuer != s.Auswahl {
		return nil
	}
	var aus []int
	for _, id := range s.mf.mehr {
		if id != s.Auswahl && s.waehlbar(id) {
			aus = append(aus, id)
		}
	}
	return aus
}

// Gewaehlt liefert alle gewählten Objekte (Hauptauswahl und weitere) in der Reihenfolge des Stapels, unten zuerst.
func (s *Sitzung) Gewaehlt() []int { return slices.Clone(s.gewaehltMerker().ids) }

// gewaehltMerker liefert Gewaehlt als Merker samt Menge; während eines Zugs des Dokuments (Stand ändert sich dann nicht)
// wird jedes Mal neu gerechnet.
func (s *Sitzung) gewaehltMerker() *auswahlMerker {
	m := &s.mf.merker
	if s.merkerGilt() && m.gilt && m.stand == s.D.Stand() && m.haupt == s.Auswahl && m.fuer == s.mf.fuer &&
		m.gen == s.mf.gen {
		return m
	}
	if merkerRechnet != nil {
		merkerRechnet()
	}
	ids := s.gewaehltBerechnen()
	menge := make(map[int]bool, len(ids))
	for _, id := range ids {
		menge[id] = true
	}
	*m = auswahlMerker{gilt: s.merkerGilt(), stand: s.D.Stand(), haupt: s.Auswahl, fuer: s.mf.fuer, gen: s.mf.gen,
		ids: ids, menge: menge}
	return m
}

// merkerRechnet zählt im Test jede Neuberechnung des Merkers (F-974); in Produktion nil.
var merkerRechnet func()

// merkerGilt meldet, ob der Merker gelten darf: ohne Zug des Dokuments (dort ändert sich der Stand nicht), und in einem
// Zug, der die gewählten Objekte nur im Stil ändert oder gemeinsam im sichtbaren Bild verschiebt (Regler, Farbfläche,
// Ziehen mehrerer, gemeinsames Drehen im sichtbaren Bild): Ihre Wählbarkeit ändert sich dabei nicht, und gerade diese Züge fragen bei vielen gewählten je Bild
// oft (F-953).
func (s *Sitzung) merkerGilt() bool {
	return !s.D.ZugLaeuft() || s.mehrZug != nil || s.zug == zugMehrere || (s.zug == zugDrehen && s.drehMehr != nil)
}

// gewaehltBerechnen geht die Objekte einmal in Stapelreihenfolge durch (F-944: vorher je Kennung eine lineare Suche
// und ein Sortieren über Stelle). Eine Hauptauswahl, die fehlt oder nicht wählbar ist, steht allein (F-896).
func (s *Sitzung) gewaehltBerechnen() []int {
	if s.Auswahl == 0 {
		return nil
	}
	kand := map[int]bool{s.Auswahl: true}
	if s.mf.fuer == s.Auswahl {
		for _, id := range s.mf.mehr {
			kand[id] = true
		}
	}
	var ids []int
	haupt := false
	for _, o := range s.D.Objekte() {
		k := o.Kennung()
		if !kand[k] {
			continue
		}
		w := s.D.ObjektSichtbar(o) && o.Ebenenwerte().Bearbeitbar()
		if k == s.Auswahl {
			if !w {
				return []int{s.Auswahl}
			}
			haupt = true
		}
		if w {
			ids = append(ids, k)
		}
	}
	if !haupt {
		return []int{s.Auswahl}
	}
	return ids
}

// AnzahlGewaehlt ist die Zahl der gewählten Objekte.
func (s *Sitzung) AnzahlGewaehlt() int { return len(s.gewaehltMerker().ids) }

// IstGewaehlt meldet, ob das Objekt id gewählt ist (Hauptauswahl oder weiteres).
func (s *Sitzung) IstGewaehlt(id int) bool {
	return id != 0 && s.gewaehltMerker().menge[id]
}

// setzeAuswahl macht haupt zur Hauptauswahl und weitere zu den weiteren gewählten.
func (s *Sitzung) setzeAuswahl(haupt int, weitere []int) {
	var mehr []int // neu angelegt: weitere darf ein Teil des alten mehr sein
	for _, id := range weitere {
		if id != haupt && !slices.Contains(mehr, id) {
			mehr = append(mehr, id)
		}
	}
	// gen zählt nur echte Änderungen (F-971): Ein Bereinigen ohne Wirkung (Deckkraft, Umbenennen, Bestätigen der
	// Texteingabe) lässt Anker der Ebenenliste und Gedächtnis von Strg+H/L stehen. Der Merker bleibt richtig, weil sein
	// Schlüssel auch den Stand des Dokuments trägt.
	gleich := haupt == s.Auswahl && s.mf.fuer == haupt && len(mehr) == len(s.mf.mehr)
	for _, id := range mehr {
		gleich = gleich && slices.Contains(s.mf.mehr, id)
	}
	s.Auswahl, s.mf.fuer, s.mf.mehr = haupt, haupt, mehr
	if haupt != 0 && s.effektFeld != FeldVordergrund { // ein gewähltes Objekt gibt das Farbziel der Bildeffekte auf
		s.effektFeld, s.hsvGemerkt = FeldVordergrund, false // (ADR-0060 Nachtrag 9 Punkt 3)
	}
	if !gleich {
		s.mf.gen++
	}
}

// waehleNur wählt genau das Objekt id (0: keins).
func (s *Sitzung) waehleNur(id int) { s.setzeAuswahl(id, nil) }

// waehleHaupt macht id zur Hauptauswahl: Ist es schon gewählt, bleiben die übrigen gewählt (Rechtsklick auf ein
// weiteres gewähltes, ADR-0039 Punkt 3; Bestätigen der Texteingabe an der Hauptauswahl), sonst ist es allein gewählt.
func (s *Sitzung) waehleHaupt(id int) {
	if s.IstGewaehlt(id) {
		s.setzeAuswahl(id, s.Gewaehlt())
		return
	}
	s.waehleGruppe(id) // mit seiner Gruppe (ADR-0044 Punkt 3)
}

// obersteVon ist das oberste Objekt aus ids im Stapel (0 ohne).
func (s *Sitzung) obersteVon(ids []int) int {
	best, stelle := 0, -1
	for _, id := range ids {
		if st := s.D.Stelle(id); st > stelle {
			best, stelle = id, st
		}
	}
	return best
}

// bereinigeAuswahl folgt einer Änderung am Dokument (Rückgängig, Wiederholen, Sperren, Ausblenden, Zuschneiden; ADR-0039
// Punkt 1): Weitere, die nicht mehr wählbar sind, fallen endgültig heraus — bringt ein Rückgängig sie zurück, sind sie
// nicht wieder gewählt (F-895). Ist die Hauptauswahl verschwunden, oder neben weiteren gesperrt, ausgeblendet oder
// verborgen, rückt das oberste übrige nach (F-896). Eine einzelne gesperrte oder ausgeblendete Hauptauswahl bleibt
// (die Ebenenliste wählt auch solche, damit Strg+L und Strg+H sie wieder freigeben).
func (s *Sitzung) bereinigeAuswahl() {
	rest := s.weitereRoh()
	if _, ok := s.D.Objekt(s.Auswahl); !ok || (len(rest) > 0 && !s.waehlbar(s.Auswahl)) {
		s.setzeAuswahl(s.obersteVon(rest), rest)
		return
	}
	s.setzeAuswahl(s.Auswahl, rest)
}

// SchalteGewaehlt nimmt das Objekt id zur Auswahl hinzu (es wird Hauptauswahl) oder heraus (Umschalt+Klick, ADR-0039
// Punkt 2). Nimmt es die Hauptauswahl heraus, wird das oberste übrige Hauptauswahl.
func (s *Sitzung) SchalteGewaehlt(id int) bool {
	if !s.waehlbar(id) || s.zug != keinZug || s.gesperrt() {
		return false
	}
	alle := s.Gewaehlt()
	if slices.Contains(alle, id) {
		alle = slices.DeleteFunc(alle, func(x int) bool { return x == id })
		s.setzeAuswahl(s.obersteVon(alle), alle)
		return true
	}
	s.setzeAuswahl(id, alle)
	return true
}

// KannAlleWaehlen meldet, ob Strg+A etwas zu wählen hat: kein Zug, keine Texteingabe, nicht Zuschneiden oder Stauchen
// (sie wählen nie, ADR-0039 Punkt 6), mindestens ein wählbares Objekt.
func (s *Sitzung) KannAlleWaehlen() bool {
	return !s.Zieht() && s.zug != zugText && !s.gesperrt() && !ohneGriffe(s.Werkzeug) && len(s.sichtbareObjekte()) > 0
}

// WaehleAlle wählt alle sichtbaren, nicht gesperrten Objekte (Strg+A); Hauptauswahl wird das oberste. Mit einem
// Zeichenwerkzeug wechselt es vorher zu Auswählen wie die Ebenenliste (ADR-0039 Punkt 6).
func (s *Sitzung) WaehleAlle() bool {
	if !s.KannAlleWaehlen() {
		return false
	}
	if s.Werkzeug != WerkzeugAuswahl {
		s.SetzeWerkzeug(WerkzeugAuswahl)
	}
	s.pipette = false
	var ids []int
	for _, o := range s.sichtbareObjekte() {
		ids = append(ids, o.Kennung())
	}
	if len(ids) == 0 {
		return false
	}
	s.setzeAuswahl(ids[len(ids)-1], ids)
	return true
}

// --- Leertaste+Ziehen (ADR-0039 Nachtrag 1) ---

// SetzeLeertaste merkt, ob die Leertaste gehalten wird: Solange verschiebt ein Druck mit der linken Taste die Ansicht wie
// die mittlere, in jedem Werkzeug, und der Zeiger zeigt die Hand. Während einer Texteingabe ist die Leertaste Text; die
// Oberfläche meldet sie dann nicht, und Druecken übergeht den Zustand.
func (s *Sitzung) SetzeLeertaste(an bool) { s.leertaste = an }

// Leertaste meldet, ob die Leertaste als gehalten gilt.
func (s *Sitzung) Leertaste() bool { return s.leertaste }

// --- Rahmen (ADR-0039 Punkt 2) ---

// AuswahlRahmen liefert den aufgezogenen Rahmen in Fensterpunkten, solange er gezogen wird.
func (s *Sitzung) AuswahlRahmen() (document.Rechteck, bool) {
	if s.zug != zugRahmen || !s.bewegt {
		return document.Rechteck{}, false
	}
	return document.R(s.mf.rahmenA, s.mf.rahmenB), true
}

// beginneRahmen beginnt am Fensterpunkt p einen Rahmen; ohne Umschalt endet die bisherige Auswahl gleich (ein Klick ins
// Leere hebt sie auf).
func (s *Sitzung) beginneRahmen(p document.Punkt) {
	s.mf.rahmenA, s.mf.rahmenB, s.mf.dazu = p, p, s.Umschalt
	s.mf.vorHaupt, s.mf.vorMehr = s.Auswahl, s.weitere()
	if !s.mf.dazu {
		s.waehleNur(0)
	}
	s.zug = zugRahmen
}

// brecheRahmenAb stellt die Auswahl von vor dem Rahmen her (Esc, Zeiger-Cancel; F-898).
func (s *Sitzung) brecheRahmenAb() {
	s.setzeAuswahl(s.mf.vorHaupt, s.mf.vorMehr)
	s.bereinigeAuswahl()
}

// sichtbareGrenzen sind die Grenzen von o in der Ansicht, auf das sichtbare Bild begrenzt: Ragt ein Objekt über den
// Bildrand oder in den weggeschnittenen Teil, zählt für den Rahmen nur, was zu sehen ist (F-898).
func (s *Sitzung) sichtbareGrenzen(o document.Objekt) document.Rechteck {
	g, gr := o.Grenzen(), s.D.Groesse()
	r := document.R(s.D.ZuAnsicht(g.Min), s.D.ZuAnsicht(g.Max))
	klemme := func(v, hi float64) float64 { return math.Max(0, math.Min(hi, v)) }
	r.Min.X, r.Max.X = klemme(r.Min.X, float64(gr.X)), klemme(r.Max.X, float64(gr.X))
	r.Min.Y, r.Max.Y = klemme(r.Min.Y, float64(gr.Y)), klemme(r.Max.Y, float64(gr.Y))
	return r
}

// beendeRahmen wählt die Objekte, deren sichtbarer Teil ganz im Rahmen liegt (Ansicht), mit Umschalt dazu.
func (s *Sitzung) beendeRahmen() {
	if !s.bewegt {
		return
	}
	r := document.R(s.Abb.ZuAnsicht(s.mf.rahmenA), s.Abb.ZuAnsicht(s.mf.rahmenB))
	var neu []int
	for _, o := range s.sichtbareObjekte() {
		g := s.sichtbareGrenzen(o)
		if g.Min.X >= r.Min.X && g.Min.Y >= r.Min.Y && g.Max.X <= r.Max.X && g.Max.Y <= r.Max.Y {
			neu = append(neu, o.Kennung())
		}
	}
	neu = s.nurGanzeGruppen(neu) // eine Gruppe nur ganz (ADR-0044 Punkt 3)
	if len(neu) == 0 {
		return
	}
	alle := neu
	if s.mf.dazu {
		alle = append(s.Gewaehlt(), neu...)
	}
	s.setzeAuswahl(s.obersteVon(neu), alle)
}

// --- Gemeinsam verschieben (ADR-0039 Punkt 3) ---

// beginneMehrere startet am angeklickten, schon gewählten Objekt id einen Zug über alle gewählten.
func (s *Sitzung) beginneMehrere(id int) bool {
	ids := s.Gewaehlt()
	if len(ids) < 2 || s.D.BeginneZugMehrere(ids) != nil {
		return false
	}
	s.mf.startObjs = s.mf.startObjs[:0]
	for _, i := range ids {
		o, _ := s.D.Objekt(i)
		s.mf.startObjs = append(s.mf.startObjs, o)
	}
	s.mf.klick = id
	s.setzeAuswahl(id, ids)
	s.zug = zugMehrere
	return true
}

// huelle ist der Rahmen um die Grenzen aller os.
func huelle(os []document.Objekt) document.Rechteck {
	r := os[0].Grenzen()
	for _, o := range os[1:] {
		g := o.Grenzen()
		r.Min.X, r.Min.Y = math.Min(r.Min.X, g.Min.X), math.Min(r.Min.Y, g.Min.Y)
		r.Max.X, r.Max.Y = math.Max(r.Max.X, g.Max.X), math.Max(r.Max.Y, g.Max.Y)
	}
	return r
}

// zieheMehrere verschiebt alle gewählten um den Weg vom Druck bis zum Fensterpunkt p: der Rahmen um alle rastet ein,
// begrenzt wird je Achse so, dass jedes im sichtbaren Bild bleibt.
func (s *Sitzung) zieheMehrere(p document.Punkt) {
	d := s.original(p).Minus(s.original(s.start))
	ohne := make([]int, len(s.mf.startObjs))
	for i, o := range s.mf.startObjs {
		ohne[i] = o.Kennung()
	}
	d, linien := s.rasteRechteck(huelle(s.mf.startObjs), d, ohne...)
	e := d
	for _, o := range s.mf.startObjs {
		b := s.begrenzeVerschieben(o, d)
		if math.Abs(b.X) < math.Abs(e.X) {
			e.X = b.X
		}
		if math.Abs(b.Y) < math.Abs(e.Y) {
			e.Y = b.Y
		}
	}
	// Die je Achse gemischte Verschiebung hat für ein gedrehtes Objekt niemand als Ganzes geprüft (F-1402): gilt sie für
	// eines nicht, gemeinsam entlang e zurücknehmen.
	if !s.gedrehteSichtbar(e) {
		t := begrenzeStetig(func(t float64) bool { return s.gedrehteSichtbar(e.Mal(t)) })
		e = e.Mal(t)
	}
	s.linien = nurWennGleich(linien, d, e)
	neu := make([]document.Objekt, len(s.mf.startObjs))
	for i, o := range s.mf.startObjs {
		neu[i] = Verschiebe(o, e)
	}
	_ = s.D.ZugSetzeMehrere(neu)
}

// loslassenMehrere beendet den Zug über mehrere; ohne Bewegung war es ein Klick, der nur das angeklickte wählt.
func (s *Sitzung) loslassenMehrere() {
	if s.bewegt {
		_ = s.D.BeendeZug()
		return
	}
	_ = s.D.BrecheZugAb()
	s.waehleGruppe(s.mf.klick) // ein Klick ohne Bewegung: das angeklickte mit seiner Gruppe (ADR-0044)
}

// --- Löschen und Doppeln mehrerer ---

// loescheMehrere entfernt alle gewählten als einen Schritt (Loeschen mit mehreren).
func (s *Sitzung) loescheMehrere() bool {
	ids := s.Gewaehlt()
	vor := s.D.Stand()
	if s.D.EntferneMehrere(ids) != nil {
		return false
	}
	s.merkeAenderung(vor)
	s.waehleNur(0)
	return true
}

// doppleMehrere doppelt alle gewählten, je direkt über dem Original, als einen Schritt; die Kopien sind danach gewählt.
func (s *Sitzung) doppleMehrere() bool {
	ids := s.Gewaehlt()
	vorlagen := make([]document.Objekt, 0, len(ids))
	for _, id := range ids {
		o, _ := s.D.Objekt(id)
		vorlagen = append(vorlagen, o)
	}
	kopien := verschobenAlle(vorlagen, s.doppelVersatz(vorlagen)) // alle sichtbar wie ihre Vorlagen (F-1482)
	kopien = s.neueGruppenFuer(kopien)                            // eigene Gruppen der Kopien (ADR-0044 Punkt 4)
	vor := s.D.Stand()
	neu, err := s.D.FuegeEinMehrere(kopien, ids)
	if err != nil {
		s.abgelehnt = grenzAblehnung(err)
		return false
	}
	s.merkeAenderung(vor)
	s.setzeAuswahl(s.obersteVon(neu), neu)
	return true
}

// --- Ausrichten und Verteilen (ADR-0039 Punkt 3) ---

// Ausrichtung ist eine Kante oder Mitte, an der Ausrichten die gewählten Objekte ausrichtet.
type Ausrichtung int

const (
	AusrichtenLinks Ausrichtung = iota
	AusrichtenMitteWaagerecht
	AusrichtenRechts
	AusrichtenOben
	AusrichtenMitteSenkrecht
	AusrichtenUnten
)

// Ausrichtungen sind alle Ausrichtungen in der Reihenfolge des Menüs.
var Ausrichtungen = []Ausrichtung{AusrichtenLinks, AusrichtenMitteWaagerecht, AusrichtenRechts, AusrichtenOben,
	AusrichtenMitteSenkrecht, AusrichtenUnten}

// KannAusrichten meldet, ob Ausrichten geht: mindestens zwei gewählt, kein Zug, nicht gesperrt.
func (s *Sitzung) KannAusrichten() bool { return s.mehrereBereit(2) }

// KannVerteilen meldet, ob Verteilen geht: mindestens drei gewählt.
func (s *Sitzung) KannVerteilen() bool { return s.mehrereBereit(3) }

func (s *Sitzung) mehrereBereit(n int) bool {
	return s.zug == keinZug && !s.D.ZugLaeuft() && !s.gesperrt() && s.AnzahlGewaehlt() >= n
}

// gewaehlteObjekte liefert die gewählten Objekte in Stapelreihenfolge (ein Durchgang, F-944).
func (s *Sitzung) gewaehlteObjekte() []document.Objekt {
	menge := s.gewaehltMerker().menge
	var os []document.Objekt
	for _, o := range s.D.Objekte() {
		if menge[o.Kennung()] {
			os = append(os, o)
		}
	}
	return os
}

// Ausrichten richtet die gewählten Objekte an der Kante bzw. Mitte a des Rahmens um alle aus, als ein Schritt.
// Bliebe eins dabei nicht im sichtbaren Bild, geschieht nichts (Ablehnung AblehnungSichtbar).
func (s *Sitzung) Ausrichten(a Ausrichtung) bool {
	if !s.KannAusrichten() {
		return false
	}
	s.TextBestaetigen()
	os := s.gewaehlteObjekte()
	h := huelle(os)
	neu := make([]document.Objekt, len(os))
	for i, o := range os {
		g := o.Grenzen()
		var d document.Punkt
		switch a {
		case AusrichtenLinks:
			d.X = h.Min.X - g.Min.X
		case AusrichtenMitteWaagerecht:
			d.X = (h.Min.X+h.Max.X)/2 - (g.Min.X+g.Max.X)/2
		case AusrichtenRechts:
			d.X = h.Max.X - g.Max.X
		case AusrichtenOben:
			d.Y = h.Min.Y - g.Min.Y
		case AusrichtenMitteSenkrecht:
			d.Y = (h.Min.Y+h.Max.Y)/2 - (g.Min.Y+g.Max.Y)/2
		case AusrichtenUnten:
			d.Y = h.Max.Y - g.Max.Y
		}
		neu[i] = Verschiebe(o, d)
	}
	return s.ersetzeGewaehlte(neu)
}

// Verteilen verteilt die gewählten Objekte waagerecht bzw. senkrecht (ADR-0039 Punkt 3): Das Objekt mit der kleinsten
// linken (oberen) Kante bleibt vorn, das übrige mit der größten rechten (unteren) Kante bleibt hinten; die anderen
// kommen nach ihrer linken (oberen) Kante geordnet dazwischen, mit gleich großen Lücken (F-897). Ein Schritt.
func (s *Sitzung) Verteilen(waagerecht bool) bool {
	if !s.KannVerteilen() {
		return false
	}
	s.TextBestaetigen()
	os := s.gewaehlteObjekte()
	von := func(r document.Rechteck) float64 {
		if waagerecht {
			return r.Min.X
		}
		return r.Min.Y
	}
	bis := func(r document.Rechteck) float64 {
		if waagerecht {
			return r.Max.X
		}
		return r.Max.Y
	}
	slices.SortStableFunc(os, func(a, b document.Objekt) int {
		x, y := von(a.Grenzen()), von(b.Grenzen())
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		}
		return 0
	})
	// Hinten bleibt das mit der größten rechten Kante (bei Gleichstand das spätere); es rückt ans Ende der Reihe.
	hinten := 1
	for i := 2; i < len(os); i++ {
		if bis(os[i].Grenzen()) >= bis(os[hinten].Grenzen()) {
			hinten = i
		}
	}
	os = append(slices.Delete(slices.Clone(os), hinten, hinten+1), os[hinten])
	summe := 0.0
	for _, o := range os[1 : len(os)-1] {
		summe += bis(o.Grenzen()) - von(o.Grenzen())
	}
	vorn, letzt := os[0].Grenzen(), os[len(os)-1].Grenzen()
	luecke := (von(letzt) - bis(vorn) - summe) / float64(len(os)-1)
	neu := make([]document.Objekt, len(os))
	neu[0], neu[len(os)-1] = os[0], os[len(os)-1] // die äußeren bleiben genau, wo sie waren
	ort := bis(vorn) + luecke
	for i := 1; i < len(os)-1; i++ {
		g := os[i].Grenzen()
		v := ort - von(g)
		if waagerecht {
			neu[i] = Verschiebe(os[i], document.Pt(v, 0))
		} else {
			neu[i] = Verschiebe(os[i], document.Pt(0, v))
		}
		ort += bis(g) - von(g) + luecke
	}
	return s.ersetzeGewaehlte(neu)
}

// ersetzeGewaehlte setzt neu als einen Schritt, wenn jedes Objekt im sichtbaren Bild bleibt.
func (s *Sitzung) ersetzeGewaehlte(neu []document.Objekt) bool {
	s.abgelehnt = AblehnungKeine
	for _, o := range neu {
		if x, y := s.sichtbarIn(o); !x || !y {
			s.abgelehnt = AblehnungSichtbar
			return false
		}
	}
	vor := s.D.Stand()
	if s.D.ErsetzeMehrere(neu) != nil {
		return false
	}
	s.merkeAenderung(vor)
	return true
}

// gedrehteSichtbar meldet, ob jedes gedrehte Startobjekt des Zugs über mehrere um e verschoben sichtbar bleibt
// (drehungSichtbar, F-1402); ungedrehte prüft begrenzeVerschieben je Achse schon vollständig.
func (s *Sitzung) gedrehteSichtbar(e document.Punkt) bool {
	for _, o := range s.mf.startObjs {
		if document.WinkelVon(o) != 0 && !s.drehungSichtbar(o, Verschiebe(o, e)) {
			return false
		}
	}
	return true
}
