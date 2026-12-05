// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// drehSitzung: Bild 400×300 in einem Fenster 448×348 (1:1, Versatz 24,24) mit einem Kasten 100..200 × 100..160,
// gewählt, Werkzeug Auswählen.
func drehSitzung(t *testing.T, o document.Objekt) (*Sitzung, int) {
	t.Helper()
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 400, 300)))
	if err != nil {
		t.Fatal(err)
	}
	if o == nil {
		o = document.Kasten{Bereich: document.R(document.Pt(100, 100), document.Pt(200, 160)),
			Fuellung: color.NRGBA{R: 200, A: 255}, Strich: document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 4}}
	}
	k, err := d.Hinzufuegen(o)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.VergissVerlauf(); err != nil {
		t.Fatal(err)
	}
	s := NeueSitzung(d)
	s.SetzeFenster(image.Pt(448, 348))
	s.WaehleEbene(k)
	return s, k
}

func objektVon(t *testing.T, s *Sitzung, id int) document.Objekt {
	t.Helper()
	o, ok := s.D.Objekt(id)
	if !ok {
		t.Fatalf("Objekt %d fehlt", id)
	}
	return o
}

func fast(a, b document.Punkt) bool { return math.Abs(a.X-b.X) < 1e-6 && math.Abs(a.Y-b.Y) < 1e-6 }

// Treffer am gedrehten Kasten: im gedrehten Umriss ja, in der leeren Ecke der Hülle nein (ADR-0062 Punkt 2).
func TestTrefferGedreht(t *testing.T) {
	k := document.Kasten{Bereich: document.R(document.Pt(0, 0), document.Pt(100, 20)), Fuellung: color.NRGBA{A: 255}}
	g, _ := document.MitDrehung(k, 90)
	// Um 90° um (50, 10): der Kasten steht senkrecht von (40,-40) bis (60,60).
	if !trifft(g, document.Pt(50, -30), 0) {
		t.Error("gedreht: Punkt im gedrehten Kasten nicht getroffen")
	}
	if trifft(g, document.Pt(90, 10), 0) {
		t.Error("gedreht: Punkt nur im ungedrehten Kasten getroffen")
	}
	if !trifft(k, document.Pt(90, 10), 0) {
		t.Error("Kontrolle ungedreht")
	}
}

// Griffe sitzen an den gedrehten Ecken; ZieheGriff ändert die Größe lokal, die Gegenecke bleibt im Bild stehen.
func TestGriffeGedreht(t *testing.T) {
	k := document.Kasten{Bereich: document.R(document.Pt(0, 0), document.Pt(100, 40))}
	g, _ := document.MitDrehung(k, 30)
	dr := document.DrehungVon(g)
	for _, gr := range Griffe(g) {
		var soll document.Punkt
		for _, u := range Griffe(k) {
			if u.Art == gr.Art {
				soll = dr.Gedreht(u.Ort)
			}
		}
		if !fast(gr.Ort, soll) {
			t.Errorf("Griff %d bei %v, Soll %v", gr.Art, gr.Ort, soll)
		}
	}
	so := dr.Gedreht(document.Pt(100, 40))
	// NW lokal um (-20, -10) nach außen ziehen
	n := ZieheGriff(g, GriffNW, dr.Gedreht(document.Pt(-20, -10))).(document.Kasten)
	if n.Drehung != 30 {
		t.Fatalf("Drehung %v", n.Drehung)
	}
	if b := n.Bereich; math.Abs(b.Breite()-120) > 1e-6 || math.Abs(b.Hoehe()-50) > 1e-6 {
		t.Errorf("Größe %v × %v, Soll 120 × 50", b.Breite(), b.Hoehe())
	}
	var soNeu document.Punkt
	for _, gr := range Griffe(n) {
		if gr.Art == GriffSO {
			soNeu = gr.Ort
		}
	}
	if !fast(so, soNeu) {
		t.Errorf("Gegenecke wandert: %v → %v", so, soNeu)
	}
	// Seitengriff O: nur die Breite, die linke Seite bleibt.
	w := dr.Gedreht(document.Pt(0, 20))
	o := ZieheGriff(g, GriffO, dr.Gedreht(document.Pt(150, 20))).(document.Kasten)
	var wNeu document.Punkt
	for _, gr := range Griffe(o) {
		if gr.Art == GriffW {
			wNeu = gr.Ort
		}
	}
	if !fast(w, wNeu) || math.Abs(o.Bereich.Breite()-150) > 1e-6 || math.Abs(o.Bereich.Hoehe()-40) > 1e-6 {
		t.Errorf("Seitengriff: W %v → %v, Größe %v × %v", w, wNeu, o.Bereich.Breite(), o.Bereich.Hoehe())
	}
}

