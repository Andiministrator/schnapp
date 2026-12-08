// SPDX-License-Identifier: GPL-3.0-or-later

package export

// Strukturprüfungen der Schreiber (QA 08.12. Q-2/Q-3, Kritik 08.12. K-9): EXIF zurücklesen, APP0 vorn, GIF-Kommentar in
// Teilblöcken, WebP mit EXIF-Chunk.

import (
	"bytes"
	"encoding/binary"
	"image/gif"
	"image/jpeg"
	"strings"
	"testing"

	"github.com/deepteams/webp"

	"github.com/Andiministrator/schnapp/internal/document"
)

// leseExif liest IFD0 (groß-endig, ASCII-Werte) und prüft dabei Aufbau, Reihenfolge und Wortgrenzen.
func leseExif(t *testing.T, b []byte) map[uint16]string {
	t.Helper()
	if len(b) < 8 || string(b[:4]) != "MM\x00\x2a" {
		t.Fatalf("TIFF-Kopf %q", b[:min(8, len(b))])
	}
	be := binary.BigEndian
	ifd := int(be.Uint32(b[4:]))
	n := int(be.Uint16(b[ifd:]))
	m := map[uint16]string{}
	vorher := uint16(0)
	for i := range n {
		e := b[ifd+2+12*i:]
		tag, typ, anz := be.Uint16(e), be.Uint16(e[2:]), int(be.Uint32(e[4:]))
		if typ != 2 || tag <= vorher {
			t.Errorf("Eintrag %d: Tag %#x nach %#x, Typ %d", i, tag, vorher, typ)
		}
		vorher = tag
		var wert []byte
		if anz <= 4 {
			wert = e[8 : 8+anz]
		} else {
			off := int(be.Uint32(e[8:]))
			if off%2 != 0 || off+anz > len(b) {
				t.Errorf("Tag %#x: Versatz %d", tag, off)
				continue
			}
			wert = b[off : off+anz]
		}
		if len(wert) == 0 || wert[len(wert)-1] != 0 {
			t.Errorf("Tag %#x ohne abschließende Null", tag)
			continue
		}
		m[tag] = string(wert[:len(wert)-1])
	}
	if nxt := be.Uint32(b[ifd+2+12*n:]); nxt != 0 {
		t.Errorf("nächste IFD %d", nxt)
	}
	return m
}

func TestAngabenExifStruktur(t *testing.T) {
	for _, e := range []document.Eigenschaften{
		{Autor: "Jo", Copyright: "© 2026 Erika Muster", Beschreibung: "eins\nzwei"}, // kurzer Wert im Eintrag
		{Autor: "Erika Muster", Copyright: "C"},
	} {
		m := leseExif(t, AngabenAus(e, nil).exif())
		for tag, soll := range map[uint16]string{0x010E: e.Beschreibung, 0x013B: e.Autor, 0x8298: e.Copyright} {
			if m[tag] != soll {
				t.Errorf("Tag %#x = %q, will %q", tag, m[tag], soll)
			}
		}
	}
	if AngabenAus(document.Eigenschaften{Titel: "nur Titel"}, nil).exif() != nil {
		t.Error("EXIF ohne Beschreibung, Autor, Copyright")
	}
}

// Ein JPEG mit JFIF-APP0: die Angaben kommen dahinter, APP0 bleibt erstes Segment.
func TestAngabenJpegNachApp0(t *testing.T) {
	var j bytes.Buffer
	if err := jpeg.Encode(&j, testDokument(t).Original(), nil); err != nil {
		t.Fatal(err)
	}
	app0 := []byte{0xFF, 0xE0, 0, 16, 'J', 'F', 'I', 'F', 0, 1, 1, 0, 0, 1, 0, 1, 0, 0}
	mitApp0 := append(append([]byte{0xFF, 0xD8}, app0...), j.Bytes()[2:]...)
	out, err := jpegMitAngaben(mitApp0, testAngaben)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out[2:2+len(app0)], app0) || out[2+len(app0)] != 0xFF || out[3+len(app0)] != 0xE1 {
		t.Errorf("Segmentfolge: % x", out[:min(40, len(out))])
	}
	if _, err := jpeg.Decode(bytes.NewReader(out)); err != nil {
		t.Errorf("JPEG: %v", err)
	}
}

// Ein Kommentar über 255 Byte geht in mehrere Teilblöcke; zusammengesetzt ist er wieder der ganze Text.
func TestAngabenGifTeilbloecke(t *testing.T) {
	a := AngabenAus(document.Eigenschaften{Beschreibung: strings.Repeat("abcdefghij", 60)}, nil)
	b := kodiereMit(t, GIF, a)
	if _, err := gif.Decode(bytes.NewReader(b)); err != nil {
		t.Fatal(err)
	}
	i := bytes.Index(b, []byte{0x21, 0xFE})
	if i < 0 {
		t.Fatal("kein Kommentar")
	}
	var text []byte
	bloecke := 0
	for p := i + 2; b[p] != 0; p += 1 + int(b[p]) {
		text = append(text, b[p+1:p+1+int(b[p])]...)
		bloecke++
	}
	if soll := "Description: " + strings.Repeat("abcdefghij", 60); string(text) != soll || bloecke < 3 {
		t.Errorf("%d Teilblöcke, Text %d Byte", bloecke, len(text))
	}
}

// WebP trägt neben XMP den EXIF-Chunk.
func TestAngabenWebpExif(t *testing.T) {
	b := kodiereMit(t, WEBP, testAngaben)
	if _, err := webp.Decode(bytes.NewReader(b)); err != nil {
		t.Fatal(err)
	}
	i := bytes.Index(b, []byte("EXIF"))
	if i < 0 {
		t.Fatal("kein EXIF-Chunk")
	}
	n := int(binary.LittleEndian.Uint32(b[i+4:]))
	if m := leseExif(t, b[i+8:i+8+n]); m[0x013B] != "Erika Muster" {
		t.Errorf("Artist %q", m[0x013B])
	}
}
