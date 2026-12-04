// SPDX-License-Identifier: GPL-3.0-or-later

package document

// Schwärzen in Form (ADR-0063 Nachtrag 4, Karte #325 Teil b), [S]-Pfad: Überschrieben werden genau die Pixel, deren
// Mitte im Vieleck liegt; nichts außerhalb ändert sich, und nichts außerhalb wirkt in das Ergebnis innen hinein
// (Mittel, Weichzeichnen). Die Prüfung der Maske läuft über VieleckEnthaelt, eine zweite Rechnung neben den Zeilen.

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"testing"
)

// formBild ist ein Testbild w×h mit kleinem Muster (Text-ähnliche Streifen), außen mit Farbwert aussen verschoben.
func formBild(w, h int, aussen uint8, innen func(x, y int) bool) *image.NRGBA {
	b := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			v := uint8(40 + (x*37+y*11)%180)
			c := color.NRGBA{v, 255 - v, uint8((x * y) % 251), 255}
			if innen != nil && !innen(x, y) {
				c = color.NRGBA{aussen, aussen / 2, 255 - aussen, 255}
			}
			b.SetNRGBA(x, y, c)
		}
	}
	return b
}

// dreieck ist ein Lasso mit schräger Kante, Nichtganzzahlen und einer Einkerbung (nicht konvex).
var dreieck = []Punkt{Pt(6.3, 4.2), Pt(52.7, 9.1), Pt(30.4, 20.6), Pt(44.9, 37.8), Pt(9.6, 33.3)}

// drinPixel ist die zweite Rechnung: Mitte des Pixels im Vieleck (Windungszahl, punktweise).
func drinPixel(pts []Punkt, x, y int) bool {
	return VieleckEnthaelt(pts, Pt(float64(x)+0.5, float64(y)+0.5))
}

// Die Zeilen des Vielecks treffen dieselben Pixel wie der punktweise Test, auch bei sich kreuzenden Vielecken.
func TestVieleckZeilenWieEnthaelt(t *testing.T) {
	zg := rand.New(rand.NewPCG(1, 2))
	for n := range 60 {
		pts := make([]Punkt, 3+n%9)
		for i := range pts {
			pts[i] = Pt(zg.Float64()*40-2, zg.Float64()*30-2)
		}
		r := image.Rect(0, 0, 38, 28)
		m := make([]bool, r.Dx()*r.Dy())
		VieleckZeilen(pts, r, func(y, x0, x1 int) {
			if y < r.Min.Y || y >= r.Max.Y || x0 < r.Min.X || x1 > r.Max.X || x0 >= x1 {
				t.Fatalf("Lauf %d [%d,%d) außerhalb %v", y, x0, x1, r)
			}
			for x := x0; x < x1; x++ {
				if m[y*r.Dx()+x] {
					t.Fatalf("Pixel (%d,%d) doppelt", x, y)
				}
				m[y*r.Dx()+x] = true
			}
		})
		for y := range r.Dy() {
			for x := range r.Dx() {
				if m[y*r.Dx()+x] != drinPixel(pts, x, y) {
					t.Fatalf("Vieleck %d %v: Pixel (%d,%d) Zeilen %v, Enthaelt %v", n, pts, x, y, m[y*r.Dx()+x], !m[y*r.Dx()+x])
				}
			}
		}
	}
}

// Das Vieleck der Ellipse enthält jedes Pixel, dessen Mitte in der Ellipse liegt, und reicht höchstens 0,07 px darüber
// hinaus (ADR-0063 Nachtrag 4: nie weniger schwärzen als gewählt).
func TestEllipsenVieleckUmschliesst(t *testing.T) {
	for _, r := range []Rechteck{R(Pt(3.2, 4.7), Pt(61.9, 40.3)), R(Pt(0, 0), Pt(5, 3)), R(Pt(-20, 10), Pt(900, 700))} {
		v := EllipsenVieleck(r)
		if len(v) < 16 || len(v) > MaxFreihandPunkte {
			t.Fatalf("%v: %d Punkte", r, len(v))
		}
		gross := R(r.Min.Minus(Pt(0.07, 0.07)), r.Max.Plus(Pt(0.07, 0.07)))
		pr := VieleckPixel(v).Intersect(image.Rect(-30, 0, 1000, 720))
		for y := pr.Min.Y; y < pr.Max.Y; y += 1 + pr.Dy()/97 {
			for x := pr.Min.X; x < pr.Max.X; x++ {
				p := Pt(float64(x)+0.5, float64(y)+0.5)
				if EllipseEnthaelt(r, p) && !VieleckEnthaelt(v, p) {
					t.Fatalf("%v: Pixel (%d,%d) in der Ellipse, nicht im Vieleck", r, x, y)
				}
				if VieleckEnthaelt(v, p) && !EllipseEnthaelt(gross, p) {
					t.Fatalf("%v: Pixel (%d,%d) im Vieleck, weiter als 0,07 px außerhalb", r, x, y)
				}
			}
		}
	}
	if EllipsenVieleck(R(Pt(1, 1), Pt(1, 5))) != nil {
		t.Error("Ellipse ohne Breite: Vieleck erwartet nil")
	}
}

