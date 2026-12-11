// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// F-1742 (ADR-0023 Nachtrag 25): Ein Pfeil, der nach dem Stauchen quer über die Naht gezogen wird, steht in der Ansicht
// gerade von Start bis Ende. Er trifft dort, wo er gezeichnet ist, auch über der Naht, und sein Bogengriff sitzt auf
// der gezeichneten Mitte; Ziehen am Bogengriff biegt ihn durch den Zeiger.
//
// sitzungMitAnsicht: Spalten 60 bis 80 des Originals fehlen, Zuschnitt ab (20,10); die Naht liegt in der Ansicht bei
// x = 40.
func TestPfeilUeberNahtTrifftUndGreiftInDerAnsicht(t *testing.T) {
	s, _ := sitzungMitAnsicht(t)
	s.SetzeWerkzeug(WerkzeugPfeil)
	s.Druecken(fa(10, 60), TastePrimaer)
	s.Ziehen(fa(70, 70))
	s.Ziehen(fa(130, 80))
	s.Loslassen(fa(130, 80))
	objs := s.D.Objekte()
	pf, ok := objs[len(objs)-1].(document.Pfeil)
	if !ok {
		t.Fatalf("kein Pfeil angelegt: %T", objs[len(objs)-1])
	}
	va := s.D.PfeilAnsicht(pf)
	if !nah(va.A, document.Pt(10, 60)) || !nah(va.B, document.Pt(130, 80)) {
		t.Fatalf("Pfeil in der Ansicht %v → %v, Soll (10,60) → (130,80)", va.A, va.B)
	}
	if m := va.A.Plus(va.B).Mal(0.5); !nah(va.K, m) {
		t.Errorf("Pfeil in der Ansicht gebogen: K %v, Mitte %v", va.K, m)
	}
	// Treffer auf der gezeichneten Linie dicht an der Naht (Ansicht x = 41): im Original läge der Punkt rechts des
	// Streifens, die Gerade im Original aber 20 px tiefer im Bild.
	s.SetzeWerkzeug(WerkzeugAuswahl)
	y := 60 + (41.0-10)/(130-10)*20
	if id, ok := s.treffer(s.original(fa(41, y))); !ok || id != pf.Kennung() {
		t.Errorf("Klick auf den Pfeil an der Naht trifft %d %v, Soll %d", id, ok, pf.Kennung())
	}
	// Bogengriff auf der gezeichneten Mitte.
	var bogen document.Punkt
	for _, g := range GriffeIn(s.D, pf) {
		if g.Art == GriffBogen {
			bogen = s.D.ZuAnsicht(g.Ort)
		}
	}
	if !nah(bogen, document.Pt(70, 70)) {
		t.Errorf("Bogengriff in der Ansicht %v, Soll (70,70)", bogen)
	}
	// Ziehen am Bogengriff: die Kurve läuft in der Ansicht durch den Zeiger, Anfang und Ende bleiben.
	z := s.zieheGriff(pf, GriffBogen, s.D.ZuOriginal(document.Pt(70, 40))).(document.Pfeil)
	vz := s.D.PfeilAnsicht(z)
	if !nah(vz.Griff(), document.Pt(70, 40)) || z.A != pf.A || z.B != pf.B {
		t.Errorf("Bogen nach dem Ziehen: Griff %v (Soll (70,40)), Enden %v %v", vz.Griff(), z.A, z.B)
	}
}

// Breiter Streifen (100 px): Gleich rechts der Naht liegt die Gerade im Original rund 17 px neben dem gezeichneten
// Pfeil, weit außerhalb der Toleranz. Ein Klick dort trifft den Pfeil nur, weil der Treffer in der Ansicht rechnet.
func TestPfeilUeberBreiterNahtTrifftInDerAnsicht(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 400, 100)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeStreifen([]document.Streifen{{Von: 60, Bis: 160}}); err != nil {
		t.Fatal(err)
	}
	s := NeueSitzung(d)
	s.SetzeFenster(image.Pt(348, 148)) // Ansicht 300×100 mit Rand 24: Zoom 1
	if s.Abb.Zoom != 1 {
		t.Fatalf("Zoom %v, Soll 1", s.Abb.Zoom)
	}
	s.SetzeWerkzeug(WerkzeugPfeil)
	s.Druecken(fa(10, 10), TastePrimaer)
	s.Ziehen(fa(150, 50))
	s.Ziehen(fa(290, 90))
	s.Loslassen(fa(290, 90))
	pf, ok := s.D.Objekte()[0].(document.Pfeil)
	if !ok {
		t.Fatal("kein Pfeil angelegt")
	}
	s.SetzeWerkzeug(WerkzeugAuswahl)
	x := 62.0
	y := 10 + (x-10)*80/280
	if id, ok := s.treffer(s.original(fa(x, y))); !ok || id != pf.Kennung() {
		t.Errorf("Klick auf den gezeichneten Pfeil rechts der Naht trifft %d %v, Soll %d", id, ok, pf.Kennung())
	}
	// Gegenprobe: wo nur die Gerade im Original läge, trifft nichts.
	yo := 10 + (x+100-10)*80/380
	if id, ok := s.treffer(s.original(fa(x, yo))); ok {
		t.Errorf("Klick neben dem Pfeil (auf der Geraden im Original) trifft %d", id)
	}
}

