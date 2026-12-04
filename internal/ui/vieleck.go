// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"math"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/render"
)

// Vieleck im Editor (ADR-0065 Punkte 2 und 3): dieselben Teile wie der Renderer (Füllung im Umriss der Ecken nach der
// Windungszahl, Strich aus render.ZerlegeVieleck), je Bereich beschnitten wie die Ellipse; dazu die Form im Aufbau mit
// Gummilinie und Ecken.

// zeichneVieleck zeichnet v; an bildet Originalpunkte ab, vorschau zeichnet ohne Bereiche (Ebenenliste). Zerlegung,
// aufgezeichnete Pfade und Bereiche kommen aus dem Merker (F-1471), solange v dem Wert nach gleich bleibt.
func (e *editor) zeichneVieleck(gtx layout.Context, v document.Vieleck, an func(document.Punkt) f32.Point, vorschau bool) {
	if len(v.Punkte()) < 3 {
		return
	}
	if v.ID == 0 { // ohne Kennung (Form im Aufbau): nicht merken, sie ändert sich mit jedem Zeigerschritt
		e.vieleckDirekt(gtx, v, an, vorschau)
		return
	}
	b := e.vieleckFuer(gtx, v, vorschau)
	if vorschau {
		if v.Fuellung.A > 0 {
			fuelleTeile(gtx, [][]document.Punkt{v.Punkte()}, v.Fuellung, an)
		}
		if b.strichDa {
			fuelleTeile(gtx, b.sz.Teile, v.Strich.Farbe, an)
		}
		return
	}
	fl, st := e.vieleckStuecke(b)
	if v.Fuellung.A > 0 {
		e.spieleJeStueck(gtx, fl, b.fuell)
	}
	if b.strichDa {
		e.spieleJeStueck(gtx, st, b.strich)
	}
}

// vieleckDirekt zeichnet v ohne Merker (Form im Aufbau).
func (e *editor) vieleckDirekt(gtx layout.Context, v document.Vieleck, an func(document.Punkt) f32.Point, vorschau bool) {
	pts := v.Punkte()
	if v.Fuellung.A > 0 {
		umriss := [][]document.Punkt{pts}
		e.jeStueck(gtx, document.VieleckHuelle(pts), 1, an, vorschau, func(abb func(document.Punkt) f32.Point) {
			fuelleTeile(gtx, umriss, v.Fuellung, abb)
		})
	}
	if v.Strich.Breite > 0 && v.Strich.Farbe.A > 0 {
		sz := render.ZerlegeVieleck(pts, v.Strich)
		var stuecke []document.Stueck
		if !vorschau {
			for _, st := range e.s.D.StreckenStuecke(sz.Zug, sz.Zu, sz.Suche) {
				stuecke = append(stuecke, st.Stueck)
			}
		}
		e.jeStueckIn(gtx, stuecke, an, vorschau, func(abb func(document.Punkt) f32.Point) {
			fuelleTeile(gtx, sz.Teile, v.Strich.Farbe, abb)
		})
	}
}

// zeichneVieleckEntwurf zeichnet die Form im Aufbau in Ansichtskoordinaten (die Abbildung liegt auf dem Stapel): ab
// drei Ecken gefüllt und geschlossen wie das fertige Vieleck, mit zwei Ecken der Strich der ersten Seite bis zum Zeiger.
func (e *editor) zeichneVieleckEntwurf(gtx layout.Context) {
	v, _, ok := e.s.VieleckEntwurf()
	if !ok {
		return
	}
	d := e.s.D
	an := func(p document.Punkt) f32.Point {
		q := d.ZuAnsicht(p)
		return f32.Pt(float32(q.X), float32(q.Y))
	}
	pts := v.Punkte()
	switch {
	case document.VieleckFormGueltig(pts):
		e.zeichneVieleck(gtx, v, an, true)
	case len(pts) >= 2 && v.Strich.Breite > 0 && v.Strich.Farbe.A > 0:
		st := v.Strich
		st.Art = document.StrichVoll
		fuelleTeile(gtx, render.ZerlegeStrich(pts, st).Teile, st.Farbe, an)
	}
}

// zeichneVieleckEcken zeichnet die gesetzten Ecken der Form im Aufbau als kleine Quadrate (Fensterkoordinaten); die
// erste ist größer, sobald ein Klick auf sie die Form schließt (drei Ecken).
func (e *editor) zeichneVieleckEcken(gtx layout.Context) {
	v, gesetzt, ok := e.s.VieleckEntwurf()
	if !ok || gesetzt == 0 {
		return
	}
	pts := v.Punkte()[:gesetzt]
	for i, p := range pts {
		q := e.s.Abb.ZuFenster(e.s.D.ZuAnsicht(p))
		m := image.Pt(int(math.Round(q.X)), int(math.Round(q.Y)))
		h := gtx.Dp(3)
		if i == 0 && gesetzt >= 3 {
			h = int(canvas.FangWeite) // die Fangweite des Schließens in Fensterpixeln
		}
		r := image.Rect(m.X-h, m.Y-h, m.X+h, m.Y+h)
		if i == 0 && gesetzt >= 3 {
			rahmen(gtx.Ops, r, gtx.Dp(2), farbeAuswahl)
			continue
		}
		paint.FillShape(gtx.Ops, farbeText, clip.Rect(r).Op())
		rahmen(gtx.Ops, r, gtx.Dp(1), farbeAuswahl)
	}
}
