// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Tests zum Rahmen nach ADR-0031 (Karte #187): Menüzeile, Werkzeugleiste, Fußzeile.

import (
	"fmt"
	"image"
	"strings"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

// TestF10UndPfeileWechselnMenues: F10 öffnet „Datei“ mit Fokus auf dem ersten Eintrag, Pfeil rechts/links wechselt das
// Menü (mit Umlauf) und behält den Tastaturfokus in der Liste, F10 schließt wieder.
func TestF10UndPfeileWechselnMenues(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.fokusiere(l.e)
	l.taste(key.NameF10, 0)
	m := &l.e.menue
	if !m.offen || m.welches != menueDatei || menueFokusNr(l) != 0 {
		t.Fatalf("F10: offen %v, Menü %d, Fokus %s", m.offen, m.welches, menueFokusName(l))
	}
	l.taste(key.NameRightArrow, 0)
	if !m.offen || m.welches != menueBearbeiten || menueFokusNr(l) != 0 {
		t.Errorf("rechts: offen %v, Menü %d, Fokus %s", m.offen, m.welches, menueFokusName(l))
	}
	l.taste(key.NameLeftArrow, 0)
	l.taste(key.NameLeftArrow, 0)
	if m.welches != menueAnzahl-1 {
		t.Errorf("links vom ersten: Menü %d, soll das letzte (Umlauf)", m.welches)
	}
	l.taste(key.NameF10, 0)
	if m.offen || !l.fokus(l.e) {
		t.Errorf("F10 bei offenem Menü: offen %v, Fokus %s", m.offen, menueFokusName(l))
	}
}

// TestMenueWerkzeuge: Das Menü „Werkzeuge“ führt alle neun Werkzeuge mit Buchstaben, markiert das aktive und wählt per
// Eintrag.
func TestMenueWerkzeuge(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	en := l.e.menueEintraegeVon(menueWerkzeuge)
	if len(en) != len(l.e.werkzeugKnoepfe())+1 { // dazu die Sprechblase ohne eigenen Knopf (ADR-0021 Nachtrag 30)
		t.Fatalf("%d Einträge, %d Werkzeuge", len(en), len(l.e.werkzeugKnoepfe()))
	}
	aktiv := 0
	for _, x := range en {
		if !x.hatWerkzeug || menueKuerzel(x) == "" {
			t.Errorf("%s: kein Werkzeugeintrag mit Kürzel", x.text)
		}
		if x.aktiv {
			aktiv++
		}
	}
	if aktiv != 1 {
		t.Errorf("%d aktive Einträge", aktiv)
	}
	l.e.menue.welches = menueWerkzeuge
	l.titel().Click()
	l.setle()
	for i, x := range l.e.menueEintraege() {
		if x.werkzeug == canvas.WerkzeugStauchen {
			l.e.menue.eintraege[i].Click()
		}
	}
	l.setle()
	if l.e.s.Werkzeug != canvas.WerkzeugStauchen || l.e.menue.offen {
		t.Errorf("Eintrag Stauchen: Werkzeug %v, offen %v", l.e.s.Werkzeug, l.e.menue.offen)
	}
}

// TestUeberfahrenWechseltOffenesMenue: Ist ein Menü per Maus offen, wechselt das Überfahren eines anderen Titels die
// Liste (wie in Qt).
func TestUeberfahrenWechseltOffenesMenue(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.klick(menueKnopfMitte(l))
	if !l.e.menue.offen || l.e.menue.welches != menueDatei {
		t.Fatal("Klick auf „Datei“ öffnet nicht")
	}
	r := l.e.menue.titelRahmen[menueBild]
	p := r.Min.Add(r.Max).Div(2)
	l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(float32(p.X), float32(p.Y))})
	l.setle()
	if !l.e.menue.offen || l.e.menue.welches != menueBild {
		t.Errorf("Überfahren von „Bild“: offen %v, Menü %d", l.e.menue.offen, l.e.menue.welches)
	}
}

