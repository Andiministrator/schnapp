// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0032 Nachtrag 3 (Karte #424): Kontextmenü an Zeilen der Ebenenliste, Einfügelinie nur bei Änderung (F-1284),
// Ablegen in eine Gruppe und heraus.

// gruppierterLauf ist gruppenLauf mit der Gruppe aus ids[0] und ids[2] (Folge von unten: Text, ids[1], ids[0], ids[2]
// nach Strg+G: ids[0] liegt unter ids[2]).
func gruppierterLauf(t *testing.T) (*menueLauf, []int, int) {
	t.Helper()
	l, ids := gruppenLauf(t)
	l.e.s.WaehleEbene(ids[0])
	l.e.s.WaehleEbeneMehr(ids[2], true)
	l.e.gruppieren()
	l.setle()
	g := l.e.s.GruppeVon(ids[0])
	if g == 0 || l.e.s.GruppeVon(ids[2]) != g {
		t.Fatal("nicht gruppiert")
	}
	return l, ids, g
}

// ziehHalten drückt bei a und zieht nach b, ohne loszulassen.
func (l *menueLauf) ziehHalten(a, b image.Point) {
	l.e.ebenen.letzter.id = 0 // die Ereignisse tragen keine Zeit: kein Doppelklick mit dem vorigen Druck
	l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(float32(a.X), float32(a.Y))})
	l.setle()
	l.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(float32(a.X), float32(a.Y))})
	l.setle()
	l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(float32(b.X), float32(b.Y))})
	l.setle()
}

func (l *menueLauf) ziehLoslassen(b image.Point) {
	l.r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(float32(b.X), float32(b.Y))})
	l.setle()
}

// Punkt 1: Rechtsklick auf eine Zeile wählt sie (Werkzeug Auswählen) und öffnet das Menü des Objekts am Klickpunkt;
// auf eine schon gewählte unter mehreren bleiben die übrigen gewählt; die Kopfzeile wählt die Gruppe (mit „Ungroup“);
// das Bild öffnet das Menü des Bilds ohne Auswahl.
func TestEbenenKontextmenue(t *testing.T) {
	l, ids, g := gruppierterLauf(t)
	l.e.s.SetzeWerkzeug(canvas.WerkzeugPfeil)
	l.setle()
	z := l.eintrag(eintragZeile, ids[1])
	p := mitte(z.rahmen)
	l.rechtsklick(p)
	m := &l.e.menue
	if !m.offen || m.welches != listeKontext || !l.e.kontext.objekt || l.e.s.Auswahl != ids[1] {
		t.Fatalf("offen %v, Liste %d, objekt %v, Auswahl %d (Soll %d)", m.offen, m.welches, l.e.kontext.objekt,
			l.e.s.Auswahl, ids[1])
	}
	if l.e.s.Werkzeug != canvas.WerkzeugAuswahl {
		t.Errorf("Werkzeug %v, Soll Auswählen", l.e.s.Werkzeug)
	}
	if a := l.e.kontext.anker.Min; a != p.Sub(image.Pt(0, l.e.seite.roll.rollen)) {
		t.Errorf("Anker %v, Klick %v", a, p)
	}
	if l.eintragMit(aktAusblenden) < 0 || l.eintragMit(aktLoeschen) < 0 || l.eintragMit(aktEinfuegen) >= 0 {
		t.Error("Einträge nicht die des Objekts")
	}
	// Ein Eintrag wirkt auf die Zeile: Ausblenden
	l.klick(mitte(m.rahmen[l.eintragMit(aktAusblenden)]))
	if !l.ebene(ids[1]).Ausgeblendet || m.offen {
		t.Fatalf("Ausblenden aus dem Menü der Zeile wirkt nicht (offen %v)", m.offen)
	}
	// Mehrere gewählt: Rechtsklick auf eine gewählte macht sie zur Hauptauswahl, die anderen bleiben.
	l.e.s.SchalteAusgeblendet(ids[1])
	l.e.s.WaehleEbene(ids[0])
	l.e.s.WaehleEbeneMehr(ids[1], true)
	l.e.s.WaehleEbeneMehr(ids[0], true)
	l.e.s.WaehleEbeneMehr(ids[0], true) // ids[0] wieder dazu: Hauptauswahl ids[0], ids[1] gewählt
	l.setle()
	if l.e.s.Auswahl == ids[1] || !l.e.s.IstGewaehlt(ids[1]) {
		t.Fatalf("Vorlauf: Auswahl %d", l.e.s.Auswahl)
	}
	text := ids[1]
	l.rechtsklick(mitte(l.eintrag(eintragZeile, text).rahmen))
	if l.e.s.Auswahl != text || !l.e.s.IstGewaehlt(ids[0]) || !m.offen {
		t.Fatalf("Auswahl %d, ids[0] gewählt %v", l.e.s.Auswahl, l.e.s.IstGewaehlt(ids[0]))
	}
	l.taste(key.NameEscape, 0)
	// Kopfzeile: die Gruppe, mit „Ungroup“
	kopf := l.eintrag(eintragKopf, g)
	l.rechtsklick(image.Pt(kopf.rahmen.Min.X+kopf.rahmen.Dx()/2, mitte(kopf.rahmen).Y))
	if !m.offen || !l.e.kontext.objekt || !l.e.s.IstGewaehlt(ids[0]) || !l.e.s.IstGewaehlt(ids[2]) ||
		l.eintragMit(aktGruppierungAufheben) < 0 {
		t.Fatalf("Kopf: offen %v, gewählt %v/%v, Ungroup %d", m.offen, l.e.s.IstGewaehlt(ids[0]),
			l.e.s.IstGewaehlt(ids[2]), l.eintragMit(aktGruppierungAufheben))
	}
	l.taste(key.NameEscape, 0)
	// Bild: keine Auswahl, Menü des Bilds
	l.rechtsklick(mitte(l.eintrag(eintragBild, 0).rahmen))
	if !m.offen || l.e.kontext.objekt || l.e.s.Auswahl != 0 || l.eintragMit(aktEinfuegen) < 0 {
		t.Fatalf("Bild: offen %v, objekt %v, Auswahl %d", m.offen, l.e.kontext.objekt, l.e.s.Auswahl)
	}
}

