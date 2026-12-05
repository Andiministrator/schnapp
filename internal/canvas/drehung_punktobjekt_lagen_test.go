// SPDX-License-Identifier: GPL-3.0-or-later

// Tests aus dem Verify (Fable) Sprint 14 zu ADR-0062 Nachtrag 12: Drift über viele Schritte, ein drehendes Objekt unter
// mehreren (V-4), ungleich verteilte Freihand-Punkte (V-5), gebogener Pfeil, Werkzeugwechsel.
package canvas

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

func vStrich() document.Strich { return document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 4} }

func maxAbw(a, b []document.Punkt) float64 {
	m := 0.0
	for i := range a {
		m = math.Max(m, a[i].Minus(b[i]).Laenge())
	}
	return m
}

// Drift: n Schritte zu 1° gegen den Ausgangsstand (volle Umdrehungen) bei Freihand und Vieleck.
func TestVerifyDrift(t *testing.T) {
	punkte := []document.Punkt{{X: 150.13, Y: 100.27}, {X: 250.41, Y: 110.09}, {X: 190.77, Y: 170.31}, {X: 160.5, Y: 140.25}, {X: 170.33, Y: 120.11}}
	for _, fall := range []struct {
		name string
		o    document.Objekt
	}{
		{"Freihand", document.NeuerFreihand(punkte, vStrich())},
		{"Vieleck", document.NeuesVieleck(punkte, vStrich(), color.NRGBA{})},
	} {
		s, k := drehSitzung(t, fall.o)
		start := punkteVon(objektVon(t, s, k))
		m0, _ := document.PunktMitte(objektVon(t, s, k))
		for _, runden := range []int{1, 10, 50} {
			s2, k2 := drehSitzung(t, fall.o)
			abgelehnt := 0
			for i := 0; i < 360*runden; i++ {
				if !s2.DrehungStufe(1) {
					abgelehnt++
				}
			}
			m, _ := document.PunktMitte(objektVon(t, s2, k2))
			abw := maxAbw(start, punkteVon(objektVon(t, s2, k2)))
			t.Logf("%s: %d Umdrehungen in 1°-Schritten: größte Abweichung einer Ecke %.3f px, Mitte gewandert %.3f px, abgelehnt %d",
				fall.name, runden, abw, m.Minus(m0).Laenge(), abgelehnt)
			// Grenze aus ADR-0062 Nachtrag 12 Punkt 5: Rundung auf 1/100 px je Schritt, eine Umdrehung höchstens rund 0,3 px
			if grenze := 0.3 * float64(runden); abgelehnt > 0 || abw > grenze || m.Minus(m0).Laenge() > 0.1*float64(runden) {
				t.Errorf("%s, %d Umdrehungen: Abweichung %.3f (Grenze %.1f), Mitte %.3f, abgelehnt %d", fall.name, runden, abw,
					grenze, m.Minus(m0).Laenge(), abgelehnt)
			}
		}
		// hin und zurück, viele Male
		s3, k3 := drehSitzung(t, fall.o)
		for i := 0; i < 200; i++ {
			s3.DrehungStufe(37)
			s3.DrehungStufe(-37)
		}
		if abw := maxAbw(start, punkteVon(objektVon(t, s3, k3))); abw > 0.05 {
			t.Errorf("%s: 200 × (+37°, −37°): Abweichung %.3f px, Soll höchstens 0,05", fall.name, abw)
		}
	}
}

func punkteVon(o document.Objekt) []document.Punkt {
	switch v := o.(type) {
	case document.Freihand:
		return append([]document.Punkt(nil), v.Punkte()...)
	case document.Vieleck:
		return append([]document.Punkt(nil), v.Punkte()...)
	case document.Pfeil:
		return []document.Punkt{v.A, v.B, v.K}
	}
	return nil
}