// TestWerkzeugleisteKlick: Ein Klick auf den Knopf in der Leiste links wählt das Werkzeug (Lage aus werkzeugRahmen). Ein
// Klick auf das Farbfeld klappt die eingeklappte rechte Leiste auf; zeigt sie die Farbe schon, öffnet er die Farbliste
// am Farbfeld, und ein Eintrag setzt die Farbe (ADR-0031 Nachtrag 3).
func TestWerkzeugleisteKlick(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	ws := l.e.werkzeugKnoepfe()
	rahmen, farbe := werkzeugRahmen(l.gtx(), ws)
	for i, w := range ws {
		if w.w != canvas.WerkzeugText {
			continue
		}
		l.klick(rahmen[i].Min.Add(rahmen[i].Max).Div(2))
	}
	if l.e.s.Werkzeug != canvas.WerkzeugText {
		t.Errorf("Klick auf „Text“ links: Werkzeug %v", l.e.s.Werkzeug)
	}
	l.e.seiteZu = true
	l.klick(mittenPunkt(vornVon(farbe)))
	if l.e.seiteZu || l.e.menue.offen {
		t.Fatalf("Klick auf das Farbfeld bei eingeklappter Leiste: zu %v, Liste offen %v", l.e.seiteZu, l.e.menue.offen)
	}
	l.klick(mittenPunkt(vornVon(farbe)))
	if l.e.menue.offen || !l.e.seite.farbeGezeigt {
		t.Fatalf("zweiter Klick auf das Farbfeld (F-817): Liste offen %v, Farbe gezeigt %v", l.e.menue.offen,
			l.e.seite.farbeGezeigt)
	}
	// Die Farbliste am Farbfeld gibt es nur noch, wo die Leiste die Farbe nicht zeigen kann: im schmalen Fenster.
	l.fenst = image.Pt(700, 800)
	l.setle()
	_, farbe = werkzeugRahmen(l.gtx(), ws)
	l.klick(mittenPunkt(vornVon(farbe)))
	if !l.e.menue.offen || l.e.menue.welches != listeFarbe {
		t.Fatalf("Klick auf das Farbfeld im schmalen Fenster: Liste offen %v (%d)", l.e.menue.offen, l.e.menue.welches)
	}
	// Unter dem Farbfeld, oder darüber, wenn unten der Platz fehlt (seit dem Textmarker, ADR-0048, liegt das Farbfeld
	// in 700 × 800 so tief, dass die Liste nach oben aufklappt).
	r, letzte := l.e.menue.rahmen[0], l.e.menue.rahmen[len(l.e.menue.rahmen)-1]
	if (r.Min.Y < farbe.Max.Y && letzte.Max.Y > farbe.Min.Y) || r.Min.X != farbe.Min.X {
		t.Errorf("Farbliste hängt nicht am Farbfeld: %v bis %v, Farbfeld %v", r, letzte, farbe)
	}
	{ // oben nur, weil unten der Platz fehlt — in einem höheren Fenster hängt sie immer unten (Verify #329; seit dem
		// Weichzeichnen, ADR-0058, liegt das Farbfeld auch in 700 × 1000 zu tief, deshalb 1100)
		l.taste(key.NameEscape, 0)
		l.fenst = image.Pt(700, 1100)
		l.setle()
		_, hoch := werkzeugRahmen(l.gtx(), ws)
		l.klick(mittenPunkt(vornVon(hoch)))
		if r := l.e.menue.rahmen[0]; !l.e.menue.offen || r.Min.Y < hoch.Max.Y || r.Min.X != hoch.Min.X {
			t.Errorf("700 × 1100: Farbliste hängt nicht unter dem Farbfeld: %v, Farbfeld %v", r, hoch)
		}
	}
	l.e.s.Auswahl = 0
	l.klick(l.e.menue.rahmen[2].Min.Add(l.e.menue.rahmen[2].Max).Div(2))
	if l.e.menue.offen || l.e.s.Stil.Farbe != canvas.Beschriftungsfarben[2] {
		t.Errorf("Eintrag 3 der Farbliste: offen %v, Farbe %v", l.e.menue.offen, l.e.s.Stil.Farbe)
	}
}