// Punkt 1: Eine laufende Texteingabe wird bestätigt, bevor das Menü einer Zeile aufgeht.
func TestEbenenKontextmenueBestaetigtText(t *testing.T) {
	l, ids, _ := gruppierterLauf(t)
	l.e.s.SetzeWerkzeug(canvas.WerkzeugText)
	l.setle()
	l.klick(l.fensterVon(document.Pt(30, 25)))
	l.tippe("neu")
	if !l.e.s.TextLaeuft() {
		t.Fatal("Texteingabe nicht begonnen")
	}
	l.rechtsklick(mitte(l.eintrag(eintragZeile, ids[1]).rahmen))
	if l.e.s.TextLaeuft() || l.e.s.Auswahl != ids[1] || !l.e.menue.offen {
		t.Fatalf("Text läuft %v, Auswahl %d", l.e.s.TextLaeuft(), l.e.s.Auswahl)
	}
}

// Punkt 3: Eine einzelne Zeile, zwischen die Mitglieder eines Kastens gezogen, wird Mitglied (ein Schritt, der Kasten
// leuchtet beim Ziehen); unter den Kasten gezogen verlässt ein Mitglied die Gruppe, und der Rest einer Zweiergruppe
// verliert die Kennung im selben Schritt.
func TestEbenenAblegenInGruppe(t *testing.T) {
	l, ids, g := gruppierterLauf(t)
	eb := &l.e.ebenen
	von := mitte(l.eintrag(eintragZeile, ids[1]).rahmen)
	unten := l.eintrag(eintragZeile, ids[0]) // unteres Mitglied (die Liste zeigt ids[2] darüber)
	ziel := image.Pt(von.X, unten.rahmen.Min.Y+2)
	vor := l.e.s.D.Stand()
	l.ziehHalten(von, ziel)
	if !eb.druck.zieht || !eb.druck.ziel.inGruppe || eb.druck.ziel.gruppe != g || !eb.druck.aendert ||
		eb.druck.ziel.kasten.Empty() {
		t.Fatalf("Ziel im Kasten erwartet: %+v", eb.druck)
	}
	l.ziehLoslassen(ziel)
	if l.e.s.GruppeVon(ids[1]) != g {
		t.Fatalf("Zeile nicht in der Gruppe: %d", l.e.s.GruppeVon(ids[1]))
	}
	if s0, s1, s2 := l.e.s.D.Stelle(ids[0]), l.e.s.D.Stelle(ids[1]), l.e.s.D.Stelle(ids[2]); !(s0 < s1 && s1 < s2) {
		t.Errorf("Stellen %d %d %d, die Zeile soll zwischen den Mitgliedern liegen", s0, s1, s2)
	}
	if kopf := l.eintrag(eintragKopf, g); len(kopf.ids) != 3 {
		t.Errorf("Kasten mit %d Mitgliedern", len(kopf.ids))
	}
	// ein Schritt: Rückgängig stellt Stelle und Gruppe her
	l.e.s.Rueckgaengig()
	l.setle()
	if l.e.s.GruppeVon(ids[1]) != 0 || l.e.s.D.Stand() != vor {
		t.Fatalf("Rückgängig: Gruppe %d, Stand %d (Soll %d)", l.e.s.GruppeVon(ids[1]), l.e.s.D.Stand(), vor)
	}
	// unter das letzte Mitglied, noch im Kasten (unteres Viertel der Zeile)
	von = mitte(l.eintrag(eintragZeile, ids[1]).rahmen)
	unten = l.eintrag(eintragZeile, ids[0])
	ziel = image.Pt(von.X, unten.rahmen.Max.Y-3)
	l.ziehHalten(von, ziel)
	if !eb.druck.ziel.inGruppe || eb.druck.ziel.slot != unten.slot+1 {
		t.Fatalf("Ziel unter dem letzten Mitglied erwartet: %+v", eb.druck.ziel)
	}
	l.ziehLoslassen(ziel)
	if l.e.s.GruppeVon(ids[1]) != g || l.e.s.D.Stelle(ids[1]) >= l.e.s.D.Stelle(ids[0]) {
		t.Fatalf("unter dem letzten: Gruppe %d, Stellen %d/%d", l.e.s.GruppeVon(ids[1]), l.e.s.D.Stelle(ids[1]),
			l.e.s.D.Stelle(ids[0]))
	}
	l.e.s.Rueckgaengig()
	l.setle()
	// ids[2] (oben im Kasten) über das Bild ziehen: heraus; ids[0] bleibt allein und verliert die Kennung
	von = mitte(l.eintrag(eintragZeile, ids[2]).rahmen)
	bild := l.eintrag(eintragBild, 0)
	ziel = image.Pt(von.X, bild.rahmen.Min.Y+2)
	l.ziehHalten(von, ziel)
	if eb.druck.ziel.inGruppe || !eb.druck.aendert {
		t.Fatalf("Ziel außerhalb erwartet: %+v", eb.druck.ziel)
	}
	l.ziehLoslassen(ziel)
	if l.e.s.GruppeVon(ids[2]) != 0 || l.e.s.GruppeVon(ids[0]) != 0 {
		t.Fatalf("Gruppen danach %d/%d, beide ohne erwartet", l.e.s.GruppeVon(ids[2]), l.e.s.GruppeVon(ids[0]))
	}
	for _, o := range l.e.s.D.Objekte() {
		if o.Ebenenwerte().Gruppe != 0 {
			t.Errorf("verwaiste Kennung an %d", o.Kennung())
		}
	}
	l.e.s.Rueckgaengig()
	l.setle()
	if l.e.s.GruppeVon(ids[2]) != g || l.e.s.GruppeVon(ids[0]) != g {
		t.Fatal("Rückgängig stellt die Gruppe nicht her")
	}
}

