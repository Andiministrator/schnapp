// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

// Bereich Teil b (ADR-0063 Nachtrag 4, Karte #325): Lasso, Schwärzen in Form, Abdeckung als Freihand-Fläche, Spotlight
// aus dem Bereich.

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// zieheLassoZug zieht mit dem Werkzeug Bereich ein Lasso durch pts (Fenster = Ansicht bei Zoom 1).
func zieheLassoZug(s *Sitzung, pts ...document.Punkt) {
	s.SetzeBereichForm(BereichLasso)
	s.Druecken(pts[0], TastePrimaer)
	for _, p := range pts[1:] {
		s.Ziehen(p)
	}
	s.Loslassen(pts[len(pts)-1])
}

// fuenfeck ist ein nicht konvexes Lasso im Bild 100 × 80 (Ansicht).
var fuenfeck = []document.Punkt{document.Pt(12, 10), document.Pt(70, 14), document.Pt(40, 30), document.Pt(66, 60),
	document.Pt(16, 56)}

// Ein Lasso entsteht aus dem Zug, schließt beim Loslassen, hat keine Griffe und lässt sich im Inneren verschieben;
// Rückgängig gibt es dafür nicht (Zustand der Sitzung).
func TestBereichLasso(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	zieheLassoZug(s, fuenfeck...)
	b, ok := s.Bereich()
	if !ok || b.Form != BereichLasso || len(b.Punkte) != 5 {
		t.Fatalf("Lasso %+v %v", b, ok)
	}
	if b.Rahmen != document.R(document.Pt(12, 10), document.Pt(70, 60)) {
		t.Errorf("Rahmen %v", b.Rahmen)
	}
	if s.D.KannRueckgaengig() || len(s.D.Objekte()) != 0 {
		t.Error("das Lasso ist ein Schritt oder ein Objekt")
	}
	if s.BereichGriffe() {
		t.Error("Lasso mit Griffen")
	}
	if _, ok := s.bereichGriff(document.Pt(12, 10)); ok {
		t.Error("Ecke des Rahmens greift beim Lasso")
	}
	if !b.Enthaelt(document.Pt(30, 40)) || b.Enthaelt(document.Pt(60, 40)) {
		t.Error("Enthaelt folgt nicht dem Linienzug (Einkerbung rechts)")
	}
	// Verschieben: im Inneren ziehen, alle Punkte wandern mit.
	ziehe(s, document.Pt(30, 40), document.Pt(35, 42))
	g, _ := s.Bereich()
	if g.Form != BereichLasso || g.Punkte[0] != document.Pt(17, 12) || g.Rahmen.Min != document.Pt(17, 12) {
		t.Errorf("verschoben %+v", g)
	}
	if b.Punkte[0] != document.Pt(12, 10) {
		t.Error("die Punkte des alten Bereichs wurden durchgeschrieben")
	}
	// Ein Klick daneben im Bild verwirft, ein winziges Lasso verfällt.
	s.Druecken(document.Pt(90, 75), TastePrimaer)
	s.Loslassen(document.Pt(90, 75))
	if s.BereichSteht() {
		t.Error("Klick daneben verwirft nicht")
	}
	zieheLassoZug(s, document.Pt(10, 10), document.Pt(12, 10), document.Pt(12, 12))
	if s.BereichSteht() {
		t.Error("Lasso unter MinObjekt steht")
	}
	zieheLassoZug(s, document.Pt(10, 10), document.Pt(40, 10), document.Pt(70, 10))
	if s.BereichSteht() {
		t.Error("Lasso ohne Fläche (eine Linie) steht")
	}
	// Punkte auf einer Geraden fallen beim Loslassen weg (vereinfacht wie die Freihand).
	zieheLassoZug(s, document.Pt(10, 10), document.Pt(20, 10), document.Pt(30, 10), document.Pt(40, 10),
		document.Pt(40, 40), document.Pt(10, 40))
	if b, ok := s.Bereich(); !ok || len(b.Punkte) != 4 {
		t.Errorf("vereinfacht: %v", b.Punkte)
	}
}

