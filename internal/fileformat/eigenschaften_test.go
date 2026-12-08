// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

// ADR-0077 Punkt 2: Titel, Autor, Copyright, Beschreibung in s:meta, Format 15 nur mit den neuen Attributen.

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

var alleEigenschaften = document.Eigenschaften{Titel: "Ein Titel <&\">", Autor: "Erika Muster",
	Copyright: "© 2026 Erika Muster", Beschreibung: "Zeile eins\nZeile zwei\tmit Tab-Ersatz"}

func TestEigenschaftenRundlauf(t *testing.T) {
	d := volles(t)
	e := alleEigenschaften
	if err := d.SetzeEigenschaften(e); err != nil {
		t.Fatal(err)
	}
	e = e.Bereinige() // Tab wird Leerzeichen
	if !strings.Contains(e.Beschreibung, "\n") || strings.Contains(e.Beschreibung, "\t") {
		t.Fatalf("Bereinige: %q", e.Beschreibung)
	}
	svg := string(svgArbeitsdatei(d, Metadaten{Autor: "nicht aus den Metadaten"}))
	if !strings.Contains(svg, `s:format="15"`) || strings.Contains(svg, "nicht aus den Metadaten") ||
		!strings.Contains(svg, `s:beschreibung="Zeile eins&#xA;Zeile zwei mit Tab-Ersatz"`) {
		t.Errorf("SVG: %s", svg)
	}
	g, err := LeseArbeitsdatei(bytes.NewReader(schreibe(t, d, Metadaten{})))
	if err != nil {
		t.Fatal(err)
	}
	if got := g.Dokument.Eigenschaften(); got != e {
		t.Errorf("gelesen %+v, soll %+v", got, e)
	}
	if g.Meta.Autor != e.Autor {
		t.Errorf("Meta.Autor %q", g.Meta.Autor)
	}
	if g.Dokument.KannRueckgaengig() {
		t.Error("Lesen hinterlässt einen Rückgängig-Schritt")
	}
}

// Nur der Autor (s:autor seit Version 1) hebt die Version nicht; ohne Angaben kein Attribut.
func TestEigenschaftenVersion(t *testing.T) {
	d := beispielDok(t, 20, 10)
	if svg := string(svgArbeitsdatei(d, Metadaten{})); !strings.Contains(svg, `s:format="1"`) ||
		strings.Contains(svg, "s:autor") || strings.Contains(svg, "s:titel") {
		t.Errorf("ohne Angaben: %s", svg)
	}
	if err := d.SetzeEigenschaften(document.Eigenschaften{Autor: "A"}); err != nil {
		t.Fatal(err)
	}
	if svg := string(svgArbeitsdatei(d, Metadaten{})); !strings.Contains(svg, `s:format="1"`) ||
		!strings.Contains(svg, `s:autor="A"`) {
		t.Errorf("nur Autor: %s", svg)
	}
	for _, e := range []document.Eigenschaften{{Titel: "T"}, {Copyright: "C"}, {Beschreibung: "B"}} {
		if err := d.SetzeEigenschaften(e); err != nil {
			t.Fatal(err)
		}
		if svg := string(svgArbeitsdatei(d, Metadaten{})); !strings.Contains(svg, `s:format="15"`) {
			t.Errorf("%+v: %s", e, svg)
		}
	}
}