// formArten sind die Schwärz-Arten, die mit Form geprüft werden.
var formArten = map[string]Schwaerzung{
	"Farbe":  {Farbe: color.NRGBA{A: 255}},
	"Mosaik": {Block: 8, Mosaik: 24},
	"Block":  {Block: 8},
	"Weich":  {Weich: 6},
}

// [S] Nur Pixel mit Mitte in der Form ändern sich; jedes außerhalb bleibt Byte für Byte (nichts Inneres hinaus). Bei
// der Farbe ist jedes Pixel innen schwarz, beim Weichzeichnen ändert sich innen etwas.
func TestSchwaerzenInFormNurInnen(t *testing.T) {
	alt := zufall
	defer func() { zufall = alt }()
	for name, art := range formArten {
		zufall = func(m int) int { return m / 3 }
		d, err := Neu(formBild(64, 48, 0, nil))
		if err != nil {
			t.Fatal(err)
		}
		vorher := d.Original()
		f := dreieck
		art.Form = &f
		if err := d.Schwaerzen(image.Rect(0, 0, 64, 48), art); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		nach := d.Original()
		geaendert := 0
		for y := range 48 {
			for x := range 64 {
				a, b := vorher.NRGBAAt(x, y), nach.NRGBAAt(x, y)
				switch {
				case !drinPixel(dreieck, x, y) && a != b:
					t.Fatalf("%s: Pixel (%d,%d) außerhalb der Form geändert: %v → %v", name, x, y, a, b)
				case drinPixel(dreieck, x, y) && name == "Farbe" && b != (color.NRGBA{A: 255}):
					t.Fatalf("%s: Pixel (%d,%d) in der Form %v, schwarz erwartet", name, x, y, b)
				case a != b:
					geaendert++
				}
			}
		}
		if geaendert < 300 {
			t.Errorf("%s: nur %d Pixel in der Form geändert", name, geaendert)
		}
		d.Rueckgaengig()
		if !bytes.Equal(d.Original().Pix, vorher.Pix) {
			t.Errorf("%s: Rückgängig stellt nicht her", name)
		}
	}
}

// [S] Nichts außerhalb wirkt hinein: Zwei Bilder, die sich nur außerhalb der Form unterscheiden, ergeben in der Form
// dieselben Pixel (Mittel des Mosaiks und der Blöcke, normierte Faltung des Weichzeichnens), auch über einem
// verborgenen Streifen, der die Form teilt.
func TestSchwaerzenInFormOhneAussen(t *testing.T) {
	alt := zufall
	defer func() { zufall = alt }()
	innen := func(x, y int) bool { return drinPixel(dreieck, x, y) }
	for _, streifen := range [][]Streifen{nil, {{Von: 20, Bis: 26}}, {{Von: 20, Bis: 26}, {Zeilen: true, Von: 14, Bis: 17}}} {
		for name, art := range formArten {
			ergebnis := func(aussen uint8) *image.NRGBA {
				zufall = func(m int) int { return m / 3 }
				d, err := Neu(formBild(64, 48, aussen, innen))
				if err != nil {
					t.Fatal(err)
				}
				if streifen != nil {
					if err := d.SetzeStreifen(streifen); err != nil {
						t.Fatal(err)
					}
				}
				f := dreieck
				art.Form = &f
				if err := d.Schwaerzen(image.Rect(0, 0, 64, 48), art); err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				return d.Original()
			}
			a, b := ergebnis(0), ergebnis(250)
			for y := range 48 {
				for x := range 64 {
					if innen(x, y) && a.NRGBAAt(x, y) != b.NRGBAAt(x, y) {
						t.Fatalf("%s, Streifen %v: Pixel (%d,%d) hängt vom Äußeren ab: %v gegen %v", name, streifen, x, y,
							a.NRGBAAt(x, y), b.NRGBAAt(x, y))
					}
				}
			}
		}
	}
}

