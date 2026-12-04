// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"math"
	"math/rand"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// strgZug zieht mit gehaltenem Strg einen weiteren Teil auf (Teil c).
func strgZug(s *Sitzung, a, b document.Punkt) {
	s.Strg = true
	ziehe(s, a, b)
	s.Strg = false
}

// Strg beim Aufziehen fügt einen Teil hinzu: Der Bereich ist die Vereinigung, ohne Griffe, Rahmen ist die Hülle, ein
// Druck im Inneren verschiebt alle Teile zusammen (ADR-0063 Punkt 2, Nachtrag 7).
func TestBereichTeileHinzufuegen(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(10, 10), document.Pt(30, 30))
	strgZug(s, document.Pt(50, 40), document.Pt(70, 60))
	b, ok := s.Bereich()
	if !ok || !b.Mehrteilig() || len(b.Teile) != 2 || b.Rahmen != rechteck(10, 10, 70, 60) {
		t.Fatalf("Bereich %+v %v", b, ok)
	}
	if s.BereichGriffe() {
		t.Error("ein mehrteiliger Bereich zeigt Griffe")
	}
	if !b.Enthaelt(document.Pt(20, 20)) || !b.Enthaelt(document.Pt(60, 50)) || b.Enthaelt(document.Pt(40, 35)) {
		t.Error("Enthaelt gilt nicht für die Vereinigung")
	}
	// Strg im Bereich zieht einen weiteren Teil auf, statt zu verschieben; ein Strg-Klick lässt ihn stehen.
	s.Strg = true
	s.Druecken(document.Pt(20, 20), TastePrimaer)
	s.Loslassen(document.Pt(20, 20))
	s.Strg = false
	if g, _ := s.Bereich(); !g.Gleich(b) {
		t.Error("ein Strg-Klick hat den Bereich verändert")
	}
	// Ein zu kleiner Teil verfällt allein.
	strgZug(s, document.Pt(75, 10), document.Pt(98, 12)) // gezogen, aber nur 2 px hoch
	if g, ok := s.Bereich(); !ok || !g.Gleich(b) {
		t.Errorf("zu kleiner Teil: %+v %v", g, ok)
	}
	// Verschieben im Inneren nimmt alle Teile mit, im Bild begrenzt.
	ziehe(s, document.Pt(20, 20), document.Pt(45, 30))
	g, _ := s.Bereich()
	if g.Rahmen != rechteck(35, 20, 95, 70) || g.Teile[0].Rahmen != rechteck(35, 20, 55, 40) ||
		g.Teile[1].Rahmen != rechteck(75, 50, 95, 70) {
		t.Errorf("verschoben %+v", g)
	}
	if b.Teile[0].Rahmen != rechteck(10, 10, 30, 30) {
		t.Error("Verschieben hat den alten Bereich durchgeschrieben")
	}
	// Ohne Strg ersetzt ein neuer Zug den Bereich.
	ziehe(s, document.Pt(5, 70), document.Pt(25, 78))
	if g, _ := s.Bereich(); g.Mehrteilig() {
		t.Error("ohne Strg nicht ersetzt")
	}
}

// Esc im Strg-Zug stellt den Bereich davor her; Formen mischen: Strg+Klick auf eine Form ändert nur den nächsten Teil.
func TestBereichTeileAbbrechenUndMischen(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(10, 10), document.Pt(30, 30))
	vor, _ := s.Bereich()
	if !s.SetzeBereichFormNeu(BereichEllipse) || s.BereichFormJetzt() != BereichEllipse {
		t.Fatal("Form für den nächsten Teil nicht gesetzt")
	}
	if g, _ := s.Bereich(); !g.Gleich(vor) {
		t.Error("SetzeBereichFormNeu hat den stehenden Bereich umgeformt")
	}
	s.Strg = true
	s.Druecken(document.Pt(50, 40), TastePrimaer)
	s.Ziehen(document.Pt(70, 60))
	s.Abbrechen()
	s.Strg = false
	if g, ok := s.Bereich(); !ok || !g.Gleich(vor) {
		t.Fatalf("Abbruch: %+v", g)
	}
	strgZug(s, document.Pt(50, 40), document.Pt(70, 60))
	s.SetzeBereichFormNeu(BereichLasso)
	s.Strg = true
	zieheLassoZug(s, document.Pt(40, 62), document.Pt(90, 64), document.Pt(80, 78), document.Pt(45, 76))
	s.Strg = false
	b, _ := s.Bereich()
	if len(b.Teile) != 3 || b.Teile[0].Form != BereichRechteck || b.Teile[1].Form != BereichEllipse ||
		b.Teile[2].Form != BereichLasso {
		t.Fatalf("Teile %+v", b.Teile)
	}
	// Die Form eines mehrteiligen Bereichs bleibt beim Formwechsel.
	s.SetzeBereichForm(BereichRechteck)
	if g, _ := s.Bereich(); !g.Gleich(b) {
		t.Error("Formwechsel hat den mehrteiligen Bereich verändert")
	}
}

