// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Auswahlliste „Format“ der Export- und der Web-Tafel (ADR-0025 Nachtrag 8 Punkt 1): eine Liste der Menü-Mechanik
// (listeTafelWahl) wie die Auswahllisten der Einstellungstafel, Anker am Feld der offenen Tafel, Einträge mit tu. Die
// Tafeln sind modal und nie zugleich offen; die Liste gehört der, die offen ist.

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/export"
)

// tafelWahlOeffnen öffnet die Liste der Formate der offenen Tafel; per Tastatur steht der Fokus auf dem gewählten
// Format, sonst auf keinem Eintrag (wie die Einstellungstafel).
func (e *editor) tafelWahlOeffnen(perTaste bool) {
	if !e.ex.offen && !e.web.offen {
		return
	}
	e.menueOeffne(listeTafelWahl, perTaste)
	if !perTaste || !e.menue.offen {
		return
	}
	for i, en := range e.menueEintraege() {
		if en.aktiv {
			e.menue.cursor, e.menue.fokusNach = i, &e.menue.eintraege[i]
		}
	}
}

// tafelWahlListe sind die Einträge der offenen Liste (menueEintraegeVon): die Formate der Export- bzw. der Web-Tafel,
// das gewählte markiert. Die Wirkung (tu) wählt das Format und zeichnet neu; das Kodieren startet die Tafel im
// nächsten Bild (exportTafelArbeit bzw. webTafelArbeit).
func (e *editor) tafelWahlListe() []menueEintrag {
	var en []menueEintrag
	switch {
	case e.ex.offen:
		for _, f := range export.Formate {
			en = append(en, menueEintrag{text: formatName(f), an: true, aktiv: f == e.ex.v.format,
				tu: func(gtx layout.Context) {
					if e.ex.offen {
						e.ex.setzeFormat(f)
						gtx.Execute(op.InvalidateCmd{})
					}
				}})
		}
	case e.web.offen:
		for f := range webFormatAnzahl {
			en = append(en, menueEintrag{text: f.name(), an: true, aktiv: f == e.web.v.format,
				tu: func(gtx layout.Context) {
					if e.web.offen {
						e.web.setzeFormat(f)
						gtx.Execute(op.InvalidateCmd{})
					}
				}})
		}
	}
	return en
}

// tafelWahlAnker ist das Feld „Format“ der offenen Tafel (Fensterpixel beim letzten Zeichnen).
func (e *editor) tafelWahlAnker() image.Rectangle {
	switch {
	case e.ex.offen:
		return e.ex.rahmen[ezFormat]
	case e.web.offen:
		return e.web.rahmen[wzFormat]
	}
	return image.Rectangle{}
}

// tafelWahlKnopf ist der Knopf des Felds „Format“ der offenen Tafel.
func (e *editor) tafelWahlKnopf() *widget.Clickable {
	if e.web.offen && !e.ex.offen {
		return &e.web.knopf[wzFormat]
	}
	return &e.ex.knopf[ezFormat]
}

// tafelWahlZu schließt eine offene Liste der Formate, wenn ihre Tafel schließt (wie einstellungenSchliessen).
func (e *editor) tafelWahlZu() {
	if e.menue.offen && e.menue.welches == listeTafelWahl {
		e.menue.offen, e.menue.fokusNach = false, nil
	}
}
