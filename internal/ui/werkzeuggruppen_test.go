// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"slices"
	"testing"
	"time"

	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// Werkzeugleiste mit Gruppen (ADR-0031 Nachträge 19 und 20, Karte #223).

// wlLauf ist ein Lauf mit eigenem Einstellungsordner: Die Leiste schreibt [toolbar] über merkeEinstellung, das
// soll keinen anderen Test erreichen.
func wlLauf(t *testing.T, fenster image.Point) *menueLauf {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	l := neuerMenueLauf(t, fenster)
	l.jetzt = time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	l.e.s.Auswahl = 0 // die Tests wählen Werkzeuge, nicht den Text
	l.setle()
	return l
}

// listenKlick klickt den Eintrag der offenen Liste mit dem Werkzeug w bzw. dem Text text.
func (l *menueLauf) listenKlick(t *testing.T, pruefe func(menueEintrag) bool) {
	t.Helper()
	for i, en := range l.e.menueEintraege() {
		if pruefe(en) {
			l.klick(mittenPunkt(l.e.menue.rahmen[i]))
			return
		}
	}
	t.Fatalf("Eintrag fehlt in %+v", l.e.menueEintraege())
}

// Jedes Werkzeug steht in genau einer Gruppe; die Gruppen mit Schlüssel sind die von settings.WerkzeugGruppen in
// derselben Reihenfolge; jedes Werkzeug hat Name, Symbol und Kürzel.
func TestWerkzeugGruppenDeckenAlleWerkzeuge(t *testing.T) {
	testEditor(t)
	gesehen := map[canvas.Werkzeug]int{}
	var schluessel []string
	for _, gr := range werkzeugGruppen {
		if gr.schluessel != "" {
			schluessel = append(schluessel, gr.schluessel)
			if len(gr.werkzeuge) < 2 {
				t.Errorf("Gruppe %s mit Überschrift, aber einem Werkzeug", gr.schluessel)
			}
		} else if len(gr.werkzeuge) != 1 {
			t.Errorf("Gruppe ohne Schlüssel mit %d Werkzeugen", len(gr.werkzeuge))
		}
		for _, w := range gr.werkzeuge {
			gesehen[w]++
		}
	}
	if !slices.Equal(schluessel, settings.WerkzeugGruppen[:]) {
		t.Errorf("Schlüssel %v, settings %v", schluessel, settings.WerkzeugGruppen)
	}
	for w := range canvas.Werkzeug(werkzeugAnzahl) {
		if gesehen[w] != 1 {
			t.Errorf("Werkzeug %d steht %d-mal in den Gruppen", w, gesehen[w])
		}
		if werkzeugText(w) == "" || werkzeugKuerzel(w) == "" {
			t.Errorf("Werkzeug %d: Name %q, Kürzel %q", w, werkzeugText(w), werkzeugKuerzel(w))
		}
		if w != canvas.WerkzeugAuswahl && werkzeugSymbol(w).Name == werkzeugSymbol(canvas.WerkzeugAuswahl).Name {
			t.Errorf("Werkzeug %d ohne eigenes Symbol", w)
		}
	}
	if werkzeugKuerzel(canvas.WerkzeugLinie) != "I" {
		t.Errorf("Linie: Kürzel %q", werkzeugKuerzel(canvas.WerkzeugLinie))
	}
}

// Nachtrag 19 Punkt 2: neun Knöpfe; ein Kürzel macht seine Variante zur gezeigten, ein Klick wählt danach sie.
func TestGruppenknopfZeigtLetzteVariante(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 800))
	if n := len(l.e.werkzeugKnoepfe()); n != 9 {
		t.Fatalf("%d Knöpfe", n)
	}
	l.taste("I", 0)
	if l.e.s.Werkzeug != canvas.WerkzeugLinie || l.e.werkzeugKnoepfe()[gruppeLinie].w != canvas.WerkzeugLinie {
		t.Fatalf("Kürzel I: Werkzeug %v, Knopf %v", l.e.s.Werkzeug, l.e.werkzeugKnoepfe()[gruppeLinie].w)
	}
	l.taste("V", 0)
	if k := l.e.werkzeugKnoepfe()[gruppeLinie]; k.w != canvas.WerkzeugLinie || k.text != "Line" {
		t.Errorf("nach Auswählen zeigt der Knopf %v %q", k.w, k.text)
	}
	l.klick(mittenPunkt(l.e.wl.knopfRahmen[gruppeLinie]))
	if l.e.s.Werkzeug != canvas.WerkzeugLinie {
		t.Errorf("Klick auf den Knopf: %v", l.e.s.Werkzeug)
	}
	// Das Menü Werkzeuge ändert die gezeigte Variante ebenso.
	l.e.s.SetzeWerkzeug(canvas.WerkzeugFreihand)
	l.setle()
	l.taste("V", 0)
	if l.e.werkzeugKnoepfe()[gruppeLinie].w != canvas.WerkzeugFreihand {
		t.Errorf("gemerkt %v", l.e.wl.gezeigt[gruppeLinie])
	}
}

