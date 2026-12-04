// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"math/rand"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Nähte auf beiden Achsen: Der Bereich reicht über die Naht der einen Achse und berührt die der anderen nur.
func TestFormNahtBeideAchsen(t *testing.T) {
	for _, quer := range []bool{false, true} {
		for _, form := range []BereichForm{BereichRechteck, BereichEllipse, BereichLasso} {
			s := bereichSitzung(t, 200, 200)
			st := []document.Streifen{{Von: 60, Bis: 90}, {Zeilen: true, Von: 80, Bis: 120}}
			a, b := document.Pt(20, 20), document.Pt(100, 80) // über die x-Naht (60), untere Kante auf der y-Naht (80)
			streifen := image.Rect(0, 80, 200, 120)
			if quer {
				st = []document.Streifen{{Von: 80, Bis: 120}, {Zeilen: true, Von: 60, Bis: 90}}
				a, b = document.Pt(20, 20), document.Pt(80, 100)
				streifen = image.Rect(80, 0, 120, 200)
			}
			if err := s.D.SetzeStreifen(st); err != nil {
				t.Fatal(err)
			}
			s.SetzeBereichForm(BereichRechteck)
			ziehe(s, a, b)
			s.SetzeBereichForm(form)
			bb, _ := s.Bereich()
			vor := kopieBild(s.D.Original())
			if g := s.BereichSchwaerzen(SchwaerzSchwarz); g != BereichGeht {
				t.Fatalf("Form %v: %v", form, g)
			}
			n := zaehleGeaendert(vor, s.D.Original(), streifen)
			t.Logf("quer=%v Form=%v Bereich=%+v: %d Pixel im nur berührten Streifen geändert", quer, form, bb, n)
			if n != 0 {
				t.Errorf("quer=%v Form=%v: %d Pixel des nur berührten Streifens zerstört", quer, form, n)
			}
		}
	}
}

// Mehrere Ecken auf derselben Naht (eine Achse).
func TestFormNahtMehrereEckenAufNaht(t *testing.T) {
	faelle := map[string][]document.Punkt{
		"drei in Reihe":       {document.Pt(20, 20), document.Pt(80, 20), document.Pt(80, 50), document.Pt(80, 80), document.Pt(20, 80)},
		"hin und zurück":      {document.Pt(20, 20), document.Pt(80, 20), document.Pt(80, 80), document.Pt(80, 40), document.Pt(20, 60)},
		"zwei (Kontrolle)":    {document.Pt(20, 20), document.Pt(80, 20), document.Pt(80, 80), document.Pt(20, 80)},
		"gegenläufig drei":    {document.Pt(20, 80), document.Pt(80, 80), document.Pt(80, 50), document.Pt(80, 20), document.Pt(20, 20)},
		"Spitze (Kontrolle)":  {document.Pt(20, 20), document.Pt(80, 50), document.Pt(20, 80)},
		"zwei Läufe getrennt": {document.Pt(20, 20), document.Pt(80, 20), document.Pt(80, 40), document.Pt(50, 50), document.Pt(80, 60), document.Pt(80, 80), document.Pt(20, 80)},
	}
	for name, pts := range faelle {
		for _, zeilen := range []bool{false, true} {
			s := bereichSitzung(t, 200, 200)
			if err := s.D.SetzeStreifen([]document.Streifen{{Zeilen: zeilen, Von: 80, Bis: 120}}); err != nil {
				t.Fatal(err)
			}
			p := make([]document.Punkt, len(pts))
			for i, q := range pts {
				p[i] = q
				if zeilen {
					p[i] = document.Pt(q.Y, q.X)
				}
			}
			s.ber = bereichZustand{steht: true, b: Bereich{Form: BereichLasso, Punkte: p, Rahmen: document.VieleckHuelle(p)}}
			vor := kopieBild(s.D.Original())
			if g := s.BereichSchwaerzen(SchwaerzSchwarz); g != BereichGeht {
				t.Fatalf("%s: %v", name, g)
			}
			streifen := image.Rect(80, 0, 120, 200)
			if zeilen {
				streifen = image.Rect(0, 80, 200, 120)
			}
			n := zaehleGeaendert(vor, s.D.Original(), streifen)
			t.Logf("%s zeilen=%v: %d Pixel im Streifen geändert", name, zeilen, n)
			if n != 0 {
				t.Errorf("%s zeilen=%v: %d Pixel des verborgenen Streifens zerstört", name, zeilen, n)
			}
		}
	}
}

