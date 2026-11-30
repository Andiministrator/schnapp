// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image"
	"image/color"
	"image/draw"
	"math/rand"
	"sync"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/saveprogress"
)

// Ganzzahliger Schatten der Bildeffekte (ADR-0060 Nachtrag 3, F-1240, F-1241).

// kleineKacheln erzwingt für den Test winzige Kacheln und einen oder mehrere Kerne.
func kleineKacheln(t *testing.T, hoehe, breite, kerne int) {
	t.Helper()
	h, s, k, m := kachelHoehe, kachelSpeicher, kachelKerne, kachelMin
	t.Cleanup(func() { kachelHoehe, kachelSpeicher, kachelKerne, kachelMin = h, s, k, m })
	kachelHoehe, kachelSpeicher, kachelKerne, kachelMin = hoehe, 1, kerne, breite
}

// zufallsMaske ist eine Form mit zufälliger Deckung im Rechteck f, außerhalb 0.
func zufallsMaske(r *rand.Rand, f image.Rectangle) func(y, x0 int, z []uint8) {
	m := make(map[image.Point]uint8)
	for y := f.Min.Y; y < f.Max.Y; y++ {
		for x := f.Min.X; x < f.Max.X; x++ {
			switch r.Intn(3) {
			case 0:
				m[image.Pt(x, y)] = 255
			case 1:
				m[image.Pt(x, y)] = uint8(r.Intn(256))
			}
		}
	}
	return func(y, x0 int, z []uint8) {
		for i := range z {
			z[i] = m[image.Pt(x0+i, y)]
		}
	}
}

// ganzesFeld rechnet den Schatten in einem Stück über die ganze Fläche.
func ganzesFeld(es effektSchatten, form func(y, x0 int, z []uint8)) map[image.Point]uint8 {
	aus := map[image.Point]uint8{}
	es.stueck(es.ziel, form, func(y int, a []uint8) {
		for i, v := range a {
			aus[image.Pt(es.ziel.Min.X+i, y)] = v
		}
	})
	return aus
}

// referenzFeld faltet die Form direkt in zwei Dimensionen mit dem aus allen Durchgängen zusammengesetzten Kern (ohne
// laufende Summen); das Ziel lässt um die Form Platz für die ganze Reichweite.
func referenzFeld(es effektSchatten, form func(y, x0 int, z []uint8)) map[image.Point]uint8 {
	kern := []uint64{1}
	for _, p := range es.pass {
		var q []uint64
		if p.kern != nil {
			for _, w := range p.kern {
				q = append(q, uint64(w))
			}
		} else {
			for range 2*p.r + 1 {
				q = append(q, 1)
			}
		}
		neu := make([]uint64, len(kern)+len(q)-1)
		for i, a := range kern {
			for j, b := range q {
				neu[i+j] += a * b
			}
		}
		kern = neu
	}
	r := len(kern) / 2
	z := es.ziel
	maske := map[image.Point]uint64{}
	zeile := make([]uint8, z.Dx())
	for y := z.Min.Y; y < z.Max.Y; y++ {
		clear(zeile)
		form(y-es.versatz.Y, z.Min.X-es.versatz.X, zeile)
		for i, v := range zeile {
			if v != 0 {
				maske[image.Pt(z.Min.X+i, y)] = uint64(v)
			}
		}
	}
	aus := map[image.Point]uint8{}
	for y := z.Min.Y; y < z.Max.Y; y++ {
		for x := z.Min.X; x < z.Max.X; x++ {
			var v uint64
			for j := -r; j <= r; j++ {
				for i := -r; i <= r; i++ {
					v += maske[image.Pt(x+i, y+j)] * kern[i+r] * kern[j+r]
				}
			}
			aus[image.Pt(x, y)] = es.deckung(v)
		}
	}
	return aus
}

var schattenFaelle = []document.Schatten{
	{An: true, Winkel: 135, Laenge: 0, Weich: 0, Farbe: color.NRGBA{A: 255}},
	{An: true, Winkel: 135, Laenge: 3, Weich: 0.4, Farbe: color.NRGBA{A: 200}}, // σ 0,2: ohne Unschärfe
	{An: true, Winkel: 30, Laenge: 4, Weich: 1.5, Farbe: color.NRGBA{A: 255}},  // Gaußkern
	{An: true, Winkel: 200, Laenge: 2, Weich: 3.9, Farbe: color.NRGBA{A: 99}},  // Gaußkern bei σ knapp unter 2
	{An: true, Winkel: 135, Laenge: 5, Weich: 4, Farbe: color.NRGBA{A: 128}},   // Kästen ab σ 2
	{An: true, Winkel: 300, Laenge: 7, Weich: 13, Farbe: color.NRGBA{A: 255}},  // Kästen verschiedener Breite
}