// Über BereichTeileGrenze Teilen fügt Strg nichts mehr hinzu.
func TestBereichTeileGrenze(t *testing.T) {
	s := bereichSitzung(t, 400, 400)
	ziehe(s, document.Pt(0, 0), document.Pt(10, 10))
	for i := 1; i < BereichTeileGrenze+3; i++ {
		x := float64(i%20) * 20
		y := float64(i/20) * 20
		strgZug(s, document.Pt(x, y), document.Pt(x+10, y+10))
	}
	if b, _ := s.Bereich(); len(b.Teile) != BereichTeileGrenze {
		t.Errorf("%d Teile, Grenze %d", len(b.Teile), BereichTeileGrenze)
	}
}

// buntSitzung ist bereichSitzung mit einem Bild, in dem jedes Pixel eine andere, nie schwarze Farbe hat.
func buntSitzung(t *testing.T, w, h int) *Sitzung {
	t.Helper()
	s := bereichSitzung(t, w, h)
	o := s.D.OriginalBild()
	for y := range h {
		for x := range w {
			o.SetNRGBA(x, y, color.NRGBA{R: uint8(x*7 + 40), G: uint8(y*11 + 40), B: uint8(x + y + 90), A: 0xFF})
		}
	}
	return s
}

// [S] Schwärzen eines mehrteiligen Bereichs (Rechteck, Ellipse, Lasso, überlappend und getrennt) schwärzt genau die
// Pixel der Vereinigung — die Maske, die auch das Kopieren nimmt — in einem Schritt; kein Pixel außerhalb ändert sich.
// Verpixeln und Weichzeichnen lassen ebenso alles außerhalb unberührt.
func TestBereichTeileSchwaerzen(t *testing.T) {
	for _, art := range []SchwaerzArt{SchwaerzSchwarz, SchwaerzMosaik, SchwaerzWeich} {
		s := buntSitzung(t, 100, 80)
		ziehe(s, document.Pt(10.3, 10.6), document.Pt(40.2, 30.5))
		s.SetzeBereichFormNeu(BereichEllipse)
		strgZug(s, document.Pt(30.5, 20.5), document.Pt(70.7, 55.2))
		s.SetzeBereichFormNeu(BereichLasso)
		s.Strg = true
		zieheLassoZug(s, document.Pt(60, 60), document.Pt(95, 62), document.Pt(70, 78), document.Pt(88, 79))
		s.Strg = false
		b, ok := s.Bereich()
		if !ok || len(b.Teile) != 3 {
			t.Fatalf("Bereich %+v", b)
		}
		pruefeTeileSchwaerzen(t, s, b, art)
		if g := s.BereichSchwaerzenGrund(art); g != BereichSchonGetan {
			t.Errorf("Art %v: zweites Mal %v", art, g)
		}
		s.Rueckgaengig()
		if s.D.KannRueckgaengig() {
			t.Errorf("Art %v: nicht ein Schritt", art)
		}
	}
}

// pruefeTeileSchwaerzen schwärzt b in der Art art und prüft jedes Ansichtspixel gegen die Maske des Bereichs.
func pruefeTeileSchwaerzen(t *testing.T, s *Sitzung, b Bereich, art SchwaerzArt) {
	t.Helper()
	vorher := s.D.Ansichtsbild()
	g := s.D.Groesse()
	px, _ := b.Pixel(g) // die Maske gilt für den Rahmen des Bereichs (beim einfachen Rechteck: alle Pixel darin)
	maske := b.PixelMaske(px)
	if gr := s.BereichSchwaerzen(art); gr != BereichGeht {
		t.Fatalf("Art %v: %v", art, gr)
	}
	nach := s.D.Ansichtsbild()
	bild := s.D.BildInAnsicht()
	for y := range g.Y {
		for x := range g.X {
			if !image.Pt(x, y).In(bild) {
				continue
			}
			innen := image.Pt(x, y).In(px) && maske[(y-px.Min.Y)*px.Dx()+x-px.Min.X]
			c := nach.NRGBAAt(x, y)
			// Eine einzelne Ellipse schwärzt das umschriebene Vieleck (bis 0,06 px mehr, ADR-0063 Nachtrag 4).
			umschrieben := !b.Mehrteilig() && b.Form == BereichEllipse
			if !innen && !umschrieben && c != vorher.NRGBAAt(x, y) {
				t.Errorf("Art %v: Pixel (%d,%d) außerhalb geändert; Streifen %v, Bereich %+v", art, x, y, s.D.Streifen(), b)
				return
			}
			if innen && art == SchwaerzSchwarz && c != Schwaerzfarbe {
				t.Errorf("Art %v: Pixel (%d,%d) in der Vereinigung %v; Streifen %v, Bereich %+v", art, x, y, c, s.D.Streifen(), b)
				return
			}
		}
	}
}

