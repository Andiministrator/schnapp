// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"slices"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/render"
)

// Vielecke auf der Leinwand (F-1471, ADR-0065 Nachtrag 2): wie die Freihand-Striche (freihandmerker.go, F-1038) merkt
// der Editor je Objekt die Zerlegung des Strichs und die aufgezeichneten Pfade von Füllung und Strich, solange das
// Objekt dem Wert nach gleich bleibt (document.Gleich), und die Bereiche zwischen den Nähten, solange die Ansicht gleich
// bleibt. Ohne Merker zerlegte er jedes Vieleck in jedem Bild neu (50 Vielecke zu 1024 Ecken: rund 40 ms je Bild).

// vieleckSpeicher begrenzt die geschätzten Bytes aller gemerkten Vielecke. Variable nur für Tests.
var vieleckSpeicher = 64 << 20

// vieleckBild ist ein gemerktes Vieleck; ein geändertes bekommt ein neues (nie ops.Reset, wie freihandBild).
type vieleckBild struct {
	o             document.Vieleck
	sz            render.StrichZerlegung
	strichDa      bool
	fuellOps      op.Ops
	strichOps     op.Ops
	fuell, strich op.CallOp // im Original aufgezeichnet
	fuellSt       []document.Stueck
	strichSt      []document.Stueck
	ansicht       schattenAnsicht
	stueckeDa     bool
	bytes, runde  int
}

// vieleckFuer liefert das gemerkte Vieleck v (Schlüssel wie bei Freihand: Leinwand und Vorschau getrennt) und zerlegt
// es neu, wenn es sich geändert hat.
func (e *editor) vieleckFuer(gtx layout.Context, v document.Vieleck, vorschau bool) *vieleckBild {
	schl := freihandSchluessel{v.ID, vorschau}
	if e.vieleck == nil {
		e.vieleck = map[freihandSchluessel]*vieleckBild{}
	}
	if b, ok := e.vieleck[schl]; ok && document.Gleich(b.o, v) {
		b.runde = e.vieleckRunde
		return b
	} else if ok {
		e.vieleckBytes -= b.bytes
		delete(e.vieleck, schl)
	}
	e.vieleckNeu++
	b := &vieleckBild{o: v, runde: e.vieleckRunde, strichDa: v.Strich.Breite > 0 && v.Strich.Farbe.A > 0}
	g := gtx
	if v.Fuellung.A > 0 {
		g.Ops = &b.fuellOps
		m := op.Record(g.Ops)
		fuelleTeile(g, [][]document.Punkt{v.Punkte()}, v.Fuellung, punktF32)
		b.fuell = m.Stop()
	}
	b.bytes = len(v.Punkte()) * freihandBytesJePunkt
	if b.strichDa {
		b.sz = render.ZerlegeVieleck(v.Punkte(), v.Strich)
		g.Ops = &b.strichOps
		m := op.Record(g.Ops)
		fuelleTeile(g, b.sz.Teile, v.Strich.Farbe, punktF32)
		b.strich = m.Stop()
		for _, t := range b.sz.Teile {
			b.bytes += len(t) * freihandBytesJePunkt
		}
	}
	e.vieleckVerdraengen(b.bytes)
	e.vieleck[schl] = b
	e.vieleckBytes += b.bytes
	return b
}

// vieleckStuecke liefert die Bereiche von Füllung und Strich, gemerkt für die laufende Ansicht.
func (e *editor) vieleckStuecke(b *vieleckBild) (fuell, strich []document.Stueck) {
	d := e.s.D
	ansicht := schattenAnsicht{d: d, zuschnitt: d.Zuschnitt(), streifen: d.Streifen(), kante: d.Kante()}
	if b.stueckeDa && b.ansicht.gleich(ansicht) {
		return b.fuellSt, b.strichSt
	}
	b.fuellSt, b.strichSt, b.ansicht, b.stueckeDa = nil, nil, ansicht, true
	if b.o.Fuellung.A > 0 {
		h := document.VieleckHuelle(b.o.Punkte())
		b.fuellSt = d.Stuecke(document.Rechteck{Min: h.Min.Minus(document.Pt(1, 1)), Max: h.Max.Plus(document.Pt(1, 1))})
	}
	if b.strichDa {
		for _, st := range d.StreckenStuecke(b.sz.Zug, b.sz.Zu, b.sz.Suche) {
			b.strichSt = append(b.strichSt, st.Stueck)
		}
	}
	return b.fuellSt, b.strichSt
}

// vieleckVerdraengen macht Platz für neu Bytes: die am längsten nicht gezeichneten fallen weg, keins aus dem laufenden
// Bild.
func (e *editor) vieleckVerdraengen(neu int) {
	if e.vieleckBytes+neu <= vieleckSpeicher {
		return
	}
	alt := make([]freihandSchluessel, 0, len(e.vieleck))
	for id, b := range e.vieleck {
		if b.runde < e.vieleckRunde {
			alt = append(alt, id)
		}
	}
	slices.SortFunc(alt, func(a, b freihandSchluessel) int { return e.vieleck[a].runde - e.vieleck[b].runde })
	for _, id := range alt {
		if e.vieleckBytes+neu <= vieleckSpeicher {
			break
		}
		e.vieleckBytes -= e.vieleck[id].bytes
		delete(e.vieleck, id)
	}
}

// vieleckAufraeumen verwirft nach jedem Bild die Vielecke von Objekten, die es nicht mehr gibt, und beginnt die nächste
// Runde.
func (e *editor) vieleckAufraeumen() {
	e.vieleckRunde++
	for id, b := range e.vieleck {
		if _, ok := e.s.D.Objekt(id.id); !ok {
			e.vieleckBytes -= b.bytes
			delete(e.vieleck, id)
		}
	}
}
