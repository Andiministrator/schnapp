// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"math/rand"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Verify #437, VE48: Die Deckkraft-Ebene schneidet an gefalteten kurzen Seiten nichts ab (ohne Nähte, ohne Zuschnitt).
func TestVieleckEbeneSchneidetNicht(t *testing.T) {
	rng := rand.New(rand.NewSource(4371))
	faelle, fehlt := 0, 0
	for lauf := 0; lauf < 1500; lauf++ {
		n := 3 + rng.Intn(4)
		pts := make([]document.Punkt, n)
		for i := range pts {
			pts[i] = document.Pt(60+rng.Float64()*180, 60+rng.Float64()*120)
		}
		k := rng.Intn(n)
		pts[(k+1)%n] = pts[k].Plus(document.Pt(rng.Float64()*4-2, rng.Float64()*4-2))
		st := document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 10 + rng.Float64()*50}
		bilder := [2]*image.NRGBA{}
		if !document.VieleckFormGueltig(pts) {
			continue
		}
		for j, tr := range []uint8{0, 1} {
			v := document.NeuesVieleck(pts, st, color.NRGBA{})
			v.Ebene.Transparenz = tr
			b := image.NewNRGBA(image.Rect(0, 0, 300, 240))
			for i := range b.Pix {
				b.Pix[i] = 255
			}
			d, err := document.Neu(b)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := d.Hinzufuegen(v); err != nil {
				t.Fatal(err)
			}
			if bilder[j], err = Bild(d); err != nil {
				t.Fatal(err)
			}
		}
		weiss := color.NRGBA{255, 255, 255, 255}
		m := 0
		for y := 0; y < 240; y++ {
			for x := 0; x < 300; x++ {
				if c := bilder[0].NRGBAAt(x, y); c.G < 200 && bilder[1].NRGBAAt(x, y) == weiss {
					m++
				}
			}
		}
		if m > 0 {
			faelle++
			fehlt += m
			if faelle <= 3 {
				g := document.NeuesVieleck(pts, st, color.NRGBA{}).Grenzen()
				t.Errorf("Lauf %d: %d klar gedeckte Pixel fehlen mit Deckkraft 99; Ecken %v Breite %.2f Grenzen %v", lauf, m, pts,
					st.Breite, g)
			}
		}
	}
	t.Logf("Fälle mit abgeschnittenen Pixeln: %d, Pixel: %d", faelle, fehlt)
}

// Verify #437: nur gefaltete kurze Seiten mit breitem Strich und Deckkraft-Ebene, ohne Nähte und mit.
func TestVieleckFaltung(t *testing.T) {
	rng := rand.New(rand.NewSource(4371))
	h := sha256.New()
	for lauf := 0; lauf < 4000; lauf++ {
		n := 3 + rng.Intn(4)
		pts := make([]document.Punkt, n)
		for i := range pts {
			pts[i] = document.Pt(60+rng.Float64()*180, 60+rng.Float64()*120)
		}
		k := rng.Intn(n)
		pts[(k+1)%n] = pts[k].Plus(document.Pt(rng.Float64()*4-2, rng.Float64()*4-2))
		if lauf%2 == 0 {
			pts[(k+2)%n] = pts[k].Plus(document.Pt(rng.Float64()*4-2, rng.Float64()*4-2))
		}
		st := document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 10 + rng.Float64()*50}
		if lauf%5 == 4 {
			st.Art = document.StrichGepunktet
		}
		v := document.NeuesVieleck(pts, st, color.NRGBA{})
		v.Ebene.Transparenz = 30
		b := image.NewNRGBA(image.Rect(0, 0, 300, 240))
		for i := range b.Pix {
			b.Pix[i] = 255
		}
		d, err := document.Neu(b)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := d.Hinzufuegen(v); err != nil {
			continue
		}
		if lauf%3 == 1 {
			if err := d.SetzeStreifen([]document.Streifen{{Von: 120, Bis: 150}, {Zeilen: true, Von: 100, Bis: 125}}); err != nil {
				t.Fatal(err)
			}
		}
		if lauf%3 == 2 {
			if err := d.SetzeAnsicht(image.Rect(100, 80, 220, 170), nil); err != nil {
				t.Fatal(err)
			}
		}
		bild, err := Bild(d)
		if err != nil {
			t.Fatal(err)
		}
		s := sha256.Sum256(bild.Pix)
		h.Write(s[:])
		t.Logf("F%04d %x", lauf, s[:6])
	}
	t.Logf("SUMME %x", h.Sum(nil))
}

