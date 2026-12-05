// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Verify 03.12.2026 (Claude Fable 5.2) zu Karten #424/#426: zweiter Rechtsklick nach Einklappen und in der
// Überlagerung, Wechsel per Überfahren, Einfügelinie nach Rückgängig im Zug, Fokus beim Öffnen per Tastatur, kein Klick
// auf weggerollte Zeilen (F-1327).

import (
	"image"
	"testing"

	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/canvas"
)

// V-A: Nach dem Einklappen der rechten Leiste (Strg+Umschalt+B) bleiben ebenen.zeilen/liste/gezeigt vom letzten Bild
// stehen. Ein zweiter Rechtsklick auf die Leinwand an der Stelle, an der die Zeile stand, darf nicht die Zeile treffen.
func TestNachpruefungZweiterRechtsklickNachEinklappen(t *testing.T) {
	l, ids, _ := gruppierterLauf(t)
	zeile := mitte(l.eintrag(eintragZeile, ids[1]).rahmen).Sub(image.Pt(0, l.e.seite.roll.rollen))
	l.e.seiteZu = true
	l.setle()
	if l.e.seiteSichtbar(l.gtx()) {
		t.Fatal("Vorlauf: Leiste noch sichtbar")
	}
	if !zeile.In(l.e.leinwandRahmen) {
		t.Fatalf("Vorlauf: frühere Zeile %v nicht auf der Leinwand %v", zeile, l.e.leinwandRahmen)
	}
	t.Logf("nach dem Einklappen: gezeigt %v, Zeilen %d, liste %v", l.e.ebenen.gezeigt, len(l.e.ebenen.zeilen), l.e.ebenen.liste)
	// erster Rechtsklick weit weg auf der Leinwand: Menü des Bilds
	a := image.Pt(l.e.leinwandRahmen.Min.X+40, l.e.leinwandRahmen.Max.Y-200)
	l.rechtsklick(a)
	if !l.e.menue.offen || l.e.menue.welches != listeKontext || l.e.s.Auswahl != 0 {
		t.Fatalf("Vorlauf: offen %v, Auswahl %d", l.e.menue.offen, l.e.s.Auswahl)
	}
	for i, r := range l.e.menue.rahmen {
		if zeile.In(r) {
			t.Fatalf("Vorlauf: Punkt liegt im Menü (Eintrag %d)", i)
		}
	}
	l.rechtsklick(zeile)
	if l.e.s.Auswahl != 0 || l.e.kontext.objekt {
		t.Errorf("zweiter Rechtsklick auf die Leinwand trifft die verschwundene Ebenenzeile: Auswahl %d (Zeile %d), objekt %v, Anker %v",
			l.e.s.Auswahl, ids[1], l.e.kontext.objekt, l.e.kontext.anker)
	}
}

// V-B: Als Überlagerung liegt die Leiste über der Leinwand. Ein zweiter Rechtsklick auf die Leiste neben der
// Ebenenliste (Kopf der Leiste) öffnet kein Menü der Leinwand darunter.
func TestNachpruefungUeberlagerungZweiterRechtsklickNebenListe(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(700, 800))
	l.e.seiteUeber = true
	l.setle()
	if !l.e.seiteUeber || !l.e.seiteSichtbar(l.gtx()) {
		t.Fatal("Vorlauf: keine Überlagerung")
	}
	if !l.e.ebenen.gezeigt {
		l.e.seite.farbeZu = true
		l.setle()
	}
	if !l.e.ebenen.gezeigt || len(l.e.ebenen.zeilen) == 0 {
		t.Skipf("Ebenen nicht gezeigt (autoZu %v)", l.e.ebenen.autoZu)
	}
	roll := image.Pt(0, l.e.seite.roll.rollen)
	bild := mitte(l.e.ebenen.zeilen[len(l.e.ebenen.zeilen)-1].rahmen).Sub(roll)
	l.rechtsklick(bild)
	if !l.e.menue.offen || l.e.menue.welches != listeKontext {
		t.Fatalf("Vorlauf: Menü der Zeile nicht offen (seiteUeber %v)", l.e.seiteUeber)
	}
	q := image.Pt(l.fenst.X-12, l.gtx().Dp(menuezeileDp)+6) // oben rechts in der Leiste
	for i, r := range l.e.menue.rahmen {
		if q.In(r) {
			t.Fatalf("Vorlauf: Punkt im Menü (Eintrag %d)", i)
		}
	}
	t.Logf("q %v, in leinwandRahmen %v, seiteUeber %v", q, q.In(l.e.leinwandRahmen), l.e.seiteUeber)
	l.rechtsklick(q)
	if l.e.menue.offen {
		t.Errorf("zweiter Rechtsklick auf die Leiste (Überlagerung) öffnet ein Menü: Anker %v, objekt %v, Auswahl %d, seiteUeber %v",
			l.e.kontext.anker, l.e.kontext.objekt, l.e.s.Auswahl, l.e.seiteUeber)
	}
}

