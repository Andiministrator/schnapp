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
	// Neu geöffnet beginnt sie oben, auch wenn der aktive Eintrag (Mitte) in beiden Lagen zu sehen ist
	l.e.s.SetzeWerkzeug(en[len(en)/2].werkzeug)
	l.maus(pointer.Move, image.Pt(5, 200), 0)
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

// Kritik #426 K-2: Rollt das Rad die Zeile mit Tastaturfokus weg, behält sie den Fokus; Enter löst sie aus wie vorher.
func TestMenueFokusUeberlebtWegrollen(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(480, 320))
	en := l.werkzeugMenue()
	m := &l.e.menue
	l.e.menueOeffne(m.welches, true) // schließen …
	l.e.menueOeffne(m.welches, true) // … und per Tastatur öffnen: Fokus auf dem ersten Eintrag
	l.setle()
	if !l.fokus(&m.eintraege[0]) {
		t.Fatal("Vorlauf: Fokus nicht auf dem ersten Eintrag")
	}
	l.e.s.SetzeWerkzeug(en[1].werkzeug)
	mitteListe := image.Pt(m.pfeilRahmen[0].Min.X+20, (m.pfeilRahmen[0].Max.Y+m.pfeilRahmen[1].Min.Y)/2)
	l.menueRad(mitteListe, 10000)
	if !m.rahmen[0].Empty() || !l.fokus(&m.eintraege[0]) {
		t.Fatalf("weggerollt: Rahmen %v, Fokus %v", m.rahmen[0], l.fokus(&m.eintraege[0]))
	}
	l.taste(key.NameReturn, 0)
	if m.offen || l.e.s.Werkzeug != en[0].werkzeug {
		t.Errorf("Enter nach dem Wegrollen: offen %v, Werkzeug %v", m.offen, l.e.s.Werkzeug)
	}
}

// Kritik #426 K-1: Ein ruhender Zeiger auf dem Pfeilfeld am Anschlag weckt das Fenster nicht.
func TestMenuePfeilfeldAmAnschlagRuht(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(480, 320))
	l.werkzeugMenue()
	m := &l.e.menue
	l.maus(pointer.Move, mitte(m.pfeilRahmen[0]), 0) // oben, rollen 0
	l.setle()
	if m.ueberPfeil != 0 {
		t.Fatalf("Überfahren nicht erkannt: %d", m.ueberPfeil)
	}
	n := 0
	for range 20 {
		l.bild()
		if _, ok := l.r.WakeupTime(); ok {
			n++
		}
	}
	if n > 2 { // ohne Zeiger auf dem Feld weckt der Editor höchstens vereinzelt (Kritik-Kontrolle: 1 von 20)
		t.Errorf("am Anschlag %d von 20 Bildern mit Weckruf", n)
	}
}

// Kritik #426 K-4: Ende rollt bis an den unteren Anschlag; das Überfahren bleibt darin; Skala 2 rollt und klickt
// ebenso. Den Wechsel per Überfahren prüft TestNachpruefungWechselPerUeberfahrenBeginntOben (1000 × 320).
func TestMenueRollenRaender(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(480, 320))
	l.werkzeugMenue()
	m := &l.e.menue
	m.perTasteOffen = true
	l.taste(key.NameEnd, 0)
	if m.rollen != m.rollMax {
		t.Errorf("Ende: rollen %d, Soll %d", m.rollen, m.rollMax)
	}
	l.maus(pointer.Move, mitte(m.pfeilRahmen[1]), 0)
	l.setle()
	m.rollen = m.rollMax - 1 // eine Zeile Takt darüber hinaus darf nicht über das Ende
	m.pfeilNaechst = time.Time{}.Add(-time.Second)
	l.bild()
	if m.rollen != m.rollMax {
		t.Errorf("Überfahren über das Ende: %d > %d", m.rollen, m.rollMax)
	}
	g := neuerMenueLauf(t, image.Pt(960, 640))
	g.skala = 2
	g.setle()
	en := g.werkzeugMenue()
	gm := &g.e.menue
	g.menueRad(image.Pt(gm.pfeilRahmen[0].Min.X+20, (gm.pfeilRahmen[0].Max.Y+gm.pfeilRahmen[1].Min.Y)/2), 100000)
	if _, letzter := g.pruefeSichtbar(en); letzter != len(en)-1 {
		t.Fatalf("Skala 2: letzter sichtbar %d", letzter)
	}
	g.klick(mitte(gm.rahmen[len(en)-1]))
	if gm.offen || g.e.s.Werkzeug != en[len(en)-1].werkzeug {
		t.Error("Skala 2: Klick auf den letzten Eintrag wirkt nicht")
	}
}

// Kritik #426 K-5: Beim Öffnen rollt der aktive Eintrag ins Bild (hier das gewählte Werkzeug ganz unten).
func TestMenueAktiverEintragImBild(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(480, 320))
	en := l.werkzeugMenue()
	l.e.menueSchliesse(l.gtx(), false)
	l.e.s.SetzeWerkzeug(en[len(en)-1].werkzeug)
	l.setle()
	en = l.werkzeugMenue()
	m := &l.e.menue
	if !en[len(en)-1].aktiv {
		t.Fatalf("Vorlauf: letzter Eintrag nicht aktiv: Werkzeug %v, Eintrag %v %q", l.e.s.Werkzeug, en[len(en)-1].werkzeug, en[len(en)-1].text)
	}
	if _, letzter := l.pruefeSichtbar(en); letzter != len(en)-1 || m.rollen == 0 {
		t.Errorf("aktiver Eintrag außer Sicht: letzter sichtbar %d, rollen %d", letzter, m.rollen)
	}
}

// Verify V-6: Auch am unteren Anschlag weckt ein ruhender Zeiger auf dem Pfeilfeld das Fenster nicht.
func TestMenuePfeilfeldUntenAmAnschlagRuht(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(480, 320))
	l.werkzeugMenue()
	m := &l.e.menue
	m.rollen = m.rollMax
	l.bild()
	l.maus(pointer.Move, mitte(m.pfeilRahmen[1]), 0)
	l.setle()
	if m.ueberPfeil != 1 || m.rollen != m.rollMax {
		t.Fatalf("Vorlauf: ueberPfeil %d, rollen %d/%d", m.ueberPfeil, m.rollen, m.rollMax)
	}
	n := 0
	for range 20 {
		l.bild()
		if _, ok := l.r.WakeupTime(); ok {
			n++
		}
	}
	if n > 2 {
		t.Errorf("am unteren Anschlag %d von 20 Bildern mit Weckruf", n)
	}
}
