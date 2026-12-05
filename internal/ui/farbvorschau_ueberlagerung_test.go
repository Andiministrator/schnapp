// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Die rechte Leiste als Überlagerung unter 752 dp (ADR-0031 Nachtrag 17 Punkte 8 und 14) an ihren Rändern: Pipette,
// Zug im Farbwähler, Schriftliste, Menüliste, Übersicht, Strg+Umschalt+B, Fokus, Leertaste hinter der Übersicht,
// Wechsel und Bibliotheksansicht (Kritik #428 Teil d, F-1319 bis F-1322; Vorlage: Probetests des Kritikers).

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/canvas"
)

func schmalMitUeberlagerung(t *testing.T) *menueLauf {
	t.Helper()
	l := neuerMenueLauf(t, image.Pt(700, 800))
	if seitePasst(l.gtx()) || l.e.farbKnopfRahmen.Empty() {
		t.Fatal("Vorbedingung: schmal mit Vorschau")
	}
	l.klick(mittenPunkt(l.e.farbKnopfRahmen))
	l.setle()
	if !l.e.seiteUeber || !l.e.seite.farbeGezeigt {
		t.Fatal("Vorbedingung: Überlagerung offen")
	}
	return l
}

// bildFenster ist der Fensterpunkt des Ansichtspixels p.
func (l *menueLauf) bildFenster(p image.Point) image.Point {
	f := l.e.leinwandFlaeche(l.gtx())
	a := l.e.s.Abb
	return image.Pt(f.Min.X+int(a.Versatz.X+float64(p.X)*a.Zoom), f.Min.Y+int(a.Versatz.Y+float64(p.Y)*a.Zoom))
}

// pipetteScharf klickt die Pipette des Farbwählers in der Überlagerung (Lage um den Rollversatz der Leiste).
func (l *menueLauf) pipetteScharf() {
	l.t.Helper()
	// Umschalt+Klick: die Pipette im Bild (ADR-0054 Nachtrag 2)
	l.klickMit(mittenPunkt(l.e.seite.fw.pipRahmen.Sub(image.Pt(0, l.e.seite.roll.rollen))), key.ModShift)
	l.setle()
	if !l.e.s.PipetteLaeuft() {
		l.t.Fatalf("Vorbedingung: Pipette läuft nicht (Rahmen %v, Rollen %d)", l.e.seite.fw.pipRahmen, l.e.seite.roll.rollen)
	}
}

// F-1319 (K-1): Der Klick der scharfen Pipette ins Bild erreicht die Leinwand (Pipette fertig); die Überlagerung
// bleibt offen.
func TestUeberlagerungPipetteNimmtFarbe(t *testing.T) {
	l := schmalMitUeberlagerung(t)
	l.pipetteScharf()
	p := l.bildFenster(image.Pt(2, 2))
	if p.X >= l.fenst.X-l.gtx().Dp(seiteDp) {
		t.Fatal("Klickpunkt liegt unter der Überlagerung")
	}
	l.klick(p)
	l.setle()
	// Ohne die Ausnahme schluckte die Fläche daneben den Klick: Pipette liefe weiter, die Leiste wäre zu.
	if l.e.s.PipetteLaeuft() || !l.e.seiteUeber {
		t.Errorf("Pipette läuft %v, Überlagerung %v", l.e.s.PipetteLaeuft(), l.e.seiteUeber)
	}
}

// F-1319 (P1b): Esc bei scharfer Pipette beendet die Pipette, nicht die Überlagerung; das nächste Esc schließt sie.
func TestUeberlagerungEscPipette(t *testing.T) {
	l := schmalMitUeberlagerung(t)
	l.pipetteScharf()
	l.taste(key.NameEscape, 0)
	if l.e.s.PipetteLaeuft() || !l.e.seiteUeber {
		t.Errorf("erstes Esc: Pipette %v, Überlagerung %v", l.e.s.PipetteLaeuft(), l.e.seiteUeber)
	}
	l.taste(key.NameEscape, 0)
	if l.e.seiteUeber {
		t.Error("zweites Esc schließt die Überlagerung nicht")
	}
}

