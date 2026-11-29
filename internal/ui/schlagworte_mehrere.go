// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/library"
	"github.com/Andiministrator/schnapp/internal/libview"
)

// Schlagworte für mehrere markierte Aufnahmen der vollen Ansicht (ADR-0036 Zusatz Karte #373 Teil c): F2 oder
// „Edit keywords of N captures“ im Kontextmenü an einer markierten Vorschau öffnen ein leeres Feld unter ihr; „wort“ fügt allen hinzu,
// „-wort“ entfernt es (libview.AendereSchlagworte). Die offene Aufnahme ist ausgenommen wie beim einzelnen F2.

// bibSchlagworteMehrereBeginnen öffnet das Feld für die markierten Aufnahmen rels an der Stelle i (Fokus). Liefert, ob
// es geöffnet ist. Gemerkt werden alle markierten, auch die offene: Welche ausgenommen ist, entscheidet erst das Enter
// (F-1150 V-5.2); ist jetzt nur die offene markiert, öffnet sich kein Feld.
func (e *editor) bibSchlagworteMehrereBeginnen(i int, rels []string) bool {
	b := &e.bibl
	if len(e.bibOhneOffene(rels)) == 0 {
		e.melde(i18n.T("The keywords of the open capture cannot be changed here. Open another one first."), false)
		return false
	}
	b.ziel, b.bearbeite, b.worte, b.mehrere = bibZielRaster, b.r.Eintraege()[i].Pfad, "", slices.Clone(rels)
	return true
}

// bibOhneOffene liefert rels ohne die Aufnahme, die jetzt offen ist (ihre Datei schreibt der Editor).
func (e *editor) bibOhneOffene(rels []string) []string {
	ohne, _ := e.bibOhneOffeneMit(rels)
	return ohne
}

// bibOhneOffeneMit wie bibOhneOffene; offen meldet, ob eine ausgenommen wurde.
func (e *editor) bibOhneOffeneMit(rels []string) (ohne []string, offen bool) {
	for _, rel := range rels {
		if j := e.bibl.r.Stelle(rel); j >= 0 && e.bibIstOffen(j) {
			offen = true
			continue
		}
		ohne = append(ohne, rel)
	}
	return ohne, offen
}

// bibSchlagworteMehrereUebernehmen schreibt die Änderung des Felds für die gemerkten Aufnahmen im Hintergrund, aber
// nur für die, die jetzt noch gezeigt und markiert sind (wie nochMarkiert, F-887; F-1141), ohne die jetzt offene
// (F-1150 V-5.2). Gerechnet wird am Stand der Datei (library.AendereSchlagworte), nicht an der Liste der Ansicht; eine
// Aufnahme ohne Änderung wird nicht neu geschrieben.
func (e *editor) bibSchlagworteMehrereUebernehmen() {
	b := &e.bibl
	eingabe := b.worte
	var markiert []string
	for _, rel := range b.mehrere {
		if b.r.Stelle(rel) >= 0 && b.r.Markierung().Enthaelt(rel) {
			markiert = append(markiert, rel)
		}
	}
	rels, offen := e.bibOhneOffeneMit(markiert)
	if len(rels) > 0 && !e.schlagworteBestaetigt(rels, eingabe) {
		return // Rückfrage steht in der Fußzeile, das Feld bleibt offen (F-1142)
	}
	e.feldSchliessen() // auch eine Rückfrage, deren Menge inzwischen leer ist (Kritik 7318134 K-5)
	switch {
	case len(markiert) == 0:
		e.melde(i18n.T("The selection changed while editing; no keywords were saved."), false)
		return
	case len(rels) == 0:
		e.melde(i18n.T("The keywords of the open capture cannot be changed here. Open another one first."), false)
		return
	}
	bib, um := e.bib.Bibliothek, e.bib.UmDatei
	abbruch := new(atomic.Bool)
	b.abbruch = abbruch
	if len(rels) >= schlagworteRueckfrageAb {
		e.melde(fmt.Sprintf(i18n.T("Saving keywords for %d captures… Press Esc to stop."), len(rels)), false)
	}
	e.bibArbeitenMit(bibArbeit{worteMehrere: true, rels: rels, offenBleibt: offen}, func(a *bibArbeit) {
		for _, rel := range rels {
			if abbruch.Load() { // Esc: zwischen zwei Aufnahmen anhalten, die übrigen bleiben unberührt (F-1142)
				a.abgebrochen = true
				return
			}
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
			default:
				a.fehlgeschlagen++
				if a.err == nil {
					a.err = err
				}
			}
		}
	})
}