// TestFusszeileFelder: Der Zeigerort folgt der Maus über dem Bild und verschwindet beim Verlassen; ein Klick auf das
// Zoomfeld oder das Farbfeld klappt eine Liste über dem Feld auf, ein Eintrag setzt Zoom bzw. Farbe (ADR-0031
// Nachtrag 3).
func TestFusszeileFelder(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	f := l.e.leinwandFlaeche(l.gtx())
	ort := f.Min.Add(image.Pt(int(l.e.s.Abb.Versatz.X), int(l.e.s.Abb.Versatz.Y))).Add(image.Pt(3, 2))
	l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(float32(ort.X), float32(ort.Y))})
	l.setle()
	if l.e.zeigerAnsicht() == nil {
		t.Fatal("kein Zeigerort über dem Bild")
	}
	gefunden := false
	for _, x := range l.e.s.FussFelder(l.e.zeigerAnsicht()) {
		if x.Art == canvas.FeldZeiger {
			gefunden = true
		}
	}
	if !gefunden {
		t.Errorf("Feld Zeiger fehlt (Ort %v)", *l.e.zeigerAnsicht())
	}
	l.r.Queue(pointer.Event{Kind: pointer.Leave, Source: pointer.Mouse, Position: f32.Pt(float32(ort.X), float32(ort.Y))})
	l.setle()
	if l.e.zeigerAnsicht() != nil {
		t.Error("Zeigerort bleibt nach dem Verlassen stehen")
	}
	l.e.s.Scrollen(document.Pt(10, 10), -3) // hineinzoomen: nicht mehr eingepasst, nicht 1:1
	l.setle()
	if l.e.s.Abb.Zoom == 1 {
		t.Fatal("Vorbedingung: Zoom ist 1")
	}
	zoomFeld := l.e.fussFeldRahmen[canvas.FeldZoom]
	l.klick(zoomFeld.Min.Add(zoomFeld.Max).Div(2))
	if !l.e.menue.offen || l.e.menue.welches != listeZoom {
		t.Fatalf("Klick auf das Zoomfeld: Liste offen %v (%d)", l.e.menue.offen, l.e.menue.welches)
	}
	en := l.e.menueEintraege()
	if len(en) != 1+len(canvas.ZoomStufen) || en[0].zoom != 0 || en[0].aktiv {
		t.Fatalf("Zoomliste: %+v", en)
	}
	if r := l.e.menue.rahmen[len(en)-1]; r.Max.Y > zoomFeld.Min.Y {
		t.Errorf("Zoomliste liegt nicht über dem Feld: letzte Zeile %v, Feld %v", r, zoomFeld)
	}
	for i, x := range en {
		if x.zoom == 200 {
			l.klick(l.e.menue.rahmen[i].Min.Add(l.e.menue.rahmen[i].Max).Div(2))
		}
	}
	if l.e.menue.offen || l.e.s.Abb.Zoom != 2 {
		t.Errorf("Eintrag 200 %%: offen %v, Zoom %v", l.e.menue.offen, l.e.s.Abb.Zoom)
	}
	l.klick(zoomFeld.Min.Add(zoomFeld.Max).Div(2))
	l.klick(l.e.menue.rahmen[0].Min.Add(l.e.menue.rahmen[0].Max).Div(2))
	if !l.e.s.Eingepasst() {
		t.Error("Eintrag Einpassen passt nicht ein")
	}
	if text := fussText(canvas.FussFeld{Art: canvas.FeldStand, Ungesichert: true}); text != "unsaved" {
		t.Errorf("Stand: %q", text)
	}
}

// TestHilfeTastenkuerzel: F1 und der Eintrag im Menü Hilfe öffnen die Übersicht; sie nennt jedes Kürzel der Tabelle
// mit Handlung oder Werkzeug; Esc und ein Klick schließen sie (ADR-0031 Punkt 1).
func TestHilfeTastenkuerzel(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.fokusiere(l.e)
	l.taste(key.NameF1, 0)
	if !l.e.hilfeOffen {
		t.Fatal("F1 öffnet die Übersicht nicht")
	}
	tasten := map[string]bool{}
	for _, z := range l.e.hilfeZeilen() {
		for _, k := range strings.Split(strings.ReplaceAll(z.taste, " / ", ", "), ", ") {
			tasten[k] = true
			// Paar auf einer Zeile (hilfePaare): „Ctrl+PgUp/PgDn“ steht für Ctrl+PgUp und Ctrl+PgDn.
			if i, j := strings.LastIndex(k, "+"), strings.LastIndex(k, "/"); i >= 0 && j > i {
				tasten[k[:j]], tasten[k[:i+1]+k[j+1:]] = true, true
			}
		}
	}
	for _, ta := range tastenTabelle() {
		if ta.ausnahme != "" {
			continue
		}
		if n := tastenName(ta.filter); !tasten[n] {
			t.Errorf("Kürzel %q fehlt in der Übersicht", n)
		}
	}
	l.taste(key.NameEscape, 0)
	if l.e.hilfeOffen {
		t.Error("Esc schließt die Übersicht nicht")
	}
	l.e.menue.welches = menueHilfe
	l.titel().Click()
	l.setle()
	l.e.menue.eintraege[l.index(aktTastenkuerzel)].Click()
	l.setle()
	if !l.e.hilfeOffen {
		t.Fatal("Menüeintrag öffnet die Übersicht nicht")
	}
	l.klick(l.e.leinwandFlaeche(l.gtx()).Min.Add(image.Pt(5, 5)))
	if l.e.hilfeOffen {
		t.Error("Klick schließt die Übersicht nicht")
	}
	Version = "9.9.9"
	l.e.fuehreAus(l.gtx(), aktUeber, true)
	if !strings.Contains(l.e.meldung.Text, "9.9.9") {
		t.Errorf("Über Schnapp: %q", l.e.meldung.Text)
	}
}