// [S] Zufallsprobe über Nähte, Zuschnitt und Rand der Leinwand: Jedes sichtbare Pixel der Vereinigung eines mehrteiligen
// Bereichs wird geschwärzt, kein anderes sichtbares ändert sich; der verborgene Streifen zwischen zwei Spalten desselben
// Laufs gehört dazu.
func TestBereichTeileSchwaerzenZufall(t *testing.T) {
	zr := rand.New(rand.NewSource(325))
	mehr, streifen := 0, 0
	for fall := range 600 {
		s := buntSitzung(t, 120, 90)
		var st []document.Streifen
		if zr.Intn(3) > 0 {
			st = append(st, document.Streifen{Von: 30 + zr.Intn(20), Bis: 55 + zr.Intn(10)})
		}
		if zr.Intn(2) > 0 {
			st = append(st, document.Streifen{Zeilen: true, Von: 20 + zr.Intn(15), Bis: 40 + zr.Intn(10)})
		}
		// Zuschnitt, auch über das Bild hinaus (Rand der Leinwand, ADR-0059).
		z := image.Rect(-zr.Intn(12), -zr.Intn(8), 120-zr.Intn(6)+zr.Intn(10), 90+zr.Intn(10))
		if err := s.D.SetzeAnsicht(z, st); err != nil {
			t.Fatalf("Ansicht %v %v: %v", z, st, err)
		}
		g := s.D.Groesse()
		zufall := func() document.Punkt {
			return document.Pt(zr.Float64()*float64(g.X), zr.Float64()*float64(g.Y))
		}
		teile := 2 + zr.Intn(3)
		for i := range teile {
			f := BereichForm(zr.Intn(3))
			s.SetzeBereichFormNeu(f)
			s.Strg = i > 0
			a := zufall()
			if f == BereichLasso {
				zieheLassoZug(s, a, a.Plus(document.Pt(25, 3)), zufall(), a.Plus(document.Pt(-4, 22)))
			} else {
				ziehe(s, a, a.Plus(document.Pt(8+zr.Float64()*30, 8+zr.Float64()*30)))
			}
			s.Strg = false
		}
		b, ok := s.Bereich()
		if !ok || !b.Mehrteilig() {
			// Alle Teile bis auf einen verfallen (zu klein): Der einfache Bereich schwärzt über seinen eigenen Weg
			// (Teil a und b, eigene Proben); seine Form an Nähten rundet auf Hundertstel.
			continue
		}
		mehr++
		pruefeTeileSchwaerzen(t, s, b, SchwaerzSchwarz)
		if t.Failed() {
			t.Fatalf("Fall %d: Streifen %v, Zuschnitt %v, Bereich %+v", fall, st, s.D.Zuschnitt(), b)
		}
		// Streifen: Liegt ein Lauf über einer Naht (in einer Ansichtszeile über einer senkrechten, in einer Spalte über
		// einer waagrechten), ist der Streifen dazwischen dort geschwärzt.
		px, _ := b.Pixel(g)
		maske := b.PixelMaske(px)
		drin := func(x, y int) bool {
			return image.Pt(x, y).In(px) && maske[(y-px.Min.Y)*px.Dx()+x-px.Min.X]
		}
		for _, sr := range st {
			n := s.D.ZuAnsicht(document.Pt(float64(sr.Von), float64(sr.Von)))
			for q := range max(g.X, g.Y) {
				var a, c bool
				var ox, oy int
				if sr.Zeilen {
					a, c = drin(q, int(n.Y)-1), drin(q, int(n.Y))
					ox = int(s.D.ZuOriginal(document.Pt(float64(q)+0.5, 0)).X)
				} else {
					a, c = drin(int(n.X)-1, q), drin(int(n.X), q)
					oy = int(s.D.ZuOriginal(document.Pt(0, float64(q)+0.5)).Y)
				}
				if !a || !c {
					continue
				}
				for v := sr.Von; v < sr.Bis; v++ {
					x, y := v, oy
					if sr.Zeilen {
						x, y = ox, v
					}
					if !image.Pt(x, y).In(image.Rect(0, 0, 120, 90)) {
						continue // Rand der Leinwand
					}
					streifen++
					if c := s.D.OriginalBild().NRGBAAt(x, y); c != Schwaerzfarbe {
						t.Fatalf("Fall %d: Streifen (%d,%d) im Lauf nicht geschwärzt: %v", fall, x, y, c)
					}
				}
			}
		}
	}
	if mehr < 300 || streifen == 0 {
		t.Errorf("Probe zu schwach: %d mehrteilige Fälle, %d Zeilen über einem Streifen", mehr, streifen)
	}
}