// Umschalt zieht gerade Strecken: Der Punkt, an dem Umschalt losgelassen wird, ist eine Ecke; Zwischenlagen mit
// Umschalt hinterlassen keine Punkte.
func TestBereichLassoUmschalt(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	s.SetzeBereichForm(BereichLasso)
	s.Druecken(document.Pt(10, 10), TastePrimaer)
	s.Umschalt = true
	for _, p := range []document.Punkt{document.Pt(30, 50), document.Pt(50, 20), document.Pt(80, 12)} {
		s.Ziehen(p)
	}
	s.Umschalt = false
	s.Ziehen(document.Pt(80, 60)) // Ecke bei (80, 12), dann frei weiter
	s.Umschalt = true
	s.Ziehen(document.Pt(30, 70))
	s.Ziehen(document.Pt(20, 66))
	s.Loslassen(document.Pt(20, 66))
	b, ok := s.Bereich()
	want := []document.Punkt{document.Pt(10, 10), document.Pt(80, 12), document.Pt(80, 60), document.Pt(20, 66)}
	if !ok || len(b.Punkte) != len(want) {
		t.Fatalf("Punkte %v", b.Punkte)
	}
	for i, p := range want {
		if b.Punkte[i] != p {
			t.Errorf("Punkt %d: %v, erwartet %v", i, b.Punkte[i], p)
		}
	}
}

// Sehr viele Rohpunkte werden im Zug verdichtet; gespeichert sind höchstens MaxFreihandPunkte.
func TestBereichLassoGrenze(t *testing.T) {
	s := bereichSitzung(t, 1000, 1000)
	s.SetzeBereichForm(BereichLasso)
	s.Druecken(document.Pt(500, 10), TastePrimaer)
	for i := range 3 * document.MaxFreihandPunkte {
		// Zickzack, damit das Vereinfachen nicht alles wegnimmt.
		x, y := 10+float64(i%2)*4, 10+float64(i)*0.3
		s.Ziehen(document.Pt(x+float64(i)*0.05, y))
	}
	s.Loslassen(document.Pt(900, 900))
	b, ok := s.Bereich()
	if !ok || len(b.Punkte) > document.MaxFreihandPunkte || len(s.ber.roh) != 0 {
		t.Fatalf("Lasso steht %v mit %d Punkten", ok, len(b.Punkte))
	}
}

// Die Form wechselt am stehenden Bereich: zum Lasso wird der Umriss der Linienzug, vom Lasso bleibt der Rahmen.
func TestBereichFormWechselLasso(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(10, 10), document.Pt(50, 40))
	s.SetzeBereichForm(BereichLasso)
	b, _ := s.Bereich()
	if b.Form != BereichLasso || len(b.Punkte) != 4 || b.Punkte[2] != document.Pt(50, 40) {
		t.Fatalf("Rechteck zum Lasso %+v", b)
	}
	s.SetzeBereichForm(BereichEllipse)
	b, _ = s.Bereich()
	if b.Form != BereichEllipse || b.Punkte != nil || b.Rahmen != document.R(document.Pt(10, 10), document.Pt(50, 40)) {
		t.Fatalf("Lasso zur Ellipse %+v", b)
	}
	s.SetzeBereichForm(BereichLasso)
	b, _ = s.Bereich()
	if len(b.Punkte) < 16 || !b.Enthaelt(document.Pt(30, 25)) || b.Enthaelt(document.Pt(11, 11)) {
		t.Errorf("Ellipse zum Lasso: %d Punkte", len(b.Punkte))
	}
	if s.SetzeBereichForm(BereichLasso + 1) {
		t.Error("unbekannte Form angenommen")
	}
}

