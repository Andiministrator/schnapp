// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"bytes"
	"errors"
	"image/color"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

func flaecheDok(t *testing.T) (*document.Dokument, document.Freihand) {
	t.Helper()
	d := beispielDok(t, 64, 48)
	f := document.NeuerFreihand([]document.Punkt{document.Pt(4, 4), document.Pt(40.25, 6), document.Pt(20, 30.5)},
		document.Strich{Farbe: color.NRGBA{R: 200, G: 100, A: 255}})
	f.Flaeche = true
	fuege(t, d, f)
	return d, f
}

// ADR-0063 Nachtrag 4: Eine Freihand-Fläche hebt die Version auf 12, steht als s:flaeche="true" mit einem
// geschlossenen, gefüllten Pfad und übersteht den Rundlauf; unter Version 12 ist s:flaeche unbekannter Inhalt (ein
// offener Strich), ein anderer Wert beschädigt die Datei.
func TestFlaecheRundlauf(t *testing.T) {
	d, _ := flaecheDok(t)
	if v := dokumentVersion(d); v != versionFlaeche {
		t.Fatalf("Version %d, Soll %d", v, versionFlaeche)
	}
	svg := string(AngabenSVG(d))
	if !strings.Contains(svg, `s:flaeche="true"`) || !strings.Contains(svg, `z" fill="#c86400"`) ||
		!strings.Contains(svg, `stroke="none"`) {
		t.Errorf("Darstellung: %s", svg)
	}
	var buf bytes.Buffer
	if err := SchreibeArbeitsdatei(&buf, d, d.Ansichtsbild(), Metadaten{}); err != nil {
		t.Fatal(err)
	}
	g, err := LeseArbeitsdatei(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if o := g.Dokument.Objekte()[0]; !document.Gleich(o, d.Objekte()[0]) || !o.(document.Freihand).Flaeche {
		t.Errorf("gelesen %+v", o)
	}
	alt := ersetzeSVG(t, buf.Bytes(), func(s string) string { return strings.Replace(s, `s:format="12"`, `s:format="11"`, 1) })
	g, err = LeseArbeitsdatei(bytes.NewReader(alt))
	if err != nil {
		t.Fatal(err)
	}
	if g.Dokument.Objekte()[0].(document.Freihand).Flaeche {
		t.Error("Version 11: Fläche gelesen")
	}
	kaputt := ersetzeSVG(t, buf.Bytes(), func(s string) string { return strings.Replace(s, `s:flaeche="true"`, `s:flaeche="yes"`, 1) })
	if _, err := LeseArbeitsdatei(bytes.NewReader(kaputt)); !errors.Is(err, ErrBeschaedigt) {
		t.Errorf("s:flaeche=\"yes\": %v", err)
	}
	// Ohne Fläche: keine Version 12, kein s:flaeche.
	d2 := beispielDok(t, 64, 48)
	fuege(t, d2, document.NeuerFreihand([]document.Punkt{document.Pt(4, 4), document.Pt(40, 6)}, document.Strich{Breite: 2,
		Farbe: color.NRGBA{A: 255}}))
	if v := dokumentVersion(d2); v == versionFlaeche || strings.Contains(string(AngabenSVG(d2)), "flaeche") {
		t.Errorf("ohne Fläche Version %d", v)
	}
}

// Eine Fläche mit zwei Punkten oder multiplizierend lehnt document ab: Die Datei ist beschädigt. Ein s:rand an der
// Fläche wird übergangen (sie trägt keinen Rand, docs/format.md 8.9).
func TestFlaecheGrenzen(t *testing.T) {
	d, _ := flaecheDok(t)
	var buf bytes.Buffer
	if err := SchreibeArbeitsdatei(&buf, d, d.Ansichtsbild(), Metadaten{}); err != nil {
		t.Fatal(err)
	}
	for name, ersetze := range map[string]func(string) string{
		"Mischung": func(s string) string {
			return strings.Replace(s, `s:flaeche="true"`, `s:flaeche="true" s:mischung="multiply"`, 1)
		},
		"zwei Punkte": func(s string) string { return strings.Replace(s, `4,4 36.25,2 -20.25,24.5`, `4,4 36.25,2`, 1) },
	} {
		b := ersetzeSVG(t, buf.Bytes(), ersetze)
		if bytes.Equal(b, buf.Bytes()) {
			t.Fatalf("%s: nichts ersetzt", name)
		}
		if _, err := LeseArbeitsdatei(bytes.NewReader(b)); err == nil {
			t.Errorf("%s: gelesen", name)
		}
	}
	b := ersetzeSVG(t, buf.Bytes(), func(s string) string {
		return strings.Replace(s, `s:flaeche="true"`, `s:flaeche="true" s:rand="#000000ff 2"`, 1)
	})
	g, err := LeseArbeitsdatei(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if f := g.Dokument.Objekte()[0].(document.Freihand); f.Rand.An() || !f.Flaeche {
		t.Errorf("Rand an der Fläche gelesen: %+v", f)
	}
}
