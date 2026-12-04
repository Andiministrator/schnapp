// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/color"
	"math"
	"testing"

	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

// vieleckFenster rechnet einen Bildpunkt in Fensterpixel des Laufs um (Leinwand samt Ursprung).
func vieleckFenster(l *menueLauf, p document.Punkt) image.Point {
	q := l.e.s.Abb.ZuFenster(l.e.s.D.ZuAnsicht(p))
	return image.Pt(int(math.Round(q.X)), int(math.Round(q.Y))).Add(l.e.leinwandUrsprung)
}

// ADR-0065 Punkt 3 im Fenster (F-1472, Handmutanten H4 und H5): Eine Zeigerbewegung ohne Druck setzt die Gummilinie,
// die Rücktaste nimmt die letzte Ecke der Form im Aufbau weg.
func TestVieleckRuecktasteUndGummilinieImFenster(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 800))
	l.e.s.SetzeWerkzeug(canvas.WerkzeugVieleck)
	l.e.s.SchalteEinrasten() // ohne Einrasten: die Ecken liegen genau am Zeiger
	l.setle()
	for _, p := range []document.Punkt{document.Pt(3, 3), document.Pt(30, 3), document.Pt(30, 20)} {
		l.klick(vieleckFenster(l, p))
	}
	if l.e.s.VieleckEcken() != 3 {
		t.Fatalf("Ecken nach drei Klicks: %d", l.e.s.VieleckEcken())
	}
	l.maus(pointer.Move, vieleckFenster(l, document.Pt(10, 27)), 0)
	l.setle()
	v, gesetzt, ok := l.e.s.VieleckEntwurf()
	if !ok || gesetzt != 3 || len(v.Punkte()) != 4 {
		t.Fatalf("Gummilinie: ok %v, gesetzt %d, Punkte %d (Soll 4 mit dem Zeiger)", ok, gesetzt, len(v.Punkte()))
	}
	if z := v.Punkte()[3]; z.Minus(document.Pt(10, 27)).Laenge() > 0.5 {
		t.Errorf("Gummilinie endet bei %v, Soll am Zeiger (10,27)", z)
	}
	l.taste(key.NameDeleteBackward, 0)
	if l.e.s.VieleckEcken() != 2 || len(l.e.s.D.Objekte()) != 1 {
		t.Errorf("Rücktaste: %d Ecken, %d Objekte (Soll 2 und nur der Text)", l.e.s.VieleckEcken(), len(l.e.s.D.Objekte()))
	}
}

// F-1466: Kopieren (Strg+C ohne Auswahl) übernimmt die Form im Aufbau, wie Speichern und Werkzeugwechsel.
func TestVieleckKopierenUebernimmt(t *testing.T) {
	halterAttrappe(t, nil)
	e := testEditor(t)
	n := len(e.s.D.Objekte())
	e.s.SetzeWerkzeug(canvas.WerkzeugVieleck)
	e.s.SetzeAlt(true)
	for _, p := range []document.Punkt{document.Pt(5, 5), document.Pt(30, 5), document.Pt(30, 25)} {
		q := e.s.Abb.ZuFenster(e.s.D.ZuAnsicht(p))
		e.s.Druecken(q, canvas.TastePrimaer)
		e.s.Loslassen(q)
	}
	e.kopieren(layout.Context{})
	if e.s.VieleckLaeuft() || len(e.s.D.Objekte()) != n+1 {
		t.Errorf("Kopieren: Form läuft %v, Objekte %d (Soll %d)", e.s.VieleckLaeuft(), len(e.s.D.Objekte()), n+1)
	}
}

// F-1471: Der Editor merkt die Zerlegung jedes Vielecks; ein zweites Bild ohne Änderung zerlegt nichts neu, ein
// geändertes Vieleck wird neu zerlegt, ein entferntes aufgeräumt.
func TestVieleckMerkerZweitesBild(t *testing.T) {
	i18n.Setze(nil)
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 400, 300)))
	if err != nil {
		t.Fatal(err)
	}
	var ids []int
	for i := range 5 {
		x := float64(20 + 70*i)
		id, err := d.Hinzufuegen(document.NeuesVieleck([]document.Punkt{document.Pt(x, 20), document.Pt(x+50, 30),
			document.Pt(x+20, 200)}, document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 4},
			color.NRGBA{B: 200, A: 255}))
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	e := &editor{s: canvas.NeueSitzung(d)}
	a := headlessBild(t, image.Pt(400, 300), func(gtx layout.Context) { e.zeichneObjekte(gtx) })
	b := headlessBild(t, image.Pt(400, 300), func(gtx layout.Context) { e.zeichneObjekte(gtx) })
	if e.vieleckNeu != 5 {
		t.Errorf("zwei Bilder: %d Zerlegungen, Soll 5", e.vieleckNeu)
	}
	if string(a.Pix) != string(b.Pix) {
		t.Error("das zweite Bild aus dem Merker sieht anders aus als das erste")
	}
	o, _ := d.Objekt(ids[2])
	if err := d.Ersetzen(canvas.Verschiebe(o, document.Pt(5, 0))); err != nil {
		t.Fatal(err)
	}
	if err := d.Entfernen(ids[0]); err != nil {
		t.Fatal(err)
	}
	headlessBild(t, image.Pt(400, 300), func(gtx layout.Context) { e.zeichneObjekte(gtx) })
	if e.vieleckNeu != 6 || len(e.vieleck) != 4 {
		t.Errorf("geändert und entfernt: %d Zerlegungen (Soll 6), %d gemerkt (Soll 4)", e.vieleckNeu, len(e.vieleck))
	}
}