// [S] Schwärzen in Form: Jedes Pixel, dessen Mitte in der Ellipse bzw. im Lasso liegt, ist schwarz; jedes, dessen
// Mitte weiter als 0,07 px außerhalb liegt, bleibt (ADR-0063 Nachtrag 4). Ein Schritt.
func TestBereichSchwaerzenInForm(t *testing.T) {
	ellipse := Bereich{Form: BereichEllipse, Rahmen: document.R(document.Pt(10.4, 8.2), document.Pt(73.3, 61.7))}
	gross := document.R(ellipse.Rahmen.Min.Minus(document.Pt(0.07, 0.07)), ellipse.Rahmen.Max.Plus(document.Pt(0.07, 0.07)))
	for _, fall := range []struct {
		name          string
		setze         func(s *Sitzung)
		innen, aussen func(p document.Punkt) bool
	}{
		{"Ellipse", func(s *Sitzung) { ziehe(s, ellipse.Rahmen.Min, ellipse.Rahmen.Max); s.SetzeBereichForm(BereichEllipse) },
			func(p document.Punkt) bool { return document.EllipseEnthaelt(ellipse.Rahmen, p) },
			func(p document.Punkt) bool { return !document.EllipseEnthaelt(gross, p) }},
		{"Lasso", func(s *Sitzung) { zieheLassoZug(s, fuenfeck...) },
			func(p document.Punkt) bool { return document.VieleckEnthaelt(fuenfeck, p) },
			func(p document.Punkt) bool { return !document.VieleckEnthaelt(fuenfeck, p) }},
	} {
		s := bereichSitzung(t, 100, 80)
		fall.setze(s)
		vorher := s.D.Ansichtsbild()
		if g := s.BereichSchwaerzen(SchwaerzSchwarz); g != BereichGeht {
			t.Fatalf("%s: %v", fall.name, g)
		}
		nach := s.D.Ansichtsbild()
		for y := range 80 {
			for x := range 100 {
				p := document.Pt(float64(x)+0.5, float64(y)+0.5)
				switch c := nach.NRGBAAt(x, y); {
				case fall.innen(p) && c != Schwaerzfarbe:
					t.Fatalf("%s: Pixel (%d,%d) in der Form %v", fall.name, x, y, c)
				case fall.aussen(p) && c != vorher.NRGBAAt(x, y):
					t.Fatalf("%s: Pixel (%d,%d) außerhalb geschwärzt", fall.name, x, y)
				}
			}
		}
		if g := s.BereichSchwaerzenGrund(SchwaerzSchwarz); g != BereichSchonGetan {
			t.Errorf("%s: zweites Schwärzen %v", fall.name, g)
		}
		s.Rueckgaengig()
		if s.D.KannRueckgaengig() {
			t.Errorf("%s: nicht ein Schritt", fall.name)
		}
	}
}

// [S] Über einer Naht schwärzt das Lasso in jedem sichtbaren Stück genau, was man in der Form sieht; verpixelt und
// weichgezeichnet bleibt alles außerhalb unberührt.
func TestBereichSchwaerzenInFormUeberNaht(t *testing.T) {
	for _, art := range []SchwaerzArt{SchwaerzSchwarz, SchwaerzMosaik, SchwaerzWeich} {
		s := bereichSitzung(t, 100, 80)
		if err := s.D.SetzeStreifen([]document.Streifen{{Von: 30, Bis: 36}}); err != nil {
			t.Fatal(err)
		}
		zieheLassoZug(s, fuenfeck...)
		vorher := s.D.Ansichtsbild()
		if g := s.BereichSchwaerzen(art); g != BereichGeht {
			t.Fatalf("Art %v: %v", art, g)
		}
		nach := s.D.Ansichtsbild()
		for y := range nach.Bounds().Dy() {
			for x := range nach.Bounds().Dx() {
				innen := document.VieleckEnthaelt(fuenfeck, document.Pt(float64(x)+0.5, float64(y)+0.5))
				c := nach.NRGBAAt(x, y)
				if !innen && c != vorher.NRGBAAt(x, y) {
					t.Fatalf("Art %v: Pixel (%d,%d) außerhalb geändert", art, x, y)
				}
				if innen && art == SchwaerzSchwarz && c != Schwaerzfarbe {
					t.Fatalf("Pixel (%d,%d) in der Form %v", x, y, c)
				}
			}
		}
		// Der verborgene Streifen zwischen den sichtbaren Teilen ist mitgeschwärzt (wie beim Rechteck, F-1412).
		if art == SchwaerzSchwarz {
			if c := s.D.Original().NRGBAAt(32, 20); c != Schwaerzfarbe {
				t.Errorf("verborgener Streifen nicht geschwärzt: %v", c)
			}
		}
	}
}

