// SPDX-License-Identifier: GPL-3.0-or-later

package export

// WebP über github.com/deepteams/webp (Go mit Assembler für SSE2/AVX2/NEON, ohne cgo; MIT, enthält BSD-3-Clause von
// libwebp; ADR-0068 Nachtrag 1): verlustfrei (VP8L) oder mit Qualität (VP8, Alpha verlustfrei). Ohne Metadaten
// (Kernprinzip 3): das Paket schreibt EXIF, ICC und XMP nur, wenn man sie übergibt.

import (
	"errors"
	"image"
	"io"

	"github.com/deepteams/webp"
)

// MaxWebPSeite ist die längste Seite, die WebP fasst (14 Bit im Bitstrom; Sitzungs-Kritik B-3).
const MaxWebPSeite = 16383

// MaxWebPPixelVerlustfrei und MaxWebPPixel begrenzen den Speicher des Kodierers auf rund 1 GiB, auch für fotoartige
// Inhalte (F-1555, F-1568, ADR-0068 Nachträge 3 und 4): Bildschirmfotos brauchen verlustfrei rund 28 Byte je Pixel und
// mit Qualität rund 6, Rauschen im schlechtesten Fall rund 65 bis 95 bzw. 24 (TestWebPSpeicher; an der Grenze 523 bzw.
// 769 MiB). 2^23 fasst 4K UHD (3840 × 2160), 2^25 8K UHD (7680 × 4320).
const (
	MaxWebPPixelVerlustfrei = 1 << 23
	MaxWebPPixel            = 1 << 25
)

// ErrWebPZuGross: Das Bild ist breiter oder höher als MaxWebPSeite oder hat mehr Pixel als MaxWebPPixel bzw.
// (verlustfrei) MaxWebPPixelVerlustfrei.
var ErrWebPZuGross = errors.New("export: image too large for WebP")

// WebPPasst sagt, ob ein Bild der Größe g mit dieser Qualität (0 = verlustfrei) als WebP geschrieben werden kann.
func WebPPasst(g image.Point, qualitaet int) bool {
	if g.X > MaxWebPSeite || g.Y > MaxWebPSeite {
		return false
	}
	grenze := MaxWebPPixel
	if qualitaet <= 0 {
		grenze = MaxWebPPixelVerlustfrei
	}
	return int64(g.X)*int64(g.Y) <= int64(grenze)
}

// kodiereWebP schreibt b als WebP; qualitaet 0 heißt verlustfrei, sonst 1 bis 100 (begrenzt).
func kodiereWebP(w io.Writer, b image.Image, qualitaet int) error {
	if !WebPPasst(b.Bounds().Size(), qualitaet) {
		return ErrWebPZuGross
	}
	return kodiereWebPOhneGrenze(w, b, qualitaet)
}

// kodiereWebPOhneGrenze kodiert ohne Prüfung der Größe (für die Messung TestWebPSpeicher).
func kodiereWebPOhneGrenze(w io.Writer, b image.Image, qualitaet int) error {
	o := webp.DefaultOptions()
	if qualitaet <= 0 {
		o.Lossless = true
	} else {
		o.Quality = float32(min(100, qualitaet))
	}
	return webp.Encode(w, b, o)
}