// F-1319 (K-2): Esc während eines Zugs in der Farbfläche bricht den Zug ab (Farbe wie vorher) und lässt die
// Überlagerung offen.
func TestUeberlagerungEscImFarbzug(t *testing.T) {
	l := schmalMitUeberlagerung(t)
	fl := l.e.seite.fw.flaeche
	if fl.Empty() {
		t.Fatal("Farbfläche nicht gezeigt")
	}
	fl = fl.Sub(image.Pt(0, l.e.seite.roll.rollen))
	a, b := fl.Min.Add(image.Pt(5, 5)), fl.Min.Add(image.Pt(40, 30))
	vorher := l.textHintergrund()
	l.maus(pointer.Move, a, 0)
	l.setle()
	l.maus(pointer.Press, a, pointer.ButtonPrimary)
	l.setle()
	l.maus(pointer.Move, b, pointer.ButtonPrimary)
	l.setle()
	if !l.e.s.FarbZugLaeuft() {
		t.Fatalf("Vorbedingung: Farbzug läuft nicht (Fläche %v)", fl)
	}
	l.taste(key.NameEscape, 0)
	l.setle()
	if !l.e.seiteUeber {
		t.Error("Esc im Zug schließt die Überlagerung")
	}
	l.maus(pointer.Release, b, 0)
	l.setle()
	if l.e.s.Zieht() || l.textHintergrund() != vorher {
		t.Errorf("Zug hängt %v, Schild %v statt %v", l.e.s.Zieht(), l.textHintergrund(), vorher)
	}
}

// F-1320 (K-3): Esc bei offener Schriftliste schließt nur die Liste.
func TestUeberlagerungEscSchriftliste(t *testing.T) {
	l := schmalMitUeberlagerung(t)
	if !l.e.s.Seitenleiste().Text {
		t.Fatal("Vorbedingung: Leiste zeigt die Schrift")
	}
	l.e.seite.sw.offen = true
	l.setle()
	l.taste(key.NameEscape, 0)
	if l.e.seite.sw.offen || !l.e.seiteUeber {
		t.Errorf("Liste offen %v, Überlagerung %v", l.e.seite.sw.offen, l.e.seiteUeber)
	}
}

// F-1322 (K-10): Esc bei offener Menüliste oder Übersicht schließt nur diese.
func TestUeberlagerungEscMenueUndUebersicht(t *testing.T) {
	l := schmalMitUeberlagerung(t)
	l.taste(key.NameF10, 0)
	if !l.e.menue.offen {
		t.Fatal("Vorbedingung: Menü offen")
	}
	l.taste(key.NameEscape, 0)
	if l.e.menue.offen || !l.e.seiteUeber {
		t.Errorf("Menü: offen %v, Überlagerung %v", l.e.menue.offen, l.e.seiteUeber)
	}
	l.taste(key.NameEscape, 0) // Fokus vom Menütitel zurück
	if !l.e.seiteUeber {
		l = schmalMitUeberlagerung(t)
	}
	l.taste(key.NameF1, 0)
	if !l.e.hilfeOffen {
		t.Fatal("Vorbedingung: Übersicht offen")
	}
	l.taste(key.NameEscape, 0)
	if l.e.hilfeOffen || !l.e.seiteUeber {
		t.Errorf("Übersicht: offen %v, Überlagerung %v", l.e.hilfeOffen, l.e.seiteUeber)
	}
}

// F-1320 (K-4): Unter 752 dp öffnet und schließt Strg+Umschalt+B die Überlagerung, auch bei einem Werkzeug ohne Farbe;
// der Haken im Menü Ansicht folgt dem, was zu sehen ist.
func TestUeberlagerungSeitenleisteKuerzel(t *testing.T) {
	l := schmalMitUeberlagerung(t)
	zu := l.e.seiteZu
	l.taste("B", key.ModShortcut|key.ModShift)
	if l.e.seiteUeber || l.e.seiteZu != zu || !l.fokus(l.e) {
		t.Errorf("Schließen: Überlagerung %v, seiteZu %v → %v, Fokus Leinwand %v", l.e.seiteUeber, zu, l.e.seiteZu, l.fokus(l.e))
	}
	haken := func() bool {
		for _, en := range l.e.menueEintraegeVon(menueAnsicht) {
			if en.akt == aktSeitenleiste {
				return en.aktiv
			}
		}
		t.Fatal("Eintrag Seitenleiste fehlt")
		return false
	}
	if l.e.seiteZu || haken() { // schmal, zu: nichts zu sehen, kein Haken — auch wenn seiteZu nicht gesetzt ist
		t.Errorf("Haken bei geschlossener Überlagerung (seiteZu %v)", l.e.seiteZu)
	}
	l.e.s.Auswahl = 0
	l.taste("B", 0) // Schwärzen: keine Farbe, keine Vorschau
	l.taste("B", key.ModShortcut|key.ModShift)
	if !l.e.seiteUeber || !l.e.seiteGezeigt() {
		t.Errorf("Öffnen ohne Farbe: Überlagerung %v, gezeigt %v", l.e.seiteUeber, l.e.seiteGezeigt())
	}
	for _, en := range l.e.menueEintraegeVon(menueAnsicht) {
		if en.akt == aktSeitenleiste && !en.aktiv {
			t.Error("Haken fehlt bei offener Überlagerung")
		}
	}
}

