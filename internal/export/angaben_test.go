// SPDX-License-Identifier: GPL-3.0-or-later

package export

// ADR-0077 Punkt 5: Angaben im Export — nur mit Kästchen, je Format in der üblichen Form, sonst Byte für Byte wie
// bisher; nie Pfade, Rechner- oder Programmnamen.

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"hash/crc32"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"os/exec"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/deepteams/webp"

	"github.com/Andiministrator/schnapp/internal/document"
)

var testAngaben = AngabenAus(document.Eigenschaften{Titel: "Mein Titel <&>", Autor: "Erika Muster",
	Copyright: "© 2026 Erika Muster", Beschreibung: "Zeile eins\nZeile zwei"}, []string{"rot", " ", "Fluss & Brücke"})

var alleFormate = []Format{PNG, JPG, SVG, PDF, GIF, WEBP}

func kodiereMit(t *testing.T, f Format, a *Angaben) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := Kodiere(testDokument(t), nil, f, &buf, Optionen{Angaben: a}); err != nil {
		t.Fatalf("%v: %v", f, err)
	}
	return buf.Bytes()
}

// Ohne Kästchen (nil) und mit leeren Angaben ist jeder Export Byte für Byte wie bisher.
func TestAngabenLeerAendernNichts(t *testing.T) {
	leer := AngabenAus(document.Eigenschaften{Titel: " \x01 "}, []string{"", "\t"})
	if !leer.Leer() || !(*Angaben)(nil).Leer() || testAngaben.Leer() {
		t.Fatalf("Leer: %v %v", leer.Leer(), testAngaben.Leer())
	}
	for _, f := range alleFormate {
		ohne := kodiereMit(t, f, nil)
		if mit := kodiereMit(t, f, leer); !bytes.Equal(ohne, mit) {
			t.Errorf("%v: leere Angaben ändern die Datei", f)
		}
		if mit := kodiereMit(t, f, testAngaben); bytes.Equal(ohne, mit) {
			t.Errorf("%v: Angaben fehlen in der Datei", f)
		}
	}
}

// Jedes Format bleibt lesbar und trägt die Angaben in seiner Form; keine Spur von Pfad, Rechner, Benutzer, Programm.
func TestAngabenJeFormat(t *testing.T) {
	daten := map[Format][]byte{}
	for _, f := range alleFormate {
		daten[f] = kodiereMit(t, f, testAngaben)
	}
	// PNG: iTXt mit gültiger Prüfsumme, XMP; das Bild ist lesbar.
	if _, err := png.Decode(bytes.NewReader(daten[PNG])); err != nil {
		t.Errorf("PNG: %v", err)
	}
	texte := pngTexte(t, daten[PNG])
	for k, v := range map[string]string{"Title": "Mein Titel <&>", "Author": "Erika Muster",
		"Copyright": "© 2026 Erika Muster", "Description": "Zeile eins\nZeile zwei"} {
		if texte[k] != v {
			t.Errorf("PNG iTXt %s = %q, will %q", k, texte[k], v)
		}
	}
	pruefeXMP(t, "PNG", []byte(texte["XML:com.adobe.xmp"]))
	// JPEG: APP1 EXIF und XMP; lesbar.
	if _, err := jpeg.Decode(bytes.NewReader(daten[JPG])); err != nil {
		t.Errorf("JPG: %v", err)
	}
	if !bytes.Contains(daten[JPG], []byte("Exif\x00\x00MM\x00\x2a")) || !bytes.Contains(daten[JPG], []byte("Erika Muster\x00")) {
		t.Error("JPG ohne EXIF mit Artist")
	}
	if i := bytes.Index(daten[JPG], []byte("http://ns.adobe.com/xap/1.0/\x00")); i < 0 {
		t.Error("JPG ohne XMP")
	} else {
		l := int(binary.BigEndian.Uint16(daten[JPG][i-2 : i]))
		pruefeXMP(t, "JPG", daten[JPG][i+29:i-2+l])
	}
	// GIF: Kommentar, lesbar.
	if _, err := gif.Decode(bytes.NewReader(daten[GIF])); err != nil {
		t.Errorf("GIF: %v", err)
	}
	if !bytes.Contains(daten[GIF], []byte("Title: Mein Titel <&>\nAuthor: Erika Muster")) ||
		!bytes.Contains(daten[GIF], []byte("Keywords: rot, Fluss & Brücke")) {
		t.Error("GIF ohne Kommentar")
	}
	// WebP: VP8X mit XMP-Chunk, lesbar.
	if _, err := webp.Decode(bytes.NewReader(daten[WEBP])); err != nil {
		t.Errorf("WebP: %v", err)
	}
	if !bytes.Contains(daten[WEBP], []byte("VP8X")) || !bytes.Contains(daten[WEBP], []byte("XMP ")) {
		t.Error("WebP ohne VP8X/XMP")
	} else {
		i := bytes.Index(daten[WEBP], []byte("XMP "))
		n := int(binary.LittleEndian.Uint32(daten[WEBP][i+4 : i+8]))
		pruefeXMP(t, "WebP", daten[WEBP][i+8:i+8+n])
	}
	// PDF: /Info mit UTF-16-Text, /Metadata im Katalog.
	pdfText := string(daten[PDF])
	for _, soll := range []string{"/Title " + utf16Hex("Mein Titel <&>"), "/Author " + utf16Hex("Erika Muster"),
		"/Subject " + utf16Hex("Zeile eins\nZeile zwei"), "/Keywords " + utf16Hex("rot, Fluss & Brücke"),
		"/Metadata ", "/Type /Metadata /Subtype /XML", "/Info "} {
		if !strings.Contains(pdfText, soll) {
			t.Errorf("PDF ohne %q", soll)
		}
	}
	if q, err := exec.LookPath("qpdf"); err == nil {
		f := t.TempDir() + "/a.pdf"
		if err := os.WriteFile(f, daten[PDF], 0o600); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command(q, "--check", f).CombinedOutput(); err != nil {
			t.Errorf("qpdf --check: %v\n%s", err, out)
		}
	}
	// SVG: gültiges XML, title, desc, metadata.
	if err := xml.Unmarshal(daten[SVG], new(struct{})); err != nil {
		t.Errorf("SVG kein XML: %v", err)
	}
	for _, soll := range []string{"<title>Mein Titel &lt;&amp;&gt;</title>", "<desc>Zeile eins&#xA;Zeile zwei</desc>", "<dc:creator>"} {
		if !strings.Contains(string(daten[SVG]), soll) {
			t.Errorf("SVG ohne %q", soll)
		}
	}
	// Spuren (Kernprinzip 3).
	spuren := []string{"/home", "/tmp", "schnapp", "Schnapp", "CreatorTool", "CreateDate", "ModifyDate", "Producer"}
	if hn, err := os.Hostname(); err == nil && len(hn) > 3 {
		spuren = append(spuren, hn)
	}
	if u := os.Getenv("USER"); len(u) > 3 {
		spuren = append(spuren, u)
	}
	for f, b := range daten {
		for _, s := range spuren {
			if bytes.Contains(b, []byte(s)) {
				t.Errorf("%v enthält %q", f, s)
			}
		}
	}
}

