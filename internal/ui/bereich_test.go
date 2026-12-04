// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/wlclip"
)

// bereichLauf ist ein Lauf mit dem Werkzeug Bereich und einem stehenden Bereich über (6,4)–(30,24) des Testbilds
// (40 × 30, Zoom der Ansicht weit über 1); kein Objekt gewählt.
func bereichLauf(t *testing.T, form canvas.BereichForm) *menueLauf {
	t.Helper()
	l := neuerMenueLauf(t, image.Pt(1200, 900))
	l.e.s.Auswahl = 0
	l.e.s.SetzeBereichForm(form)
	l.e.s.SetzeWerkzeug(canvas.WerkzeugBereich)
	l.setle()
	a, b := l.fensterVon(document.Pt(6, 4)), l.fensterVon(document.Pt(30, 24))
	l.maus(pointer.Move, a, 0)
	l.setle()
	l.maus(pointer.Press, a, pointer.ButtonPrimary)
	l.setle()
	l.maus(pointer.Move, b, pointer.ButtonPrimary)
	l.setle()
	l.maus(pointer.Release, b, 0)
	l.setle()
	if !l.e.s.BereichSteht() {
		t.Fatal("kein Bereich nach dem Zug")
	}
	return l
}

// editorMitBereich ist ein Editor ohne Fenster (Zoom 1, Fensterpunkt = Ansichtspunkt) mit einem blauen Kasten über
// dem ganzen Bild, einem roten Kasten bei
// (10,10)–(20,20) und einem stehenden Bereich b.
func editorMitBereich(t *testing.T, b canvas.Bereich) *editor {
	t.Helper()
	e := testEditor(t)
	if _, err := e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(0, 0), document.Pt(40, 30)),
		Fuellung: color.NRGBA{B: 0xFF, A: 0xFF}}); err != nil { // blauer Grund über dem durchsichtigen Testbild
		t.Fatal(err)
	}
	if _, err := e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(10, 10), document.Pt(20, 20)),
		Fuellung: color.NRGBA{R: 0xFF, A: 0xFF}}); err != nil {
		t.Fatal(err)
	}
	e.s.SetzeBereichForm(b.Form)
	e.s.SetzeWerkzeug(canvas.WerkzeugBereich)
	e.s.Druecken(b.Rahmen.Min, canvas.TastePrimaer)
	e.s.Ziehen(b.Rahmen.Max)
	e.s.Loslassen(b.Rahmen.Max)
	if g, ok := e.s.Bereich(); !ok || !g.Gleich(b) {
		t.Fatalf("Bereich %+v %v", g, ok)
	}
	return e
}

// ADR-0063 Punkt 3: Strg+C mit Bereich kopiert das Bild mit Beschriftungen, beschnitten auf den Bereich, als PNG; bei
// der Ellipse sind die Ecken durchsichtig. Nie Objekte.
func TestBereichKopierenPNG(t *testing.T) {
	for _, form := range []canvas.BereichForm{canvas.BereichRechteck, canvas.BereichEllipse} { // Lasso: bereich_form_test.go
		art, daten := halterAttrappe(t, nil)
		e := editorMitBereich(t, canvas.Bereich{Form: form, Rahmen: document.R(document.Pt(5, 5), document.Pt(25, 21))})
		vor := e.s.D.Stand()
		e.fuehreAus(layout.Context{}, aktKopieren, false)
		warteKopieren(t, e, layout.Context{})
		if *art != wlclip.ArtBild {
			t.Fatalf("Form %v: Art %v, Bild erwartet", form, *art)
		}
		b, err := png.Decode(bytes.NewReader(*daten))
		if err != nil {
			t.Fatal(err)
		}
		if b.Bounds().Size() != image.Pt(20, 16) {
			t.Errorf("Form %v: Größe %v", form, b.Bounds().Size())
		}
		if c := color.NRGBAModel.Convert(b.At(10, 10)).(color.NRGBA); c != (color.NRGBA{R: 0xFF, A: 0xFF}) {
			t.Errorf("Form %v: Beschriftung fehlt, Pixel %v", form, c)
		}
		ecke := color.NRGBAModel.Convert(b.At(0, 0)).(color.NRGBA)
		if form == canvas.BereichEllipse && ecke.A != 0 {
			t.Errorf("Ellipse: Ecke %v, durchsichtig erwartet", ecke)
		}
		if form == canvas.BereichRechteck && ecke != (color.NRGBA{B: 0xFF, A: 0xFF}) {
			t.Errorf("Rechteck: Ecke %v", ecke)
		}
		if e.s.D.Stand() != vor || !e.s.BereichSteht() {
			t.Error("Kopieren hat das Dokument geändert oder den Bereich verworfen")
		}
	}
}