// F-1321 (K-5, K-9): Die Leertaste an der Vorschau oder einem Werkzeugknopf mit Fokus wirkt hinter der Übersicht nicht.
func TestLeertasteHinterUebersicht(t *testing.T) {
	leer := func(l *menueLauf) {
		l.r.Queue(key.Event{Name: key.NameSpace, State: key.Press})
		l.setle()
		l.r.Queue(key.Event{Name: key.NameSpace, State: key.Release})
		l.setle()
	}
	for _, f := range []image.Point{{700, 800}, {1200, 800}} {
		l := neuerMenueLauf(t, f)
		l.e.seiteZu = true
		l.setle()
		l.fokusiere(&l.e.knoepfe.farbe)
		l.e.hilfeOffen = true
		l.setle()
		leer(l)
		if l.e.seiteUeber || !l.e.seiteZu {
			t.Errorf("%v: Leiste hinter der Übersicht geöffnet (Überlagerung %v, zu %v)", f, l.e.seiteUeber, l.e.seiteZu)
		}
	}
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	w := l.e.s.Werkzeug
	l.fokusiere(&l.e.knoepfe.pfeil)
	l.e.hilfeOffen = true
	l.setle()
	leer(l)
	if l.e.s.Werkzeug != w {
		t.Errorf("Werkzeug hinter der Übersicht gewechselt: %v → %v", w, l.e.s.Werkzeug)
	}
}

// F-1322 (K-11): Die Leertaste an der Vorschau öffnet im schmalen Fenster die Überlagerung (Gio: beim Loslassen).
func TestUeberlagerungLeertasteVorschau(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(700, 800))
	l.fokusiere(&l.e.knoepfe.farbe)
	l.r.Queue(key.Event{Name: key.NameSpace, State: key.Press})
	l.setle()
	l.r.Queue(key.Event{Name: key.NameSpace, State: key.Release})
	l.setle()
	if !l.e.seiteUeber || !l.e.seite.farbeGezeigt {
		t.Errorf("Überlagerung %v, Farbe gezeigt %v", l.e.seiteUeber, l.e.seite.farbeGezeigt)
	}
}

// F-1320 (K-6), F-1322 (K-11): Fokus nach Enter an der Vorschau im breiten Fenster und nach dem Schließen der
// Überlagerung (Esc, Klick daneben) liegt auf der Leinwand.
func TestUeberlagerungFokus(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.seiteZu = true
	l.setle()
	l.fokusiere(&l.e.knoepfe.farbe)
	l.taste(key.NameReturn, 0)
	l.setle()
	if l.e.seiteZu || !l.fokus(l.e) {
		t.Errorf("breit: zu %v, Fokus Leinwand %v", l.e.seiteZu, l.fokus(l.e))
	}
	s := neuerMenueLauf(t, image.Pt(700, 800))
	s.fokusiere(&s.e.knoepfe.farbe)
	s.taste(key.NameReturn, 0)
	s.taste(key.NameEscape, 0)
	if s.e.seiteUeber || !s.fokus(s.e) {
		t.Errorf("schmal nach Esc: Überlagerung %v, Fokus Leinwand %v", s.e.seiteUeber, s.fokus(s.e))
	}
	s = schmalMitUeberlagerung(t)
	s.fokusiere(&s.e.knoepfe.farbe)
	s.klick(s.bildFenster(image.Pt(2, 2)))
	s.setle()
	if s.e.seiteUeber || !s.fokus(s.e) {
		t.Errorf("schmal nach Klick daneben: Überlagerung %v, Fokus Leinwand %v", s.e.seiteUeber, s.fokus(s.e))
	}
}

