// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

// Gruppen als Blöcke der Stapelfolge (ADR-0044 Nachtrag 4, ADR-0032 Nachtrag 1): Gruppieren holt die Mitglieder unter
// das oberste zusammen, eine ganz gewählte Gruppe wandert mit ↑/↓ als Block, die Ebenenliste ordnet Zeilen und Blöcke
// und schaltet Auge und Schloss aller Mitglieder einer Gruppe.

import "github.com/Andiministrator/schnapp/internal/document"

// einheit ist ein Stück der Stapelfolge [von, bis) (0 = unterstes): ein Objekt oder ein zusammenhängender Block einer
// wirksamen Gruppe.
type einheit struct{ von, bis int }

// einheiten zerlegt die Objekte os in Einheiten von unten nach oben.
func einheiten(os []document.Objekt, groesse map[int]int) []einheit {
	var e []einheit
	for i := 0; i < len(os); {
		g := os[i].Ebenenwerte().Gruppe
		j := i + 1
		if g != 0 && groesse[g] >= 2 {
			for j < len(os) && os[j].Ebenenwerte().Gruppe == g {
				j++
			}
		}
		e = append(e, einheit{i, j})
		i = j
	}
	return e
}

// zusammengeholt liefert die Folge, in der die Objekte mit Kennung in mitglied direkt unter dem obersten von ihnen
// stehen (ihre Reihenfolge bleibt, die übrigen ebenso); ersetzt tauscht geänderte Objekte ein.
func zusammengeholt(os []document.Objekt, mitglied map[int]bool, ersetzt map[int]document.Objekt) []document.Objekt {
	oben := -1
	for i, o := range os {
		if mitglied[o.Kennung()] {
			oben = i
		}
	}
	neu := func(o document.Objekt) document.Objekt {
		if r, ok := ersetzt[o.Kennung()]; ok {
			return r
		}
		return o
	}
	folge := make([]document.Objekt, 0, len(os))
	var block []document.Objekt
	for i, o := range os {
		if mitglied[o.Kennung()] {
			block = append(block, neu(o))
			if i == oben {
				folge = append(folge, block...)
			}
			continue
		}
		folge = append(folge, neu(o))
	}
	return folge
}

// zusammenholenMitResten holt die Mitglieder zusammen und danach jede andere Gruppe, die vorher zusammenlag und dadurch
// zerrissen wurde (Kritik B-1: der Block landete mitten in einer fremden Gruppe).
func zusammenholenMitResten(os []document.Objekt, mitglied map[int]bool, ersetzt map[int]document.Objekt) []document.Objekt {
	vorher := zusammenhaengend(os)
	folge := zusammengeholt(os, mitglied, ersetzt)
	nachher := zusammenhaengend(folge)
	for g, war := range vorher {
		if !war || nachher[g] {
			continue
		}
		rest := map[int]bool{}
		for _, o := range folge {
			if o.Ebenenwerte().Gruppe == g {
				rest[o.Kennung()] = true
			}
		}
		folge = zusammengeholt(folge, rest, nil)
	}
	return folge
}

// zusammenhaengend meldet je Gruppe (ab zwei Mitgliedern), ob ihre Mitglieder in os unmittelbar aufeinander folgen.
func zusammenhaengend(os []document.Objekt) map[int]bool {
	zahl, laeufe := map[int]int{}, map[int]int{}
	vorige := 0
	for _, o := range os {
		g := o.Ebenenwerte().Gruppe
		if g != 0 {
			zahl[g]++
			if g != vorige {
				laeufe[g]++
			}
		}
		vorige = g
	}
	z := map[int]bool{}
	for g, n := range zahl {
		if n >= 2 {
			z[g] = laeufe[g] == 1
		}
	}
	return z
}

// gleicheFolge meldet, ob a und b dieselben Kennungen in derselben Reihenfolge tragen.
func gleicheFolge(a, b []document.Objekt) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Kennung() != b[i].Kennung() {
			return false
		}
	}
	return true
}

// neuordnenAlsSchritt setzt folge als einen Schritt.
func (s *Sitzung) neuordnenAlsSchritt(folge []document.Objekt) bool {
	vor := s.D.Stand()
	if s.D.Neuordnen(folge) != nil {
		return false
	}
	s.merkeAenderung(vor)
	return s.D.Stand() != vor
}

// GruppierenZusammen macht alle gewählten zu einer neuen Gruppe und holt sie unter das oberste zusammen, als ein
// Schritt (Strg+G, ADR-0044 Nachtrag 4). umgestellt meldet, dass sich die Stapelfolge geändert hat (die Fußzeile sagt
// es dann).
func (s *Sitzung) GruppierenZusammen() (ok, umgestellt bool) {
	if !s.KannGruppieren() {
		return false, false
	}
	s.TextBestaetigen()
	g := s.freieGruppe(nil)
	mitglied := map[int]bool{}
	var neu []document.Objekt
	for _, o := range s.gewaehlteObjekte() {
		mitglied[o.Kennung()] = true
		neu = append(neu, mitGruppe(o, g))
	}
	ersetzt := map[int]document.Objekt{}
	for _, o := range s.mitAufgeraeumt(neu) {
		ersetzt[o.Kennung()] = o
	}
	os := s.D.Objekte()
	folge := zusammenholenMitResten(os, mitglied, ersetzt)
	if gleicheFolge(os, folge) {
		var liste []document.Objekt
		for _, o := range ersetzt {
			liste = append(liste, o)
		}
		return s.ersetzeAlsSchritt(liste), false
	}
	return s.neuordnenAlsSchritt(folge), true
}

