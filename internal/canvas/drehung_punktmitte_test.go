// SPDX-License-Identifier: GPL-3.0-or-later

// Tests aus der Kritik (Fable) an e2021208 (Karte #446, ADR-0062 Nachtrag 12): Punkt-Objekte drehen um eine feste
// Mitte (hin und zurück, Schritte gleich Sprung), der Drehgriff fängt mit einem Zeichenwerkzeug nichts ab, zwei Pfeile
// am Feld, Esc im Zug. Die Kommentare der Tests beschreiben die Befunde vor der Behebung.

package canvas

import (
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

func kritikStrich() document.Strich { return document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 4} }

// K-1: Ein eingetippter Winkel und sein Gegenwinkel bringen ein Vieleck nicht an seinen Ort zurück, weil jedes Drehen
// die Mitte der GRENZEN nach dem vorigen Drehen nimmt (document.DreheUm: mitteVon(o.Grenzen())). Das Feld zeigt
// danach „0 °“, das Objekt steht aber woanders.
func TestKritik446HinUndZurueck(t *testing.T) {
	ecken := []document.Punkt{{X: 150, Y: 100}, {X: 250, Y: 100}, {X: 150, Y: 150}}
	s, k := drehSitzung(t, document.NeuesVieleck(ecken, kritikStrich(), color.NRGBA{}))
	if !s.SetzeDrehungText("45") || !s.SetzeDrehungText("-45") {
		t.Fatal("Drehen abgelehnt")
	}
	v := objektVon(t, s, k).(document.Vieleck)
	for i, p := range v.Punkte() {
		if !nahe(p, ecken[i], 0.05) {
			t.Errorf("Ecke %d nach +45° und −45°: %v, vorher %v", i, p, ecken[i])
		}
	}
}

// K-1 (zweite Form): 45 Schritte von 1° (Pfeil hoch im Feld) ergeben nicht dasselbe wie einmal 45°.
func TestKritik446SchritteGleichSprung(t *testing.T) {
	ecken := []document.Punkt{{X: 150, Y: 100}, {X: 250, Y: 100}, {X: 150, Y: 150}}
	a, ka := drehSitzung(t, document.NeuesVieleck(ecken, kritikStrich(), color.NRGBA{}))
	b, kb := drehSitzung(t, document.NeuesVieleck(ecken, kritikStrich(), color.NRGBA{}))
	if !a.DrehungStufe(45) {
		t.Fatal("45° abgelehnt")
	}
	for i := 0; i < 45; i++ {
		if !b.DrehungStufe(1) {
			t.Fatalf("Schritt %d abgelehnt", i)
		}
	}
	pa, pb := objektVon(t, a, ka).(document.Vieleck).Punkte(), objektVon(t, b, kb).(document.Vieleck).Punkte()
	for i := range pa {
		if !nahe(pa[i], pb[i], 0.1) { // Rundung auf 1/100 px je Schritt (Verify S14 V-6)
			t.Errorf("Ecke %d: einmal 45° %v, 45 × 1° %v", i, pa[i], pb[i])
		}
	}
}

// K-2: Mit dem Werkzeug Freihand bleibt der eben gezeichnete Strich gewählt und trägt jetzt einen Drehgriff. Ein
// Druck dort beginnt keinen neuen Strich mehr, sondern dreht den alten (vor e2021208: neuer Strich).
func TestKritik446FreihandWerkzeugZeichnetWeiter(t *testing.T) {
	s, _ := drehSitzung(t, nil)
	if !s.SetzeWerkzeug(WerkzeugFreihand) {
		t.Fatal("Werkzeug")
	}
	s.Druecken(f(120, 200), TastePrimaer)
	s.Ziehen(f(160, 205))
	s.Ziehen(f(220, 200))
	s.Loslassen(f(220, 200))
	n := len(s.D.Objekte())
	if _, _, ok := s.Drehgriff(); ok {
		t.Error("Drehgriff am eben gezeichneten Strich im Werkzeug Freihand (ADR-0062 Nachtrag 12 Punkt 2)")
	}
	// Dort, wo der Drehgriff im Werkzeug Auswählen stünde (24 px über der Mitte der Oberkante), beginnt ein neuer
	// Strich (feste Lage statt Drehgriff(), sonst übersprang der Test sich selbst, Kritik orch3 B-1).
	vorher := objektVon(t, s, s.Auswahl)
	r := vorher.Grenzen()
	g := f((r.Min.X+r.Max.X)/2, r.Min.Y-DrehgriffDp)
	alt := s.Auswahl
	s.Druecken(g, TastePrimaer) // dort beginnt der nächste Strich
	s.Ziehen(g.Plus(document.Pt(20, 6)))
	s.Ziehen(g.Plus(document.Pt(40, 0)))
	s.Loslassen(g.Plus(document.Pt(40, 0)))
	if len(s.D.Objekte()) != n+1 {
		t.Errorf("kein neuer Strich: %d Objekte, erwartet %d", len(s.D.Objekte()), n+1)
	}
	if !document.Gleich(objektVon(t, s, alt), vorher) {
		t.Error("der vorige Strich wurde gedreht statt ein neuer gezeichnet")
	}
}

