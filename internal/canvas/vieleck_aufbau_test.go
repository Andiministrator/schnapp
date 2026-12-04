// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// dreiEcken setzt drei Ecken eines gültigen Vielecks.
func dreiEcken(s *Sitzung) {
	eckKlick(s, f(60, 10))
	eckKlick(s, f(150, 10))
	eckKlick(s, f(150, 90))
}

// F-1466: Ein Setter, der den Stand braucht (Rand erweitern), übernimmt die Form im Aufbau vorher; das nächste
// Rückgängig nimmt dann den Rand, nicht eine Ecke.
func TestVieleckSetterUebernimmtAufbau(t *testing.T) {
	s, n := vieleckSitzung(t)
	dreiEcken(s)
	if !s.ErweitereRand() || s.VieleckLaeuft() || len(s.D.Objekte()) != n+1 || !s.D.HatRand() {
		t.Fatalf("Rand erweitern: läuft %v, Objekte %d (Soll %d), Rand %v", s.VieleckLaeuft(), len(s.D.Objekte()), n+1,
			s.D.HatRand())
	}
	if !s.Rueckgaengig() || s.D.HatRand() || len(s.D.Objekte()) != n+1 {
		t.Errorf("Rückgängig nach dem Rand: Rand %v, Objekte %d", s.D.HatRand(), len(s.D.Objekte()))
	}
	s2, _ := vieleckSitzung(t)
	dreiEcken(s2)
	if !s2.RahmenUebernehmen() || s2.VieleckLaeuft() {
		t.Error("RahmenUebernehmen übernimmt die Form im Aufbau nicht")
	}
}

// F-1467: Wiederholen wirkt im Aufbau nicht; eine Form, die ganz im Verborgenen läge, wird nicht angelegt.
func TestVieleckWiederholenUndVerborgen(t *testing.T) {
	s, n := vieleckSitzung(t)
	if err := s.D.SetzeAnsicht(image.Rect(0, 0, 100, 100), nil); err != nil {
		t.Fatal(err)
	}
	if !s.Rueckgaengig() {
		t.Fatal("kein Rückgängig")
	}
	dreiEcken(s)
	if s.Wiederholen() || !s.VieleckLaeuft() || s.D.Groesse() != image.Pt(200, 100) {
		t.Fatalf("Wiederholen im Aufbau: läuft %v, Größe %v", s.VieleckLaeuft(), s.D.Groesse())
	}
	// Die Ansicht ändert sich unter der Form (hier direkt am Dokument): Schließen legt nichts Verborgenes an.
	if err := s.D.SetzeAnsicht(image.Rect(0, 0, 50, 100), nil); err != nil {
		t.Fatal(err)
	}
	s.vl.ecken = []document.Punkt{document.Pt(150, 10), document.Pt(190, 10), document.Pt(190, 80)}
	s.Enter(false)
	if s.VieleckLaeuft() || len(s.D.Objekte()) != n {
		t.Errorf("verborgenes Vieleck: läuft %v, Objekte %d (Soll %d)", s.VieleckLaeuft(), len(s.D.Objekte()), n)
	}
}

// F-1470: Drei Ecken auf einer Geraden oder A, B, A, B schließen nicht.
func TestVieleckFlacheFormSchliesstNicht(t *testing.T) {
	s, n := vieleckSitzung(t)
	for _, p := range [][2]float64{{60, 10}, {100, 30}, {140, 50}} {
		eckKlick(s, f(p[0], p[1]))
	}
	if s.Enter(false) || !s.VieleckLaeuft() {
		t.Error("drei Ecken auf einer Geraden geschlossen")
	}
	s.Esc()
	for _, p := range [][2]float64{{60, 10}, {150, 10}, {60, 10}, {150, 10}} {
		eckKlick(s, f(p[0], p[1]))
	}
	if s.Enter(false) || len(s.D.Objekte()) != n {
		t.Errorf("A, B, A, B geschlossen: Objekte %d", len(s.D.Objekte()))
	}
}

// F-1472 (H11): Abbrechen während eines Drucks lässt keinen Druck stehen; die gesetzten Ecken bleiben.
func TestVieleckAbbrechenImDruck(t *testing.T) {
	s, _ := vieleckSitzung(t)
	eckKlick(s, f(60, 10))
	s.Druecken(f(90, 10), TastePrimaer)
	s.Abbrechen()
	s.Loslassen(f(90, 10))
	if s.vl.druck || s.VieleckEcken() != 1 || s.Zieht() {
		t.Errorf("nach Abbrechen: Druck %v, Ecken %d, zieht %v", s.vl.druck, s.VieleckEcken(), s.Zieht())
	}
}

// F-1472 (H13): An der Gesamtgrenze der Punkte meldet das Werkzeug Vieleck die Ablehnung, bevor eine Ecke entsteht.
func TestVieleckVollAnDerGesamtgrenze(t *testing.T) {
	s, _ := vieleckSitzung(t)
	pts := make([]document.Punkt, document.MaxVieleckEcken)
	for i := range pts {
		pts[i] = document.Pt(20+float64(i%100), 20+float64(i%7)*5+float64(i)/100)
	}
	st := document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 2}
	for i := 0; i < document.MaxFreihandGesamt/document.MaxVieleckEcken; i++ {
		if _, err := s.D.Hinzufuegen(document.NeuesVieleck(pts, st, color.NRGBA{})); err != nil {
			t.Fatalf("%d: %v", i, err)
		}
	}
	if a := s.Voll(); a != AblehnungFreihand {
		t.Errorf("Voll %v, Soll AblehnungFreihand", a)
	}
	eckKlick(s, f(60, 10))
	if s.VieleckLaeuft() || s.Abgelehnt() != AblehnungFreihand {
		t.Errorf("Klick an der Grenze: läuft %v, abgelehnt %v", s.VieleckLaeuft(), s.Abgelehnt())
	}
}

// F-1472 (H14, H15, H16): Zeiger am Eckgriff, Stil [polygon] in tools.ini, Schatten des Stils am geschlossenen Vieleck.
func TestVieleckZeigerStilSchatten(t *testing.T) {
	if griffZeiger(GriffEcke+2) != ZeigerGreifen {
		t.Error("Eckgriff ohne greifende Hand")
	}
	s, _ := vieleckSitzung(t)
	gefunden := false
	for _, w := range s.WerkzeugStile() {
		gefunden = gefunden || w.Art == settings.ArtVieleck
	}
	if !gefunden {
		t.Error("tools.ini ohne [polygon]")
	}
	s.SchalteSchatten()
	if !s.Stil.Schatten.An {
		t.Fatal("Schatten des Werkzeugs nicht eingeschaltet")
	}
	dreiEcken(s)
	s.Enter(false)
	if v, ok := letztes(t, s).(document.Vieleck); !ok || !v.Ebenenwerte().Schatten.An {
		t.Errorf("geschlossenes Vieleck ohne den Schatten des Stils: %+v", letztes(t, s))
	}
}
