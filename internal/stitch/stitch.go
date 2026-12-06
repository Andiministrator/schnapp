// SPDX-License-Identifier: GPL-3.0-or-later

// Package stitch setzt die Einzelbilder einer Scroll-Aufnahme zu einem langen Bild zusammen (ADR-0073 Punkt 6).
// Ohne Gio und ohne Fremdpaket: Jede Bildzeile wird in acht senkrechte Bänder geteilt und je Band gehasht. Zwischen zwei
// aufeinanderfolgenden Bildern zählen nur Bänder, die sich geändert haben (feste Seitenleisten fallen heraus); oben und
// unten gleich bleibende Zeilen sind fester Kopf und feste Fußzeile und erscheinen im Ergebnis nur einmal. Der Versatz
// zwischen zwei Bildern ist der, bei dem alle überlappenden Zeilen der bewegten Bänder genau übereinstimmen; angehängt
// werden nur die neuen Zeilen. Gerollt wird nur senkrecht und nur nach unten.
package stitch

import (
	"errors"
	"hash/fnv"
	"image"
	"image/draw"
)

// Baender ist die Zahl der senkrechten Bänder je Zeile (Vorbild wayscrollshot, Modus „band“).
const Baender = 8

// MinUeberlappung ist die kleinste Zahl übereinstimmender Zeilen, die als Überlappung gilt. Weniger lässt bei
// gleichförmigem Inhalt (leere Flächen, Tabellenzeilen) zu viele falsche Versätze zu.
const MinUeberlappung = 24

// Fehler beim Anhängen.
var (
	// ErrGroesse: Das Bild hat eine andere Größe als das erste.
	ErrGroesse = errors.New("stitch: frame size differs from the first frame")
	// ErrKeineUeberlappung: Kein Versatz lässt mindestens MinUeberlappung Zeilen übereinstimmen.
	ErrKeineUeberlappung = errors.New("stitch: no overlap with the previous frame")
	// ErrZuGross: Das Ergebnis würde die Grenzen überschreiten; das bisherige Bild bleibt.
	ErrZuGross = errors.New("stitch: result would exceed the size limit")
)

// Grenzen begrenzen das Ergebnis (Höhe in Pixeln, Pixel insgesamt). Null heißt ohne Grenze.
type Grenzen struct {
	Hoehe int
	Pixel int
}

// Schritt beschreibt das Ergebnis eines Anhängens.
type Schritt struct {
	// Versatz ist die gemessene Rollweite in Pixeln zwischen dem vorigen und diesem Bild (0 bei Ende).
	Versatz int
	// Neu ist die Zahl der angehängten Zeilen.
	Neu int
	// Ende: Zwischen Kopf und Fußzeile ist das Bild gleich dem vorigen — der Inhalt rollt nicht mehr (Seitenende).
	Ende bool
}

// Zusammensetzer hält das bisherige Ergebnis. Der Nullwert ist nicht nutzbar; Neu legt einen an.
type Zusammensetzer struct {
	grenzen Grenzen
	breite  int
	hoehe   int // Höhe der Einzelbilder

	erstes  *image.RGBA // erstes Bild (liefert den Kopf)
	letztes *image.RGBA // letztes Bild (liefert die Fußzeile)
	letzteH [][Baender]uint64

	festGesetzt bool
	kopf, fuss  int      // Zeilen fester Kopf und feste Fußzeile, nach dem ersten Paar fest
	koerper     [][]byte // Zeilen zwischen Kopf und Fußzeile, je Zeile breite*4 Byte
}

// Neu beginnt mit dem ersten Bild. Das Bild wird kopiert.
func Neu(erstes image.Image, g Grenzen) *Zusammensetzer {
	b := kopie(erstes)
	z := &Zusammensetzer{grenzen: g, breite: b.Rect.Dx(), hoehe: b.Rect.Dy(), erstes: b, letztes: b}
	z.letzteH = zeilenHashes(b)
	return z
}