// Zufall: Lasso ganz links von bzw. auf der x-Naht (Ansicht x <= 80), Nähte auf beiden Achsen, viele Ecken auf den
// Nähten. Kein Pixel des x-Streifens darf sich ändern.
func TestFormNahtZufallLinksDerNaht(t *testing.T) {
	rnd := rand.New(rand.NewSource(3251))
	schlecht := 0
	for lauf := 0; lauf < 600; lauf++ {
		s := bereichSitzung(t, 220, 220)
		st := []document.Streifen{{Von: 80, Bis: 110}}
		if lauf%2 == 1 {
			st = append(st, document.Streifen{Zeilen: true, Von: 70, Bis: 95})
		}
		if err := s.D.SetzeStreifen(st); err != nil {
			t.Fatal(err)
		}
		n := 3 + rnd.Intn(8)
		pts := make([]document.Punkt, n)
		for i := range pts {
			x := float64(rnd.Intn(81))
			if rnd.Intn(3) == 0 {
				x = 80
			}
			y := float64(rnd.Intn(180))
			if rnd.Intn(4) == 0 {
				y = 70
			}
			pts[i] = document.Pt(x, y)
		}
		s.ber = bereichZustand{steht: true, b: Bereich{Form: BereichLasso, Punkte: pts, Rahmen: document.VieleckHuelle(pts)}}
		vor := kopieBild(s.D.Original())
		if g := s.BereichSchwaerzen(SchwaerzSchwarz); g != BereichGeht {
			continue
		}
		if k := zaehleGeaendert(vor, s.D.Original(), image.Rect(80, 0, 110, 220)); k != 0 {
			schlecht++
			if schlecht <= 5 {
				t.Errorf("Lauf %d (Streifen %v): %d Pixel des x-Streifens zerstört, Punkte %v", lauf, st, k, pts)
			}
		}
	}
	t.Logf("%d von 600 Läufen zerstören den nur berührten Streifen", schlecht)
}

// Ellipse mit Rahmen auf halben Koordinaten (Zoom 2), mit und ohne Nähte: Jedes Pixel mit PixelDrin muss schwarz sein.
func TestFormNahtEllipseHalbe(t *testing.T) {
	rnd := rand.New(rand.NewSource(3252))
	fehl, faelle := 0, 0
	for lauf := 0; lauf < 600; lauf++ {
		s := rauschSitzung(t, rnd, 240, 220)
		var st []document.Streifen
		if lauf%3 == 1 {
			st = append(st, document.Streifen{Von: 70 + rnd.Intn(30), Bis: 120})
		}
		if lauf%3 == 2 {
			st = append(st, document.Streifen{Von: 70 + rnd.Intn(30), Bis: 120}, document.Streifen{Zeilen: true, Von: 60 + rnd.Intn(30), Bis: 110})
		}
		if err := s.D.SetzeStreifen(st); err != nil {
			t.Fatal(err)
		}
		g := s.D.Groesse()
		teil := 2.0
		if lauf%5 == 4 {
			teil = 1
		}
		x0, y0 := float64(rnd.Intn(2*(g.X-40)))/teil, float64(rnd.Intn(2*(g.Y-40)))/teil
		if teil == 1 {
			x0, y0 = float64(rnd.Intn(g.X-40)), float64(rnd.Intn(g.Y-40))
		}
		x1, y1 := x0+10+float64(rnd.Intn(int(2*(float64(g.X)-x0-10))))/2, y0+10+float64(rnd.Intn(int(2*(float64(g.Y)-y0-10))))/2
		if teil == 1 {
			x1, y1 = float64(int(x1)), float64(int(y1))
		}
		b := Bereich{Form: BereichEllipse, Rahmen: document.R(document.Pt(x0, y0), document.Pt(x1, y1))}
		s.ber = bereichZustand{steht: true, b: b}
		if gr := s.BereichSchwaerzen(SchwaerzSchwarz); gr != BereichGeht {
			continue
		}
		faelle++
		nach := s.D.Ansichtsbild()
		bild := s.D.BildInAnsicht()
		for y := 0; y < g.Y; y++ {
			for x := 0; x < g.X; x++ {
				if image.Pt(x, y).In(bild) && b.PixelDrin(x, y) && nach.NRGBAAt(x, y) != Schwaerzfarbe {
					fehl++
					if fehl <= 8 {
						t.Errorf("Lauf %d Rahmen %v Streifen %v: Pixel (%d,%d) mit Mitte in der Ellipse nicht geschwärzt", lauf, b.Rahmen, st, x, y)
					}
				}
			}
		}
	}
	t.Logf("%d Fälle, %d ungeschwärzte Pixel mit Mitte in der Ellipse", faelle, fehl)
}

// Festes Beispiel: Rahmen (20,5;20,5)-(80,5;80,5), keine Naht.
func TestFormNahtEllipseHalbeFest(t *testing.T) {
	s := bereichSitzung(t, 200, 200)
	b := Bereich{Form: BereichEllipse, Rahmen: document.R(document.Pt(20.5, 20.5), document.Pt(80.5, 80.5))}
	s.ber = bereichZustand{steht: true, b: b}
	if gr := s.BereichSchwaerzen(SchwaerzSchwarz); gr != BereichGeht {
		t.Fatal(gr)
	}
	o := s.D.Original()
	for _, p := range []image.Point{{20, 50}, {80, 50}, {50, 20}, {50, 80}} {
		t.Logf("Pixel %v: PixelDrin=%v geschwärzt=%v", p, b.PixelDrin(p.X, p.Y), o.NRGBAAt(p.X, p.Y) == Schwaerzfarbe)
		if b.PixelDrin(p.X, p.Y) && o.NRGBAAt(p.X, p.Y) != Schwaerzfarbe {
			t.Errorf("Pixel %v in der Ellipse (Kopiermaske), aber nicht geschwärzt", p)
		}
	}
}
