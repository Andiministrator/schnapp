// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Bereich Teil b in der Oberfläche (ADR-0063 Nachtrag 4, Karte #325): Lasso kopieren und abdecken, Spotlight aus dem
// Bereich über Handlung und Leiste, die Freihand-Fläche im Editor wie im Renderer.

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/wlclip"
)

// lassoPunkte ist ein Dreieck im Testbild 40 × 30 (Zoom 1, Fensterpunkt = Ansichtspunkt).
var lassoPunkte = []document.Punkt{document.Pt(4, 3), document.Pt(34, 5), document.Pt(12, 26)}

// editorMitLasso ist editorMitBereich mit einem Lasso durch lassoPunkte.
func editorMitLasso(t *testing.T) *editor {
	t.Helper()
	e := editorMitBereich(t, canvas.Bereich{Rahmen: document.R(document.Pt(5, 5), document.Pt(25, 21))})
	e.s.SetzeBereichForm(canvas.BereichLasso)
	e.s.Druecken(lassoPunkte[0], canvas.TastePrimaer)
	for _, p := range lassoPunkte[1:] {
		e.s.Ziehen(p)
	}
	e.s.Loslassen(lassoPunkte[2])
	if b, ok := e.s.Bereich(); !ok || b.Form != canvas.BereichLasso || len(b.Punkte) != 3 {
		t.Fatalf("Lasso %+v %v", b, ok)
	}
	return e
}

// Kopieren des Lassos: außerhalb des Linienzugs durchsichtig, innen das Bild mit Beschriftungen.
func TestBereichLassoKopieren(t *testing.T) {
	art, daten := halterAttrappe(t, nil)
	e := editorMitLasso(t)
	e.fuehreAus(layout.Context{}, aktKopieren, false)
	warteKopieren(t, e, layout.Context{})
	if *art != wlclip.ArtBild {
		t.Fatalf("Art %v", *art)
	}
	b, err := png.Decode(bytes.NewReader(*daten))
	if err != nil {
		t.Fatal(err)
	}
	if b.Bounds().Size() != image.Pt(30, 23) {
		t.Fatalf("Größe %v", b.Bounds().Size())
	}
	for y := range 23 {
		for x := range 30 {
			c := color.NRGBAModel.Convert(b.At(x, y)).(color.NRGBA)
			innen := document.VieleckEnthaelt(lassoPunkte, document.Pt(float64(x+4)+0.5, float64(y+3)+0.5))
			if innen != (c.A == 0xFF) {
				t.Fatalf("Pixel (%d,%d) innen %v: %v", x, y, innen, c)
			}
		}
	}
}

// Entf am Lasso legt eine Freihand-Fläche als Abdeckung an und sagt es.
func TestBereichLassoEntf(t *testing.T) {
	e := editorMitLasso(t)
	e.fuehreAus(layout.Context{}, aktLoeschen, false)
	if n := len(e.s.D.Objekte()); n != 3 {
		t.Fatalf("%d Objekte", n)
	}
	if f, ok := e.s.D.Objekte()[2].(document.Freihand); !ok || !f.Flaeche || f.Name != i18n.T("Erased area") {
		t.Errorf("Abdeckung %+v", e.s.D.Objekte()[2])
	}
	if e.meldung.Text != abdeckMeldung() {
		t.Errorf("Meldung %q", e.meldung.Text)
	}
}

