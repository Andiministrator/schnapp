// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"fmt"
	"path/filepath"

	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/libview"
)

// Schlagworte für mehrere markierte Aufnahmen der vollen Ansicht (ADR-0036 Zusatz Karte #373 Teil c): F2 oder
// „Keywords…“ im Kontextmenü an einer markierten Vorschau öffnen ein leeres Feld unter ihr; „wort“ fügt allen hinzu,
// „-wort“ entfernt es (libview.AendereSchlagworte). Die offene Aufnahme ist ausgenommen wie beim einzelnen F2.

// bibSchlagworteMehrereBeginnen öffnet das Feld für die markierten Aufnahmen rels an der Stelle i (Fokus). Liefert, ob
// es geöffnet ist.
func (e *editor) bibSchlagworteMehrereBeginnen(i int, rels []string) bool {
	b := &e.bibl
	es := b.r.Eintraege()
	var ohneOffene []string
	offen := false
	for _, rel := range rels {
		if j := b.r.Stelle(rel); j >= 0 && e.bibIstOffen(j) {
			offen = true
			continue
		}
		ohneOffene = append(ohneOffene, rel)
	}
	if len(ohneOffene) == 0 {
		e.melde(i18n.T("The keywords of the open capture cannot be changed here. Open another one first."), false)
		return false
	}
	b.ziel, b.bearbeite, b.worte, b.mehrere, b.mehrereOffen = bibZielRaster, es[i].Pfad, "", ohneOffene, offen
	return true
}

// bibSchlagworteMehrereUebernehmen schreibt die Änderung des Felds für alle gemerkten Aufnahmen im Hintergrund. Die
// bisherigen Schlagworte kommen aus der Liste der Ansicht; eine Aufnahme, an der sich nichts ändert, wird nicht neu
// geschrieben.
func (e *editor) bibSchlagworteMehrereUebernehmen() {
	b := &e.bibl
	eingabe, rels, offen := b.worte, b.mehrere, b.mehrereOffen
	alt := map[string][]string{}
	for _, ein := range b.r.Eintraege() {
		alt[ein.Pfad] = ein.Schlagworte
	}
	b.bearbeite, b.mehrere, b.mehrereOffen = "", nil, false
	bib, um := e.bib.Bibliothek, e.bib.UmDatei
	e.bibArbeitenMit(bibArbeit{worteMehrere: true, rels: rels, offenBleibt: offen}, func(a *bibArbeit) {
		for _, rel := range rels {
			neu, geaendert := libview.AendereSchlagworte(alt[rel], eingabe)
			if !geaendert {
				a.anzahl++
				continue
			}
			setze := func() error {
				_, err := bib.SetzeSchlagworte(rel, neu)
				return err
			}
			var err error
			if um != nil { // die Rettungskopie bleibt anwendbar (F-703)
				err = um(filepath.Join(bib.Orte.Ablage, filepath.FromSlash(rel)), setze)
			} else {
				err = setze()
			}
			if err != nil {
				if a.err == nil {
					a.err = err
				}
				continue
			}
			a.anzahl++
		}
	})
}

// schlagworteMehrereFertig meldet das Ende (bibliothekArbeitFertig).
func (e *editor) schlagworteMehrereFertig(r bibArbeit) {
	n := len(r.rels)
	text, fehler := fmt.Sprintf(i18n.N("Keywords saved for %d capture.", "Keywords saved for %d captures.", r.anzahl),
		r.anzahl), false
	if r.anzahl < n {
		text = fmt.Sprintf(i18n.T("Keywords saved for %d of %d captures. Could not save the others: %v"), r.anzahl, n,
			fehlerGrund(r.err))
		fehler = true
	}
	if r.offenBleibt {
		text += " " + i18n.T("The open capture was left out.")
	}
	e.melde(text, fehler)
	if e.unten.v != nil {
		for _, rel := range r.rels {
			e.unten.v.Vergiss(rel)
		}
	}
}
