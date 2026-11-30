// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"bytes"
	"strings"
	"testing"
)

// skalaBeispiel ist das Beispiel „scale“ (Ausgabeskala 50 %, Version 7) als Datei und SVG.
func skalaBeispiel(t *testing.T) (png []byte, svg string) {
	t.Helper()
	for _, b := range beispiele() {
		if b.name == "scale" {
			_, png = beispielDatei(t, b)
			return png, string(entpackeSVG(t, png))
		}
	}
	t.Fatal("Beispiel scale fehlt")
	return nil, ""
}

// ADR-0059 Nachtrag 3 Punkt 6: s:skala ist Darstellung. Fehlt es, ist es ungültig, außerhalb 10 bis 400 oder steht es
// in einer Datei unter Version 7, gilt 100 % — die Datei ist nicht beschädigt.
func TestSkalaLesen(t *testing.T) {
	png, svg := skalaBeispiel(t)
	if !strings.Contains(svg, `s:format="7"`) || !strings.Contains(svg, `s:skala="50"`) {
		t.Fatalf("Beispiel: %s", svg)
	}
	g, err := LeseArbeitsdatei(bytes.NewReader(png))
	if err != nil || g.Dokument.Skala() != 50 {
		t.Fatalf("Skala %v, %v", g, err)
	}
	if g.Dokument.KannRueckgaengig() {
		t.Error("Laden der Skala ist ein Rückgängig-Schritt")
	}
	for name, ersetze := range map[string][2]string{
		"Version 6":   {`s:format="7"`, `s:format="6"`},
		"keine Zahl":  {`s:skala="50"`, `s:skala="halb"`},
		"Plus":        {`s:skala="50"`, `s:skala="+50"`},
		"Komma":       {`s:skala="50"`, `s:skala="50.5"`},
		"zu klein":    {`s:skala="50"`, `s:skala="9"`},
		"zu groß":     {`s:skala="50"`, `s:skala="401"`},
		"leer":        {`s:skala="50"`, `s:skala=""`},
		"ohne Angabe": {` s:skala="50"`, ``},
	} {
		v := strings.Replace(svg, ersetze[0], ersetze[1], 1)
		if v == svg {
			t.Fatalf("%s: nichts ersetzt", name)
		}
		g, err := LeseArbeitsdatei(bytes.NewReader(pngMitSVG(t, png, v)))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if g.Dokument.Skala() != 100 {
			t.Errorf("%s: Skala %d, erwartet 100", name, g.Dokument.Skala())
		}
	}
	// Grenzen selbst gelten.
	for _, p := range []string{"10", "400"} {
		v := strings.Replace(svg, `s:skala="50"`, `s:skala="`+p+`"`, 1)
		g, err := LeseArbeitsdatei(bytes.NewReader(pngMitSVG(t, png, v)))
		if err != nil || g.Dokument.Skala() == 100 {
			t.Errorf("Skala %s: %v", p, err)
		}
	}
}

// Version 7 nur mit einer Skala außer 100 % (docs/format.md §12 Regel 7); zurück auf 100 % schreibt wieder die
// kleinste Version.
func TestSkalaVersion(t *testing.T) {
	d := beispielDok(t, 64, 48)
	if v := dokumentVersion(d); v != 1 {
		t.Fatalf("ohne Skala Version %d", v)
	}
	if err := d.SetzeSkala(75); err != nil {
		t.Fatal(err)
	}
	if v := dokumentVersion(d); v != versionSkala {
		t.Errorf("mit Skala Version %d", v)
	}
	if s := string(svgArbeitsdatei(d, Metadaten{})); !strings.Contains(s, `s:skala="75"`) {
		t.Errorf("s:skala fehlt: %s", s)
	}
	if err := d.SetzeSkala(100); err != nil {
		t.Fatal(err)
	}
	if v, s := dokumentVersion(d), string(svgArbeitsdatei(d, Metadaten{})); v != 1 || strings.Contains(s, "s:skala") {
		t.Errorf("100 %%: Version %d, %s", v, s)
	}
}

// Die Rettungskopie (Angaben) trägt die Skala mit.
func TestSkalaInAngaben(t *testing.T) {
	d := beispielDok(t, 64, 48)
	if err := d.SetzeSkala(33); err != nil {
		t.Fatal(err)
	}
	a, err := LeseAngaben(bytes.NewReader(AngabenSVG(d)))
	if err != nil || a.Skala != 33 {
		t.Fatalf("Angaben %+v, %v", a, err)
	}
	e := beispielDok(t, 64, 48)
	if err := e.SetzeAngaben(a.Objekte, a.Zuschnitt, a.Streifen, a.Kante, a.Leinwand, a.Skala, a.Effekte); err != nil {
		t.Fatal(err)
	}
	if e.Skala() != 33 {
		t.Errorf("nach SetzeAngaben %d", e.Skala())
	}
}

// Der SVG-Export setzt nur width/height auf die Ausgabegröße, die viewBox bleibt (Punkt 3).
func TestSkalaSVGExport(t *testing.T) {
	d := beispielDok(t, 64, 48)
	if err := d.SetzeSkala(150); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := ExportiereSVG(&b, d); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), `<svg xmlns="http://www.w3.org/2000/svg" width="96" height="72" viewBox="0 0 64 48"`) {
		t.Errorf("Kopf: %.300s", b.String())
	}
}