// Rechtsklick öffnet die Varianten rechts neben dem Knopf (Symbol, Name, Kürzel); ein Eintrag wählt und wird gezeigt.
func TestRechtsklickOeffnetVarianten(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 800))
	k := l.e.wl.knopfRahmen[gruppeForm]
	l.rechtsklick(mittenPunkt(k))
	if !l.e.menue.offen || l.e.menue.welches != listeVarianten || l.e.wl.variante != gruppeForm {
		t.Fatalf("Rechtsklick: offen %v, Liste %d, Gruppe %d", l.e.menue.offen, l.e.menue.welches, l.e.wl.variante)
	}
	en := l.e.menueEintraege()
	if len(en) != 3 || en[0].werkzeug != canvas.WerkzeugKasten || en[1].werkzeug != canvas.WerkzeugEllipse ||
		menueKuerzel(en[1]) != "E" || en[2].werkzeug != canvas.WerkzeugVieleck || menueKuerzel(en[2]) != "G" { // ADR-0065

		t.Fatalf("Varianten %+v", en)
	}
	if r := l.e.menue.rahmen[0]; r.Min.X < k.Max.X || r.Min.Y < k.Min.Y-1 {
		t.Errorf("Liste %v nicht rechts neben dem Knopf %v", r, k)
	}
	if l.e.s.Werkzeug != canvas.WerkzeugAuswahl {
		t.Errorf("Rechtsklick wählt %v", l.e.s.Werkzeug)
	}
	l.listenKlick(t, func(en menueEintrag) bool { return en.werkzeug == canvas.WerkzeugEllipse })
	if l.e.menue.offen || l.e.s.Werkzeug != canvas.WerkzeugEllipse || l.e.werkzeugKnoepfe()[gruppeForm].w != canvas.WerkzeugEllipse {
		t.Errorf("Eintrag Ellipse: offen %v, Werkzeug %v", l.e.menue.offen, l.e.s.Werkzeug)
	}
	// Nummer und Stempel haben keine Varianten: kein Dreieck, keine Liste.
	l.rechtsklick(mittenPunkt(l.e.wl.knopfRahmen[gruppeNummer]))
	if l.e.menue.offen {
		t.Error("Rechtsklick auf die Nummer öffnet eine Liste")
	}
}

// Langer Druck (≈ 400 ms) öffnet die Varianten noch während des Drucks; das Loslassen wählt dann nichts. Ein kurzer Druck
// wählt die gezeigte Variante.
func TestLangerDruckOeffnetVarianten(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 800))
	p := mittenPunkt(l.e.wl.knopfRahmen[gruppeUnkenntlich])
	l.maus(pointer.Move, p, 0)
	l.setle()
	l.maus(pointer.Press, p, pointer.ButtonPrimary)
	l.setle()
	l.jetzt = l.jetzt.Add(variantenDruckZeit / 2)
	l.setle()
	if l.e.menue.offen {
		t.Fatal("Liste schon nach der halben Zeit offen")
	}
	l.jetzt = l.jetzt.Add(variantenDruckZeit)
	l.setle()
	if !l.e.menue.offen || l.e.menue.welches != listeVarianten || l.e.wl.variante != gruppeUnkenntlich {
		t.Fatalf("langer Druck: offen %v, Liste %d", l.e.menue.offen, l.e.menue.welches)
	}
	l.maus(pointer.Release, p, 0)
	l.setle()
	if l.e.s.Werkzeug != canvas.WerkzeugAuswahl || !l.e.menue.offen {
		t.Errorf("Loslassen nach langem Druck: Werkzeug %v, offen %v", l.e.s.Werkzeug, l.e.menue.offen)
	}
	en := l.e.menueEintraege()
	if len(en) != 3 || en[0].werkzeug != canvas.WerkzeugSchwaerzen {
		t.Errorf("Varianten %+v (Schwärzen zuerst)", en)
	}
	l.taste(key.NameEscape, 0)
	l.jetzt = l.jetzt.Add(time.Second)
	l.klick(p) // kurz: wählt Schwärzen, die Voreinstellung der Gruppe
	if l.e.menue.offen || l.e.s.Werkzeug != canvas.WerkzeugSchwaerzen {
		t.Errorf("kurzer Klick: offen %v, Werkzeug %v", l.e.menue.offen, l.e.s.Werkzeug)
	}
}

