// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Sichtbarkeit der Spitze im SVG-Export (ADR-0051 Nachträge 3 und 4, F-1079, F-1083 bis F-1085, F-1087).

// objekteDefs ist der Teil `<defs>` des SVG-Exports von d (dort stehen die Objekte).
func objekteDefs(t *testing.T, d *document.Dokument) string {
	t.Helper()
	var buf bytes.Buffer
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	svg := buf.String()
	a := strings.Index(svg, `<defs>`)
	b := strings.Index(svg, `</defs>`)
	if a < 0 || b < 0 {
		t.Fatalf("kein defs: %.300s", svg)
	}
	return svg[a : b+7]
}

// zahlMuster findet Zahlen im Export.
var zahlMuster = regexp.MustCompile(`-?[0-9]+(?:\.[0-9]+)?(?:e[-+]?[0-9]+)?`)

// F-1087 (Verify #408 V-4, Matrix des Verifizierers übernommen): Ist nur die Spitze sichtbar, steht für keine Form, Füllung,
// Schattenlage und Deckkraft etwas vom Körper in der Datei — kein Text, kein Rechteck, keine Maße, kein zu großer Filter.
func TestNurSpitzeAlleFormenVerraetNichts(t *testing.T) {
	for _, form := range document.Blasenformen {
		for _, fuell := range []uint8{0, 255, 128} {
			for _, schatten := range []bool{false, true} {
				for _, transp := range []int{0, 50} {
					for _, spitze := range []document.Punkt{{X: 330, Y: 260}, {X: 390, Y: 60}, {X: 150, Y: 290}} {
						sp := spitze
						d := beispielDok(t, 400, 300)
						tx := document.Text{Ort: document.Pt(40, 30), Inhalt: "GEHEIM-4711", Schriftgrad: 20, Farbe: color.NRGBA{B: 9, A: 255},
							Hintergrund: color.NRGBA{R: 255, A: fuell}, Spitze: &sp, Blasenform: form}
						if schatten {
							tx.Schatten = document.StandardSchatten(1)
							tx.Schatten.An = true
						}
						tx.Transparenz = uint8(transp)
						fuege(t, d, tx)
						g := tx.Grenzen()
						// Zuschnitt: 24x24 um die Spitze, im Bild
						z := image.Rect(int(sp.X)-12, int(sp.Y)-12, int(sp.X)+12, int(sp.Y)+12).Intersect(image.Rect(0, 0, 400, 300))
						if float64(z.Min.X) < g.Max.X+2 && float64(z.Min.Y) < g.Max.Y+2 {
							t.Fatalf("Aufbau: Körper %v im Zuschnitt %v", g, z)
						}
						if err := d.SetzeZuschnitt(z); err != nil {
							t.Fatal(err)
						}
						if !d.NurSpitzeSichtbar(tx) {
							t.Fatalf("Aufbau: nicht nur Spitze (%v %v)", form, sp)
						}
						name := form.Name() + " fuell=" + strconv.Itoa(int(fuell)) + " schatten=" + strconv.FormatBool(schatten) + " transp=" + strconv.Itoa(transp) + " sp=" + zahl(sp.X)
						o := objekteDefs(t, d)
						_, _, _, dreieck := tx.Spitzendreieck()
						kreise, _ := tx.Gedankenkreise()
						if !dreieck && len(kreise) == 0 {
							t.Fatalf("%s: weder Dreieck noch Kreise", name)
						}
						if !strings.Contains(o, "<path") && !strings.Contains(o, "<circle") {
							t.Errorf("%s: Spitze fehlt: %s", name, o)
						}
						for _, verboten := range []string{"GEHEIM", "<rect", "<text", "<tspan", "clipPath", "s:", "font"} {
							if strings.Contains(o, verboten) {
								t.Errorf("%s: %q im Export: %.1500s", name, verboten, o)
							}
						}
						if n := strings.Count(o, " L"); n > 2 {
							t.Errorf("%s: %d Liniensegmente: %.1500s", name, n, o)
						}
						// Zahlen, die Maße des Körpers sind
						geheim := map[string]float64{"g.Min.X": g.Min.X, "g.Min.Y": g.Min.Y, "g.Max.X": g.Max.X, "g.Max.Y": g.Max.Y,
							"Breite": g.Breite(), "Hoehe": g.Hoehe(), "Ort.X": 40, "Ort.Y": 30}
						erlaubt := []float64{}
						if dreieck {
							a, s2, b, _ := tx.Spitzendreieck()
							erlaubt = append(erlaubt, a.X, a.Y, s2.X, s2.Y, b.X, b.Y)
						}
						for _, zs := range zahlMuster.FindAllString(o, -1) {
							v, _ := strconv.ParseFloat(zs, 64)
							ok := false
							for _, e := range erlaubt {
								if math.Abs(e-v) < 0.006 {
									ok = true
								}
							}
							if ok {
								continue
							}
							for n, gv := range geheim {
								if math.Abs(gv-v) < 0.006 {
									t.Errorf("%s: Zahl %s = %s im Export: %.1500s", name, zs, n, o)
								}
							}
						}
						// Filterfläche
						if schatten {
							m := regexp.MustCompile(`<filter[^>]* x="([-0-9.e]+)" y="([-0-9.e]+)" width="([-0-9.e]+)" height="([-0-9.e]+)"`).FindStringSubmatch(o)
							if m == nil {
								t.Fatalf("%s: kein Filter: %s", name, o)
							}
							x, _ := strconv.ParseFloat(m[1], 64)
							y, _ := strconv.ParseFloat(m[2], 64)
							var r document.Rechteck
							if dreieck {
								a, s2, b, _ := tx.Spitzendreieck()
								r = document.R(a, s2).Vereint(document.R(s2, b))
							} else {
								r = kreise[0].Rahmen()
								for _, k := range kreise[1:] {
									r = r.Vereint(k.Rahmen())
								}
							}
							rand := tx.Schatten.Rand() + 8 + tx.SchenkelBreite() + 0.01
							if x < r.Min.X-rand || y < r.Min.Y-rand {
								t.Errorf("%s: Filter %v,%v über die Spitze %v hinaus", name, x, y, r)
							}
						} else if strings.Contains(o, "<filter") {
							t.Errorf("%s: Filter ohne Schatten", name)
						}
					}
				}
			}
		}
	}
}

