// SPDX-License-Identifier: GPL-3.0-or-later

// Package pdf schreibt ein PDF mit genau einer Seite und einem Rasterbild (ADR-0056): ohne Fremdpaket, ohne Metadaten
// (kein /Info, kein XMP, keine /ID, kein Datum), bei gleichem Bild bytegleich. Grundlage für Export und Drucken. Nur
// SchreibeBildMit schreibt die Angaben, die der Nutzer mitgeben will, in /Info und XMP (ADR-0077 Punkt 5).
package pdf

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"fmt"
	"image"
	"image/color"
	"io"
	"math"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/Andiministrator/schnapp/internal/errprefix"
)

// MaxSeite und MinSeite sind die größte und kleinste Seitenlänge in Punkt, die verbreitete Leser annehmen (ISO 32000-1
// Anhang C: 14 400 und 3 pt). Ein kleineres Bild steht zentriert auf einer Seite von MinSeite (Kritik f81ecde K-3).
const (
	MaxSeite = 14400.0
	MinSeite = 3.0
)

// Seite beschreibt die Seite: Breite und Höhe in Punkt (0: so groß wie das Bild), Rand in Punkt und die Auflösung,
// mit der ein Bildpixel höchstens gedruckt wird (dpi; 0: 96).
type Seite struct {
	Breite, Hoehe float64
	Rand          float64
	DPI           float64
}

// A4 hoch in Punkt (210 × 297 mm).
var A4 = Seite{Breite: 595.2756, Hoehe: 841.8898}

// BildSeite ist eine Seite in Bildgröße bei dpi (ADR-0056 Punkt 3): 1 px = 72/dpi pt.
func BildSeite(dpi float64) Seite { return Seite{DPI: dpi} }

// Platz liefert Seitengröße und das Rechteck des Bilds (x, y, Breite, Höhe in Punkt, Ursprung unten links) für ein Bild
// mit b × h Pixeln: Ohne feste Seite ist die Seite das Bild; sonst wird das Bild in den Bereich innerhalb des Rands
// eingepasst, zentriert und nie größer als bei s.DPI. Längen über MaxSeite werden verkleinert, Seitenverhältnis bleibt.
func (s Seite) Platz(b, h int) (sb, sh, x, y, w, hh float64) {
	dpi := s.DPI
	if dpi <= 0 {
		dpi = 96
	}
	w, hh = float64(b)*72/dpi, float64(h)*72/dpi
	if s.Breite <= 0 || s.Hoehe <= 0 {
		if f := min(1, MaxSeite/w, MaxSeite/hh); f < 1 {
			w, hh = w*f, hh*f
		}
		sb, sh = max(w, MinSeite), max(hh, MinSeite)
		return sb, sh, (sb - w) / 2, (sh - hh) / 2, w, hh
	}
	sb, sh = min(max(s.Breite, MinSeite), MaxSeite), min(max(s.Hoehe, MinSeite), MaxSeite)
	iw, ih := sb-2*s.Rand, sh-2*s.Rand // pruefe lässt nur Ränder zu, die Fläche übrig lassen
	if f := min(1, iw/w, ih/hh); f < 1 {
		w, hh = w*f, hh*f
	}
	return sb, sh, (sb - w) / 2, (sh - hh) / 2, w, hh
}

// pruefe lehnt unvollständige oder unsinnige Seitenangaben ab (Kritik f81ecde K-5): nur Breite oder nur Höhe, negative
// oder nicht endliche Werte, ein Rand, der keine Fläche lässt.
func (s Seite) pruefe() error {
	for _, v := range []float64{s.Breite, s.Hoehe, s.Rand, s.DPI} {
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("ungültige Seite %+v", s)
		}
	}
	if (s.Breite > 0) != (s.Hoehe > 0) {
		return fmt.Errorf("Seite mit nur einer Seitenlänge %+v", s)
	}
	if s.Breite > 0 && (2*s.Rand >= min(s.Breite, MaxSeite) || 2*s.Rand >= min(s.Hoehe, MaxSeite)) {
		return fmt.Errorf("Rand %v lässt keine Fläche auf %v × %v", s.Rand, s.Breite, s.Hoehe)
	}
	return nil
}

// SchreibeBild schreibt bild als einseitiges PDF nach w. Ein nicht ganz deckendes Bild bekommt eine Maske (SMask).
func SchreibeBild(w io.Writer, bild image.Image, s Seite) (fehler error) {
	defer errprefix.Defer("pdf", &fehler)
	return schreibeBild(w, bild, s, nil)
}