// Das Lasso als Abdeckung ist eine geschlossene Freihand-Fläche ohne Strich in der Randfarbe, ein Schritt; das Original
// bleibt (ADR-0063 Punkt 3a, Nachtrag 4).
func TestBereichLassoAbdecken(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	zieheLassoZug(s, fuenfeck...)
	b, _ := s.Bereich()
	id, g := s.BereichAbdecken(b, "weg")
	if g != BereichGeht || len(s.D.Objekte()) != 1 {
		t.Fatalf("%v, %d Objekte", g, len(s.D.Objekte()))
	}
	o, _ := s.D.Objekt(id)
	f, ok := o.(document.Freihand)
	if !ok || !f.Flaeche || f.Strich.Farbe != (color.NRGBA{0xEE, 0xEE, 0xEE, 0xFF}) || f.Name != "weg" ||
		len(f.Punkte()) != 5 || f.Punkte()[0] != fuenfeck[0] {
		t.Fatalf("Abdeckung %+v", o)
	}
	if g := s.BereichAbdeckenGrund(); g != BereichSchonGetan {
		t.Errorf("zweimal: %v", g)
	}
	// Ein Klick ins Innere der Fläche trifft sie (Original = Ansicht), daneben nicht.
	if got, ok := Treffer(s.D.Objekte(), document.Pt(30, 40), 0); !ok || got != id {
		t.Errorf("Treffer innen %v %v", got, ok)
	}
	if _, ok := Treffer(s.D.Objekte(), document.Pt(60, 40), 0); ok {
		t.Error("Treffer in der Einkerbung")
	}
	// Zu viele Punkte im Original (Nähte): grau mit Grund, kein Objekt.
	s2 := bereichSitzung(t, 1000, 100)
	var st []document.Streifen
	for i := range 40 {
		st = append(st, document.Streifen{Von: 20 + i*24, Bis: 22 + i*24})
	}
	if err := s2.D.SetzeStreifen(st); err != nil {
		t.Fatal(err)
	}
	var zick []document.Punkt
	for i := range 1000 { // jede Kante kreuzt alle 40 Nähte: 1000 · 40 · 2 Punkte mehr, über MaxFormPunkte
		zick = append(zick, document.Pt(2+float64(i%2)*940, 5+float64(i)*0.08))
	}
	s2.ber = bereichZustand{steht: true, b: Bereich{Form: BereichLasso, Rahmen: document.VieleckHuelle(zick), Punkte: zick}}
	if g := s2.BereichAbdeckenGrund(); g != BereichZuKomplex {
		t.Errorf("viele Nähte: %v", g)
	}
	if _, g := s2.BereichAbdecken(s2.ber.b, ""); g != BereichZuKomplex || len(s2.D.Objekte()) != 0 {
		t.Errorf("viele Nähte abgedeckt: %v", g)
	}
	if g := s2.BereichSchwaerzenGrund(SchwaerzSchwarz); g != BereichZuKomplex { // über MaxFormPunkte
		t.Errorf("viele Nähte schwärzen: %v", g)
	}
}

// Die Randfarbe des Lassos nimmt die Pixel auf dem Linienzug.
func TestRandFarbeLasso(t *testing.T) {
	bild := image.NewNRGBA(image.Rect(0, 0, 40, 40))
	rot, blau := color.NRGBA{R: 0xFF, A: 0xFF}, color.NRGBA{B: 0xFF, A: 0xFF}
	for y := range 40 {
		for x := range 40 {
			c := blau
			// ein Saum entlang der Diagonale des Dreiecks und seiner beiden Katheten (die Ellipse im Rahmen träfe
			// vor allem das Blaue dazwischen)
			if x >= 9 && y >= 9 && (x <= 11 || y <= 11 || absI(x+y-40) <= 2) && x+y <= 42 {
				c = rot
			}
			bild.SetNRGBA(x, y, c)
		}
	}
	b := Bereich{Form: BereichLasso, Punkte: []document.Punkt{document.Pt(10, 10), document.Pt(30, 10), document.Pt(10, 30)}}
	b.Rahmen = document.VieleckHuelle(b.Punkte)
	if c := RandFarbe(bild, b); c != rot {
		t.Errorf("Randfarbe %v", c)
	}
}