// F-1084 (Verify #408 V-1): Gedankenblase ohne Füllung, Zuschnitt ganz im Inneren des größten Rings: nichts zu sehen,
// also keine Kreise im Export; ein Zuschnitt über den Ring zeigt sie.
func TestRingInneresVerraetNichts(t *testing.T) {
	d := beispielDok(t, 900, 700)
	sp := document.Punkt{X: 800, Y: 600}
	tx := document.Text{Ort: document.Pt(40, 30), Inhalt: "GEHEIM", Schriftgrad: 60, Farbe: color.NRGBA{A: 255},
		Spitze: &sp, Blasenform: document.BlaseWolke}
	fuege(t, d, tx)
	kreise, _ := tx.Gedankenkreise()
	if len(kreise) == 0 {
		t.Fatal("keine Kreise")
	}
	k := kreise[0]
	if err := d.SetzeZuschnitt(image.Rect(int(k.Mitte.X)-35, int(k.Mitte.Y)-35, int(k.Mitte.X)+35, int(k.Mitte.Y)+35)); err != nil {
		t.Fatal(err)
	}
	if o := objekteDefs(t, d); strings.Contains(o, "<circle") || strings.Contains(o, "GEHEIM") {
		t.Errorf("Ringinneres zeigt Kreise: %.700s", o)
	}
	if err := d.SetzeZuschnitt(image.Rect(int(k.Mitte.X), int(k.Mitte.Y), int(k.Mitte.X+k.Radius)+2, int(k.Mitte.Y)+3)); err != nil {
		t.Fatal(err)
	}
	if o := objekteDefs(t, d); !strings.Contains(o, "<circle") {
		t.Errorf("Zuschnitt über den Ring ohne Kreise: %.700s", o)
	}
}