// TestHilfeSperrtTasten: Bei offener Übersicht wirken Entf und Werkzeugbuchstaben nicht; Esc schließt sie auch während
// des Speicherns (Sitzungs-QA B-2).
func TestHilfeSperrtTasten(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.fokusiere(l.e)
	l.taste(key.NameF1, 0)
	wz := l.e.s.Werkzeug
	l.taste(key.NameDeleteForward, 0)
	l.taste("X", 0)
	if _, ok := l.e.s.D.Objekt(l.id); !ok || l.e.s.Werkzeug != wz {
		t.Errorf("Tasten wirken hinter der Übersicht: Objekt da %v, Werkzeug %v", ok, l.e.s.Werkzeug)
	}
	if !l.e.hilfeOffen {
		t.Fatal("Übersicht durch Tasten geschlossen")
	}
	v := neuerSperrSpeicher()
	l.e.speichern = v.speichern
	defer close(v.frei)
	l.e.speichernJetzt() // Strg+S wirkt hinter der Übersicht nicht; das Speichern kommt hier von außen
	l.setle()
	if !l.e.s.SpeichernLaeuft() {
		t.Fatal("Vorbedingung: Speichern läuft nicht")
	}
	l.taste(key.NameEscape, 0)
	if l.e.hilfeOffen {
		t.Error("Esc während des Speicherns schließt die Übersicht nicht")
	}
}

// TestUeberfahrenWechseltPerTasteOffenesMenueNicht (F-514, Mutant U3): Nur ein per Maus geöffnetes Menü wechselt beim
// Überfahren eines anderen Titels; ein per Taste (F10) geöffnetes bleibt, der Zeiger ruht meist irgendwo darüber.
func TestUeberfahrenWechseltPerTasteOffenesMenueNicht(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.fokusiere(l.e)
	l.taste(key.NameF10, 0)
	if !l.e.menue.offen || l.e.menue.welches != menueDatei || !l.e.menue.perTasteOffen {
		t.Fatalf("Vorbedingung: offen %v, Menü %d", l.e.menue.offen, l.e.menue.welches)
	}
	r := l.e.menue.titelRahmen[menueBild]
	p := r.Min.Add(r.Max).Div(2)
	l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(float32(p.X), float32(p.Y))})
	l.setle()
	if !l.e.menue.offen || l.e.menue.welches != menueDatei {
		t.Errorf("Überfahren von „Bild“ bei per Taste offenem Menü: offen %v, Menü %d, soll Datei bleiben",
			l.e.menue.offen, l.e.menue.welches)
	}
}

// TestHinweisAmWerkzeugknopfNenntKuerzel (F-514, Mutant U9): Der Hinweis führt Name und Kürzel jedes Werkzeugs.
func TestHinweisAmWerkzeugknopfNenntKuerzel(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	for _, w := range l.e.werkzeugKnoepfe() {
		k := werkzeugKuerzel(w.w)
		if k == "" {
			t.Errorf("%s: kein Kürzel", w.text)
		}
		soll := w.text + " (" + k + ")"
		if w.w == canvas.WerkzeugText { // der Knopf gilt auch der Sprechblase (ADR-0021 Nachtrag 30 Punkt 1)
			soll += " · Speech bubble (K)"
		}
		if h := werkzeugHinweis(w); h != soll {
			t.Errorf("Hinweis %q, erwartet %q", h, soll)
		}
	}
}

// TestFusszeileLaesstFelderWeg (F-514, Mutant U2): Ein schmales Fenster zeigt weniger Felder; keines liegt im linken
// Drittel, das der Meldung gehört. Ein breites Fenster zeigt alle.
func TestFusszeileLaesstFelderWeg(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	alle := len(l.e.fussFelder())
	for _, f := range l.e.fussFelder() { // der Schalter der Leiste ist im Testlauf grau, wird aber gezeichnet
		if f.Art == canvas.FeldLeiste && f.An {
			t.Error("Leiste im Testlauf an")
		}
	}
	if got := len(l.e.fussRahmen); got != alle {
		t.Fatalf("breites Fenster: %d von %d Feldern", got, alle)
	}
	l.fenst = image.Pt(360, 400)
	l.setle()
	if got := len(l.e.fussRahmen); got == 0 || got >= alle {
		t.Errorf("schmales Fenster: %d von %d Feldern, erwartet mindestens eins weniger", got, alle)
	}
	for _, r := range l.e.fussRahmen {
		if r.Min.X < 360/3 {
			t.Errorf("Feld %v ragt ins linke Drittel (Meldung)", r)
		}
	}
}