// Das Ergebnis hängt nicht von der Teilung ab und gleicht der direkten Faltung.
func TestEffektSchattenStueckweiseUndReferenz(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	form := image.Rect(0, 0, 23, 17)
	for _, s := range schattenFaelle {
		ziel := form.Union(form.Add(schattenVersatz(s)).Inset(-document.SchattenRadius(s)))
		es := neuerEffektSchatten(s, ziel)
		f := zufallsMaske(r, form)
		ganz := ganzesFeld(es, f)
		if ref := referenzFeld(es, f); len(ref) != len(ganz) {
			t.Fatalf("%+v: %d statt %d Pixel", s, len(ganz), len(ref))
		} else {
			for p, v := range ref {
				if ganz[p] != v {
					t.Fatalf("%+v bei %v: %d, direkte Faltung %d", s, p, ganz[p], v)
				}
			}
		}
		for _, k := range []struct{ h, b, kerne int }{{1, 1, 1}, {3, 5, 1}, {7, 2, 4}, {1000, 1000, 3}} {
			kleineKacheln(t, k.h, k.b, k.kerne)
			stuecke := map[image.Point]uint8{}
			loch := image.Rect(4, 3, 15, 9)
			var mu sync.Mutex
			es.kacheln(ohne(ziel, loch), nil, f, func(y, x0 int, a []uint8) {
				mu.Lock()
				defer mu.Unlock()
				for i, v := range a {
					stuecke[image.Pt(x0+i, y)] = v
				}
			})
			for p, v := range ganz {
				if p.In(loch) {
					if _, da := stuecke[p]; da {
						t.Fatalf("Loch bei %v gerechnet", p)
					}
					continue
				}
				if stuecke[p] != v {
					t.Fatalf("%+v Kacheln %+v bei %v: %d, ganz %d", s, k, p, stuecke[p], v)
				}
			}
		}
	}
}

// Die Gleitkomma-Fassung (schattenUnter) weicht höchstens um eine Stufe ab.
func TestEffektSchattenWieGleitkomma(t *testing.T) {
	r := rand.New(rand.NewSource(3))
	form := image.Rect(0, 0, 31, 19)
	for _, s := range schattenFaelle {
		obj := image.NewNRGBA(form)
		for i := 3; i < len(obj.Pix); i += 4 {
			obj.Pix[i] = uint8(r.Intn(256))
		}
		ziel := form.Union(form.Add(schattenVersatz(s)).Inset(-document.SchattenRadius(s)))
		alt := schattenUnter(obj, s, ziel, false)
		es := neuerEffektSchatten(s, ziel)
		es.stueck(ziel, func(y, x0 int, z []uint8) {
			for i := range z {
				if p := image.Pt(x0+i, y); p.In(form) {
					z[i] = obj.NRGBAAt(p.X, p.Y).A
				}
			}
		}, func(y int, a []uint8) {
			for i, v := range a {
				if d := int(v) - int(alt.NRGBAAt(ziel.Min.X+i, y).A); d < -1 || d > 1 {
					t.Fatalf("%+v bei %d,%d: ganzzahlig %d, Gleitkomma %d", s, ziel.Min.X+i, y, v,
						alt.NRGBAAt(ziel.Min.X+i, y).A)
				}
			}
		})
	}
}

