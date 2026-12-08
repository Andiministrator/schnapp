// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"strconv"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
)

// F-1553: Die Hälften der Web-Tafel behalten in jedem Fenster mindestens webMinHalbeDp; ist das Fenster niedriger als
// die Anordnung braucht (webMinHoehe), rollt der Inhalt zwischen Kopf und Fuß, jedes Bedienelement bleibt erreichbar.

func webSicht(l *menueLauf) image.Rectangle {
	r := l.e.web.tafelR
	r.Min.Y += tafelKopfDp
	r.Max.Y -= tafelFussDp
	return r
}

func TestWebTafelNiedrigeFensterBehaltenHaelften(t *testing.T) {
	for _, f := range []image.Point{{1000, 330}, {1000, 240}, {700, 330}, {600, 500}, {480, 320}, {480, 480}} {
		t.Run(strconv.Itoa(f.X)+"x"+strconv.Itoa(f.Y), func(t *testing.T) {
			l := neuerWebLauf(t, f, 300, 200)
			l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
			w := &l.e.web
			warteWebLang(t, l, "Rendern", func() bool { return w.vorlage != nil })
			l.setle()
			if w.tafelR.Dy() > f.Y || w.tafelR.Dx() > f.X {
				t.Errorf("Tafel %v größer als das Fenster %v", w.tafelR, f)
			}
			for i := range 2 {
				if r := w.halb[i].r; r.Dy() < webMinHalbeDp || r.Dx() < webMinHalbeDp {
					t.Errorf("Hälfte %d %v kleiner als %d dp", i, r, webMinHalbeDp)
				}
			}
			// Jedes Ziel der Tab-Folge liegt nach dem Fokussieren im sichtbaren Inhalt oder im Fuß.
			sicht := webSicht(l)
			for _, z := range w.ziele() {
				w.fokusAuf(z)
				l.setle()
				if r := w.rahmen[z]; r.Empty() || (!r.In(sicht) && !r.In(w.tafelR)) ||
					(z < wzMetadaten && !r.In(sicht)) { // ab wzMetadaten: Fußzeile (ADR-0077 Punkt 5)
					t.Errorf("Ziel %d: %v nicht im sichtbaren Inhalt %v (rollen %d von %d)", z, r, sicht, w.roll.rollen, w.roll.rollMax)
				}
			}
			l.taste(key.NameEscape, 0)
		})
	}
}

// Passt der Inhalt nicht, rollt das Mausrad außerhalb der Hälften; über einer Hälfte verschiebt es das Bild.
func TestWebTafelRolltMitDemRad(t *testing.T) {
	l := neuerWebLauf(t, image.Pt(480, 320), 900, 700)
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	w := &l.e.web
	warteWebLang(t, l, "Rendern", func() bool { return w.vorlage != nil })
	l.setle()
	if w.roll.rollMax <= 0 {
		t.Fatalf("Inhalt rollt nicht (rollMax %d)", w.roll.rollMax)
	}
	h0 := w.halb[0].r
	// über der Bedienung (nach dem Rollen ans Ende) rollt das Rad zurück
	w.roll.rollen = w.roll.rollMax
	l.setle()
	unten := w.roll.rollen
	b := w.rahmen[wzFormat]
	l.rad(b.Min.Add(image.Pt(2, 2)), f32.Pt(0, -80), 0, 0)
	if w.roll.rollen >= unten {
		t.Errorf("Rad über der Bedienung rollt nicht: %d → %d", unten, w.roll.rollen)
	}
	// über einer Hälfte bleibt der Versatz, die Ansicht verschiebt sich
	w.roll.rollen = 0
	l.setle()
	halb, bild := l.e.webMasse()
	vor := w.ans.wirksameMitte(halb, bild)
	l.rad(w.halb[0].r.Min.Add(image.Pt(10, 10)), f32.Pt(0, 60), 0, 0)
	if w.roll.rollen != 0 || w.ans.wirksameMitte(halb, bild) == vor {
		t.Errorf("Rad über der Hälfte %v: Versatz %d, Mitte %v → %v", h0, w.roll.rollen, vor, w.ans.wirksameMitte(halb, bild))
	}
	l.taste(key.NameEscape, 0)
}

// Bild↑/↓ rollen die Web-Tafel wie die Exporttafel (ADR-0069 Nachtrag 2).
func TestWebTafelRolltMitBildTasten(t *testing.T) {
	l := neuerWebLauf(t, image.Pt(480, 320), 900, 700)
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	w := &l.e.web
	warteWebLang(t, l, "Rendern", func() bool { return w.vorlage != nil })
	l.setle()
	if w.roll.rollMax <= 0 {
		t.Fatalf("Inhalt rollt nicht (rollMax %d)", w.roll.rollMax)
	}
	w.roll.rollen = 0
	l.setle()
	l.taste(key.NamePageDown, 0)
	if w.roll.rollen <= 0 {
		t.Fatalf("Bild↓ rollt nicht: %d", w.roll.rollen)
	}
	l.taste(key.NamePageUp, 0)
	if w.roll.rollen != 0 {
		t.Errorf("Bild↑ rollt nicht zurück: %d", w.roll.rollen)
	}
	l.taste(key.NameEscape, 0)
}