// Das Rechteck kopiert die Beschriftung ganz.
func TestBereichPNGRechteckVoll(t *testing.T) {
	e := editorMitBereich(t, canvas.Bereich{Rahmen: document.R(document.Pt(10, 10), document.Pt(20, 20))})
	b, _ := e.s.Bereich()
	px, _ := e.s.BereichPixel()
	daten, err := bereichPNG(e.s.D, b, px)
	if err != nil {
		t.Fatal(err)
	}
	bild, _ := png.Decode(bytes.NewReader(daten))
	for _, p := range []image.Point{{0, 0}, {9, 9}, {5, 0}} {
		if c := color.NRGBAModel.Convert(bild.At(p.X, p.Y)).(color.NRGBA); c != (color.NRGBA{R: 0xFF, A: 0xFF}) {
			t.Errorf("Pixel %v: %v", p, c)
		}
	}
}

// ADR-0063 Punkt 3a: Strg+X kopiert, und erst nach gelungenem Kopieren bei unverändertem Stand legt es die Abdeckung
// an; scheitert das Kopieren oder ändert sich das Bild dazwischen, bleibt alles.
func TestBereichAusschneiden(t *testing.T) {
	halterAttrappe(t, nil)
	e := editorMitBereich(t, canvas.Bereich{Rahmen: document.R(document.Pt(2, 2), document.Pt(30, 25))})
	gtx := layout.Context{}
	e.fuehreAus(gtx, aktAusschneiden, true)
	if len(e.s.D.Objekte()) != 2 {
		t.Error("vor der Antwort abgedeckt")
	}
	warteKopieren(t, e, gtx)
	if len(e.s.D.Objekte()) != 3 {
		t.Fatalf("%d Objekte, Abdeckung erwartet", len(e.s.D.Objekte()))
	}
	k, _ := e.s.D.Objekte()[2].(document.Kasten)
	if k.Name != i18n.T("Erased area") || k.Bereich != document.R(document.Pt(2, 2), document.Pt(30, 25)) {
		t.Errorf("Abdeckung %+v", k)
	}
	if !strings.HasPrefix(e.meldung.Text, "Cut to the clipboard.") {
		t.Errorf("Meldung %q", e.meldung.Text)
	}
	// Noch einmal Strg+X am selben Bereich (Tastenwiederholung): keine zweite Kopie, keine zweite Abdeckung (F-1406).
	e.fuehreAus(gtx, aktAusschneiden, true)
	if e.kopierLaeuft || len(e.s.D.Objekte()) != 3 || e.meldung.Text != bereichGrundText(canvas.BereichSchonGetan) {
		t.Fatalf("zweites Strg+X: kopiert %v, %d Objekte, Meldung %q", e.kopierLaeuft, len(e.s.D.Objekte()),
			e.meldung.Text)
	}
	// Nach Rückgängig geht es wieder; das Bild ändert sich, bevor die Antwort kommt: nichts abdecken.
	e.s.Rueckgaengig()
	e.fuehreAus(gtx, aktAusschneiden, true)
	if _, err := e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(1, 1), document.Pt(2, 2))}); err != nil {
		t.Fatal(err)
	}
	warteKopieren(t, e, gtx)
	if len(e.s.D.Objekte()) != 3 || !strings.Contains(e.meldung.Text, "not erased") {
		t.Errorf("%d Objekte, Meldung %q", len(e.s.D.Objekte()), e.meldung.Text)
	}
	// Gescheitertes Kopieren: Merker weg, nichts abgedeckt.
	b, _ := e.s.Bereich()
	e.ber.schneide, e.ber.schneideStand = &b, e.s.D.Stand()
	e.kopierLaeuft = true
	e.kopierAntwort = make(chan kopierErgebnis, 1)
	e.kopierAntwort <- kopierErgebnis{err: errors.New("kaputt")}
	e.kopierenAbholen(gtx)
	if len(e.s.D.Objekte()) != 3 || e.ber.schneide != nil {
		t.Errorf("nach Fehler %d Objekte, Merker %v", len(e.s.D.Objekte()), e.ber.schneide)
	}
}

