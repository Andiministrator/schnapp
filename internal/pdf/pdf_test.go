// SPDX-License-Identifier: GPL-3.0-or-later

package pdf

import (
	"bytes"
	"compress/zlib"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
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
	if !bytes.Equal(daten[9:15], []byte("%\xe2\xe3\xcf\xd3\n")) {
		t.Fatalf("Binärkennung fehlt: %q", daten[9:15])
	}
	zeilen := strings.Split(string(daten[xref:]), "\n")
	n, _ := strconv.Atoi(strings.Fields(zeilen[1])[1])
	if zeilen[2] != "0000000000 65535 f " {
		t.Fatalf("Eintrag 0: %q", zeilen[2])
	}
	if tr := regexp.MustCompile(`trailer\n<< /Size (\d+) /Root 1 0 R >>`).FindStringSubmatch(string(daten[xref:])); tr == nil || tr[1] != strconv.Itoa(n) {
		t.Fatalf("Trailer passt nicht zu %d Einträgen: %v", n, tr)
	}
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

// pruefeFremd lässt qpdf das PDF prüfen (Kritik f81ecde K-2: Maske und feste Seite auch mit fremdem Leser).
func pruefeFremd(t *testing.T, daten []byte) string {
	t.Helper()
	q, err := exec.LookPath("qpdf")
	if err != nil {
		t.Skip("qpdf nicht installiert")
	}
	datei := filepath.Join(t.TempDir(), "p.pdf")
	if err := os.WriteFile(datei, daten, 0o600); err != nil {
		t.Fatal(err)
	}
	if aus, err := exec.Command(q, "--check", datei).CombinedOutput(); err != nil {
		t.Fatalf("qpdf --check: %v\n%s", err, aus)
	}
	return datei
}

// Kritik f81ecde K-2: feste Seite mit Rand im echten PDF — Bild eingepasst und zentriert, Maske bei nicht quadratischem
// Bild mit richtiger Breite und Höhe, gerastert an der richtigen Stelle.
func TestSchreibeBildFesteSeite(t *testing.T) {
	m := muster(200, 100, true)
	s := Seite{Breite: 300, Hoehe: 220, Rand: 10, DPI: 72} // x 50, y 60: vertauschte Lage fiele auf
	var a bytes.Buffer
	if err := SchreibeBild(&a, m, s); err != nil {
		t.Fatal(err)
	}
	g := lies(t, a.Bytes())
	if !strings.Contains(g.kopf[3], "/MediaBox [0 0 300 220]") || string(g.strom[4]) != "q 200 0 0 100 50 60 cm /Bild Do Q\n" {
		t.Errorf("Seite %q, Inhalt %q", g.kopf[3], g.strom[4])
	}
	if !strings.Contains(g.kopf[6], "/Width 200 /Height 100") || len(g.strom[6]) != 200*100 {
		t.Errorf("Maske %q, %d Byte", g.kopf[6], len(g.strom[6]))
	}
	datei := pruefeFremd(t, a.Bytes())
	programm, err := exec.LookPath("pdftoppm")
	if err != nil {
		t.Skip("pdftoppm nicht installiert")
	}
	aus, err := exec.Command(programm, "-r", "72", "-png", "-singlefile", datei, filepath.Join(filepath.Dir(datei), "r")).CombinedOutput()
	if err != nil {
		t.Fatalf("pdftoppm: %v %s", err, aus)
	}
	f, err := os.Open(filepath.Join(filepath.Dir(datei), "r.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	weiss := func(x, y int) bool {
		c := color.NRGBAModel.Convert(r.At(x, y)).(color.NRGBA)
		return c.R > 250 && c.G > 250 && c.B > 250
	}
	if !weiss(20, 20) || !weiss(280, 200) || !weiss(100, 40) || weiss(60, 100) { // Rand oben links, unten rechts; im Bild (deckende Hälfte)
		t.Errorf("Lage des Bilds stimmt nicht: (20,20) %v, (280,180) %v, (60,100) %v", r.At(20, 20), r.At(280, 180), r.At(60, 100))
	}
}

// Kritik f81ecde K-2: der langsame Weg (kein *image.NRGBA, vormultipliziert) und ein Teilbild mit Min ≠ 0 liefern dieselben
// Pixel wie NRGBA; qpdf liest beides.
func TestSchreibeBildLangsamUndTeilbild(t *testing.T) {
	m := muster(12, 8, true)
	var soll bytes.Buffer
	if err := SchreibeBild(&soll, m, BildSeite(96)); err != nil {
		t.Fatal(err)
	}
	rgba := image.NewRGBA(m.Bounds())
	for y := range 8 {
		for x := range 12 {
			rgba.Set(x, y, m.NRGBAAt(x, y))
		}
	}
	var langsam bytes.Buffer
	if err := SchreibeBild(&langsam, rgba, BildSeite(96)); err != nil {
		t.Fatal(err)
	}
	gs, gl := lies(t, soll.Bytes()), lies(t, langsam.Bytes())
	for i, p := range gs.strom[5] {
		if d := int(p) - int(gl.strom[5][i]); d > 2 || d < -2 { // Vormultiplizieren rundet
			t.Fatalf("langsamer Weg Byte %d: %d statt %d", i, gl.strom[5][i], p)
		}
	}
	if !bytes.Equal(gs.strom[6], gl.strom[6]) {
		t.Error("Maske des langsamen Wegs weicht ab")
	}
	gross := muster(30, 20, true)
	teil := gross.SubImage(image.Rect(5, 4, 17, 12)).(*image.NRGBA)
	var tb bytes.Buffer
	if err := SchreibeBild(&tb, teil, BildSeite(96)); err != nil {
		t.Fatal(err)
	}
	gt := lies(t, tb.Bytes())
	for y := range 8 {
		for x := range 12 {
			c, o := gross.NRGBAAt(5+x, 4+y), 3*(y*12+x)
			if gt.strom[5][o] != c.R || gt.strom[5][o+1] != c.G || gt.strom[5][o+2] != c.B || gt.strom[6][y*12+x] != c.A {
				t.Fatalf("Teilbild (%d,%d) falsch", x, y)
			}
		}
	}
	pruefeFremd(t, tb.Bytes())
}

// fehlerSchreiber scheitert nach n Bytes.
type fehlerSchreiber struct{ n int }

func (f *fehlerSchreiber) Write(p []byte) (int, error) {
	if len(p) > f.n {
		k := f.n
		f.n = 0
		return k, io.ErrShortWrite
	}
	f.n -= len(p)
	return len(p), nil
}

// Kritik f81ecde K-2: Ein Schreibfehler an jeder Stelle kommt als Fehler mit Präfix zurück.
func TestSchreibeBildSchreibfehler(t *testing.T) {
	m := muster(40, 30, true)
	var ganz bytes.Buffer
	if err := SchreibeBild(&ganz, m, BildSeite(96)); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{0, 5, 100, ganz.Len() / 2, ganz.Len() - 1} {
		err := SchreibeBild(&fehlerSchreiber{n: n}, m, BildSeite(96))
		if err == nil || !strings.HasPrefix(err.Error(), "pdf: ") {
			t.Errorf("nach %d Byte: %v", n, err)
		}
	}
}

// Kritik f81ecde K-3, K-5: Mindestseite 3 pt, Höchstseite bei fester Seite, unsinnige Seiten abgelehnt.
func TestSeiteGrenzen(t *testing.T) {
	sb, sh, x, y, w, h := BildSeite(96).Platz(1, 1)
	if sb != MinSeite || sh != MinSeite || w != 0.75 || x != (MinSeite-0.75)/2 || y != x || h != w {
		t.Errorf("1 px: Seite %v × %v, Bild bei %v,%v %v × %v", sb, sh, x, y, w, h)
	}
	sb, sh, _, _, _, _ = Seite{Breite: 20000, Hoehe: 1}.Platz(10, 10)
	if sb != MaxSeite || sh != MinSeite {
		t.Errorf("feste Seite begrenzt: %v × %v", sb, sh)
	}
	for _, s := range []Seite{{Breite: 100}, {Hoehe: 100}, {Breite: 100, Hoehe: 100, Rand: 50}, {Breite: 100, Hoehe: 100, Rand: -1},
		{DPI: -1}, {Breite: math.NaN(), Hoehe: 1}, {DPI: math.Inf(1)}} {
		if err := SchreibeBild(io.Discard, muster(2, 2, false), s); err == nil {
			t.Errorf("Seite %+v angenommen", s)
		}
	}
	var a bytes.Buffer
	if err := SchreibeBild(&a, muster(1, 1, false), BildSeite(96)); err != nil {
		t.Fatal(err)
	}
	if g := lies(t, a.Bytes()); !strings.Contains(g.kopf[3], "/MediaBox [0 0 3 3]") {
		t.Errorf("Mindestseite: %q", g.kopf[3])
	}
}