// Größte Unschärfe (Weich 200) und volle Deckung: kein Überlauf, innen genau die Deckkraft der Farbe.
func TestEffektSchattenGroessteUnschaerfe(t *testing.T) {
	s := document.Schatten{An: true, Weich: document.MaxSchattenWeich, Farbe: color.NRGBA{A: 255}}
	es := neuerEffektSchatten(s, image.Rect(0, 0, 1, 1))
	if es.reich < 290 || len(es.pass) != 3 {
		t.Fatalf("Durchgänge %+v, Reichweite %d", es.pass, es.reich)
	}
	if es.deckung(es.nenner) != 255 || es.deckung(es.nenner/2+1) != 128 || es.deckung(0) != 0 {
		t.Errorf("Deckung voll %d, halb %d, leer %d", es.deckung(es.nenner), es.deckung(es.nenner/2+1), es.deckung(0))
	}
	// Ein Streifen der vollen Breite: Mitte deckend, ohne dass eine Summe überläuft.
	f := image.Rect(0, 0, 4*es.reich, 4*es.reich)
	es = neuerEffektSchatten(s, f.Inset(-es.reich))
	mitte := image.Pt(2*es.reich, 2*es.reich)
	es.stueck(image.Rectangle{Min: mitte, Max: mitte.Add(image.Pt(1, 1))}, func(y, x0 int, z []uint8) {
		for i := range z {
			if image.Pt(x0+i, y).In(f) {
				z[i] = 255
			}
		}
	}, func(_ int, a []uint8) {
		if a[0] != 255 {
			t.Errorf("Mitte %d", a[0])
		}
	})
}

// altesGerahmt ist das Zwischenbild der Kontur, wie es der Renderer vor ADR-0060 Nachtrag 3 baute.
func altesGerahmt(b *image.NRGBA, e document.Bildeffekte) *image.NRGBA {
	g := b.Rect.Size()
	k := document.EffektKontur(g, e)
	ansicht := image.Rectangle{Max: g}
	aussen, innen := document.EckRadien(g, e)
	out := image.NewNRGBA(k)
	draw.Draw(out, ansicht, b, b.Rect.Min, draw.Src)
	rahmen := e.MitRahmen()
	if rahmen {
		for y := k.Min.Y; y < k.Max.Y; y++ {
			for x := k.Min.X; x < k.Max.X; x++ {
				if (image.Point{x, y}).In(ansicht) {
					continue
				}
				if co := document.RundDeckung(k, aussen, x, y); co > 0 {
					setze(out, x, y, mische(color.NRGBA{}, 0, e.RahmenFarbe, co))
				}
			}
		}
	}
	if innen > 0 {
		for _, q := range []image.Rectangle{
			image.Rect(0, 0, innen, innen), image.Rect(g.X-innen, 0, g.X, innen),
			image.Rect(0, g.Y-innen, innen, g.Y), image.Rect(g.X-innen, g.Y-innen, g.X, g.Y)} {
			for y := q.Min.Y; y < q.Max.Y; y++ {
				for x := q.Min.X; x < q.Max.X; x++ {
					ci := document.RundDeckung(ansicht, innen, x, y)
					rest := 0.0
					if rahmen {
						rest = max(document.RundDeckung(k, aussen, x, y)-ci, 0)
					}
					setze(out, x, y, mische(b.NRGBAAt(x, y), ci, e.RahmenFarbe, rest))
				}
			}
		}
	}
	return out
}

// referenzEffekte rechnet alles über ganze Zwischenbilder: Kontur, Schatten in einem Stück über die ganze Fläche, dann
// die Kontur per Over darüber (ohne Schatten die Kontur selbst).
func referenzEffekte(b *image.NRGBA, e document.Bildeffekte) *image.NRGBA {
	obj := altesGerahmt(b, e)
	r := document.EffektRahmenVon(b.Rect.Size(), e)
	if !e.Schatten.Sichtbar() {
		obj.Rect = obj.Rect.Sub(r.Min)
		return obj
	}
	out := image.NewNRGBA(r)
	es := neuerEffektSchatten(e.Schatten, r)
	f := e.Schatten.Farbe
	es.stueck(r, func(y, x0 int, z []uint8) {
		for i := range z {
			if p := image.Pt(x0+i, y); p.In(obj.Rect) {
				z[i] = obj.NRGBAAt(p.X, p.Y).A
			}
		}
	}, func(y int, a []uint8) {
		for i, v := range a {
			if v > 0 {
				setze(out, r.Min.X+i, y, color.NRGBA{f.R, f.G, f.B, v})
			}
		}
	})
	draw.Draw(out, obj.Rect, obj, obj.Rect.Min, draw.Over)
	out.Rect = out.Rect.Sub(r.Min)
	return out
}

func zufallsBild(r *rand.Rand, w, h int, deckend bool) *image.NRGBA {
	b := image.NewNRGBA(image.Rect(0, 0, w, h))
	r.Read(b.Pix)
	if deckend {
		for i := 3; i < len(b.Pix); i += 4 {
			b.Pix[i] = 255
		}
	}
	return b
}