// Hoehe ist die Höhe des bisherigen Ergebnisses.
func (z *Zusammensetzer) Hoehe() int {
	if !z.festGesetzt {
		return z.hoehe
	}
	return z.kopf + len(z.koerper) + z.fuss
}

// Haenge hängt das nächste Bild an. erwartet ist die vermutete Rollweite in Pixeln (0 = unbekannt); passen mehrere
// Versätze (sich wiederholender Inhalt), gilt der ihr nächste, ohne Vermutung der kleinste (größte Überlappung).
// Bei einem Fehler bleibt das bisherige Ergebnis unverändert.
func (z *Zusammensetzer) Haenge(bild image.Image, erwartet int) (Schritt, error) {
	n := kopie(bild)
	if n.Rect.Dx() != z.breite || n.Rect.Dy() != z.hoehe {
		return Schritt{}, ErrGroesse
	}
	nh := zeilenHashes(n)
	ph := z.letzteH

	kopf, fuss := z.kopf, z.fuss
	if !z.festGesetzt {
		kopf, fuss = festeRaender(ph, nh)
	}
	// Bewegt heißt: geändert zwischen Kopf und Fußzeile. Eine Fußzeile, die sich am Ende ändert („Seite zu Ende“),
	// macht sonst die feste Seitenleiste zum bewegten Band, und der Abgleich findet keine Überlappung.
	bewegt := bewegteBaender(ph, nh, kopf, z.hoehe-fuss)
	if !hatEins(bewegt) {
		return Schritt{Ende: true}, nil
	}
	d, ok := versatz(ph, nh, bewegt, kopf, z.hoehe-fuss, erwartet)
	if !ok {
		return Schritt{}, ErrKeineUeberlappung
	}

	neueHoehe := kopf + fuss + d
	if z.festGesetzt {
		neueHoehe += len(z.koerper)
	} else {
		neueHoehe += z.hoehe - kopf - fuss
	}
	if z.grenzen.Hoehe > 0 && neueHoehe > z.grenzen.Hoehe ||
		z.grenzen.Pixel > 0 && neueHoehe*z.breite > z.grenzen.Pixel {
		return Schritt{}, ErrZuGross
	}

	if !z.festGesetzt {
		z.kopf, z.fuss, z.festGesetzt = kopf, fuss, true
		for y := kopf; y < z.hoehe-fuss; y++ {
			z.koerper = append(z.koerper, zeile(z.erstes, y))
		}
	}
	// Neu sind die letzten d Zeilen des Bereichs zwischen Kopf und Fußzeile.
	unten := z.hoehe - z.fuss
	for y := unten - d; y < unten; y++ {
		z.koerper = append(z.koerper, zeile(n, y))
	}
	z.letztes, z.letzteH = n, nh
	return Schritt{Versatz: d, Neu: d}, nil
}

// Bild liefert das bisherige Ergebnis: Kopf aus dem ersten Bild, Körper, Fußzeile aus dem letzten Bild.
func (z *Zusammensetzer) Bild() *image.RGBA {
	if !z.festGesetzt {
		return kopie(z.erstes)
	}
	out := image.NewRGBA(image.Rect(0, 0, z.breite, z.Hoehe()))
	y := 0
	for r := 0; r < z.kopf; r++ {
		copy(out.Pix[y*out.Stride:], zeile(z.erstes, r))
		y++
	}
	for _, r := range z.koerper {
		copy(out.Pix[y*out.Stride:], r)
		y++
	}
	for r := z.hoehe - z.fuss; r < z.hoehe; r++ {
		copy(out.Pix[y*out.Stride:], zeile(z.letztes, r))
		y++
	}
	return out
}

// kopie bringt ein Bild als RGBA mit Ursprung 0,0 (eigene Kopie, auch bei *image.RGBA).
func kopie(src image.Image) *image.RGBA {
	b := src.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Rect, src, b.Min, draw.Src)
	return out
}