// [S] Über einer Naht: Das Vieleck der Ansicht, ins Original umgerechnet, trifft in jedem sichtbaren Stück genau die
// Pixel, die man in der Ansicht in der Form sieht; der verborgene Streifen zwischen zwei sichtbaren Teilen der Form
// gehört dazu (wie beim Rechteck, F-1412).
func TestVieleckZuOriginalUeberNaht(t *testing.T) {
	d, err := Neu(formBild(100, 60, 0, nil))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeAnsicht(image.Rect(5, 3, 100, 60), []Streifen{{Von: 40, Bis: 50}, {Zeilen: true, Von: 30, Bis: 34}}); err != nil {
		t.Fatal(err)
	}
	// Nähte in der Ansicht: Spalte 40 − 5 = 35, Zeile 30 − 3 = 27; zwei Ecken liegen genau darauf, und die Kante kommt
	// von der einen Seite und geht zur anderen (FS24).
	ansicht := []Punkt{Pt(10.3, 5.2), Pt(35, 8), Pt(55.1, 12.7), Pt(48.6, 27), Pt(48.6, 40.2), Pt(30, 30), Pt(36, 46.4),
		Pt(12.2, 44.9)}
	orig := d.VieleckZuOriginal(ansicht)
	verborgen := func(x, y int) bool { return x >= 40 && x < 50 || y >= 30 && y < 34 }
	for y := 3; y < 60; y++ {
		for x := 5; x < 100; x++ {
			if verborgen(x, y) {
				continue
			}
			v := d.ZuAnsicht(Pt(float64(x)+0.5, float64(y)+0.5))
			if got, soll := drinPixel(orig, x, y), VieleckEnthaelt(ansicht, v); got != soll {
				t.Fatalf("Pixel (%d,%d): im Original %v, in der Ansicht %v", x, y, got, soll)
			}
		}
	}
	// Verborgene Spalten auf Höhe der Mitte: die Form reicht links und rechts über die Naht, also auch hinein.
	for x := 40; x < 50; x++ {
		if !drinPixel(orig, x, 20) {
			t.Errorf("verborgene Spalte %d auf Zeile 20 nicht in der Form", x)
		}
	}
	// Ohne Nähte ist es die Verschiebung um den Zuschnitt.
	d2, _ := Neu(formBild(100, 60, 0, nil))
	_ = d2.SetzeAnsicht(image.Rect(5, 3, 100, 60), nil)
	for i, p := range d2.VieleckZuOriginal(ansicht) {
		if p != ansicht[i].Plus(Pt(5, 3)) {
			t.Fatalf("Punkt %d: %v", i, p)
		}
	}
}

// Prüfen: Form mit zu wenigen Punkten, ungültigen Koordinaten oder ohne Pixel im Bild wird abgelehnt; Schwaerzen
// rundet die Form auf Hundertstel und lässt die Vorlage unberührt.
func TestSchwaerzenFormPruefen(t *testing.T) {
	d, err := Neu(formBild(64, 48, 0, nil))
	if err != nil {
		t.Fatal(err)
	}
	schwarz := color.NRGBA{A: 255}
	viele := make([]Punkt, MaxFormPunkte+1) // ein gültiges, großes Vieleck, nur zu viele Punkte
	for i := range viele {
		w := 2 * math.Pi * float64(i) / float64(len(viele))
		viele[i] = Pt(32+30*math.Cos(w), 24+20*math.Sin(w))
	}
	for name, f := range map[string][]Punkt{
		"zwei Punkte": {Pt(1, 1), Pt(20, 20)},
		"NaN":         {Pt(1, 1), Pt(math.NaN(), 20), Pt(5, 30)},
		"zu weit":     {Pt(1, 1), Pt(2e6, 20), Pt(5, 30)},
		"zu tief":     {Pt(1, 1), Pt(30, 2e6), Pt(50, 2)},
		"außerhalb":   {Pt(100, 100), Pt(120, 100), Pt(110, 130)},
		"zu viele":    viele,
		"ohne Mitte":  {Pt(1.1, 1.1), Pt(1.4, 1.1), Pt(1.2, 1.4)}, // Rahmen im Bild, aber keine Pixelmitte darin
	} {
		if err := d.Schwaerzen(image.Rect(0, 0, 64, 48), Schwaerzung{Farbe: schwarz, Form: &f}); err == nil {
			t.Errorf("%s: angenommen", name)
		}
	}
	f := []Punkt{Pt(1.004, 1.006), Pt(30.123, 2), Pt(10, 40.5)}
	vorlage := append([]Punkt(nil), f...)
	if err := d.Schwaerzen(image.Rect(0, 0, 64, 48), Schwaerzung{Farbe: schwarz, Form: &f}); err != nil {
		t.Fatal(err)
	}
	liste, _ := d.SchwaerzungenImVerlauf()
	g := *liste[0].Art.Form
	if g[0] != Pt(1, 1.01) || g[1] != Pt(30.12, 2) || f[0] != vorlage[0] {
		t.Errorf("gespeicherte Form %v, Vorlage %v", g, f)
	}
	if r := liste[0].Bereich; r != image.Rect(1, 1, 31, 41) {
		t.Errorf("Bereich %v, erwartet der Rahmen der Form", r)
	}
}

