// SPDX-License-Identifier: GPL-3.0-or-later

package document

// Neue Stapelfolge samt geänderter Objekte als ein Schritt (ADR-0044 Nachtrag 4): Gruppieren holt die Mitglieder
// zusammen und setzt ihre Gruppe, eine Gruppe wandert als Block. Das Dokument kennt dabei keine Gruppen, nur die neue
// Liste.

// neuordnen ersetzt die ganze Objektliste.
type neuordnen struct{ vorher, nachher []Objekt }

func (b neuordnen) ausfuehren(d *Dokument)    { d.objekte = append([]Objekt(nil), b.nachher...) }
func (b neuordnen) zuruecknehmen(d *Dokument) { d.objekte = append([]Objekt(nil), b.vorher...) }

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
	gleich := true
	for i, o := range neu {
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
		if j != i || !Gleich(o, d.objekte[j]) {
			gleich = false
		}
	}
	if err := d.pruefeFreihandStatt(alt, neuO); err != nil {
		return err
	}
	if !gleich {
		d.fuehreAus(neuordnen{vorher: append([]Objekt(nil), d.objekte...), nachher: append([]Objekt(nil), neu...)})
	}
	return nil
}
