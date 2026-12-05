// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"gioui.org/app"
	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0059 Nachtrag 6 Punkt 5: „Image size…“ öffnet die Tafel mit Fokus; eine getippte Breite rechnet Höhe und Prozent
// nach, Enter übernimmt als einen Schritt, die Fußzeile meldet die neue Größe.
func TestGroessentafelBreiteTippen(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	g := l.e.s.D.EffektGroesse()
	l.e.fuehreAus(l.gtx(), aktBildgroesse, true)
	l.setle()
	if !l.e.gt.offen || l.e.gt.art != gtBild || !l.fokus(&l.e.gt) || l.e.gt.ziel != gzBreite {
		t.Fatalf("offen %v, Art %v, Fokus %v, Ziel %d", l.e.gt.offen, l.e.gt.art, l.fokus(&l.e.gt), l.e.gt.ziel)
	}
	w := g.X / 2
	l.tippe(itoa(w))
	if l.e.gt.felder[gfBreite].fehler || l.e.gt.feldText(gfHoehe) != itoa((g.Y+1)/2) && l.e.gt.feldText(gfHoehe) != itoa(g.Y/2) ||
		l.e.gt.feldText(gfProzent) != "50" {
		t.Fatalf("Breite %q, Höhe %q, Prozent %q", l.e.gt.feldText(gfBreite), l.e.gt.feldText(gfHoehe),
			l.e.gt.feldText(gfProzent))
	}
	if !l.e.s.D.Skala().Eins() {
		t.Fatal("Skala schon vor Enter gesetzt")
	}
	l.taste(key.NameReturn, 0)
	if l.e.gt.offen || l.e.s.D.Skala() != document.SkalaProzent(50) || l.e.meldung.Text == "" {
		t.Fatalf("nach Enter: offen %v, Skala %v, Meldung %q", l.e.gt.offen, l.e.s.D.Skala(), l.e.meldung.Text)
	}
	if !l.fokus(l.e) {
		t.Error("Fokus nicht zurück an der Leinwand")
	}
}

// Ein Wert außerhalb 10 bis 400 % färbt das Feld rot, sperrt „Apply“ (Enter tut nichts) und nennt die Grenzen; Esc
// schließt ohne Änderung.
func TestGroessentafelGrenzenUndEsc(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.fuehreAus(l.gtx(), aktBildgroesse, true)
	l.setle()
	l.tippe("99999")
	gt := &l.e.gt
	if !gt.felder[gfBreite].fehler || gt.okAn(l.e.s) {
		t.Fatalf("zu breit: Fehler %v, ok %v", gt.felder[gfBreite].fehler, gt.okAn(l.e.s))
	}
	if s, fehler := gt.fussText(l.e.s); !fehler || s == "" {
		t.Errorf("Fuß %q %v", s, fehler)
	}
	l.taste(key.NameReturn, 0)
	if !gt.offen || !l.e.s.D.Skala().Eins() {
		t.Fatalf("Enter trotz Fehler: offen %v, Skala %v", gt.offen, l.e.s.D.Skala())
	}
	l.klick(mitte(gt.rahmen.ziel[gzOK]))
	if !gt.offen || !l.e.s.D.Skala().Eins() {
		t.Fatalf("Klick auf gesperrtes Apply: offen %v, Skala %v", gt.offen, l.e.s.D.Skala())
	}
	if !gt.felder[gfBreite].fehler {
		t.Error("das rote Feld wurde beim Klick auf Apply still zurückgesetzt")
	}
	// Zurück ins Feld, Rücktaste bis zu einer gültigen Breite
	l.klick(mitte(gt.rahmen.ziel[gzBreite]))
	l.taste(key.NameDeleteBackward, 0)
	l.taste(key.NameDeleteBackward, 0)
	l.taste(key.NameDeleteBackward, 0)
	l.taste(key.NameDeleteBackward, 0) // „9“: unter 10 %? bei 40 px Breite sind 9 px 22,5 %
	if gt.felder[gfBreite].fehler {
		t.Errorf("„%s“ rot", gt.felder[gfBreite].text)
	}
	l.taste(key.NameEscape, 0)
	if gt.offen || !l.e.s.D.Skala().Eins() {
		t.Errorf("Esc: offen %v, Skala %v", gt.offen, l.e.s.D.Skala())
	}
}

