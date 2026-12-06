// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"context"
	"image"
	"image/color"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/portal"
)

// druckMitOffenemDialog startet über die Tafel einen Druck, dessen Dialog offen steht, bis die Rückgabe aufgerufen
// wird. a zählt, was gesendet wurde.
func druckMitOffenemDialog(t *testing.T, l *menueLauf) (*druckAttrappe, func()) {
	t.Helper()
	a := &druckAttrappe{wahl: portal.Druckwahl{Token: 5}}
	mitDruckAttrappe(t, a)
	innen := druckVorbereiten
	offen, weiter := make(chan struct{}, 1), make(chan struct{})
	druckVorbereiten = func(ctx context.Context, titel string, v portal.Druckvorgabe) (portal.Druckwahl, error) {
		offen <- struct{}{}
		<-weiter // der Dialog steht offen
		return innen(ctx, titel, v)
	}
	l.taste("P", key.ModShortcut)
	warteVorschau(t, l)
	l.taste(key.NameReturn, 0)
	select {
	case <-offen:
	case <-time.After(5 * time.Second):
		t.Fatal("Dialog öffnet nicht")
	}
	return a, func() { close(weiter) }
}

// Kritik A-1 zum Abschluss Sprint 15, [S]: Bei offenem Druckdialog bleibt das Fenster bedienbar. Wird dann
// geschwärzt, druckt Schnapp nichts (der Abzug trägt das Ungeschwärzte) und sagt es in der Fußzeile.
func TestDruckNachSchwaerzungBeiOffenemDialog(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	a, schliessen := druckMitOffenemDialog(t, l)
	g := l.e.s.D.OriginalGroesse()
	if err := l.e.s.D.Schwaerzen(image.Rectangle{Max: g}, document.Schwaerzung{Farbe: color.NRGBA{A: 0xFF}}); err != nil {
		t.Fatal(err)
	}
	l.bild() // die Schwärzung kommt im Fenster über ein Ereignis, also in einem Bild
	schliessen()
	warteDruck(t, l)
	if a.anzahlSende != 0 || len(a.gesendet) != 0 {
		t.Errorf("gedruckt trotz Schwärzung bei offenem Dialog: %d Sendungen, %d Byte", a.anzahlSende, len(a.gesendet))
	}
	if !strings.Contains(l.e.meldung.Text, "Not printed") || !l.e.meldung.Fehler {
		t.Errorf("Meldung %+v", l.e.meldung)
	}
	// Ein neuer Druck geht danach und trägt den geschwärzten Stand.
	druckVorbereiten = func(context.Context, string, portal.Druckvorgabe) (portal.Druckwahl, error) { return a.wahl, nil }
	l.taste("P", key.ModShortcut)
	warteVorschau(t, l)
	l.taste(key.NameReturn, 0)
	warteDruck(t, l)
	if a.anzahlSende != 1 {
		t.Errorf("zweiter Druck: %d Sendungen", a.anzahlSende)
	}
}

// Gegenprobe: Ohne Änderung bei offenem Dialog wird gedruckt, auch wenn dazwischen Bilder laufen.
func TestDruckOhneAenderungBeiOffenemDialog(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	a, schliessen := druckMitOffenemDialog(t, l)
	l.bild()
	l.bild()
	schliessen()
	warteDruck(t, l)
	if a.anzahlSende != 1 {
		t.Errorf("ohne Änderung nicht gedruckt: %d Sendungen, Meldung %+v", a.anzahlSende, l.e.meldung)
	}
}

// Ein anderes Dokument im Fenster (Wechsel der Aufnahme bei offenem Dialog) macht den Druck ebenso veraltet.
func TestDruckPruefenAnderesDokument(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(400, 300))
	anders, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 10, 10)))
	if err != nil {
		t.Fatal(err)
	}
	z := &l.e.druck
	z.laeuft, z.veraltet, z.dok, z.stand = true, new(atomic.Bool), anders, l.e.s.D.SchwaerzStand()
	t.Cleanup(func() { z.laeuft = false })
	l.e.druckPruefen()
	if !z.veraltet.Load() {
		t.Error("anderes Dokument: nicht veraltet")
	}
	z.veraltet.Store(false)
	z.dok = l.e.s.D
	l.e.druckPruefen()
	if z.veraltet.Load() {
		t.Error("gleiches Dokument, gleicher Stand: veraltet")
	}
}

// Eine Schwärzung, die im Bild selbst über ein Ereignis entsteht (Loslassen des Zugs), markiert den Druck noch in
// diesem Bild (druckPruefen am Ende des Bilds): Der Dialog kann zwischen zwei Bildern antworten.
func TestDruckPruefenAmEndeDesBilds(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.taste("B", 0)
	z := &l.e.druck
	z.laeuft, z.veraltet, z.dok, z.stand = true, new(atomic.Bool), l.e.s.D, l.e.s.D.SchwaerzStand()
	t.Cleanup(func() { z.laeuft = false })
	a, b := l.bildPt(image.Pt(10, 10)), l.bildPt(image.Pt(60, 40))
	l.maus(pointer.Move, a, 0)
	l.setle()
	l.maus(pointer.Press, a, pointer.ButtonPrimary)
	l.setle()
	l.maus(pointer.Move, b, pointer.ButtonPrimary)
	l.setle()
	if z.veraltet.Load() {
		t.Fatal("schon vor dem Loslassen veraltet")
	}
	l.maus(pointer.Release, b, 0)
	l.bild() // genau ein Bild: darin entsteht die Schwärzung
	if l.e.s.D.SchwaerzStand() == z.stand {
		t.Fatal("der Zug hat nicht geschwärzt")
	}
	if !z.veraltet.Load() {
		t.Error("Schwärzung im Bild, Druck nach dem Bild nicht als veraltet markiert")
	}
}
