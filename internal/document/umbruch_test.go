// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"math/rand"
	"strings"
	"testing"
)

// zeilenText liefert die sichtbaren Zeilen eines Texts als Liste.
func zeilenText(t Text) []string {
	var r []string
	for _, z := range t.Zeilen() {
		r = append(r, z.Text)
	}
	return r
}

// Ohne feste Breite bricht nichts um (ADR-0021 Nachtrag 30 Punkt 6).
func TestUmbruchOhneBreite(t *testing.T) {
	tx := Text{Ort: Pt(0, 0), Inhalt: "eins zwei drei vier fünf sechs sieben", Schriftgrad: 20}
	if z := zeilenText(tx); len(z) != 1 || z[0] != tx.Inhalt {
		t.Fatalf("Zeilen %q, Soll eine unveränderte Zeile", z)
	}
	if tx.Gesetzt() != tx.Inhalt {
		t.Fatalf("Gesetzt %q", tx.Gesetzt())
	}
}

// Umbruch an Leerzeichen: jede Zeile passt in die Breite, die Leerzeichen an der Umbruchstelle entfallen, die Wörter
// bleiben in ihrer Reihenfolge.
func TestUmbruchAnLeerzeichen(t *testing.T) {
	tx := Text{Ort: Pt(10, 10), Inhalt: "eins zwei drei vier fünf sechs sieben acht", Schriftgrad: 20}
	tx.BreiteGrenze = tx.Vorschub("eins zwei drei") + 0.5
	z := zeilenText(tx)
	if len(z) < 3 {
		t.Fatalf("Zeilen %q, Soll mindestens drei", z)
	}
	if z[0] != "eins zwei drei" {
		t.Errorf("erste Zeile %q, Soll %q", z[0], "eins zwei drei")
	}
	for _, zeile := range z {
		if strings.HasPrefix(zeile, " ") || strings.HasSuffix(zeile, " ") {
			t.Errorf("Zeile %q beginnt oder endet mit Leerzeichen", zeile)
		}
		if v := tx.Vorschub(zeile); v > tx.BreiteGrenze+1e-9 {
			t.Errorf("Zeile %q: Vorschub %.2f über der Breite %.2f", zeile, v, tx.BreiteGrenze)
		}
	}
	if strings.Join(z, " ") != tx.Inhalt {
		t.Errorf("zusammengesetzt %q, Soll %q", strings.Join(z, " "), tx.Inhalt)
	}
}

// Harte Zeilenumbrüche bleiben, eine leere Zeile bleibt leer.
func TestUmbruchHarteZeilen(t *testing.T) {
	tx := Text{Ort: Pt(0, 0), Inhalt: "a\n\nb", Schriftgrad: 20, BreiteGrenze: 200}
	if z := zeilenText(tx); len(z) != 3 || z[0] != "a" || z[1] != "" || z[2] != "b" {
		t.Fatalf("Zeilen %q, Soll [a  b]", z)
	}
}

// Ein Wort, das allein nicht passt, bricht zwischen Zeichen; jede Zeile trägt mindestens ein Zeichen, auch wenn schon
// ein Zeichen breiter ist als das Feld.
func TestUmbruchLangesWort(t *testing.T) {
	tx := Text{Ort: Pt(0, 0), Inhalt: "Donaudampfschifffahrt", Schriftgrad: 20}
	tx.BreiteGrenze = tx.Vorschub("Donau") + 0.5
	z := zeilenText(tx)
	if len(z) < 3 || strings.Join(z, "") != tx.Inhalt {
		t.Fatalf("Zeilen %q", z)
	}
	for _, zeile := range z {
		if zeile == "" || tx.Vorschub(zeile) > tx.BreiteGrenze+1e-9 && len([]rune(zeile)) > 1 {
			t.Errorf("Zeile %q passt nicht (Breite %.2f)", zeile, tx.BreiteGrenze)
		}
	}
	tx.BreiteGrenze = 1
	z = zeilenText(tx)
	if len(z) != len([]rune(tx.Inhalt)) {
		t.Fatalf("Breite 1: %d Zeilen, Soll je Zeichen eine (%q)", len(z), z)
	}
}

