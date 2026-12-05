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
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/render"
)

// alleEffekte sind Rahmen, Ecken und Schatten zugleich (ADR-0060).
var alleEffekte = document.Bildeffekte{Rahmen: 3, RahmenFarbe: color.NRGBA{R: 0x33, G: 0x44, B: 0x55, A: 0xFF},
	Ecken: 8, Schatten: document.Schatten{An: true, Winkel: 135, Laenge: 4, Weich: 6, Farbe: color.NRGBA{A: 128}}}

func effektDok(t *testing.T, e document.Bildeffekte) *document.Dokument {
	t.Helper()
	d := beispielDok(t, 40, 30)
	if err := d.SetzeBildeffekte(e); err != nil {
		t.Fatal(err)
	}
	return d
}

// ADR-0060 Punkt 8: Mit Effekten schreibt die Arbeitsdatei Version 8 und die drei Attribute; Lesen gibt sie zurück.
func TestBildeffekteRundlauf(t *testing.T) {
	d := effektDok(t, alleEffekte)
	sichtbar, err := render.Bild(d)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := SchreibeArbeitsdatei(&buf, d, sichtbar, Metadaten{}); err != nil {
		t.Fatal(err)
	}
	svg := string(svgArbeitsdatei(d, Metadaten{}))
	for _, soll := range []string{`s:format="8"`, `s:rahmen="3 #334455ff"`, `s:ecken="8"`,
		`s:bildschatten="135 4 6 #00000080"`} {
		if !strings.Contains(svg, soll) {
			t.Errorf("fehlt %s in %s", soll, svg)
		}
	}
	g, err := LeseArbeitsdatei(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if got := g.Dokument.Bildeffekte(); got != alleEffekte {
		t.Errorf("gelesen %+v, soll %+v", got, alleEffekte)
	}
	if g.Dokument.KannRueckgaengig() {
		t.Error("Lesen hinterlässt einen Rückgängig-Schritt")
	}
	// Das sichtbare Bild hat die Effektgröße: 40×30 + 2·3 Rahmen + Schatten nach rechts unten.
	bild, err := png.Decode(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if bild.Bounds().Size() != d.AusgabeGroesse() || d.AusgabeGroesse() == d.Groesse() {
		t.Errorf("sichtbares Bild %v, Ausgabe %v, Ansicht %v", bild.Bounds().Size(), d.AusgabeGroesse(), d.Groesse())
	}
	a, err := LeseAngaben(bytes.NewReader(AngabenSVG(d)))
	if err != nil || a.Effekte != alleEffekte {
		t.Fatalf("Angaben %+v, %v", a, err)
	}
}

// Ohne Effekte bleibt die Version, wie sie war; jeder Effekt allein hebt auf 8.
func TestBildeffekteVersion(t *testing.T) {
	if v := dokumentVersion(effektDok(t, document.Bildeffekte{})); v != 1 {
		t.Errorf("ohne Effekte Version %d", v)
	}
	for _, e := range []document.Bildeffekte{{Rahmen: 1, RahmenFarbe: color.NRGBA{A: 255}}, {Ecken: 1},
		{Schatten: alleEffekte.Schatten}} {
		if v := dokumentVersion(effektDok(t, e)); v != versionEffekte {
			t.Errorf("%+v: Version %d", e, v)
		}
	}
}

// ADR-0060 Punkt 8: Ungültige Werte und Effekte in älteren Versionen gelten als nicht gesetzt, nicht als Schaden.
func TestBildeffekteLesenUngueltig(t *testing.T) {
	for _, fall := range []struct {
		attr string
		soll document.Bildeffekte
	}{
		{`s:rahmen="3 #334455ff"`, document.Bildeffekte{Rahmen: 3, RahmenFarbe: color.NRGBA{0x33, 0x44, 0x55, 0xFF}}},
		{`s:rahmen="0 #334455ff"`, document.Bildeffekte{}},
		{`s:rahmen="501 #334455ff"`, document.Bildeffekte{}},
		{`s:rahmen="3"`, document.Bildeffekte{}},
		{`s:rahmen="3 rot"`, document.Bildeffekte{}},
		{`s:rahmen="+3 #334455ff"`, document.Bildeffekte{}},
		{`s:rahmen="3 #334455ff 9"`, document.Bildeffekte{}},
		{`s:ecken="4000"`, document.Bildeffekte{Ecken: 4000}},
		{`s:ecken="4001"`, document.Bildeffekte{}},
		{`s:ecken="-1"`, document.Bildeffekte{}},
		{`s:bildschatten="90 2 0 #ff000080"`, document.Bildeffekte{Schatten: document.Schatten{An: true, Winkel: 90,
			Laenge: 2, Farbe: color.NRGBA{R: 255, A: 128}}}},
		{`s:bildschatten="90 2001 0 #ff000080"`, document.Bildeffekte{}},
	} {
		for _, version := range []int{versionEffekte - 1, versionEffekte} {
			d := beispielDok(t, 4, 3)
			svg := strings.Replace(string(svgArbeitsdatei(d, Metadaten{})), `<s:ansicht `, `<s:ansicht `+fall.attr+` `, 1)
			svg = strings.Replace(svg, `s:format="1"`, `s:format="`+itoa(version)+`"`, 1)
			in, err := leseSVG(strings.NewReader(svg))
			if err != nil {
				t.Fatalf("%s v%d: %v", fall.attr, version, err)
			}
			soll := fall.soll
			if version < versionEffekte {
				soll = document.Bildeffekte{}
			}
			if in.effekte != soll {
				t.Errorf("%s v%d: %+v, soll %+v", fall.attr, version, in.effekte, soll)
			}
		}
	}
}

func itoa(v int) string { return string(rune('0' + v)) }

// ADR-0060 Punkt 7: Der SVG-Export zeigt dieselben Pixel wie der Renderer (gerastert mit rsvg-convert), für jeden Effekt
// allein und alle zusammen, auch mit Skala.
func TestExportSVGBildeffekteGerastert(t *testing.T) {
	rsvg, err := exec.LookPath("rsvg-convert")
	if err != nil {
		t.Skip("rsvg-convert nicht installiert")
	}
	faelle := []document.Bildeffekte{
		alleEffekte,
		{Rahmen: 5, RahmenFarbe: color.NRGBA{R: 200, A: 255}},
		{Ecken: 10},
		{Rahmen: 6, RahmenFarbe: color.NRGBA{G: 150, A: 200}, Ecken: 4}, // Radius kleiner als der Rahmen: innen eckig
		{Schatten: document.Schatten{An: true, Winkel: 45, Laenge: 5, Weich: 0, Farbe: color.NRGBA{B: 200, A: 255}}},
	}
	for i, e := range faelle {
		for _, skala := range []int{100, 200} {
			d := effektDok(t, e)
			if err := d.SetzeSkala(document.SkalaProzent(skala)); err != nil {
				t.Fatal(err)
			}
			fuege(t, d, document.Kasten{Bereich: document.R(document.Pt(-5, -5), document.Pt(12, 10)),
				Fuellung: color.NRGBA{R: 255, G: 200, A: 255}})
			var buf bytes.Buffer
			if err := ExportiereSVG(&buf, d); err != nil {
				t.Fatal(err)
			}
			ordner := t.TempDir()
			svg, pngPfad := filepath.Join(ordner, "a.svg"), filepath.Join(ordner, "a.png")
			if err := os.WriteFile(svg, buf.Bytes(), 0o600); err != nil {
				t.Fatal(err)
			}
			if out, err := exec.Command(rsvg, "-o", pngPfad, svg).CombinedOutput(); err != nil {
				t.Fatalf("rsvg-convert: %v %s", err, out)
			}
			f, err := os.Open(pngPfad)
			if err != nil {
				t.Fatal(err)
			}
			gerastert, err := png.Decode(f)
			f.Close()
			if err != nil {
				t.Fatal(err)
			}
			soll, err := render.Bild(d)
			if err != nil {
				t.Fatal(err)
			}
			if gerastert.Bounds().Size() != soll.Bounds().Size() {
				t.Fatalf("Fall %d/%d: Größe %v, soll %v", i, skala, gerastert.Bounds(), soll.Bounds())
			}
			schlimmst, bei, summe := 0, image.Point{}, 0
			for y := 0; y < soll.Bounds().Dy(); y++ {
				for x := 0; x < soll.Bounds().Dx(); x++ {
					g := color.NRGBAModel.Convert(gerastert.At(x, y)).(color.NRGBA)
					s := soll.NRGBAAt(x, y)
					diffs := []int{int(g.A) - int(s.A)}
					if s.A > 64 && g.A > 64 {
						diffs = append(diffs, int(g.R)-int(s.R), int(g.G)-int(s.G), int(g.B)-int(s.B))
					}
					for _, dd := range diffs {
						dd = max(dd, -dd)
						summe += dd
						if dd > schlimmst {
							schlimmst, bei = dd, image.Pt(x, y)
						}
					}
				}
			}
			// Einzelne Pixel weichen ab: an der Fuge zwischen Rahmen und Bild deckt rsvg jede Ebene für sich geglättet
			// (zwei Kanten übereinander decken nicht ganz), der Schatten ist dort ein echter Gauß statt dreier Kästen.
			// Bei 200 % wiederholt der Renderer Pixel (ADR-0059 Nachtrag 3), rsvg zeichnet die Kanten glatt: dort nur
			// das Mittel.
			mittel := float64(summe) / float64(soll.Bounds().Dx()*soll.Bounds().Dy())
			if skala == 100 && (schlimmst > 64 || mittel > 2) || mittel > 6 {
				t.Errorf("Fall %d, Skala %d: größte Abweichung %d bei %v, Mittel %.2f", i, skala, schlimmst, bei, mittel)
			}
		}
	}
}

// K-1 (Kritik 88ed9135): Der Schatten des SVG-Exports wird erst versetzt, dann weichgezeichnet; sonst fehlt oben und
// links, was die Unschärfe außerhalb der Filterfläche hätte. Ein halbdurchsichtiger Rahmen zeigt den Schatten darunter.
func TestExportSVGBildschattenUntenLinks(t *testing.T) {
	rsvg, err := exec.LookPath("rsvg-convert")
	if err != nil {
		t.Skip("rsvg-convert nicht installiert")
	}
	d := beispielDok(t, 200, 120)
	if err := d.SetzeBildeffekte(document.Bildeffekte{Rahmen: 20, RahmenFarbe: color.NRGBA{R: 255, G: 255, B: 255, A: 100},
		Schatten: document.Schatten{An: true, Winkel: 135, Laenge: 12, Weich: 4, Farbe: color.NRGBA{A: 255}}}); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	if strings.Index(buf.String(), "<feOffset") > strings.Index(buf.String(), "<feGaussianBlur") {
		t.Error("feOffset steht hinter feGaussianBlur")
	}
	ordner := t.TempDir()
	svg, pngPfad := filepath.Join(ordner, "a.svg"), filepath.Join(ordner, "a.png")
	if err := os.WriteFile(svg, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(rsvg, "-o", pngPfad, svg).CombinedOutput(); err != nil {
		t.Fatalf("rsvg-convert: %v %s", err, out)
	}
	f, err := os.Open(pngPfad)
	if err != nil {
		t.Fatal(err)
	}
	gerastert, err := png.Decode(f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	soll, err := render.Bild(d)
	if err != nil {
		t.Fatal(err)
	}
	ansicht := image.Rectangle{Max: d.Groesse()}.Add(d.EffektVersatz())
	ab := 0
	for y := 0; y < soll.Bounds().Dy(); y++ {
		for x := 0; x < soll.Bounds().Dx(); x++ {
			if (image.Point{x, y}).In(ansicht) {
				continue
			}
			g := color.NRGBAModel.Convert(gerastert.At(x, y)).(color.NRGBA)
			s := soll.NRGBAAt(x, y)
			for _, dd := range []int{int(g.A) - int(s.A), int(g.R) - int(s.R)} {
				if max(dd, -dd) > 32 {
					ab++
				}
			}
		}
	}
	if ab > 0 {
		t.Errorf("%d Werte außerhalb der Ansicht weichen über 32 ab", ab)
	}
}

// ADR-0060 Nachtrag 7 Punkt 4: Während eines Zugs über die Bildeffekte tragen Angaben (Rettungskopie) und Version den
// Stand davor, wie bei ObjekteOhneZug (F-409).
func TestBildeffekteImZugNichtGeschrieben(t *testing.T) {
	d := effektDok(t, document.Bildeffekte{})
	if err := d.BeginneEffektZug(); err != nil {
		t.Fatal(err)
	}
	if err := d.EffektZugSetze(alleEffekte); err != nil {
		t.Fatal(err)
	}
	if v := dokumentVersion(d); v != 1 {
		t.Errorf("Version %d im Zug", v)
	}
	a, err := LeseAngaben(bytes.NewReader(AngabenSVG(d)))
	if err != nil || !a.Effekte.Leer() {
		t.Fatalf("Angaben im Zug %+v, %v", a.Effekte, err)
	}
	_ = d.BeendeZug()
	if a, _ := LeseAngaben(bytes.NewReader(AngabenSVG(d))); a.Effekte != alleEffekte {
		t.Errorf("Angaben nach dem Zug %+v", a.Effekte)
	}
	// Mit Effekten vor dem Zug (Version 8 auch ohne ihn): die Werte von davor, nicht die des Zugs.
	_ = d.BeginneEffektZug()
	neu := alleEffekte
	neu.Rahmen++
	_ = d.EffektZugSetze(neu)
	if a, _ := LeseAngaben(bytes.NewReader(AngabenSVG(d))); a.Effekte != alleEffekte {
		t.Errorf("Angaben im zweiten Zug %+v", a.Effekte)
	}
	_ = d.BrecheZugAb()
}
