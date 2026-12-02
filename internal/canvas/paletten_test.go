// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Eingebaute Paletten: je acht verschiedene, deckende Farben, eindeutige Schlüssel; Standard beginnt mit den bisherigen
// eingebauten Farbfeldern (ADR-0021 Nachtrag 29 Punkt 3).
func TestEingebautePaletten(t *testing.T) {
	var schluessel []string
	for _, p := range EingebautePaletten {
		if slices.Contains(schluessel, p.Schluessel) || p.Schluessel == PaletteBild {
			t.Errorf("Schlüssel %q doppelt oder dynamisch", p.Schluessel)
		}
		schluessel = append(schluessel, p.Schluessel)
		if len(p.Farben) != 8 {
			t.Errorf("%s: %d Farben", p.Schluessel, len(p.Farben))
		}
		for i, c := range p.Farben {
			if c.A != 0xFF || slices.Index(p.Farben, c) != i {
				t.Errorf("%s: Farbe %d %v durchsichtig oder doppelt", p.Schluessel, i, c)
			}
		}
	}
	if st, ok := EingebautePaletteVon(PaletteStandard); !ok || !slices.Equal(st.Farben[:7], StandardFarbfelder) {
		t.Errorf("Standard %v", st.Farben)
	}
	if _, ok := EingebautePaletteVon(PaletteBild); ok {
		t.Error("„Aus dem Bild“ als feste Palette")
	}
}

func flaeche(img *image.NRGBA, r image.Rectangle, c color.NRGBA) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
}

// BildFarben: nach Häufigkeit, nahe Farben zusammengefasst, seltene und durchsichtige Pixel zählen nicht, nur der
// Bereich zählt.
func TestBildFarben(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 400, 100))
	rot, blau, weiss := hex(200, 30, 30), hex(20, 40, 200), hex(250, 250, 250)
	flaeche(img, image.Rect(0, 0, 200, 100), rot)               // 50 %
	flaeche(img, image.Rect(200, 0, 300, 100), blau)            // 25 %
	flaeche(img, image.Rect(300, 0, 380, 100), weiss)           // 20 %
	flaeche(img, image.Rect(300, 0, 320, 20), hex(205, 35, 30)) // nah an Rot, 1 %, eigener Eimer: fällt mit Rot zusammen
	img.SetNRGBA(0, 0, hex(0, 255, 0))                          // ein Pixel Grün: Rauschen
	// 380–400 bleibt durchsichtig
	f := BildFarben(img, img.Rect)
	if len(f) != 3 || farbAbstand(f[0], rot) > 4 || farbAbstand(f[1], blau) > 4 || farbAbstand(f[2], weiss) > 4 {
		t.Errorf("Farben %v", f)
	}
	if f := BildFarben(img, image.Rect(200, 0, 300, 100)); len(f) != 1 || f[0] != blau {
		t.Errorf("nur Blau: %v", f)
	}
	if f := BildFarben(img, image.Rect(500, 0, 600, 10)); f != nil {
		t.Errorf("außerhalb: %v", f)
	}
	// Große Bilder werden in einem Raster gelesen; das Ergebnis bleibt dasselbe.
	gross := image.NewNRGBA(image.Rect(0, 0, 2000, 1000))
	flaeche(gross, image.Rect(0, 0, 1000, 1000), rot)
	flaeche(gross, image.Rect(1000, 0, 2000, 1000), blau)
	if f := BildFarben(gross, gross.Rect); len(f) != 2 {
		t.Errorf("groß: %v", f)
	}
}

// Höchstens acht Farben, auch bei vielen verschiedenen.
func TestBildFarbenGrenze(t *testing.T) {
	farben := []color.NRGBA{hex(0, 0, 0), hex(255, 0, 0), hex(0, 255, 0), hex(0, 0, 255), hex(255, 255, 0),
		hex(255, 0, 255), hex(0, 255, 255), hex(255, 255, 255), hex(128, 0, 0), hex(0, 128, 0), hex(0, 0, 128),
		hex(128, 128, 128)} // weit auseinander: keine fällt mit einer anderen zusammen
	img := image.NewNRGBA(image.Rect(0, 0, 10*len(farben), 10))
	for i, c := range farben {
		flaeche(img, image.Rect(i*10, 0, i*10+10, 10), c)
	}
	if f := BildFarben(img, img.Rect); len(f) != BildFarbenGrenze {
		t.Errorf("%d Farben", len(f))
	}
}

