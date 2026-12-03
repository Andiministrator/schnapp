// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

func drehDok(t *testing.T) *document.Dokument {
	t.Helper()
	d := beispielDok(t, 64, 48)
	st := document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 2}
	sp := document.Pt(60, 44)
	fuege(t, d,
		document.Kasten{Bereich: document.R(document.Pt(4, 4), document.Pt(20, 14)), Strich: st, Drehung: 30},
		document.Text{Ort: document.Pt(24, 4), Inhalt: "a", Schriftgrad: 9, Farbe: color.NRGBA{A: 255}, Spitze: &sp,
			Drehung: -90},
		document.Nummer{Mitte: document.Pt(10, 30), Wert: 1, Radius: 5, Farbe: color.NRGBA{R: 200, A: 255}, Drehung: 180},
		document.Stempel{Name: "check", Bereich: document.R(document.Pt(30, 26), document.Pt(46, 42)),
			Farbe: color.NRGBA{A: 255}, Drehung: 12.5})
	return d
}

// ADR-0062 Punkt 4, Nachtrag 1: Eine Drehung hebt die Version auf 11 und übersteht den Rundlauf an allen vier Trägern;
// ohne Drehung bleibt die Version. In einer Datei unter Version 11 ist s:drehung unbekannter Inhalt.
func TestDrehungRundlauf(t *testing.T) {
	d := drehDok(t)
	if v := dokumentVersion(d); v != versionDrehung {
		t.Fatalf("Version %d, Soll %d", v, versionDrehung)
	}
	var buf bytes.Buffer
	if err := SchreibeArbeitsdatei(&buf, d, d.Ansichtsbild(), Metadaten{}); err != nil {
		t.Fatal(err)
	}
	g, err := LeseArbeitsdatei(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	soll := []float64{30, -90, 180, 12.5}
	for i, o := range g.Dokument.Objekte() {
		if w := document.WinkelVon(o); w != soll[i] {
			t.Errorf("Objekt %d: Drehung %v, Soll %v", i, w, soll[i])
		}
		if !document.Gleich(o, d.Objekte()[i]) {
			t.Errorf("Objekt %d verändert: %+v", i, o)
		}
	}
	alt := ersetzeSVG(t, buf.Bytes(), func(s string) string { return strings.Replace(s, `s:format="11"`, `s:format="10"`, 1) })
	g, err = LeseArbeitsdatei(bytes.NewReader(alt))
	if err != nil {
		t.Fatal(err)
	}
	for i, o := range g.Dokument.Objekte() {
		if w := document.WinkelVon(o); w != 0 {
			t.Errorf("Version 10, Objekt %d: Drehung %v gelesen", i, w)
		}
	}
	// Ohne Drehung: kein s:drehung, keine Version 11.
	d2 := beispielDok(t, 64, 48)
	fuege(t, d2, document.Kasten{Bereich: document.R(document.Pt(4, 4), document.Pt(20, 14)),
		Strich: document.Strich{Breite: 1}})
	if v := dokumentVersion(d2); v == versionDrehung {
		t.Errorf("ohne Drehung Version %d", v)
	}
	if svg := string(AngabenSVG(d2)); strings.Contains(svg, "drehung") || strings.Contains(svg, "rotate(") {
		t.Errorf("Drehung geschrieben: %s", svg)
	}
	// Angaben ohne Pixel (Zwischenablage, Rettungskopie) tragen sie ebenso.
	objekte, err := LeseObjekte(bytes.NewReader(AngabenSVG(d)))
	if err != nil {
		t.Fatal(err)
	}
	for i, o := range objekte.Objekte() {
		if w := document.WinkelVon(o); w != soll[i] {
			t.Errorf("LeseObjekte, Objekt %d: Drehung %v, Soll %v", i, w, soll[i])
		}
	}
}

// Ein Winkel außerhalb (−180, 180], nicht endlich oder keine Zahl ist beschädigt; ein gültiger wird auf 1/100 Grad
// gerundet; am Spotlight und an Objekten ohne Winkel wird s:drehung übergangen.
func TestDrehungLesenGrenzen(t *testing.T) {
	d := drehDok(t)
	var buf bytes.Buffer
	if err := SchreibeArbeitsdatei(&buf, d, d.Ansichtsbild(), Metadaten{}); err != nil {
		t.Fatal(err)
	}
	for _, f := range []struct {
		wert string
		ok   bool
		soll float64
	}{
		{"180", true, 180}, {"-179.999", true, 180}, {"12.3456", true, 12.35}, {"0", true, 0}, {"-0", true, 0},
		{"-180", false, 0}, {"180.5", false, 0}, {"360", false, 0}, {"NaN", false, 0}, {"Inf", false, 0},
		{"1e400", false, 0}, {"", false, 0}, {"zehn", false, 0},
	} {
		roh := ersetzeSVG(t, buf.Bytes(), func(s string) string {
			return strings.Replace(s, `s:drehung="30"`, `s:drehung="`+f.wert+`"`, 1)
		})
		g, err := LeseArbeitsdatei(bytes.NewReader(roh))
		if f.ok != (err == nil) {
			t.Errorf("%q: Fehler %v", f.wert, err)
			continue
		}
		if err != nil {
			if !errors.Is(err, ErrBeschaedigt) {
				t.Errorf("%q: %v ist nicht ErrBeschaedigt", f.wert, err)
			}
			continue
		}
		if w := document.WinkelVon(g.Dokument.Objekte()[0]); w != f.soll {
			t.Errorf("%q: Drehung %v, Soll %v", f.wert, w, f.soll)
		}
	}
	// Spotlight und Pfeil: übergangen.
	d2 := beispielDok(t, 64, 48)
	fuege(t, d2, document.Kasten{Bereich: document.R(document.Pt(4, 4), document.Pt(20, 14)), Aussen: true,
		Fuellung: color.NRGBA{A: 128}},
		document.GeraderPfeil(document.Pt(4, 30), document.Pt(40, 30), document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 2}))
	var b2 bytes.Buffer
	if err := SchreibeArbeitsdatei(&b2, d2, d2.Ansichtsbild(), Metadaten{}); err != nil {
		t.Fatal(err)
	}
	roh := ersetzeSVG(t, b2.Bytes(), func(s string) string {
		s = strings.Replace(s, `s:format="5"`, `s:format="11"`, 1)
		s = strings.Replace(s, `s:aussen="true"`, `s:aussen="true" s:drehung="45"`, 1)
		return strings.Replace(s, `s:typ="pfeil"`, `s:typ="pfeil" s:drehung="45"`, 1)
	})
	g, err := LeseArbeitsdatei(bytes.NewReader(roh))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(entpackeSVG(t, roh)), `s:aussen="true" s:drehung="45"`) {
		t.Fatal("Vorbedingung: Ersetzung griff nicht")
	}
	for i, o := range g.Dokument.Objekte() {
		if w := document.WinkelVon(o); w != 0 {
			t.Errorf("Objekt %d (%T): Drehung %v", i, o, w)
		}
	}
}