// Zufällige Texte: Zusammengesetzt ergeben die Zeilen den Inhalt (bis auf entfallene Leerzeichen an Umbruchstellen),
// keine Zeile mit mehr als einem Zeichen ist breiter als das Feld, und eine Zeile mit Platz für das nächste Wort hätte
// es aufgenommen (gierig).
func TestUmbruchZufall(t *testing.T) {
	zufall := rand.New(rand.NewSource(320))
	woerter := []string{"a", "bb", "Text", "Umbruch", "WWWW", "il", "Schnapp", "Sprechblase", "x"}
	for n := 0; n < 300; n++ {
		var b strings.Builder
		for i := 0; i < 1+zufall.Intn(20); i++ {
			if i > 0 {
				b.WriteString(strings.Repeat(" ", 1+zufall.Intn(1+n%2))) // jeder zweite Fall mit doppelten Leerzeichen
			}
			b.WriteString(woerter[zufall.Intn(len(woerter))])
		}
		tx := Text{Ort: Pt(0, 0), Inhalt: b.String(), Schriftgrad: float64(10 + zufall.Intn(40))}
		tx.BreiteGrenze = 5 + zufall.Float64()*300
		z := zeilenText(tx)
		ohne := func(s string) string { return strings.ReplaceAll(s, " ", "") } // lange Wörter brechen im Wort
		if ohne(strings.Join(z, "")) != ohne(tx.Inhalt) {
			t.Fatalf("Inhalt %q, Breite %.1f: Zeilen %q verlieren Text", tx.Inhalt, tx.BreiteGrenze, z)
		}
		for i, zeile := range z {
			if len([]rune(zeile)) > 1 && tx.Vorschub(zeile) > tx.BreiteGrenze+1e-9 {
				t.Fatalf("Inhalt %q, Breite %.1f: Zeile %q zu breit", tx.Inhalt, tx.BreiteGrenze, zeile)
			}
			if i+1 < len(z) {
				// Gierig: Das ganze nächste Wort hätte noch gepasst. Nur bei einfachen Leerzeichen eindeutig prüfbar.
				naechstes, _, _ := strings.Cut(z[i+1], " ")
				if k := zeile + " " + naechstes; !strings.Contains(tx.Inhalt, "  ") &&
					(strings.Contains(tx.Inhalt, k+" ") || strings.HasSuffix(tx.Inhalt, k)) && // ganzes Wort
					tx.Vorschub(k) <= tx.BreiteGrenze-1e-9 && tx.Vorschub(naechstes) <= tx.BreiteGrenze {
					t.Fatalf("Inhalt %q, Breite %.1f: %q hätte %q noch aufgenommen", tx.Inhalt, tx.BreiteGrenze, zeile, naechstes)
				}
			}
		}
	}
}

// Die Ausrichtung gilt in der festen Breite, das Schild reicht über das ganze Feld (ADR-0021 Nachtrag 30 Punkt 6).
func TestUmbruchAusrichtungUndSchild(t *testing.T) {
	tx := Text{Ort: Pt(100, 50), Inhalt: "kurz", Schriftgrad: 20, BreiteGrenze: 300, Ausrichtung: AusrichtungMitte}
	z := tx.Zeilen()[0]
	if want := 100 + (300-z.Vorschub)/2; z.X < want-1e-9 || z.X > want+1e-9 {
		t.Errorf("zentriert: X %.3f, Soll %.3f", z.X, want)
	}
	tx.Ausrichtung = AusrichtungRechts
	if z := tx.Zeilen()[0]; z.X+z.Vorschub < 400-1e-9 || z.X+z.Vorschub > 400+1e-9 {
		t.Errorf("rechts: Ende %.3f, Soll 400", z.X+z.Vorschub)
	}
	tx.Ausrichtung = AusrichtungLinks
	g := tx.Grenzen()
	d := TextInnenabstand * 20
	if g.Min.X > 100-d+1e-9 || g.Max.X < 400+d-1e-9 {
		t.Errorf("Schild %v reicht nicht über das Feld [100, 400] plus Innenabstand %.1f", g, d)
	}
	frei := tx
	frei.BreiteGrenze = 0
	if frei.Grenzen().Breite() >= g.Breite() {
		t.Errorf("freier Text %v nicht schmaler als das Feld %v", frei.Grenzen(), g)
	}
	// Umgebrochen wächst die Höhe.
	lang := Text{Ort: Pt(0, 0), Inhalt: "eins zwei drei vier fünf sechs", Schriftgrad: 20}
	h1 := lang.Grenzen().Hoehe()
	lang.BreiteGrenze = lang.Vorschub("eins zwei")
	if h2 := lang.Grenzen().Hoehe(); h2 <= h1*2 {
		t.Errorf("Höhe mit Umbruch %.1f, ohne %.1f: Soll deutlich höher", h2, h1)
	}
}

// Unterstriche folgen den umgebrochenen Zeilen: je sichtbarer Zeile mit Vorschub ein Strich.
func TestUmbruchStriche(t *testing.T) {
	tx := Text{Ort: Pt(0, 0), Inhalt: "eins zwei drei", Schriftgrad: 20, Unterstrichen: true}
	tx.BreiteGrenze = max(tx.Vorschub("eins"), tx.Vorschub("zwei"), tx.Vorschub("drei")) + 0.5
	if n, z := len(tx.Striche()), len(tx.Zeilen()); n != z || z != 3 {
		t.Errorf("%d Striche bei %d Zeilen, Soll je drei", n, z)
	}
}

// Führende Leerzeichen einer harten Zeile sind keine Umbruchstelle: Passt schon das erste Wort nicht, bricht es im Wort
// statt eine leere Zeile zu setzen.
func TestUmbruchEinrueckung(t *testing.T) {
	tx := Text{Ort: Pt(0, 0), Inhalt: "  Donaudampfschiff", Schriftgrad: 20}
	tx.BreiteGrenze = tx.Vorschub("  Donau") + 0.5
	z := zeilenText(tx)
	if len(z) < 2 || !strings.HasPrefix(z[0], "  D") {
		t.Fatalf("Zeilen %q, Soll erste Zeile mit Einrückung und Wortanfang", z)
	}
}

// Der Umbruch misst mit Unterschneidung wie die Zeile selbst: „AVAV“ passt in genau seinen Vorschub (mit Paar
// (A,V) = -0,12 em), ohne Unterschneidung wäre es zu breit.
func TestUmbruchMitUnterschneidung(t *testing.T) {
	ladeTestkern(t)
	tx := Text{Ort: Pt(0, 0), Inhalt: "AVAV", Schriftgrad: 100, Schrift: testkern}
	tx.BreiteGrenze = tx.Vorschub("AVAV") + 0.5
	if z := zeilenText(tx); len(z) != 1 {
		t.Fatalf("Zeilen %q, Soll eine Zeile", z)
	}
}
