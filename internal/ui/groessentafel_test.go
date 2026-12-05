// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/io/key"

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
