// SPDX-License-Identifier: GPL-3.0-or-later

package document

// Neue Stapelfolge samt geänderter Objekte als ein Schritt (ADR-0044 Nachtrag 4): Gruppieren holt die Mitglieder
// zusammen und setzt ihre Gruppe, eine Gruppe wandert als Block. Das Dokument kennt dabei keine Gruppen, nur die neue
// Liste.

// neuordnen ersetzt die Spanne [von, von+len(vorher)) der Objektliste: Nur dort ändern sich Stelle oder Objekt, nur
// diese Objekte hält der Schritt (ADR-0032 Nachtrag 3 Punkt 4, F-1285: vorher hielt er zweimal die ganze Liste, bei
// 10 000 Objekten rund 320 KB je Blockschritt).
type neuordnen struct {
	von             int
	vorher, nachher []Objekt // gleich lang
}

func (b neuordnen) ausfuehren(d *Dokument)    { copy(d.objekte[b.von:], b.nachher) }
func (b neuordnen) zuruecknehmen(d *Dokument) { copy(d.objekte[b.von:], b.vorher) }

// geaenderteSpanne ist die kleinste Spanne [von, bis), außerhalb derer alt und neu (gleich lang) dieselben Objekte an
// denselben Stellen tragen; von == bis heißt: gleich.
func geaenderteSpanne(alt, neu []Objekt) (von, bis int) {
	bis = len(neu)
	for von < bis && alt[von].Kennung() == neu[von].Kennung() && Gleich(alt[von], neu[von]) {
		von++
	}
	for bis > von && alt[bis-1].Kennung() == neu[bis-1].Kennung() && Gleich(alt[bis-1], neu[bis-1]) {
		bis--
	}
	return von, bis
}

// Neuordnen setzt neu als ganze Objektliste (von unten nach oben), als einen Rückgängig-Schritt. neu muss genau die
// Kennungen der heutigen Liste tragen, jede einmal; Objekte dürfen sich ändern (sie werden geprüft wie beim Ersetzen).
// Gleicht neu der heutigen Liste, entsteht kein Schritt.
func (d *Dokument) Neuordnen(neu []Objekt) error {
	if d.zug != nil {
		return ErrZugLaeuft
	}
	if len(neu) != len(d.objekte) {
		return ErrUnbekannt
	}
	gesehen := make(map[int]bool, len(neu))
	var alt, neuO []Objekt
	for _, o := range neu {
		if o == nil || o.Kennung() == 0 || gesehen[o.Kennung()] {
			return ErrUnbekannt
		}
		gesehen[o.Kennung()] = true
		j := d.index(o.Kennung())
		if j < 0 {
			return ErrUnbekannt
		}
		if err := o.pruefe(); err != nil {
			return err
		}
		if !Gleich(o, d.objekte[j]) {
			alt, neuO = append(alt, d.objekte[j]), append(neuO, o)
		}
	}
	if err := d.pruefeFreihandStatt(alt, neuO); err != nil {
		return err
	}
	if von, bis := geaenderteSpanne(d.objekte, neu); von < bis {
		d.fuehreAus(neuordnen{von: von, vorher: append([]Objekt(nil), d.objekte[von:bis]...),
			nachher: append([]Objekt(nil), neu[von:bis]...)})
	}
	return nil
}
