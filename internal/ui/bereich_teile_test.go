// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Bereich Teil c in der Oberfläche (ADR-0063 Nachtrag 7, Karte #325): Strg+Ziehen fügt Teile hinzu, Strg+D macht einen
// Ausschnitt, Menüs und Leiste benennen ihn, die Kopie eines mehrteiligen Bereichs ist außen durchsichtig.

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

// zugMit zieht mit der linken Taste und den Umschaltern mods von a nach b (Fensterpunkte).
func (l *menueLauf) zugMit(a, b image.Point, mods key.Modifiers) {
	ev := func(k pointer.Kind, p image.Point, t pointer.Buttons) {
		l.r.Queue(pointer.Event{Kind: k, Source: pointer.Mouse, Buttons: t, Modifiers: mods,
			Position: f32.Pt(float32(p.X), float32(p.Y))})
		l.setle()
	}
	ev(pointer.Move, a, 0)
	ev(pointer.Press, a, pointer.ButtonPrimary)
	ev(pointer.Move, a.Add(b).Div(2), pointer.ButtonPrimary)
	ev(pointer.Move, b, pointer.ButtonPrimary)
	ev(pointer.Release, b, 0)
}

// Strg beim Ziehen auf der Leinwand fügt einen Teil hinzu; die Fußzeile nennt die Zahl der Teile. Ohne Strg ersetzt ein
// Zug den Bereich.
func TestBereichStrgZiehenFuegtHinzu(t *testing.T) {
	l := bereichLauf(t, canvas.BereichRechteck)
	l.zugMit(l.fensterVon(document.Pt(32, 4)), l.fensterVon(document.Pt(39, 12)), key.ModShortcut)
	b, ok := l.e.s.Bereich()
	if !ok || len(b.Einzelteile()) != 2 {
		t.Fatalf("Strg+Ziehen: %+v", b)
	}
	if h := l.e.bereichHinweis(); !strings.Contains(h, "2") {
		t.Errorf("Hinweis ohne Teilzahl: %q", h)
	}
	l.zugMit(l.fensterVon(document.Pt(32, 14)), l.fensterVon(document.Pt(39, 26)), 0)
	if b, _ := l.e.s.Bereich(); b.Mehrteilig() {
		t.Error("ohne Strg nicht ersetzt")
	}
}

// Strg+D macht mit stehendem Bereich einen Ausschnitt (statt Doppeln): eine Lupe, gewählt, Werkzeug Auswählen; die
// Menüs nennen ihn „Excerpt from area“ mit Strg+D, beim Lasso grau mit Erklärung.
func TestBereichAusschnittStrgD(t *testing.T) {
	l := bereichLauf(t, canvas.BereichRechteck)
	var bearbeiten, ebene menueEintrag
	for _, en := range l.e.menueEintraegeVon(menueBearbeiten) {
		if en.akt == aktDoppeln {
			bearbeiten = en
		}
	}
	for _, en := range l.e.menueEintraegeVon(menueEbene) {
		if en.akt == aktDoppeln {
			ebene = en
		}
	}
	if bearbeiten.text != "Excerpt from area" || !bearbeiten.an || !bearbeiten.nichtInHilfe ||
		ebene.text != "Excerpt from area" || !ebene.an || menueKuerzel(bearbeiten) == "" {
		t.Errorf("Menüs: %+v / %+v", bearbeiten, ebene)
	}
	uhr := time.Unix(1000, 0) // Uhr der Sperre nach dem Ausschnitt (F-1461)
	ausschnittUhr = func() time.Time { return uhr }
	defer func() { ausschnittUhr = time.Now }()
	vor := len(l.e.s.D.Objekte())
	l.taste("D", key.ModShortcut)
	os := l.e.s.D.Objekte()
	if len(os) != vor+1 {
		t.Fatalf("%d Objekte, Soll %d", len(os), vor+1)
	}
	lu, ok := os[len(os)-1].(document.Lupe)
	if !ok || lu.Strich.Breite != 0 || lu.Name != i18n.T("Excerpt") {
		t.Fatalf("Ausschnitt %+v", os[len(os)-1])
	}
	if l.e.s.Werkzeug != canvas.WerkzeugAuswahl || l.e.s.Auswahl != lu.ID || l.e.s.BereichSteht() {
		t.Error("danach nicht gewählt oder Bereich steht noch")
	}
	if k := l.e.seitenKopf(l.e.s.Seitenleiste()); k != "SELECTION: EXCERPT" { // F-1452
		t.Errorf("Kopf %q", k)
	}
	// Gehalten (Tastenwiederholung ohne Loslassen) doppelt Strg+D den frischen Ausschnitt nicht (F-1461); jede
	// Wiederholung verlängert die Sperre. Nach dem Loslassen von D ist Strg+D wieder Doppeln, ebenso nach einer Pause
	// über doppelnSperrfrist.
	for range 5 {
		uhr = uhr.Add(doppelnSperrfrist / 2)
		l.taste("D", key.ModShortcut)
	}
	if n := len(l.e.s.D.Objekte()); n != vor+1 {
		t.Fatalf("gehaltenes Strg+D: %d Objekte, Soll %d", n, vor+1)
	}
	l.r.Queue(key.Event{Name: "D", Modifiers: key.ModShortcut, State: key.Release})
	l.setle()
	l.taste("D", key.ModShortcut)
	if n := len(l.e.s.D.Objekte()); n != vor+2 {
		t.Errorf("nach dem Loslassen: %d Objekte", n)
	}
	l.e.ber.doppelnSperre = uhr
	uhr = uhr.Add(doppelnSperrfrist + time.Millisecond)
	l.taste("D", key.ModShortcut)
	if n := len(l.e.s.D.Objekte()); n != vor+3 {
		t.Errorf("nach der Pause: %d Objekte", n)
	}

	l2 := bereichLauf(t, canvas.BereichRechteck)
	l2.e.s.SetzeBereichForm(canvas.BereichLasso) // der stehende Bereich wird ein Lasso
	en := l2.e.bereichEintrag(aktDoppeln)
	if en.an || en.erklaerung != bereichGrundText(canvas.BereichAusschnittLasso) {
		t.Errorf("Lasso: %+v", en)
	}
	n := len(l2.e.s.D.Objekte())
	l2.taste("D", key.ModShortcut)
	if len(l2.e.s.D.Objekte()) != n || l2.e.meldung.Text != bereichGrundText(canvas.BereichAusschnittLasso) {
		t.Errorf("Lasso: Strg+D legte an oder sagte nichts (%q)", l2.e.meldung.Text)
	}
}