// Zuschneiden: unter einem Strich „Image size …“ (eine Liste mit dem, was das Menü Bild für die Skala bietet) und „Add
// margin“.
func TestZuschneidenVariantenMitHandlungen(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 800))
	l.rechtsklick(mittenPunkt(l.e.wl.knopfRahmen[gruppeZuschneiden]))
	en := l.e.menueEintraege()
	if len(en) != 4 || en[1].werkzeug != canvas.WerkzeugStauchen || en[2].hatWerkzeug || !en[2].gruppe ||
		en[3].akt != aktRandErweitern || en[2].tu == nil {
		t.Fatalf("Varianten des Zuschneidens %+v", en)
	}
	l.listenKlick(t, func(en menueEintrag) bool { return en.tu != nil })
	if !l.e.menue.offen || l.e.menue.welches != listeBildgroesse {
		t.Fatalf("Image size …: offen %v, Liste %d", l.e.menue.offen, l.e.menue.welches)
	}
	// ADR-0059 Nachtrag 6 Punkt 6: Original, die gängigen Größen, der Dialog.
	en = l.e.menueEintraege()
	if len(en) != 2+len(canvas.GaengigeGroessen) || en[0].akt != aktOriginalgroesse ||
		en[len(en)-1].akt != aktBildgroesse {
		t.Errorf("Bildgröße %+v", en)
	}
	l.listenKlick(t, func(en menueEintrag) bool { return en.text == "50%" })
	if l.e.s.D.Skala() != document.SkalaProzent(50) {
		t.Errorf("Skala nach „50%%“: %v", l.e.s.D.Skala())
	}
}

// Ausgeklappt (Nachtrag 19 Punkt 3): «/» schaltet und merkt es in settings.ini; die Leinwand rückt; Gruppen klappen
// einzeln zu und zeigen dann ihre Variante als Knopf; eine Zeile wählt ihr Werkzeug.
func TestWerkzeugnamenAusgeklappt(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 800))
	links := l.e.leinwandFlaeche(l.gtx()).Min.X
	l.klick(mittenPunkt(l.e.wl.umschalterRahmen))
	if !l.e.wl.namen {
		t.Fatal("«/» klappt nicht aus")
	}
	if w, _ := settings.Lade(); !w.Werkzeugleiste.Namen {
		t.Error("ausgeklappt nicht gemerkt")
	}
	if x := l.e.leinwandFlaeche(l.gtx()).Min.X; x != werkzeugeBreitDp || x <= links {
		t.Errorf("Leinwand beginnt bei %d (vorher %d)", x, links)
	}
	for w := range canvas.Werkzeug(werkzeugAnzahl) {
		if l.e.wl.zeileRahmen[w].Empty() {
			t.Errorf("Zeile für Werkzeug %d fehlt", w)
		}
	}
	l.klick(mittenPunkt(l.e.wl.zeileRahmen[canvas.WerkzeugSpotlight]))
	if l.e.s.Werkzeug != canvas.WerkzeugSpotlight {
		t.Errorf("Zeile Spotlight: %v", l.e.s.Werkzeug)
	}
	l.klick(mittenPunkt(l.e.wl.kopfRahmen[gruppeLupe]))
	if !l.e.wl.zu[gruppeLupe] {
		t.Fatal("Überschrift klappt nicht zu")
	}
	if w, _ := settings.Lade(); w.Werkzeugleiste.Offen[gruppeSchluessel(gruppeLupe)] {
		t.Error("zugeklappte Gruppe nicht gemerkt")
	}
	// Zugeklappt: nur die gezeigte Variante, als Knopf neben der Überschrift.
	if !l.e.wl.zeileRahmen[canvas.WerkzeugLupe].Empty() || l.e.wl.zeileRahmen[canvas.WerkzeugSpotlight].Empty() {
		t.Errorf("zugeklappt: Lupe %v, Spotlight %v", l.e.wl.zeileRahmen[canvas.WerkzeugLupe],
			l.e.wl.zeileRahmen[canvas.WerkzeugSpotlight])
	}
	l.taste("V", 0)
	l.klick(mittenPunkt(l.e.wl.zeileRahmen[canvas.WerkzeugSpotlight]))
	if l.e.s.Werkzeug != canvas.WerkzeugSpotlight || !l.e.wl.namen || !l.e.wl.zu[gruppeLupe] {
		t.Errorf("Knopf der zugeklappten Gruppe: %v", l.e.s.Werkzeug)
	}
	// Menü Ansicht → „Tool names“ klappt wieder ein.
	l.e.menueOeffne(menueAnsicht, false)
	l.setle()
	if en := l.e.menueEintraege()[l.index(aktWerkzeugnamen)]; !en.aktiv || en.text != "Tool names" {
		t.Errorf("Eintrag %+v", en)
	}
	l.klick(mittenPunkt(l.e.menue.rahmen[l.index(aktWerkzeugnamen)]))
	if l.e.wl.namen {
		t.Error("Menü Ansicht → Tool names klappt nicht ein")
	}
	// Ein neues Fenster liest den Stand.
	e := testEditor(t)
	e.werkzeugleisteLaden()
	if e.wl.namen || !e.wl.zu[gruppeLupe] || e.wl.zu[gruppeLinie] {
		t.Errorf("neues Fenster: Namen %v, zu %v", e.wl.namen, e.wl.zu)
	}
}

