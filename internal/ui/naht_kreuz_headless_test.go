// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

// F-751: Gegenstück zu TestKreuzendeNaehteMitZuschnitt im Renderer. Der Editor zeichnet die Beschriftungen über einer
// Spalten- und einer Zeilennaht mit Zuschnitt so, wie sie ohne Stauchen an derselben Stelle des Originals stünden:
// außerhalb der Kantenbänder Pixel für Pixel gleich (Toleranz 2 Stufen für llvmpipe), auch mit Deckkraft unter 100 %
// und für den runden Kasten (F-749, ADR-0023 Nachträge 13 bis 17). Pfeile verbinden seit Nachtrag 25 ihre Enden
// (TestEditorPfeilUeberNahtVerbindetEnden).
func TestEditorKreuzendeNaehteMitZuschnitt(t *testing.T) {
	sp := document.Pt(330, 170)
	schwarz := color.NRGBA{A: 255}
	gruen := color.NRGBA{G: 160, A: 255}
	blau := color.NRGBA{R: 30, G: 90, B: 100, A: 255}
	text := "WWW Geheimnis 1234567 WWW\nzweite Zeile mit Text MMMM\ndritte Zeile gjpqy XXXXXX\nvierte"
	objekte := map[string]document.Objekt{
		"Text":        document.Text{Ort: document.Pt(30, 60), Inhalt: text, Schriftgrad: 30, Farbe: schwarz},
		"TextDeck":    document.Text{Ort: document.Pt(30, 60), Inhalt: text, Schriftgrad: 30, Farbe: schwarz, Ebene: document.Ebene{Transparenz: 40}},
		"Nummer":      document.Nummer{Mitte: document.Pt(170, 150), Wert: 7, Radius: 70, Farbe: gruen},
		"NummerDeck":  document.Nummer{Mitte: document.Pt(170, 150), Wert: 7, Radius: 70, Farbe: gruen, Ebene: document.Ebene{Transparenz: 40}},
		"Sprechblase": document.Text{Ort: document.Pt(40, 40), Inhalt: "Hi", Schriftgrad: 40, Farbe: schwarz, Hintergrund: blau, Spitze: &sp},
		"Lupe": document.Lupe{Quelle: document.R(document.Pt(30, 30), document.Pt(60, 60)),
			Ziel: document.R(document.Pt(280, 110), document.Pt(340, 170)), Strich: document.Strich{Farbe: gruen, Breite: 3}},
		"Kasten": document.Kasten{Bereich: document.R(document.Pt(40, 30), document.Pt(260, 170)), Eckradius: 40,
			Strich: document.Strich{Farbe: gruen, Breite: 6}, Fuellung: blau},
	}
	zus := image.Rect(10, 14, 390, 190)
	sx0, sx1, sy0, sy1 := 150, 190, 80, 110
	for name, o := range objekte {
		d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 400, 200)))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := d.Hinzufuegen(o); err != nil {
			t.Fatal(err)
		}
		e := &editor{s: canvas.NeueSitzung(d), thema: editorThema()}
		voll := headlessBild(t, image.Pt(400, 200), func(gtx layout.Context) { e.zeichneObjekte(gtx) })
		if err := d.SetzeAnsicht(zus, []document.Streifen{{Von: sx0, Bis: sx1}, {Zeilen: true, Von: sy0, Bis: sy1}}); err != nil {
			t.Fatal(err)
		}
		g := headlessBild(t, d.Groesse(), func(gtx layout.Context) { e.zeichneObjekte(gtx) })
		band := int(document.KantenBandHalb) + 4
		ab, tinte := 0, 0
		for oy := zus.Min.Y; oy < zus.Max.Y; oy++ {
			if oy >= sy0-band && oy < sy1+band {
				continue
			}
			for ox := zus.Min.X; ox < zus.Max.X; ox++ {
				if ox >= sx0-band && ox < sx1+band {
					continue
				}
				ax, ay := ox-zus.Min.X, oy-zus.Min.Y
				if ox >= sx1 {
					ax -= sx1 - sx0
				}
				if oy >= sy1 {
					ay -= sy1 - sy0
				}
				v := voll.RGBAAt(ox, oy)
				if !rgbaNah(g.RGBAAt(ax, ay), v) {
					ab++
				}
				if v.A > 0 {
					tinte++
				}
			}
		}
		if tinte == 0 {
			t.Errorf("%s: keine Tinte im Vergleich, der Test prüft nichts", name)
		}
		if ab != 0 {
			t.Errorf("%s: %d Pixel weichen vom ungestauchten Bild ab (Tinte im Vergleich %d)", name, ab, tinte)
		}
	}
}