// Die Spitze einer gedrehten Sprechblase ist ein Griff an ihrem Ort im Original und wird direkt gesetzt.
func TestSpitzeGedrehtGreifen(t *testing.T) {
	sp := document.Pt(10, 200)
	tx := document.Text{Ort: document.Pt(100, 100), Inhalt: "Hallo", Schriftgrad: 20, Farbe: color.NRGBA{A: 255},
		Hintergrund: color.NRGBA{R: 255, A: 255}, Spitze: &sp}
	g, _ := document.MitDrehung(tx, 40)
	gt := g.(document.Text)
	var ort document.Punkt
	for _, gr := range Griffe(gt) {
		if gr.Art == GriffSpitze {
			ort = gr.Ort
		}
	}
	if !fast(ort, sp) {
		t.Errorf("Spitzengriff bei %v, Soll %v", ort, sp)
	}
	n := ZieheGriff(gt, GriffSpitze, document.Pt(20, 220)).(document.Text)
	if *n.Spitze != document.Pt(20, 220) || n.Ort != gt.Ort || n.Drehung != 40 {
		t.Errorf("Spitze gezogen: %+v", n)
	}
	// Ein Seitengriff lässt die Spitze stehen.
	o := ZieheGriff(gt, GriffO, DrehungVonText(gt).Gedreht(document.Pt(260, 110))).(document.Text)
	if *o.Spitze != sp {
		t.Errorf("Seitengriff verschiebt die Spitze: %v", *o.Spitze)
	}
}

// DrehungVonText ist DrehungVon für Tests.
func DrehungVonText(t document.Text) document.Drehung { return document.DrehungVon(t) }

// Zeiger an Griffen dreht mit: der nächste der vier Pfeilzeiger.
func TestDrehZeiger(t *testing.T) {
	faelle := []struct {
		art  GriffArt
		w    float64
		soll ZeigerArt
	}{
		{GriffO, 0, ZeigerOW}, {GriffO, 45, ZeigerNWSO}, {GriffO, 90, ZeigerNS}, {GriffO, -45, ZeigerNOSW},
		{GriffN, 90, ZeigerOW}, {GriffNW, 45, ZeigerNS}, {GriffNO, 45, ZeigerOW}, {GriffO, 20, ZeigerOW},
		{GriffO, 25, ZeigerNWSO}, {GriffSpitze, 30, ZeigerGreifen}, {GriffO, 180, ZeigerOW},
	}
	for _, f := range faelle {
		if z := drehZeiger(f.art, f.w); z != f.soll {
			t.Errorf("Griff %d bei %v°: %d, Soll %d", f.art, f.w, z, f.soll)
		}
	}
}