// Verify #437: Prüfsumme über viele Vielecke (auch gefaltete kurze Seiten, gepunktet, Deckkraft, Schatten, Zuschnitt,
// Nähte). Grundlauf und Handmutanten VE48/VE49 müssen dieselbe Summe liefern, wenn die Mutanten gleichwertig sind.
func TestVieleckPruefsumme(t *testing.T) {
	rng := rand.New(rand.NewSource(4370))
	h := sha256.New()
	je := map[int]string{}
	for lauf := 0; lauf < 600; lauf++ {
		n := 3 + rng.Intn(6)
		pts := make([]document.Punkt, n)
		for i := range pts {
			pts[i] = document.Pt(20+rng.Float64()*260, 20+rng.Float64()*200)
		}
		switch lauf % 6 {
		case 0: // kurze Seite mit spitzem Winkel
			pts[1] = pts[0].Plus(document.Pt(rng.Float64()*3, rng.Float64()*3))
		case 1: // Faltung: fast Kehrtwende über eine kurze Seite
			pts[2] = pts[0].Plus(document.Pt(rng.Float64()*2, rng.Float64()*2))
		case 2: // Ecken an und auf Nahtkanten bzw. Zuschnittkanten
			pts[0] = document.Pt(100, 20+rng.Float64()*200)
			pts[1] = document.Pt(140, 20+rng.Float64()*200)
		}
		st := document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 1 + rng.Float64()*39}
		switch lauf % 4 {
		case 1:
			st.Art = document.StrichGestrichelt
		case 2:
			st.Art = document.StrichGepunktet
		}
		var fl color.NRGBA
		if lauf%2 == 0 {
			fl = color.NRGBA{B: 200, A: 255}
		}
		v := document.NeuesVieleck(pts, st, fl)
		if lauf%3 != 0 {
			v.Ebene.Transparenz = uint8(1 + rng.Intn(60))
		}
		if lauf%5 == 0 {
			v.Ebene.Schatten = document.StandardSchatten(1)
		}
		b := image.NewNRGBA(image.Rect(0, 0, 300, 240))
		for i := range b.Pix {
			b.Pix[i] = 255
		}
		d, err := document.Neu(b)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := d.Hinzufuegen(v); err != nil {
			continue
		}
		switch lauf % 7 {
		case 1, 2:
			if err := d.SetzeAnsicht(image.Rect(30+rng.Intn(60), 20+rng.Intn(40), 200+rng.Intn(90), 150+rng.Intn(80)), nil); err != nil {
				t.Fatal(err)
			}
		case 3, 4:
			if err := d.SetzeStreifen([]document.Streifen{{Von: 100, Bis: 140}, {Zeilen: true, Von: 90 + rng.Intn(20), Bis: 130}}); err != nil {
				t.Fatal(err)
			}
		case 5:
			if err := d.SetzeAnsicht(image.Rect(40, 30, 260, 210), []document.Streifen{{Von: 100, Bis: 140}}); err != nil {
				t.Fatal(err)
			}
		}
		bild, err := Bild(d)
		if err != nil {
			t.Fatal(err)
		}
		s := sha256.Sum256(bild.Pix)
		je[lauf] = fmt.Sprintf("%x", s[:6])
		h.Write(s[:])
	}
	t.Logf("SUMME %x", h.Sum(nil))
	for lauf := 0; lauf < 600; lauf++ {
		if s, ok := je[lauf]; ok {
			t.Logf("L%03d %s", lauf, s)
		}
	}
}