// V-B2: Überlagerung, zweiter Rechtsklick auf eine andere Zeile: trifft die Zeile, nicht die Leinwand darunter
// (Reihenfolge in kontextErneut; deckt die Mutante „Leinwand vor Ebenenliste“).
func TestNachpruefungUeberlagerungZweiterRechtsklickZeile(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(700, 800))
	l.e.seiteUeber = true
	l.e.seite.farbeZu = true
	l.setle()
	if !l.e.ebenen.gezeigt || len(l.e.ebenen.zeilen) < 2 {
		t.Skipf("Ebenen nicht gezeigt")
	}
	roll := image.Pt(0, l.e.seite.roll.rollen)
	zs := l.e.ebenen.zeilen
	bild := image.Pt(zs[len(zs)-1].rahmen.Min.X+2, mitte(zs[len(zs)-1].rahmen).Y).Sub(roll)
	l.rechtsklick(bild)
	if !l.e.menue.offen || l.e.kontext.objekt {
		t.Fatalf("Vorlauf: offen %v objekt %v", l.e.menue.offen, l.e.kontext.objekt)
	}
	// Eine Objektzeile, die das Menü nicht verdeckt (Lage des Menüs je nach Schrift und Sprache verschieden; im
	// CI-Runner lag Zeile 0 unter Eintrag 4 und der Test übersprang sich, F-1489).
	ziel, text := -1, image.Point{}
	for j := 0; j < len(zs)-1 && ziel < 0; j++ {
		p := image.Pt(zs[j].rahmen.Max.X-3, mitte(zs[j].rahmen).Y).Sub(roll)
		frei := true
		for _, r := range l.e.menue.rahmen {
			frei = frei && !p.In(r)
		}
		if frei {
			ziel, text = j, p
		}
	}
	if ziel < 0 {
		t.Fatalf("jede Objektzeile liegt unter dem Menü %v", l.e.menue.rahmen)
	}
	if !text.In(l.e.leinwandRahmen) {
		t.Logf("Zeile %v nicht im leinwandRahmen %v", text, l.e.leinwandRahmen)
	}
	l.rechtsklick(text)
	if !l.e.menue.offen || !l.e.kontext.objekt || l.e.s.Auswahl != zs[ziel].id {
		t.Errorf("zweiter Rechtsklick auf Zeile %d in der Überlagerung: offen %v, objekt %v, Auswahl %d (Soll %d)",
			ziel, l.e.menue.offen, l.e.kontext.objekt, l.e.s.Auswahl, zs[ziel].id)
	}
}