// Verify 85a9d74f W-2: Die Sitzung ist verdrahtet. Über einer breiten Naht zeigt der Zeiger am gezeichneten Bogengriff
// „greifen“, Drücken und Ziehen dort biegt den Pfeil durch den Zeiger (begrenzeGriff startet am selben Griff), und ein
// Rechtsklick auf die gezeichnete Linie rechts der Naht wählt den Pfeil.
func TestPfeilUeberBreiterNahtBogenUndKontext(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 400, 100)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeStreifen([]document.Streifen{{Von: 60, Bis: 160}}); err != nil {
		t.Fatal(err)
	}
	s := NeueSitzung(d)
	s.SetzeFenster(image.Pt(348, 148))
	s.SetzeWerkzeug(WerkzeugPfeil)
	s.Druecken(fa(10, 10), TastePrimaer)
	s.Ziehen(fa(290, 90))
	s.Loslassen(fa(290, 90))
	pf := s.D.Objekte()[0].(document.Pfeil)
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.Auswahl = pf.Kennung()
	// Gezeichnete Mitte (150,50); die Mitte im Original (200,50) läge in der Ansicht auf der Naht bei x = 60.
	bogen := fa(150, 50)
	if z := s.Zeiger(&bogen); z != ZeigerGreifen {
		t.Errorf("Zeiger am gezeichneten Bogengriff %v, Soll greifen", z)
	}
	ziel := fa(150, 30)
	s.Druecken(bogen, TastePrimaer)
	s.Ziehen(fa(150, 40))
	s.Ziehen(ziel)
	s.Loslassen(ziel)
	neu := s.D.Objekte()[0].(document.Pfeil)
	if g := s.D.PfeilAnsicht(neu).Griff(); g.Minus(document.Pt(150, 30)).Laenge() > 1 || neu.A != pf.A || neu.B != pf.B {
		t.Errorf("nach dem Ziehen am Bogengriff: Mitte in der Ansicht %v (Soll (150,30)), Enden %v %v", g, neu.A, neu.B)
	}
	// Rechtsklick auf die gezeichnete Linie gleich rechts der Naht wählt den Pfeil.
	s.Auswahl = 0
	va := s.D.PfeilAnsicht(neu)
	p := va.Punkt(0.25)
	if _, objekt := s.KontextBei(fa(p.X, p.Y)); !objekt || s.Auswahl != neu.Kennung() {
		t.Errorf("Rechtsklick auf die gezeichnete Linie bei %v: Objekt %v, Auswahl %d (Soll %d)", p, objekt, s.Auswahl, neu.Kennung())
	}
}

// pfeilNahtSitzung: Bild 400×100, Spalten 100 bis 200 gestaucht, Ansicht 300×100 bei Zoom 1 (Fensterrand 24).
func pfeilNahtSitzung(t *testing.T) *Sitzung {
	t.Helper()
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 400, 100)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeStreifen([]document.Streifen{{Von: 100, Bis: 200}}); err != nil {
		t.Fatal(err)
	}
	s := NeueSitzung(d)
	s.SetzeFenster(image.Pt(348, 148))
	if s.Abb.Zoom != 1 {
		t.Fatalf("Zoom %v, Soll 1", s.Abb.Zoom)
	}
	return s
}