// Nachtrag 19 Punkt 6, Nachtrag 20 Punkt 6: In 480 × 320 schrumpfen die neun Knöpfe, alle liegen über dem Umschalter;
// ausgeklappt rollt die Leiste mit dem Rad.
func TestWerkzeugleisteNiedrigesFenster(t *testing.T) {
	l := wlLauf(t, image.Pt(480, 320))
	l.e.seiteZu = true
	l.setle()
	u := l.e.wl.umschalterRahmen
	for g, r := range l.e.wl.knopfRahmen {
		if r.Empty() || r.Max.Y > u.Min.Y || r.Dx() < werkzeugKnopfMinDp {
			t.Errorf("Knopf %d bei %v, Umschalter %v", g, r, u)
		}
	}
	if f := l.e.farbKnopfRahmen; f.Empty() || f.Max.Y > u.Min.Y {
		t.Errorf("Farbe %v, Umschalter %v", f, u)
	}
	// Mit neun Knöpfen, Farbe und Umschalter bleiben die Knöpfe ab 570 dp Fensterhöhe voll groß und bei 420 dp noch
	// mindestens 24 dp (vorher 17 Knöpfe: bei 420 dp rund 15 dp; Nachtrag 20 Punkt 6).
	for _, f := range []struct{ hoehe, mindest int }{{570, werkzeugKnopfDp}, {420, 24}} {
		h := wlLauf(t, image.Pt(800, f.hoehe))
		h.e.seiteZu = true
		h.setle()
		if r := h.e.wl.knopfRahmen[0]; r.Dx() < f.mindest {
			t.Errorf("bei %d dp: Knopf %v, mindestens %d", f.hoehe, r, f.mindest)
		}
	}
	l.klick(mittenPunkt(u))
	if !l.e.wl.namen || l.e.wl.rollMax <= 0 {
		t.Fatalf("ausgeklappt in 320 dp: Namen %v, rollMax %d", l.e.wl.namen, l.e.wl.rollMax)
	}
	vorher := l.e.wl.zeileRahmen[canvas.WerkzeugStauchen]
	l.radSchritte(image.Pt(40, 150), 10, 40)
	if l.e.wl.rollen <= 0 || l.e.wl.zeileRahmen[canvas.WerkzeugStauchen] == vorher {
		t.Errorf("Rad rollt die Leiste nicht: %d", l.e.wl.rollen)
	}
}

// Nachtrag 20 Punkt 5: Die Zeilen von [toolbar] im Reiter General schalten ihren Wert; gespeichert folgt die Leiste des
// Fensters sofort (wie die Leiste der letzten Aufnahmen), die gezeigten Varianten bleiben.
func TestTafelWerkzeugleiste(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 800))
	l.taste("I", 0)
	l.taste(",", key.ModShortcut)
	if !l.e.einst.offen {
		t.Fatal("Tafel nicht offen")
	}
	tf := &l.e.einst
	n := 0
	for z, zl := range tafelZeilen {
		if zl.abschnitt != "toolbar" {
			continue
		}
		n++
		if zl.reiter != reiterAllgemein || zeileTitel(z) == "" {
			t.Errorf("%s: Reiter %d, Titel %q", zl.schluessel, zl.reiter, zeileTitel(z))
		}
		vorher := tf.schalter(z)
		tf.schalte(z)
		if tf.schalter(z) == vorher {
			t.Errorf("%s schaltet nicht", zl.schluessel)
		}
	}
	if n != 1+len(settings.WerkzeugGruppen) {
		t.Errorf("%d Zeilen der Werkzeugleiste", n)
	}
	l.e.einstellungenSpeichern(l.gtx())
	if tf.offen {
		t.Fatalf("nicht gespeichert: %q", tf.fehler)
	}
	if !l.e.wl.namen || !l.e.wl.zu[gruppeLinie] || !l.e.wl.zu[gruppeZuschneiden] || l.e.wl.zu[gruppeNummer] {
		t.Errorf("Leiste folgt der Tafel nicht: Namen %v, zu %v", l.e.wl.namen, l.e.wl.zu)
	}
	if l.e.wl.gezeigt[gruppeLinie] != canvas.WerkzeugLinie {
		t.Errorf("gezeigte Variante verloren: %v", l.e.wl.gezeigt[gruppeLinie])
	}
}
