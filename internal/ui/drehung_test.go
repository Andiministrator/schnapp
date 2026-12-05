// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/color"
	"math"
	"strings"
	"testing"

	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

// drehLauf: Menülauf mit einem gewählten Kasten in der Bildmitte (ADR-0062 Punkt 5).
func drehLauf(t *testing.T) (*menueLauf, int) {
	t.Helper()
	l := neuerMenueLauf(t, image.Pt(1200, 900))
	k, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(14, 12), document.Pt(26, 20)),
		Fuellung: color.NRGBA{R: 200, A: 255}})
	if err != nil {
		t.Fatal(err)
	}
	l.e.s.WaehleEbene(k)
	l.setle()
	return l, k
}

func (l *menueLauf) winkel(id int) float64 {
	o, _ := l.e.s.D.Objekt(id)
	return document.WinkelVon(o)
}

// Strg+R und Strg+Alt+R drehen um 90°, die Fußzeile nennt den Winkel; das Menü Ebene trägt die drei Einträge; bei
// mehreren gewählten drehen sie alle gemeinsam (ADR-0062 Nachtrag 6).
func TestDrehenKuerzelUndMenue(t *testing.T) {
	l, k := drehLauf(t)
	l.fokusiere(l.e)
	l.taste("R", key.ModShortcut)
	if w := l.winkel(k); w != 90 {
		t.Fatalf("Strg+R: %v°", w)
	}
	if !strings.Contains(l.e.meldung.Text, "90") {
		t.Errorf("Fußzeile: %q", l.e.meldung.Text)
	}
	l.taste("R", key.ModShortcut|key.ModAlt)
	l.taste("R", key.ModShortcut|key.ModAlt)
	if w := l.winkel(k); w != -90 {
		t.Fatalf("Strg+Alt+R: %v°", w)
	}
	var texte []string
	for _, en := range l.e.menueEintraegeVon(menueEbene) {
		switch en.akt {
		case aktDrehenRechts, aktDrehenLinks, aktDrehungZuruecksetzen:
			if !en.an {
				t.Errorf("%s grau", en.text)
			}
			texte = append(texte, en.text)
		}
	}
	if len(texte) != 3 {
		t.Fatalf("Menü Ebene: %v", texte)
	}
	l.e.fuehreAus(l.gtx(), aktDrehungZuruecksetzen, true)
	if l.winkel(k) != 0 {
		t.Error("Reset rotation")
	}
	l.e.s.WaehleAlle()
	if l.e.s.AnzahlGewaehlt() < 2 {
		t.Fatal("nicht mehrere gewählt")
	}
	for _, en := range l.e.menueEintraegeVon(menueEbene) {
		if (en.akt == aktDrehenRechts || en.akt == aktDrehenLinks) && !en.an {
			t.Errorf("mehrere gewählt: %s grau (%q)", en.text, en.erklaerung)
		}
	}
	l.taste("R", key.ModShortcut) // mehrere drehen gemeinsam (ADR-0062 Nachtrag 6)
	if l.winkel(k) != 90 || l.winkel(l.id) != 90 {
		t.Errorf("Strg+R bei mehreren: Kasten %v°, Text %v°", l.winkel(k), l.winkel(l.id))
	}
}

// Feld „Rotation“: Eingabe mit Enter, Pfeil hoch +1°, Umschalt+Pfeil runter −15°, Knöpfe ↻ und 0°.
func TestDrehFeld(t *testing.T) {
	l, k := drehLauf(t)
	if l.e.drehL.feld.rahmen.Empty() {
		t.Fatal("Feld „Rotation“ nicht gezeigt")
	}
	l.fokusiere(&l.e.drehL.feld)
	l.tippe("45")
	l.taste(key.NameReturn, 0)
	if w := l.winkel(k); w != 45 {
		t.Fatalf("Eingabe 45: %v°", w)
	}
	l.taste(key.NameUpArrow, 0)
	if w := l.winkel(k); w != 46 {
		t.Errorf("Pfeil hoch: %v°", w)
	}
	l.taste(key.NameDownArrow, key.ModShift)
	if w := l.winkel(k); w != 31 {
		t.Errorf("Umschalt+Pfeil runter: %v°", w)
	}
	if !strings.Contains(l.e.drehL.feld.gezeigt, "31") {
		t.Errorf("Feld zeigt %q", l.e.drehL.feld.gezeigt)
	}
	klick := func(r image.Rectangle) {
		p := r.Min.Add(r.Size().Div(2)).Sub(image.Pt(0, l.e.seite.roll.rollen))
		l.maus(pointer.Press, p, pointer.ButtonPrimary)
		l.maus(pointer.Release, p, 0)
		l.setle()
	}
	klick(l.e.drehL.rahmen[1])
	if w := l.winkel(k); w != 121 {
		t.Errorf("↻: %v°", w)
	}
	klick(l.e.drehL.rahmen[0])
	if w := l.winkel(k); w != 31 {
		t.Errorf("↺: %v°", w)
	}
	klick(l.e.drehL.rahmen[2])
	if w := l.winkel(k); w != 0 {
		t.Errorf("0°: %v°", w)
	}
	// Mehrere gewählt: Feld zeigt „Mixed“ und setzt jedes Objekt mit Winkel um seine eigene Mitte (ADR-0062 Nachtrag 6).
	l.e.s.Drehe(10)
	k2, _ := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(2, 2), document.Pt(6, 6))})
	l.e.s.WaehleAlle()
	l.setle()
	if l.e.drehL.feld.rahmen.Empty() || l.e.drehL.feld.gezeigt != gemischtText() {
		t.Errorf("mehrere: Feld %v zeigt %q", l.e.drehL.feld.rahmen, l.e.drehL.feld.gezeigt)
	}
	l.fokusiere(&l.e.drehL.feld)
	l.tippe("30")
	l.taste(key.NameReturn, 0)
	if l.winkel(k) != 30 || l.winkel(k2) != 30 || l.winkel(l.id) != 30 {
		t.Errorf("mehrere auf 30°: %v, %v, %v", l.winkel(k), l.winkel(k2), l.winkel(l.id))
	}
}

