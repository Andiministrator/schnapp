// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0059 Punkt 3: „Add margin“ erweitert um ein Zehntel der kürzeren Seite (mindestens RandMin), ein Schritt.
func TestErweitereRand(t *testing.T) {
	s, _, _ := sitzung(t)
	if s.KannLeinwandWechseln() {
		t.Error("Leinwandfarbe ohne Rand wählbar")
	}
	if RandSchritt(s.D) != 10 { // 200×100: 100/10
		t.Fatalf("RandSchritt %d", RandSchritt(s.D))
	}
	stand := s.BildAenderung()
	if !s.KannRandErweitern() || !s.ErweitereRand() {
		t.Fatal("Rand nicht erweitert")
	}
	if z := s.D.Zuschnitt(); z != image.Rect(-10, -10, 210, 110) {
		t.Errorf("Zuschnitt %v", z)
	}
	if s.BildAenderung() == stand || s.D.Groesse() != image.Pt(220, 120) {
		t.Errorf("Bild nicht neu: %d, Größe %v", s.BildAenderung(), s.D.Groesse())
	}
	if !s.Rueckgaengig() || s.D.HatRand() {
		t.Errorf("Rückgängig: %v", s.D.Zuschnitt())
	}
	// Kleines Bild: mindestens RandMin.
	d, _ := document.Neu(image.NewNRGBA(image.Rect(0, 0, 30, 20)))
	if RandSchritt(d) != RandMin {
		t.Errorf("RandSchritt kleines Bild %d", RandSchritt(d))
	}
}

// Eine weggeschnittene Seite bekommt keinen Rand; sind alle weggeschnitten, ist „Add margin“ grau.
func TestErweitereRandLaesstZuschnitt(t *testing.T) {
	s, _, _ := sitzung(t)
	if err := s.D.SetzeZuschnitt(image.Rect(20, 0, 200, 100)); err != nil {
		t.Fatal(err)
	}
	if !s.ErweitereRand() {
		t.Fatal("Rand nicht erweitert")
	}
	if z := s.D.Zuschnitt(); z != image.Rect(20, -10, 210, 110) {
		t.Errorf("Zuschnitt %v", z)
	}
	if err := s.D.SetzeZuschnitt(image.Rect(1, 1, 199, 99)); err != nil {
		t.Fatal(err)
	}
	if s.KannRandErweitern() || s.ErweitereRand() {
		t.Error("Rand trotz ringsum weggeschnittener Seiten")
	}
}

// An der Grenze der Ansicht kürzt „Add margin“ den Schritt, statt nichts zu tun.
func TestErweitereRandAnDerGrenze(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, document.MaxSeite-6, 40)))
	if err != nil {
		t.Fatal(err)
	}
	s := NeueSitzung(d)
	s.SetzeFenster(image.Pt(800, 600))
	if !s.ErweitereRand() {
		t.Fatal("Rand nicht erweitert")
	}
	if z := s.D.Zuschnitt(); z.Dx() != document.MaxSeite || z.Min.X != -3 {
		t.Errorf("Zuschnitt %v", z)
	}
	if s.KannRandErweitern() {
		t.Error("über der Grenze noch erweiterbar")
	}
}

// ADR-0059 Punkt 3: „Canvas“ reihum durchsichtig → weiß → schwarz; Rückgängig baut das Bild neu.
func TestWechsleLeinwand(t *testing.T) {
	s, _, _ := sitzung(t)
	if _, ok := s.WechsleLeinwand(); ok {
		t.Error("ohne Rand gewechselt")
	}
	s.ErweitereRand()
	for i, soll := range []color.NRGBA{Leinwandfarben[1], Leinwandfarben[2], Leinwandfarben[0]} {
		stand := s.BildAenderung()
		if c, ok := s.WechsleLeinwand(); !ok || c != soll || s.D.Leinwand() != soll {
			t.Errorf("Schritt %d: %v %v", i, c, ok)
		}
		if s.BildAenderung() == stand {
			t.Errorf("Schritt %d: Bild nicht neu", i)
		}
	}
	stand := s.BildAenderung()
	if !s.Rueckgaengig() || s.D.Leinwand() != Leinwandfarben[2] || s.BildAenderung() == stand {
		t.Errorf("Rückgängig: %v, Bild %d", s.D.Leinwand(), s.BildAenderung())
	}
	if NaechsteLeinwand(color.NRGBA{1, 2, 3, 255}) != Leinwandfarben[0] {
		t.Error("fremde Farbe führt nicht auf die erste")
	}
}