// pngTexte liest die iTXt-Blöcke (unkomprimiert) und prüft ihre Prüfsumme.
func pngTexte(t *testing.T, b []byte) map[string]string {
	t.Helper()
	m := map[string]string{}
	for i := 8; i+12 <= len(b); {
		n := int(binary.BigEndian.Uint32(b[i:]))
		typ := string(b[i+4 : i+8])
		inhalt := b[i+8 : i+8+n]
		if crc32.ChecksumIEEE(b[i+4:i+8+n]) != binary.BigEndian.Uint32(b[i+8+n:]) {
			t.Errorf("Block %s: Prüfsumme falsch", typ)
		}
		if typ == "iTXt" {
			k, rest, _ := bytes.Cut(inhalt, []byte{0})
			if !bytes.HasPrefix(rest, []byte{0, 0, 0, 0}) {
				t.Errorf("iTXt %s: Kopf %v", k, rest[:4])
			}
			m[string(k)] = string(rest[4:])
		}
		i += 12 + n
	}
	return m
}

func pruefeXMP(t *testing.T, name string, x []byte) {
	t.Helper()
	if err := xml.Unmarshal(x, new(struct{})); err != nil {
		t.Errorf("%s: XMP kein XML: %v", name, err)
	}
	for _, soll := range []string{"<dc:title>", "Mein Titel &lt;&amp;&gt;", "<dc:creator><rdf:Seq><rdf:li>Erika Muster",
		"<dc:rights>", "<dc:description>", "<rdf:li>Fluss &amp; Brücke</rdf:li>"} {
		if !bytes.Contains(x, []byte(soll)) {
			t.Errorf("%s: XMP ohne %q", name, soll)
		}
	}
}

func utf16Hex(s string) string {
	var b strings.Builder
	b.WriteString("<FEFF")
	for _, e := range utf16.Encode([]rune(s)) {
		b.WriteString(strings.ToUpper(hex4(e)))
	}
	return b.String() + ">"
}

func hex4(e uint16) string {
	const z = "0123456789abcdef"
	return string([]byte{z[e>>12], z[e>>8&15], z[e>>4&15], z[e&15]})
}

// Viele Schlagworte: Das XMP passt in ein JPEG-Segment, überzählige Schlagworte fallen weg.
func TestAngabenXMPGrenze(t *testing.T) {
	var viele []string
	for range 5000 {
		viele = append(viele, strings.Repeat("w", 40))
	}
	a := AngabenAus(document.Eigenschaften{Titel: "T"}, viele)
	if n := len(a.xmp()); n > maxXMP+200 {
		t.Errorf("XMP %d Byte", n)
	}
	if _, err := jpeg.Decode(bytes.NewReader(kodiereMit(t, JPG, a))); err != nil {
		t.Errorf("JPG mit vielen Schlagworten: %v", err)
	}
	// F-1640: auch GIF-Kommentar, PDF-/Keywords und SVG bleiben begrenzt (vorher rund 210 KB bzw. 800 KB)
	if n := len(strings.Join(a.Schlagworte, ", ")); n > maxSchlagworte || n < maxSchlagworte-100 {
		t.Errorf("Schlagworte %d Byte, Grenze %d", n, maxSchlagworte)
	}
	for _, f := range []Format{GIF, PDF, SVG} {
		if d := len(kodiereMit(t, f, a)) - len(kodiereMit(t, f, nil)); d > 2*maxSchlagworte+maxXMP+20000 {
			t.Errorf("%v: %d Byte Angaben", f, d)
		}
	}
}