// schlagworteRueckfrageAb ist die Zahl markierter Aufnahmen, ab der Schlagworte für mehrere eine Bestätigung verlangen
// (F-1142): Jede Arbeitsdatei wird neu geschrieben, nicht rückholbar, gemessen 0,12 s je Aufnahme bei 1920×1080 und
// 0,55 s bei 4K. Wie beim Papierkorb vieler (papierkorbRueckfrageAb).
var schlagworteRueckfrageAb = 20 // Variable: Tests setzen eine kleinere Schwelle

// schlagworteBestaetigt meldet, ob die Schlagworte für rels mit eingabe jetzt geschrieben werden dürfen: ab
// schlagworteRueckfrageAb erst nach einem zweiten Enter mit derselben Menge und Eingabe, nach der Sperre und innerhalb
// der Frist (gleiche Mechanik wie papierkorbBestaetigt). Die Rückfrage steht haltend in der Fußzeile.
func (e *editor) schlagworteBestaetigt(rels []string, eingabe string) bool {
	r := &e.bibl.rueckfrage
	jetzt := leisteUhr()
	gleich := r.worte && r.eingabe == eingabe && slices.Equal(r.rels, rels) && jetzt.Before(r.bis)
	if gleich && jetzt.Before(r.ab) { // Tastenwiederholung oder Doppeltipp (wie F-1143)
		r.ab, r.bis = jetzt.Add(papierkorbBestaetigtSperre), jetzt.Add(papierkorbBestaetigtFrist)
		return false
	}
	e.rueckfrageVergessen()
	if len(rels) < schlagworteRueckfrageAb || gleich {
		return true
	}
	r.rels, r.ab, r.bis, r.worte, r.eingabe = slices.Clone(rels), jetzt.Add(papierkorbBestaetigtSperre),
		jetzt.Add(papierkorbBestaetigtFrist), true, eingabe
	e.meldeRueckfrage(fmt.Sprintf(i18n.T("Change the keywords of %d captures? Each file is rewritten. Press Enter again within 10 seconds to confirm."),
		len(rels)))
	return false
}

// schlagworteMehrereFertig meldet das Ende (bibliothekArbeitFertig). Als gespeichert zählen nur neu geschriebene;
// unveränderte und gescheiterte nennt die Meldung getrennt (F-1150 V-5.1).
func (e *editor) schlagworteMehrereFertig(r bibArbeit) {
	e.bibl.abbruch = nil
	n := len(r.rels)
	gespeichert := fmt.Sprintf(i18n.N("Keywords saved for %d capture.", "Keywords saved for %d captures.", r.anzahl), r.anzahl)
	var teile []string
	fehler := r.fehlgeschlagen > 0
	if r.abgebrochen { // Esc: Zwischenstand, die übrigen wurden nicht versucht (F-1142)
		teile = append(teile, fmt.Sprintf(i18n.N("Stopped after %d of %d capture; the others are unchanged.",
			"Stopped after %d of %d captures; the others are unchanged.", n), r.anzahl+r.unveraendert+r.fehlgeschlagen, n))
	}
	switch {
	case r.anzahl > 0:
		teile = append(teile, gespeichert)
	case !r.abgebrochen && !fehler: // nichts zu ändern (F-1141, K-6)
		teile = append(teile, i18n.T("No keywords changed."))
	}
	if fehler {
		teile = append(teile, fmt.Sprintf(i18n.N("Could not save keywords for %d of %d capture: %v.",
			"Could not save keywords for %d of %d captures: %v.", n), r.fehlgeschlagen, n,
			strings.TrimRight(fehlerGrund(r.err), ".")))
	}
	text := strings.Join(teile, " ")
	if r.offenBleibt {
		text += " " + i18n.T("The open capture was left out.")
	}
	e.melde(text, fehler)
	if r.index || fehler {
		e.abgleichAnfordern() // Index nachführen bzw. fehlende austragen (F-672, F-678)
	}
	if e.unten.v != nil {
		for _, rel := range r.rels {
			e.unten.v.Vergiss(rel)
		}
	}
}