// Ein drehendes Punkt-Objekt plus eine Lupe gewählt: Menü dreht um die Rahmenmitte, der Drehgriff um PunktMitte?
func TestVerifyEinDrehendesUnterMehreren(t *testing.T) {
	pf := document.Pfeil{A: document.Pt(120, 200), B: document.Pt(220, 200), K: document.Pt(170, 120), Strich: vStrich()}
	s, k := drehSitzung(t, pf)
	lupe := document.Lupe{Quelle: document.R(document.Pt(20, 20), document.Pt(40, 40)), Ziel: document.R(document.Pt(300, 20), document.Pt(340, 60)), Strich: vStrich()}
	if _, err := s.D.Hinzufuegen(lupe); err != nil {
		t.Fatalf("Lupe: %v", err)
	}
	if !s.WaehleAlle() {
		t.Fatal("alle")
	}
	o := objektVon(t, s, k)
	pm, _ := document.PunktMitte(o)
	r := o.Grenzen()
	rm := document.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
	t.Logf("PunktMitte %v, Rahmenmitte %v, Grenzen %v", pm, rm, r)
	if !s.Drehe(90) {
		t.Fatalf("Drehe abgelehnt (%v)", s.Abgelehnt())
	}
	n := objektVon(t, s, k).(document.Pfeil)
	umPM, _ := document.DreheUmPunkt(o, 90, pm)
	umRM, _ := document.DreheUmPunkt(o, 90, rm)
	t.Logf("Menü mit Lupe: A %v B %v; um PunktMitte wäre A %v; um Rahmenmitte A %v", n.A, n.B, umPM.(document.Pfeil).A, umRM.(document.Pfeil).A)
	if !document.Gleich(n, umPM) {
		t.Errorf("Pfeil+Lupe gewählt: Menü dreht NICHT um PunktMitte (einzeln gewählt täte es das)")
	}
	s.Drehe(-90)
	z := objektVon(t, s, k).(document.Pfeil)
	t.Logf("nach +90/−90 mit Lupe: A %v (vorher %v), Abweichung %.3f", z.A, pf.A, z.A.Minus(pf.A).Laenge())
	// Drehgriff im selben Zustand
	g, _, ok := s.Drehgriff()
	if !ok {
		t.Fatal("kein Drehgriff an Pfeil und Lupe")
	}
	{
		vor := objektVon(t, s, k)
		pm2, _ := document.PunktMitte(vor)
		s.Druecken(g, TastePrimaer)
		start := winkelUm(g, f(pm2.X, pm2.Y)) * math.Pi / 180
		ziel := f(pm2.X, pm2.Y).Plus(document.Pt(math.Cos(start+math.Pi/2), math.Sin(start+math.Pi/2)).Mal(80))
		s.Ziehen(ziel)
		s.Loslassen(ziel)
		want, _ := document.DreheUmPunkt(vor, 90, pm2)
		if !document.Gleich(objektVon(t, s, k), want) {
			t.Error("Drehgriff mit Lupe dreht nicht um PunktMitte")
		}
	}
}

// Sehr ungleich verteilte Freihand-Punkte: Abstand Schwerpunkt ↔ Rahmenmitte; Drehen am Bildrand.
func TestVerifyUngleichVerteilt(t *testing.T) {
	var ps []document.Punkt
	for i := 0; i < 60; i++ { // Knäuel links
		w := float64(i) * 0.7
		ps = append(ps, document.Pt(60+8*math.Cos(w), 150+8*math.Sin(w)))
	}
	ps = append(ps, document.Pt(340, 150)) // langer gerader Auslauf nach rechts
	s, k := drehSitzung(t, document.NeuerFreihand(ps, vStrich()))
	o := objektVon(t, s, k)
	pm, _ := document.PunktMitte(o)
	r := o.Grenzen()
	t.Logf("Grenzen %v, Rahmenmitte x=%.1f, PunktMitte %v", r, (r.Min.X+r.Max.X)/2, pm)
	// V-5: Schwerpunkt der Linie nach Bogenlänge, nicht der Punkte (bloßes Mittel x ≈ 64,5 im Knäuel)
	if pm.X < 100 {
		t.Errorf("PunktMitte %v liegt im Knäuel, Soll nach Bogenlänge gewichtet", pm)
	}
	ok := s.DrehungStufe(90)
	n := objektVon(t, s, k)
	t.Logf("90° im Feld: ok=%v abgelehnt=%v, Grenzen danach %v (Bild 400×300)", ok, s.Abgelehnt(), n.Grenzen())
	ok = s.DrehungStufe(180)
	t.Logf("weitere 180°: ok=%v, Grenzen %v", ok, objektVon(t, s, k).Grenzen())
}