// Tab wandert durch Breite, Höhe, Prozent, Regler, Abbrechen, Apply und wieder zur Breite; Pfeile ändern um 1, mit
// Umschalt um 10; das Prozentfeld nimmt ein Komma.
func TestGroessentafelTabPfeileKomma(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.fuehreAus(l.gtx(), aktBildgroesse, true)
	l.setle()
	gt := &l.e.gt
	var folge []int
	for range 7 {
		folge = append(folge, gt.ziel)
		l.taste(key.NameTab, 0)
	}
	soll := []int{gzBreite, gzHoehe, gzProzent, gzRegler, gzAbbrechen, gzOK, gzBreite}
	for i := range soll {
		if folge[i] != soll[i] {
			t.Fatalf("Tab-Folge %v, erwartet %v", folge, soll)
		}
	}
	l.taste(key.NameTab, key.ModShift) // von der Höhe zurück zur Breite, dann ans Ende
	l.taste(key.NameTab, key.ModShift)
	if gt.ziel != gzOK {
		t.Errorf("Umschalt+Tab: %d", gt.ziel)
	}
	gt.fokusAuf(gzProzent)
	l.tippe("62,5")
	if gt.bild.Hundertstel() != 6250 || gt.felder[gfProzent].fehler {
		t.Fatalf("62,5: %d", gt.bild.Hundertstel())
	}
	l.taste(key.NameUpArrow, 0)
	if gt.bild.Hundertstel() != 6300 {
		t.Errorf("↑ nach 62,5: %d", gt.bild.Hundertstel())
	}
	l.taste(key.NameDownArrow, key.ModShift)
	if gt.bild.Hundertstel() != 5300 {
		t.Errorf("Umschalt+↓: %d", gt.bild.Hundertstel())
	}
	gt.fokusAuf(gzRegler)
	l.taste(key.NameRightArrow, 0)
	if gt.bild.Hundertstel() != 5400 {
		t.Errorf("→ am Regler: %d", gt.bild.Hundertstel())
	}
	l.tippe("7") // am Regler kein Feld: nichts
	if gt.bild.Hundertstel() != 5400 {
		t.Errorf("Tippen am Regler: %d", gt.bild.Hundertstel())
	}
}

// Ziehen am Regler setzt ganze Prozent; der Regler liegt in der Tafel.
func TestGroessentafelRegler(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.fuehreAus(l.gtx(), aktBildgroesse, true)
	l.setle()
	gt := &l.e.gt
	r := gt.rahmen.ziel[gzRegler]
	if r.Empty() || !r.In(gt.rahmen.tafel) {
		t.Fatalf("Regler %v in Tafel %v", r, gt.rahmen.tafel)
	}
	l.klick(image.Pt(r.Max.X-1, r.Min.Y+r.Dy()/2))
	if p, ganz := gt.bild.Skala.Ganz(); !ganz || p < 390 || gt.ziel != gzRegler {
		t.Errorf("rechts: %d %v, Ziel %d", p, ganz, gt.ziel)
	}
	l.klick(image.Pt(r.Min.X, r.Min.Y+r.Dy()/2))
	if p, _ := gt.bild.Skala.Ganz(); p != document.MinSkala {
		t.Errorf("links: %d", p)
	}
}

// Modal: Werkzeugtasten und Klicks auf die Leinwand wirken nicht, solange die Tafel offen ist.
func TestGroessentafelModal(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	w := l.e.s.Werkzeug
	l.e.fuehreAus(l.gtx(), aktBildgroesse, true)
	l.setle()
	l.taste("R", 0)
	if l.e.s.Werkzeug != w {
		t.Errorf("Werkzeugtaste bei offener Tafel: %v", l.e.s.Werkzeug)
	}
	if !l.e.gt.offen {
		t.Fatal("Tafel zu")
	}
	l.klick(image.Pt(5, 5)) // Menüzeile oben links
	if l.e.menue.offen {
		t.Error("Menü hinter der Tafel geöffnet")
	}
	l.klick(mitte(l.e.gt.rahmen.kreuz))
	if l.e.gt.offen {
		t.Error("Kreuz schließt nicht")
	}
}

