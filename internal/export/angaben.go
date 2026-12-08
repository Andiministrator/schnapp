// SPDX-License-Identifier: GPL-3.0-or-later

package export

// Angaben zum Bild im Export (ADR-0077 Punkt 5): nur mit „Include metadata“, nur Titel, Autor, Copyright,
// Beschreibung und Schlagworte, je Format in der üblichen Form. Nie Pfade, Rechner-, Benutzer- oder Programmnamen,
// Zeiten oder Geräte (Kernprinzip 3).

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"hash/crc32"
	"strings"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Angaben sind die Metadaten, die ein Export schreiben darf.
type Angaben struct {
	document.Eigenschaften
	Schlagworte []string
}

// Leer meldet, ob nichts zu schreiben ist; dann ist der Export Byte für Byte wie ohne Angaben.
func (a *Angaben) Leer() bool {
	if a == nil || !a.Eigenschaften.Leer() {
		return a == nil
	}
	for _, s := range a.Schlagworte {
		if strings.TrimSpace(s) != "" {
			return false
		}
	}
	return true
}

// AngabenAus bildet die Angaben aus den Eigenschaften eines Dokuments und den Schlagworten seiner Arbeitsdatei.
// Eigenschaften werden bereinigt (Steuerzeichen, Rand), Schlagworte ohne Steuerzeichen und ohne leere; Schlagworte,
// die über maxSchlagworte hinausgingen, fallen weg (in jedem Format dieselben, F-1640).
func AngabenAus(e document.Eigenschaften, schlagworte []string) *Angaben {
	a := &Angaben{Eigenschaften: e.Bereinige()}
	summe := 0
	for _, s := range schlagworte {
		if s = (document.Eigenschaften{Titel: s}).Bereinige().Titel; s != "" {
			if summe += len(s) + 2; summe > maxSchlagworte {
				break
			}
			a.Schlagworte = append(a.Schlagworte, s)
		}
	}
	return a
}

// maxSchlagworte begrenzt die Schlagworte eines Exports (Byte, je Schlagwort zwei für das Trennzeichen „, “): Sie
// gehen in GIF-Kommentar und PDF-/Keywords als ein Text, im PDF als UTF-16 (ASCII doppelt so viele Byte, im
// Hex-String vierfach so viele Zeichen); 16 000 Byte halten den String unter der üblichen Grenze von 32 767 Byte für
// PDF-Strings (F-1640, ADR-0077 Nachtrag 2).
const maxSchlagworte = 16000

// maxXMP begrenzt das XMP-Paket so, dass es in ein JPEG-Segment passt (65533 Byte Nutzlast abzüglich der Kennung).
// Schlagworte, die nicht mehr passen, fallen weg; die vier Eigenschaften passen immer (höchstens rund 10 000 Byte).
const maxXMP = 60000

// rdfInhalt schreibt die Beschreibung in RDF/Dublin Core (ohne Paketrahmen): für XMP und für das SVG.
func (a *Angaben) rdfInhalt(grenze int) string {
	var b strings.Builder
	esc := func(s string) string {
		var e bytes.Buffer
		xml.EscapeText(&e, []byte(s))
		return e.String()
	}
	b.WriteString(`<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#"><rdf:Description rdf:about="" xmlns:dc="http://purl.org/dc/elements/1.1/">`)
	alt := func(tag, wert string) {
		if wert != "" {
			b.WriteString(`<dc:` + tag + `><rdf:Alt><rdf:li xml:lang="x-default">` + esc(wert) + `</rdf:li></rdf:Alt></dc:` + tag + `>`)
		}
	}
	alt("title", a.Titel)
	if a.Autor != "" {
		b.WriteString(`<dc:creator><rdf:Seq><rdf:li>` + esc(a.Autor) + `</rdf:li></rdf:Seq></dc:creator>`)
	}
	alt("rights", a.Copyright)
	alt("description", a.Beschreibung)
	const schluss = `</rdf:Description></rdf:RDF>`
	if len(a.Schlagworte) > 0 {
		var s strings.Builder
		s.WriteString(`<dc:subject><rdf:Bag>`)
		ende := `</rdf:Bag></dc:subject>`
		n := 0
		for _, w := range a.Schlagworte {
			li := `<rdf:li>` + esc(w) + `</rdf:li>`
			if b.Len()+s.Len()+len(li)+len(ende)+len(schluss)+200 > grenze {
				break
			}
			s.WriteString(li)
			n++
		}
		if n > 0 {
			b.WriteString(s.String() + ende)
		}
	}
	b.WriteString(schluss)
	return b.String()
}

