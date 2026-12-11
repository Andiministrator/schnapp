// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// pfeilInAnsicht vergleicht den Pfeil o im w×h-Dokument mit dem Streifen [von, bis) gegen denselben Pfeil in der
// Ansicht (Dokument.PfeilAnsicht) auf einem ungestauchten Bild der Ansichtsgröße. Außerhalb des Kantenbands müssen
// beide gleich sein. Rückgabe: abweichende und farbige Pixel (Farbe des Pfeils) rechts der Naht.
func pfeilInAnsicht(t *testing.T, o document.Pfeil, w, h, von, bis int) (abweichend, farbig int) {
	t.Helper()
	d := weissesDokument(t, w, h)
	hinzu(t, d, o)
	if err := d.SetzeStreifen([]document.Streifen{{Von: von, Bis: bis}}); err != nil {
		t.Fatal(err)
	}
	gestaucht, err := Bild(d)
	if err != nil {
		t.Fatal(err)
	}
	ref := weissesDokument(t, w-(bis-von), h)
	hinzu(t, ref, d.PfeilAnsicht(o))
	soll, err := Bild(ref)
	if err != nil {
		t.Fatal(err)
	}
	band := int(document.KantenBandHalb)*d.KantenFaktor() + 4
	for y := 0; y < h; y++ {
		for x := 0; x < w-(bis-von); x++ {
			if x >= von-band && x < von+band {
				continue
			}
			g := gestaucht.NRGBAAt(x, y)
			if !fastGleich(g, soll.NRGBAAt(x, y)) {
				abweichend++
			}
			if x >= von+band && g == o.Strich.Farbe {
				farbig++
			}
		}
	}
	return abweichend, farbig
}

// F-1742 (ADR-0023 Nachtrag 25): Ein Pfeil über einer Naht verbindet seine Enden in der Ansicht, gerade oder mit seiner
// Biegung; außerhalb des Kantenbands gleicht das gestauchte Bild dem Pfeil, der in der Ansicht gezeichnet ist. Vorher
// war er abgeschnitten wie das Bild (Nachtrag 17): zwei versetzte Stücke ohne Mitte.
func TestPfeilUeberNahtVerbindetEnden(t *testing.T) {
	rot := color.NRGBA{R: 200, A: 255}
	for _, breite := range []float64{4, 12, 24, 48} {
		for _, fall := range []struct {
			name     string
			a, b     document.Punkt
			biegung  document.Punkt
			von, bis int
		}{
			{"flach, Streifen 150-190", document.Pt(20, 40), document.Pt(380, 160), document.Pt(0, 0), 150, 190},
			{"schräg, Streifen 100-300", document.Pt(20, 10), document.Pt(380, 190), document.Pt(0, 0), 100, 300},
			{"Spitze im Streifen", document.Pt(20, 40), document.Pt(170, 120), document.Pt(0, 0), 150, 190},
			{"gebogen", document.Pt(20, 150), document.Pt(380, 150), document.Pt(0, -60), 150, 190},
		} {
			o := document.GeraderPfeil(fall.a, fall.b, document.Strich{Farbe: rot, Breite: breite})
			o = o.MitGriff(o.Griff().Plus(fall.biegung))
			abw, farbig := pfeilInAnsicht(t, o, 400, 200, fall.von, fall.bis)
			if abw != 0 {
				t.Errorf("Breite %v, %s: %d Pixel abweichend vom Pfeil in der Ansicht (Soll 0)", breite, fall.name, abw)
			}
			if fall.name != "Spitze im Streifen" && farbig == 0 {
				t.Errorf("Breite %v, %s: rechts der Naht kein Pfeil", breite, fall.name)
			}
		}
	}
}

// Ein gerader Pfeil quer über die Naht steht in der Ansicht auf einer Geraden: Mitte der Sehne und Kontrollpunkt
// fallen zusammen, auch wenn die Mitte im Original im Streifen liegt.
func TestPfeilAnsichtBleibtGerade(t *testing.T) {
	d := weissesDokument(t, 400, 200)
	// Der Streifen liegt nicht mittig unter dem Pfeil: Die abgebildete Mitte des Originals (200 → 150) ist dann nicht
	// die Mitte der Sehne in der Ansicht (175).
	if err := d.SetzeStreifen([]document.Streifen{{Von: 150, Bis: 200}}); err != nil {
		t.Fatal(err)
	}
	p := d.PfeilAnsicht(document.GeraderPfeil(document.Pt(20, 40), document.Pt(380, 160), document.Strich{Breite: 4}))
	if m := p.A.Plus(p.B).Mal(0.5); p.K.Minus(m).Laenge() > 1e-9 {
		t.Errorf("Kontrollpunkt %v, Mitte der Sehne %v", p.K, m)
	}
	if p.A != document.Pt(20, 40) || p.B != document.Pt(330, 160) {
		t.Errorf("Enden in der Ansicht %v %v", p.A, p.B)
	}
}