// Vor Version 15 gelten die neuen Attribute nicht; zu lange oder mit Steuerzeichen heißt beschädigt.
func TestEigenschaftenLesen(t *testing.T) {
	d := beispielDok(t, 20, 10)
	daten := schreibe(t, d, Metadaten{})
	// lies setzt die Version und ersetzt den Anfang von s:meta.
	lies := func(version, meta string) (*Gelesen, error) {
		svg := string(svgArbeitsdatei(d, Metadaten{}))
		if !strings.Contains(svg, `s:format="1"`) || strings.Count(svg, `<s:meta`) != 1 {
			t.Fatalf("Ausgang: %s", svg)
		}
		svg = strings.Replace(svg, `s:format="1"`, `s:format="`+version+`"`, 1)
		svg = strings.Replace(svg, `<s:meta`, meta, 1)
		return LeseArbeitsdatei(bytes.NewReader(ersetzeBlock(t, daten, "snAP", zlibVon(svg))))
	}
	if g, err := lies("14", `<s:meta s:titel="alt"`); err != nil || g.Dokument.Eigenschaften().Titel != "" {
		t.Errorf("Version 14 mit s:titel: %v", err)
	}
	// Vor Version 15 war s:autor ohne Grenze: bereinigt und gekürzt, nicht beschädigt (Kritik 08.12. K-5).
	if g, err := lies("14", `<s:meta s:autor=" Jo&#x9;`+strings.Repeat("y", document.MaxEigenschaftZeile)+`"`); err != nil ||
		len([]rune(g.Dokument.Eigenschaften().Autor)) != document.MaxEigenschaftZeile ||
		!strings.HasPrefix(g.Dokument.Eigenschaften().Autor, "Jo y") {
		t.Errorf("alter Autor: %v", err)
	}
	lang := strings.Repeat("x", document.MaxEigenschaftZeile+1)
	for _, meta := range []string{`<s:meta s:titel="` + lang + `"`, `<s:meta s:titel="a&#x1;b"`, `<s:meta s:autor=" a"`,
		`<s:meta s:titel="Titel&#xA0;"`, `<s:meta s:copyright="&#x3000;C"`} { // Leerraum nach Unicode (F-1641, format.md 6)
		if _, err := lies("15", meta); !errors.Is(err, ErrBeschaedigt) {
			t.Errorf("%s: Fehler %v, will beschädigt", meta[:min(len(meta), 30)], err)
		}
	}
	if g, err := lies("15", `<s:meta s:titel="T" s:copyright="C"`); err != nil ||
		g.Dokument.Eigenschaften() != (document.Eigenschaften{Titel: "T", Copyright: "C"}) {
		t.Errorf("Version 15: %v", err)
	}
}

// Bereinige und Grenzen.
func TestEigenschaftenBereinigen(t *testing.T) {
	e := document.Eigenschaften{Titel: " a\nb\x00c ", Beschreibung: "x\r\ny\rz "}.Bereinige()
	if e.Titel != "a bc" || e.Beschreibung != "x\ny\nz" {
		t.Errorf("%+v", e)
	}
	if err := document.PruefeEigenschaften(document.Eigenschaften{Beschreibung: strings.Repeat("ä", document.MaxBeschreibung)}); err != nil {
		t.Errorf("Grenze genau: %v", err)
	}
	if err := document.PruefeEigenschaften(document.Eigenschaften{Beschreibung: strings.Repeat("ä", document.MaxBeschreibung+1)}); err == nil {
		t.Error("über der Grenze ohne Fehler")
	}
}

// Auch das Lesen nur der Angaben (Index der Bibliothek) prüft die Eigenschaften: Wer nur LeseMetadaten ruft, sieht eine
// Datei mit zu langem Titel als beschädigt wie beim vollen Lesen (ADR-0077 Punkt 2, Mutant E7).
func TestEigenschaftenLeseMetadatenPrueft(t *testing.T) {
	d := beispielDok(t, 20, 10)
	daten := schreibe(t, d, Metadaten{})
	svg := string(svgArbeitsdatei(d, Metadaten{}))
	svg = strings.Replace(svg, `s:format="1"`, `s:format="15"`, 1)
	svg = strings.Replace(svg, `<s:meta`, `<s:meta s:titel="`+strings.Repeat("x", document.MaxEigenschaftZeile+1)+`"`, 1)
	b := ersetzeBlock(t, daten, "snAP", zlibVon(svg))
	if _, err := LeseMetadaten(bytes.NewReader(b)); !errors.Is(err, ErrBeschaedigt) {
		t.Errorf("LeseMetadaten: %v, will beschädigt", err)
	}
}
