// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Ein Vorschau-Rendern zugleich für Druck- und Exporttafel (ADR-0057 Nachtrag 4, F-1533): Schließen und Wiederöffnen
// stapelte vorher Renderläufe samt Abzug. Jetzt gehört das Rendern dem Fenster (editor.vl), nicht der Tafel. Öffnet
// eine Tafel, während eins läuft, hängt sie sich an, wenn es dasselbe Dokument im selben Stand ist; sonst wartet ihr
// Abzug, bis das laufende endet (vorschauWeiter startet ihn dann). Ein Ergebnis, auf das keine offene Tafel wartet,
// fällt weg.

import (
	"github.com/Andiministrator/schnapp/internal/document"
)

// vorschauStand kennzeichnet, was gerendert wird: Dokument des Fensters und sein Verlaufsstand.
type vorschauStand struct {
	dok   *document.Dokument
	stand uint64
}

// vorschauLauf ist das laufende Rendern des Fensters.
type vorschauLauf struct {
	ch    chan druckVorschau // Ergebnis (gepuffert); nil: keins läuft
	nr    int                // Nummer des laufenden bzw. letzten Renderns (ab 1)
	stand vorschauStand
	d     *document.Dokument // Abzug, der gerendert wird
}

// tafelVorschau ist der Teil einer Tafel, der auf ihr Bild wartet.
type tafelVorschau struct {
	nr    int           // Nummer des Renderns, auf das die Tafel wartet; 0: keins
	neu   bool          // ihr Abzug wartet, bis das laufende Rendern endet
	stand vorschauStand // Stand ihres Abzugs
}

// wartet meldet, ob die Tafel noch auf ihr Bild wartet.
func (v tafelVorschau) wartet() bool { return v.nr != 0 || v.neu }

// vorschauTafel verbindet eine Tafel mit dem Lauf (Druck- und Exporttafel).
type vorschauTafel struct {
	offen   bool
	d       *document.Dokument
	vorlage **druckVorschau
	v       *tafelVorschau
}

// vorschauTafeln sind die Tafeln, die gerenderte Bilder bekommen.
func (e *editor) vorschauTafeln() [3]vorschauTafel {
	return [3]vorschauTafel{
		{e.dt.offen, e.dt.d, &e.dt.vorlage, &e.dt.vv},
		{e.ex.offen, e.ex.d, &e.ex.vorlage, &e.ex.vv},
		{e.web.offen, e.web.d, &e.web.vorlage, &e.web.vv}, // Web-Tafel (ADR-0069 Punkt 6)
	}
}

// vorschauFuer gibt einer öffnenden Tafel ihren Abzug: das laufende Rendern, wenn es zum jetzigen Stand gehört (kein
// zweiter Abzug), sonst einen neuen Abzug, der sofort oder nach dem laufenden gerendert wird.
func (e *editor) vorschauFuer() (*document.Dokument, tafelVorschau, error) {
	s := vorschauStand{dok: e.s.D, stand: e.s.D.Stand()}
	if e.vl.ch != nil && e.vl.stand == s {
		return e.vl.d, tafelVorschau{nr: e.vl.nr, stand: s}, nil
	}
	d, err := e.s.D.Abzug()
	if err != nil {
		return nil, tafelVorschau{}, err
	}
	v := tafelVorschau{stand: s, neu: true}
	if e.vl.ch == nil {
		v = tafelVorschau{stand: s, nr: e.vorschauStarten(d, s)}
	}
	return d, v, nil
}

// vorschauStarten rendert den Abzug d in einer Goroutine (es läuft keins); Rückgabe: seine Nummer.
func (e *editor) vorschauStarten(d *document.Dokument, s vorschauStand) int {
	ch := make(chan druckVorschau, 1)
	e.vl.nr++
	e.vl.ch, e.vl.stand, e.vl.d = ch, s, d
	wecker := e.wecker
	go func() {
		ch <- vorschauRendern(d)
		if wecker != nil {
			wecker.Anfordern()
		}
	}()
	return e.vl.nr
}

// vorschauWeiter holt ein fertiges Bild ab und gibt es der offenen Tafel, die darauf wartet; danach startet es das
// Rendern einer wartenden Tafel. Läuft in jedem Bild (vor den Tafeln).
func (e *editor) vorschauWeiter() {
	if e.vl.ch != nil {
		select {
		case v := <-e.vl.ch:
			// Auch den Stand freigeben: er hält das Dokument samt Verlauf, nach einem Wechsel das verlassene (F-1534).
			e.vl.ch, e.vl.d, e.vl.stand = nil, nil, vorschauStand{}
			for _, t := range e.vorschauTafeln() {
				if t.offen && t.v.nr == e.vl.nr {
					*t.vorlage, t.v.nr = &v, 0
					if v.err != nil {
						diagnoseEditor("Vorschau: %v", v.err)
					}
				}
			}
		default:
		}
	}
	if e.vl.ch != nil {
		return
	}
	for _, t := range e.vorschauTafeln() {
		if t.offen && t.v.neu && t.d != nil {
			t.v.nr, t.v.neu = e.vorschauStarten(t.d, t.v.stand), false
			return
		}
	}
}