// Rad und Rechtsklick daneben: das Rad rollt die Leinwand nicht, der Rechtsklick schließt ohne Kontextmenü.
func TestUeberlagerungRadUndRechtsklickDaneben(t *testing.T) {
	l := schmalMitUeberlagerung(t)
	f := l.e.leinwandFlaeche(l.gtx())
	p := image.Pt(f.Min.X+30, f.Min.Y+30)
	v := l.e.s.Abb.Versatz
	l.r.Queue(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(float32(p.X), float32(p.Y)),
		Scroll: f32.Pt(0, 40)})
	l.setle()
	if l.e.s.Abb.Versatz != v {
		t.Errorf("Rad daneben rollt die Leinwand: %v → %v", v, l.e.s.Abb.Versatz)
	}
	l.rechtsklick(p)
	l.setle()
	if l.e.seiteUeber || l.e.menue.offen {
		t.Errorf("Rechtsklick daneben: Überlagerung %v, Menü %v", l.e.seiteUeber, l.e.menue.offen)
	}
}

// Festlegung K-7 (F-1320): Ein Werkzeug ohne Farbe lässt die Überlagerung stehen, die volle Bibliotheksansicht
// schließt sie.
func TestUeberlagerungWerkzeugUndBibliothek(t *testing.T) {
	l := schmalMitUeberlagerung(t)
	l.e.s.Auswahl = 0
	l.taste(key.Name(werkzeugKuerzel(canvas.WerkzeugSchwaerzen)), 0)
	if !l.e.seiteUeber {
		t.Error("Werkzeug ohne Farbe schließt die Überlagerung")
	}
	b := neuerLeistenLauf(t, image.Pt(700, 900), 2)
	b.klick(mittenPunkt(b.e.farbKnopfRahmen))
	b.setle()
	if !b.e.seiteUeber {
		t.Fatal("Vorbedingung: Überlagerung offen")
	}
	// Ein Klick in die Überlagerung über der Leiste der letzten Aufnahmen trifft die Überlagerung, nicht die Leiste.
	f := b.e.leinwandFlaeche(b.gtx())
	if b.e.leisteSichtbar(b.gtx()) {
		b.klick(image.Pt(b.fenst.X-20, f.Max.Y+b.gtx().Dp(40)))
		b.setle()
		if !b.e.seiteUeber || b.e.wechsel.laedt {
			t.Errorf("Klick über der Leiste unten: Überlagerung %v, Wechsel %v", b.e.seiteUeber, b.e.wechsel.laedt)
		}
	} else {
		t.Error("Vorbedingung: Leiste der letzten Aufnahmen nicht sichtbar")
	}
	if b.e.menue.offen { // der Klick traf ein Feld mit Liste in der Leiste; Esc schließt nur die Liste
		b.taste(key.NameEscape, 0)
	}
	b.fokusiere(b.e)
	b.taste("L", key.ModShortcut|key.ModShift)
	b.warte(func() bool { return b.e.bibl.offen })
	if b.e.seiteUeber {
		t.Error("Bibliotheksansicht lässt die Überlagerung stehen")
	}
}

// F-1323 (Verify V-1): Der Bereich der Texterkennung wird auch bei offener Überlagerung im Bild gezogen; Esc beendet
// erst den Bereichsmodus, nicht die Überlagerung.
func TestUeberlagerungTextBereich(t *testing.T) {
	l := schmalMitUeberlagerung(t)
	if !l.e.s.BeginneTextBereich() {
		t.Fatal("Vorbedingung: Bereichsmodus beginnt nicht")
	}
	l.setle()
	l.taste(key.NameEscape, 0)
	if l.e.s.TextBereichLaeuft() || !l.e.seiteUeber {
		t.Errorf("Esc: Bereichsmodus %v, Überlagerung %v", l.e.s.TextBereichLaeuft(), l.e.seiteUeber)
	}
	l = schmalMitUeberlagerung(t)
	l.e.s.BeginneTextBereich()
	l.setle()
	a, b := l.bildFenster(image.Pt(2, 2)), l.bildFenster(image.Pt(10, 8))
	l.maus(pointer.Move, a, 0)
	l.setle()
	l.maus(pointer.Press, a, pointer.ButtonPrimary)
	l.setle()
	l.maus(pointer.Move, b, pointer.ButtonPrimary)
	l.setle()
	_, _, rahmen := l.e.s.TextBereichRahmen()
	l.maus(pointer.Release, b, 0)
	l.setle()
	if !rahmen || !l.e.seiteUeber {
		t.Errorf("Zug daneben: Rahmen %v, Überlagerung %v", rahmen, l.e.seiteUeber)
	}
}