// Kritik 11.12. abends K-1: Ein Pfeil mit einem Ende im Streifen bleibt beim Verschieben im Bild. begrenzeVerschieben
// prüft den verschobenen Pfeil in der Ansicht; ein über ZuOriginal zurückgerechnetes Rechteck wüchse an der Naht um
// die Streifenbreite, und der Pfeil ließe sich ganz hinausschieben.
func TestPfeilEndeImStreifenBleibtImBild(t *testing.T) {
	for _, f := range []struct {
		name string
		a, b document.Punkt
		d    document.Punkt
	}{
		{"Ende im Streifen, nach links", document.Pt(50, 50), document.Pt(150, 50), document.Pt(-1000, 0)},
		{"Ende knapp im Streifen, nach links", document.Pt(50, 50), document.Pt(101, 50), document.Pt(-1000, 0)},
		{"Anfang im Streifen, nach rechts", document.Pt(150, 50), document.Pt(250, 50), document.Pt(1000, 0)},
		{"ohne Streifen, nach links", document.Pt(210, 50), document.Pt(300, 50), document.Pt(-1000, 0)},
	} {
		s := pfeilNahtSitzung(t)
		pf := document.GeraderPfeil(f.a, f.b, document.Strich{Breite: 4})
		n := Verschiebe(pf, s.begrenzeVerschieben(pf, f.d)).(document.Pfeil)
		g := s.D.PfeilAnsicht(n).Gestalt()
		if sichtbar := min(g.Max.X, 300) - max(g.Min.X, 0); sichtbar < MinSichtbar-1e-6 {
			t.Errorf("%s: nach dem Verschieben %.1f px sichtbar, Soll mindestens %v", f.name, sichtbar, MinSichtbar)
		}
	}
	// Über die Zeigerereignisse: wählen, weit nach links ziehen, loslassen.
	s := pfeilNahtSitzung(t)
	id, err := s.D.Hinzufuegen(document.GeraderPfeil(document.Pt(50, 50), document.Pt(150, 50), document.Strich{Breite: 4}))
	if err != nil {
		t.Fatal(err)
	}
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.Druecken(fa(75, 50), TastePrimaer)
	for x := 70.0; x >= -400; x -= 10 {
		s.Ziehen(fa(x, 50))
	}
	s.Loslassen(fa(-400, 50))
	o, _ := s.D.Objekt(id)
	if g := s.D.PfeilAnsicht(o.(document.Pfeil)).Gestalt(); g.Max.X < MinSichtbar-1e-6 {
		t.Errorf("Pfeil per Zug aus dem Bild geschoben: rechte Kante in der Ansicht %.1f", g.Max.X)
	}
}

// Kritik 11.12. abends K-3: Der Drehgriff eines einzelnen Pfeils über der Naht steht über der Mitte seines Rahmens in
// der Ansicht, nicht über der Mitte im Original (die liegt hier im Streifen, also auf der Naht).
func TestDrehgriffPfeilUeberNahtUeberRahmenmitte(t *testing.T) {
	s := pfeilNahtSitzung(t)
	pf := document.GeraderPfeil(document.Pt(50, 60), document.Pt(350, 60), document.Strich{Breite: 4}) // Mitte im Original 200 → Naht bei 100, gezeichnet 150
	id, err := s.D.Hinzufuegen(pf)
	if err != nil {
		t.Fatal(err)
	}
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.WaehleEbene(id)
	_, fuss, ok := s.Drehgriff()
	if !ok {
		t.Fatal("kein Drehgriff")
	}
	g := s.D.PfeilAnsicht(pf).Grenzen()
	if mx := (g.Min.X + g.Max.X) / 2; s.Abb.ZuAnsicht(fuss).Minus(document.Pt(mx, g.Min.Y)).Laenge() > 1e-6 {
		t.Errorf("Fuß des Drehgriffs in der Ansicht %v, Soll (%v,%v)", s.Abb.ZuAnsicht(fuss), mx, g.Min.Y)
	}
}

// Kritik 11.12. abends K-2: Die Hilfslinien beim Ziehen am Bogengriff gehören zum gezeichneten Griff (GriffeIn).
func TestLinienAmBogengriffUeberNaht(t *testing.T) {
	s := pfeilNahtSitzung(t)
	pf := document.GeraderPfeil(document.Pt(50, 20), document.Pt(250, 80), document.Strich{Breite: 4})
	var bogen document.Punkt
	for _, g := range GriffeIn(s.D, pf) {
		if g.Art == GriffBogen {
			bogen = g.Ort
		}
	}
	linien := []Hilfslinie{{Waagrecht: false, Lage: bogen.X}, {Waagrecht: true, Lage: bogen.Y}}
	if got := linienAmGriff(s.D, linien, pf, GriffBogen); len(got) != 2 {
		t.Errorf("Linien am gezeichneten Bogengriff %v: behalten %v, Soll beide", bogen, got)
	}
	if pf.Griff() == bogen {
		t.Fatal("Vorbedingung: Bogengriff im Original und gezeichnet fallen zusammen")
	}
}