// TestKlickInDieMenuezeileSchliesstListe (F-515): Ein Klick in die Menüzeile abseits der Titel (hier rechts neben dem
// letzten Titel) schließt eine offene Liste wie ein Klick daneben; ein Klick auf einen Titel tut weiter, was er tat.
func TestKlickInDieMenuezeileSchliesstListe(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.klick(menueKnopfMitte(l))
	if !l.e.menue.offen {
		t.Fatal("Vorbedingung: Menü offen")
	}
	letzter := l.e.menue.titelRahmen[menueAnzahl-1]
	l.klick(image.Pt(letzter.Max.X+40, letzter.Min.Y+5))
	if l.e.menue.offen {
		t.Error("Klick in die leere Menüzeile lässt die Liste offen")
	}
	l.klick(menueKnopfMitte(l)) // ein Titel öffnet weiter
	if !l.e.menue.offen {
		t.Error("Klick auf den Titel öffnet nicht mehr")
	}
}

// TestFarbHinweisNichtUeberOffenerListe (F-515): Wie die Hinweise der Werkzeuge verschwindet der Hinweis am Farbfeld,
// solange eine Liste offen ist.
func TestFarbHinweisNichtUeberOffenerListe(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.fokusiere(&l.e.knoepfe.farbe)
	if !l.e.farbHinweisZeigen(l.gtx()) {
		t.Fatal("Vorbedingung: Hinweis bei Tastaturfokus")
	}
	l.e.menue.offen = true
	if l.e.farbHinweisZeigen(l.gtx()) {
		t.Error("Hinweis am Farbfeld steht über der offenen Liste")
	}
}