// xmp liefert das XMP-Paket (UTF-8).
func (a *Angaben) xmp() []byte {
	return []byte(`<?xpacket begin="` + "\ufeff" + `" id="W5M0MpCehiHzreSzNTczkc9d"?><x:xmpmeta xmlns:x="adobe:ns:meta/">` +
		a.rdfInhalt(maxXMP) + `</x:xmpmeta><?xpacket end="r"?>`)
}

// exif liefert EXIF-Daten (TIFF, groß-endig) mit IFD0: ImageDescription, Artist, Copyright als UTF-8. nil, wenn keins
// davon gesetzt ist.
func (a *Angaben) exif() []byte {
	type eintrag struct {
		tag  uint16
		wert string
	}
	var es []eintrag
	for _, e := range []eintrag{{0x010E, a.Beschreibung}, {0x013B, a.Autor}, {0x8298, a.Copyright}} {
		if e.wert != "" {
			es = append(es, e)
		}
	}
	if len(es) == 0 {
		return nil
	}
	be := binary.BigEndian
	kopf := 8
	ifd := 2 + 12*len(es) + 4
	daten := kopf + ifd
	var b bytes.Buffer
	b.WriteString("MM\x00\x2a")
	binary.Write(&b, be, uint32(kopf))
	binary.Write(&b, be, uint16(len(es)))
	var rest bytes.Buffer
	for _, e := range es {
		wert := append([]byte(e.wert), 0)
		binary.Write(&b, be, e.tag)
		binary.Write(&b, be, uint16(2)) // ASCII
		binary.Write(&b, be, uint32(len(wert)))
		if len(wert) <= 4 {
			var feld [4]byte
			copy(feld[:], wert)
			b.Write(feld[:])
		} else {
			binary.Write(&b, be, uint32(daten+rest.Len()))
			rest.Write(wert)
			if rest.Len()%2 == 1 { // Werte auf Wortgrenze
				rest.WriteByte(0)
			}
		}
	}
	binary.Write(&b, be, uint32(0)) // keine weitere IFD
	b.Write(rest.Bytes())
	return b.Bytes()
}

// errAngabenOrt: Die kodierte Datei hat nicht die erwartete Form (Programmfehler des Kodierers).
var errAngabenOrt = errors.New("export: unexpected encoder output for metadata")

// pngMitAngaben fügt hinter IHDR iTXt-Blöcke ein: Title, Author, Copyright, Description und XMP.
func pngMitAngaben(png []byte, a *Angaben) ([]byte, error) {
	const ihdrEnde = 8 + 4 + 4 + 13 + 4
	if len(png) < ihdrEnde || string(png[12:16]) != "IHDR" {
		return nil, errAngabenOrt
	}
	var ein bytes.Buffer
	itxt := func(schluessel string, text []byte) {
		var d bytes.Buffer
		d.WriteString(schluessel)
		d.Write([]byte{0, 0, 0}) // Ende des Schlüssels, nicht komprimiert, Verfahren 0
		d.Write([]byte{0, 0})    // ohne Sprache, ohne übersetzten Schlüssel
		d.Write(text)
		binary.Write(&ein, binary.BigEndian, uint32(d.Len()))
		typDaten := append([]byte("iTXt"), d.Bytes()...)
		ein.Write(typDaten)
		binary.Write(&ein, binary.BigEndian, crc32.ChecksumIEEE(typDaten))
	}
	for _, f := range []struct{ schluessel, wert string }{{"Title", a.Titel}, {"Author", a.Autor},
		{"Copyright", a.Copyright}, {"Description", a.Beschreibung}} {
		if f.wert != "" {
			itxt(f.schluessel, []byte(f.wert))
		}
	}
	itxt("XML:com.adobe.xmp", a.xmp())
	out := make([]byte, 0, len(png)+ein.Len())
	out = append(out, png[:ihdrEnde]...)
	out = append(out, ein.Bytes()...)
	return append(out, png[ihdrEnde:]...), nil
}