// Die Form der Vereinigung ist nie nil (nil hieße beim Schwärzen „das ganze Rechteck“), auch ohne Pixel.
func TestVereinigungNieNil(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	b := vereinigt(Bereich{Form: BereichEllipse, Rahmen: rechteck(10, 10, 10.2, 10.2)},
		Bereich{Form: BereichEllipse, Rahmen: rechteck(50, 50, 50.2, 50.2)})
	if f := VereinigungImOriginal(s.D, b); f == nil || len(f) != 0 {
		t.Errorf("Form %v", f)
	}
	if f := VereinigungImOriginal(s.D, Bereich{Rahmen: rechteck(200, 200, 210, 210), Teile: []Bereich{{}, {}}}); f == nil {
		t.Error("nil außerhalb des Bilds")
	}
}

// Abdecken eines mehrteiligen Bereichs legt je Teil eine Abdeckung an, gruppiert, in einem Schritt, in einer Farbe.
func TestBereichTeileAbdecken(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(50, 50), document.Pt(70, 70))
	s.SetzeBereichFormNeu(BereichEllipse)
	strgZug(s, document.Pt(5, 5), document.Pt(15, 15))
	s.SetzeBereichFormNeu(BereichLasso)
	s.Strg = true
	zieheLassoZug(s, document.Pt(75, 5), document.Pt(95, 8), document.Pt(85, 30))
	s.Strg = false
	b, _ := s.Bereich()
	if g := s.BereichAbdeckenGrund(); g != BereichGeht {
		t.Fatal(g)
	}
	id, g := s.BereichAbdecken(b, "weg")
	if g != BereichGeht || id == 0 {
		t.Fatal(g)
	}
	os := s.D.Objekte()
	if len(os) != 3 {
		t.Fatalf("%d Objekte", len(os))
	}
	k0, ok0 := os[0].(document.Kasten)
	k1, ok1 := os[1].(document.Kasten)
	f2, ok2 := os[2].(document.Freihand)
	if !ok0 || !ok1 || !ok2 || k0.Form != document.FormRechteck || k1.Form != document.FormEllipse || !f2.Flaeche {
		t.Fatalf("Objekte %T %T %T", os[0], os[1], os[2])
	}
	gr := k0.Ebene.Gruppe
	if gr == 0 || k1.Ebene.Gruppe != gr || f2.Ebene.Gruppe != gr || k0.Fuellung != k1.Fuellung ||
		f2.Strich.Farbe != k0.Fuellung || k0.Name != "weg" {
		t.Errorf("Gruppe oder Farbe: %+v %+v", k0.Ebene, k1.Ebene)
	}
	if _, g := s.BereichAbdecken(b, "weg"); g != BereichSchonGetan {
		t.Errorf("zweites Abdecken %v", g)
	}
	s.Rueckgaengig()
	if len(s.D.Objekte()) != 0 || s.D.KannRueckgaengig() {
		t.Error("nicht ein Schritt")
	}
}

// Spotlight und Ausschnitt gehen nur aus einem einfachen Bereich; Zuschneiden nimmt den umgebenden Rahmen, Kopieren die
// Maske der Vereinigung.
func TestBereichTeileHandlungen(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(10, 10), document.Pt(30, 30))
	strgZug(s, document.Pt(50, 40), document.Pt(70, 60))
	if g := s.BereichSpotlightGrund(); g != BereichMehrteilig {
		t.Errorf("Spotlight %v", g)
	}
	if g := s.BereichAusschnittGrund(); g != BereichMehrteilig {
		t.Errorf("Ausschnitt %v", g)
	}
	b, _ := s.Bereich()
	px, _ := b.Pixel(s.D.Groesse())
	m := b.PixelMaske(px)
	drin := func(x, y int) bool { return m[(y-px.Min.Y)*px.Dx()+x-px.Min.X] }
	if !drin(10, 10) || !drin(69, 59) || drin(40, 35) || drin(10, 59) {
		t.Error("Maske der Vereinigung")
	}
	if !s.BereichZuschneiden() || s.D.Zuschnitt() != image.Rect(10, 10, 70, 60) {
		t.Errorf("Zuschnitt %v", s.D.Zuschnitt())
	}
}