// ADR-0059 Nachtrag 6 Punkt 7: „Margin…“ belegt mit dem Rand vor; mit Kette setzt eine Eingabe alle Seiten, ohne Kette
// nur eine; die Farbe ist wählbar; Apply setzt Zuschnitt und Farbe in einem Schritt.
func TestRandtafel(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	g := l.e.s.D.Groesse()
	l.e.fuehreAus(l.gtx(), aktRandDialog, true)
	l.setle()
	gt := &l.e.gt
	if !gt.offen || gt.art != gtRand || !gt.kette || gt.ziel != gzSeite+canvas.SeiteOben {
		t.Fatalf("offen %v, Art %v, Kette %v, Ziel %d", gt.offen, gt.art, gt.kette, gt.ziel)
	}
	l.tippe("10")
	if gt.rand != [canvas.Seiten]int{10, 10, 10, 10} {
		t.Fatalf("mit Kette %v", gt.rand)
	}
	// Kette aus (Tab bis zur Kette, Leertaste), dann rechts 5.
	for gt.ziel != gzKette {
		l.taste(key.NameTab, 0)
	}
	l.taste(key.NameSpace, 0)
	if gt.kette {
		t.Fatal("Kette bleibt an")
	}
	gt.fokusAuf(gzSeite + canvas.SeiteRechts)
	l.tippe("5")
	if gt.rand != [canvas.Seiten]int{10, 5, 10, 10} {
		t.Fatalf("ohne Kette %v", gt.rand)
	}
	l.klick(mitte(gt.rahmen.ziel[gzFarbe+1])) // weiß
	if gt.farbe != canvas.Leinwandfarben[1] {
		t.Fatalf("Farbe %v", gt.farbe)
	}
	l.klick(mitte(gt.rahmen.ziel[gzOK]))
	if gt.offen {
		t.Fatal("Apply schließt nicht")
	}
	if l.e.s.D.Groesse() != g.Add(image.Pt(15, 20)) || l.e.s.D.Leinwand() != canvas.Leinwandfarben[1] {
		t.Fatalf("Größe %v (vorher %v), Farbe %v", l.e.s.D.Groesse(), g, l.e.s.D.Leinwand())
	}
	if !l.e.s.Rueckgaengig() || l.e.s.D.HatRand() || l.e.s.D.Leinwand() != (color.NRGBA{}) {
		t.Error("ein Rückgängig nimmt nicht Rand und Farbe zurück")
	}
}

// Ein zu großer Rand sperrt „Apply“.
func TestRandtafelZuGross(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.fuehreAus(l.gtx(), aktRandDialog, true)
	l.setle()
	l.tippe("32768")
	gt := &l.e.gt
	if gt.okAn(l.e.s) {
		t.Fatal("zu großer Rand erlaubt")
	}
	l.taste(key.NameReturn, 0)
	if !gt.offen || l.e.s.D.HatRand() {
		t.Error("Enter trotz zu großem Rand")
	}
}