// ADR-0059 Punkt 5: Die Pipette liest im Rand die Leinwandfarbe; durchsichtig bleibt ohne Wirkung.
func TestPipetteImRand(t *testing.T) {
	s, _, _ := sitzung(t)
	s.ErweitereRand()
	s.SetzeWerkzeug(WerkzeugKasten)
	vorher := s.AktuelleFarbe()
	s.SchaltePipette()
	s.Druecken(s.Abb.ZuFenster(document.Pt(3, 3)), TastePrimaer)
	if s.AktuelleFarbe() != vorher || s.PipetteLaeuft() {
		t.Errorf("durchsichtiger Rand: %v, Pipette %v", s.AktuelleFarbe(), s.PipetteLaeuft())
	}
	s.WechsleLeinwand() // weiß
	s.SchaltePipette()
	s.Druecken(s.Abb.ZuFenster(document.Pt(3, 3)), TastePrimaer)
	if c := s.AktuelleFarbe(); c != Leinwandfarben[1] {
		t.Errorf("weißer Rand: %v", c)
	}
}

// ADR-0059 Punkt 3: Beim Zuschneiden zeigt die Vollansicht den Rand; ein Griff verkleinert ihn, zieht aber nicht über
// die Vollansicht hinaus. „Ganzes Bild“ nimmt ihn zurück.
func TestZuschneidenMitRand(t *testing.T) {
	s, _, _ := sitzung(t)
	s.ErweitereRand() // (-10,-10)-(210,110)
	s.SetzeWerkzeug(WerkzeugZuschneiden)
	if f := s.Bildflaeche(); f != image.Rect(0, 0, 220, 120) {
		t.Fatalf("Bildfläche %v", f)
	}
	if r := s.Raender(); len(r) != 4 {
		t.Errorf("Raender %v", r)
	}
	kante := s.Abb.ZuFenster(document.Pt(220, 60))
	s.Druecken(kante, TastePrimaer)
	ziel := s.Abb.ZuFenster(document.Pt(215, 60))
	s.Ziehen(ziel)
	s.Loslassen(ziel)
	s.RahmenUebernehmen() // ADR-0023 Nachtrag 23
	if z := s.D.Zuschnitt(); z != image.Rect(-10, -10, 205, 110) {
		t.Errorf("Rand verkleinert: %v", z)
	}
	// Über die Vollansicht hinaus: geklemmt, kein neuer Rand.
	kante = s.Abb.ZuFenster(document.Pt(215, 60))
	s.Druecken(kante, TastePrimaer)
	ziel = s.Abb.ZuFenster(document.Pt(400, 60))
	s.Ziehen(ziel)
	s.Loslassen(ziel)
	s.RahmenUebernehmen() // ADR-0023 Nachtrag 23
	if z := s.D.Zuschnitt(); z.Max.X > 210 {
		t.Errorf("über die Vollansicht gezogen: %v", z)
	}
	// Links ins Bild geschnitten, oben Rand: Die Bereiche des Rands liegen um VollVersatz verschoben.
	if err := s.D.SetzeZuschnitt(image.Rect(10, -6, 200, 100)); err != nil {
		t.Fatal(err)
	}
	if v := s.D.VollVersatz(); v != image.Pt(10, 0) {
		t.Fatalf("VollVersatz %v", v)
	}
	if r := s.Raender(); len(r) != 1 || r[0] != image.Rect(-10, 0, 190, 6) {
		t.Errorf("Raender beim Zuschneiden %v", r)
	}
	s.SetzeWerkzeug(WerkzeugAuswahl)
	if r := s.Raender(); len(r) != 1 || r[0] != image.Rect(0, 0, 190, 6) {
		t.Errorf("Raender der Ansicht %v", r)
	}
	s.SetzeWerkzeug(WerkzeugZuschneiden)
	if !s.HebeZuschnittAuf() || s.D.HatRand() || s.D.Zuschnitt() != image.Rect(0, 0, 200, 100) {
		t.Errorf("Ganzes Bild: %v", s.D.Zuschnitt())
	}
}

