// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/widget/material"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

// Tests aus der Kritik an Karte #324 Teil b (ADR-0062 Nachtrag 5, F-1384 bis F-1391), Oberfläche.

// F-1391: Der Winkel steht mit dem Dezimaltrenner der Sprache, in Feld, Fußzeile und Rohwert der Rücktaste (M14).
func TestDrehTextNachSprache(t *testing.T) {
	i18n.Setze(nil)
	if s := drehText(37.42); s != "37.42" {
		t.Errorf("englisch %q", s)
	}
	if s := drehText(-90); s != "-90" {
		t.Errorf("ganz %q", s)
	}
	l, k := drehLauf(t)
	if !l.e.s.SetzeDrehung(37.42) {
		t.Fatal("SetzeDrehung")
	}
	if l.winkel(k) != 37.42 {
		t.Fatalf("Winkel %v", l.winkel(k))
	}
	if s := l.e.feldRohwert(&l.e.drehL.feld); s != "37.42" {
		t.Errorf("Rohwert des Felds %q, Soll ohne Einheit (Rücktaste)", s)
	}
	deutsch(t)
	if s := drehText(37.42); s != "37,42" {
		t.Errorf("deutsch %q", s)
	}
	if s := l.e.drehFeldWert(); s != "37,42 °" {
		t.Errorf("Feld deutsch %q", s)
	}
	if s := drehMeldung(37.42); s != "Drehung 37,42°" {
		t.Errorf("Fußzeile deutsch %q", s)
	}
	if s := l.e.feldRohwert(&l.e.drehL.feld); s != "37,42" {
		t.Errorf("Rohwert deutsch %q", s)
	}
	// Was das Feld zeigt, nimmt es auch wieder an.
	if w, ok := canvas.DrehungAusText(drehText(37.42)); !ok || w != 37.42 {
		t.Errorf("Rückweg %v %v", w, ok)
	}
}

// F-1390 (M15): Während des Ziehens am Drehgriff nennt das Feld Auswahl der Fußzeile den Winkel.
func TestFussTextDrehung(t *testing.T) {
	i18n.Setze(nil)
	f := canvas.FussFeld{Art: canvas.FeldAuswahl, Groesse: image.Pt(100, 40), Dreht: true, Drehung: 30}
	if s := fussText(f); s != "Rotation 30°" {
		t.Errorf("im Zug: %q", s)
	}
	f.Dreht = false
	if s := fussText(f); s != "Selection 100 × 40 px" {
		t.Errorf("ohne Zug: %q", s)
	}
}

// F-1384: Menü und Feld lehnen ein Drehen aus dem sichtbaren Bild ab und sagen es in der Fußzeile; das Feld zeigt den
// Fehler.
func TestDrehenAblehnungInDerFusszeile(t *testing.T) {
	i18n.Setze(nil)
	l := neuerMenueLauf(t, image.Pt(1200, 900))
	gr := l.e.s.D.Groesse()
	// Ein langer Balken, der 10 px ins Bild ragt; um 90° gedreht stünde er ganz rechts daneben.
	b := document.Kasten{Bereich: document.R(document.Pt(float64(gr.X)-10, 2), document.Pt(float64(gr.X)+300, 6)),
		Fuellung: color.NRGBA{R: 200, A: 255}}
	k, err := l.e.s.D.Hinzufuegen(b)
	if err != nil {
		t.Fatal(err)
	}
	l.e.s.WaehleEbene(k)
	l.setle()
	soll := "Not rotated: the object would leave the visible image."
	l.e.melde("", false)
	l.e.wirkung(aktDrehenRechts)(l.gtx())
	if l.e.meldung.Text != soll || l.winkel(k) != 0 {
		t.Errorf("Menü: Meldung %q, Winkel %v", l.e.meldung.Text, l.winkel(k))
	}
	l.e.melde("", false)
	f := &l.e.drehL.feld
	f.neu, f.text = false, "90"
	l.e.feldUebernehmen(f)
	if !f.fehler || l.e.meldung.Text != soll || l.winkel(k) != 0 {
		t.Errorf("Feld: Fehler %v, Meldung %q, Winkel %v", f.fehler, l.e.meldung.Text, l.winkel(k))
	}
}