// F-1742 (ADR-0023 Nachtrag 25): Über einer Spalten- und einer Zeilennaht mit Zuschnitt zeichnet der Editor einen Pfeil
// so, wie Dokument.PfeilAnsicht ihn in der Ansicht hinlegt: gleich einem ungestauchten Bild der Ansichtsgröße mit dem
// Pfeil in Ansichtskoordinaten, Pixel für Pixel und ohne ausgelassenes Kantenband (der Editor zeichnet hier nur
// Objekte). Auch mit Deckkraft unter 100 %, mit Spitze im Streifen und gebogen.
func TestEditorPfeilUeberNahtVerbindetEnden(t *testing.T) {
	gruen := color.NRGBA{G: 160, A: 255}
	gebogen := document.GeraderPfeil(document.Pt(20, 150), document.Pt(380, 150), document.Strich{Farbe: gruen, Breite: 8})
	gebogen = gebogen.MitGriff(gebogen.Griff().Plus(document.Pt(0, -90)))
	deck := document.GeraderPfeil(document.Pt(20, 30), document.Pt(380, 180), document.Strich{Farbe: gruen, Breite: 12})
	deck.Ebene = document.Ebene{Transparenz: 40}
	for name, pf := range map[string]document.Pfeil{
		"Pfeil":       document.GeraderPfeil(document.Pt(20, 30), document.Pt(380, 180), document.Strich{Farbe: gruen, Breite: 12}),
		"PfeilDeck":   deck,
		"PfeilSpitze": document.GeraderPfeil(document.Pt(20, 160), document.Pt(170, 170), document.Strich{Farbe: gruen, Breite: 16}),
		"Gebogen":     gebogen,
	} {
		d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 400, 200)))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := d.Hinzufuegen(pf); err != nil {
			t.Fatal(err)
		}
		if err := d.SetzeAnsicht(image.Rect(10, 14, 390, 190), []document.Streifen{{Von: 150, Bis: 190}, {Zeilen: true, Von: 80, Bis: 110}}); err != nil {
			t.Fatal(err)
		}
		e := &editor{s: canvas.NeueSitzung(d), thema: editorThema()}
		g := headlessBild(t, d.Groesse(), func(gtx layout.Context) { e.zeichneObjekte(gtx) })
		ref, err := document.Neu(image.NewNRGBA(image.Rectangle{Max: d.Groesse()}))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ref.Hinzufuegen(d.PfeilAnsicht(pf)); err != nil {
			t.Fatal(err)
		}
		er := &editor{s: canvas.NeueSitzung(ref), thema: editorThema()}
		soll := headlessBild(t, ref.Groesse(), func(gtx layout.Context) { er.zeichneObjekte(gtx) })
		ab, tinte := 0, 0
		for y := 0; y < d.Groesse().Y; y++ {
			for x := 0; x < d.Groesse().X; x++ {
				v := soll.RGBAAt(x, y)
				if !rgbaNah(g.RGBAAt(x, y), v) {
					ab++
				}
				if v.A > 0 {
					tinte++
				}
			}
		}
		if tinte == 0 {
			t.Errorf("%s: keine Tinte, der Test prüft nichts", name)
		}
		if ab != 0 {
			t.Errorf("%s: %d Pixel weichen vom Pfeil in der Ansicht ab (Tinte %d)", name, ab, tinte)
		}
	}
}

// Verify 85a9d74f W-2: Der Editor zeichnet den Bogengriff eines Pfeils über der Naht auf der gezeichneten Kurve
// (canvas.GriffeIn), nicht an der abgebildeten Mitte des Originals. Bild 40×30, Spalten 10 bis 20 gestaucht: Pfeil im
// Original (2,15)→(38,25), in der Ansicht (2,15)→(28,25); die Mitte der Kurve liegt in der Ansicht bei (15,20), die
// Mitte im Original (20,20) fiele auf die Naht bei x = 10.
func TestEditorBogengriffUeberNahtAufDerKurve(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	d := l.e.s.D
	pf := document.GeraderPfeil(document.Pt(2, 15), document.Pt(38, 25), document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 1})
	id, err := d.Hinzufuegen(pf)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeStreifen([]document.Streifen{{Von: 10, Bis: 20}}); err != nil {
		t.Fatal(err)
	}
	l.e.s.SetzeZoom(1000) // 10 Fensterpixel je Bildpixel: die beiden Orte liegen 50 px auseinander
	l.e.s.WaehleEbene(id)
	l.setle()
	b := headlessBild(t, image.Pt(1200, 800), func(gtx layout.Context) { l.e.zeichneAuswahl(gtx) })
	griffpixel := func(ansicht document.Punkt) int {
		f := l.e.s.Abb.ZuFenster(ansicht)
		r := image.Rect(int(f.X)-6, int(f.Y)-6, int(f.X)+7, int(f.Y)+7).Intersect(b.Rect)
		return zaehleFarbe(b.SubImage(r).(*image.RGBA), farbeText)
	}
	if n := griffpixel(document.Pt(15, 20)); n == 0 {
		t.Errorf("kein Griff auf der gezeichneten Mitte (15,20)")
	}
	if n := griffpixel(document.Pt(10, 20)); n != 0 {
		t.Errorf("%d Griffpixel an der abgebildeten Mitte des Originals (10,20), Soll 0", n)
	}
}

// Kritik 11.12. abends K-2: Der Auswahlrahmen eines gebogenen Pfeils mit einem Ende im Streifen umschließt den Pfeil in
// der Ansicht: auswahlRechtecke(d, o) rechnet ihn zurück ins Original, die Abbildung der Ecken trifft ihn genau.
func TestAuswahlrahmenPfeilUeberNahtInDerAnsicht(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 400, 200)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeStreifen([]document.Streifen{{Von: 150, Bis: 250}}); err != nil {
		t.Fatal(err)
	}
	pf := document.GeraderPfeil(document.Pt(100, 150), document.Pt(200, 150), document.Strich{Breite: 4})
	pf = pf.MitGriff(pf.Griff().Plus(document.Pt(0, -80)))
	rs := auswahlRechtecke(d, pf)
	if len(rs) != 1 {
		t.Fatalf("%d Rechtecke", len(rs))
	}
	soll := d.PfeilAnsicht(pf).Grenzen()
	if lo, hi := d.ZuAnsicht(rs[0].Min), d.ZuAnsicht(rs[0].Max); lo.Minus(soll.Min).Laenge() > 1e-9 || hi.Minus(soll.Max).Laenge() > 1e-9 {
		t.Errorf("Rahmen in der Ansicht %v–%v, Soll %v–%v", lo, hi, soll.Min, soll.Max)
	}
	if ohne := auswahlRechtecke(nil, pf); ohne[0] != pf.Grenzen() {
		t.Errorf("ohne Dokument %v, Soll die Grenzen im Original %v", ohne[0], pf.Grenzen())
	}
}
