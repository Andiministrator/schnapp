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

// ErrWebPZuGross: Das Bild ist breiter oder höher als MaxWebPSeite.
var ErrWebPZuGross = errors.New("export: image too large for WebP")

// kodiereWebP schreibt b als WebP; qualitaet 0 heißt verlustfrei, sonst 1 bis 100 (begrenzt).
func kodiereWebP(w io.Writer, b image.Image, qualitaet int) error {
	if g := b.Bounds().Size(); g.X > MaxWebPSeite || g.Y > MaxWebPSeite {
		return ErrWebPZuGross
	}
	o := webp.DefaultOptions()
	if qualitaet <= 0 {
		o.Lossless = true
	} else {
		o.Quality = float32(min(100, qualitaet))
	}
	return webp.Encode(w, b, o)
}