// Ziehen am Drehgriff im Fenster dreht; der Zeiger ist der eigene Drehzeiger.
func TestDrehgriffImFenster(t *testing.T) {
	l, k := drehLauf(t)
	g, _, ok := l.e.s.Drehgriff()
	if !ok {
		t.Fatal("kein Drehgriff")
	}
	a := image.Pt(int(math.Round(g.X)), int(math.Round(g.Y))).Add(l.e.leinwandUrsprung)
	m, _ := document.DrehMitte(func() document.Objekt { o, _ := l.e.s.D.Objekt(k); return o }())
	mf := l.fensterVon(m)
	b := mf.Add(image.Pt(200, 0))
	l.maus(pointer.Move, a, 0)
	l.setle()
	if l.e.zeigerForm != canvas.ZeigerDrehen {
		t.Errorf("Zeiger über dem Drehgriff: %d", l.e.zeigerForm)
	}
	l.maus(pointer.Press, a, pointer.ButtonPrimary)
	l.setle()
	l.maus(pointer.Move, b, pointer.ButtonPrimary)
	l.setle()
	l.maus(pointer.Release, b, 0)
	l.setle()
	if w := l.winkel(k); w != 90 {
		t.Errorf("nach rechts gezogen: %v°", w)
	}
}

// ADR-0062 Nachträge 11 und 12 (Kritik #446 K-3, K-5): Ein gewählter Pfeil zeigt im Werkzeug Auswählen die Zeile
// „Rotation“ mit „0 °“; „Reset rotation“ ist grau und erklärt, dass er keinen Winkel trägt. Mit dem Werkzeug Pfeil
// fehlt die Zeile (sie verschöbe nach jedem Strich die Leiste).
func TestDrehfeldPfeil(t *testing.T) {
	i18n.Setze(nil)
	l := neuerMenueLauf(t, image.Pt(1200, 900))
	k, err := l.e.s.D.Hinzufuegen(document.GeraderPfeil(document.Pt(20, 20), document.Pt(120, 60),
		document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 4}))
	if err != nil {
		t.Fatal(err)
	}
	l.e.s.WaehleEbene(k)
	l.setle()
	if s := l.e.drehFeldWert(); s != "0 °" {
		t.Errorf("Feld %q, Soll „0 °“", s)
	}
	if i := l.e.s.Seitenleiste(); !i.Drehung || !i.DrehungAn {
		t.Errorf("Zeile Rotation gezeigt %v, bedienbar %v", i.Drehung, i.DrehungAn)
	}
	for _, en := range l.e.menueEintraegeVon(menueEbene) {
		if en.akt == aktDrehungZuruecksetzen && (en.an || !strings.Contains(en.erklaerung, "no stored angle")) {
			t.Errorf("Reset rotation: an %v, Erklärung %q", en.an, en.erklaerung)
		}
	}
	// wie nach dem Zeichnen: Werkzeug Pfeil aktiv, der Strich gewählt (SetzeWerkzeug höbe die Auswahl auf)
	l.e.s.Werkzeug = canvas.WerkzeugPfeil
	if i := l.e.s.Seitenleiste(); i.Drehung {
		t.Error("Zeile Rotation mit dem Werkzeug Pfeil")
	}
	if _, _, ok := l.e.s.Drehgriff(); ok {
		t.Error("Drehgriff mit dem Werkzeug Pfeil")
	}
}
