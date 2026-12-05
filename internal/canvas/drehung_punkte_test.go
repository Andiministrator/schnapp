// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"
	"math"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0062 Nachtrag 11, Karte #446: Ein einzelnes Objekt, das über seine Punkte dreht (Pfeil, Linie, Textmarker,
// Freihand, Vieleck), zeigt einen Drehgriff über der Mitte der Oberkante seines Rahmens und dreht daran frei um die
// Mitte des Rahmens beim Druck, als ein Schritt; die Fußzeile nennt den gezogenen Winkel.
func TestDrehgriffEinzelnesPunktObjekt(t *testing.T) {
	strich := document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 4}
	textmarker := document.GeraderPfeil(document.Pt(120, 140), document.Pt(220, 140), strich)
	textmarker.Mischung = document.MischMultiplizieren
	for _, fall := range []struct {
		name string
		o    document.Objekt
	}{
		{"Pfeil", document.GeraderPfeil(document.Pt(120, 120), document.Pt(220, 160), strich)},
		{"Linie", func() document.Objekt {
			p := document.GeraderPfeil(document.Pt(120, 120), document.Pt(220, 160), strich)
			return p.MitKoepfen(document.KopfKeine, document.KopfKeine)
		}()},
		{"Textmarker", textmarker},
		{"Freihand", document.NeuerFreihand([]document.Punkt{{X: 120, Y: 120}, {X: 160, Y: 150}, {X: 220, Y: 130}}, strich)},
		{"Vieleck", document.NeuesVieleck([]document.Punkt{{X: 120, Y: 120}, {X: 220, Y: 120}, {X: 170, Y: 180}}, strich,
			color.NRGBA{})},
	} {
		t.Run(fall.name, func(t *testing.T) {
			s, k := drehSitzung(t, fall.o)
			o := objektVon(t, s, k)
			r := o.Grenzen()
			m := document.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
			g, fuss, ok := s.Drehgriff()
			if !ok || !nahe(fuss, f(m.X, r.Min.Y), 1e-9) || !nahe(g, f(m.X, r.Min.Y-DrehgriffDp), 1e-9) {
				t.Fatalf("Drehgriff %v, Fuß %v (ok %v)", g, fuss, ok)
			}
			if _, ok := s.RahmenMehrerer(); ok {
				t.Error("gemeinsamer Rahmen bei einem einzelnen Objekt in Ruhe")
			}
			if z := s.Zeiger(&g); z != ZeigerDrehen {
				t.Errorf("Zeiger über dem Drehgriff: %d", z)
			}
			pm, _ := document.PunktMitte(o) // gedreht wird um die feste Mitte (ADR-0062 Nachtrag 12)
			vor := s.D.Stand()
			s.Druecken(g, TastePrimaer)
			// Der Griff steht über der Rahmenmitte m; der Winkel zählt um pm: Ziel so, dass genau 90° überstrichen sind.
			start := winkelUm(g, f(pm.X, pm.Y)) * math.Pi / 180
			ziel := f(pm.X, pm.Y).Plus(document.Pt(math.Cos(start+math.Pi/2), math.Sin(start+math.Pi/2)).Mal(80))
			s.Ziehen(ziel)
			if !feldDreht(s.FussFelder(nil), 90) {
				t.Errorf("Fußzeile im Zug: %+v", s.FussFelder(nil))
			}
			if _, ok := s.RahmenMehrerer(); !ok {
				t.Error("im Zug kein gedrehter Rahmen")
			}
			s.Loslassen(ziel)
			want, _ := document.DreheUmPunkt(o, 90, pm)
			if n := objektVon(t, s, k); !document.Gleich(n, want) {
				t.Errorf("nach dem Zug:\n%+v\nSoll\n%+v", n, want)
			}
			if !s.Rueckgaengig() || s.D.Stand() != vor || !document.Gleich(objektVon(t, s, k), o) {
				t.Error("Drehen ist nicht ein Rückgängig-Schritt")
			}
		})
	}
}

// ADR-0062 Nachtrag 11: Feld „Rotation“ am Pfeil: gezeigt und bedienbar, ±1°/±15° und ↺ ↻ drehen um die Mitte des
// Rahmens, ein eingetippter Winkel dreht um so viel (kein gespeicherter Winkel), 0 tut nichts, „Reset rotation“ grau.
func TestDrehfeldPunktObjekt(t *testing.T) {
	o := document.GeraderPfeil(document.Pt(150, 150), document.Pt(250, 150), document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 4})
	s, k := drehSitzung(t, o)
	if i := s.Seitenleiste(); !i.Drehung || !i.DrehungAn {
		t.Fatalf("Zeile Rotation gezeigt %v, bedienbar %v", i.Drehung, i.DrehungAn)
	}
	if _, _, ok := s.DrehungWert(); ok {
		t.Error("ein Pfeil meldet einen gespeicherten Winkel")
	}
	if s.KannDrehungZuruecksetzen() {
		t.Error("„Reset rotation“ am Pfeil nicht grau")
	}
	mitte := document.Pt(200, 150)
	if !s.DrehungStufe(90) {
		t.Fatal("↻ dreht nicht")
	}
	v := objektVon(t, s, k).(document.Pfeil)
	if !fast(v.A, document.Pt(200, 100)) || !fast(v.B, document.Pt(200, 200)) {
		t.Errorf("↻: %v → %v", v.A, v.B)
	}
	vor := s.D.Stand()
	if !s.SetzeDrehungText("0") || s.D.Stand() != vor {
		t.Error("0 ° ändert etwas")
	}
	if !s.SetzeDrehungText("-90") {
		t.Fatal("eingetippter Winkel dreht nicht")
	}
	v = objektVon(t, s, k).(document.Pfeil)
	if !fast(v.A, document.Pt(150, 150)) || !fast(v.B, document.Pt(250, 150)) {
		t.Errorf("−90 eingetippt: %v → %v", v.A, v.B)
	}
	if !s.DrehungStufe(15) {
		t.Fatal("+15° dreht nicht")
	}
	v = objektVon(t, s, k).(document.Pfeil)
	w := 15 * math.Pi / 180
	soll := mitte.Plus(document.Pt(math.Cos(w), math.Sin(w)).Mal(50))
	if !nahe(v.B, soll, 0.01) {
		t.Errorf("+15°: B %v, Soll %v", v.B, soll)
	}
}

// Ein gesperrter Pfeil zeigt keinen Drehgriff (wie ein gesperrtes Objekt mit Winkel, TestDrehgriffNurWoErGilt).
func TestDrehgriffPunktObjektGesperrt(t *testing.T) {
	s, k := drehSitzung(t, document.GeraderPfeil(document.Pt(120, 120), document.Pt(220, 160),
		document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 4}))
	s.SchalteGesperrt(k)
	s.WaehleEbene(k)
	if _, _, ok := s.Drehgriff(); ok {
		t.Error("Drehgriff am gesperrten Pfeil")
	}
	if s.KannDrehungSetzen() {
		t.Error("Feld am gesperrten Pfeil bedienbar")
	}
}