// F-1415: Die Mindestgröße fürs Verpixeln und Weichzeichnen misst an der Form: ein 3 px breites Lasso über 200 px wird
// geschwärzt (und meldet es), ein Lasso, in das 8, aber nicht 12 Pixel passen, verpixelt mit kleinen Blöcken.
func TestBereichMindestgroesseAnDerForm(t *testing.T) {
	// schräg, damit der Rahmen über MinObjekt liegt: 200 × 63 px Rahmen, 3 px hoch
	duenn := []document.Punkt{document.Pt(10, 10), document.Pt(210, 70), document.Pt(210, 73), document.Pt(10, 13)}
	for _, art := range []SchwaerzArt{SchwaerzWeich, SchwaerzMosaik} {
		s := buntSitzung(t, 240, 80)
		zieheLassoZug(s, duenn...)
		if b, ok := s.Bereich(); !ok || b.Rahmen.Breite() < 199 {
			t.Fatalf("Lasso %+v", b)
		}
		if g := s.BereichSchwaerzen(art); g != BereichGeht {
			t.Fatal(g)
		}
		if a, ok := s.NimmErsetzt(); !ok || a != art {
			t.Errorf("Art %v: nicht als Ersatz gemeldet (%v %v)", art, a, ok)
		}
		if c := s.D.Ansichtsbild().NRGBAAt(110, 41); c != Schwaerzfarbe {
			t.Errorf("Art %v: dünnes Lasso nicht geschwärzt: %v", art, c)
		}
		if g := s.BereichSchwaerzenGrund(SchwaerzSchwarz); g != BereichSchonGetan {
			t.Errorf("Art %v: Ersatz nicht gemerkt %v", art, g)
		}
	}
	s := buntSitzung(t, 240, 80)
	mittel := []document.Punkt{document.Pt(10, 20), document.Pt(210, 20), document.Pt(210, 30), document.Pt(10, 30)}
	zieheLassoZug(s, mittel...)
	b, _ := s.Bereich()
	sw := document.Schwaerzung{Block: VerpixelnBlock, Mosaik: VerpixelnMosaik}
	if got, ersatz := formStaerke(s.D, b, sw, false); ersatz || got.Block != document.MinBlock {
		t.Errorf("10 px hoch: Block %d, Ersatz %v", got.Block, ersatz)
	}
	// Ein großes Lasso bleibt beim großen Block, ein Rechteck misst weiter am Rahmen.
	s.SetzeBereichForm(BereichRechteck)
	ziehe(s, document.Pt(10, 10), document.Pt(100, 70))
	s.SetzeBereichForm(BereichLasso)
	b, _ = s.Bereich()
	if got, ersatz := formStaerke(s.D, b, sw, false); ersatz || got.Block != VerpixelnBlock {
		t.Errorf("groß: Block %d, Ersatz %v", got.Block, ersatz)
	}
}

// quadratStaerke findet das größte Quadrat, auch an den Rändern der Maske, und hält an der Grenze.
func TestQuadratStaerke(t *testing.T) {
	w, h := 20, 10
	m := make([]bool, w*h)
	setze := func(x0, y0, x1, y1 int) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				m[y*w+x] = true
			}
		}
	}
	setze(0, 0, 3, 10)   // 3 breit
	setze(10, 3, 20, 10) // 7 hoch
	if q := quadratStaerke(m, w, 12); q != 7 {
		t.Errorf("Quadrat %d, Soll 7", q)
	}
	if q := quadratStaerke(m, w, 5); q != 5 {
		t.Errorf("mit Grenze %d, Soll 5", q)
	}
	// 3 × 3 ohne die Ecke oben links: das größte Quadrat ist 2 (die Diagonale zählt mit).
	ecke := []bool{false, true, true, true, true, true, true, true, true}
	if q := quadratStaerke(ecke, 3, 12); q != 2 {
		t.Errorf("ohne Ecke %d, Soll 2", q)
	}
	if q := quadratStaerke(nil, 0, 5); q != 0 {
		t.Error("leer")
	}
}

