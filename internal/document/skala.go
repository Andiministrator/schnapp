// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"fmt"
	"image"
	"math"
	"strconv"
	"strings"
)

// Ausgabeskala (ADR-0059 Nachtrag 3): Die Bildgröße ist eine Angabe am Dokument. Sie wirkt auf alles, was ein Bild nach
// außen gibt (render.Bild); der Editor zeigt weiter Ansichtspixel. Seit Nachtrag 6 in Millionsteln, damit eine
// eingegebene Pixelbreite genau getroffen wird.

// MinSkala und MaxSkala begrenzen die Ausgabeskala in Prozent (docs/format.md §10 min_scale, max_scale).
const (
	MinSkala = 10
	MaxSkala = 400
)

// skalaEins ist 100 % in Millionsteln; skalaProzent ein Prozent.
const (
	skalaEins    = 1_000_000
	skalaProzent = skalaEins / 100
)

// SkalaStellen ist die höchste Zahl der Nachkommastellen in Prozent (ein Millionstel = 0,0001 %).
const SkalaStellen = 4

// Skala ist eine Ausgabeskala (ADR-0059 Nachtrag 6 Punkt 2). Der Nullwert ist 100 %. Eine Struktur statt einer Zahl,
// damit kein Vergleich mit einer Prozentzahl übersetzt wird.
type Skala struct {
	m int // Millionstel; 0 = 100 %
}

// SkalaProzent ist die Skala von p ganzen Prozent.
func SkalaProzent(p int) Skala { return skalaAus(p * skalaProzent) }

// SkalaMillionstel ist die Skala von m Millionsteln (1 000 000 = 100 %).
func SkalaMillionstel(m int) Skala { return skalaAus(m) }

// skalaAus speichert 100 % als Nullwert. Null und Negatives werden ungültig (−1), nie zum Nullwert 100 % (Kritik B-5).
func skalaAus(m int) Skala {
	switch {
	case m == skalaEins:
		return Skala{}
	case m <= 0:
		return Skala{m: -1}
	}
	return Skala{m: m}
}

// Millionstel liefert die Skala in Millionsteln (100 % = 1 000 000).
func (s Skala) Millionstel() int {
	if s.m == 0 {
		return skalaEins
	}
	return s.m
}

// Prozent liefert die Skala in Prozent.
func (s Skala) Prozent() float64 { return float64(s.Millionstel()) / skalaProzent }

// Eins meldet 100 %.
func (s Skala) Eins() bool { return s.m == 0 }

// Ganz liefert die Skala in ganzen Prozent und ob sie ganz ist.
func (s Skala) Ganz() (int, bool) {
	m := s.Millionstel()
	return m / skalaProzent, m%skalaProzent == 0
}

// Gueltig meldet, ob die Skala zwischen MinSkala und MaxSkala liegt.
func (s Skala) Gueltig() bool {
	m := s.Millionstel()
	return m >= MinSkala*skalaProzent && m <= MaxSkala*skalaProzent
}

// Text ist die Skala in Prozent als Dezimalzahl mit Punkt, ohne überflüssige Nullen („50“, „66.65“; docs/format.md
// §7.5).
func (s Skala) Text() string {
	m := s.Millionstel()
	if m < 0 {
		return "0" // ungültig (skalaAus)
	}
	t := strconv.Itoa(m / skalaProzent)
	if r := m % skalaProzent; r != 0 {
		t += "." + strings.TrimRight(fmt.Sprintf("%0*d", SkalaStellen, r), "0")
	}
	return t
}

