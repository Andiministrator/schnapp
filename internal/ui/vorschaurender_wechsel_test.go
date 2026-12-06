// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"testing"

	"gioui.org/io/key"
)

// F-1534 (Kritik sk2-a A-1, A-2): Wechselt die Aufnahme, während das Vorschau-Rendern der alten läuft, hängt sich die
// nächste Tafel nicht daran (der Verlaufsstand allein unterscheidet zwei Aufnahmen nicht, der Dokumentzeiger schon),
// und nach dem Ende des Renderns hält das Fenster das verlassene Dokument nicht mehr fest.
func TestVorschauWechselWaehrendRendern(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	mitDruckAttrappe(t, &druckAttrappe{})
	z := mitRenderZaehler(t)
	l.taste("P", key.ModShortcut)
	if !l.e.dt.offen {
		t.Fatal("Tafel öffnet nicht")
	}
	altAbzug := l.e.dt.d
	l.e.dt.offen = false // wie TestTafelWechselHinterDrucktafel: Sperre aus
	l.e.uebernimm(Geoeffnet{Titel: "neu.png", Dokument: freiTestDokument(t), Rettung: &leistenRettung{}})
	l.setle()
	l.taste("P", key.ModShortcut)
	if !l.e.dt.offen {
		t.Fatalf("Tafel öffnet nach Wechsel nicht: %q", l.e.druckGrau())
	}
	if l.e.dt.d == altAbzug || !l.e.dt.vv.neu {
		t.Errorf("neue Tafel hängt am Rendern der alten Aufnahme: gleicher Abzug %v, vv %+v", l.e.dt.d == altAbzug, l.e.dt.vv)
	}
	close(z.tor)
	warteVorschau(t, l)
	if g, soll := l.e.dt.vorlage.bild.Bounds().Size(), l.e.s.D.AusgabeGroesse(); g != soll {
		t.Errorf("Vorschau %v, Soll die neue Aufnahme %v", g, soll)
	}
	l.taste(key.NameEscape, 0)
	if l.e.vl.ch != nil || l.e.vl.stand.dok != nil || l.e.vl.d != nil {
		t.Errorf("nach dem Rendern hält das Fenster noch ein Dokument: %+v", l.e.vl)
	}
}
