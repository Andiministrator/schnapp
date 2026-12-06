// SPDX-License-Identifier: GPL-3.0-or-later

package export

// WebP über github.com/deepteams/webp (reines Go, MIT; ADR-0068 Nachtrag 1): verlustfrei (VP8L) oder mit Qualität
// (VP8, Alpha verlustfrei). Ohne Metadaten (Kernprinzip 3): das Paket schreibt EXIF, ICC und XMP nur, wenn man sie
// übergibt.

import (
	"image"
	"io"

	"github.com/deepteams/webp"
)

// kodiereWebP schreibt b als WebP; qualitaet 0 heißt verlustfrei, sonst 1 bis 100 (begrenzt).
func kodiereWebP(w io.Writer, b image.Image, qualitaet int) error {
	o := webp.DefaultOptions()
	if qualitaet <= 0 {
		o.Lossless = true
	} else {
		o.Quality = float32(min(100, qualitaet))
	}
	return webp.Encode(w, b, o)
}