// SkalaAusText liest eine Skala in Prozent wie Text sie schreibt: Ziffern, optional ein Punkt und höchstens
// SkalaStellen Ziffern, ohne Vorzeichen und Exponent. ganz verlangt eine ganze Zahl (Formatversion unter 14, ADR-0059
// Nachtrag 6 Punkt 3). Die Grenzen prüft der Aufrufer (Gueltig).
func SkalaAusText(t string, ganz bool) (Skala, bool) {
	vor, nach, punkt := strings.Cut(t, ".")
	if vor == "" || len(vor) > 6 || !nurZiffern(vor) || punkt && (ganz || nach == "" || len(nach) > SkalaStellen ||
		!nurZiffern(nach)) {
		return Skala{}, false
	}
	p, _ := strconv.Atoi(vor)
	m := p * skalaProzent
	if punkt {
		f, _ := strconv.Atoi(nach + strings.Repeat("0", SkalaStellen-len(nach)))
		m += f
	}
	return skalaAus(m), true
}

func nurZiffern(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// Skala ist die Ausgabeskala des Dokuments (Nullwert 100 %).
func (d *Dokument) Skala() Skala { return d.skala }

// pruefeSkala prüft s gegen die Grenzen.
func pruefeSkala(s Skala) error {
	if !s.Gueltig() {
		return fmt.Errorf("document: Skala %s %% außerhalb %d bis %d", s.Text(), MinSkala, MaxSkala)
	}
	return nil
}

type skalaAendern struct{ alt, neu Skala }

func (b skalaAendern) ausfuehren(d *Dokument)    { d.skala = b.neu }
func (b skalaAendern) zuruecknehmen(d *Dokument) { d.skala = b.alt }

// SetzeSkala setzt die Ausgabeskala als einen Rückgängig-Schritt; dieselbe Skala noch einmal ist kein Schritt.
func (d *Dokument) SetzeSkala(s Skala) error {
	if d.zug != nil {
		return ErrZugLaeuft
	}
	if err := pruefeSkala(s); err != nil {
		return err
	}
	if s == d.skala {
		return nil
	}
	d.fuehreAus(skalaAendern{d.skala, s})
	return nil
}

// AusgabeGroesse ist die Größe des Bilds nach außen: die Ansicht mit Bildeffekten (EffektGroesse, ADR-0060) mal Skala
// (AusgabeGroesseVon).
func (d *Dokument) AusgabeGroesse() image.Point {
	return AusgabeGroesseVon(d.EffektGroesse(), d.Skala())
}

// AusgabeFaktor ist das Verhältnis der Ausgabegröße zum Bild mit Effekten in der Breite (1 bei 100 %): die wirksame
// Skala nach der Begrenzung. PDF und Drucken nehmen damit die Auflösung mal, damit die Seite so groß bleibt wie bei
// 100 % (ADR-0059 Nachtrag 3 Punkt 3, ADR-0060 Punkt 5).
func (d *Dokument) AusgabeFaktor() float64 {
	g := d.EffektGroesse()
	if g.X <= 0 {
		return 1
	}
	return float64(d.AusgabeGroesse().X) / float64(g.X)
}

// skaliereAchse ist g mal m Millionstel, ganzzahlig gerundet, Halbe aufwärts ((g·m + 500 000) / 1 000 000,
// docs/format.md 7.5), mindestens 1. Für ganze Prozent dieselbe Zahl wie (g·p + 50) / 100.
func skaliereAchse(g, m int) int { return max(1, (g*m+skalaEins/2)/skalaEins) }

// AusgabeGroesseVon rechnet die Ansichtsgröße g mit der Skala s um: je Achse skaliereAchse. Überschritte das MaxSeite
// oder MaxPixel, wird es unter Erhalt des Seitenverhältnisses auf die größte Größe in den Grenzen verkleinert (ADR-0059
// Nachtrag 3 Punkt 1, Nachtrag 4 Punkt 3): Jede Ansicht bleibt so mit jeder Skala erlaubt. Die Grenze gilt auch bei
// 100 %: Bildeffekte können eine Ansicht an der Grenze darüber heben (ADR-0060 Punkt 4).
func AusgabeGroesseVon(g image.Point, s Skala) image.Point {
	if g.X <= 0 || g.Y <= 0 {
		return g
	}
	x, y := g.X, g.Y
	if !s.Eins() {
		x, y = skaliereAchse(g.X, s.Millionstel()), skaliereAchse(g.Y, s.Millionstel())
	}
	if x <= MaxSeite && y <= MaxSeite && x*y <= MaxPixel {
		return image.Pt(x, y)
	}
	gx, gy := float64(g.X), float64(g.Y)
	f := min(s.Prozent()/100, MaxSeite/gx, MaxSeite/gy, math.Sqrt(MaxPixel/(gx*gy)))
	// Abgerundet bleibt x·y ≤ gx·gy·f² ≤ MaxPixel; ein Fehler der Gleitkommarechnung bliebe weit unter einem Pixel.
	// Hebt max(1, …) eine Achse auf 1, ist die andere höchstens MaxSeite: auch dann in der Grenze.
	return image.Pt(min(MaxSeite, max(1, int(math.Floor(gx*f)))), min(MaxSeite, max(1, int(math.Floor(gy*f)))))
}

// SkalaFuer ist die Skala, mit der die Ausgabe einer Größe g in einer Achse genau w Pixel misst (senkrecht: die Höhe,
// sonst die Breite; ADR-0059 Nachtrag 6 Punkt 2). Unter allen passenden Millionsteln gilt die mit den wenigsten
// Nachkommastellen in Prozent, bei der auch die andere Achse dem Seitenverhältnis folgt (gerundet w · andere / g);
// davon die nächste an w/g. Nur Skalen von MinSkala bis MaxSkala kommen in Frage. ok = false, wenn g oder w nicht
// positiv oder über MaxSeite ist oder keine erlaubte Skala w trifft. Die Begrenzung der Ausgabe prüft der Aufrufer.
func SkalaFuer(g image.Point, w int, senkrecht bool) (Skala, bool) {
	l, a := g.X, g.Y
	if senkrecht {
		l, a = g.Y, g.X
	}
	if l <= 0 || a <= 0 || w <= 0 || w > MaxSeite || l > MaxSeite || a > MaxSeite {
		return Skala{}, false
	}
	// (l·m + 500 000) / 1 000 000 = w  ⇔  w·10⁶ − 500 000 ≤ l·m < (w+1)·10⁶ − 500 000
	lo := ceilDiv(w*skalaEins-skalaEins/2, l)
	hi := ((w+1)*skalaEins - skalaEins/2 - 1) / l
	if w == 1 { // skaliereAchse hebt alles unter 1 auf 1
		lo = 1
	}
	// Nur erlaubte Skalen (ADR-0059 Nachtrag 7 Punkt 3, Kritik B-3): sonst wiche die Suche an der unteren Grenze auf
	// 9,99 % aus, obwohl 10 % die Breite trifft.
	lo, hi = max(lo, MinSkala*skalaProzent), min(hi, MaxSkala*skalaProzent)
	if lo > hi {
		return Skala{}, false // außerhalb der Grenzen
	}
	genau := float64(w) * skalaEins / float64(l)
	soll := max(1, (w*a*2+l)/(2*l)) // andere Achse nach dem Seitenverhältnis, Halbe aufwärts
	beste, da := 0, false
	for schritt := skalaProzent; schritt >= 1; schritt /= 10 {
		k0, k1 := ceilDiv(lo, schritt), hi/schritt
		if k0 > k1 {
			continue
		}
		k := min(k1, max(k0, int(math.Round(genau/float64(schritt)))))
		if !da {
			beste, da = k*schritt, true // die nächste an w/g auf der gröbsten Stufe, falls keine die andere Achse trifft
		}
		// Kandidaten um die nächste herum, bis die andere Achse passt (höchstens wenige je Stufe).
		for d := 0; d <= k1-k0; d++ {
			for _, kk := range []int{k - d, k + d} {
				if kk >= k0 && kk <= k1 && skaliereAchse(a, kk*schritt) == soll {
					return skalaAus(kk * schritt), true
				}
			}
			if d > 64 {
				break
			}
		}
	}
	return skalaAus(beste), da
}

func ceilDiv(a, b int) int {
	if a <= 0 {
		return 0
	}
	return (a + b - 1) / b
}
