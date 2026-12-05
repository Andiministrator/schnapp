// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Ränder des Werkzeugs Bereich in der Oberfläche (ADR-0063 Nachtrag 2, F-1406 bis F-1409): Leinwand nach dem Schwärzen,
// Kopie mit Bildeffekten und Skala, Meldungen bei Sperre, keine Wiederholung, Bildmenü neben dem Bereich.

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

// Nach dem Schwärzen zeigt die Leinwand das neue Bild (bildNeu), nicht weiter das ungeschwärzte.
func TestBereichSchwaerzenErneuertLeinwand(t *testing.T) {
	e := editorMitBereich(t, canvas.Bereich{Rahmen: document.R(document.Pt(5, 5), document.Pt(25, 21))})
	e.bildPixel = nil
	e.bereichSchwaerzen(canvas.SchwaerzSchwarz)
	if e.bildPixel == nil {
		t.Fatal("Leinwandbild nicht erneuert")
	}
	if c := e.bildPixel.NRGBAAt(15, 15); c != (color.NRGBA{A: 0xFF}) {
		t.Errorf("Leinwand im Bereich %v, schwarz erwartet", c)
	}
}

// [S]-Rand der Kopie: Sie kommt aus der Ansicht ohne Bildeffekte und Ausgabeskala; mit Rahmen und 200 % lägen die
// Pixel sonst verschoben (render.Bild).
func TestBereichKopieOhneEffekteUndSkala(t *testing.T) {
	e := editorMitBereich(t, canvas.Bereich{Rahmen: document.R(document.Pt(10, 10), document.Pt(20, 20))})
	if err := e.s.D.SetzeSkala(document.SkalaProzent(200)); err != nil {
		t.Fatal(err)
	}
	if err := e.s.D.SetzeBildeffekte(document.Bildeffekte{Rahmen: 4,
		RahmenFarbe: color.NRGBA{G: 0xFF, A: 0xFF}}); err != nil {
		t.Fatal(err)
	}
	b, _ := e.s.Bereich()
	px, _ := e.s.BereichPixel()
	daten, err := bereichPNG(e.s.D, b, px)
	if err != nil {
		t.Fatal(err)
	}
	bild, err := png.Decode(bytes.NewReader(daten))
	if err != nil {
		t.Fatal(err)
	}
	if bild.Bounds().Size() != image.Pt(10, 10) {
		t.Fatalf("Größe %v", bild.Bounds().Size())
	}
	for _, p := range []image.Point{{0, 0}, {9, 9}, {0, 9}, {9, 0}, {5, 5}} {
		if c := color.NRGBAModel.Convert(bild.At(p.X, p.Y)).(color.NRGBA); c != (color.NRGBA{R: 0xFF, A: 0xFF}) {
			t.Errorf("Pixel %v: %v, rot erwartet", p, c)
		}
	}
}

// F-1409: Während das Bearbeiten ruht, sagen Strg+X, Entf und B/P/U am Bereich den Grund; Strg+X kopiert dann auch
// nicht (Vorabprüfung vor dem Kopieren).
func TestBereichSperreMeldet(t *testing.T) {
	halterAttrappe(t, nil)
	e := editorMitBereich(t, canvas.Bereich{Rahmen: document.R(document.Pt(2, 2), document.Pt(30, 25))})
	e.s.SetzeRuhe(true)
	soll := bereichGrundText(canvas.BereichGesperrt)
	if soll == "" {
		t.Fatal("kein Text für die Sperre")
	}
	e.meldung.Text = ""
	e.bereichKopieren(true)
	if e.kopierLaeuft || e.meldung.Text != soll {
		t.Errorf("Strg+X: kopiert %v, Meldung %q", e.kopierLaeuft, e.meldung.Text)
	}
	e.meldung.Text = ""
	e.bereichAbdecken()
	if e.meldung.Text != soll || len(e.s.D.Objekte()) != 2 {
		t.Errorf("Entf: Meldung %q, %d Objekte", e.meldung.Text, len(e.s.D.Objekte()))
	}
	for _, art := range []canvas.SchwaerzArt{canvas.SchwaerzSchwarz, canvas.SchwaerzMosaik, canvas.SchwaerzWeich} {
		e.meldung.Text = ""
		st := e.s.D.Stand()
		e.bereichSchwaerzen(art)
		if e.meldung.Text != soll || e.s.D.Stand() != st {
			t.Errorf("Art %v: Meldung %q", art, e.meldung.Text)
		}
	}
}