// Punkt 3: Auf die eingeklappte Kopfzeile abgelegt kommt die Zeile zuoberst in die Gruppe (ohne Linie, der Kasten
// leuchtet).
func TestEbenenAblegenAufEingeklappteGruppe(t *testing.T) {
	l, ids, g := gruppierterLauf(t)
	eb := &l.e.ebenen
	eb.eingeklappt = map[int]bool{g: true}
	l.setle()
	von := mitte(l.eintrag(eintragZeile, ids[1]).rahmen)
	kopf := l.eintrag(eintragKopf, g)
	ziel := image.Pt(von.X, mitte(kopf.rahmen).Y)
	l.ziehHalten(von, ziel)
	if !eb.druck.ziel.auf || eb.druck.ziel.gruppe != g || !eb.druck.aendert {
		t.Fatalf("Ziel auf dem Kopf erwartet: %+v", eb.druck.ziel)
	}
	l.ziehLoslassen(ziel)
	if l.e.s.GruppeVon(ids[1]) != g || l.e.s.D.Stelle(ids[1]) != len(l.e.s.D.Objekte())-1 {
		t.Fatalf("Gruppe %d, Stelle %d", l.e.s.GruppeVon(ids[1]), l.e.s.D.Stelle(ids[1]))
	}
}

// Punkt 2 und F-1284: Ein Block (Kopfzeile) nimmt keine Stelle im Inneren eines Kastens; zieht man ihn nur wenig, steht
// keine Linie da, weil das Ablegen nichts änderte; ebenso eine Zeile an ihrer eigenen Stelle.
func TestEbenenEinfuegelinieNurBeiAenderung(t *testing.T) {
	l, ids, g := gruppierterLauf(t)
	eb := &l.e.ebenen
	kopf := l.eintrag(eintragKopf, g)
	a := image.Pt(kopf.rahmen.Min.X+kopf.rahmen.Dx()/2, mitte(kopf.rahmen).Y)
	l.ziehHalten(a, a.Add(image.Pt(0, l.gtx().Dp(6))))
	if !eb.druck.zieht || eb.druck.aendert {
		t.Fatalf("kleiner Blockzug: zieht %v, aendert %v (Ziel %+v)", eb.druck.zieht, eb.druck.aendert, eb.druck.ziel)
	}
	for _, z := range eb.ebenenZiele(eb.druck) {
		if z.inGruppe {
			t.Fatalf("Block mit Ziel im Kasten: %+v", z)
		}
	}
	vor := l.e.s.D.Stand()
	l.ziehLoslassen(a.Add(image.Pt(0, l.gtx().Dp(6))))
	if l.e.s.D.Stand() != vor {
		t.Error("kleiner Blockzug änderte das Dokument")
	}
	// Zeile ids[1] um wenige Pixel: eigene Stelle, keine Linie
	z := mitte(l.eintrag(eintragZeile, ids[1]).rahmen)
	l.ziehHalten(z, z.Add(image.Pt(0, l.gtx().Dp(6))))
	if !eb.druck.zieht || eb.druck.aendert {
		t.Fatalf("kleiner Zeilenzug: aendert %v (Ziel %+v)", eb.druck.aendert, eb.druck.ziel)
	}
	l.ziehLoslassen(z.Add(image.Pt(0, l.gtx().Dp(6))))
}

