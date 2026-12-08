// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Logik der Tafel „Properties…“ (ADR-0077 Punkt 4) ohne Zeichnen: vier Felder (Titel, Autor, Copyright,
// Beschreibung), Fokus, Tasten. Zeichnen und Ereignisse in eigenschaftentafel.go.

import (
	"image"
	"strings"
	"unicode/utf8"

	"gioui.org/io/key"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Ziele der Tafel (Tab-Folge).
const (
	eigTitel = iota
	eigAutor
	eigCopyright
	eigBeschreibung
	eigAbbrechen
	eigOK
	eigAnzahl
)

// eigenschaftenTafel ist der Zustand der offenen Tafel.
type eigenschaftenTafel struct {
	offen bool
	ziel  int
	// felder: Text der vier Felder (Stelle eigTitel … eigBeschreibung)
	felder [eigBeschreibung + 1]string
	// nachher: nach „OK“ wieder die Export- bzw. Web-Tafel zeigen, wenn sie über „Edit…“ geöffnet wurde.
	nachher func()

	knopf  [eigAnzahl]widget.Clickable
	kreuz  widget.Clickable
	rahmen etRahmen
}

// etRahmen sind die zuletzt gezeichneten Lagen (Fensterpixel) für Tests und Drehbücher.
type etRahmen struct {
	tafel, kreuz image.Rectangle
	ziel         [eigAnzahl]image.Rectangle
}

// etHandlung ist, was eine Taste in der Tafel auslöst.
type etHandlung int

const (
	etNichts etHandlung = iota
	etSchliessen
	etAnwenden
)

// oeffne füllt die Felder mit den Angaben e.
func (t *eigenschaftenTafel) oeffne(e document.Eigenschaften) {
	*t = eigenschaftenTafel{offen: true, ziel: eigTitel,
		felder: [eigBeschreibung + 1]string{e.Titel, e.Autor, e.Copyright, e.Beschreibung}}
}

// angaben liefert den Stand der Felder.
func (t *eigenschaftenTafel) angaben() document.Eigenschaften {
	return document.Eigenschaften{Titel: t.felder[eigTitel], Autor: t.felder[eigAutor], Copyright: t.felder[eigCopyright],
		Beschreibung: t.felder[eigBeschreibung]}
}

// etGrenze ist die höchste Zahl der Zeichen im Feld f.
func etGrenze(f int) int {
	if f == eigBeschreibung {
		return document.MaxBeschreibung
	}
	return document.MaxEigenschaftZeile
}

// tippe hängt Text an das Feld mit Fokus; Steuerzeichen fallen weg (ein Umbruch nur in der Beschreibung), über der
// Grenze wird abgeschnitten.
func (t *eigenschaftenTafel) tippe(s string) {
	if t.ziel > eigBeschreibung {
		return
	}
	f := t.ziel
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\n' || r == '\r':
			if f == eigBeschreibung {
				b.WriteRune('\n')
			} else {
				b.WriteRune(' ')
			}
		case r == '\t':
			b.WriteRune(' ')
		case r < 0x20 || r == 0x7f || r >= 0x80 && r < 0xa0 || r == ' ' || r == ' ':
		default:
			b.WriteRune(r)
		}
	}
	neu := t.felder[f] + b.String()
	if utf8.RuneCountInString(neu) > etGrenze(f) {
		neu = string([]rune(neu)[:etGrenze(f)])
	}
	t.felder[f] = neu
}

// loesche nimmt das letzte Zeichen des Felds mit Fokus weg.
func (t *eigenschaftenTafel) loesche() {
	if t.ziel > eigBeschreibung || t.felder[t.ziel] == "" {
		return
	}
	r := []rune(t.felder[t.ziel])
	t.felder[t.ziel] = string(r[:len(r)-1])
}

// tab fährt den Fokus um d weiter (reihum).
func (t *eigenschaftenTafel) tab(d int) { t.ziel = (t.ziel + d + eigAnzahl) % eigAnzahl }

// taste verarbeitet eine gedrückte Taste: Esc schließt, Enter übernimmt (Umschalt+Enter in der Beschreibung ist ein
// Umbruch; auf „Cancel“ schließt Enter), Tab und Pfeile fahren den Fokus, die Rücktaste löscht. Die Leertaste meldet
// die Tafel nicht an: Sie kommt als getippter Text (tippe).
func (t *eigenschaftenTafel) taste(n key.Name, m key.Modifiers) etHandlung {
	switch n {
	case key.NameEscape:
		return etSchliessen
	case key.NameReturn, key.NameEnter:
		switch {
		case t.ziel == eigBeschreibung && m.Contain(key.ModShift):
			t.tippe("\n")
		case t.ziel == eigAbbrechen:
			return etSchliessen
		default:
			return etAnwenden
		}
	case key.NameTab:
		if m.Contain(key.ModShift) {
			t.tab(-1)
		} else {
			t.tab(1)
		}
	case key.NameUpArrow:
		t.tab(-1)
	case key.NameDownArrow:
		t.tab(1)
	case key.NameDeleteBackward:
		t.loesche()
	}
	return etNichts
}