// F-1394 (c): Auch Pfeiltaste (Umschalt: 15°) und die Knöpfe ↺ ↻ 0° sagen eine Ablehnung in der Fußzeile. Ein langer
// Balken, der 10 px ins Bild ragt: schon um 15° um seine Mitte gedreht verlässt sein sichtbares Ende das Bild (die
// Hülle schnitte es noch, das gedrehte Viereck nicht, F-1393). Ein zweiter, um 90° gedrehter Balken steht senkrecht im
// Bild; „0°“ legte ihn waagerecht ganz darüber.
func TestDrehenAblehnungPfeilUndKnoepfe(t *testing.T) {
	i18n.Setze(nil)
	l := neuerMenueLauf(t, image.Pt(1200, 900))
	gr := l.e.s.D.Groesse()
	rot := color.NRGBA{R: 200, A: 255}
	k, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(float64(gr.X)-10, 2),
		document.Pt(float64(gr.X)+990, 6)), Fuellung: rot})
	if err != nil {
		t.Fatal(err)
	}
	mx := float64(gr.X) / 2
	senk, _ := document.MitDrehung(document.Kasten{Bereich: document.R(document.Pt(mx-500, -102), document.Pt(mx+500, -98)),
		Fuellung: rot}, 90)
	k2, err := l.e.s.D.Hinzufuegen(senk)
	if err != nil {
		t.Fatal(err)
	}
	soll := "Not rotated: the object would leave the visible image."
	klick := func(r image.Rectangle) {
		p := r.Min.Add(r.Size().Div(2)).Sub(image.Pt(0, l.e.seite.roll.rollen))
		l.maus(pointer.Press, p, pointer.ButtonPrimary)
		l.maus(pointer.Release, p, 0)
		l.setle()
	}
	l.e.s.WaehleEbene(k)
	l.setle()
	for _, hoch := range []bool{true, false} {
		l.e.melde("", false)
		l.e.drehFeldPfeil(hoch, true)
		if l.winkel(k) != 0 || l.e.meldung.Text != soll {
			t.Errorf("Pfeil (hoch %v): Winkel %v, Meldung %q", hoch, l.winkel(k), l.e.meldung.Text)
		}
	}
	for i := 0; i < 2; i++ {
		l.e.melde("", false)
		klick(l.e.drehL.rahmen[i])
		if l.winkel(k) != 0 || l.e.meldung.Text != soll {
			t.Errorf("Knopf %d: Winkel %v, Meldung %q", i, l.winkel(k), l.e.meldung.Text)
		}
	}
	l.e.s.WaehleEbene(k2)
	l.setle()
	l.e.melde("", false)
	klick(l.e.drehL.rahmen[2])
	if l.winkel(k2) != 90 || l.e.meldung.Text != soll {
		t.Errorf("Knopf 0°: Winkel %v, Meldung %q", l.winkel(k2), l.e.meldung.Text)
	}
}

// F-1387: Solange der Zeiger der Drehzeiger ist, fordert jede Bewegung ein Folgebild an (der Editor zeichnet ihn selbst).
func TestDrehzeigerFolgtJederBewegung(t *testing.T) {
	l, _ := drehLauf(t)
	g, _, ok := l.e.s.Drehgriff()
	if !ok {
		t.Fatal("kein Drehgriff")
	}
	ev := func(dx, dy float32) pointer.Event {
		return pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(float32(g.X)+dx, float32(g.Y)+dy)}
	}
	l.e.merkeZeiger(ev(-3, 0))
	if l.e.zeigerForm != canvas.ZeigerDrehen {
		t.Fatalf("Zeigerform %d", l.e.zeigerForm)
	}
	if !l.e.merkeZeiger(ev(3, 2)) {
		t.Error("Drehzeiger 6 px bewegt, aber kein Folgebild")
	}
	if l.e.merkeZeiger(ev(3, 2)) {
		t.Error("Drehzeiger am selben Ort: Folgebild ohne Not")
	}
}

// gedrehterTextEditor ist ein Editor ohne Fenster mit einem gedrehten Text (90°, schwarzes Schild) im Bild 200×200,
// Fenster 248×248 (Zoom 1, Versatz 24).
func gedrehterTextEditor(t *testing.T) (*editor, int) {
	t.Helper()
	bild := image.NewNRGBA(image.Rect(0, 0, 200, 200))
	draw.Draw(bild, bild.Bounds(), image.NewUniform(color.NRGBA{255, 255, 255, 255}), image.Point{}, draw.Src)
	d, err := document.Neu(bild)
	if err != nil {
		t.Fatal(err)
	}
	tx := document.Text{Ort: document.Pt(40, 90), Inhalt: "Hallo Welt", Schriftgrad: 20,
		Farbe: color.NRGBA{R: 255, G: 255, B: 255, A: 255}, Hintergrund: color.NRGBA{A: 255}}
	g, _ := document.MitDrehung(tx, 90)
	k, err := d.Hinzufuegen(g)
	if err != nil {
		t.Fatal(err)
	}
	e := &editor{s: canvas.NeueSitzung(d), thema: material.NewTheme()}
	e.s.SetzeFenster(image.Pt(248, 248))
	e.s.WaehleEbene(k)
	return e, k
}