// Drehgriff: über der Mitte der Oberkante, Ziehen dreht um die Mitte, ein Rückgängig-Schritt; Umschalt rastet auf
// 15°, nahe 90° rastet es ohne Umschalt, Alt schaltet das ab. Die Fußzeile nennt den Winkel nur während des Ziehens.
func TestDrehgriffZiehen(t *testing.T) {
	s, k := drehSitzung(t, nil)
	g, fuss, ok := s.Drehgriff()
	if !ok {
		t.Fatal("kein Drehgriff")
	}
	if !fast(fuss, f(150, 98)) || !fast(g, f(150, 98-DrehgriffDp)) { // Oberkante samt halbem Strich (Grenzen)
		t.Fatalf("Drehgriff %v, Fuß %v", g, fuss)
	}
	if z := s.Zeiger(&g); z != ZeigerDrehen {
		t.Errorf("Zeiger über dem Drehgriff: %d", z)
	}
	vor := s.D.Stand()
	m := f(150, 130) // Mitte im Fenster
	s.Druecken(g, TastePrimaer)
	// nach rechts: 90° (genau, Abstand egal)
	s.Ziehen(m.Plus(document.Pt(50, 0)))
	if w := document.WinkelVon(objektVon(t, s, k)); w != 90 {
		t.Errorf("rechts der Mitte: %v°, Soll 90", w)
	}
	if ff := s.FussFelder(nil); !feldDreht(ff, 90) {
		t.Errorf("Fußzeile während des Ziehens: %+v", ff)
	}
	if z := s.Zeiger(nil); z != ZeigerDrehen {
		t.Errorf("Zeiger im Zug: %d", z)
	}
	// 91,5° rastet auf 90 (Fang 2°)
	w := 91.5 * math.Pi / 180
	s.Ziehen(m.Plus(document.Pt(math.Sin(w), -math.Cos(w)).Mal(60)))
	if w := document.WinkelVon(objektVon(t, s, k)); w != 90 {
		t.Errorf("nahe 90°: %v°, Soll 90", w)
	}
	s.SetzeAlt(true)
	s.Ziehen(m.Plus(document.Pt(math.Sin(w), -math.Cos(w)).Mal(60)))
	if w := document.WinkelVon(objektVon(t, s, k)); math.Abs(w-91.5) > 0.01 {
		t.Errorf("mit Alt: %v°, Soll 91,5", w)
	}
	s.SetzeAlt(false)
	s.Umschalt = true
	w = 37 * math.Pi / 180
	s.Ziehen(m.Plus(document.Pt(math.Sin(w), -math.Cos(w)).Mal(60)))
	if w := document.WinkelVon(objektVon(t, s, k)); w != 30 {
		t.Errorf("Umschalt bei 37°: %v°, Soll 30", w)
	}
	s.Umschalt = false
	s.Loslassen(m.Plus(document.Pt(math.Sin(w), -math.Cos(w)).Mal(60)))
	o := objektVon(t, s, k)
	if mi, _ := document.DrehMitte(o); !fast(mi, document.Pt(150, 130)) {
		t.Errorf("Mitte gewandert: %v", mi)
	}
	if feldDreht(s.FussFelder(nil), 0) {
		t.Error("Fußzeile nennt den Winkel nach dem Loslassen")
	}
	if !s.Rueckgaengig() || document.WinkelVon(objektVon(t, s, k)) != 0 || s.D.Stand() != vor {
		t.Error("Drehen ist nicht ein Rückgängig-Schritt")
	}
}

func feldDreht(ff []FussFeld, w float64) bool {
	for _, f := range ff {
		if f.Art == FeldAuswahl && f.Dreht && f.Drehung == w {
			return true
		}
	}
	return false
}

// Am gedrehten Objekt steht der Drehgriff über der gedrehten Oberkante; die Größen-Zeiger drehen mit, beim Zeigen und
// beim Ziehen; mehrere gewählt: Drehgriff am gemeinsamen Rahmen.
func TestDrehgriffUndZeigerGedreht(t *testing.T) {
	s, k := drehSitzung(t, nil)
	if !s.Drehe(90) {
		t.Fatal("Drehe")
	}
	g, fuss, ok := s.Drehgriff()
	// um 90°: die Oberkante (y = 98 samt Strich) liegt rechts, x = 150 + 32 = 182
	if !ok || !fast(fuss, f(182, 130)) || !fast(g, f(182+DrehgriffDp, 130)) {
		t.Fatalf("Drehgriff %v, Fuß %v", g, fuss)
	}
	var ost document.Punkt
	for _, gr := range Griffe(objektVon(t, s, k)) {
		if gr.Art == GriffO {
			ost = gr.Ort
		}
	}
	p := f(ost.X, ost.Y)
	if z := s.Zeiger(&p); z != ZeigerNS {
		t.Errorf("Zeiger am Griff O nach 90°: %d, Soll senkrecht", z)
	}
	s.Druecken(p, TastePrimaer)
	s.Ziehen(p.Plus(document.Pt(0, 20)))
	if z := s.Zeiger(&p); z != ZeigerNS {
		t.Errorf("Zeiger beim Ziehen am Griff O nach 90°: %d", z)
	}
	s.Loslassen(p.Plus(document.Pt(0, 20)))
	if _, err := s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(10, 10), document.Pt(30, 30))}); err != nil {
		t.Fatal(err)
	}
	s.WaehleAlle()
	if _, _, ok := s.Drehgriff(); !ok {
		t.Error("kein Drehgriff bei mehreren gewählten (ADR-0062 Nachtrag 6)")
	}
}

// Abbrechen stellt den Winkel her; ohne Bewegung entsteht kein Schritt.
func TestDrehgriffAbbrechen(t *testing.T) {
	s, k := drehSitzung(t, nil)
	g, _, _ := s.Drehgriff()
	vor := s.D.Stand()
	s.Druecken(g, TastePrimaer)
	s.Ziehen(f(260, 130))
	s.Abbrechen()
	if document.WinkelVon(objektVon(t, s, k)) != 0 || s.D.Stand() != vor || s.D.ZugLaeuft() {
		t.Error("Abbrechen")
	}
	s.Druecken(g, TastePrimaer)
	s.Loslassen(g)
	if s.D.Stand() != vor || s.D.ZugLaeuft() {
		t.Error("Klick auf den Drehgriff hinterlässt einen Schritt")
	}
}