// leinwandSitzung: deckendes Bild 200×200 in einem Fenster 400×400.
func leinwandSitzung(t *testing.T) *Sitzung {
	t.Helper()
	b := image.NewNRGBA(image.Rect(0, 0, 200, 200))
	for i := range b.Pix {
		b.Pix[i] = uint8(i * 7)
		if i%4 == 3 {
			b.Pix[i] = 255
		}
	}
	d, err := document.Neu(b)
	if err != nil {
		t.Fatal(err)
	}
	s := NeueSitzung(d)
	s.SetzeFenster(image.Pt(400, 400))
	return s
}

// Kritik K-1 (F-1217): Ein Rahmen vom Rand knapp über die Bildkante misst Mindestgröße am Bildanteil — schmal wird
// geschwärzt und gemeldet, nicht still nichts getan; ein Rahmen ganz im Rand tut nichts.
func TestSchwaerzenUeberDieBildkante(t *testing.T) {
	for _, w := range []Werkzeug{WerkzeugWeichzeichnen, WerkzeugVerpixeln, WerkzeugSchwaerzen} {
		s := leinwandSitzung(t)
		s.ErweitereRand() // Rand 20
		rand := float64(-s.D.Zuschnitt().Min.X)
		s.SetzeWerkzeug(w)
		zieh(s, s.Abb.ZuFenster(document.Pt(2, rand+40)), s.Abb.ZuFenster(document.Pt(rand+3, rand+120)))
		nachher := s.D.OriginalBild()
		if nachher.NRGBAAt(1, 60) != (color.NRGBA{A: 255}) || nachher.NRGBAAt(3, 60) == (color.NRGBA{A: 255}) {
			t.Errorf("Werkzeug %v: Spalte 1 %v, Spalte 3 %v; Soll schwarz bis Spalte 2", w, nachher.NRGBAAt(1, 60),
				nachher.NRGBAAt(3, 60))
		}
		if _, ersetzt := s.NimmErsetzt(); ersetzt != (w != WerkzeugSchwaerzen) {
			t.Errorf("Werkzeug %v: ersetzt %v", w, ersetzt)
		}
		// breit genug im Bild: σ und Blöcke aus dem Bildanteil, nicht aus dem Rahmen samt Rand
		px, sw, ersatz, ok := SchwaerzBereich(s.D, document.R(document.Pt(0, rand+10), document.Pt(rand+40, rand+50)),
			schwaerzArt(w))
		if !ok || ersatz || px != image.Rect(0, 10, 40, 50) {
			t.Errorf("Werkzeug %v: %v %v %v", w, px, ersatz, ok)
		}
		if w == WerkzeugWeichzeichnen && sw.Weich != WeichSigma(s.D, image.Pt(40, 40)) {
			t.Errorf("σ %d, Soll aus 40×40", sw.Weich)
		}
		// ganz im Rand: nichts
		if _, _, _, ok := SchwaerzBereich(s.D, document.R(document.Pt(1, 1), document.Pt(15, 15)), schwaerzArt(w)); ok {
			t.Errorf("Werkzeug %v: Rahmen ganz im Rand angenommen", w)
		}
	}
}

