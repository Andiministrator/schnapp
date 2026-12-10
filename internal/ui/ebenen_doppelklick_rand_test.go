// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Ebenenliste: Doppelklick, Umbenennen nach leerer Texteingabe, Zeigen, Mitblättern am oberen Rand (F-1649: E26,
// E28, E34, E35, EB12).

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

// F-593 (Mutant E34): Ein Doppelklick auf den Namen einer Zeile öffnet das Namensfeld an dieser Ebene, mit Fokus.
// Die Ereignisse tragen keine Zeit, zwei Klicks gelten also als Doppelklick.
func TestEbenenDoppelklickUmbenennen(t *testing.T) {
	l, k := ebenenLauf(t)
	eb := &l.e.ebenen
	eb.letzter.id = 0
	z := mitte(eb.zeilen[0].rahmen)
	l.klick(z)
	if eb.umbenennen != 0 {
		t.Fatalf("einfacher Klick öffnet das Namensfeld (%d)", eb.umbenennen)
	}
	l.klick(z)
	if eb.umbenennen != k || !l.fokus(&eb.name) {
		t.Errorf("Doppelklick: umbenennen %d (Soll %d), Fokus %v", eb.umbenennen, k, l.fokus(&eb.name))
	}
}

// F-587, F-593 (Mutant E35): Ist die Auswahl eine eben gesetzte, leere Texteingabe, bestätigt Umbenennen sie zuerst;
// der Text fällt weg, und es öffnet sich kein Namensfeld ohne Ebene.
func TestEbenenUmbenennenNachLeeremText(t *testing.T) {
	l, _ := ebenenLauf(t)
	l.e.s.SetzeWerkzeug(canvas.WerkzeugText)
	l.setle()
	l.klick(l.fensterVon(document.Pt(33, 5)))
	if !l.e.s.TextLaeuft() || !l.e.s.KannEbene() {
		t.Fatalf("keine leere Texteingabe als Auswahl: Eingabe %v, KannEbene %v", l.e.s.TextLaeuft(), l.e.s.KannEbene())
	}
	n := len(l.e.s.D.Objekte())
	l.e.umbenennenBeginnen(l.gtx())
	eb := &l.e.ebenen
	if l.e.s.TextLaeuft() || len(l.e.s.D.Objekte()) != n-1 {
		t.Errorf("leerer Text nicht verworfen: Eingabe %v, Objekte %d (vorher %d)", l.e.s.TextLaeuft(), len(l.e.s.D.Objekte()), n)
	}
	if eb.umbenennen != 0 || eb.umbenennenFokus {
		t.Errorf("Namensfeld ohne Ebene: umbenennen %d, Fokus %v", eb.umbenennen, eb.umbenennenFokus)
	}
}

// ADR-0032 Nachtrag 1 Punkt 8 (Mutant EB12): Der Zeiger über einer Zeile merkt sie (Hervorhebung, Zeigen im Bild); über
// der Zeile des Bilds nicht. Schon das Ereignis merkt die Zeile: Die Leinwand zeichnet das Zeigen im Bild (frame:
// leinwand vor zeichneSeitenleiste), bevor die Liste ihre Lage neu bestimmt; sonst hinkte es ein Bild hinterher.
func TestEbenenZeigerMerktZeile(t *testing.T) {
	l, k := ebenenLauf(t)
	eb := &l.e.ebenen
	bewege := func(p image.Point) {
		l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(float32(p.X), float32(p.Y))})
		l.setle()
	}
	bewege(mitte(eb.zeilen[0].rahmen))
	if !eb.ueberHat || eb.ueber.id != k {
		t.Errorf("über der Zeile des Kastens: gemerkt %v, Kennung %d (Soll %d)", eb.ueberHat, eb.ueber.id, k)
	}
	// Das Ereignis allein, ohne neues Bild: über die Zeile des Texts.
	text := mitte(eb.zeilen[1].rahmen)
	l.e.ebenenZeiger(l.gtx(), pointer.Event{Kind: pointer.Move, Source: pointer.Mouse,
		Position: f32.Pt(float32(text.X), float32(text.Y))}, true)
	if !eb.ueberHat || eb.ueber.id != l.id {
		t.Errorf("Ereignis über der Zeile des Texts: gemerkt %v, Kennung %d (Soll %d)", eb.ueberHat, eb.ueber.id, l.id)
	}
	bild := mitte(eb.zeilen[2].rahmen)
	l.e.ebenenZeiger(l.gtx(), pointer.Event{Kind: pointer.Move, Source: pointer.Mouse,
		Position: f32.Pt(float32(bild.X), float32(bild.Y))}, true)
	if eb.ueberHat {
		t.Error("Zeile des Bilds gemerkt")
	}
}

// F-587, F-593 (Mutanten E26, E28): Zieht man eine Zeile in den Randstreifen am oberen Ende der Liste (noch in der
// Liste, nicht darüber), blättert sie zurück.
func TestEbenenMitblaetternOben(t *testing.T) {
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
	von := mitte(eb.zeilen[0].rahmen)
	unten := image.Pt(von.X, eb.liste.Max.Y-2)
	l.ziehHalten(von, unten)
	for range 3 {
		l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary,
			Position: f32.Pt(float32(unten.X), float32(unten.Y-1))})
		l.setle()
		l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary,
			Position: f32.Pt(float32(unten.X), float32(unten.Y))})
		l.setle()
	}
	vor := eb.versatz
	if vor == 0 {
		t.Fatal("kein Mitblättern nach unten")
	}
	oben := image.Pt(von.X, eb.liste.Min.Y+2) // im Randstreifen, unter der Kante
	l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary,
		Position: f32.Pt(float32(oben.X), float32(oben.Y))})
	l.setle()
	if eb.versatz >= vor {
		t.Errorf("am oberen Rand kein Zurückblättern: Versatz %d, vorher %d", eb.versatz, vor)
	}
	l.ziehLoslassen(oben)
}
