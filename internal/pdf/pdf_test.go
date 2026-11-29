// SPDX-License-Identifier: GPL-3.0-or-later

package pdf

import (
	"bytes"
	"compress/zlib"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// muster ist ein kleines Bild mit vier Farbfeldern; halb: die rechte Hälfte halb durchsichtig.
func muster(b, h int, halb bool) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, b, h))
	for y := range h {
		for x := range b {
			c := color.NRGBA{R: uint8(255 * x / b), G: uint8(255 * y / h), B: 40, A: 255}
			if halb && x >= b/2 {
				c.A = 128
			}
			m.SetNRGBA(x, y, c)
		}
	}
	return m
}

// gelesen sind die Objekte eines PDFs nach Nummer (Kopf und entpackter Strom).
type gelesen struct {
	kopf  map[int]string
	strom map[int][]byte
}

// lies prüft den Aufbau: Kopf, Querverweise zeigen genau auf „n 0 obj“, /Length stimmt, Trailer und startxref.
func lies(t *testing.T, daten []byte) gelesen {
	t.Helper()
	if !bytes.HasPrefix(daten, []byte("%PDF-1.4\n")) || !bytes.HasSuffix(daten, []byte("%%EOF\n")) {
		t.Fatalf("Kopf oder Ende fehlt")
	}
	m := regexp.MustCompile(`startxref\n(\d+)\n%%EOF\n$`).FindSubmatch(daten)
	if m == nil {
		t.Fatal("kein startxref")
	}
	xref, _ := strconv.Atoi(string(m[1]))
	if !bytes.HasPrefix(daten[xref:], []byte("xref\n0 ")) {
		t.Fatalf("startxref %d zeigt nicht auf xref", xref)
	}
	zeilen := strings.Split(string(daten[xref:]), "\n")
	n, _ := strconv.Atoi(strings.Fields(zeilen[1])[1])
	g := gelesen{kopf: map[int]string{}, strom: map[int][]byte{}}
	for i := 1; i < n; i++ {
		eintrag := zeilen[2+i]
		if len(eintrag) != 19 { // 20 Byte mit dem Zeilenende (ISO 32000-1 7.5.4)
			t.Fatalf("Querverweis %d hat %d Zeichen: %q", i, len(eintrag), eintrag)
		}
		ort, _ := strconv.Atoi(eintrag[:10])
		an := strconv.Itoa(i) + " 0 obj\n"
		if !bytes.HasPrefix(daten[ort:], []byte(an)) {
			t.Fatalf("Querverweis %d zeigt auf %q", i, daten[ort:ort+12])
		}
		rest := daten[ort+len(an):]
		ende := bytes.Index(rest, []byte("\nendobj\n"))
		if s := bytes.Index(rest, []byte("\nstream\n")); s >= 0 && s < ende {
			kopf := string(rest[:s])
			l, _ := strconv.Atoi(regexp.MustCompile(`/Length (\d+)`).FindStringSubmatch(kopf)[1])
			roh := rest[s+8 : s+8+l]
			if !bytes.HasPrefix(rest[s+8+l:], []byte("\nendstream\nendobj\n")) {
				t.Fatalf("Objekt %d: /Length %d passt nicht", i, l)
			}
			if strings.Contains(kopf, "/FlateDecode") {
				r, err := zlib.NewReader(bytes.NewReader(roh))
				if err != nil {
					t.Fatal(err)
				}
				roh, err = io.ReadAll(r)
				if err != nil {
					t.Fatal(err)
				}
			}
			g.kopf[i], g.strom[i] = kopf, roh
		} else {
			g.kopf[i] = string(rest[:ende])
		}
	}
	return g
}

// ADR-0056 Punkte 1 und 2: Aufbau, Pixel im Strom, keine Metadaten, bytegleich.
func TestSchreibeBildDeckend(t *testing.T) {
	m := muster(30, 20, false)
	var a, b bytes.Buffer
	if err := SchreibeBild(&a, m, BildSeite(96)); err != nil {
		t.Fatal(err)
	}
	if err := SchreibeBild(&b, m, BildSeite(96)); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a.Bytes(), b.Bytes()) {
		t.Error("nicht bytegleich")
	}
	g := lies(t, a.Bytes())
	if len(g.kopf) != 5 || strings.Contains(g.kopf[5], "/SMask") {
		t.Fatalf("deckendes Bild: %d Objekte, Bild %q", len(g.kopf), g.kopf[5])
	}
	if !strings.Contains(g.kopf[3], "/MediaBox [0 0 22.5 15]") {
		t.Errorf("Seite %q", g.kopf[3])
	}
	if string(g.strom[4]) != "q 22.5 0 0 15 0 0 cm /Bild Do Q\n" {
		t.Errorf("Inhalt %q", g.strom[4])
	}
	pix := g.strom[5]
	if len(pix) != 30*20*3 {
		t.Fatalf("Bildstrom %d Byte", len(pix))
	}
	for _, p := range []image.Point{{0, 0}, {29, 0}, {7, 19}} {
		c := m.NRGBAAt(p.X, p.Y)
		o := 3 * (p.Y*30 + p.X)
		if pix[o] != c.R || pix[o+1] != c.G || pix[o+2] != c.B {
			t.Errorf("Pixel %v: %v, soll %v", p, pix[o:o+3], c)
		}
	}
	for _, verboten := range []string{"/Info", "/Producer", "/CreationDate", "/ID", "Metadata", "schnapp"} {
		if bytes.Contains(a.Bytes(), []byte(verboten)) {
			t.Errorf("enthält %q", verboten)
		}
	}
}