// F-1409 über die Tasten: B bei Sperre sagt den Grund und wechselt das Werkzeug nicht.
func TestBereichSperreTaste(t *testing.T) {
	l := bereichLauf(t, canvas.BereichRechteck)
	l.e.s.SetzeRuhe(true)
	l.e.meldung.Text = ""
	st := l.e.s.D.Stand()
	l.taste("B", 0)
	if l.e.s.D.Stand() != st || l.e.s.Werkzeug != canvas.WerkzeugBereich {
		t.Errorf("B bei Sperre: Stand geändert %v, Werkzeug %v", l.e.s.D.Stand() != st, l.e.s.Werkzeug)
	}
	if l.e.meldung.Text != bereichGrundText(canvas.BereichGesperrt) {
		t.Errorf("Meldung %q", l.e.meldung.Text)
	}
}

// F-1406: Entf und B/P/U mit Tastenwiederholung wirken auf denselben Bereich nur einmal; die Fußzeile sagt es.
func TestBereichTastenwiederholung(t *testing.T) {
	e := editorMitBereich(t, canvas.Bereich{Rahmen: document.R(document.Pt(2, 2), document.Pt(30, 25))})
	for range 5 {
		e.fuehreAus(layout.Context{}, aktLoeschen, false)
	}
	if n := len(e.s.D.Objekte()); n != 3 {
		t.Errorf("%d Objekte nach fünfmal Entf, 3 erwartet", n)
	}
	if e.meldung.Text != bereichGrundText(canvas.BereichSchonGetan) {
		t.Errorf("Meldung %q", e.meldung.Text)
	}
	if en := e.bereichEintrag(aktLoeschen); en.an || en.erklaerung == "" {
		t.Errorf("„Delete area“ an %v, Erklärung %q", en.an, en.erklaerung)
	}

	l := bereichLauf(t, canvas.BereichRechteck)
	st0 := l.e.s.D.Stand()
	l.taste("U", 0)
	st := l.e.s.D.Stand()
	l.taste("U", 0)
	l.taste("U", 0)
	if st == st0 || l.e.s.D.Stand() != st {
		t.Errorf("dreimal U: erster Schritt %v, weitere %v", st != st0, l.e.s.D.Stand() != st)
	}
	if !l.e.s.Rueckgaengig() || l.e.s.D.Stand() != st0 {
		t.Error("ein Rückgängig nimmt nicht alles zurück")
	}
	l.e.s.Wiederholen()
	l.taste("B", 0) // eine andere Art geht
	if l.e.s.D.Stand() == st {
		t.Error("B nach U nicht geschwärzt")
	}
}

// F-1408: Neben dem Bereich (Bildmenü) und an der Zeile „Bild“ der Ebenenliste heißen Kopieren und Texterkennung
// danach, was sie tun: am Bereich.
func TestBereichBildmenueBenennt(t *testing.T) {
	e := editorMitBereich(t, canvas.Bereich{Rahmen: document.R(document.Pt(5, 5), document.Pt(25, 21))})
	pruefe := func(wo string) {
		t.Helper()
		if !e.menue.offen || e.kontext.bereich {
			t.Fatalf("%s: Bildmenü nicht offen", wo)
		}
		texte := map[aktion]string{}
		for _, en := range e.kontextEintraege() {
			texte[en.akt] = en.text
		}
		if texte[aktKopieren] != "Copy area" || texte[aktTextKopieren] != "Copy text from area" {
			t.Errorf("%s: %q / %q", wo, texte[aktKopieren], texte[aktTextKopieren])
		}
	}
	e.kontextRechtsklick(image.Pt(35, 27))
	pruefe("daneben")
	e.menue.offen = false
	if !e.s.KontextBild() {
		t.Fatal("Zeile „Bild“ öffnet kein Menü")
	}
	e.kontextAmPunkt(image.Pt(1, 1), false, false)
	pruefe("Zeile Bild")
	if !e.s.BereichSteht() {
		t.Error("Bereich verworfen")
	}
	e.s.BereichVerwerfen()
	for _, en := range e.kontextEintraege() {
		if en.akt == aktKopieren && en.text != "Copy" {
			t.Errorf("ohne Bereich: %q", en.text)
		}
	}
}