// Entf mit Bereich löscht als Abdeckung und sagt es; ohne Bereich löscht es das gewählte Objekt wie bisher.
func TestBereichEntfDecktAb(t *testing.T) {
	e := editorMitBereich(t, canvas.Bereich{Form: canvas.BereichEllipse,
		Rahmen: document.R(document.Pt(2, 2), document.Pt(30, 25))})
	e.fuehreAus(layout.Context{}, aktLoeschen, false)
	if n := len(e.s.D.Objekte()); n != 3 {
		t.Fatalf("%d Objekte", n)
	}
	if k := e.s.D.Objekte()[2].(document.Kasten); k.Form != document.FormEllipse {
		t.Errorf("Form %v", k.Form)
	}
	if e.meldung.Text != abdeckMeldung() {
		t.Errorf("Meldung %q", e.meldung.Text)
	}
}

// Bei offener Ansicht der Bibliothek gehören Strg+C, Entf und die übrigen ihr, nicht dem Bereich darunter.
func TestBereichNichtInDerBibliothek(t *testing.T) {
	e := editorMitBereich(t, canvas.Bereich{Rahmen: document.R(document.Pt(2, 2), document.Pt(30, 25))})
	if e.bereichWirkung(aktLoeschen) == nil {
		t.Fatal("ohne Bibliothek: keine Wirkung am Bereich")
	}
	e.bibl.offen = true
	for _, a := range []aktion{aktKopieren, aktAusschneiden, aktLoeschen, aktTextKopieren} {
		if e.bereichWirkung(a) != nil {
			t.Errorf("%v wirkt bei offener Bibliothek auf den Bereich", a)
		}
	}
}

// ADR-0063 Punkt 3: B, P, U wirken auf den stehenden Bereich statt das Werkzeug zu wechseln; ohne Bereich wählen sie
// das Werkzeug. Am selben Bereich ein zweites Mal sagt die Fußzeile, warum nicht.
func TestBereichTastenBPU(t *testing.T) {
	l := bereichLauf(t, canvas.BereichRechteck)
	vor := l.e.s.D.Stand()
	l.taste("P", 0)
	if l.e.s.Werkzeug != canvas.WerkzeugBereich || l.e.s.D.Stand() == vor || !l.e.s.D.VerlaufMitSchwaerzung() {
		t.Fatalf("P: Werkzeug %v, Stand geändert %v", l.e.s.Werkzeug, l.e.s.D.Stand() != vor)
	}
	st := l.e.s.D.Stand()
	l.taste("P", 0)
	if l.e.s.D.Stand() != st || l.e.s.Werkzeug != canvas.WerkzeugBereich {
		t.Error("zweimal verpixelt oder Werkzeug gewechselt")
	}
	if l.e.meldung.Text != bereichGrundText(canvas.BereichSchonGetan) {
		t.Errorf("Meldung %q", l.e.meldung.Text)
	}
	l.taste(key.NameEscape, 0)
	if l.e.s.BereichSteht() || l.e.s.Werkzeug != canvas.WerkzeugBereich {
		t.Error("Esc: Bereich soll weg, Werkzeug bleiben")
	}
	l.taste("U", 0)
	if l.e.s.Werkzeug != canvas.WerkzeugWeichzeichnen {
		t.Errorf("ohne Bereich wählt U das Werkzeug, ist %v", l.e.s.Werkzeug)
	}
}