// blockDerAuswahl ist die Einheit der Hauptauswahl, wenn sie ein ganz gewählter Gruppenblock ist (alle Mitglieder der
// Gruppe liegen darin).
func (s *Sitzung) blockDerAuswahl() (einheit, []einheit, bool) {
	g := s.gewaehlteGruppe(s.Auswahl)
	if g == 0 {
		return einheit{}, nil, false
	}
	groesse := s.gruppenGroesse()
	es := einheiten(s.D.Objekte(), groesse)
	i := s.D.Stelle(s.Auswahl)
	for _, e := range es {
		if i >= e.von && i < e.bis && e.bis-e.von == groesse[g] {
			return e, es, true
		}
	}
	return einheit{}, nil, false
}

// einzelSchrittUeberBlock liefert die Folge, in der ein einzelnes Objekt außerhalb einer Gruppe an einem benachbarten
// Gruppenblock ganz vorbeirückt (Kritik B-2: sonst stünde es mitten im fremden Kasten und zerrisse ihn).
func (s *Sitzung) einzelSchrittUeberBlock(dir int) ([]document.Objekt, bool) {
	os := s.D.Objekte()
	i := s.D.Stelle(s.Auswahl)
	if i < 0 {
		return nil, false
	}
	es := einheiten(os, s.gruppenGroesse())
	for k, e := range es {
		if e.von != i || e.bis != i+1 {
			continue
		}
		n := k + dir
		if n < 0 || n >= len(es) || es[n].bis-es[n].von < 2 {
			return nil, false
		}
		return blockSchritt(os, es, e, dir)
	}
	return nil, false
}

// blockSchritt liefert die Folge, in der der Block b an der benachbarten Einheit in Richtung dir vorbeigerückt ist.
func blockSchritt(os []document.Objekt, es []einheit, b einheit, dir int) ([]document.Objekt, bool) {
	k := -1
	for i, e := range es {
		if e == b {
			k = i
		}
	}
	n := k + dir
	if k < 0 || n < 0 || n >= len(es) {
		return nil, false
	}
	nb := es[n]
	folge := make([]document.Objekt, 0, len(os))
	if dir > 0 {
		folge = append(folge, os[:b.von]...)
		folge = append(folge, os[nb.von:nb.bis]...)
		folge = append(folge, os[b.von:b.bis]...)
		folge = append(folge, os[nb.bis:]...)
	} else {
		folge = append(folge, os[:nb.von]...)
		folge = append(folge, os[b.von:b.bis]...)
		folge = append(folge, os[nb.von:nb.bis]...)
		folge = append(folge, os[b.bis:]...)
	}
	return folge, true
}

// ordneEbenen liefert die Folge (von unten), in der die Objekte ids in ihrer Reihenfolge an der Stelle slot der Liste
// stehen; slot zählt in der Liste von oben (0 = über der vordersten Zeile, len = über dem Bild).
func ordneEbenen(os []document.Objekt, ids []int, slot int) []document.Objekt {
	weg := map[int]bool{}
	for _, id := range ids {
		weg[id] = true
	}
	n := len(os)
	slot = max(0, min(slot, n))
	var liste, block []document.Objekt // Liste von oben
	vorher := 0
	for i := n - 1; i >= 0; i-- {
		o := os[i]
		if weg[o.Kennung()] {
			block = append(block, o)
			if n-1-i < slot {
				vorher++
			}
			continue
		}
		liste = append(liste, o)
	}
	ziel := slot - vorher
	neu := append(append(append([]document.Objekt(nil), liste[:ziel]...), block...), liste[ziel:]...)
	folge := make([]document.Objekt, n)
	for i, o := range neu {
		folge[n-1-i] = o
	}
	return folge
}

// OrdneEbenen bringt die Objekte ids (eine Zeile oder ein Gruppenblock der Ebenenliste) an die Stelle slot der Liste
// (von oben gezählt, ADR-0032 Nachtrag 1 Punkt 5), als ein Schritt; ihre Gruppen bleiben.
func (s *Sitzung) OrdneEbenen(ids []int, slot int) bool {
	if !s.ebenenBereit() {
		return false
	}
	folge, ok := s.ordneFolge(ids, slot, 0, false)
	return ok && s.neuordnenAlsSchritt(folge)
}