// Drehgriff bei Einzelauswahl eines Objekts, das dreht (seit ADR-0062 Nachtrag 11 auch am Pfeil), nicht an
// gesperrten, Lupen, in Zuschneiden.
func TestDrehgriffNurWoErGilt(t *testing.T) {
	s, k := drehSitzung(t, nil)
	if _, _, ok := s.Drehgriff(); !ok {
		t.Fatal("Kontrolle")
	}
	s.SetzeWerkzeug(WerkzeugZuschneiden)
	if _, _, ok := s.Drehgriff(); ok {
		t.Error("beim Zuschneiden")
	}
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.WaehleEbene(k)
	s.SchalteGesperrt(k)
	if _, _, ok := s.Drehgriff(); ok {
		t.Error("gesperrt")
	}
	p, _ := drehSitzung(t, document.GeraderPfeil(document.Pt(10, 10), document.Pt(100, 50), document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 4}))
	if _, _, ok := p.Drehgriff(); !ok {
		t.Error("am Pfeil kein Drehgriff (ADR-0062 Nachtrag 11)")
	}
	l, _ := drehSitzung(t, document.Lupe{Quelle: document.R(document.Pt(10, 10), document.Pt(40, 40)),
		Ziel: document.R(document.Pt(100, 100), document.Pt(160, 160))})
	if _, _, ok := l.Drehgriff(); ok || l.DrehenGrund() != DrehGrundArt {
		t.Errorf("an der Lupe: %v", l.DrehenGrund())
	}
}

// Menü: ±90° um die eigene Mitte, mehrere gemeinsam, Pfeil über seine Punkte.
func TestDreheMenue(t *testing.T) {
	s, k := drehSitzung(t, nil)
	if !s.Drehe(90) || document.WinkelVon(objektVon(t, s, k)) != 90 {
		t.Fatal("Strg+R")
	}
	if !s.Drehe(-90) || !s.Drehe(-90) || document.WinkelVon(objektVon(t, s, k)) != -90 {
		t.Fatal("Strg+Alt+R")
	}
	if !s.KannDrehungZuruecksetzen() || !s.DrehungZuruecksetzen() || document.WinkelVon(objektVon(t, s, k)) != 0 {
		t.Fatal("zurücksetzen")
	}
	if s.KannDrehungZuruecksetzen() {
		t.Error("zurücksetzen bei 0° nicht grau")
	}
	if _, err := s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(10, 10), document.Pt(30, 30))}); err != nil {
		t.Fatal(err)
	}
	s.WaehleAlle()
	if s.DrehenGrund() != DrehGrundKeiner || !s.KannDrehungSetzen() || !s.Drehe(90) {
		t.Error("mehrere gewählt: Drehen wirkt nicht (ADR-0062 Nachtrag 6)")
	}
	s.Abwaehlen()
	if s.DrehenGrund() != DrehGrundNichts {
		t.Error("nichts gewählt")
	}
	p, pk := drehSitzung(t, document.GeraderPfeil(document.Pt(100, 100), document.Pt(200, 100), document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 4}))
	if !p.Drehe(90) {
		t.Fatal("Pfeil dreht nicht")
	}
	v := objektVon(t, p, pk).(document.Pfeil)
	if !fast(v.A, document.Pt(150, 50)) || !fast(v.B, document.Pt(150, 150)) {
		t.Errorf("Pfeil gedreht: %v → %v", v.A, v.B)
	}
	// ADR-0062 Nachtrag 11: Feld und Knöpfe wirken, „Reset rotation“ nicht (kein gespeicherter Winkel).
	if !p.KannDrehungSetzen() || p.KannDrehungZuruecksetzen() {
		t.Error("Pfeil: Feld nicht bedienbar oder Zurücksetzen nicht grau")
	}
	if i := p.Seitenleiste(); !i.Drehung || !i.DrehungAn {
		t.Errorf("Feld „Rotation“ am Pfeil: gezeigt %v, bedienbar %v", i.Drehung, i.DrehungAn)
	}
}

// Freihand dreht ihre Punkte, auf 1/100 px gerundet.
func TestDreheFreihand(t *testing.T) {
	fh := document.NeuerFreihand([]document.Punkt{{X: 100, Y: 100}, {X: 133.33, Y: 120}, {X: 200, Y: 110}},
		document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 3})
	s, k := drehSitzung(t, fh)
	if !s.Drehe(30) {
		t.Fatal("Freihand dreht nicht")
	}
	for _, p := range objektVon(t, s, k).(document.Freihand).Punkte() {
		if math.Abs(p.X*100-math.Round(p.X*100)) > 1e-6 || math.Abs(p.Y*100-math.Round(p.Y*100)) > 1e-6 {
			t.Errorf("Punkt %v nicht auf Hundertsteln", p)
		}
	}
}