// F-1323 (Verify V-2): Die Überschriften der Leiste und „▸“ wirken hinter der Übersicht nicht, auch nicht per Leertaste.
func TestLeertasteUeberschriftHinterUebersicht(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	for _, c := range []*widget.Clickable{&l.e.seite.farbeKopf, &l.e.ebenen.kopf, &l.e.schnell.kopf} {
		l.e.hilfeOffen = false
		l.setle()
		l.fokusiere(c)
		farbe, ebenen, schnell, vorrang := l.e.seite.farbeZu, l.e.ebenen.zu, l.e.schnell.zu, l.e.ebenen.vorrang
		l.e.hilfeOffen = true
		l.setle()
		l.r.Queue(key.Event{Name: key.NameSpace, State: key.Press})
		l.setle()
		l.r.Queue(key.Event{Name: key.NameSpace, State: key.Release})
		l.setle()
		// Bei Platzmangel schaltet die Überschrift der Ebenen den Vorrang statt „zu“ (ADR-0032 Punkt 6).
		if l.e.seite.farbeZu != farbe || l.e.ebenen.zu != ebenen || l.e.schnell.zu != schnell || l.e.ebenen.vorrang != vorrang {
			t.Errorf("Überschrift hinter der Übersicht geklappt (Farbe %v→%v, Ebenen %v→%v, Schnellstile %v→%v)", farbe,
				l.e.seite.farbeZu, ebenen, l.e.ebenen.zu, schnell, l.e.schnell.zu)
		}
	}
}

// Kritik 03.12. K-6: Auch „More options“ schaltet hinter der Übersicht nicht (Gegenprobe ohne Übersicht).
func TestMehrOptionenHinterUebersicht(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	l.e.s.Auswahl = 0
	l.e.s.SetzeWerkzeug(canvas.WerkzeugPfeil)
	l.setle()
	leertaste := func() {
		l.r.Queue(key.Event{Name: key.NameSpace, State: key.Press})
		l.setle()
		l.r.Queue(key.Event{Name: key.NameSpace, State: key.Release})
		l.setle()
	}
	l.fokusiere(&l.e.mehr.knopf)
	l.e.hilfeOffen = true
	l.setle()
	leertaste()
	if l.e.s.Seitenleiste().Mehr {
		t.Error("Kästchen hinter der Übersicht geschaltet")
	}
	l.e.hilfeOffen = false
	l.setle()
	l.fokusiere(&l.e.mehr.knopf)
	leertaste()
	if !l.e.s.Seitenleiste().Mehr {
		t.Error("Gegenprobe: Leertaste schaltet ohne Übersicht nicht")
	}
}

// F-1323 (Verify V-3): F2 im schmalen Fenster benennt die Ebene in der Überlagerung um, statt abzulehnen.
func TestUmbenennenSchmalUeberlagerung(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(700, 800))
	if l.e.s.Auswahl == 0 {
		t.Fatal("Vorbedingung: ein Objekt ist gewählt")
	}
	l.fokusiere(l.e)
	l.taste(key.NameF2, 0)
	if !l.e.seiteUeber || l.e.ebenen.umbenennen == 0 {
		t.Errorf("F2 schmal: Überlagerung %v, Umbenennung %d, Meldung %q", l.e.seiteUeber, l.e.ebenen.umbenennen, l.e.meldung.Text)
	}
}

// F-1323 (Verify V-4): Der Wechsel der Aufnahme schließt die Überlagerung.
func TestUeberlagerungWechselSchliesst(t *testing.T) {
	b := neuerLeistenLauf(t, image.Pt(700, 900), 2)
	b.klick(mittenPunkt(b.e.farbKnopfRahmen))
	b.setle()
	if !b.e.seiteUeber {
		t.Fatal("Vorbedingung: Überlagerung offen")
	}
	g, err := b.oeffnen(b.pfade[0])
	if err != nil {
		t.Fatal(err)
	}
	b.e.uebernimm(g)
	b.setle()
	if b.e.seiteUeber {
		t.Error("Wechsel lässt die Überlagerung stehen")
	}
}