// OrdneEbeneIn bringt die Zeile id an die Stelle slot der Liste und macht sie zum Mitglied der Gruppe gruppe (0: keine
// Gruppe), als ein Schritt (ADR-0032 Nachtrag 3 Punkt 3). Bleibt ihre alte Gruppe mit einem Mitglied zurück, verliert
// es die Kennung im selben Schritt.
func (s *Sitzung) OrdneEbeneIn(id, slot, gruppe int) bool {
	if !s.ebenenBereit() {
		return false
	}
	folge, ok := s.ordneFolge([]int{id}, slot, gruppe, true)
	return ok && s.neuordnenAlsSchritt(folge)
}

// OrdnenAendert meldet, ob das Ablegen der Zeilen ids an slot (mit gruppe, falls inGruppe) etwas änderte: Ohne Änderung
// zeigt die Liste keine Einfügelinie (F-1284).
func (s *Sitzung) OrdnenAendert(ids []int, slot, gruppe int, inGruppe bool) bool {
	_, ok := s.ordneFolge(ids, slot, gruppe, inGruppe)
	return ok
}

// ordneFolge ist die Folge nach dem Ablegen; ok ist falsch, wenn sich nichts änderte oder ein Objekt fehlt. Mit
// inGruppe bekommen die ids die Gruppe gruppe (nur eine bestehende, wirksame Gruppe oder 0).
func (s *Sitzung) ordneFolge(ids []int, slot, gruppe int, inGruppe bool) ([]document.Objekt, bool) {
	if len(ids) == 0 {
		return nil, false
	}
	var neu []document.Objekt
	for _, id := range ids {
		o, ok := s.D.Objekt(id)
		if !ok {
			return nil, false
		}
		if inGruppe && s.GruppeVon(id) != gruppe { // die wirksame Gruppe: eine verwaiste Kennung zählt nicht (Kritik #424 K-1)
			neu = append(neu, mitGruppe(o, gruppe))
		}
	}
	if inGruppe && gruppe != 0 && s.gruppenGroesse()[gruppe] < 2 {
		return nil, false // keine neue Gruppe aus der Liste: nur in bestehende
	}
	os := s.D.Objekte()
	folge := ordneEbenen(os, ids, slot)
	if len(neu) > 0 {
		ersetzt := map[int]document.Objekt{}
		for _, o := range s.mitAufgeraeumt(neu) {
			ersetzt[o.Kennung()] = o
		}
		for i, o := range folge {
			if r, ok := ersetzt[o.Kennung()]; ok {
				folge[i] = r
			}
		}
		return folge, true
	}
	return folge, !gleicheFolge(os, folge)
}

// WaehleGruppe wählt die ganze Gruppe g (Kopfzeile des Kastens); Hauptauswahl wird das oberste Mitglied.
func (s *Sitzung) WaehleGruppe(g int) bool {
	var oben, obenWaehlbar int // Hauptauswahl: das oberste wählbare Mitglied (Kritik B-4), sonst das oberste
	for _, o := range s.D.Objekte() {
		if o.Ebenenwerte().Gruppe == g {
			oben = o.Kennung()
			if s.waehlbar(oben) {
				obenWaehlbar = oben
			}
		}
	}
	if obenWaehlbar != 0 {
		oben = obenWaehlbar
	}
	if oben == 0 || s.gruppenGroesse()[g] < 2 || !s.WaehleEbene(oben) {
		return false
	}
	s.waehleGruppe(oben)
	return true
}

// SchalteGruppenEbene setzt Ausblenden bzw. Sperren an allen Mitgliedern der Gruppe g (Auge und Schloss der Kopfzeile):
// sind alle an, werden alle aus, sonst alle an. Ein Schritt.
func (s *Sitzung) SchalteGruppenEbene(g int, a Ebenenschalter) bool {
	if g == 0 || s.gruppenGroesse()[g] < 2 || !s.ebenenBereit() {
		return false
	}
	var mitglieder []document.Objekt
	alle := true
	for _, o := range s.D.Objekte() {
		if o.Ebenenwerte().Gruppe != g {
			continue
		}
		mitglieder = append(mitglieder, o)
		e := o.Ebenenwerte()
		if !*a.feld(&e) {
			alle = false
		}
	}
	neu := make([]document.Objekt, 0, len(mitglieder))
	for _, o := range mitglieder {
		e := o.Ebenenwerte()
		*a.feld(&e) = !alle
		neu = append(neu, document.MitEbene(o, e))
	}
	ok := s.ersetzeAlsSchritt(neu)
	if ok {
		s.bereinigeAuswahl()
	}
	return ok
}

// GruppeAlleAn meldet, ob der Schalter a an allen Mitgliedern der Gruppe g an ist (Kopfzeile).
func (s *Sitzung) GruppeAlleAn(g int, a Ebenenschalter) bool {
	n := 0
	for _, o := range s.D.ObjekteOhneZug() { // derselbe Stand wie die Zeilen der Liste (Kritik P-3)
		if o.Ebenenwerte().Gruppe != g {
			continue
		}
		n++
		e := o.Ebenenwerte()
		if !*a.feld(&e) {
			return false
		}
	}
	return n > 0
}