// Ohne Gewicht (winzige Insel bei großem σ) bekommt ein Pixel das Mittel der Form, nie seinen alten Wert.
func TestNormiertOhneGewicht(t *testing.T) {
	q := []uint16{1, 2, 3, 4}
	normiert(q, 0, [4]uint16{9, 8, 7, 6})
	if q[0] != 9 || q[3] != 6 {
		t.Errorf("ohne Gewicht %v", q)
	}
	q = []uint16{0x8000, 0x4000, 0, 0x8000}
	normiert(q, 0x8000, [4]uint16{})
	if q[0] != 0xFFFF || q[1] != 0x8000 || q[3] != 0xFFFF {
		t.Errorf("halbes Gewicht %v", q)
	}
}

// Weichzeichnen in Form ist eine normierte Faltung: Eine einfarbige Fläche bleibt einfarbig, auch am Rand der Form
// (ohne Normierung zögen die Nullen außerhalb die Randpixel ins Dunkle und Durchsichtige).
func TestWeichInFormKonstant(t *testing.T) {
	b := image.NewNRGBA(image.Rect(0, 0, 64, 48))
	for i := 0; i < len(b.Pix); i += 4 {
		b.Pix[i], b.Pix[i+1], b.Pix[i+2], b.Pix[i+3] = 200, 120, 40, 255
	}
	d, err := Neu(b)
	if err != nil {
		t.Fatal(err)
	}
	f := dreieck
	if err := d.Schwaerzen(image.Rect(0, 0, 64, 48), Schwaerzung{Weich: 9, Form: &f}); err != nil {
		t.Fatal(err)
	}
	for y := range 48 {
		for x := range 64 {
			c := d.Original().NRGBAAt(x, y)
			if absD(int(c.R)-200) > 1 || absD(int(c.G)-120) > 1 || absD(int(c.B)-40) > 1 || c.A < 254 {
				t.Fatalf("Pixel (%d,%d) = %v, einfarbig erwartet", x, y, c)
			}
		}
	}
}

func absD(v int) int { return max(v, -v) }

// Eine Freihand-Fläche (Abdeckung des Lassos, ADR-0063 Nachtrag 4) braucht drei Punkte und trägt weder Mischung noch
// Rand; RandVon meldet keinen Rand.
func TestFreihandFlaechePruefen(t *testing.T) {
	d, err := Neu(formBild(64, 48, 0, nil))
	if err != nil {
		t.Fatal(err)
	}
	st := Strich{Farbe: color.NRGBA{R: 200, A: 255}}
	gut := NeuerFreihand([]Punkt{Pt(1, 1), Pt(30, 2), Pt(10, 40)}, st)
	gut.Flaeche = true
	if _, err := d.Hinzufuegen(gut); err != nil {
		t.Fatalf("gültige Fläche: %v", err)
	}
	if _, ok := RandVon(gut); ok {
		t.Error("Fläche mit Rand")
	}
	zwei := NeuerFreihand([]Punkt{Pt(1, 1), Pt(30, 2)}, st)
	zwei.Flaeche = true
	mult := gut
	mult.Mischung = MischMultiplizieren
	rand := gut
	rand.Rand = Rand{Farbe: color.NRGBA{A: 255}}
	for name, f := range map[string]Freihand{"zwei Punkte": zwei, "Mischung": mult, "Rand": rand} {
		if _, err := d.Hinzufuegen(f); err == nil {
			t.Errorf("%s: angenommen", name)
		}
	}
}