// F-1085 (Verify #408 V-2): Eckige Sprechblase, Zuschnitt in der leeren Ecke des Rechtecks um das Dreieck: kein Pfad
// mit Punkten der Unterkante des verborgenen Schilds; ein Zuschnitt über die Spitze zeigt ihn.
func TestDreieckEckeVerraetNichts(t *testing.T) {
	for _, fuell := range []uint8{0, 255} {
		d := beispielDok(t, 400, 300)
		sp := document.Punkt{X: 330, Y: 260}
		tx := document.Text{Ort: document.Pt(40, 30), Inhalt: "GEHEIM", Schriftgrad: 20, Farbe: color.NRGBA{A: 255},
			Hintergrund: color.NRGBA{R: 255, A: fuell}, Spitze: &sp}
		fuege(t, d, tx)
		if err := d.SetzeZuschnitt(image.Rect(280, 70, 320, 110)); err != nil {
			t.Fatal(err)
		}
		if o := objekteDefs(t, d); strings.Contains(o, "<path") || strings.Contains(o, "GEHEIM") {
			t.Errorf("Füllung %d: leere Ecke zeigt das Dreieck: %.500s", fuell, o)
		}
		if err := d.SetzeZuschnitt(image.Rect(320, 250, 340, 270)); err != nil {
			t.Fatal(err)
		}
		if o := objekteDefs(t, d); !strings.Contains(o, "<path") {
			t.Errorf("Füllung %d: Spitze im Zuschnitt ohne Dreieck: %.500s", fuell, o)
		}
	}
}

// F-1088, F-1089 (Verify 2 #408 W-1, W-2): Der Rand der Sichtprüfung an der Spitze ist genau so weit wie das
// Gezeichnete. Ein 1×1-Zuschnitt 3 px neben einem Schenkel (ohne Füllung, Grad 20: Rand 1,6 px) bzw. 3 px neben dem
// gefüllten Dreieck (Grad 150: ohne Strich nur 1 px Rand) zeigt nichts und bringt kein Dreieck in den Export.
func TestSpitzeRandGenau(t *testing.T) {
	for _, fall := range []struct {
		grad  float64
		fuell uint8
	}{{20, 0}, {150, 255}} {
		d := beispielDok(t, 1400, 1100)
		sp := document.Punkt{X: 1300, Y: 1000}
		tx := document.Text{Ort: document.Pt(30, 20), Inhalt: "G", Schriftgrad: fall.grad, Farbe: color.NRGBA{A: 255},
			Hintergrund: color.NRGBA{R: 255, A: fall.fuell}, Spitze: &sp}
		fuege(t, d, tx)
		a, s2, _, ok := tx.Spitzendreieck()
		if !ok {
			t.Fatal("kein Dreieck")
		}
		// Punkt auf dem Schenkel a–Spitze nahe der Spitze, 3,5 px quer nach außen versetzt (weg vom anderen Schenkel).
		e := s2.Minus(a).Mal(1 / s2.Minus(a).Laenge())
		n := document.Pt(e.Y, -e.X)
		_, _, b, _ := tx.Spitzendreieck()
		if n.X*(b.X-a.X)+n.Y*(b.Y-a.Y) > 0 {
			n = n.Mal(-1)
		}
		p := s2.Minus(e.Mal(40)).Plus(n.Mal(3.5))
		x, y := int(math.Floor(p.X)), int(math.Floor(p.Y))
		if err := d.SetzeZuschnitt(image.Rect(x, y, x+1, y+1)); err != nil {
			t.Fatal(err)
		}
		if o := objekteDefs(t, d); strings.Contains(o, "<path") {
			t.Errorf("Grad %.0f Füllung %d: Zuschnitt %d,%d neben der Spitze zeigt das Dreieck: %.400s", fall.grad,
				fall.fuell, x, y, o)
		}
	}
}