// Menü Bearbeiten heißt mit Bereich „Copy area“, „Cut area“, „Delete area“, „Copy text from area“ (ADR-0063
// Konsequenzen); ohne Bereich wie bisher.
func TestBereichMenueBearbeiten(t *testing.T) {
	l := bereichLauf(t, canvas.BereichRechteck)
	texte := map[aktion]string{}
	for _, en := range l.e.menueEintraegeVon(menueBearbeiten) {
		texte[en.akt] = en.text
	}
	for a, w := range map[aktion]string{aktKopieren: "Copy area", aktAusschneiden: "Cut area", aktLoeschen: "Delete area",
		aktTextKopieren: "Copy text from area"} {
		if texte[a] != w {
			t.Errorf("%v: %q, Soll %q", a, texte[a], w)
		}
	}
	l.e.s.BereichVerwerfen()
	for _, en := range l.e.menueEintraegeVon(menueBearbeiten) {
		if en.akt == aktKopieren && en.text != "Copy" {
			t.Errorf("ohne Bereich: %q", en.text)
		}
	}
}

// Ein Rechtsklick in den Bereich öffnet sein Kontextmenü; ein Eintrag wirkt (Zuschneiden). Daneben das des Bilds.
func TestBereichKontextmenue(t *testing.T) {
	l := bereichLauf(t, canvas.BereichRechteck)
	l.rechtsklick(l.fensterVon(document.Pt(15, 15)))
	if !l.e.menue.offen || !l.e.kontext.bereich {
		t.Fatal("Kontextmenü des Bereichs nicht offen")
	}
	i := l.eintragMit(aktBereichZuschneiden)
	if i < 0 || !l.e.menueEintraege()[i].an {
		t.Fatal("Zuschneiden fehlt oder grau")
	}
	if j := l.eintragMit(aktBereichSchwaerzen); j < 0 || !l.e.menueEintraege()[j].an {
		t.Error("Schwärzen fehlt oder grau")
	}
	l.klick(l.e.menue.rahmen[i].Min.Add(image.Pt(4, 4)))
	if z := l.e.s.D.Zuschnitt(); z != image.Rect(6, 4, 30, 24) {
		t.Errorf("Zuschnitt %v", z)
	}
	if l.e.s.BereichSteht() {
		t.Error("nach dem Zuschneiden steht der Bereich noch")
	}
	l.e.s.SetzeWerkzeug(canvas.WerkzeugAuswahl)
	l.e.s.SetzeWerkzeug(canvas.WerkzeugBereich)
	l.rechtsklick(l.fensterVon(document.Pt(10, 10)))
	if l.e.kontext.bereich {
		t.Error("ohne Bereich: Menü des Bereichs")
	}
}

// Umschalt+F10 öffnet bei stehendem Bereich sein Menü; beim Lasso ist „Spotlight from area“ grau mit Erklärung, die
// Schwärzen-Arten gehen (Teil b).
func TestBereichKontextPerTaste(t *testing.T) {
	l := bereichLauf(t, canvas.BereichEllipse)
	l.e.s.SetzeBereichForm(canvas.BereichLasso)
	l.e.kontextPerTaste()
	if !l.e.kontext.bereich {
		t.Fatal("Menü des Bereichs erwartet")
	}
	en := l.e.menueEintraege()[l.eintragMit(aktBereichSpotlight)]
	if en.an || en.erklaerung != bereichGrundText(canvas.BereichKeinLasso) {
		t.Errorf("Spotlight an %v, Erklärung %q", en.an, en.erklaerung)
	}
	if en := l.e.menueEintraege()[l.eintragMit(aktBereichVerpixeln)]; !en.an {
		t.Errorf("Verpixeln am Lasso grau: %q", en.erklaerung)
	}
}

