// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/render"
)

// drehBeispiele liefert je drehbarer Art ein Objekt in der Zelle ab (x, y), gedreht um w Grad: eckiger Kasten mit
// Füllung (Ebene zu 60 % deckend: die Deckkraft gilt einmal, nicht außen und innen), runder gestrichelter Kasten,
// Ellipse gepunktet mit Füllung, Text mit Schild und Rand, eckige Sprechblase, runde Sprechblase, Gedankenblase ohne
// Füllung, Nummer mit Rand, Stempel mit Plakette, Textfeld ohne Füllung mit Unterstrich.
func drehBeispiele(x, y, w float64) []document.Objekt {
	p := func(dx, dy float64) document.Punkt { return document.Pt(x+dx, y+dy) }
	rot := document.Strich{Farbe: color.NRGBA{R: 210, G: 30, B: 30, A: 255}, Breite: 5}
	gestr := rot
	gestr.Art = document.StrichGestrichelt
	punkte := document.Strich{Farbe: color.NRGBA{B: 180, A: 255}, Breite: 4, Art: document.StrichGepunktet}
	gelb := color.NRGBA{R: 255, G: 230, B: 120, A: 255}
	schwarz := color.NRGBA{A: 255}
	sp1, sp2, sp3 := p(470, 150), p(640, 150), p(760, 160)
	return []document.Objekt{
		document.Kasten{Ebene: document.Ebene{}.MitDeckkraft(60), Bereich: document.R(p(20, 40), p(120, 100)),
			Strich: rot, Fuellung: gelb, Drehung: w},
		document.Kasten{Bereich: document.R(p(150, 35), p(250, 105)), Strich: gestr, Eckradius: 14, Drehung: w},
		document.Kasten{Bereich: document.R(p(270, 40), p(380, 100)), Strich: punkte, Fuellung: gelb,
			Form: document.FormEllipse, Drehung: w},
		document.Text{Ort: p(400, 50), Inhalt: "Abc", Schriftgrad: 22, Farbe: schwarz, Hintergrund: gelb,
			Rand: document.Rand{Farbe: color.NRGBA{G: 120, B: 200, A: 255}}, Drehung: w},
		document.Text{Ort: p(410, 10), Inhalt: "Hi", Schriftgrad: 16, Farbe: schwarz, Hintergrund: gelb, Spitze: &sp1,
			Drehung: w},
		document.Text{Ort: p(560, 40), Inhalt: "Ok", Schriftgrad: 18, Farbe: schwarz, Hintergrund: gelb, Spitze: &sp2,
			Blasenform: document.BlaseEllipse, Drehung: w},
		document.Text{Ort: p(690, 40), Inhalt: "Hm", Schriftgrad: 18, Farbe: schwarz, Spitze: &sp3,
			Blasenform: document.BlaseWolke, Drehung: w},
		document.Nummer{Mitte: p(860, 70), Wert: 12, Radius: 22, Farbe: color.NRGBA{R: 200, A: 255},
			Rand: document.Rand{Farbe: schwarz, Breite: 3}, Drehung: w},
		document.Stempel{Name: "check", Bereich: document.R(p(910, 30), p(990, 110)), Farbe: color.NRGBA{R: 255, G: 255, B: 255, A: 255},
			Grund: color.NRGBA{G: 150, A: 255}, Drehung: w},
		document.Text{Ort: p(1010, 40), Inhalt: "ab cd ef", Schriftgrad: 16, Farbe: schwarz, BreiteGrenze: 50,
			Unterstrichen: true, Drehung: w},
	}
}

// ADR-0062 Punkt 7 (a): Das Export-SVG (gerastert mit rsvg-convert) und der Renderer zeigen jede drehbare Art bei 0°,
// 30° und 90° gleich — Füllung, Strich und Strichart, Schild, Körper, Dreieck und Kreise der Blasen, Rand, Plakette und
// Zeichen des Stempels —, auch über Nähten (je Kachel bzw. je Bereich beschnitten). Ausgenommen sind die Glyphen (rsvg
// setzt Schrift mit eigener Rasterung): die Zeilen und der Kreis der Nummer. Mit SCHNAPP_DREHUNG_BILDER=ORDNER legt der
// Test beide Bilder dort ab.
func TestExportDrehungWieRenderer(t *testing.T) {
	rsvg, err := exec.LookPath("rsvg-convert")
	if err != nil {
		t.Skip("rsvg-convert nicht installiert")
	}
	for _, mitNaht := range []bool{false, true} {
		vergleicheDrehungExport(t, rsvg, mitNaht)
	}
}