// Kritik K-3/K-4 (F-1219, F-1220): Stauchen mit Rand nimmt nie das ganze Bild und nie den Rand; ein Band, das in den
// Rand reicht, endet an der Bildkante.
func TestStauchenMitRand(t *testing.T) {
	s := leinwandSitzung(t)
	for i := 0; i < 4; i++ {
		s.ErweitereRand()
	}
	rand := float64(-s.D.Zuschnitt().Min.X)
	g := s.D.Groesse()
	s.SetzeWerkzeug(WerkzeugStauchen)
	mitte := float64(g.Y) / 2
	zieh(s, s.Abb.ZuFenster(document.Pt(rand-5, mitte)), s.Abb.ZuFenster(document.Pt(float64(g.X)-rand+5, mitte)))
	if m := s.NimmAnsichtMeldung(); len(s.D.Streifen()) != 0 || m != AnsichtLeer {
		t.Errorf("ganzes Bild gestaucht: %v, Meldung %v", s.D.Streifen(), m)
	}
	// ganz im Rand: nichts, keine falsche Meldung „zu viele“
	zieh(s, s.Abb.ZuFenster(document.Pt(5, mitte)), s.Abb.ZuFenster(document.Pt(rand-10, mitte)))
	if m := s.NimmAnsichtMeldung(); len(s.D.Streifen()) != 0 || m == AnsichtZuviele {
		t.Errorf("Band im Rand: %v, Meldung %v", s.D.Streifen(), m)
	}
	// knapp hinter der Bildkante: der Mindestrest zählt ab der Bildkante, das Band rückt an sie heran (Spalte 0)
	zieh(s, s.Abb.ZuFenster(document.Pt(rand+10, mitte)), s.Abb.ZuFenster(document.Pt(rand+60, mitte)))
	if st := s.D.Streifen(); len(st) != 1 || st[0].Von != 0 || st[0].Bis != 60 {
		t.Errorf("Band knapp hinter der Bildkante: %v", st)
	}
	s.Rueckgaengig()
	// halb im Rand: Streifen beginnt an der Bildkante (Spalte 0 des Originals)
	zieh(s, s.Abb.ZuFenster(document.Pt(rand-30, mitte)), s.Abb.ZuFenster(document.Pt(rand+60, mitte)))
	if st := s.D.Streifen(); len(st) != 1 || st[0].Von != 0 || st[0].Bis != 60 || st[0].Zeilen {
		t.Errorf("Band halb im Rand: %v, Meldung %v", st, s.NimmAnsichtMeldung())
	}
}

// Kritik K-7 (F-1224): Ein Zuschnittrahmen ganz im Rand meldet sich, statt still nichts zu tun.
func TestZuschnittGanzImRandMeldet(t *testing.T) {
	s := leinwandSitzung(t)
	s.ErweitereRand()
	s.SetzeWerkzeug(WerkzeugZuschneiden)
	zieh(s, s.Abb.ZuFenster(document.Pt(8, 60)), s.Abb.ZuFenster(document.Pt(16, 150))) // weg von den Griffen
	if m := s.NimmAnsichtMeldung(); m != AnsichtOhneBild || s.D.Zuschnitt() != image.Rect(-20, -20, 220, 220) {
		t.Errorf("Meldung %v, Zuschnitt %v", m, s.D.Zuschnitt())
	}
}

// Kritik K-2, Gegenrichtung (F-1218): Gestauchtes zurückholen über die Grenze der Ansicht scheitert mit Meldung.
func TestZurueckholenUeberDieGrenzeMeldet(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, document.MaxSeite, 16)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeAnsicht(image.Rect(-2000, 0, document.MaxSeite+2000, 16),
		[]document.Streifen{{Von: 1000, Bis: 11000}}); err != nil {
		t.Fatal(err)
	}
	s := NeueSitzung(d)
	s.SetzeFenster(image.Pt(800, 600))
	if s.HoleGestauchtesZurueck() || s.NimmAnsichtMeldung() != AnsichtZuGross {
		t.Error("Zurückholen über die Grenze ohne Meldung")
	}
	s.SetzeWerkzeug(WerkzeugStauchen)
	if s.EntferneNaht(s.Abb.ZuFenster(document.Pt(3000, 8))) || s.NimmAnsichtMeldung() != AnsichtZuGross {
		t.Error("Naht entfernen über die Grenze ohne Meldung")
	}
}