// ADR-0062 Nachtrag 6 (Teil c): In der Texteingabe steht der gedrehte Text gedreht an Ort und Stelle; Auswahlrahmen,
// Griffe und Einfügemarke stehen gedreht am gezeichneten Text (vorher F-1388: ungedreht).
func TestTexteingabeGedrehtAnOrt(t *testing.T) {
	e, k := gedrehterTextEditor(t)
	o, _ := e.s.D.Objekt(k)
	lok := document.Lokal(o).(document.Text).Grenzen() // waagrecht
	geh := o.Grenzen()                                 // senkrecht
	nurLokal := document.Pt(lok.Min.X+3, (lok.Min.Y+lok.Max.Y)/2)
	nurGedreht := document.Pt((geh.Min.X+geh.Max.X)/2, geh.Min.Y+3)
	if nurLokal.X >= geh.Min.X || nurGedreht.Y >= lok.Min.Y {
		t.Fatalf("Prüfpunkte liegen nicht getrennt: lokal %v, gedreht %v", lok, geh)
	}
	dunkel := func(b *image.RGBA, p document.Punkt) bool {
		c := b.RGBAAt(int(p.X), int(p.Y))
		return c.R < 80 && c.A > 200
	}
	vorher := headlessBild(t, image.Pt(200, 200), func(gtx layout.Context) { e.zeichneObjekte(gtx) })
	if !dunkel(vorher, nurGedreht) || dunkel(vorher, nurLokal) {
		t.Fatal("ohne Eingabe nicht gedreht gezeichnet")
	}
	if !e.s.TextBearbeiten() {
		t.Fatal("TextBearbeiten")
	}
	in := headlessBild(t, image.Pt(200, 200), func(gtx layout.Context) { e.zeichneObjekte(gtx) })
	if !dunkel(in, nurGedreht) || dunkel(in, nurLokal) {
		t.Error("in der Eingabe nicht gedreht gezeichnet")
	}
	if _, ok := e.gedrehteEcken(o, 2); !ok {
		t.Error("kein gedrehter Rahmen in der Eingabe")
	}
	fe := func(p document.Punkt) document.Punkt { return e.s.Abb.ZuFenster(e.s.D.ZuAnsicht(p)) }
	aus := headlessBild(t, image.Pt(248, 248), func(gtx layout.Context) { e.zeichneAuswahl(gtx) })
	weiss := func(p document.Punkt) bool {
		c := aus.RGBAAt(int(math.Round(p.X)), int(math.Round(p.Y)))
		return c.R == farbeText.R && c.G == farbeText.G && c.B == farbeText.B && c.A == 255
	}
	for _, gr := range canvas.Griffe(o) {
		if !weiss(fe(gr.Ort)) {
			t.Errorf("kein Griff %d am gedrehten Ort %v", gr.Art, gr.Ort)
		}
	}
	for _, gr := range canvas.Griffe(document.Lokal(o)) {
		if weiss(fe(gr.Ort)) {
			t.Errorf("Griff %d am ungedrehten Ort %v", gr.Art, gr.Ort)
		}
	}
	// Einfügemarke gedreht: orange in der Mitte der gedrehten Strecke, nicht an der ungedrehten Stelle.
	tx, _ := e.s.TextObjekt()
	oben, unten, ok := einfuegemarkeLokal(tx)
	if !ok {
		t.Fatal("einfuegemarkeLokal am gedrehten Text")
	}
	if oben.X < lok.Min.X+0.8*lok.Breite() { // am Ende der Zeile, nicht an ihrem Anfang
		t.Errorf("Einfügemarke lokal bei x %v, Text %v", oben.X, lok)
	}
	dr := document.DrehungVon(tx)
	marke := headlessBild(t, image.Pt(248, 248), func(gtx layout.Context) { e.zeichneEinfuegemarke(gtx) })
	orange := func(p document.Punkt) bool {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if c := marke.RGBAAt(int(p.X)+dx, int(p.Y)+dy); c.A > 200 && c.R > c.B+60 {
					return true
				}
			}
		}
		return false
	}
	mitte := oben.Plus(unten).Mal(0.5)
	if !orange(fe(dr.Gedreht(mitte))) {
		t.Errorf("keine gedrehte Einfügemarke bei %v", fe(dr.Gedreht(mitte)))
	}
	if orange(fe(mitte)) {
		t.Errorf("Einfügemarke an der ungedrehten Stelle %v", fe(mitte))
	}
	if _, _, ok := einfuegemarkeLokal(document.Lokal(tx).(document.Text)); ok {
		t.Error("einfuegemarkeLokal am ungedrehten Text")
	}
	e.s.TextBestaetigen()
	if _, ok := e.gedrehteEcken(o, 2); !ok {
		t.Error("nach der Eingabe kein gedrehter Rahmen")
	}
}