// Die Spitze einer Sprechblase wandert beim Drehen um die Mitte mit.
func TestDreheSprechblase(t *testing.T) {
	sp := document.Pt(60, 220)
	tx := document.Text{Ort: document.Pt(100, 100), Inhalt: "Hallo", Schriftgrad: 20, Farbe: color.NRGBA{A: 255},
		Hintergrund: color.NRGBA{R: 255, A: 255}, Spitze: &sp}
	s, k := drehSitzung(t, tx)
	m, _ := document.DrehMitte(objektVon(t, s, k))
	if !s.Drehe(90) {
		t.Fatal("dreht nicht")
	}
	v := objektVon(t, s, k).(document.Text)
	if soll := document.NeueDrehung(90, m).Gedreht(sp); !fast(*v.Spitze, soll) {
		t.Errorf("Spitze %v, Soll %v", *v.Spitze, soll)
	}
	if sp != document.Pt(60, 220) {
		t.Error("alter Zeiger verändert")
	}
}

// Feld der Leiste: Text mit Komma und Grad, ±1°, Mixed bei mehreren.
func TestDrehungFeld(t *testing.T) {
	for _, f := range []struct {
		t  string
		w  float64
		ok bool
	}{{"30", 30, true}, {"-15,5°", -15.5, true}, {" 90 ° ", 90, true}, {"−45", -45, true}, {"", 0, false},
		{"abc", 0, false}, {"Inf", 0, false}} {
		w, ok := DrehungAusText(f.t)
		if ok != f.ok || (ok && w != f.w) {
			t.Errorf("%q: %v %v", f.t, w, ok)
		}
	}
	s, k := drehSitzung(t, nil)
	if !s.SetzeDrehungText("370") || document.WinkelVon(objektVon(t, s, k)) != 10 {
		t.Errorf("370 → %v", document.WinkelVon(objektVon(t, s, k)))
	}
	if s.SetzeDrehungText("x") {
		t.Error("ungültig angenommen")
	}
	s.DrehungStufe(-1)
	if w, gem, ok := s.DrehungWert(); w != 9 || gem || !ok {
		t.Errorf("Stufe: %v %v %v", w, gem, ok)
	}
	if i := s.Seitenleiste(); !i.Drehung || !i.DrehungAn {
		t.Errorf("Leiste: %+v", i)
	}
	k2, _ := s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(10, 10), document.Pt(30, 30))})
	s.WaehleAlle()
	if _, gem, _ := s.DrehungWert(); !gem {
		t.Error("verschiedene Winkel nicht gemischt")
	}
	if i := s.Seitenleiste(); !i.Drehung || !i.DrehungAn {
		t.Errorf("Leiste bei mehreren: %+v", i)
	}
	_ = k2
}

// Größe eines gedrehten Objekts rastet nicht ein (ADR-0062 Punkt 5), ungedreht schon.
func TestGriffGedrehtRastetNicht(t *testing.T) {
	s, k := drehSitzung(t, nil)
	if _, err := s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(300, 20), document.Pt(330, 40))}); err != nil {
		t.Fatal(err)
	}
	s.WaehleEbene(k)
	// ungedreht: O-Griff nahe x = 300 rastet ein
	s.Druecken(f(200, 130), TastePrimaer)
	s.Ziehen(f(297, 130))
	if b := objektVon(t, s, k).(document.Kasten).Bereich; b.Max.X != 300 {
		t.Fatalf("Kontrolle ungedreht: %v", b.Max.X)
	}
	s.Abbrechen()
	s.Drehe(180) // gleiche Lage, aber gedreht: der Griff W liegt jetzt rechts
	s.Druecken(f(200, 130), TastePrimaer)
	s.Ziehen(f(297, 130))
	if len(s.Hilfslinien()) != 0 {
		t.Errorf("gedreht: Hilfslinien %v", s.Hilfslinien())
	}
	for _, g := range Griffe(objektVon(t, s, k)) {
		if g.Art == GriffW && !fast(g.Ort, document.Pt(297, 130)) {
			t.Errorf("gedreht: Griff W bei %v, Soll (297, 130) ohne Einrasten", g.Ort)
		}
	}
	s.Loslassen(f(297, 130))
}