// Spotlight aus dem Bereich: Rechteck und Ellipse legen ein Spotlight an (ein Schritt, im Stil des Werkzeugs), das Lasso
// ist grau mit Grund; ein zweites Mal am selben Bereich nicht.
func TestBereichSpotlight(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(10, 10), document.Pt(50, 40))
	id, g := s.BereichSpotlight()
	if g != BereichGeht {
		t.Fatalf("Rechteck: %v", g)
	}
	o, _ := s.D.Objekt(id)
	k, ok := o.(document.Kasten)
	if !ok || !k.Aussen || k.Form != document.FormRechteck || k.Bereich != document.R(document.Pt(10, 10), document.Pt(50, 40)) ||
		k.Fuellung != SpotlightDunkel {
		t.Fatalf("Spotlight %+v", o)
	}
	if _, g := s.BereichSpotlight(); g != BereichSchonGetan || len(s.D.Objekte()) != 1 {
		t.Errorf("zweimal: %v", g)
	}
	if !s.BereichSteht() {
		t.Error("der Bereich bleibt stehen")
	}
	s.SetzeBereichForm(BereichEllipse)
	if id, g := s.BereichSpotlight(); g != BereichGeht {
		t.Errorf("Ellipse: %v", g)
	} else if o, _ := s.D.Objekt(id); o.(document.Kasten).Form != document.FormEllipse {
		t.Errorf("Ellipse: Form %v", o.(document.Kasten).Form)
	}
	s.SetzeBereichForm(BereichLasso)
	if g := s.BereichSpotlightGrund(); g != BereichKeinLasso {
		t.Errorf("Lasso: %v", g)
	}
	if _, g := s.BereichSpotlight(); g != BereichKeinLasso || len(s.D.Objekte()) != 2 {
		t.Errorf("Lasso angelegt: %v", g)
	}
	s.BereichVerwerfen()
	if g := s.BereichSpotlightGrund(); g != BereichFehlt {
		t.Errorf("ohne Bereich: %v", g)
	}
	// Über einer Naht im Original umgerechnet wie die Abdeckung.
	s2 := bereichSitzung(t, 100, 80)
	if err := s2.D.SetzeStreifen([]document.Streifen{{Von: 20, Bis: 30}}); err != nil {
		t.Fatal(err)
	}
	ziehe(s2, document.Pt(10, 10), document.Pt(50, 40))
	id, _ = s2.BereichSpotlight()
	if o, _ := s2.D.Objekt(id); o.(document.Kasten).Bereich != document.R(document.Pt(10, 10), document.Pt(60, 40)) {
		t.Errorf("über der Naht %v", o.(document.Kasten).Bereich)
	}
}

// Kopie: Die Maske des Lassos folgt dem Linienzug, die des Rechtecks deckt alles.
func TestBereichPixelMaske(t *testing.T) {
	b := Bereich{Form: BereichLasso, Punkte: fuenfeck, Rahmen: document.VieleckHuelle(fuenfeck)}
	px := image.Rect(10, 8, 72, 62)
	m := b.PixelMaske(px)
	for y := px.Min.Y; y < px.Max.Y; y++ {
		for x := px.Min.X; x < px.Max.X; x++ {
			if m[(y-px.Min.Y)*px.Dx()+x-px.Min.X] != b.PixelDrin(x, y) {
				t.Fatalf("Pixel (%d,%d)", x, y)
			}
		}
	}
	for _, v := range (Bereich{Rahmen: document.R(document.Pt(0, 0), document.Pt(3, 3))}).PixelMaske(image.Rect(0, 0, 3, 3)) {
		if !v {
			t.Fatal("Rechteck mit Lücke")
		}
	}
}

func absI(v int) int { return max(v, -v) }