// Der SVG-Export dreht die Darstellung (transform="rotate(W CX CY)" an einer inneren Gruppe, Text bleibt <text>) und
// lässt einen gedrehten Text weg, dessen gedrehtes Schild ganz verborgen ist, auch wenn seine Hülle in den Zuschnitt
// reicht (ADR-0062 Punkt 3, Rekonstruktionsregel wie F-760).
func TestExportDrehung(t *testing.T) {
	d := drehDok(t)
	var buf bytes.Buffer
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	svg := buf.String()
	for _, teil := range []string{`transform="rotate(30 12 9)"`, `transform="rotate(180 10 30)"`, `<text`, `rotate(12.5 38 34)`} {
		if !strings.Contains(svg, teil) {
			t.Errorf("Export ohne %s: %s", teil, svg)
		}
	}
	if strings.Contains(svg, "s:") {
		t.Error("Export mit s:-Angaben")
	}
	d2 := beispielDok(t, 400, 400)
	tx := document.Text{Ort: document.Pt(100, 100), Inhalt: "VERBORGEN VERBORGEN", Schriftgrad: 8,
		Hintergrund: color.NRGBA{A: 255}, Drehung: 45}
	fuege(t, d2, tx)
	h := tx.Grenzen()
	// Ecke links unten der Hülle: dort liegt das gedrehte Schild nicht.
	ecke := document.R(document.Pt(h.Min.X+1, h.Max.Y-9), document.Pt(h.Min.X+9, h.Max.Y-1))
	if err := d2.SetzeZuschnitt(image.Rect(int(math.Ceil(ecke.Min.X)), int(math.Ceil(ecke.Min.Y)),
		int(math.Floor(ecke.Max.X)), int(math.Floor(ecke.Max.Y)))); err != nil {
		t.Fatal(err)
	}
	if !d2.Sichtbar(document.Reichweite(tx)) {
		t.Fatal("Vorbedingung: Hülle reicht in den Zuschnitt")
	}
	buf.Reset()
	if err := ExportiereSVG(&buf, d2); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "VERBORGEN") {
		t.Error("ganz verborgener gedrehter Text steht im Export")
	}
}
