// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/canvas"
)

// ADR-0026 Nachtrag 13 (Karte #426, F-1296, F-1034): Lange Listen rollen, wenn auch die Mindestzeile nicht reicht.

// werkzeugMenue öffnet das Menü „Werkzeuge“ (das längste der Menüzeile) per Maus.
func (l *menueLauf) werkzeugMenue() []menueEintrag {
	l.t.Helper()
	for i := range menueAnzahl {
		en := l.e.menueEintraegeVon(i)
		if len(en) > 0 && en[0].hatWerkzeug {
			l.e.menueOeffne(i, false)
			l.setle()
			return l.e.menueEintraege()
		}
	}
	l.t.Fatal("kein Menü Werkzeuge")
	return nil
}

func (l *menueLauf) menueRad(p image.Point, dy float32) {
	l.maus(pointer.Move, p, 0)
	l.setle()
	l.r.Queue(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(float32(p.X), float32(p.Y)),
		Scroll: f32.Pt(0, dy)})
	l.setle()
}

// sichtbar prüft, dass jeder gezeigte Eintrag ganz zwischen den Pfeilfeldern im Fenster liegt.
func (l *menueLauf) pruefeSichtbar(en []menueEintrag) (erster, letzter int) {
	l.t.Helper()
	m := &l.e.menue
	erster, letzter = -1, -1
	for i := range en {
		r := m.rahmen[i]
		if r.Empty() {
			continue
		}
		if erster < 0 {
			erster = i
		}
		letzter = i
		if r.Min.Y < m.pfeilRahmen[0].Max.Y || r.Max.Y > m.pfeilRahmen[1].Min.Y || r.Max.Y > l.fenst.Y {
			l.t.Errorf("Eintrag %d bei %v ragt unter ein Pfeilfeld %v / %v", i, r, m.pfeilRahmen[0], m.pfeilRahmen[1])
		}
	}
	return erster, letzter
}

// Im kleinsten Fenster passt „Werkzeuge“ auch mit 20-dp-Zeilen nicht: die Liste rollt, der letzte Eintrag ist erst
// nach dem Rad zu sehen und dann per Klick wählbar.
func TestMenueRolltImKleinstenFenster(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(480, 320))
	en := l.werkzeugMenue()
	m := &l.e.menue
	if m.rollMax <= 0 || m.pfeilRahmen[0].Empty() || m.pfeilRahmen[1].Empty() {
		t.Fatalf("rollt nicht: rollMax %d, Pfeile %v", m.rollMax, m.pfeilRahmen)
	}
	if _, letzter := l.pruefeSichtbar(en); letzter == len(en)-1 {
		t.Fatal("letzter Eintrag ohne Rollen sichtbar")
	}
	mitteListe := image.Pt(m.pfeilRahmen[0].Min.X+20, (m.pfeilRahmen[0].Max.Y+m.pfeilRahmen[1].Min.Y)/2)
	l.menueRad(mitteListe, 10000)
	if m.rollen != m.rollMax || !m.offen {
		t.Fatalf("Rad: rollen %d von %d, offen %v", m.rollen, m.rollMax, m.offen)
	}
	erster, letzter := l.pruefeSichtbar(en)
	if letzter != len(en)-1 || erster == 0 {
		t.Fatalf("nach dem Rad sichtbar %d bis %d von %d", erster, letzter, len(en))
	}
	l.klick(mitte(m.rahmen[letzter]))
	if m.offen || l.e.s.Werkzeug != en[letzter].werkzeug {
		t.Errorf("Klick auf den letzten Eintrag: offen %v, Werkzeug %v (Soll %v)", m.offen, l.e.s.Werkzeug, en[letzter].werkzeug)
	}
	// Neu geöffnet beginnt sie oben
	l.werkzeugMenue()
	if m.rollen != 0 {
		t.Errorf("neu geöffnet bei %d", m.rollen)
	}
}

// Pfeilfelder: ein Klick rollt eine Seite und schließt die Liste nicht; Überfahren rollt im Takt eine Zeile.
func TestMenuePfeilfelder(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(480, 320))
	l.werkzeugMenue()
	m := &l.e.menue
	l.klick(mitte(m.pfeilRahmen[1]))
	if !m.offen || m.rollen == 0 {
		t.Fatalf("Klick aufs untere Pfeilfeld: offen %v, rollen %d", m.offen, m.rollen)
	}
	l.klick(mitte(m.pfeilRahmen[0]))
	if !m.offen || m.rollen != 0 {
		t.Fatalf("Klick aufs obere Pfeilfeld: offen %v, rollen %d", m.offen, m.rollen)
	}
	// Überfahren des unteren Felds: nach Ablauf des Takts eine Zeile weiter
	l.maus(pointer.Move, mitte(m.pfeilRahmen[1]), 0)
	l.setle()
	if m.ueberPfeil != 1 {
		t.Fatalf("Überfahren nicht erkannt: %d", m.ueberPfeil)
	}
	vor := m.rollen
	m.pfeilNaechst = time.Time{}.Add(-time.Second) // Takt abgelaufen (die Testuhr steht)
	l.bild()
	if m.rollen <= vor {
		t.Errorf("Überfahren rollt nicht: %d → %d", vor, m.rollen)
	}
	l.maus(pointer.Move, image.Pt(5, 5), 0)
	l.setle()
	if m.ueberPfeil != -1 {
		t.Errorf("nach dem Verlassen ueberPfeil %d", m.ueberPfeil)
	}
}

// Tastatur: Ende rollt den letzten Eintrag ins Bild, Pos1 zurück nach oben.
func TestMenueRollenFolgtDemFokus(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(480, 320))
	l.werkzeugMenue()
	m := &l.e.menue
	m.perTasteOffen = true
	l.taste(key.NameEnd, 0)
	en := l.e.menueEintraege()
	if _, letzter := l.pruefeSichtbar(en); letzter != len(en)-1 || m.rollen == 0 {
		t.Fatalf("Ende: letzter sichtbar %d, rollen %d", letzter, m.rollen)
	}
	l.taste(key.NameHome, 0)
	if erster, _ := l.pruefeSichtbar(en); erster != 0 || m.rollen != 0 {
		t.Errorf("Pos1: erster sichtbar %d, rollen %d", erster, m.rollen)
	}
}

// Passt die Liste (gestaucht oder nicht), rollt nichts und es gibt keine Pfeilfelder.
func TestMenueOhneRollen(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.werkzeugMenue()
	m := &l.e.menue
	if m.rollMax != 0 || !m.pfeilRahmen[0].Empty() {
		t.Fatalf("rollt im großen Fenster: %d, %v", m.rollMax, m.pfeilRahmen)
	}
	l.menueRad(mitte(m.rahmen[0]), 500)
	if m.rollen != 0 || l.e.s.Werkzeug != canvas.WerkzeugAuswahl {
		t.Errorf("Rad ohne Rollen: rollen %d", m.rollen)
	}
}