// V-C: Wechsel per Überfahren von „Ebene“ (rollend, weitergerollt) zu „Werkzeuge“ im breiten, niedrigen Fenster: Der
// Titel „Werkzeuge“ liegt links neben der Liste. Die neue Liste beginnt oben (MR14 wäre damit nicht gleichwertig), und
// das aktive Werkzeug (letzter Eintrag) sollte wie beim Öffnen im Bild stehen (K-5).
func TestNachpruefungWechselPerUeberfahren(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1000, 320))
	en := l.e.menueEintraegeVon(menueWerkzeuge)
	l.e.s.SetzeWerkzeug(en[len(en)-1].werkzeug)
	l.setle()
	l.e.menueOeffne(menueEbene, false)
	l.setle()
	m := &l.e.menue
	if m.rollMax == 0 {
		t.Fatal("Vorlauf: Ebene rollt nicht")
	}
	l.menueRad(image.Pt(m.pfeilRahmen[0].Min.X+20, (m.pfeilRahmen[0].Max.Y+m.pfeilRahmen[1].Min.Y)/2), 10000)
	if m.rollen == 0 {
		t.Fatal("Vorlauf: nicht gerollt")
	}
	tp := mitte(m.titelRahmen[menueWerkzeuge])
	if tp.X >= m.pfeilRahmen[0].Min.X {
		t.Fatalf("Vorlauf: Titel Werkzeuge %v von der Liste verdeckt (ab %d)", tp, m.pfeilRahmen[0].Min.X)
	}
	l.maus(pointer.Move, tp, 0)
	l.setle()
	if !m.offen || m.welches != menueWerkzeuge {
		t.Fatalf("kein Wechsel per Überfahren: offen %v, welches %d", m.offen, m.welches)
	}
	t.Logf("nach dem Wechsel: rollen %d, rollMax %d", m.rollen, m.rollMax)
	en = l.e.menueEintraege()
	if !en[len(en)-1].aktiv {
		t.Fatal("Vorlauf: letzter Eintrag nicht aktiv")
	}
	if m.rahmen[len(en)-1].Empty() {
		t.Errorf("Wechsel per Überfahren: aktiver Eintrag außer Sicht (rollen %d von %d)", m.rollen, m.rollMax)
	}
}

// V-C2: wie V-C ohne aktives Werkzeug unten: Die neue Liste beginnt oben. Tötet MR14.
func TestNachpruefungWechselPerUeberfahrenBeginntOben(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1000, 320))
	// aktiv ein Werkzeug aus der Mitte: oben wie unten zu sehen, das Zeigen des aktiven Eintrags verdeckt dann nichts
	ws := l.e.menueEintraegeVon(menueWerkzeuge)
	l.e.s.SetzeWerkzeug(ws[len(ws)/2].werkzeug)
	l.e.menueOeffne(menueEbene, false)
	l.setle()
	m := &l.e.menue
	l.menueRad(image.Pt(m.pfeilRahmen[0].Min.X+20, (m.pfeilRahmen[0].Max.Y+m.pfeilRahmen[1].Min.Y)/2), 10000)
	if m.rollen == 0 {
		t.Fatal("Vorlauf: nicht gerollt")
	}
	tp := mitte(m.titelRahmen[menueWerkzeuge])
	if tp.X >= m.pfeilRahmen[0].Min.X {
		t.Fatalf("Vorlauf: Titel verdeckt")
	}
	l.maus(pointer.Move, tp, 0)
	l.bild() // genau ein Bild: das erste der neuen Liste
	l.bild()
	if m.welches != menueWerkzeuge {
		t.Fatalf("kein Wechsel: %d", m.welches)
	}
	if m.rollen != 0 || m.rahmen[0].Empty() {
		t.Errorf("neue Liste beginnt nicht oben: rollen %d, erster Rahmen %v", m.rollen, m.rahmen[0])
	}
}