func vergleicheDrehungExport(t *testing.T, rsvg string, mitNaht bool) {
	const w0, h0 = 1100, 540
	b := image.NewNRGBA(image.Rect(0, 0, w0, h0))
	for i := range b.Pix {
		b.Pix[i] = 255
	}
	d, err := document.Neu(b)
	if err != nil {
		t.Fatal(err)
	}
	var alle []document.Objekt
	for i, wi := range []float64{0, 30, 90} {
		alle = append(alle, drehBeispiele(0, float64(i)*180, wi)...)
	}
	fuege(t, d, alle...)
	name := "e"
	if mitNaht { // Spaltenstreifen durch Kasten und Text, Zeilenstreifen durch die mittlere Reihe
		name = "n"
		if err := d.SetzeAnsicht(image.Rect(0, 0, w0, h0), []document.Streifen{{Von: 75, Bis: 85},
			{Von: 420, Bis: 432}, {Zeilen: true, Von: 250, Bis: 262}}); err != nil {
			t.Fatal(err)
		}
	}
	soll, err := render.Bild(d)
	if err != nil {
		t.Fatal(err)
	}
	w, h := soll.Rect.Dx(), soll.Rect.Dy()
	var buf bytes.Buffer
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if o := os.Getenv("SCHNAPP_DREHUNG_BILDER"); o != "" {
		dir = o
	}
	sp, pp := filepath.Join(dir, name+".svg"), filepath.Join(dir, name+".png")
	if err := os.WriteFile(sp, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(rsvg, "-o", pp, sp).CombinedOutput(); err != nil {
		t.Fatalf("rsvg-convert: %v %s", err, out)
	}
	if o := os.Getenv("SCHNAPP_DREHUNG_BILDER"); o != "" {
		var pb bytes.Buffer
		_ = png.Encode(&pb, soll)
		_ = os.WriteFile(filepath.Join(o, name+"-r.png"), pb.Bytes(), 0o600)
	}
	f, err := os.Open(pp)
	if err != nil {
		t.Fatal(err)
	}
	ist, err := png.Decode(f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	// Glyphen ausgenommen: je Zeile im ungedrehten Rahmen geprüft, bei der Nummer der Kreis 1 px eingerückt.
	type aus struct {
		dr document.Drehung
		r  document.Rechteck
		n  *document.Nummer
	}
	var ausnahmen []aus
	for _, o := range alle {
		switch v := o.(type) {
		case document.Text: // je Zeile Ober- bis Unterlänge über den Vorschub, 2 px weiter
			// rsvg setzt die Glyphen mit der Ersatzschrift von fontconfig (Go fehlt meist): auf Ubuntu DejaVu Sans,
			// rund ein Viertel breiter als Go (F-1489). Deshalb je Seite ein Viertel des Vorschubs mehr.
			for _, z := range v.Zeilen() {
				mehr := 0.25*z.Vorschub + 2
				ausnahmen = append(ausnahmen, aus{dr: document.DrehungVon(v), r: document.Rechteck{
					Min: document.Pt(z.X-mehr, z.Grundlinie-1.1*v.Schriftgrad),
					Max: document.Pt(z.X+z.Vorschub+mehr, z.Grundlinie+0.35*v.Schriftgrad)}})
			}
		case document.Nummer:
			n := v
			ausnahmen = append(ausnahmen, aus{n: &n})
		}
	}
	schlimmst, zahl, gefaerbt := 0, 0, 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			p := d.ZuOriginal(document.Pt(float64(x)+0.5, float64(y)+0.5))
			// Das Band der Kante um jede Naht (document.KantenBandHalb) mischen Renderer und rsvg verschieden, auch für
			// ungedrehte Objekte; verglichen wird außerhalb, wo gedrehte Teile je Bereich abgeschnitten anliegen.
			weg := mitNaht && (abs(x-75) <= document.KantenBandHalb+1 || abs(x-410) <= document.KantenBandHalb+1 ||
				abs(y-250) <= document.KantenBandHalb+1)
			for _, a := range ausnahmen {
				if a.n != nil {
					weg = weg || p.Minus(a.n.Mitte).Laenge() < a.n.Radius-1
					continue
				}
				weg = weg || a.r.Enthaelt(a.dr.Lokal(p))
			}
			if weg {
				continue
			}
			// Beide über Weiß gemischt: Spalt und Kante der Naht sind durchsichtig bzw. halbdurchsichtig.
			r1, g1, b1, a1 := ist.At(x, y).RGBA()
			r1, g1, b1 = (r1+0xffff-a1)>>8, (g1+0xffff-a1)>>8, (b1+0xffff-a1)>>8
			c := soll.NRGBAAt(x, y)
			weiss := func(v uint8) int { return (int(v)*int(c.A) + 255*(255-int(c.A)) + 127) / 255 }
			if c != (color.NRGBA{255, 255, 255, 255}) {
				gefaerbt++
			}
			for _, dd := range []int{int(r1) - weiss(c.R), int(g1) - weiss(c.G), int(b1) - weiss(c.B)} {
				dd = max(dd, -dd)
				schlimmst = max(schlimmst, dd)
				if dd > 24 {
					zahl++
					if zahl <= 12 {
						t.Logf("%s bei %d,%d: Export %d %d %d, Renderer %v", name, x, y, r1, g1, b1, c)
					}
				}
			}
		}
	}
	t.Logf("%s: %d gefärbte Pixel, %d Farbwerte über 24 Stufen, schlimmste Abweichung %d", name, gefaerbt, zahl, schlimmst)
	// Wie beim Rand (TestExportRandWieRenderer): einzelne Kantenpixel, wo Teile sich tangential berühren; ein
	// mitgedrehter Fehler (falsche Mitte, falsche Richtung, ungedrehte Teile) wiche über ganze Flächen ab.
	if gefaerbt < 30000 || zahl > gefaerbt/250 || schlimmst > 64 {
		t.Errorf("%s: %d gefärbte Pixel, %d Farbwerte über 24 Stufen verschieden, schlimmster %d", name, gefaerbt, zahl,
			schlimmst)
	}
}
