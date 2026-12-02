// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"math"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Umbruch eines Textfelds mit fester Breite (ADR-0021 Nachtrag 30 Punkt 6): eine Rechnung für Renderer, Editor,
// SVG-Export, Treffer und Schild. Ein Text mit BreiteGrenze > 0 wird vor dem Messen in sichtbare Zeilen zerlegt; alle
// Wege, die heute den Inhalt an "\n" teilen, teilen danach den gesetzten Inhalt (gesetzt).

// umbruchSchluessel ist alles, wovon der gesetzte Inhalt abhängt.
type umbruchSchluessel struct {
	f            *sfnt.Font
	inhalt       string
	grad, breite float64
}

// umbruchSpeicher hält den gesetzten Inhalt je Schlüssel, wie tintenSpeicher: Editor und Renderer fragen ihn je Bild ab.
// Geleert, sobald die geschätzte Belegung umbruchSpeicherMax übersteigt. Nur mit schriftMu.
var (
	umbruchSpeicher      = map[umbruchSchluessel]string{}
	umbruchSpeicherBytes int
	umbruchSpeicherMax   = 32 << 20
)

// gesetzt liefert den Inhalt von t mit den Umbrüchen des Textfelds als "\n" (ohne feste Breite den Inhalt selbst).
// Jede Zeile ist schon Zeichenbar. Nur mit schriftMu; s darf nil sein (dann ohne Umbruch).
func (t Text) gesetzt(s *schriftMass) string {
	if t.BreiteGrenze <= 0 || s == nil {
		return t.Inhalt
	}
	k := umbruchSchluessel{s.f, t.Inhalt, t.Schriftgrad, t.BreiteGrenze}
	if g, ok := umbruchSpeicher[k]; ok {
		return g
	}
	var b strings.Builder
	for i, z := range strings.Split(t.Inhalt, "\n") {
		for j, teil := range s.umbrich(Zeichenbar(z), t.Schriftgrad, t.BreiteGrenze) {
			if i > 0 || j > 0 {
				b.WriteByte('\n')
			}
			b.WriteString(teil)
		}
	}
	g := b.String()
	kosten := len(t.Inhalt) + len(g) + tintenEintrag
	if umbruchSpeicherBytes+kosten > umbruchSpeicherMax {
		clear(umbruchSpeicher)
		umbruchSpeicherBytes = 0
	}
	umbruchSpeicher[k] = g
	umbruchSpeicherBytes += kosten
	return g
}

// umbrich zerlegt eine harte Zeile in sichtbare Zeilen, deren Vorschub (wie zeile ihn misst) breite nicht übersteigt:
// an Leerzeichen, die an der Umbruchstelle entfallen; ein Wort, das allein nicht passt, zwischen zwei Zeichen. Jede
// Zeile trägt mindestens ein Zeichen; Leerzeichen lösen nie einen Umbruch aus (sie hängen über). Eine leere Zeile
// bleibt eine leere Zeile.
func (s *schriftMass) umbrich(zeile string, grad, breite float64) []string {
	r := []rune(zeile)
	if len(r) == 0 {
		return []string{""}
	}
	ppem := fixed.Int26_6(math.Round(grad * 64))
	var zeilen []string
	start := 0
	for start < len(r) {
		x := 0.0
		var vorher sfnt.GlyphIndex
		vorherGut, erste := false, true
		// lauf: letzte Folge von Leerzeichen hinter Text in dieser Zeile, [lA, lE); lE > 0 heißt, es gibt eine.
		lA, lE, inLauf := 0, 0, false
		i := start
		brach := false
		for ; i < len(r); i++ {
			gi, m, gut := s.glyph(r[i])
			nx := x // in derselben Reihenfolge wie schriftMass.zeile summiert: erst Unterschneidung, dann Vorschub
			if !erste && gut && vorherGut {
				if k, err := s.f.Kern(&schriftPuffer, vorher, gi, ppem, font.HintingNone); err == nil {
					nx += float64(k) / 64
				}
			}
			nx += m.vorschub * grad
			leer := r[i] == ' '
			if !leer && inLauf { // ein Lauf endet vor diesem Zeichen: Umbruchstelle [lA, lE)
				lE, inLauf = i, false
			}
			if !leer && i > start && nx > breite {
				if lE > start && lA > start {
					zeilen = append(zeilen, string(r[start:lA]))
					start = lE
				} else {
					zeilen = append(zeilen, string(r[start:i]))
					start = i
				}
				brach = true
				break
			}
			if leer && !inLauf {
				lA, inLauf = i, true
			}
			x = nx
			erste, vorher, vorherGut = false, gi, gut
		}
		if !brach {
			zeilen = append(zeilen, string(r[start:]))
			break
		}
	}
	return zeilen
}

// Gesetzt liefert den Inhalt mit den Umbrüchen des Textfelds (siehe gesetzt); ohne feste Breite den Inhalt.
func (t Text) Gesetzt() string {
	if t.BreiteGrenze <= 0 {
		return t.Inhalt
	}
	schriftMu.Lock()
	defer schriftMu.Unlock()
	return t.gesetzt(textSchrift(t))
}

// block ist die Breite, in der die Ausrichtung jede Zeile setzt: die feste Breite des Textfelds, sonst die längste Zeile.
func (t Text) block(zeilen []zeilenTinte) float64 {
	if t.BreiteGrenze > 0 {
		return t.BreiteGrenze
	}
	return blockBreite(zeilen)
}

// FeldBreite ist die Breite, über die der Text gesetzt ist: die feste Breite des Textfelds, sonst der Vorschub der
// längsten Zeile. Die Seitengriffe sitzen um TextInnenabstand Schriftgrade außerhalb (ADR-0021 Nachtrag 30 Punkt 4).
func (t Text) FeldBreite() float64 {
	if t.BreiteGrenze > 0 {
		return t.BreiteGrenze
	}
	b := 0.0
	for _, z := range t.Zeilen() {
		b = max(b, z.Vorschub)
	}
	return b
}

// MitFeldKanten liefert t als Textfeld zwischen den Schild-Kanten links und rechts (Original): Ort und feste Breite
// so, dass das Feld mit Innenabstand dort endet; die Breite ist mindestens ein Schriftgrad (Nachtrag 30 Punkte 2, 4).
// Die rechte Kante gilt, wenn die Mindestbreite greift und haltRechts gesetzt ist, sonst die linke.
func (t Text) MitFeldKanten(links, rechts float64, haltRechts bool) Text {
	d := TextInnenabstand * t.Schriftgrad
	x0, x1 := links+d, rechts-d
	b := max(x1-x0, t.Schriftgrad)
	if haltRechts {
		x0 = x1 - b
	}
	t.Ort.X, t.BreiteGrenze = x0, b
	return t
}