// Die Sitzung rechnet einmal je Stand und nimmt nur die Ansicht (Zuschnitt).
func TestSitzungBildFarbenUndSichtbare(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 200, 100))
	flaeche(img, image.Rect(0, 0, 100, 100), hex(10, 10, 10))
	flaeche(img, image.Rect(100, 0, 200, 100), hex(240, 240, 240))
	d, err := document.Neu(img)
	if err != nil {
		t.Fatal(err)
	}
	s := NeueSitzung(d)
	s.SetzeFenster(image.Pt(300, 200))
	if f := s.BildFarben(); len(f) != 2 {
		t.Fatalf("Farben %v", f)
	}
	if err := d.SetzeZuschnitt(image.Rect(0, 0, 100, 100)); err != nil {
		t.Fatal(err)
	}
	if f := s.BildFarben(); len(f) != 1 || f[0] != hex(10, 10, 10) {
		t.Errorf("nach Zuschnitt %v", f)
	}
	// Dunkler Grund: helle Gegenfarbe; ein gewähltes Objekt auf der hellen Hälfte: dunklere.
	sf := s.SichtbareFarben()
	if len(sf) != 3 || HSVAus(sf[0]).V != 1 || sf[1] != Weiss || sf[2] != hex(0, 0, 0) {
		t.Errorf("sichtbar auf dunkel: %v", sf)
	}
	if err := d.SetzeZuschnitt(image.Rect(0, 0, 200, 100)); err != nil {
		t.Fatal(err)
	}
	id, err := d.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(140, 30), document.Pt(170, 60)),
		Strich: document.Strich{Farbe: hex(1, 2, 3), Breite: 2}})
	if err != nil {
		t.Fatal(err)
	}
	s.Auswahl = 0
	if v := HSVAus(s.SichtbareFarben()[0]).V; v != 1 { // Mittel der ganzen Ansicht: dunkel genug für helle Gegenfarbe
		t.Errorf("ohne Auswahl: Hellwert %v", v)
	}
	s.Auswahl = id // gleicher Stand, andere Auswahl: neu gerechnet (Merker je Auswahl)
	if v := HSVAus(s.SichtbareFarben()[0]).V; v >= 1 {
		t.Errorf("auf hellem Grund unter dem Objekt: Hellwert %v", v)
	}
}

func TestGegenfarbe(t *testing.T) {
	if g := HSVAus(Gegenfarbe(hex(200, 30, 30))); g.H < 170 || g.H > 190 || g.S != 1 {
		t.Errorf("zu Rot: %+v", g)
	}
	if g := HSVAus(Gegenfarbe(hex(128, 128, 128))); g.H < 315 || g.H > 325 {
		t.Errorf("zu Grau: %+v", g)
	}
	if HSVAus(Gegenfarbe(hex(20, 20, 20))).V != 1 || HSVAus(Gegenfarbe(hex(240, 240, 240))).V >= 1 {
		t.Error("Hellwert nicht gegen den Grund")
	}
}

// Kritik #317 K-7: Gestauchte Streifen zählen weder für „Aus dem Bild“ noch für „Gut sichtbar hier“.
func TestBildFarbenOhneStreifen(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 300, 100))
	flaeche(img, image.Rect(0, 0, 200, 100), hex(200, 30, 30))   // Rot, zwei Drittel
	flaeche(img, image.Rect(200, 0, 300, 100), hex(20, 40, 200)) // Blau
	d, err := document.Neu(img)
	if err != nil {
		t.Fatal(err)
	}
	s := NeueSitzung(d)
	s.SetzeFenster(image.Pt(400, 200))
	if f := s.BildFarben(); len(f) != 2 {
		t.Fatalf("vorher %v", f)
	}
	if err := d.SetzeStreifen([]document.Streifen{{Von: 20, Bis: 180}}); err != nil {
		t.Fatal(err)
	}
	f := s.BildFarben()
	if len(f) != 2 || f[0] != hex(20, 40, 200) {
		t.Errorf("mit Streifen: %v, Blau soll vorn stehen", f)
	}
	// Nur noch ein schmaler roter Rest neben viel Blau: Mittel bläulich, Gegenfarbe gelbgrün um 78° (mit dem
	// gestauchten Rot im Mittel läge sie um 150°).
	if h := HSVAus(s.SichtbareFarben()[0]).H; h < 60 || h > 100 {
		t.Errorf("Gegenfarbe mit Streifen: Farbton %v", h)
	}
}
