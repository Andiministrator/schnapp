// SPDX-License-Identifier: GPL-3.0-or-later

package fileformat

import (
	"bytes"
	"image/color"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Formen der Lupe in Arbeitsdatei und Export (ADR-0050 Punkte 7 und 8).

// TestLupenformRundlauf: s:form steht nur bei einer Form außer dem Rechteck, die Version bleibt 2, der Rundlauf erhält
// die Form; ein unbekannter Wert liest sich als Rechteck.
func TestLupenformRundlauf(t *testing.T) {
	for _, form := range document.Lupenformen {
		d, l := lupenDok(t)
		l.Form = form
		if err := d.Ersetzen(l); err != nil {
			t.Fatal(err)
		}
		g, svg := schreibeLies(t, d)
		if !strings.Contains(svg, `s:format="2"`) {
			t.Errorf("%v: nicht Version 2", form)
		}
		if got := strings.Contains(svg, `s:form=`); got != (form != document.LupeRechteck) {
			t.Errorf("%v: s:form geschrieben %v", form, got)
		}
		o, ok := g.Dokument.Objekt(l.ID)
		if !ok || o.(document.Lupe).Form != form {
			t.Errorf("%v: gelesen %+v", form, o)
		}
		if strings.Contains(svg, "clipPath") {
			t.Errorf("%v: Arbeitsdatei trägt einen clipPath", form)
		}
	}
	png, svg := beispielSVG(t, "magnifier-shapes")
	for alt, neu := range map[string]string{`s:form="ellipse"`: `s:form="circle"`, `s:form="rounded"`: `s:form=""`} {
		g, err := LeseArbeitsdatei(bytes.NewReader(pngMitSVG(t, png, strings.Replace(svg, alt, neu, 1))))
		if err != nil {
			t.Fatalf("%s: %v", neu, err)
		}
		n := 0
		for _, o := range g.Dokument.Objekte() {
			if l, ok := o.(document.Lupe); ok && l.Form == document.LupeRechteck {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%s: %d Lupen als Rechteck, erwartet 1", neu, n)
		}
	}
}

// TestLupenformExport: Rahmen in der Form, das Bild in einer Gruppe mit clip-path auf die Form des Ziels; gemustert in
// Stücken; das Rechteck ohne clipPath.
func TestLupenformExport(t *testing.T) {
	for _, f := range []struct {
		form   document.Lupenform
		art    document.Strichart
		teile  []string
		fehlen []string
	}{
		{document.LupeRechteck, document.StrichVoll, nil, []string{"clipPath", "clip-path", "<ellipse"}},
		{document.LupeEllipse, document.StrichVoll, []string{`<clipPath id="lupenform-1"><ellipse cx="42" cy="29" rx="12" ry="9"/></clipPath>`,
			`<g clip-path="url(#lupenform-1)"><svg`, `<ellipse cx="8" cy="7" rx="4" ry="3" fill="none"`}, nil},
		{document.LupeAbgerundet, document.StrichVoll, []string{`<clipPath id="lupenform-1"><rect x="30" y="20" width="24" height="18" rx="3.6"/>`,
			`<rect x="4" y="4" width="8" height="6" rx="1.2000000000000002" fill="none"`}, nil},
		{document.LupeEllipse, document.StrichGestrichelt, []string{`clip-path="url(#lupenform-1)"`}, []string{"stroke-dasharray", "<ellipse cx=\"8\""}},
	} {
		d, l := lupenDok(t)
		l.Form, l.Strich.Art = f.form, f.art
		if err := d.Ersetzen(l); err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if err := ExportiereSVG(&buf, d); err != nil {
			t.Fatal(err)
		}
		svg := buf.String()
		for _, teil := range f.teile {
			if !strings.Contains(svg, teil) {
				t.Errorf("%v/%v: fehlt %q in %.3000s", f.form, f.art, teil, svg)
			}
		}
		for _, teil := range f.fehlen {
			if strings.Contains(svg, teil) {
				t.Errorf("%v/%v: enthält %q", f.form, f.art, teil)
			}
		}
		if strings.Contains(svg, "s:form") || strings.Contains(svg, "urn:x-schnapp") {
			t.Errorf("%v: Export trägt Schnapp-Attribute", f.form)
		}
		if _, ok := exportBild(t, svg); !ok {
			t.Errorf("%v: kein Bild der Lupe", f.form)
		}
	}
	// Zwei Lupen mit Form: verschiedene ids.
	d, l := lupenDok(t)
	l.Form = document.LupeEllipse
	if err := d.Ersetzen(l); err != nil {
		t.Fatal(err)
	}
	fuege(t, d, document.Lupe{Quelle: document.R(document.Pt(40, 2), document.Pt(46, 8)),
		Ziel: document.R(document.Pt(2, 30), document.Pt(14, 42)), Form: document.LupeAbgerundet,
		Strich: document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 1}})
	var buf bytes.Buffer
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `id="lupenform-1"`) || !strings.Contains(buf.String(), `id="lupenform-2"`) {
		t.Errorf("ids der clipPath fehlen: %.3000s", buf.String())
	}
}

// Kritik #322 K-1: Zwei Lupen mit gleicher Quelle und gleichem Ziel, aber anderer Form, teilen kein beschnittenes
// Zielbild (Vergrößerung < 1); ein abgerundeter gemusterter Rahmen steht in Stücken.
func TestLupenformExportZielbildJeForm(t *testing.T) {
	d := beispielDok(t, 64, 48)
	q, z := document.R(document.Pt(2, 2), document.Pt(42, 32)), document.R(document.Pt(44, 30), document.Pt(60, 42))
	fuege(t, d, document.Lupe{Quelle: q, Ziel: z, Form: document.LupeEllipse, Strich: beispielRot},
		document.Lupe{Quelle: q, Ziel: z, Strich: beispielRot},
		document.Lupe{Quelle: q, Ziel: z, Form: document.LupeAbgerundet,
			Strich: document.Strich{Farbe: color.NRGBA{A: 255}, Breite: 1, Art: document.StrichGestrichelt}})
	var buf bytes.Buffer
	if err := ExportiereSVG(&buf, d); err != nil {
		t.Fatal(err)
	}
	svg := buf.String()
	if n := strings.Count(svg, `id="lupenbild-`); n != 3 {
		t.Errorf("%d eingebettete Lupenbilder, erwartet 3 (je Form eines)", n)
	}
	if strings.Contains(svg, `rx="2.4000000000000004" fill="none"`) || strings.Contains(svg, `rx="2.4" fill="none"`) {
		t.Error("gemusterter abgerundeter Rahmen als ganzes <rect>")
	}
	if n := LupenExportPixel(d); n != 3*16*12 {
		t.Errorf("LupenExportPixel %d", n)
	}
}