// F-1416: An einer gewählten Freihand-Fläche zeigt die Leiste weder Strichstärke noch Strichart noch „More options“;
// an einer gewöhnlichen Freihand bleiben sie.
func TestLeisteFreihandFlaecheOhneStrich(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	zieheLassoZug(s, fuenfeck...)
	b, _ := s.Bereich()
	id, _ := s.BereichAbdecken(b, "weg")
	frei := document.NeuerFreihand([]document.Punkt{document.Pt(1, 1), document.Pt(40, 50)}, document.Strich{Breite: 4,
		Farbe: color.NRGBA{R: 0xFF, A: 0xFF}})
	id2, err := s.D.Hinzufuegen(frei)
	if err != nil {
		t.Fatal(err)
	}
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(id)
	if i := s.Seitenleiste(); !i.Auswahl || i.Strich || i.Strichart || i.MehrOptionen || !i.Farbe {
		t.Errorf("Fläche: %+v", i)
	}
	s.waehleNur(id2)
	if i := s.Seitenleiste(); !i.Strich || !i.MehrOptionen {
		t.Errorf("Freihand: %+v", i)
	}
	if _, ok := s.SchnellArt(); !ok {
		t.Error("Freihand ohne Schnellstile")
	}
	s.waehleNur(id)
	if a, ok := s.SchnellArt(); ok { // F-1451: keine Schnellstile an der Fläche
		t.Errorf("Fläche mit Schnellstilen der Art %v", a)
	}
	if _, ok := s.stilObjekt(SchnellFreihand); ok { // ein Stil änderte die Fläche nicht, stand nimmt das Werkzeug
		t.Error("stilObjekt liefert die Fläche")
	}
	s.waehleNur(id2)
	s.setzeAuswahl(id, []int{id2}) // beide: der Strich gilt dem Träger, der ihn hat
	if i := s.Seitenleiste(); !i.Strich {
		t.Errorf("beide: %+v", i)
	}
	s.setzeAuswahl(id, nil)
	if i := s.Seitenleiste(); i.Strich {
		t.Error("Fläche allein nach mehreren")
	}
	// Zwei Flächen gewählt: auch dann kein Strich.
	s.SetzeWerkzeug(WerkzeugBereich)
	s.SetzeBereichForm(BereichLasso)
	zieheLassoZug(s, document.Pt(70, 5), document.Pt(95, 8), document.Pt(85, 30))
	b, _ = s.Bereich()
	id3, g := s.BereichAbdecken(b, "weg")
	if g != BereichGeht {
		t.Fatal(g)
	}
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.setzeAuswahl(id, []int{id3})
	if i := s.Seitenleiste(); i.Strich || i.MehrOptionen || i.Anzahl != 2 {
		t.Errorf("zwei Flächen: %+v", i)
	}
}

// Zwei Rechtecke übereinander mit gleicher Spanne und einer Lücke dazwischen: Die Lücke bleibt unberührt (die Läufe
// werden nur zusammengefasst, wo die Zeilen aneinanderstoßen).
func TestVereinigungLueckeBleibt(t *testing.T) {
	s := buntSitzung(t, 100, 80)
	ziehe(s, document.Pt(10, 10), document.Pt(40, 20))
	strgZug(s, document.Pt(10, 30), document.Pt(40, 40))
	b, _ := s.Bereich()
	pruefeTeileSchwaerzen(t, s, b, SchwaerzSchwarz)
	if c := s.D.Ansichtsbild().NRGBAAt(20, 25); c == Schwaerzfarbe {
		t.Error("Lücke geschwärzt")
	}
}

// Das Lasso steht auf Hundertsteln, auch nach dem Verschieben um einen Bruchteil: Die Form einer Schwärzung wird im
// Original auf Hundertstel gerundet, und nur so gleichen Kopie und Schwärzung einander Pixel für Pixel (Nachtrag 7).
func TestLassoAufHundertsteln(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	zieheLassoZug(s, document.Pt(12.3456, 10.111), document.Pt(70.987, 14.5), document.Pt(40.0049, 50.333))
	hundertstel := func(v float64) bool { return math.Abs(v*100-math.Round(v*100)) < 1e-9 }
	pruefe := func(was string) {
		b, ok := s.Bereich()
		if !ok {
			t.Fatalf("%s: kein Bereich", was)
		}
		for _, p := range b.Punkte {
			if !hundertstel(p.X) || !hundertstel(p.Y) {
				t.Fatalf("%s: Punkt %v nicht auf Hundertsteln", was, p)
			}
		}
		if b.Rahmen != document.VieleckHuelle(b.Punkte) {
			t.Errorf("%s: Rahmen %v nicht die Hülle", was, b.Rahmen)
		}
	}
	pruefe("gezogen")
	ziehe(s, document.Pt(40, 25), document.Pt(43.337, 27.771))
	pruefe("verschoben")
}