// jpegMitAngaben fügt hinter SOI (und einem APP0) zwei APP1-Segmente ein: EXIF und XMP.
func jpegMitAngaben(jpg []byte, a *Angaben) ([]byte, error) {
	if len(jpg) < 4 || jpg[0] != 0xFF || jpg[1] != 0xD8 {
		return nil, errAngabenOrt
	}
	ort := 2
	if jpg[2] == 0xFF && jpg[3] == 0xE0 && len(jpg) >= 6 { // APP0 (JFIF) bleibt vorn
		ort = 4 + int(binary.BigEndian.Uint16(jpg[4:6]))
		if ort > len(jpg) {
			return nil, errAngabenOrt
		}
	}
	var ein bytes.Buffer
	app1 := func(nutz []byte) {
		ein.Write([]byte{0xFF, 0xE1})
		binary.Write(&ein, binary.BigEndian, uint16(len(nutz)+2))
		ein.Write(nutz)
	}
	if e := a.exif(); e != nil {
		app1(append([]byte("Exif\x00\x00"), e...))
	}
	app1(append([]byte("http://ns.adobe.com/xap/1.0/\x00"), a.xmp()...))
	out := make([]byte, 0, len(jpg)+ein.Len())
	out = append(out, jpg[:ort]...)
	out = append(out, ein.Bytes()...)
	return append(out, jpg[ort:]...), nil
}

// gifMitAngaben fügt hinter Kopf, Bildschirmbeschreibung und globaler Farbtabelle eine Comment Extension ein, eine
// Zeile je Angabe („Title: …“; Schlagworte durch Komma getrennt).
func gifMitAngaben(gif []byte, a *Angaben) ([]byte, error) {
	if len(gif) < 13 || !bytes.HasPrefix(gif, []byte("GIF8")) {
		return nil, errAngabenOrt
	}
	ort := 13
	if f := gif[10]; f&0x80 != 0 {
		ort += 3 << ((f & 7) + 1)
	}
	if ort > len(gif) {
		return nil, errAngabenOrt
	}
	var zeilen []string
	for _, f := range []struct{ name, wert string }{{"Title", a.Titel}, {"Author", a.Autor},
		{"Copyright", a.Copyright}, {"Description", a.Beschreibung}, {"Keywords", strings.Join(a.Schlagworte, ", ")}} {
		if f.wert != "" {
			zeilen = append(zeilen, f.name+": "+f.wert)
		}
	}
	text := []byte(strings.Join(zeilen, "\n"))
	ein := []byte{0x21, 0xFE}
	for len(text) > 0 {
		n := min(255, len(text))
		ein = append(ein, byte(n))
		ein = append(ein, text[:n]...)
		text = text[n:]
	}
	ein = append(ein, 0)
	out := make([]byte, 0, len(gif)+len(ein))
	out = append(out, gif[:ort]...)
	out = append(out, ein...)
	return append(out, gif[ort:]...), nil
}

// svgMitAngaben fügt direkt hinter dem Wurzelelement <title>, <desc> und <metadata> mit RDF/Dublin Core ein.
func svgMitAngaben(svg []byte, a *Angaben) ([]byte, error) {
	start := bytes.Index(svg, []byte("<svg"))
	if start < 0 {
		return nil, errAngabenOrt
	}
	ende := bytes.IndexByte(svg[start:], '>')
	if ende < 0 {
		return nil, errAngabenOrt
	}
	ort := start + ende + 1
	var ein bytes.Buffer
	if a.Titel != "" {
		ein.WriteString("<title>")
		xml.EscapeText(&ein, []byte(a.Titel))
		ein.WriteString("</title>")
	}
	if a.Beschreibung != "" {
		ein.WriteString("<desc>")
		xml.EscapeText(&ein, []byte(a.Beschreibung))
		ein.WriteString("</desc>")
	}
	ein.WriteString("<metadata>" + a.rdfInhalt(1<<20) + "</metadata>")
	out := make([]byte, 0, len(svg)+ein.Len())
	out = append(out, svg[:ort]...)
	out = append(out, ein.Bytes()...)
	return append(out, svg[ort:]...), nil
}