// Prüfung 0d0ac9e V-1 (F-1225): Ein Schwärz-, Verpixel- oder Weichzeichnen-Rahmen vom Rand über eine Naht an der
// Bildkante schwärzt den verborgenen Streifen dahinter mit (F-223) — der Bildanteil bestimmt nur die Maße.
func TestSchwaerzenUeberNahtAmRand(t *testing.T) {
	for _, w := range []Werkzeug{WerkzeugSchwaerzen, WerkzeugVerpixeln, WerkzeugWeichzeichnen} {
		s := leinwandSitzung(t)
		if err := s.D.SetzeAnsicht(image.Rect(-50, 0, 200, 200), []document.Streifen{{Von: 0, Bis: 60}}); err != nil {
			t.Fatal(err)
		}
		s.SetzeFenster(image.Pt(400, 400))
		vorher := s.D.OriginalBild().NRGBAAt(30, 100)
		// Ansicht: Rand 0..50, Naht bei 50, Bild (Original ab 60) 50..190
		px, _, _, ok := SchwaerzBereich(s.D, document.R(document.Pt(10, 60), document.Pt(120, 140)), schwaerzArt(w))
		if !ok || px != image.Rect(0, 60, 130, 140) {
			t.Errorf("Werkzeug %v: Bereich %v %v", w, px, ok)
		}
		s.SetzeWerkzeug(w)
		zieh(s, s.Abb.ZuFenster(document.Pt(10, 60)), s.Abb.ZuFenster(document.Pt(120, 140)))
		if s.D.OriginalBild().NRGBAAt(30, 100) == vorher {
			t.Errorf("Werkzeug %v: verborgener Streifen nicht überschrieben", w)
		}
	}
}

// Prüfung 0d0ac9e V-4 (F-1228): Eine Farbe ohne Rand lässt sich zurück auf durchsichtig schalten.
func TestLeinwandOhneRandZuruecksetzbar(t *testing.T) {
	s := leinwandSitzung(t)
	s.ErweitereRand()
	s.WechsleLeinwand() // weiß
	s.HebeZuschnittAuf()
	if s.D.HatRand() || !s.KannLeinwandWechseln() {
		t.Fatalf("Rand %v, wechselbar %v", s.D.HatRand(), s.KannLeinwandWechseln())
	}
	s.WechsleLeinwand() // schwarz
	if c, ok := s.WechsleLeinwand(); !ok || c != (color.NRGBA{}) || s.KannLeinwandWechseln() {
		t.Errorf("zurück auf durchsichtig: %v %v, danach wechselbar %v", c, ok, s.KannLeinwandWechseln())
	}
}

// Prüfung 0d0ac9e V-5 (F-1229): Stauchen mit Rand rechts und unten endet an der Bildkante wie links und oben.
func TestStauchenMitRandRechtsUndUnten(t *testing.T) {
	s := leinwandSitzung(t)
	for i := 0; i < 4; i++ {
		s.ErweitereRand()
	}
	rand := float64(-s.D.Zuschnitt().Min.X) // 106 an jeder Seite
	g := s.D.Groesse()
	s.SetzeWerkzeug(WerkzeugStauchen)
	mitte := float64(g.Y) / 2
	// waagerecht: von 140 im Bild bis in den rechten Rand → Streifen bis zur rechten Bildkante
	zieh(s, s.Abb.ZuFenster(document.Pt(rand+140, mitte)), s.Abb.ZuFenster(document.Pt(float64(g.X)-30, mitte)))
	if st := s.D.Streifen(); len(st) != 1 || st[0].Zeilen || st[0].Von != 140 || st[0].Bis != 200 {
		t.Errorf("rechts: %v, Meldung %v", st, s.NimmAnsichtMeldung())
	}
	s.Rueckgaengig()
	// knapp vor der rechten Bildkante: Mindestrest ab der Bildkante
	zieh(s, s.Abb.ZuFenster(document.Pt(rand+140, mitte)), s.Abb.ZuFenster(document.Pt(rand+190, mitte)))
	if st := s.D.Streifen(); len(st) != 1 || st[0].Bis != 200 {
		t.Errorf("knapp vor rechts: %v", st)
	}
	s.Rueckgaengig()
	// senkrecht in den unteren Rand
	x := float64(g.X) / 2
	zieh(s, s.Abb.ZuFenster(document.Pt(x, rand+140)), s.Abb.ZuFenster(document.Pt(x, float64(g.Y)-30)))
	if st := s.D.Streifen(); len(st) != 1 || !st[0].Zeilen || st[0].Von != 140 || st[0].Bis != 200 {
		t.Errorf("unten: %v, Meldung %v", st, s.NimmAnsichtMeldung())
	}
}
