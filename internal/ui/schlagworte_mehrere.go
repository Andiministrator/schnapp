// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/library"
	"github.com/Andiministrator/schnapp/internal/libview"
)

// Schlagworte für mehrere markierte Aufnahmen der vollen Ansicht (ADR-0036 Zusatz Karte #373 Teil c): F2 oder
// „Edit keywords of N captures“ im Kontextmenü an einer markierten Vorschau öffnen ein leeres Feld unter ihr; „wort“ fügt allen hinzu,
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

// bibSchlagworteMehrereUebernehmen schreibt die Änderung des Felds für die gemerkten Aufnahmen im Hintergrund, aber
// nur für die, die jetzt noch gezeigt und markiert sind (wie nochMarkiert, F-887; F-1141). Gerechnet wird am Stand der
// Datei (library.AendereSchlagworte), nicht an der Liste der Ansicht; eine Aufnahme ohne Änderung wird nicht neu
// geschrieben.
func (e *editor) bibSchlagworteMehrereUebernehmen() {
	b := &e.bibl
	eingabe, offen := b.worte, b.mehrereOffen
	var rels []string
	for _, rel := range b.mehrere {
		if b.r.Stelle(rel) >= 0 && b.r.Markierung().Enthaelt(rel) {
			rels = append(rels, rel)
		}
	}
	b.bearbeite, b.mehrere, b.mehrereOffen = "", nil, false
	if len(rels) == 0 {
		e.melde(i18n.T("The selection changed while editing; no keywords were saved."), false)
		return
	}
	bib, um := e.bib.Bibliothek, e.bib.UmDatei
	e.bibArbeitenMit(bibArbeit{worteMehrere: true, rels: rels, offenBleibt: offen}, func(a *bibArbeit) {
		for _, rel := range rels {
			geaendert := false
			setze := func() error {
				var err error
				_, geaendert, err = bib.AendereSchlagworte(rel, func(alt []string) ([]string, bool) {
					return libview.AendereSchlagworte(alt, eingabe)
				})
				return err
			}
			var err error
			if um != nil { // die Rettungskopie bleibt anwendbar (F-703)
				err = um(filepath.Join(bib.Orte.Ablage, filepath.FromSlash(rel)), setze)
			} else {
				err = setze()
			}
			switch {
			case err == nil && !geaendert:
				a.unveraendert++
			case err == nil:
				a.anzahl++
			case errors.Is(err, library.ErrIndex): // geschrieben, nur der Index nicht (wie F-678)
				a.anzahl++
				a.index = true
			case a.err == nil:
				a.err = err
			}
		}
	})
}

// schlagworteMehrereFertig meldet das Ende (bibliothekArbeitFertig).
func (e *editor) schlagworteMehrereFertig(r bibArbeit) {
	n := len(r.rels)
	text, fehler := fmt.Sprintf(i18n.N("Keywords saved for %d capture.", "Keywords saved for %d captures.", r.anzahl),
		r.anzahl), false
	if r.anzahl == 0 && r.unveraendert == n { // nichts zu ändern (F-1141, K-6)
		text = i18n.T("No keywords changed.")
	}
	if r.anzahl+r.unveraendert < n {
		text = fmt.Sprintf(i18n.T("Keywords saved for %d of %d captures. Could not save the others: %v"),
			r.anzahl+r.unveraendert, n, fehlerGrund(r.err))
		fehler = true
	}
	if r.offenBleibt {
		text += " " + i18n.T("The open capture was left out.")
	}
	e.melde(text, fehler)
	if r.index || r.anzahl+r.unveraendert < n {
		e.abgleichAnfordern() // Index nachführen bzw. fehlende austragen (F-672, F-678)
	}
	if e.unten.v != nil {
		for _, rel := range r.rels {
			e.unten.v.Vergiss(rel)
		}
	}
}