// Mit Strg zeigt der Zeiger über dem Bereich das Fadenkreuz (ein Druck zieht einen weiteren Teil auf), ohne Strg das
// Verschieben.
func TestBereichZeigerMitStrg(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(10, 10), document.Pt(40, 40))
	p := document.Pt(25, 25)
	if z := s.Zeiger(&p); z != ZeigerVerschieben {
		t.Errorf("ohne Strg %v", z)
	}
	s.Strg = true
	if z := s.Zeiger(&p); z == ZeigerVerschieben {
		t.Error("mit Strg Verschieben")
	}
}

// Gleich vergleicht die Teile: Zwei mehrteilige Bereiche mit gleicher Hülle und gleicher Form des letzten Teils, aber
// anderen Teilen sind verschieden (sonst sperrte „dieselbe Handlung einmal“ einen anderen Bereich, F-1406).
func TestBereichGleichMitTeilen(t *testing.T) {
	a := Bereich{Rahmen: rechteck(0, 0, 10, 10)}
	b := vereinigt(a, Bereich{Rahmen: rechteck(20, 20, 30, 30)})
	c := vereinigt(vereinigt(a, Bereich{Rahmen: rechteck(15, 15, 18, 18)}), Bereich{Rahmen: rechteck(20, 20, 30, 30)})
	if b.Rahmen != c.Rahmen || b.Form != c.Form {
		t.Fatal("Aufbau")
	}
	if b.Gleich(c) || !b.Gleich(vereinigt(a, Bereich{Rahmen: rechteck(20, 20, 30, 30)})) {
		t.Error("Gleich übergeht die Teile")
	}
}

// Über einer waagrechten Naht gehört vom Streifen nur, was beide angrenzenden Zeilen bedecken: Ein breiter Teil oben,
// ein schmaler unten nehmen den Streifen nur in der Breite des schmalen mit.
func TestVereinigungStreifenNurImSchnitt(t *testing.T) {
	s := buntSitzung(t, 100, 100)
	if err := s.D.SetzeStreifen([]document.Streifen{{Zeilen: true, Von: 40, Bis: 50}}); err != nil {
		t.Fatal(err)
	}
	vor := kopieBild(s.D.Original())
	ziehe(s, document.Pt(10, 20), document.Pt(60, 40)) // endet an der Naht (Ansicht 40)
	strgZug(s, document.Pt(30, 40), document.Pt(50, 60))
	if g := s.BereichSchwaerzen(SchwaerzSchwarz); g != BereichGeht {
		t.Fatal(g)
	}
	o := s.D.Original()
	for y := 40; y < 50; y++ {
		for x := 0; x < 100; x++ {
			c := o.NRGBAAt(x, y)
			switch {
			case x >= 30 && x < 50 && c != Schwaerzfarbe:
				t.Fatalf("Streifen (%d,%d) im Schnitt nicht geschwärzt", x, y)
			case (x < 30 || x >= 50) && c != vor.NRGBAAt(x, y):
				t.Fatalf("Streifen (%d,%d) außerhalb des Schnitts geändert", x, y)
			}
		}
	}
}

// F-1415 auch mehrteilig: zwei 6 px breite Balken mit großem gemeinsamem Rahmen werden beim Weichzeichnen geschwärzt.
func TestBereichTeileMindestgroesse(t *testing.T) {
	s := buntSitzung(t, 120, 80)
	ziehe(s, document.Pt(10, 10), document.Pt(16, 70))
	strgZug(s, document.Pt(100, 10), document.Pt(106, 70))
	if b, _ := s.Bereich(); !b.Mehrteilig() {
		t.Fatal("nicht mehrteilig")
	}
	if g := s.BereichSchwaerzen(SchwaerzWeich); g != BereichGeht {
		t.Fatal(g)
	}
	if a, ok := s.NimmErsetzt(); !ok || a != SchwaerzWeich {
		t.Errorf("nicht als Ersatz gemeldet: %v %v", a, ok)
	}
	if c := s.D.Ansichtsbild().NRGBAAt(12, 40); c != Schwaerzfarbe {
		t.Errorf("Balken nicht geschwärzt: %v", c)
	}
}