// TestTabFolgtDerReihenfolgeDerFussfelder (F-515): Vom Farbfeld links springt Tab durch die Farben der rechten Leiste
// (ADR-0031 Nachtrag 3), Pipette, Hex und Deckkraft (Nachtrag 5) zu den klickbaren Feldern der Fußzeile von links nach
// rechts: erst Farbe, dann Zoom.
func TestTabFolgtDerReihenfolgeDerFussfelder(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1100)) // hoch genug für Schnellstile (ADR-0037), Schatten (#363), Farbe mit Palette (#317) und Ebenen zugleich
	l.fokusiere(&l.e.knoepfe.farbe)
	// Farbpaar der Werkzeugleiste: Vordergrund, Füllung, Tauschen (ADR-0021 Nachtrag 11).
	for i, k := range []*widget.Clickable{&l.e.knoepfe.fuellung, &l.e.knoepfe.tausch} {
		l.r.MoveFocus(key.FocusForward)
		l.setle()
		if !l.fokus(k) {
			t.Fatalf("Tab %d im Farbpaar: Fokus auf %s", i+1, menueFokusName(l))
		}
	}
	// Zuerst der Abschnitt Schnellstile (ADR-0037): Überschrift, die Kacheln, „+“.
	schnell := []*widget.Clickable{&l.e.schnell.kopf}
	for j := range l.e.schnell.liste {
		schnell = append(schnell, &l.e.schnell.kacheln[j])
	}
	schnell = append(schnell, &l.e.schnell.plus)
	if len(l.e.schnell.liste) < 6 {
		t.Fatalf("Kontrolle: %d Kacheln der Schnellstile für den Text", len(l.e.schnell.liste))
	}
	for i, k := range schnell {
		l.r.MoveFocus(key.FocusForward)
		l.setle()
		if !l.fokus(k) {
			t.Fatalf("Tab %d im Abschnitt Schnellstile: Fokus woanders (%s)", i+1, menueFokusName(l))
		}
	}
	// Gewählt ist ein Text: erst Schrift, Größe, Stil und Ausrichtung (ADR-0031 Nachtrag 6).
	for i, k := range l.e.seite.sw.knoepfe() {
		l.r.MoveFocus(key.FocusForward)
		l.setle()
		if !l.fokus(k) {
			t.Fatalf("Tab %d nach dem Farbfeld: Fokus nicht auf Knopf %d der Schrift (%s)", i+1, i, menueFokusName(l))
		}
	}
	// Der Schalter „Spitze“ steht unter der Schrift (ADR-0021 Nachtrag 13 Punkt 6).
	l.r.MoveFocus(key.FocusForward)
	l.setle()
	if !l.fokus(&l.e.spitze.knopf) {
		t.Fatalf("Tab nach der Schrift: Fokus nicht auf dem Schalter Spitze (%s)", menueFokusName(l))
	}
	// Darunter das Kästchen „Fixed width“ (ADR-0021 Nachtrag 30 Punkt 5).
	l.r.MoveFocus(key.FocusForward)
	l.setle()
	if !l.fokus(&l.e.feld.knopf) {
		t.Fatalf("Tab nach Spitze: Fokus nicht auf dem Kästchen Fixed width (%s)", menueFokusName(l))
	}
	// Darunter der Schalter „Shadow“ (ADR-0021 Nachtrag 26 Punkt 7), bei ausgeschaltetem Schatten allein.
	l.r.MoveFocus(key.FocusForward)
	l.setle()
	if !l.fokus(&l.e.schattenL.schalter) {
		t.Fatalf("Tab nach Fixed width: Fokus nicht auf dem Schalter Shadow (%s)", menueFokusName(l))
	}
	// Die Überschrift „Farbe“ klappt den Abschnitt ein und aus (ADR-0032 Punkt 6).
	l.r.MoveFocus(key.FocusForward)
	l.setle()
	if !l.fokus(&l.e.seite.farbeKopf) {
		t.Fatalf("Tab nach der Schrift: Fokus nicht auf der Überschrift Farbe (%s)", menueFokusName(l))
	}
	// Die Reiter: Farbe, Tauschen, Füllung (ADR-0031 Nachtrag 13; „Keine“ steht vorn in den Farbfeldern).
	for i, j := range []int{paarVorn, paarTausch, paarFuellung} {
		l.r.MoveFocus(key.FocusForward)
		l.setle()
		if !l.fokus(&l.e.seite.paar[j]) {
			t.Fatalf("Tab %d im Farbpaar der Leiste: Fokus woanders (%s)", i+1, menueFokusName(l))
		}
	}
	// Die Pipette steht seit Karte #318 rechts in der Zeile des Farbpaars.
	l.r.MoveFocus(key.FocusForward)
	l.setle()
	if !l.fokus(&l.e.seite.fw.pipette) {
		t.Fatalf("Tab nach dem Farbpaar der Leiste: Fokus nicht auf der Pipette (%s)", menueFokusName(l))
	}
	// Ohne zuletzt benutzte Farben hat das Raster keinen Knopf (Karte #364): Danach Hex und Deckkraft (ADR-0031
	// Nachtrag 5; die Pipette kam schon mit dem Farbpaar, Karte #318), dann Auswahl der Palette, „⋯“ und die Farben
	// der Palette Standard (ohne „+“, ADR-0021 Nachtrag 29).
	ziele := []struct {
		tag  any
		name string
	}{{&l.e.seite.fw.hex, "Hex"}, {&l.e.seite.fw.deckkraft, "Deckkraft"}, {&l.e.seite.ff.feld, "Palette"},
		{&l.e.seite.ff.mehr, "⋯"}, {&l.e.seite.paar[paarKeine], "Keine"}}
	for i := range l.e.paletteFarben() {
		ziele = append(ziele, struct {
			tag  any
			name string
		}{&l.e.seite.ff.knoepfe[i], fmt.Sprintf("Farbfeld %d", i)})
	}
	for _, z := range ziele {
		l.r.MoveFocus(key.FocusForward)
		l.setle()
		if !l.fokus(z.tag) {
			t.Fatalf("Tab nach den Farben: Fokus nicht auf %s (%s)", z.name, menueFokusName(l))
		}
	}
	// Dann der Kopf „Erweitert“ (zu, ADR-0021 Nachtrag 29 Punkt 5).
	l.r.MoveFocus(key.FocusForward)
	l.setle()
	if !l.fokus(&l.e.seite.ff.erwKopf) {
		t.Fatalf("Tab nach den Farben: Fokus nicht auf „Erweitert“ (%s)", menueFokusName(l))
	}
	// Dann der Abschnitt Ebenen: Überschrift, Deckkraft, Knöpfe ↑ ↓ Doppeln Löschen (ADR-0032 Punkt 6).
	ebenen := []any{&l.e.ebenen.kopf, &l.e.ebenen.deck}
	for j := range l.e.ebenen.knoepfe {
		ebenen = append(ebenen, &l.e.ebenen.knoepfe[j])
	}
	for i, tag := range ebenen {
		l.r.MoveFocus(key.FocusForward)
		l.setle()
		if !l.fokus(tag) {
			t.Fatalf("Tab %d im Abschnitt Ebenen: Fokus woanders (%s)", i+1, menueFokusName(l))
		}
	}
	// Dann die Fußzeile in der Reihenfolge des Bildschirms: Schalter Einrasten, Navigator, Leiste der Aufnahmen (im
	// Testlauf grau, aber mit Erklärung erreichbar wie ein grauer Menüeintrag), Zoom (ADR-0031 Nachtrag 14).
	for _, z := range []struct {
		c    any
		name string
	}{{&l.e.knoepfe.fussEinrasten, "Einrasten"}, {&l.e.knoepfe.fussNavigator, "Navigator"},
		{&l.e.knoepfe.fussLeiste, "Leiste"}, {&l.e.knoepfe.fussZoom, "Zoom"}} {
		l.r.MoveFocus(key.FocusForward)
		l.setle()
		if !l.fokus(z.c) {
			t.Fatalf("Tab nach dem Farbwähler: Fokus nicht auf dem Fußfeld %s (%s)", z.name, menueFokusName(l))
		}
	}
}

