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

// MaxWebPPixel begrenzt den Speicher des Kodierers auf rund 1 GiB, auch für fotoartige Inhalte und Teiltransparenz
// (F-1555, F-1568, ADR-0068 Nachträge 3 bis 5): Bildschirmfotos brauchen verlustfrei rund 28 Byte je Pixel und mit
// Qualität rund 6; Rauschen im schlechtesten Fall bis rund 100 (Qualität 75 mit unruhigem Alphakanal, der verlustfrei
// daneben kodiert wird; TestWebPSpeicher). 2^23 fasst 4K UHD (3840 × 2160); die Grenze gilt verlustfrei und mit
// Qualität gleich (Kritik A-2 zum Abschluss Sprint 15: 2^25 mit Qualität erreichte bis 3,2 GiB).
const MaxWebPPixel = 1 << 23

// ErrWebPZuGross: Das Bild ist breiter oder höher als MaxWebPSeite oder hat mehr Pixel als MaxWebPPixel.
var ErrWebPZuGross = errors.New("export: image too large for WebP")

// WebPPasst sagt, ob ein Bild der Größe g mit dieser Qualität (0 = verlustfrei) als WebP geschrieben werden kann. Die
// Grenze ist seit ADR-0068 Nachtrag 5 für jede Qualität dieselbe; der Parameter bleibt für die Aufrufer.
func WebPPasst(g image.Point, _ int) bool {
	if g.X > MaxWebPSeite || g.Y > MaxWebPSeite {
		return false
	}
	return int64(g.X)*int64(g.Y) <= MaxWebPPixel
}

// kodiereWebP schreibt b als WebP; qualitaet 0 heißt verlustfrei, sonst 1 bis 100 (begrenzt).
// a: Angaben als XMP und EXIF (ADR-0077 Punkt 5); nil oder leer: keine.
func kodiereWebP(w io.Writer, b image.Image, qualitaet int, a *Angaben) error {
	if !WebPPasst(b.Bounds().Size(), qualitaet) {
		return ErrWebPZuGross
	}
	return kodiereWebPMit(w, b, qualitaet, a)
}

// kodiereWebPOhneGrenze kodiert ohne Prüfung der Größe (für die Messung TestWebPSpeicher).
func kodiereWebPOhneGrenze(w io.Writer, b image.Image, qualitaet int) error {
	return kodiereWebPMit(w, b, qualitaet, nil)
}

func kodiereWebPMit(w io.Writer, b image.Image, qualitaet int, a *Angaben) error {
	o := webp.DefaultOptions()
	if !a.Leer() {
		o.XMP, o.EXIF = a.xmp(), a.exif()
	}
	if qualitaet <= 0 {
		o.Lossless = true
	} else {
		o.Quality = float32(min(100, qualitaet))
	}
	return webp.Encode(w, b, o)
}