// zeile kopiert Zeile y.
func zeile(b *image.RGBA, y int) []byte {
	z := make([]byte, b.Rect.Dx()*4)
	copy(z, b.Pix[y*b.Stride:y*b.Stride+len(z)])
	return z
}

// bandGrenzen teilt die Breite w in Baender Abschnitte (in Pixeln); schmale Bilder haben leere Bänder.
func bandGrenzen(w int) [Baender + 1]int {
	var g [Baender + 1]int
	for i := 0; i <= Baender; i++ {
		g[i] = w * i / Baender
	}
	return g
}

// zeilenHashes hasht jede Zeile je Band (FNV-1a 64).
func zeilenHashes(b *image.RGBA) [][Baender]uint64 {
	w, h := b.Rect.Dx(), b.Rect.Dy()
	g := bandGrenzen(w)
	out := make([][Baender]uint64, h)
	for y := 0; y < h; y++ {
		row := b.Pix[y*b.Stride : y*b.Stride+w*4]
		for i := 0; i < Baender; i++ {
			f := fnv.New64a()
			f.Write(row[g[i]*4 : g[i+1]*4])
			out[y][i] = f.Sum64()
		}
	}
	return out
}

// bewegteBaender: Bänder, in denen sich irgendeine Zeile in [oben, unten) zwischen p und n geändert hat.
func bewegteBaender(p, n [][Baender]uint64, oben, unten int) [Baender]bool {
	var b [Baender]bool
	for y := oben; y < unten; y++ {
		for i := 0; i < Baender; i++ {
			if p[y][i] != n[y][i] {
				b[i] = true
			}
		}
	}
	return b
}

func hatEins(b [Baender]bool) bool {
	for _, x := range b {
		if x {
			return true
		}
	}
	return false
}

// festeRaender zählt die von oben und von unten durchgehend gleichen Zeilen (alle Bänder). Ein Rand bleibt höchstens
// so groß, dass dazwischen Platz für MinUeberlappung+1 Zeilen bleibt.
func festeRaender(p, n [][Baender]uint64) (kopf, fuss int) {
	h := len(p)
	for kopf < h && p[kopf] == n[kopf] {
		kopf++
	}
	for fuss < h-kopf && p[h-1-fuss] == n[h-1-fuss] {
		fuss++
	}
	for kopf+fuss > h-MinUeberlappung-1 && (kopf > 0 || fuss > 0) {
		if kopf >= fuss {
			kopf--
		} else {
			fuss--
		}
	}
	return kopf, fuss
}

// gleich vergleicht zwei Zeilen nur in den bewegten Bändern.
func gleich(a, b *[Baender]uint64, bewegt *[Baender]bool) bool {
	for i := 0; i < Baender; i++ {
		if bewegt[i] && a[i] != b[i] {
			return false
		}
	}
	return true
}

// versatz sucht d in 1..(unten-oben-MinUeberlappung), so dass n[oben+i] == p[oben+i+d] für alle i der Überlappung
// gilt (bewegte Bänder). Mehrere Treffer: der erwartet nächste, ohne Vermutung der kleinste.
func versatz(p, n [][Baender]uint64, bewegt [Baender]bool, oben, unten, erwartet int) (int, bool) {
	h := unten - oben
	best, gefunden := 0, false
	for d := 1; d <= h-MinUeberlappung; d++ {
		passt := true
		for i := 0; i < h-d; i++ {
			if !gleich(&n[oben+i], &p[oben+i+d], &bewegt) {
				passt = false
				break
			}
		}
		if !passt {
			continue
		}
		if !gefunden {
			best, gefunden = d, true
			if erwartet <= 0 {
				return d, true
			}
			continue
		}
		if abs(d-erwartet) < abs(best-erwartet) {
			best = d
		}
	}
	return best, gefunden
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