// Info sind die Angaben, die SchreibeBildMit in /Info und als XMP-Strom /Metadata schreibt (ADR-0077 Punkt 5; nur
// wenn der Nutzer sie mitgeben will, sonst bleibt es bei ADR-0056 Punkt 2). Leere Felder fallen weg; kein Producer,
// kein Datum, keine /ID.
type Info struct {
	Titel, Autor, Thema, Schlagworte string
	XMP                              []byte // XMP-Paket (UTF-8); nil: kein /Metadata
}

// SchreibeBildMit ist SchreibeBild mit Angaben; info nil schreibt dasselbe wie SchreibeBild.
func SchreibeBildMit(w io.Writer, bild image.Image, s Seite, info *Info) (fehler error) {
	defer errprefix.Defer("pdf", &fehler)
	return schreibeBild(w, bild, s, info)
}

// textString kodiert t als PDF-Textstring UTF-16BE mit BOM in Hex-Form (ISO 32000-1 7.9.2.2).
func textString(t string) string {
	var b strings.Builder
	b.WriteString("<FEFF")
	for _, e := range utf16.Encode([]rune(t)) {
		fmt.Fprintf(&b, "%04X", e)
	}
	b.WriteString(">")
	return b.String()
}

func schreibeBild(w io.Writer, bild image.Image, s Seite, info *Info) error {
	r := bild.Bounds()
	if r.Dx() <= 0 || r.Dy() <= 0 {
		return fmt.Errorf("leeres Bild %v", r)
	}
	if err := s.pruefe(); err != nil {
		return err
	}
	farbe, maske, err := stroeme(bild)
	if err != nil {
		return err
	}
	sb, sh, x, y, bw, bh := s.Platz(r.Dx(), r.Dy())
	inhalt := fmt.Sprintf("q %s 0 0 %s %s %s cm /Bild Do Q\n", zahl(bw), zahl(bh), zahl(x), zahl(y))

	pw := &zaehler{w: bufio.NewWriter(w)}
	var orte []int64 // Byte-Versatz je Objekt 1 … n
	objekt := func(kopf string, strom []byte) {
		orte = append(orte, pw.n)
		fmt.Fprintf(pw, "%d 0 obj\n%s", len(orte), kopf)
		if strom != nil {
			pw.Write([]byte("\nstream\n"))
			pw.Write(strom)
			pw.Write([]byte("\nendstream"))
		}
		pw.Write([]byte("\nendobj\n"))
	}
	pw.Write([]byte("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")) // Binärkennung (ISO 32000-1 7.5.2)
	// Nummern der Objekte hinter Bild und Maske: zuerst /Metadata, dann /Info (nur mit info).
	naechste := 6
	if maske != nil {
		naechste = 7
	}
	metaNr, infoNr := 0, 0
	if info != nil && info.XMP != nil {
		metaNr, naechste = naechste, naechste+1
	}
	var infoDict strings.Builder
	if info != nil {
		for _, f := range []struct{ name, wert string }{{"Title", info.Titel}, {"Author", info.Autor},
			{"Subject", info.Thema}, {"Keywords", info.Schlagworte}} {
			if f.wert != "" {
				fmt.Fprintf(&infoDict, " /%s %s", f.name, textString(f.wert))
			}
		}
		if infoDict.Len() > 0 {
			infoNr = naechste
		}
	}
	katalog := "<< /Type /Catalog /Pages 2 0 R >>"
	if metaNr > 0 {
		katalog = fmt.Sprintf("<< /Type /Catalog /Pages 2 0 R /Metadata %d 0 R >>", metaNr)
	}
	objekt(katalog, nil)
	objekt("<< /Type /Pages /Kids [3 0 R] /Count 1 >>", nil)
	objekt(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %s %s] /Resources << /XObject << /Bild 5 0 R >> >> /Contents 4 0 R >>",
		zahl(sb), zahl(sh)), nil)
	objekt(fmt.Sprintf("<< /Length %d >>", len(inhalt)), []byte(inhalt))
	smask := ""
	if maske != nil {
		smask = " /SMask 6 0 R"
	}
	objekt(fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /FlateDecode%s /Length %d >>",
		r.Dx(), r.Dy(), smask, len(farbe)), farbe)
	if maske != nil {
		objekt(fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /FlateDecode /Length %d >>",
			r.Dx(), r.Dy(), len(maske)), maske)
	}
	if metaNr > 0 {
		objekt(fmt.Sprintf("<< /Type /Metadata /Subtype /XML /Length %d >>", len(info.XMP)), info.XMP)
	}
	if infoNr > 0 {
		objekt("<<"+infoDict.String()+" >>", nil)
	}
	xref := pw.n
	fmt.Fprintf(pw, "xref\n0 %d\n0000000000 65535 f \n", len(orte)+1)
	for _, o := range orte {
		fmt.Fprintf(pw, "%010d 00000 n \n", o)
	}
	infoRef := ""
	if infoNr > 0 {
		infoRef = fmt.Sprintf(" /Info %d 0 R", infoNr)
	}
	fmt.Fprintf(pw, "trailer\n<< /Size %d /Root 1 0 R%s >>\nstartxref\n%d\n%%%%EOF\n", len(orte)+1, infoRef, xref)
	if pw.err != nil {
		return pw.err
	}
	return pw.w.Flush()
}