// F-1388: Die orange Hervorhebung aus der Ebenenliste zeigt ein gedrehtes Objekt gedreht, nicht seine Hülle.
func TestEbenenZeigenGedreht(t *testing.T) {
	e, k := gedrehterTextEditor(t)
	o, _ := e.s.D.Objekt(k)
	g45, _ := document.MitDrehung(document.Lokal(o), 45)
	if err := e.s.D.Ersetzen(g45); err != nil {
		t.Fatal(err)
	}
	o, _ = e.s.D.Objekt(k)
	e.ebenen.ueberHat, e.ebenen.gezeigt = true, true
	e.ebenen.ueber = ebenenZeileLage{art: eintragZeile, id: k}
	b := headlessBild(t, image.Pt(248, 248), func(gtx layout.Context) { e.zeichneEbenenZeigen(gtx) })
	orange := func(p document.Punkt) bool {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				c := b.RGBAAt(int(p.X)+dx, int(p.Y)+dy)
				if c.A > 60 && c.R > c.B+50 && c.G > c.B { // orange, auch halb gedeckt an der geglätteten Linie
					return true
				}
			}
		}
		return false
	}
	fe := func(p document.Punkt) document.Punkt { return e.s.Abb.ZuFenster(e.s.D.ZuAnsicht(p)) }
	pts, ok := e.gedrehteEcken(o, 4)
	if !ok {
		t.Fatal("keine gedrehten Ecken")
	}
	if m := pts[0].Plus(pts[1]).Mal(0.5); !orange(m) {
		t.Errorf("keine Hervorhebung an der gedrehten Kante bei %v", m)
	}
	h := o.Grenzen()
	if ecke := fe(h.Min).Plus(document.Pt(-4, -4)); orange(ecke) {
		t.Errorf("Hervorhebung in der Ecke der Hülle bei %v", ecke)
	}
}

// F-1390 (DH12): Der Rand eines gedrehten Objekts wird je Bereich seiner gedrehten Hülle gezeichnet; liegt ein Teil
// des gedrehten Rands in einem Bereich, den die ungedrehte Hülle nicht berührt (unter einer Naht), fehlte er sonst.
func TestRandGedrehtUeberNaht(t *testing.T) {
	i18n.Setze(nil)
	tx := document.Text{Ort: document.Pt(100, 120), Inhalt: "Rand", Schriftgrad: 40, Farbe: color.NRGBA{A: 255},
		Rand: document.Rand{Farbe: color.NRGBA{B: 220, G: 60, A: 255}, Breite: 5}}
	g, _ := document.DreheUm(tx, 90)
	lokal, gedreht := document.Reichweite(tx), document.Reichweite(g)
	von := int(math.Ceil(lokal.Max.Y)) + 3
	if float64(von+4) > gedreht.Max.Y-10 {
		t.Fatalf("keine Naht zwischen ungedrehter %v und gedrehter Reichweite %v", lokal, gedreht)
	}
	gef, grob := vergleicheMitRenderer(t, g, []document.Streifen{{Zeilen: true, Von: von, Bis: von + 4}}, image.Rectangle{})
	t.Logf("Naht bei Zeile %d: %d gefärbt, %d grob verschieden", von, gef, grob)
	if grob > max(12, gef/100) { // an der Naht weicht die Glättung ein paar Pixel ab
		t.Errorf("%d gefärbte Pixel, %d grob verschieden", gef, grob)
	}
}