// Gebogener Pfeil, K weit außerhalb: Mitte von A und B, Rahmen, Drehgriff.
func TestVerifyGebogenerPfeil(t *testing.T) {
	pf := document.Pfeil{A: document.Pt(180, 250), B: document.Pt(220, 250), K: document.Pt(200, -400), Strich: vStrich()}
	s, k := drehSitzung(t, pf)
	o := objektVon(t, s, k)
	pm, _ := document.PunktMitte(o)
	t.Logf("Grenzen %v, PunktMitte %v", o.Grenzen(), pm)
	g, fuss, ok := s.Drehgriff()
	t.Logf("Drehgriff %v Fuß %v ok %v (Fenster 448×348)", g, fuss, ok)
	if !ok || pm != document.Pt(200, 250) || !s.inLeinwand(g) {
		t.Errorf("gebogener Pfeil: Drehgriff %v (ok %v, in der Leinwand %v), PunktMitte %v, Soll (200, 250)", g, ok, s.inLeinwand(g), pm)
	}
	for _, d := range []float64{90, 180, 45} {
		s2, k2 := drehSitzung(t, pf)
		okd := s2.DrehungStufe(d)
		t.Logf("Stufe %v°: ok=%v abgelehnt=%v Grenzen %v", d, okd, s2.Abgelehnt(), objektVon(t, s2, k2).Grenzen())
	}
}

// Werkzeugwechsel: Zeile und Drehgriff, Kürzel im Zeichenwerkzeug.
func TestVerifyWerkzeugwechsel(t *testing.T) {
	s, _ := drehSitzung(t, nil)
	s.SetzeWerkzeug(WerkzeugPfeil)
	s.Druecken(f(120, 200), TastePrimaer)
	s.Ziehen(f(220, 220))
	s.Loslassen(f(220, 220))
	k := s.Auswahl
	i := s.Seitenleiste()
	_, _, griff := s.Drehgriff()
	t.Logf("Pfeilwerkzeug nach dem Zeichnen: Auswahl %d, Zeile %v, bedienbar %v, Drehgriff %v, DrehenGrund %v, KannDrehungSetzen %v",
		k, i.Drehung, i.DrehungAn, griff, s.DrehenGrund(), s.KannDrehungSetzen())
	if k == 0 || i.Drehung || griff {
		t.Errorf("Werkzeug Pfeil nach dem Zeichnen: Auswahl %d, Zeile %v, Drehgriff %v — Soll gewählt, ohne Zeile und Griff", k, i.Drehung, griff)
	}
	vor := objektVon(t, s, k)
	t.Logf("DrehungStufe(15) im Zeichenwerkzeug: %v, SetzeDrehungText(30): %v, geändert %v", s.DrehungStufe(15), s.SetzeDrehungText("30"),
		!document.Gleich(vor, objektVon(t, s, k)))
	s.SetzeWerkzeug(WerkzeugAuswahl)
	i = s.Seitenleiste()
	_, _, griff = s.Drehgriff()
	t.Logf("nach Wechsel zu Auswählen: Auswahl %d, Zeile %v, Drehgriff %v", s.Auswahl, i.Drehung, griff)
	if s.Auswahl != k || !i.Drehung || !griff {
		t.Errorf("nach Wechsel zu Auswählen: Auswahl %d, Zeile %v, Drehgriff %v — Soll alles da", s.Auswahl, i.Drehung, griff)
	}
	s.SetzeWerkzeug(WerkzeugFreihand)
	i = s.Seitenleiste()
	t.Logf("nach Wechsel zu Freihand: Auswahl %d, Zeile %v", s.Auswahl, i.Drehung)
	_ = image.Pt
}