// zielBei nimmt die nächste Fanghöhe; bei Gleichstand die obere.
func TestZielBei(t *testing.T) {
	zs := []ebenenZiel{{slot: 0, fang: 10}, {slot: 1, fang: 30}, {slot: 2, fang: 50}}
	for y, soll := range map[int]int{0: 0, 19: 0, 20: 0, 21: 1, 45: 2, 99: 2} {
		if got := zielBei(zs, y).slot; got != soll {
			t.Errorf("y %d: Slot %d, Soll %d", y, got, soll)
		}
	}
}

// Kritik #424 K-2 (ADR-0038, K-6 #313a): Ein zweiter Rechtsklick auf eine andere Zeile bei offenem Menü öffnet es für
// die neue Zeile.
func TestEbenenZweiterRechtsklick(t *testing.T) {
	l, ids, _ := gruppierterLauf(t)
	l.rechtsklick(mitte(l.eintrag(eintragZeile, ids[1]).rahmen))
	if !l.e.menue.offen || l.e.s.Auswahl != ids[1] {
		t.Fatalf("Vorlauf: offen %v, Auswahl %d", l.e.menue.offen, l.e.s.Auswahl)
	}
	// Das Menü deckt im schmalen Fenster die Leiste in seiner Höhe; das Bild liegt darunter.
	b := l.eintrag(eintragBild, 0)
	if r := l.e.menue.rahmen[len(l.e.menueEintraege())-1]; b.rahmen.Min.Y < r.Max.Y {
		t.Fatalf("Bild %v liegt unter dem Menü (bis %v)", b.rahmen, r)
	}
	l.rechtsklick(mitte(b.rahmen))
	if !l.e.menue.offen || l.e.s.Auswahl != 0 || l.e.kontext.objekt {
		t.Errorf("zweiter Rechtsklick aufs Bild: offen %v, Auswahl %d, objekt %v", l.e.menue.offen, l.e.s.Auswahl,
			l.e.kontext.objekt)
	}
}

// Kritik #424 K-3: Blättert die Liste beim Ziehen am Rand mit, bestimmt das nächste Bild das Ziel aus der neuen Lage
// der Zeilen, nicht aus der vor dem Blättern.
func TestEbenenZielNachMitblaettern(t *testing.T) {
	l, _, _ := gruppierterLauf(t)
	for i := range 12 { // lange Liste, die blättert
		x := float64(2 + i%8*4)
		if _, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(x, 16), document.Pt(x+3, 20)),
			Strich: document.Strich{Farbe: canvas.Schwaerzfarbe, Breite: 1}}); err != nil {
			t.Fatal(err)
		}
	}
	l.setle()
	eb := &l.e.ebenen
	if eb.inhaltH <= eb.liste.Dy() {
		t.Fatalf("Liste blättert nicht: Inhalt %d, sichtbar %d", eb.inhaltH, eb.liste.Dy())
	}
	von := mitte(eb.zeilen[0].rahmen)          // oberste Zeile
	unten := image.Pt(von.X, eb.liste.Max.Y-2) // am unteren Rand: die Liste blättert mit
	l.ziehHalten(von, unten)
	if eb.versatz == 0 {
		t.Fatal("kein Mitblättern")
	}
	if soll := zielBei(eb.ebenenZiele(eb.druck), eb.zeiger.Y); eb.druck.ziel != soll {
		t.Errorf("Ziel aus der Lage vor dem Blättern: %+v, Soll %+v", eb.druck.ziel, soll)
	}
	l.ziehLoslassen(unten)
}
