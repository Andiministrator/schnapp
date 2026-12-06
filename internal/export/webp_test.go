// SPDX-License-Identifier: GPL-3.0-or-later

package export

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"golang.org/x/image/webp"
)

// webpTestbild hat Flächen, feine Muster, Rauschen und halbdurchsichtige Pixel.
func webpTestbild() *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, 97, 61))
	x := uint32(7)
	for y := range 61 {
		for i := range 97 {
			x = x*1664525 + 1013904223
			c := color.NRGBA{R: uint8(i * 2), G: uint8(y * 4), B: uint8(x >> 24), A: 255}
			if i < 20 {
				c = color.NRGBA{R: 240, G: 240, B: 242, A: 255}
			}
			if y > 50 {
				c.A = uint8(40 + i) // halbdurchsichtig
			}
			m.SetNRGBA(i, y, c)
		}
	}
	return m
}

// ADR-0068 Nachtrag 1 Punkt 2: Format, Endung, MIME und Filterindex.
func TestWebPFormat(t *testing.T) {
	if f, ok := AusEndung("bild.WEBP"); !ok || f != WEBP {
		t.Errorf("Endung: %v %v", f, ok)
	}
	if WEBP.Endung() != ".webp" || WEBP.MIME() != "image/webp" || AusIndex(5) != WEBP || len(Formate) != 6 {
		t.Errorf("Endung %q, MIME %q, Index 5 %v, %d Formate", WEBP.Endung(), WEBP.MIME(), AusIndex(5), len(Formate))
	}
	if f, ziel, an := Waehle("/x/bild", WEBP); f != WEBP || ziel != "/x/bild.webp" || !an {
		t.Errorf("Waehle: %v %q %v", f, ziel, an)
	}
}

// Verlustfrei (Voreinstellung, auch Kommandozeile und MCP): jedes Pixel samt Deckung kommt so zurück, wie es ging;
// ohne Metadaten-Blöcke.
func TestWebPVerlustfrei(t *testing.T) {
	m := webpTestbild()
	var b bytes.Buffer
	if err := Kodiere(nil, m, WEBP, &b, Optionen{}); err != nil {
		t.Fatal(err)
	}
	for _, block := range []string{"EXIF", "XMP ", "ICCP"} {
		if bytes.Contains(b.Bytes(), []byte(block)) {
			t.Errorf("Block %q in der Datei", block)
		}
	}
	g, err := webp.Decode(bytes.NewReader(b.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	for y := range 61 {
		for x := range 97 {
			// Verglichen wird vormultipliziert in 8 Bit: So rechnen Renderer und Mischung. Der Kodierer liest das Bild
			// vormultipliziert; ein halbdurchsichtiges Pixel kann deshalb ohne Vormultiplikation um eine Stufe
			// abweichen ({50 228 1 65} und {50 228 0 65} sind vormultipliziert gleich), deckende stimmen genau.
			w := color.RGBAModel.Convert(m.NRGBAAt(x, y)).(color.RGBA)
			n := color.RGBAModel.Convert(g.At(x, y)).(color.RGBA)
			if n != w {
				t.Fatalf("Pixel (%d, %d): %v, Soll %v", x, y, n, w)
			}
		}
	}
}

// Mit Qualität: lesbar, kleiner bei kleiner Qualität, Deckung bleibt (Alpha verlustfrei).
func TestWebPQualitaet(t *testing.T) {
	m := webpTestbild()
	groesse := func(q int) (int, image.Image) {
		var b bytes.Buffer
		if err := Kodiere(nil, m, WEBP, &b, Optionen{WebPQualitaet: q}); err != nil {
			t.Fatal(err)
		}
		g, err := webp.Decode(bytes.NewReader(b.Bytes()))
		if err != nil {
			t.Fatalf("Qualität %d: %v", q, err)
		}
		return b.Len(), g
	}
	n10, g := groesse(10)
	n95, _ := groesse(95)
	if n10 >= n95 {
		t.Errorf("Qualität 10 nicht kleiner: %d gegen %d", n10, n95)
	}
	if _, _, _, a := g.At(5, 55).RGBA(); a>>8 != uint32(m.NRGBAAt(5, 55).A) {
		t.Errorf("Deckung bei Qualität 10: %d, Soll %d", a>>8, m.NRGBAAt(5, 55).A)
	}
	if n, _ := groesse(500); n <= 0 { // über 100 begrenzt, kein Fehler
		t.Error("Qualität 500")
	}
}

// Die Ausgabe liest auch libwebp (dwebp; in der CI installiert, Paket webp).
func TestWebPMitDwebp(t *testing.T) {
	dwebp, err := exec.LookPath("dwebp")
	if err != nil {
		t.Skip("dwebp fehlt (die CI installiert es)")
	}
	dir := t.TempDir()
	for _, q := range []int{0, 60} {
		var b bytes.Buffer
		if err := Kodiere(nil, webpTestbild(), WEBP, &b, Optionen{WebPQualitaet: q}); err != nil {
			t.Fatal(err)
		}
		ein, aus := filepath.Join(dir, "a.webp"), filepath.Join(dir, "a.png")
		if err := os.WriteFile(ein, b.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command(dwebp, ein, "-o", aus).CombinedOutput(); err != nil {
			t.Fatalf("dwebp, Qualität %d: %v\n%s", q, err, out)
		}
		f, err := os.Open(aus)
		if err != nil {
			t.Fatal(err)
		}
		p, err := png.Decode(f)
		f.Close()
		if err != nil || p.Bounds().Size() != image.Pt(97, 61) {
			t.Fatalf("dwebp-Ausgabe, Qualität %d: %v %v", q, err, p)
		}
	}
}

// Sitzungs-Kritik B-3: über 16383 px je Seite ein eigener Fehler statt des rohen Texts des Kodierers.
func TestWebPZuGross(t *testing.T) {
	var b bytes.Buffer
	err := Kodiere(nil, image.NewNRGBA(image.Rect(0, 0, MaxWebPSeite+1, 2)), WEBP, &b, Optionen{})
	if !errors.Is(err, ErrWebPZuGross) || b.Len() != 0 {
		t.Errorf("Fehler %v, %d B", err, b.Len())
	}
	if err := Kodiere(nil, image.NewNRGBA(image.Rect(0, 0, 3, MaxWebPSeite)), WEBP, &b, Optionen{}); err != nil {
		t.Errorf("an der Grenze: %v", err)
	}
}