// F-1463 (Kritik #325c V-1, [S]-Pfad): Die Mindestgröße an der Form misst nur den Bildanteil der Ansicht. Ein großer
// Teil ganz im Leinwandrand macht zwei 6 px breite Balken im Bild nicht dick genug zum Weichzeichnen: geschwärzt.
func TestBereichMindestgroesseNurImBild(t *testing.T) {
	s := buntSitzung(t, 120, 80)
	if err := s.D.SetzeZuschnitt(image.Rect(-50, 0, 120, 80)); err != nil { // 50 px Rand links
		t.Fatal(err)
	}
	ziehe(s, document.Pt(0, 10), document.Pt(45, 70))    // ganz im Rand
	strgZug(s, document.Pt(60, 10), document.Pt(66, 70)) // im Bild, 6 px breit
	strgZug(s, document.Pt(90, 10), document.Pt(96, 70))
	if b, _ := s.Bereich(); len(b.Teile) != 3 {
		t.Fatalf("Teile %+v", b)
	}
	if g := s.BereichSchwaerzen(SchwaerzWeich); g != BereichGeht {
		t.Fatal(g)
	}
	if a, ok := s.NimmErsetzt(); !ok || a != SchwaerzWeich {
		t.Errorf("nicht geschwärzt statt weichgezeichnet: %v %v", a, ok)
	}
	if c := s.D.Ansichtsbild().NRGBAAt(63, 40); c != Schwaerzfarbe {
		t.Errorf("Balken nicht schwarz: %v", c)
	}
}

// F-1463: Die Randfarbe zählt am Rand aller Teile: ein kleiner Teil auf Grau, ein großer auf Blau — die Abdeckung ist
// blau.
func TestRandFarbeAllerTeile(t *testing.T) {
	bild := image.NewNRGBA(image.Rect(0, 0, 200, 100))
	grau, blau := color.NRGBA{R: 0x80, G: 0x80, B: 0x80, A: 0xFF}, color.NRGBA{B: 0xFF, A: 0xFF}
	for y := range 100 {
		for x := range 200 {
			c := grau
			if x >= 50 {
				c = blau
			}
			bild.SetNRGBA(x, y, c)
		}
	}
	b := vereinigt(Bereich{Rahmen: rechteck(10, 10, 20, 20)}, Bereich{Rahmen: rechteck(60, 10, 190, 90)})
	if c := RandFarbe(bild, b); c != blau {
		t.Errorf("Randfarbe %v, Soll Blau", c)
	}
}

// F-1463: Der Platz der Freihand-Punkte gilt für alle Lasso-Teile zusammen: Jeder Teil passt allein, beide zusammen
// nicht — Abdecken ist grau (zu verwinkelt), statt erst beim Anlegen zu scheitern.
func TestBereichAbdeckenFreihandSumme(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	voll := make([]document.Punkt, document.MaxFreihandPunkte)
	for i := range voll {
		voll[i] = document.Pt(float64(i%90)+1, float64(i%70)+1)
	}
	for s.D.FreihandPlatz() >= len(voll)+3500 {
		if _, err := s.D.Hinzufuegen(document.NeuerFreihand(voll, document.Strich{Breite: 1})); err != nil {
			t.Fatal(err)
		}
	}
	if rest := s.D.FreihandPlatz() - 3500; rest >= 2 { // Platz genau auf 3500 bringen
		if _, err := s.D.Hinzufuegen(document.NeuerFreihand(voll[:rest], document.Strich{Breite: 1})); err != nil {
			t.Fatal(err)
		}
	}
	platz := s.D.FreihandPlatz()
	zack := func(x0 float64, n int) Bereich {
		p := make([]document.Punkt, n)
		for i := range p {
			p[i] = document.Pt(x0+float64(i%2)*10, 5+float64(i)*60/float64(n))
		}
		return Bereich{Form: BereichLasso, Rahmen: document.VieleckHuelle(p), Punkte: p}
	}
	n := platz*2/3 + 1
	if n > document.MaxFreihandPunkte || 2*n <= platz {
		t.Fatalf("Aufbau: Platz %d, je Teil %d", platz, n)
	}
	s.ber = bereichZustand{steht: true, b: vereinigt(zack(10, n), zack(50, n))}
	if g := s.BereichAbdeckenGrund(); g != BereichZuKomplex {
		t.Errorf("Grund %v, Soll BereichZuKomplex", g)
	}
}