// ADR-0031 Nachtrag 14 (Karte #319): Die Schalter der Fußzeile wirken wie ihre Einträge im Menü Ansicht, per Maus und
// per Tastatur; unter dem Zeiger nennt die linke Seite Name und Zustand; ein grauer Schalter (Leiste ohne Bibliothek)
// tut nichts. Farbe und Schriftgrad stehen nicht mehr in der Fußzeile.
func TestFussSchalter(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	for _, f := range l.e.fussFelder() {
		if f.Art == canvas.FeldBild && fussText(f) == "" {
			t.Error("Feld Bild ohne Text")
		}
	}
	ein := l.e.fussFeldRahmen[canvas.FeldEinrasten]
	nav := l.e.fussFeldRahmen[canvas.FeldNavigator]
	leiste, leisteDa := l.e.fussFeldRahmen[canvas.FeldLeiste]
	zoom := l.e.fussFeldRahmen[canvas.FeldZoom]
	if ein.Empty() || nav.Empty() || !leisteDa || !(ein.Max.X <= nav.Min.X && nav.Max.X <= leiste.Min.X &&
		leiste.Max.X <= zoom.Min.X) {
		t.Fatalf("Lage: Einrasten %v, Navigator %v, Leiste %v, Zoom %v", ein, nav, leiste, zoom)
	}
	l.klick(mitte(ein))
	if l.e.s.EinrastenAn() {
		t.Error("Klick auf Einrasten schaltet nicht aus")
	}
	l.klick(mitte(nav))
	if l.e.s.NavigatorAn() {
		t.Error("Klick auf Navigator schaltet nicht aus")
	}
	l.fokusiere(&l.e.knoepfe.fussEinrasten)
	l.taste(key.NameReturn, 0)
	if !l.e.s.EinrastenAn() {
		t.Error("Enter auf Einrasten schaltet nicht ein")
	}
	// Der Zeiger liegt noch auf dem Navigator: Zeiger vor Fokus (Kritik #319 K-4).
	if got, soll := l.e.fussSchalterText(l.gtx()), "Navigator: off"; got != soll {
		t.Errorf("Hinweis mit Zeiger %q, soll %q", got, soll)
	}
	l.maus(pointer.Move, image.Pt(600, 400), 0)
	l.setle()
	if got, soll := l.e.fussSchalterText(l.gtx()), "Snap to objects: on"; got != soll {
		t.Errorf("Hinweis mit Fokus %q, soll %q", got, soll)
	}
	// Enter wirkt an jedem Schalter (Kritik #319 K-5, HM2): Navigator wieder an.
	l.fokusiere(&l.e.knoepfe.fussNavigator)
	l.taste(key.NameReturn, 0)
	if !l.e.s.NavigatorAn() {
		t.Error("Enter auf Navigator schaltet nicht ein")
	}
	// Eine Meldung bleibt stehen, auch mit Fokus am Schalter (HM1).
	l.e.meldung = canvas.NeueMeldung("Saved.", false, l.e.s.D.Stand(), l.e.s.Werkzeug)
	if links, _, meldung := l.e.fussLinks(l.gtx()); links != "Saved." || !meldung {
		t.Errorf("Meldung verdrängt: %q", links)
	}
	l.e.meldung = canvas.Meldung{}
	// Grau: Hinweis ist die Erklärung des Menüeintrags (K-3).
	l.maus(pointer.Move, mitte(leiste), 0)
	l.setle()
	en, _ := l.e.ansichtEintrag(aktLeiste)
	if got := l.e.fussSchalterText(l.gtx()); en.erklaerung == "" || got != en.erklaerung {
		t.Errorf("grauer Schalter: Hinweis %q, Erklärung %q", got, en.erklaerung)
	}
	// Grau: Die Leiste der Aufnahmen gibt es im Testlauf nicht; ein Klick ändert nichts und öffnet nichts.
	an := l.e.unten.an
	l.klick(mitte(leiste))
	if l.e.unten.an != an || l.e.menue.offen {
		t.Errorf("grauer Schalter Leiste wirkt: an %v→%v, Menü offen %v", an, l.e.unten.an, l.e.menue.offen)
	}
	for _, f := range l.e.fussFelder() {
		if fussText(f) == "" && !f.Schalter {
			t.Errorf("Feld %d ohne Text", f.Art)
		}
	}
}

