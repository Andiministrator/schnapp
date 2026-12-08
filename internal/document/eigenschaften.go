// SPDX-License-Identifier: GPL-3.0-or-later

package document

// Angaben zum Bild (ADR-0077 Punkt 1): Titel, Autor, Copyright, Beschreibung. Sie gehören zum Dokument wie die
// Bildeffekte (Rückgängig, ungesichert, Rettungskopie, Export) und stehen in der Arbeitsdatei in s:meta.

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Grenzen der Eigenschaften in Zeichen (Runen).
const (
	MaxEigenschaftZeile = 200  // Titel, Autor, Copyright: eine Zeile
	MaxBeschreibung     = 2000 // Beschreibung: mit Zeilenumbrüchen
)

// Eigenschaften sind die Angaben zum Bild, die der Nutzer pflegt (Tafel „Properties…“). Der Nullwert hat keine.
type Eigenschaften struct {
	Titel        string
	Autor        string
	Copyright    string
	Beschreibung string
}

// Leer meldet, ob keine Angabe gesetzt ist.
func (e Eigenschaften) Leer() bool { return e == Eigenschaften{} }

// Bereinige bringt e in die gespeicherte Form: Steuerzeichen fallen weg (in der Beschreibung bleibt der Umbruch, \r\n
// und \r werden zu \n), Leerraum am Rand ebenso. Die Grenzen prüft PruefeEigenschaften.
func (e Eigenschaften) Bereinige() Eigenschaften {
	return Eigenschaften{
		Titel:        bereinigeZeile(e.Titel, false),
		Autor:        bereinigeZeile(e.Autor, false),
		Copyright:    bereinigeZeile(e.Copyright, false),
		Beschreibung: bereinigeZeile(e.Beschreibung, true),
	}
}

func bereinigeZeile(s string, umbruch bool) string {
	s = strings.ToValidUTF8(s, "")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '\n' && umbruch:
			return r
		case r == '\n' || r == '\t':
			return ' '
		case unicode.IsControl(r), r == '\u2028', r == '\u2029':
			return -1
		}
		return r
	}, s)
	return strings.TrimSpace(s)
}

// KuerzeZeile kürzt s auf MaxEigenschaftZeile Zeichen (Leerraum am neuen Ende fällt weg).
func KuerzeZeile(s string) string {
	if utf8.RuneCountInString(s) <= MaxEigenschaftZeile {
		return s
	}
	return strings.TrimSpace(string([]rune(s)[:MaxEigenschaftZeile]))
}

// PruefeEigenschaften prüft e gegen die Grenzen: bereinigt (Bereinige ändert nichts) und nicht zu lang.
func PruefeEigenschaften(e Eigenschaften) error {
	if e.Bereinige() != e {
		return fmt.Errorf("document: Eigenschaften enthalten Steuerzeichen oder Leerraum am Rand")
	}
	for _, f := range []struct {
		name string
		wert string
		max  int
	}{{"Titel", e.Titel, MaxEigenschaftZeile}, {"Autor", e.Autor, MaxEigenschaftZeile},
		{"Copyright", e.Copyright, MaxEigenschaftZeile}, {"Beschreibung", e.Beschreibung, MaxBeschreibung}} {
		if n := utf8.RuneCountInString(f.wert); n > f.max {
			return fmt.Errorf("document: %s mit %d Zeichen, höchstens %d", f.name, n, f.max)
		}
	}
	return nil
}

// Eigenschaften liefert die Angaben zum Bild.
func (d *Dokument) Eigenschaften() Eigenschaften { return d.eigenschaften }

type eigenschaftenAendern struct{ alt, neu Eigenschaften }

func (b eigenschaftenAendern) ausfuehren(d *Dokument)    { d.eigenschaften = b.neu }
func (b eigenschaftenAendern) zuruecknehmen(d *Dokument) { d.eigenschaften = b.alt }

// SetzeEigenschaften bereinigt e und setzt es als einen Rückgängig-Schritt; gleiche Angaben noch einmal sind kein
// Schritt. Zu lange Angaben werden abgelehnt (die Tafel begrenzt vorher).
func (d *Dokument) SetzeEigenschaften(e Eigenschaften) error {
	if d.zug != nil {
		return ErrZugLaeuft
	}
	e = e.Bereinige()
	if err := PruefeEigenschaften(e); err != nil {
		return err
	}
	if e == d.eigenschaften {
		return nil
	}
	d.fuehreAus(eigenschaftenAendern{d.eigenschaften, e})
	return nil
}

// LadeEigenschaften setzt die Angaben beim Laden einer Datei oder für eine neue Aufnahme, ohne Verlaufsschritt (wie
// SetzeAngaben die übrigen Angaben). Geprüft wie SetzeEigenschaften, aber nicht bereinigt: eine Datei mit
// Steuerzeichen ist beschädigt.
func (d *Dokument) LadeEigenschaften(e Eigenschaften) error {
	if d.zug != nil {
		return ErrZugLaeuft
	}
	if err := PruefeEigenschaften(e); err != nil {
		return err
	}
	d.eigenschaften = e
	return nil
}