// K-5 (Lücke): Esc im Zug am Drehgriff eines einzelnen Punkt-Objekts stellt es her, ohne Schritt; danach kein
// gemeinsamer Rahmen und wieder ein Drehgriff an alter Stelle.
func TestKritik446AbbrechenPunktObjekt(t *testing.T) {
	o := document.GeraderPfeil(document.Pt(120, 120), document.Pt(220, 160), kritikStrich())
	s, k := drehSitzung(t, o)
	vor := s.D.Stand()
	g0, _, _ := s.Drehgriff()
	s.Druecken(g0, TastePrimaer)
	s.Ziehen(f(230, 140))
	s.Abbrechen()
	if s.D.Stand() != vor || !document.Gleich(objektVon(t, s, k), objektVon(t, s, k)) || s.Zieht() {
		t.Error("Abbrechen hinterlässt einen Schritt oder einen Zug")
	}
	if a := objektVon(t, s, k).(document.Pfeil); !fast(a.A, document.Pt(120, 120)) || !fast(a.B, document.Pt(220, 160)) {
		t.Errorf("Pfeil nach Esc: %v → %v", a.A, a.B)
	}
	if _, ok := s.RahmenMehrerer(); ok {
		t.Error("gemeinsamer Rahmen nach dem Abbrechen")
	}
	if g, _, ok := s.Drehgriff(); !ok || !nahe(g, g0, 1e-9) {
		t.Errorf("Drehgriff nach Esc: %v (ok %v), vorher %v", g, ok, g0)
	}
	if s.Rueckgaengig() {
		t.Error("Rückgängig nach abgebrochenem Zug möglich")
	}
}

// K-5 (Lücke): Zwei Pfeile gewählt (kein Winkelträger): Die Zeile ist seit Nachtrag 11 bedienbar, ein eingetippter
// Winkel dreht beide gemeinsam um die Mitte des gemeinsamen Rahmens, ein Schritt; „Reset“ bleibt grau.
func TestKritik446ZweiPfeileFeld(t *testing.T) {
	s, k1 := drehSitzung(t, document.GeraderPfeil(document.Pt(100, 100), document.Pt(200, 100), kritikStrich()))
	k2, err := s.D.Hinzufuegen(document.GeraderPfeil(document.Pt(100, 200), document.Pt(200, 200), kritikStrich()))
	if err != nil {
		t.Fatal(err)
	}
	if !s.WaehleAlle() {
		t.Fatal("Alle wählen")
	}
	if i := s.Seitenleiste(); !i.Drehung || !i.DrehungAn {
		t.Fatalf("Zeile gezeigt %v, bedienbar %v", i.Drehung, i.DrehungAn)
	}
	if s.KannDrehungZuruecksetzen() {
		t.Error("Reset bei zwei Pfeilen nicht grau")
	}
	vor := s.D.Stand()
	if !s.SetzeDrehungText("90") {
		t.Fatal("eingetippter Winkel wirkt nicht")
	}
	a, b := objektVon(t, s, k1).(document.Pfeil), objektVon(t, s, k2).(document.Pfeil)
	// gemeinsame Mitte (150,150): der obere Pfeil steht danach rechts senkrecht, der untere links.
	if !nahe(a.A, document.Pt(200, 100), 0.01) || !nahe(a.B, document.Pt(200, 200), 0.01) ||
		!nahe(b.A, document.Pt(100, 100), 0.01) || !nahe(b.B, document.Pt(100, 200), 0.01) {
		t.Errorf("nach 90°: %v→%v und %v→%v", a.A, a.B, b.A, b.B)
	}
	if !s.Rueckgaengig() || s.D.Stand() != vor {
		t.Error("nicht ein Schritt")
	}
}

// K-5 (Lücke): Kasten + Pfeil gewählt: eingetippter Winkel setzt nur den Kasten (Nachtrag 6), der Pfeil bleibt; die
// Stufe dreht beide. Hält die Abgrenzung „mit Träger absolut, ohne Träger relativ“ fest.
func TestKritik446GemischtFeld(t *testing.T) {
	s, kk := drehSitzung(t, nil)
	pf := document.GeraderPfeil(document.Pt(250, 200), document.Pt(350, 200), kritikStrich())
	kp, err := s.D.Hinzufuegen(pf)
	if err != nil {
		t.Fatal(err)
	}
	if !s.WaehleAlle() {
		t.Fatal("Alle wählen")
	}
	if !s.SetzeDrehungText("30") {
		t.Fatal("Winkel")
	}
	if w := document.WinkelVon(objektVon(t, s, kk)); w != 30 {
		t.Errorf("Kasten-Winkel %v", w)
	}
	if p := objektVon(t, s, kp).(document.Pfeil); !fast(p.A, pf.A) || !fast(p.B, pf.B) {
		t.Errorf("Pfeil bewegt beim Eintippen: %v → %v", p.A, p.B)
	}
	if !s.SetzeDrehungText("30") {
		t.Fatal("zweites Eintippen")
	}
	if p := objektVon(t, s, kp).(document.Pfeil); !fast(p.A, pf.A) || !fast(p.B, pf.B) {
		t.Errorf("Pfeil bewegt beim zweiten Eintippen: %v → %v", p.A, p.B)
	}
}