// ADR-0059 Nachtrag 6 Punkt 6: Ein Klick auf das Feld Bild der Fußzeile öffnet die gängigen Größen am Feld.
func TestFeldBildKlickOeffnetGroessen(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	r, ok := l.e.fussFeldRahmen[canvas.FeldBild]
	if !ok {
		t.Fatal("Feld Bild fehlt")
	}
	l.klick(mitte(r))
	if !l.e.menue.offen || l.e.menue.welches != listeGroessen {
		t.Fatalf("Liste: offen %v, welche %d", l.e.menue.offen, l.e.menue.welches)
	}
	if a := l.e.listenAnker(listeGroessen); a != r {
		t.Errorf("Anker %v, Feld %v", a, r)
	}
	l.taste(key.NameEscape, 0)
	if l.e.menue.offen || !l.fokus(l.e) {
		t.Errorf("Esc: offen %v, Fokus an der Leinwand %v", l.e.menue.offen, l.fokus(l.e))
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}

// Kritik B-1: Ein offener Zuschnittrahmen wird beim Öffnen der Tafel übernommen; sie rechnet mit dem Stand, den sie
// zeigt (ADR-0059 Nachtrag 7 Punkt 1).
func TestGroessentafelUebernimmtOffenenRahmen(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.s.SetzeWerkzeug(canvas.WerkzeugZuschneiden)
	l.setle()
	l.zug(image.Pt(4, 4), image.Pt(24, 20))
	if !l.e.s.RahmenOffen() {
		t.Fatal("Vorbedingung: kein offener Rahmen")
	}
	l.e.fuehreAus(l.gtx(), aktBildgroesse, true)
	l.setle()
	if l.e.s.RahmenOffen() || l.e.gt.bild.Grund != l.e.s.D.EffektGroesse() || l.e.s.D.Groesse() == image.Pt(40, 30) {
		t.Fatalf("offen %v, Grund %v, Ansicht %v", l.e.s.RahmenOffen(), l.e.gt.bild.Grund, l.e.s.D.Groesse())
	}
	l.tippe(itoa(l.e.s.D.Groesse().X * 2))
	l.taste(key.NameReturn, 0)
	if a := l.e.s.D.AusgabeGroesse(); a.X != l.e.s.D.Groesse().X*2 {
		t.Errorf("Ausgabe %v bei Ansicht %v", a, l.e.s.D.Groesse())
	}
}

// Kritik B-2: Der Wechsel der Aufnahme schließt die Tafel; bei ruhender Sitzung bleibt sie mit ihrer Eingabe offen.
func TestGroessentafelWechselUndRuhe(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.fuehreAus(l.gtx(), aktBildgroesse, true)
	l.setle()
	l.tippe("20")
	l.e.uebernimm(Geoeffnet{Titel: "neu.png", Dokument: freiTestDokument(t), Rettung: &leistenRettung{}})
	l.setle()
	if l.e.gt.offen || l.e.tafelOffen() {
		t.Fatal("Tafel nach dem Wechsel offen")
	}
	l.e.fuehreAus(l.gtx(), aktBildgroesse, true)
	l.setle()
	l.tippe("20")
	l.e.s.SetzeRuhe(true)
	l.taste(key.NameReturn, 0)
	if !l.e.gt.offen || l.e.gt.feldText(gfBreite) != "20" || !l.e.s.D.Skala().Eins() {
		t.Errorf("ruhend: offen %v, Breite %q, Skala %v", l.e.gt.offen, l.e.gt.feldText(gfBreite), l.e.s.D.Skala())
	}
	l.e.s.SetzeRuhe(false)
}

// Kritik B-4: ↑/↓ am Prozentfeld gehen von den Millionsteln aus, nicht von den gerundeten Hundertsteln.
func TestGroessentafelSchrittMillionstel(t *testing.T) {
	gt := groessenTafel{art: gtBild, bild: canvas.Bildgroesse{Grund: image.Pt(4000, 3000)}, ziel: gzProzent}
	for _, f := range []struct{ m, d, soll int }{{670_049, -1, 67}, {669_951, 1, 67}, {670_000, 1, 68}, {665_000, -10, 57}} {
		gt.bild.Skala = document.SkalaMillionstel(f.m)
		gt.schritt(f.d)
		if p, ganz := gt.bild.Skala.Ganz(); !ganz || p != f.soll {
			t.Errorf("%d Millionstel %+d: %s %%, erwartet %d", f.m, f.d, gt.bild.Skala.Text(), f.soll)
		}
	}
}

// Weggeschnittene Seite ohne Feld, Kette aus bei ungleichem Rand, Farbe aus der Datei wählbar, zu großer Rand rot.
func TestRandtafelVorbelegung(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	if err := l.e.s.D.SetzeZuschnitt(image.Rect(5, -10, 50, 30)); err != nil { // links weggeschnitten, oben 10, rechts 10
		t.Fatal(err)
	}
	if err := l.e.s.D.SetzeLeinwand(color.NRGBA{R: 1, G: 2, B: 3, A: 255}); err != nil {
		t.Fatal(err)
	}
	l.e.fuehreAus(l.gtx(), aktRandDialog, true)
	l.setle()
	gt := &l.e.gt
	if gt.frei[canvas.SeiteLinks] || gt.kette || len(gt.farben) != 4 || gt.farbe != gt.farben[3] {
		t.Fatalf("frei %v, Kette %v, Farben %v (%v)", gt.frei, gt.kette, gt.farben, gt.farbe)
	}
	for _, z := range gt.ziele() {
		if z == gzSeite+canvas.SeiteLinks {
			t.Error("weggeschnittene Seite in der Tab-Folge")
		}
	}
	if !gt.rahmen.ziel[gzSeite+canvas.SeiteLinks].Empty() {
		t.Error("weggeschnittene Seite mit Feld")
	}
	if gt.rand[canvas.SeiteOben] != 10 || gt.rand[canvas.SeiteRechts] != 10 || gt.rand[canvas.SeiteUnten] != 0 {
		t.Errorf("Vorbelegung %v", gt.rand)
	}
}

// Ziehen über die Schwelle am Feld Bild öffnet die Liste nicht (es gibt das Bild weiter); Begrenzt nennt der Fuß.
func TestFeldBildZiehenOeffnetNichts(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	alt := starteZiehen
	starteZiehen = func(*app.Window, app.DragSource) error { return app.ErrDragUnsupported }
	t.Cleanup(func() { starteZiehen = alt })
	r := l.e.fussFeldRahmen[canvas.FeldBild]
	a := mitte(r)
	l.maus(pointer.Move, a, 0)
	l.setle()
	l.maus(pointer.Press, a, pointer.ButtonPrimary)
	l.setle()
	l.maus(pointer.Move, a.Add(image.Pt(0, -60)), pointer.ButtonPrimary) // Gio macht daraus Drag
	l.setle()
	l.maus(pointer.Release, a.Add(image.Pt(0, -60)), 0)
	l.setle()
	if l.e.menue.offen && l.e.menue.welches == listeGroessen {
		t.Error("Ziehen öffnet die Liste")
	}
	gt := groessenTafel{art: gtBild, bild: canvas.Bildgroesse{Grund: image.Pt(30000, 100), Skala: document.SkalaProzent(400)}}
	if s, fehler := gt.fussText(l.e.s); s == "" || fehler {
		t.Errorf("begrenzt: %q %v", s, fehler)
	}
}

// Kritik #450/#458 B-1: Ohne freie Seite (Zuschnitt ganz im Bild) öffnet „Margin…“ nicht, die Fußzeile sagt warum.
func TestRandtafelOhneFreieSeite(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	if err := l.e.s.D.SetzeZuschnitt(image.Rect(5, 5, 30, 25)); err != nil {
		t.Fatal(err)
	}
	l.e.groessenOeffnen(l.gtx(), gtRand)
	l.setle()
	if l.e.gt.offen || l.e.meldung.Text == "" {
		t.Errorf("offen %v, Meldung %q", l.e.gt.offen, l.e.meldung.Text)
	}
}

// Kritik B-2: Ein verlegter Rand bei gleicher Größe meldet die Größe, nicht die Farbe.
func TestRandtafelVerlegtMeldetGroesse(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	c := l.e.s.D.Leinwand()
	if !l.e.s.SetzeRand([canvas.Seiten]int{0, 0, 0, 10}, c) {
		t.Fatal("Vorbedingung")
	}
	l.e.fuehreAus(l.gtx(), aktRandDialog, true)
	l.setle()
	l.e.gt.rand = [canvas.Seiten]int{0, 10, 0, 0}
	l.e.groessenAnwenden(l.gtx())
	g := l.e.s.D.Groesse()
	if l.e.meldung.Text != fmt.Sprintf("Canvas size %d × %d px", g.X, g.Y) {
		t.Errorf("Meldung %q", l.e.meldung.Text)
	}
}