// Durchsichtiges bekommt eine Maske mit der Deckung.
func TestSchreibeBildMaske(t *testing.T) {
	m := muster(10, 4, true)
	var a bytes.Buffer
	if err := SchreibeBild(&a, m, BildSeite(96)); err != nil {
		t.Fatal(err)
	}
	g := lies(t, a.Bytes())
	if !strings.Contains(g.kopf[5], "/SMask 6 0 R") || !strings.Contains(g.kopf[6], "/DeviceGray") {
		t.Fatalf("Maske fehlt: %q %q", g.kopf[5], g.kopf[6])
	}
	if g.strom[6][0] != 255 || g.strom[6][9] != 128 {
		t.Errorf("Deckung %v", g.strom[6][:10])
	}
}

// ADR-0056 Punkt 3: feste Seite mit Rand, eingepasst und zentriert, nie über die Auflösung hinaus; lange Bilder werden
// auf MaxSeite verkleinert.
func TestPlatz(t *testing.T) {
	sb, sh, x, y, w, h := A4.Platz(96, 96) // 1 Zoll: passt, bleibt 72 pt
	if sb != A4.Breite || sh != A4.Hoehe || w != 72 || h != 72 || x != (A4.Breite-72)/2 || y != (A4.Hoehe-72)/2 {
		t.Errorf("klein: %v %v %v %v %v %v", sb, sh, x, y, w, h)
	}
	s := A4
	s.Rand = 36
	_, _, x, _, w, h = s.Platz(9600, 4800) // breiter als die Seite: auf die Breite innerhalb des Rands
	if w != A4.Breite-72 || h != w/2 || x != 36 {
		t.Errorf("breit: x %v, %v × %v", x, w, h)
	}
	sb, sh, _, _, w, h = BildSeite(96).Platz(100, 40000) // 30000 pt hoch
	if sh != MaxSeite || h != MaxSeite || w != 75*MaxSeite/30000 || sb != w {
		t.Errorf("lang: Seite %v × %v, Bild %v × %v", sb, sh, w, h)
	}
}

// Ein fremder Leser (pdftoppm aus poppler) rastert das PDF zu denselben Pixeln.
func TestPdftoppmLiestEs(t *testing.T) {
	programm, err := exec.LookPath("pdftoppm")
	if err != nil {
		t.Skip("pdftoppm nicht installiert (poppler-utils)")
	}
	m := image.NewNRGBA(image.Rect(0, 0, 40, 30)) // vier einfarbige Felder: Rasterkanten des Lesers zählen nicht
	for y := range 30 {
		for x := range 40 {
			m.SetNRGBA(x, y, color.NRGBA{R: uint8(200 * (x / 20)), G: uint8(180 * (y / 15)), B: 60, A: 255})
		}
	}
	dir := t.TempDir()
	datei := filepath.Join(dir, "bild.pdf")
	var a bytes.Buffer
	if err := SchreibeBild(&a, m, BildSeite(72)); err != nil { // 1 px = 1 pt: bei 72 dpi gerastert pixelgleich
		t.Fatal(err)
	}
	if err := os.WriteFile(datei, a.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	aus, err := exec.Command(programm, "-r", "72", "-png", "-singlefile", datei, filepath.Join(dir, "r")).CombinedOutput()
	if err != nil {
		t.Fatalf("pdftoppm: %v %s", err, aus)
	}
	f, err := os.Open(filepath.Join(dir, "r.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if r.Bounds().Size() != image.Pt(40, 30) {
		t.Fatalf("Größe %v", r.Bounds().Size())
	}
	for _, p := range []image.Point{{5, 5}, {35, 5}, {5, 25}, {35, 25}} {
		got := color.NRGBAModel.Convert(r.At(p.X, p.Y)).(color.NRGBA)
		soll := m.NRGBAAt(p.X, p.Y)
		if d := abs(int(got.R)-int(soll.R)) + abs(int(got.G)-int(soll.G)) + abs(int(got.B)-int(soll.B)); d > 3 {
			t.Errorf("Pixel %v: %v, soll %v", p, got, soll)
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// Ein leeres Bild ist ein Fehler mit Präfix.
func TestSchreibeBildLeer(t *testing.T) {
	err := SchreibeBild(io.Discard, image.NewNRGBA(image.Rect(0, 0, 0, 5)), BildSeite(96))
	if err == nil || !strings.HasPrefix(err.Error(), "pdf: ") {
		t.Errorf("Fehler %v", err)
	}
}