var effektFaelle = []document.Bildeffekte{
	{Rahmen: 3, RahmenFarbe: color.NRGBA{R: 9, G: 99, B: 199, A: 255}},
	{Ecken: 7},
	{Rahmen: 2, RahmenFarbe: color.NRGBA{R: 200, A: 120}, Ecken: 9},
	{Rahmen: 4, RahmenFarbe: color.NRGBA{G: 120, A: 255}, Ecken: 3, Schatten: schattenFaelle[4]},
	{Ecken: 6, Schatten: schattenFaelle[2]},
	{Rahmen: 1, RahmenFarbe: color.NRGBA{B: 50, A: 255}, Schatten: schattenFaelle[5]},
	{Schatten: schattenFaelle[0]},
	{Rahmen: 5, RahmenFarbe: color.NRGBA{R: 255, G: 255, A: 200}, Ecken: 40, Schatten: schattenFaelle[3]},
}

// mitEffekten (Kacheln, Loch unter deckenden Pixeln, Kontur ohne Zwischenbild) gleicht bitgenau der Rechnung über
// ganze Zwischenbilder — auch mit durchscheinenden Pixeln und kleinen Kacheln auf mehreren Kernen.
func TestMitEffektenWieZwischenbilder(t *testing.T) {
	r := rand.New(rand.NewSource(11))
	for _, kacheln := range []struct{ h, b, kerne int }{{1024, 64, 8}, {3, 4, 3}} {
		kleineKacheln(t, kacheln.h, kacheln.b, kacheln.kerne)
		for _, e := range effektFaelle {
			for art, deckend := range []bool{true, false, true} {
				b := zufallsBild(r, 37, 29, deckend)
				if art == 2 { // fast deckend (F-1254): ein durchsichtiges Pixel und eine halbdurchsichtige Spalte
					b.Pix[4*(5*37+30)+3] = 0
					for y := range 29 {
						b.Pix[4*(y*37+12)+3] = 128
					}
				}
				soll := referenzEffekte(b, e)
				ist := mitEffekten(b, e)
				if ist.Rect != soll.Rect {
					t.Fatalf("%+v: Fläche %v, soll %v", e, ist.Rect, soll.Rect)
				}
				for i := range soll.Pix {
					if ist.Pix[i] != soll.Pix[i] {
						p := i / 4
						t.Fatalf("%+v deckend %v Kacheln %+v bei %d,%d: %v, soll %v", e, deckend, kacheln,
							p%soll.Rect.Dx(), p/soll.Rect.Dx(), ist.Pix[i&^3:i&^3+4], soll.Pix[i&^3:i&^3+4])
					}
				}
			}
		}
	}
}

