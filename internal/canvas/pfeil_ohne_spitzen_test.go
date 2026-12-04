// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// ADR-0031 Nachtrag 21 Punkt 1 (F-1432): Das Werkzeug Pfeil mit beiden Spitzen „keine“ — über die Leiste oder aus einer
// älteren tools.ini, in der so Linien gezeichnet wurden — merkt Änderungen am eben gezeichneten Objekt im eigenen Stil;
// eine Spitze am Objekt kehrt ins Werkzeug zurück. Mit Auswählen oder dem Werkzeug Linie bleibt dasselbe Objekt eine Linie.
func TestWerkzeugPfeilOhneSpitzen(t *testing.T) {
	for _, weg := range []string{"Leiste", "tools.ini"} {
		t.Run(weg, func(t *testing.T) {
			s, _, _ := sitzung(t)
			if weg == "Leiste" {
				s.SetzeWerkzeug(WerkzeugPfeil)
				s.SetzeKopf(false, document.KopfKeine)
			} else {
				liste, warn := settings.ParseWerkzeugStile("tools.ini", "[arrow]\nend_head = none\nwidth = 6\n")
				if len(warn) > 0 || len(liste) == 0 {
					t.Fatalf("alte tools.ini: %v %v", liste, warn)
				}
				s.SetzeWerkzeugStile(liste)
				s.SetzeWerkzeug(WerkzeugPfeil)
			}
			linieVor := s.stilVon(WerkzeugLinie).Breite
			zieh(s, f(60, 60), f(150, 80))
			o := letztes(t, s)
			if p := o.(document.Pfeil); !istLinie(p) || s.Auswahl != o.Kennung() {
				t.Fatalf("Pfeil ohne Spitzen %+v, Auswahl %d", p, s.Auswahl)
			}
			if w, _ := objektWerkzeug(o); w != WerkzeugLinie {
				t.Errorf("Objekt allein gilt als %v (Ebenenliste: Linie)", w)
			}
			if z := s.stilZiel(); z != WerkzeugPfeil {
				t.Errorf("Stil-Ziel %v", z)
			}
			if i := s.Seitenleiste(); i.Werkzeug != WerkzeugPfeil || !i.Pfeilform {
				t.Errorf("Leiste %+v", i)
			}
			if a, ok := s.SchnellArt(); !ok || a != SchnellPfeil {
				t.Errorf("Schnellstil-Art %v", a)
			}
			s.SetzeBreite(17)
			if b := s.stilVon(WerkzeugPfeil).Breite; b != 17 {
				t.Errorf("Breite im Stil des Pfeils %v", b)
			}
			if b := s.stilVon(WerkzeugLinie).Breite; b != linieVor {
				t.Errorf("Stil der Linie geändert: %v → %v", linieVor, b)
			}
			lin := s.stilVon(WerkzeugLinie)
			farbe := color.NRGBA{R: 12, G: 34, B: 56, A: 255}
			s.SetzeFarbe(farbe)
			if st := s.stilVon(WerkzeugPfeil); st.Farbe != farbe && st.Fuellung != farbe {
				t.Errorf("Farbe nicht im Stil des Pfeils: %v / %v", st.Farbe, st.Fuellung)
			}
			if st := s.stilVon(WerkzeugLinie); st.Farbe != lin.Farbe || st.Fuellung != lin.Fuellung {
				t.Errorf("Farbe im Stil der Linie gemerkt: %v / %v", st.Farbe, st.Fuellung)
			}
			s.SetzeKopf(false, document.KopfDreieck)
			if e := s.stilVon(WerkzeugPfeil).KopfEnde; e != document.KopfDreieck {
				t.Errorf("Spitze kehrt nicht ins Werkzeug zurück: %v", e)
			}
			zieh(s, f(10, 90), f(60, 95))
			if p := letztes(t, s).(document.Pfeil); p.Ende != document.KopfDreieck || p.Strich.Breite != 17 {
				t.Errorf("nächster Pfeil: Ende %v Breite %v", p.Ende, p.Strich.Breite)
			}
		})
	}
}

// Gegenprobe: Mit Auswählen bzw. dem Werkzeug Linie ist ein Pfeil ohne Spitzen eine Linie; Änderungen merkt der Stil der
// Linie (Nachtrag 20 Punkt 3 bleibt).
func TestLinieBleibtLinieOhneWerkzeugPfeil(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugLinie)
	zieh(s, f(60, 60), f(150, 80))
	id := letztes(t, s).Kennung()
	if z := s.stilZiel(); z != WerkzeugLinie {
		t.Errorf("Werkzeug Linie: Stil-Ziel %v", z)
	}
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(id)
	if z := s.stilZiel(); z != WerkzeugLinie {
		t.Errorf("Auswählen: Stil-Ziel %v", z)
	}
	pfeilVor := s.stilVon(WerkzeugPfeil).Breite
	s.SetzeBreite(13)
	if s.stilVon(WerkzeugLinie).Breite != 13 || s.stilVon(WerkzeugPfeil).Breite != pfeilVor {
		t.Errorf("Breite: Linie %v, Pfeil %v", s.stilVon(WerkzeugLinie).Breite, s.stilVon(WerkzeugPfeil).Breite)
	}
}