// „Spotlight from area“ legt am Rechteck ein Spotlight an; am Lasso sagt die Fußzeile, warum nicht, und das Menü
// Bearbeiten zeigt den Eintrag grau mit Erklärung.
func TestBereichSpotlightHandlung(t *testing.T) {
	e := editorMitBereich(t, canvas.Bereich{Rahmen: document.R(document.Pt(5, 5), document.Pt(25, 21))})
	if !e.bereichEintrag(aktBereichSpotlight).an {
		t.Fatal("am Rechteck grau")
	}
	e.fuehreAus(layout.Context{}, aktBereichSpotlight, true)
	if k, ok := e.s.D.Objekte()[2].(document.Kasten); !ok || !k.Aussen {
		t.Fatalf("kein Spotlight: %+v", e.s.D.Objekte()[2])
	}
	e.fuehreAus(layout.Context{}, aktBereichSpotlight, true)
	if len(e.s.D.Objekte()) != 3 || e.meldung.Text != bereichGrundText(canvas.BereichSchonGetan) {
		t.Errorf("zweimal: %d Objekte, Meldung %q", len(e.s.D.Objekte()), e.meldung.Text)
	}
	l := editorMitLasso(t)
	var en menueEintrag
	for _, m := range l.menueEintraegeVon(menueBearbeiten) {
		if m.akt == aktBereichSpotlight {
			en = m
		}
	}
	if en.an || en.erklaerung != bereichGrundText(canvas.BereichKeinLasso) || en.text != i18n.T("Spotlight from area") {
		t.Errorf("Menü Bearbeiten am Lasso: %+v", en)
	}
	l.fuehreAus(layout.Context{}, aktBereichSpotlight, true)
	if len(l.s.D.Objekte()) != 2 || l.meldung.Text != bereichGrundText(canvas.BereichKeinLasso) {
		t.Errorf("Lasso: %d Objekte, Meldung %q", len(l.s.D.Objekte()), l.meldung.Text)
	}
	// Ohne Bereich grau ohne Erklärung (die Tastatur überspringt ihn).
	l.s.BereichVerwerfen()
	if en := l.bereichEintrag(aktBereichSpotlight); en.an || en.erklaerung != "" {
		t.Errorf("ohne Bereich: %+v", en)
	}
}

// Die Leiste zeigt drei Formen; ein Klick auf die dritte schaltet zum Lasso, der neunte Knopf ist „Spotlight“, der zehnte
// „Excerpt“ (Teil c).
func TestBereichLeisteLasso(t *testing.T) {
	l := bereichLauf(t, canvas.BereichRechteck)
	k := &l.e.bereichL
	if k.formRahmen[2].Empty() || k.aktRahmen[9].Empty() || len(k.alle()) != 13 {
		t.Fatalf("Abschnitt ohne dritte Form oder Spotlight: %v %v", k.formRahmen, k.aktRahmen)
	}
	roll := image.Pt(0, -l.e.seite.roll.rollen)
	l.klick(k.formRahmen[2].Min.Add(roll).Add(image.Pt(3, 3)))
	if l.e.s.BereichFormJetzt() != canvas.BereichLasso {
		t.Error("Form nicht auf Lasso")
	}
	if b, _ := l.e.s.Bereich(); b.Form != canvas.BereichLasso || len(b.Punkte) != 4 {
		t.Errorf("stehender Bereich %+v", b)
	}
	if bereichKnopfText(aktBereichSpotlight) != i18n.T("Spotlight") || bereichFormName(canvas.BereichLasso) != "Lasso" {
		t.Error("Aufschrift")
	}
	if l.e.bereichHinweis() == "" {
		t.Error("kein Hinweis")
	}
}

// ADR-0063 Nachtrag 4: Der Editor füllt eine Freihand-Fläche wie der Renderer, auch sich kreuzend (Windungszahl) und
// über einer Naht.
func TestEditorZeichnetFlaecheWieRenderer(t *testing.T) {
	i18n.Setze(nil)
	acht := []document.Punkt{document.Pt(30, 40), document.Pt(300, 260), document.Pt(300, 40), document.Pt(30, 260)}
	f := document.NeuerFreihand(acht, document.Strich{Farbe: color.NRGBA{R: 40, G: 90, B: 200, A: 255}})
	f.Flaeche = true
	for _, naehte := range [][]document.Streifen{nil, {{Von: 150, Bis: 170}}} {
		aus := image.Rectangle{}
		if naehte != nil {
			aus = image.Rect(120, 0, 180, 320) // Kantenband der Naht zeichnen Editor und Renderer verschieden
		}
		gefaerbt, grob := vergleicheMitRenderer(t, f, naehte, aus)
		if gefaerbt < 15000 || grob > 60 {
			t.Errorf("Nähte %v: gefärbt %d, grob %d", naehte, gefaerbt, grob)
		}
	}
}
