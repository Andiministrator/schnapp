// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"bytes"
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0021 Nachtrag 31 Punkt 6: Ein Rand hebt die Version auf 10 und übersteht den Rundlauf an allen vier Trägern; ein
// Rand mit Deckkraft 0 und ein Rand am Textmarker heben sie nicht.
func TestRandRundlauf(t *testing.T) {
	d := beispielDok(t, 64, 48)
	gelb := document.Rand{Farbe: color.NRGBA{R: 255, G: 210, A: 255}}
	breit := document.Rand{Farbe: color.NRGBA{A: 128}, Breite: 3.5}
	st := document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 3}
	fuege(t, d, document.Pfeil{A: document.Pt(4, 4), B: document.Pt(40, 10), K: document.Pt(22, 7), Strich: st, Rand: gelb})
	fh := document.NeuerFreihand([]document.Punkt{document.Pt(4, 20), document.Pt(30, 30)}, st)
	fh.Rand = breit
	fuege(t, d, fh)
	fuege(t, d, document.Text{Ort: document.Pt(40, 20), Inhalt: "a", Schriftgrad: 9, Farbe: color.NRGBA{A: 255}, Rand: breit})
	fuege(t, d, document.Nummer{Mitte: document.Pt(50, 40), Wert: 1, Radius: 5, Farbe: color.NRGBA{R: 200, A: 255}, Rand: gelb})
	if v := dokumentVersion(d); v != versionRand {
		t.Fatalf("Version %d, Soll %d", v, versionRand)
	}
	var buf bytes.Buffer
	if err := SchreibeArbeitsdatei(&buf, d, d.Ansichtsbild(), Metadaten{}); err != nil {
		t.Fatal(err)
	}
	g, err := LeseArbeitsdatei(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	soll := []document.Rand{gelb, breit, breit, gelb}
	for i, o := range g.Dokument.Objekte() {
		if r, _ := document.RandVon(o); r != soll[i] {
			t.Errorf("Objekt %d: Rand %+v, Soll %+v", i, r, soll[i])
		}
	}
	// Ältere Version: übergangen, kein Schaden (Punkt 6).
	alt := ersetzeSVG(t, buf.Bytes(), func(s string) string { return strings.Replace(s, `s:format="10"`, `s:format="9"`, 1) })
	g, err = LeseArbeitsdatei(bytes.NewReader(alt))
	if err != nil {
		t.Fatal(err)
	}
	for i, o := range g.Dokument.Objekte() {
		if r, _ := document.RandVon(o); r.An() {
			t.Errorf("Version 9, Objekt %d: Rand %+v gelesen", i, r)
		}
	}
	// Ohne Deckkraft und am Textmarker: kein s:rand, Version bleibt.
	d2 := beispielDok(t, 64, 48)
	tm := document.GeraderPfeil(document.Pt(4, 4), document.Pt(40, 4), st).MitKoepfen(document.KopfKeine, document.KopfKeine)
	tm.Ebene.Mischung = document.MischMultiplizieren
	tm.Rand = gelb
	fuege(t, d2, tm)
	fuege(t, d2, document.Nummer{Mitte: document.Pt(50, 40), Wert: 1, Radius: 5, Farbe: color.NRGBA{A: 255},
		Rand: document.Rand{Farbe: color.NRGBA{R: 255}, Breite: 2}})
	if v := dokumentVersion(d2); v == versionRand {
		t.Errorf("Textmarker bzw. durchsichtiger Rand hebt die Version auf %d", v)
	}
	if svg := string(AngabenSVG(d2)); strings.Contains(svg, "s:rand") {
		t.Errorf("s:rand geschrieben: %s", svg)
	}
}

