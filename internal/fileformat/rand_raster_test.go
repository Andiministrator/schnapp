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

// ADR-0021 Nachtrag 31 Punkt 6: Der SVG-Export zeigt den Rand wie der Renderer — Pfeil mit Köpfen (voll, gestrichelt,
// gepunktet), Linie, Freihand (voll, gestrichelt), Text mit und ohne Füllung, Sprechblase, Nummer; halbdurchsichtig
// deckt er einmal. Gerastert mit rsvg-convert; Schrift (Glyphen, Ziffern) ist ausgenommen, sie setzt rsvg mit anderen
// Schriften. Vor dem Umbau auf einen Linienstrich je Schaft wichen 677 Farbwerte um bis zu 156 Stufen ab (gezackte
// Außenkante gebogener Pfeile).
func TestExportRandWieRenderer(t *testing.T) {
	rsvg, err := exec.LookPath("rsvg-convert")
	if err != nil {
		t.Skip("rsvg-convert nicht installiert")
	}
	const w, h = 420, 300
	b := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range b.Pix {
		b.Pix[i] = 255
	}
	d, err := document.Neu(b)
	if err != nil {
		t.Fatal(err)
	}
	gelb := color.NRGBA{R: 240, G: 200, A: 255}
	rand := document.Rand{Farbe: color.NRGBA{B: 200, G: 40, A: 255}}
	halb := document.Rand{Farbe: color.NRGBA{R: 20, G: 140, A: 128}, Breite: 4}
	st := document.Strich{Farbe: gelb, Breite: 6}
	mitArt := func(a document.Strichart) document.Strich { s := st; s.Art = a; return s }
	pf := document.Pfeil{A: document.Pt(20, 60), B: document.Pt(180, 20), K: document.Pt(40, 10), Strich: st, Rand: rand}.
		MitKoepfen(document.KopfPunkt, document.KopfDreieck)
	gestr := document.Pfeil{A: document.Pt(210, 20), B: document.Pt(400, 60), K: document.Pt(305, 40),
		Strich: mitArt(document.StrichGestrichelt), Rand: halb}.MitKoepfen(document.KopfKeine, document.KopfKerbe)
	gepunktet := document.Pfeil{A: document.Pt(20, 100), B: document.Pt(190, 100), K: document.Pt(105, 100),
		Strich: mitArt(document.StrichGepunktet), Rand: rand}
	linie := document.Pfeil{A: document.Pt(210, 90), B: document.Pt(400, 110), K: document.Pt(305, 130), Strich: st,
		Rand: halb}.MitKoepfen(document.KopfKeine, document.KopfKeine)
	fh := document.NeuerFreihand([]document.Punkt{document.Pt(20, 150), document.Pt(80, 190), document.Pt(130, 140),
		document.Pt(190, 185)}, st)
	fh.Rand = halb
	fh2 := document.NeuerFreihand([]document.Punkt{document.Pt(210, 150), document.Pt(300, 190), document.Pt(400, 150)},
		mitArt(document.StrichGestrichelt))
	fh2.Rand = rand
	voll := document.Text{Ort: document.Pt(20, 225), Inhalt: "Rand", Schriftgrad: 20, Farbe: color.NRGBA{A: 255},
		Hintergrund: color.NRGBA{R: 255, G: 255, B: 200, A: 255}, Rand: rand}
	leer := voll
	leer.Ort, leer.Hintergrund, leer.Rand = document.Pt(110, 225), color.NRGBA{}, halb
	spitze := document.Pt(230, 290)
	blase := voll
	blase.Ort, blase.Spitze, blase.Rand = document.Pt(200, 220), &spitze, halb
	nr := document.Nummer{Mitte: document.Pt(380, 250), Wert: 4, Radius: 18, Farbe: color.NRGBA{R: 200, A: 255}, Rand: rand}
	for _, o := range []document.Objekt{pf, gestr, gepunktet, linie, fh, fh2, voll, leer, blase, nr} {
		fuege(t, d, o)
	}
	soll, err := render.Bild(d)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	sp, pp := filepath.Join(dir, "e.svg"), filepath.Join(dir, "e.png")
	if err := os.WriteFile(sp, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(rsvg, "-o", pp, sp).CombinedOutput(); err != nil {
		t.Fatalf("rsvg-convert: %v %s", err, out)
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
	// Schrift ausgenommen: das Innere der Schilder (1 px eingerückt) und der Kreis der Nummer.
	var aus []document.Rechteck
	for _, tx := range []document.Text{voll, leer, blase} {
		g := tx.Grenzen()
		aus = append(aus, document.Rechteck{Min: g.Min.Plus(document.Pt(1.5, 1.5)), Max: g.Max.Minus(document.Pt(1.5, 1.5))})
	}
	schlimmst, zahl, gefaerbt := 0, 0, 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			p := document.Pt(float64(x)+0.5, float64(y)+0.5)
			if p.Minus(nr.Mitte).Laenge() < nr.Radius-1 {
				continue
			}
			innen := false
			for _, r := range aus {
				innen = innen || r.Enthaelt(p)
			}
			if innen {
				continue
			}
			r1, g1, b1, _ := ist.At(x, y).RGBA()
			c := soll.NRGBAAt(x, y)
			if c != (color.NRGBA{255, 255, 255, 255}) {
				gefaerbt++
			}
			for _, dd := range []int{int(r1>>8) - int(c.R), int(g1>>8) - int(c.G), int(b1>>8) - int(c.B)} {
				dd = max(dd, -dd)
				schlimmst = max(schlimmst, dd)
				if dd > 24 {
					zahl++
					if zahl <= 12 {
						t.Logf("bei %d,%d: Export %d %d %d, Renderer %v", x, y, r1>>8, g1>>8, b1>>8, c)
					}
				}
			}
		}
	}
	t.Logf("%d gefärbte Pixel, %d Farbwerte über 24 Stufen, schlimmste Abweichung %d", gefaerbt, zahl, schlimmst)
	// Einzelne Kantenpixel weichen ab, wo sich Teile des Rands tangential berühren (Kappe am Ende eines Strichs gegen
	// dessen Seite, Ecken eines gewachsenen Kopfs): Der Renderer addiert dort die Kantenglättung beider Teile, wie bei
	// gefalteten Gelenken des Strichs selbst (ADR-0021 Nachtrag 31, bewusste Grenze). Ein versetzter oder fehlender
	// Rand wiche über ganze Kanten und um mehr als 64 Stufen ab.
	if gefaerbt < 5000 || zahl > gefaerbt/250 || schlimmst > 64 {
		t.Errorf("%d gefärbte Pixel, %d Farbwerte über 24 Stufen verschieden, schlimmster %d", gefaerbt, zahl, schlimmst)
	}
}