// Der Editor (Effektrand: Ring plus einfarbiges Inneres) gleicht bitgenau der Rechnung über die ganze Fläche mit
// deckender Kontur, und außerhalb der Ansicht dem Renderer bei deckendem Bild und deckendem Rahmen.
func TestEffektrandWieGanzeFlaeche(t *testing.T) {
	for _, e := range effektFaelle {
		if !e.MitRahmen() && !e.Schatten.Sichtbar() {
			continue
		}
		for _, g := range []image.Point{{37, 29}, {120, 80}, {3, 2}} {
			weiss := image.NewNRGBA(image.Rectangle{Max: g})
			for i := range weiss.Pix {
				weiss.Pix[i] = 255
			}
			ist := Effektrand(g, e)
			// Referenz: Schatten der deckenden Kontur über die ganze Fläche, darüber der Rahmen wie im Editor.
			ko := konturFuer(g, e, nil)
			rr := document.EffektRahmenVon(g, e)
			soll := image.NewNRGBA(rr)
			if e.Schatten.Sichtbar() {
				es := neuerEffektSchatten(e.Schatten, rr)
				f := e.Schatten.Farbe
				es.stueck(rr, ko.zeile, func(y int, a []uint8) {
					for i, v := range a {
						if v > 0 {
							setze(soll, rr.Min.X+i, y, color.NRGBA{f.R, f.G, f.B, v})
						}
					}
				})
			}
			if ist.Rect != soll.Rect {
				t.Fatalf("%+v %v: Fläche %v, soll %v", e, g, ist.Rect, soll.Rect)
			}
			ansicht := image.Rectangle{Max: g}
			innen := EffektrandInnen(g, e)
			for y := rr.Min.Y; y < rr.Max.Y; y++ {
				for x := rr.Min.X; x < rr.Max.X; x++ {
					p := image.Pt(x, y)
					s := soll.NRGBAAt(x, y)
					if e.MitRahmen() && p.In(ko.k) {
						ci := 0.0
						if p.In(ansicht) {
							ci = document.RundDeckung(ansicht, ko.innen, x, y)
						}
						g0, g1 := ko.glatt(y)
						if w := max(document.RundDeckung(ko.k, ko.aussen, x, y)-ci, 0); w > 0 && !(x >= g0 && x < g1) {
							s = effektUeber(mische(color.NRGBA{}, 0, e.RahmenFarbe, w), s)
						}
					}
					if c := ist.NRGBAAt(x, y); c != s {
						t.Fatalf("%+v %v bei %v (innen %v): %v, soll %v", e, g, p, innen, c, s)
					}
				}
			}
			// Gegen den Renderer: außerhalb der Ansicht gleich, wenn Bild und Rahmen deckend sind.
			if e.RahmenFarbe.A != 255 && e.MitRahmen() {
				continue
			}
			b := mitEffekten(weiss, e)
			o := rr.Min.Mul(-1)
			for y := rr.Min.Y; y < rr.Max.Y; y++ {
				for x := rr.Min.X; x < rr.Max.X; x++ {
					if (image.Point{x, y}).In(ansicht) {
						continue
					}
					// Reiner Schatten ist gleich; wo der Rahmen darüber liegt, mischt der Editor in Gleitkomma
					// (effektUeber), der Renderer mit draw.Over in 16 Bit: eine Stufe Unterschied.
					c, s := ist.NRGBAAt(x, y), b.NRGBAAt(x+o.X, y+o.Y)
					if !(image.Point{x, y}).In(document.EffektKontur(g, e)) || !e.MitRahmen() {
						if c.A != s.A || c.A > 0 && c != s {
							t.Fatalf("%+v %v bei %d,%d: Editor %v, Renderer %v", e, g, x, y, c, s)
						}
						continue
					}
					for _, d := range []int{int(c.R) - int(s.R), int(c.G) - int(s.G), int(c.B) - int(s.B),
						int(c.A) - int(s.A)} {
						if d < -1 || d > 1 {
							t.Fatalf("%+v %v bei %d,%d: Editor %v, Renderer %v", e, g, x, y, c, s)
						}
					}
				}
			}
		}
	}
}

// Das einfarbige Innere des Editors ist so groß, wie es sein kann: bei üblichen Effekten fast die ganze Ansicht.
func TestEffektrandInnenGross(t *testing.T) {
	g := image.Pt(1920, 1080)
	e := document.Bildeffekte{Rahmen: 4, RahmenFarbe: document.StandardRahmenFarbe, Ecken: 12,
		Schatten: document.StandardBildschatten(1)}
	in := EffektrandInnen(g, e)
	es := neuerEffektSchatten(e.Schatten, document.EffektRahmenVon(g, e))
	if in.Empty() || in.Dx() < g.X-2*es.reich-2*12 || in.Dy() < g.Y-2*es.reich-2*12-2*8 {
		t.Errorf("Inneres %v bei Reichweite %d", in, es.reich)
	}
	if r := document.EffektRahmenVon(g, e); !in.In(r) {
		t.Errorf("Inneres %v nicht in der Effektfläche %v", in, r)
	}
}

// F-1273 (Sitzungs-QA 30.11. Q-9): Die Vorschau des Editors meldet keinen Fortschritt des Speicherns; mitEffekten
// (Rendern fürs Speichern) meldet ihn.
func TestEffektrandPulstNicht(t *testing.T) {
	g := image.Pt(300, 200)
	e := document.Bildeffekte{Rahmen: 4, RahmenFarbe: color.NRGBA{A: 255}, Ecken: 12,
		Schatten: document.Schatten{An: true, Winkel: 135, Laenge: 6, Weich: 16, Farbe: color.NRGBA{A: 128}}}
	p := saveprogress.Pulse()
	if Effektrand(g, e) == nil {
		t.Fatal("kein Effektrand")
	}
	if saveprogress.Pulse() != p {
		t.Error("Effektrand meldet Fortschritt des Speicherns")
	}
	_ = mitEffekten(deckendesBild(g.X, g.Y), e)
	if saveprogress.Pulse() == p {
		t.Error("mitEffekten meldet keinen Fortschritt")
	}
}
