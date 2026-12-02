// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"bytes"
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Grenzfälle Karte #320 (Kritik Fable, F-1297 bis F-1302): Ein linksbündiges Textfeld ohne Schild rendert pixelgleich wie ein freier Text, dessen Inhalt die
// umgebrochenen Zeilen mit "\n" trägt (eine Rechnung für Umbruch und Zeichnen) — auch über einer Stauch-Naht.
func TestTextfeldGrenzfallFeldWieFreierText(t *testing.T) {
	for _, naht := range []bool{false, true} {
		bild := func(tx document.Text) *image.NRGBA {
			o := image.NewNRGBA(image.Rect(0, 0, 240, 160))
			for i := range o.Pix {
				o.Pix[i] = 0xff
			}
			d, err := document.Neu(o)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := d.Hinzufuegen(tx); err != nil {
				t.Fatal(err)
			}
			if naht {
				if err := d.SetzeStreifen([]document.Streifen{{Von: 60, Bis: 90}}); err != nil {
					t.Fatal(err)
				}
			}
			b, err := Bild(d)
			if err != nil {
				t.Fatal(err)
			}
			return b
		}
		feld := document.Text{Ort: document.Pt(20, 10), Inhalt: "eins zwei drei vier fünf sechs sieben\nacht  neun zehn",
			Schriftgrad: 14, BreiteGrenze: 90, Farbe: color.NRGBA{A: 255}, Unterstrichen: true}
		frei := feld
		frei.BreiteGrenze, frei.Inhalt = 0, feld.Gesetzt()
		if n := strings.Count(frei.Inhalt, "\n"); n < 4 {
			t.Fatalf("Voraussetzung: nur %d Umbrüche in %q", n, frei.Inhalt)
		}
		a, b := bild(feld), bild(frei)
		if !bytes.Equal(a.Pix, b.Pix) {
			t.Errorf("Naht %v: Textfeld und freier Text mit denselben Zeilen rendern verschieden", naht)
		}
	}
}

// Laufzeit des Budgets (Pruefe) und der Zeilen für einen präparierten Text an der Zeichengrenze: eine harte Zeile aus
// 10 000 Zeichen (MaxTextZeichen) im Feld der Breite 1 (jedes Zeichen eine Zeile) gegen den Vergleichsfall von vor #320
// (5000 Zeilen über "\n"). Beobachtung, kein Soll.
func TestTextfeldGrenzfallBudgetLaufzeit(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	for _, fall := range []struct {
		name string
		tx   document.Text
	}{
		{"vorher: 5000 harte Zeilen", document.Text{Inhalt: strings.Repeat("a\n", 5000), Schriftgrad: 1}},
		{"Feld Breite 1, 10000 Zeichen", document.Text{Inhalt: strings.Repeat("a", 10000), Schriftgrad: 1, BreiteGrenze: 1}},
		{"Feld Breite 1, 10000 Zeichen mit Leerzeichen", document.Text{Inhalt: strings.Repeat("a ", 5000), Schriftgrad: 1, BreiteGrenze: 1}},
	} {
		o := image.NewNRGBA(image.Rect(0, 0, 64, 64))
		d, err := document.Neu(o)
		if err != nil {
			t.Fatal(err)
		}
		fall.tx.Farbe = color.NRGBA{A: 255}
		if _, err := d.Hinzufuegen(fall.tx); err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		err = Pruefe(d)
		erst := time.Since(start)
		start = time.Now()
		_ = Pruefe(d)
		t.Logf("%s: Pruefe %v (zweites Mal %v), Ergebnis %v, Zeilen %d", fall.name, erst, time.Since(start), err, len(fall.tx.Zeilen()))
	}
}