// stroeme packt Farbe (RGB) und Deckung (Grau, nil wenn überall deckend) zeilenweise mit Flate. Werte unvormultipliziert.
func stroeme(bild image.Image) (farbe, maske []byte, err error) {
	r := bild.Bounds()
	nrgba, schnell := bild.(*image.NRGBA)       // der Renderer liefert NRGBA: ohne Umweg über color.Color
	deckend := istDeckend(bild, nrgba, schnell) // die Maske wird nur gepackt, wenn sie gebraucht wird (Kritik K-4)
	var fb, mb bytes.Buffer
	fz, _ := zlib.NewWriterLevel(&fb, zlib.BestCompression)
	mz, _ := zlib.NewWriterLevel(&mb, zlib.BestCompression)
	zeileF, zeileM := make([]byte, 3*r.Dx()), make([]byte, r.Dx())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			var c color.NRGBA
			if schnell {
				o := nrgba.PixOffset(x, y)
				c = color.NRGBA{nrgba.Pix[o], nrgba.Pix[o+1], nrgba.Pix[o+2], nrgba.Pix[o+3]}
			} else {
				c = color.NRGBAModel.Convert(bild.At(x, y)).(color.NRGBA)
			}
			i := x - r.Min.X
			zeileF[3*i], zeileF[3*i+1], zeileF[3*i+2], zeileM[i] = c.R, c.G, c.B, c.A
		}
		if _, err := fz.Write(zeileF); err != nil {
			return nil, nil, err
		}
		if !deckend {
			if _, err := mz.Write(zeileM); err != nil {
				return nil, nil, err
			}
		}
	}
	if err := fz.Close(); err != nil {
		return nil, nil, err
	}
	if err := mz.Close(); err != nil {
		return nil, nil, err
	}
	if deckend {
		return fb.Bytes(), nil, nil
	}
	return fb.Bytes(), mb.Bytes(), nil
}

// istDeckend meldet, ob jedes Pixel deckend ist.
func istDeckend(bild image.Image, nrgba *image.NRGBA, schnell bool) bool {
	r := bild.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		if schnell {
			z := nrgba.Pix[nrgba.PixOffset(r.Min.X, y) : nrgba.PixOffset(r.Max.X-1, y)+4]
			for i := 3; i < len(z); i += 4 {
				if z[i] != 0xff {
					return false
				}
			}
			continue
		}
		for x := r.Min.X; x < r.Max.X; x++ {
			if _, _, _, a := bild.At(x, y).RGBA(); a != 0xffff {
				return false
			}
		}
	}
	return true
}

// zahl schreibt eine Länge in Punkt mit höchstens vier Nachkommastellen, ohne Exponent (PDF kennt keinen).
func zahl(v float64) string { return strconv.FormatFloat(math.Round(v*1e4)/1e4, 'f', -1, 64) }

// zaehler zählt die geschriebenen Bytes (Versätze der Querverweistabelle) und merkt den ersten Fehler.
type zaehler struct {
	w   *bufio.Writer
	n   int64
	err error
}

func (z *zaehler) Write(p []byte) (int, error) {
	if z.err != nil {
		return 0, z.err
	}
	n, err := z.w.Write(p)
	z.n += int64(n)
	z.err = err
	return n, err
}