// Langer Pfeil über vielen Pixeln: verbindet seine Enden wie der kurze.
func TestLangerPfeilUeberNahtVerbindetEnden(t *testing.T) {
	o := document.GeraderPfeil(document.Pt(20, 20), document.Pt(3100, 3100), document.Strich{Farbe: qaSchwarz, Breite: 6})
	for _, s := range [][2]int{{1000, 1040}, {1040, 1090}} {
		if abw, _ := pfeilInAnsicht(t, o, 3200, 3200, s[0], s[1]); abw != 0 {
			t.Errorf("Streifen %v: %d Pixel abweichend (Soll 0)", s, abw)
		}
	}
}

// F-749 (ADR-0023 Nachtrag 17): Ein runder Kasten über einer Naht ist abgeschnitten wie im SVG-Export: außerhalb des
// Kantenbands gleicht das gestauchte Bild dem ungestauchten.
func TestRunderKastenUeberNahtWieAbgeschnitten(t *testing.T) {
	gruen := color.NRGBA{G: 160, A: 255}
	for _, fall := range []struct {
		name     string
		bereich  document.Rechteck
		von, bis int
	}{
		{"rechte Kante 25 px hinter dem Streifen", document.R(document.Pt(40, 30), document.Pt(215, 170)), 150, 190},
		{"rechte Rundung ganz im Streifen", document.R(document.Pt(40, 30), document.Pt(170, 170)), 110, 190},
	} {
		k := document.Kasten{Bereich: fall.bereich, Eckradius: 60, Strich: document.Strich{Farbe: gruen, Breite: 4}, Fuellung: gruen}
		links, rechts, _ := vergleicheUmNaht(t, k, fall.von, fall.bis, gruen)
		if links != 0 || rechts != 0 {
			t.Errorf("%s: abweichend links %d, rechts %d (Soll 0)", fall.name, links, rechts)
		}
	}
}

// Pruefe bleibt über vielen Nähten schnell für Linienzüge, die je Bereich zeichnen (Freihand, Rand): Jeder Bereich baut
// nur die Strecken in seiner Nähe (document.StreckenStuecke), nicht den ganzen Zug (F-136). Sollwert: die Zahl der
// berührten Bereiche, nicht Nähte mal Strecken. Der Pfeil selbst zeichnet seit ADR-0023 Nachtrag 25 in der Ansicht.
func TestPfeilUeberVielenNaehtenNurBeruehrteBereiche(t *testing.T) {
	d := weissesDokument(t, 4200, 520)
	if err := d.SetzeStreifen(spaltenStreifen(1023, 4)); err != nil {
		t.Fatal(err)
	}
	hinzu(t, d, document.GeraderPfeil(document.Pt(5, 5), document.Pt(4100, 500), document.Strich{Farbe: qaSchwarz, Breite: 6}))
	pts := make([]document.Punkt, 0, 49)
	p := d.Objekte()[0].(document.Pfeil)
	for i := 0; i <= 48; i++ {
		pts = append(pts, p.Punkt(float64(i)/48))
	}
	ss := d.StreckenStuecke(pts, false, 4)
	if len(ss) < 1000 || len(ss) > 1030 {
		t.Errorf("%d Bereiche mit Strecken, Soll rund 1024 (einer je Spalte)", len(ss))
	}
	n := 0
	for _, s := range ss {
		n += len(s.Strecken)
	}
	if n > 2*len(ss)+48 {
		t.Errorf("%d Strecken über alle Bereiche, Soll höchstens %d (je Bereich die in seiner Nähe)", n, 2*len(ss)+48)
	}
}

// Verify 85a9d74f W-2: Der Schatten eines Pfeils über der Naht (Schattenbild, für den Editor) folgt dem Pfeil in der
// Ansicht: gleich dem Schatten desselben Pfeils in Ansichtskoordinaten auf einem ungestauchten Bild.
func TestSchattenbildPfeilUeberNaht(t *testing.T) {
	o := document.GeraderPfeil(document.Pt(20, 40), document.Pt(380, 160), document.Strich{Farbe: qaSchwarz, Breite: 6})
	o.Ebene.Schatten = document.Schatten{An: true, Winkel: 135, Laenge: 6, Weich: 4, Farbe: color.NRGBA{A: 160}}
	d := weissesDokument(t, 400, 200)
	hinzu(t, d, o)
	if err := d.SetzeStreifen([]document.Streifen{{Von: 150, Bis: 190}}); err != nil {
		t.Fatal(err)
	}
	ref := weissesDokument(t, 360, 200)
	hinzu(t, ref, d.PfeilAnsicht(o))
	ist, err := Schattenbild(d, o)
	if err != nil {
		t.Fatal(err)
	}
	soll, err := Schattenbild(ref, d.PfeilAnsicht(o))
	if err != nil {
		t.Fatal(err)
	}
	if ist == nil || soll == nil || ist.Rect != soll.Rect {
		t.Fatalf("Schattenbilder %v und %v", rechteckVon(ist), rechteckVon(soll))
	}
	ab := 0
	for i := range ist.Pix {
		if ist.Pix[i] != soll.Pix[i] {
			ab++
		}
	}
	if ab != 0 {
		t.Errorf("%d Bytes weichen vom Schatten des Pfeils in der Ansicht ab", ab)
	}
}

func rechteckVon(b *image.NRGBA) image.Rectangle {
	if b == nil {
		return image.Rectangle{}
	}
	return b.Rect
}