// V-D: Ändert sich das Dokument während des Ziehens (Strg+Z), bleibt „aendert“ für das gleiche Ziel stehen.
func TestNachpruefungAendertNachRueckgaengigImZug(t *testing.T) {
	l, _ := gruppenLauf(t)
	eb := &l.e.ebenen
	if len(eb.zeilen) < 3 {
		t.Fatal("zu wenig Zeilen")
	}
	a := eb.zeilen[0].id // oberste
	// Schritt: a unter die zweite Zeile
	if !l.e.s.OrdneEbenen([]int{a}, 2) {
		t.Fatal("Vorlauf: Umordnen scheitert")
	}
	l.setle()
	if eb.zeilen[1].id != a {
		t.Fatalf("Vorlauf: a nicht an Stelle 1: %+v", eb.zeilen)
	}
	von := mitte(eb.zeilen[1].rahmen)
	nach := image.Pt(von.X, eb.zeilen[0].rahmen.Min.Y+1)
	t.Logf("Zeilen %+v liste %v von %v nach %v", eb.zeilen, eb.liste, von, nach)
	l.ziehHalten(von, von.Add(image.Pt(0, 6)))
	// der Druck wählt die Zeile, die Liste rückt: Ziel aus der neuen Lage
	nach = image.Pt(von.X, eb.zeilen[0].rahmen.Min.Y+1)
	l.maus(pointer.Move, nach, pointer.ButtonPrimary)
	l.setle()
	t.Logf("danach Zeilen %+v zeiger %v", eb.zeilen, eb.zeiger)
	if !eb.druck.zieht || !eb.druck.aendert {
		t.Fatalf("Vorlauf: zieht %v aendert %v ziel %+v", eb.druck.zieht, eb.druck.aendert, eb.druck.ziel)
	}
	stand := l.e.s.D.Stand()
	l.taste("Z", key.ModShortcut)
	if l.e.s.D.Stand() == stand {
		t.Skip("Strg+Z wirkt während des Ziehens nicht")
	}
	if !eb.druck.zieht {
		t.Skip("Zug endet mit Strg+Z")
	}
	soll := l.e.s.OrdnenAendert(eb.druck.ids, eb.druck.ziel.slot, eb.druck.ziel.gruppe, !eb.druck.block)
	if eb.druck.aendert != soll {
		t.Errorf("nach Strg+Z im Zug: aendert %v, tatsächlich %v (Einfügelinie ohne Änderung, F-1284)", eb.druck.aendert, soll)
	}
	l.ziehLoslassen(nach)
}

// V-E: Per Tastatur geöffnet gewinnt der erste Eintrag mit Fokus, auch wenn das aktive Werkzeug unten liegt.
func TestNachpruefungTastaturOeffnenErsterEintrag(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(480, 320))
	en := l.e.menueEintraegeVon(menueWerkzeuge)
	l.e.s.SetzeWerkzeug(en[len(en)-1].werkzeug)
	l.setle()
	l.e.menueOeffne(menueWerkzeuge, true)
	l.setle()
	m := &l.e.menue
	if m.rollen != 0 || !l.fokus(&m.eintraege[0]) || m.rahmen[0].Empty() {
		t.Errorf("per Tastatur: rollen %d, Fokus %v, Rahmen %v", m.rollen, l.fokus(&m.eintraege[0]), m.rahmen[0])
	}
}

// V-F: Weggerollte Zeile mit Fokus: Ein Klick auf ihre frühere Lage (jetzt eine andere Zeile bzw. das Pfeilfeld) löst
// sie nicht aus; ein Klick auf das Pfeilfeld, hinter dem sie liegt, ebenso nicht.
func TestNachpruefungWeggerollteZeileOhneKlick(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(480, 320))
	en := l.werkzeugMenue()
	m := &l.e.menue
	l.e.menueOeffne(m.welches, true)
	l.e.menueOeffne(m.welches, true)
	l.setle()
	if !l.fokus(&m.eintraege[0]) {
		t.Fatal("Vorlauf: Fokus")
	}
	l.e.s.SetzeWerkzeug(en[5].werkzeug)
	zeile := m.rahmen[1].Dy()
	// genau eine Zeile rollen: Eintrag 0 liegt dann hinter dem oberen Pfeilfeld
	l.menueRad(image.Pt(m.pfeilRahmen[0].Min.X+20, (m.pfeilRahmen[0].Max.Y+m.pfeilRahmen[1].Min.Y)/2), float32(zeile+6))
	t.Logf("rollen %d, Rahmen0 %v, Fokus0 %v", m.rollen, m.rahmen[0], l.fokus(&m.eintraege[0]))
	if !m.rahmen[0].Empty() {
		t.Skip("Eintrag 0 noch sichtbar")
	}
	l.klick(mitte(m.pfeilRahmen[0]))
	if !m.offen || l.e.s.Werkzeug == en[0].werkzeug {
		t.Errorf("Klick auf das Pfeilfeld löst die weggerollte Zeile aus: offen %v, Werkzeug %v", m.offen, l.e.s.Werkzeug)
	}
	_ = canvas.WerkzeugAuswahl
}