// Die Leiste zeigt den Abschnitt beim Werkzeug Bereich; ein Klick auf „Redact“ schwärzt, die Form schaltet um.
func TestBereichLeiste(t *testing.T) {
	l := bereichLauf(t, canvas.BereichRechteck)
	k := &l.e.bereichL
	if k.formRahmen[0].Empty() || k.aktRahmen[4].Empty() {
		t.Fatal("Abschnitt nicht gezeigt")
	}
	roll := image.Pt(0, -l.e.seite.roll.rollen)
	l.klick(k.formRahmen[1].Min.Add(roll).Add(image.Pt(3, 3)))
	if l.e.s.BereichFormJetzt() != canvas.BereichEllipse {
		t.Error("Form nicht umgeschaltet")
	}
	l.klick(k.formRahmen[0].Min.Add(roll).Add(image.Pt(3, 3)))
	vor := l.e.s.D.Stand()
	l.klick(k.aktRahmen[4].Min.Add(roll).Add(image.Pt(3, 3)))
	if l.e.s.D.Stand() == vor || !l.e.s.D.VerlaufMitSchwaerzung() {
		t.Error("Knopf „Redact“ hat nicht geschwärzt")
	}
	if !l.e.s.BereichSteht() {
		t.Error("Bereich nach dem Schwärzen weg")
	}
	l.e.s.SetzeWerkzeug(canvas.WerkzeugPfeil)
	l.setle()
	if !k.formRahmen[0].Empty() {
		t.Error("Abschnitt bei anderem Werkzeug gezeigt")
	}
}

// Die Übersicht F1 führt Auswählen und Bereich auf einer Zeile (F-705: sonst rollte sie im Startfenster).
func TestBereichInDerUebersicht(t *testing.T) {
	e := testEditor(t)
	for _, z := range e.hilfeZeilen() {
		if z.text == "Select / area" {
			if z.taste != "V / Q" {
				t.Errorf("Taste %q", z.taste)
			}
			return
		}
	}
	t.Error("Zeile „Select / area“ fehlt")
}

// ameisenStriche: Stücke der Länge l, abwechselnd, über Ecken fortlaufend; das erste beginnt am Anfang.
func TestAmeisenStriche(t *testing.T) {
	pts := []f32.Point{{X: 0, Y: 0}, {X: 10, Y: 0}, {X: 10, Y: 10}}
	s := ameisenStriche(pts, 4)
	// 20 Länge: schwarz 0–4, weiß 4–8, schwarz 8–12 (über die Ecke), weiß 12–16, schwarz 16–20.
	if len(s) != 3 {
		t.Fatalf("%d Striche: %v", len(s), s)
	}
	if s[0][0] != (f32.Point{}) || s[0][len(s[0])-1] != (f32.Point{X: 4}) {
		t.Errorf("erster %v", s[0])
	}
	if len(s[1]) != 3 || s[1][1] != (f32.Point{X: 10}) || s[1][2] != (f32.Point{X: 10, Y: 2}) {
		t.Errorf("zweiter über die Ecke %v", s[1])
	}
	if s[2][0] != (f32.Point{X: 10, Y: 6}) || s[2][len(s[2])-1] != (f32.Point{X: 10, Y: 10}) {
		t.Errorf("dritter %v", s[2])
	}
	if ameisenStriche(pts, 0) != nil || ameisenStriche(pts[:1], 4) != nil {
		t.Error("Sonderfälle")
	}
}