// Die Kopie eines mehrteiligen Bereichs ist zwischen den Teilen durchsichtig.
func TestBereichTeileKopieren(t *testing.T) {
	_, daten := halterAttrappe(t, nil)
	e := editorMitBereich(t, canvas.Bereich{Rahmen: document.R(document.Pt(2, 2), document.Pt(10, 10))})
	e.s.Strg = true
	e.s.Druecken(document.Pt(30, 20), canvas.TastePrimaer)
	e.s.Ziehen(document.Pt(38, 28))
	e.s.Loslassen(document.Pt(38, 28))
	e.s.Strg = false
	if b, _ := e.s.Bereich(); !b.Mehrteilig() {
		t.Fatal("nicht mehrteilig")
	}
	e.fuehreAus(layout.Context{}, aktKopieren, false)
	warteKopieren(t, e, layout.Context{})
	b, err := png.Decode(bytes.NewReader(*daten))
	if err != nil {
		t.Fatal(err)
	}
	if b.Bounds().Size() != image.Pt(36, 26) {
		t.Fatalf("Größe %v", b.Bounds().Size())
	}
	at := func(x, y int) color.NRGBA { return color.NRGBAModel.Convert(b.At(x, y)).(color.NRGBA) }
	if at(0, 0).A == 0 || at(35, 25).A == 0 || at(20, 0).A != 0 || at(0, 25).A != 0 {
		t.Errorf("Maske: %v %v %v %v", at(0, 0), at(35, 25), at(20, 0), at(0, 25))
	}
	if l := e.s.Seitenleiste(); !l.Bereich {
		t.Error("Leiste")
	}
	if en := e.bereichEintrag(aktBereichSpotlight); en.an || en.erklaerung != bereichGrundText(canvas.BereichMehrteilig) {
		t.Errorf("Spotlight: %+v", en)
	}
}

// Strg+Klick auf eine Form der Leiste setzt nur die Form des nächsten Teils; ein Klick ohne Strg formt den stehenden
// Bereich um.
func TestBereichLeisteStrgKlickForm(t *testing.T) {
	l := bereichLauf(t, canvas.BereichRechteck)
	k := &l.e.bereichL
	roll := image.Pt(0, -l.e.seite.roll.rollen)
	l.klickMit(k.formRahmen[1].Min.Add(roll).Add(image.Pt(3, 3)), key.ModShortcut)
	b, _ := l.e.s.Bereich()
	if l.e.s.BereichFormJetzt() != canvas.BereichEllipse || b.Form != canvas.BereichRechteck {
		t.Errorf("Strg+Klick: Form %v, Bereich %v", l.e.s.BereichFormJetzt(), b.Form)
	}
	l.klick(k.formRahmen[1].Min.Add(roll).Add(image.Pt(3, 3)))
	if b, _ := l.e.s.Bereich(); b.Form != canvas.BereichEllipse {
		t.Errorf("Klick: Bereich %v", b.Form)
	}
	if k.aktRahmen[9].Empty() {
		t.Error("Knopf „Excerpt“ fehlt")
	}
}