// Punkt 10 (Verify): Der Leser begrenzt eine Breite über MaxRand mal Faktor des Bilds und übergeht ein ungültiges
// s:rand (kein Rand, keine beschädigte Datei).
func TestRandLesenGrenzen(t *testing.T) {
	for _, f := range []struct {
		wert string
		ok   bool
		soll float64
	}{
		{"#ff0000ff", true, 0},
		{"#ff0000ff 2.5", true, 2.5},
		{"#ff0000ff 99", true, document.MaxRand},
		{"#ff0000ff -1", false, 0},
		{"#ff0000ff NaN", false, 0},
		{"#ff0000ff  2", false, 0},
		{"#ff0000ff 2 3", false, 0},
		{"rot", false, 0},
		{"#ff0000ff ", false, 0},
		{"#ff0000ff 0", false, 0},      // §8.11: mindestens 0,01 (F-1346)
		{"#ff0000ff 1e-300", false, 0}, // ebenso
		{"#ff0000ff 0.01", true, 0.01},
	} {
		r, ok := randAusText(f.wert, image.Pt(800, 600))
		if ok != f.ok || ok && r.Breite != f.soll {
			t.Errorf("%q: %+v, %v; Soll Breite %v, %v", f.wert, r, ok, f.soll, f.ok)
		}
	}
	// Großes Bild: Faktor 3 (3240 Pixel kürzere Seite), Grenze 48.
	if r, _ := randAusText("#ff0000ff 99", image.Pt(4000, 3240)); r.Breite != 3*document.MaxRand {
		t.Errorf("Grenze bei Faktor 3: %v", r.Breite)
	}
	// Ein ungültiger Wert in einer Datei: gelesen ohne Rand, nicht beschädigt.
	d := beispielDok(t, 64, 48)
	fuege(t, d, document.Nummer{Mitte: document.Pt(30, 20), Wert: 1, Radius: 5, Farbe: color.NRGBA{A: 255},
		Rand: document.Rand{Farbe: color.NRGBA{R: 255, A: 255}, Breite: 2}})
	var buf bytes.Buffer
	if err := SchreibeArbeitsdatei(&buf, d, d.Ansichtsbild(), Metadaten{}); err != nil {
		t.Fatal(err)
	}
	kaputt := ersetzeSVG(t, buf.Bytes(), func(s string) string {
		return strings.Replace(s, `s:rand="#ff0000ff 2"`, `s:rand="#ff0000ff x"`, 1)
	})
	g, err := LeseArbeitsdatei(bytes.NewReader(kaputt))
	if err != nil {
		t.Fatal(err)
	}
	if r, _ := document.RandVon(g.Dokument.Objekte()[0]); r.An() {
		t.Errorf("ungültiges s:rand gelesen: %+v", r)
	}
}

// F-1347 (Kritik K-7): Liegt ein Text ganz im Weggeschnittenen und ragt nur sein Rand ins Bild, schreibt der Export
// nichts von ihm — weder Text noch eine leere Gruppe in der Randfarbe.
func TestExportRandVerborgenerText(t *testing.T) {
	for _, gefuellt := range []bool{true, false} {
		d := beispielDok(t, 200, 100)
		tx := document.Text{Ort: document.Pt(110, 20), Inhalt: "GEHEIM", Schriftgrad: 12, Farbe: color.NRGBA{A: 255},
			Rand: document.Rand{Farbe: color.NRGBA{R: 255, A: 255}, Breite: 16}}
		if gefuellt {
			tx.Hintergrund = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		}
		fuege(t, d, tx)
		if err := d.SetzeAnsicht(image.Rect(0, 0, 100, 100), nil); err != nil {
			t.Fatal(err)
		}
		if !d.ObjektSichtbar(d.Objekte()[0]) {
			t.Fatal("Vorbedingung: der Rand ragt ins Bild")
		}
		var buf bytes.Buffer
		if err := ExportiereSVG(&buf, d); err != nil {
			t.Fatal(err)
		}
		if svg := buf.String(); strings.Contains(svg, "#ff0000") || strings.Contains(svg, "GEHEIM") {
			t.Errorf("gefüllt %v: Export enthält Rand oder Text:\n%s", gefuellt, svg)
		}
	}
}