// Kritik #319 K-1, K-2, K-5: Schalter wirken weder hinter der Übersicht F1 noch während des Speicherns — per Klick,
// Enter und Leertaste —, und ein Klick während der Texteingabe bestätigt den Text wie das Menü.
func TestFussSchalterGesperrt(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	ein := l.e.fussFeldRahmen[canvas.FeldEinrasten]
	// F1 bei Fokus am Schalter, dann Leertaste und Enter.
	l.fokusiere(&l.e.knoepfe.fussEinrasten)
	l.taste(key.NameF1, 0)
	if !l.e.hilfeOffen {
		t.Fatal("Vorbedingung: Übersicht offen")
	}
	// Leertaste als echtes Tastenereignis: Gio bedient sie am fokussierten Knopf selbst.
	l.r.Queue(key.Event{Name: key.NameSpace, State: key.Press})
	l.setle()
	l.r.Queue(key.Event{Name: key.NameSpace, State: key.Release})
	l.setle()
	if !l.e.s.EinrastenAn() {
		t.Fatal("Leertaste schaltet hinter der Übersicht F1")
	}
	l.taste(key.NameReturn, 0)
	if !l.e.s.EinrastenAn() {
		t.Fatal("Enter schaltet hinter der Übersicht F1")
	}
	l.taste(key.NameEscape, 0) // ein liegen gebliebener Klick wirkte sonst nach dem Schließen (Kritik #319 K-1)
	l.setle()
	if l.e.hilfeOffen || !l.e.s.EinrastenAn() {
		t.Errorf("Schalter wirkt hinter der Übersicht F1: Übersicht offen %v, Einrasten %v", l.e.hilfeOffen, l.e.s.EinrastenAn())
	}
	if !l.fokus(&l.e.knoepfe.fussEinrasten) {
		t.Errorf("Fokus nach der Übersicht nicht mehr am Schalter (Verify 0066146a V-1): %s", menueFokusName(l))
	}
	// Einstellungstafel offen (Verify 0066146a V-2): auch ein Klick per Click() wirkt nicht.
	l.e.einstellungenOeffnen(l.gtx())
	l.setle()
	if !l.e.einst.offen {
		t.Fatal("Vorbedingung: Einstellungstafel offen")
	}
	l.e.knoepfe.fussEinrasten.Click()
	l.setle()
	if !l.e.s.EinrastenAn() {
		t.Error("Schalter wirkt hinter der Einstellungstafel")
	}
	l.taste(key.NameEscape, 0)
	l.setle()
	// Während des Speicherns.
	if _, err := l.e.s.SpeichernJetzt(); err != nil {
		t.Fatal(err)
	}
	if !l.e.s.SpeichernLaeuft() {
		t.Fatal("Vorbedingung: Speichern läuft")
	}
	l.klick(mitte(ein))
	l.e.knoepfe.fussNavigator.Click()
	l.setle()
	if !l.e.s.EinrastenAn() || !l.e.s.NavigatorAn() {
		t.Errorf("Schalter wirken während des Speicherns: Einrasten %v, Navigator %v", l.e.s.EinrastenAn(), l.e.s.NavigatorAn())
	}
	l.e.s.SpeichernEnde(false, nil)
	l.setle()
	// Texteingabe läuft: ein Klick auf einen Schalter bestätigt den Text (fuehreAus mit Maus, HM4).
	l.textEingabeStarten()
	if !l.e.s.TextLaeuft() {
		t.Fatal("Vorbedingung: Texteingabe läuft")
	}
	l.klick(mitte(ein))
	if l.e.s.TextLaeuft() || l.e.s.EinrastenAn() {
		t.Errorf("Klick während der Texteingabe: Text läuft %v, Einrasten %v", l.e.s.TextLaeuft(), l.e.s.EinrastenAn())
	}
}
