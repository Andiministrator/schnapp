// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Tests aus der Kritik zu Karte #428 (Fable, Befunde K-1 bis K-8; ADR-0031 Nachtrag 17 Punkt 13): Wähler steht nur mit
// Farbziel, Schatten-Einzelheiten in der Platzrechnung, Kästchen „teils“ über alle Träger, Esc im Wähler, Fokus an
// verschwundenen Knöpfen, Hinweis an ausgeschalteten Zeilen, Beschriftungen in ihrer Spalte.

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

// K1: Bei den Bildeffekten ohne gewähltes Farbziel steht kein Wähler da; ein von einem Werkzeug her offener Wähler
// (fk.auf) darf dann die Ebenen nicht einklappen.
func TestFarbkopfZustandStaleAufKlapptEbenenEin(t *testing.T) {
	for _, h := range []int{700, 800, 900} {
		var auto [2]bool
		for i, auf := range []bool{false, true} {
			l := neuerMenueLauf(t, image.Pt(1200, h))
			l.e.s.SetzeWerkzeug(canvas.WerkzeugAuswahl)
			l.e.s.Auswahl = 0
			l.e.seite.fk.auf = auf
			l.setle()
			if !l.e.seite.fw.flaeche.Empty() {
				t.Fatalf("Höhe %d auf=%v: Wähler steht ohne Farbziel da", h, auf)
			}
			auto[i] = l.e.ebenen.autoZu
		}
		t.Logf("Höhe %d: autoZu bei fk.auf=false %v, bei fk.auf=true %v", h, auto[0], auto[1])
		if auto[0] != auto[1] {
			t.Errorf("Höhe %d: unsichtbarer Wähler klappt die Ebenen ein (autoZu %v gegen %v)", h, auto[1], auto[0])
		}
	}
}

// K2: Die Einzelheiten des Schattens stehen im Abschnitt Farbe, zählen aber nicht zu farbBedarf.
func TestFarbkopfZustandSchattenEinzelheitenNichtImBedarf(t *testing.T) {
	gefunden := false
	for h := 520; h <= 900; h += 10 {
		var auto [2]bool
		var rollMax [2]int
		var liste [2]int
		for i, sa := range []bool{false, true} {
			l := neuerMenueLauf(t, image.Pt(1200, h))
			id, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(20, 20), document.Pt(120, 80)),
				Strich: document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 4},
				Ebene:  document.Ebene{Schatten: document.StandardSchatten(1)}})
			if err != nil {
				t.Fatal(err)
			}
			l.e.s.Auswahl = id
			l.e.seite.fk.auf = false
			l.e.seite.fk.schattenAuf = sa
			l.setle()
			l.setle()
			if sa && l.e.schattenL.scheibeRahmen.Empty() {
				t.Fatalf("Höhe %d: Einzelheiten stehen nicht da", h)
			}
			auto[i], rollMax[i], liste[i] = l.e.ebenen.autoZu, l.e.seite.roll.rollMax, l.e.ebenen.liste.Dy()
		}
		if !auto[0] && !auto[1] && rollMax[0] == 0 && rollMax[1] > 0 {
			gefunden = true
			t.Logf("Höhe %d: mit Einzelheiten rollt die Leiste (rollMax %d), Ebenen nicht eingeklappt; Liste %d gegen %d px",
				h, rollMax[1], liste[1], liste[0])
		}
	}
	if gefunden {
		t.Error("es gibt Fensterhöhen, in denen die aufgeklappten Schatten-Einzelheiten die Leiste zum Rollen bringen, statt dass die Ebenen einklappen")
	}
}

// K3: Mehrere gewählt, einer mit, einer ohne Schatten: vor #428 zeichnete das Kästchen „teils“ über
// Gemischt(EigSchatten); die neue Bedingung in zeichneFarbzeile fragt ZweiteFarbe(FeldSchatten).
func TestFarbkopfZustandGemischterSchattenKaestchen(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	var ids []int
	for i, sch := range []document.Schatten{document.StandardSchatten(1), {}} {
		id, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(float64(2+12*i), 2), document.Pt(float64(10+12*i), 10)),
			Strich: document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 1}, Ebene: document.Ebene{Schatten: sch}})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	l.e.s.SetzeWerkzeug(canvas.WerkzeugAuswahl)
	l.e.s.Auswahl = ids[0]
	if !l.e.s.SchalteGewaehlt(ids[1]) {
		t.Fatal("SchalteGewaehlt")
	}
	l.setle()
	k := &l.e.seite
	i := zeileVon(k, canvas.FeldSchatten)
	if i < 0 || l.e.s.AnzahlGewaehlt() != 2 {
		t.Fatalf("Zeile %d, gewählt %d", i, l.e.s.AnzahlGewaehlt())
	}
	z := k.fk.zeilen[i]
	teils, soll := z.Teils, l.e.s.Gemischt(canvas.EigSchatten)
	if !soll || teils != soll {
		t.Errorf("Kästchen Schatten zeigt teils=%v, die Auswahl ist gemischt=%v", teils, soll)
	}
}

// K4: Drei gewählt, zwei mit verschiedener Füllung, einer ohne: das Kästchen müsste „teils“ zeigen.
func TestFarbkopfZustandGemischteFuellungDrei(t *testing.T) {
	// ids: [0] keine, [1] blau, [2] rot; jede Reihenfolge des Wählens (die zuerst gewählte ist Hauptauswahl).
	for _, r := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
		l := neuerMenueLauf(t, image.Pt(1200, 1000))
		var ids []int
		for i, fl := range []color.NRGBA{{}, {B: 200, A: 255}, {R: 200, A: 255}} {
			id, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(float64(2+12*i), 2), document.Pt(float64(10+12*i), 10)),
				Fuellung: fl, Strich: document.Strich{Farbe: color.NRGBA{G: 200, A: 255}, Breite: 1}})
			if err != nil {
				t.Fatal(err)
			}
			ids = append(ids, id)
		}
		l.e.s.SetzeWerkzeug(canvas.WerkzeugAuswahl)
		l.e.s.Auswahl = ids[r[0]]
		if !l.e.s.SchalteGewaehlt(ids[r[1]]) || !l.e.s.SchalteGewaehlt(ids[r[2]]) {
			t.Fatal("SchalteGewaehlt")
		}
		l.setle()
		k := &l.e.seite
		i := zeileVon(k, canvas.FeldFuellung)
		if i < 0 || l.e.s.AnzahlGewaehlt() != 3 {
			t.Fatalf("Zeile %d, gewählt %d", i, l.e.s.AnzahlGewaehlt())
		}
		if !k.fk.zeilen[i].Teils {
			t.Errorf("Reihenfolge %v: eine von drei Füllungen ist aus, das Kästchen zeigt nicht „teils“", r)
		}
		// Rand: alle drei grün, also nicht teils.
		if j := zeileVon(k, canvas.FeldVordergrund); j < 0 || k.fk.zeilen[j].Teils {
			t.Errorf("Reihenfolge %v: Rand teils, obwohl alle einen haben", r)
		}
	}
}

// K5: Bildeffekte ohne Farbziel, fk.auf steht noch von einem Werkzeug: Esc am Kästchen müsste den Fokus an die
// Leinwand geben (es ist kein Wähler zu sehen), klappt aber erst den unsichtbaren Wähler zu.
func TestFarbkopfZustandEscBeiUnsichtbaremWaehler(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1600))
	l.e.s.SetzeWerkzeug(canvas.WerkzeugAuswahl)
	l.e.s.Auswahl = 0
	l.setle()
	k := &l.e.seite
	if !k.fk.auf || !k.fw.flaeche.Empty() {
		t.Fatalf("Vorbedingung: auf %v, Fläche %v", k.fk.auf, k.fw.flaeche)
	}
	l.fokusiere(&k.fk.haken[0])
	l.setle()
	l.taste(key.NameEscape, 0)
	l.setle()
	if !l.fokus(l.e) {
		t.Errorf("ein Esc gab den Fokus nicht an die Leinwand (Fokus am Kästchen: %v, auf jetzt %v)", l.fokus(&k.fk.haken[0]), k.fk.auf)
	}
}

// K6: Esc mit Fokus im offenen Wähler (Pipette): ADR Punkt 4 „Esc mit Fokus im Abschnitt klappt ihn zu“.
func TestFarbkopfZustandEscImWaehler(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	k := &l.e.seite
	if !k.fk.auf || k.fw.pipRahmen.Empty() {
		t.Fatal("Vorbedingung: Wähler offen")
	}
	l.fokusiere(&k.fw.pipette)
	l.setle()
	vorher := l.e.s.Auswahl
	l.taste(key.NameEscape, 0)
	l.setle()
	t.Logf("nach Esc an der Pipette: auf %v, Auswahl %d (vorher %d), Fokus Leinwand %v", k.fk.auf, l.e.s.Auswahl, vorher, l.fokus(l.e))
	if k.fk.auf {
		t.Errorf("Esc mit Fokus im Wähler klappte ihn nicht zu (Auswahl vorher %d, jetzt %d)", vorher, l.e.s.Auswahl)
	}
}

// K7: Fokus auf „▸“, dann fällt der Schatten weg (Rückgängig): der Knopf ist nicht mehr angemeldet.
func TestFarbkopfZustandFokusAufVerschwundenemMehr(t *testing.T) {
	l, _ := schattenLauf(t)
	k := &l.e.seite
	k.fk.auf = false
	l.klick(mitte(hakenRahmen(k, canvas.FeldSchatten)))
	l.setle()
	if k.fk.mehrRahmen.Empty() {
		t.Fatal("▸ fehlt")
	}
	l.fokusiere(&k.fk.mehr)
	l.setle()
	if !l.fokus(&k.fk.mehr) {
		t.Fatal("Fokus nicht an ▸")
	}
	l.taste("Z", key.ModShortcut)
	l.setle()
	l.setle()
	if l.e.s.Schatten().An {
		t.Fatal("Strg+Z nahm den Schatten nicht zurück (Taste kam nicht an)")
	}
	t.Logf("nach Rückgängig: ▸ %v, Fokus an ▸ %v, an Leinwand %v", k.fk.mehrRahmen, l.fokus(&k.fk.mehr), l.fokus(l.e))
	if !l.fokus(l.e) && !l.fokus(&k.fk.haken[zeileVon(k, canvas.FeldSchatten)]) {
		t.Error("der Fokus liegt nach dem Verschwinden von ▸ weder an der Leinwand noch an einem sichtbaren Knopf")
	}
}

// K8: Passen die deutschen Texte in ihre Spalten?
func TestFarbkopfZustandTextBreiten(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	gtx := l.gtx()
	spalte := gtx.Dp(88) - gtx.Dp(4)
	for _, s := range []string{"Rahmen", "Border width", "Weichheit", "Abstand", "Richtung", "Radius"} {
		b := l.e.feldTextBreite(gtx, s, 13)
		t.Logf("%q: %d px, Spalte %d", s, b, spalte)
		if b > spalte {
			t.Errorf("%q (%d px) passt nicht in die Spalte der Beschriftungen (%d px)", s, b, spalte)
		}
	}
	// Platz für den Namen einer Zeile: aus zeichneFarbkopf/zeichneFarbzeile.
	k := &l.e.seite
	zr := k.fk.zeilRahmen[0]
	platz := zr.Dx() - gtx.Dp(28) - gtx.Dp(8)
	for _, s := range []string{"Abdunklung", "Schatten", "Füllung", "Zeichen", "Rahmen", "Outline", "Dimming"} {
		b := l.e.feldTextBreite(gtx, s, 12) + gtx.Dp(4)
		t.Logf("Zeile %q: %d px, Platz %d", s, b, platz)
		if b > platz {
			t.Errorf("Name %q (%d px) passt nicht in die Zeile (%d px)", s, b, platz)
		}
	}
}

// K9: Klick auf die Zeile eines ausgeschalteten Bildeffekts: der Hinweis verspricht den Farbwähler, es geschieht nichts.
func TestFarbkopfZustandZeileAusOhneWirkung(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1600))
	l.e.s.SetzeWerkzeug(canvas.WerkzeugAuswahl)
	l.e.s.Auswahl = 0
	l.e.seite.fk.auf = false
	l.setle()
	k := &l.e.seite
	l.klick(mitte(zeileRahmen(k, canvas.FeldRahmen)))
	l.setle()
	t.Logf("Klick auf Zeile Border (aus): auf %v, Hinweis %q, Meldung %q", k.fk.auf, k.fk.hinweis, l.e.meldung.Text)
	if k.fk.auf || k.fk.hinweis != "Border is off: tick the box to turn it on" {
		t.Errorf("Zeile eines ausgeschalteten Effekts: auf %v, Hinweis %q", k.fk.auf, k.fk.hinweis)
	}
}

// K11: Fokus (per Tab) an der Zeile Schatten eines Kastens, dann Werkzeugtaste A (Pfeil: eine Zeile weniger) — die
// Zeile mit dieser Stelle ist nicht mehr angemeldet. Kommen danach noch Tasten an?
func TestFarbkopfZustandFokusZeileNachWerkzeugtaste(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	l.e.s.Auswahl = 0
	l.e.s.SetzeWerkzeug(canvas.WerkzeugKasten)
	l.e.seite.fk.auf = false
	l.setle()
	k := &l.e.seite
	if len(k.fk.zeilen) != 3 {
		t.Fatalf("Kasten: %d Zeilen", len(k.fk.zeilen))
	}
	l.fokusiere(&k.fk.zeile[2])
	l.setle()
	// Textmarker: zwei Zeilen, die dritte verschwindet (der Pfeil hat seit dem Rand drei, ADR-0021 Nachtrag 31).
	l.taste("H", 0)
	l.setle()
	l.setle()
	if l.e.s.Werkzeug != canvas.WerkzeugTextmarker {
		t.Fatalf("Taste H wechselte nicht zum Textmarker (Werkzeug %v)", l.e.s.Werkzeug)
	}
	t.Logf("nach H: %d Zeilen, Fokus an Zeile[2] %v, an Leinwand %v", len(k.fk.zeilen), l.fokus(&k.fk.zeile[2]), l.fokus(l.e))
	l.taste("E", 0) // Ellipse
	l.setle()
	t.Logf("nach E: Werkzeug %v (Ellipse wäre %v)", l.e.s.Werkzeug, canvas.WerkzeugEllipse)
	if !l.fokus(l.e) {
		t.Errorf("Fokus nach dem Verschwinden der Zeile nicht an der Leinwand; Taste E danach: Werkzeug %v", l.e.s.Werkzeug)
	}
}

// schattenEinzelDp ist die gezeichnete Höhe der Einzelheiten (Ebenen und Bildeffekte), bei PxPerDp 1.
func TestFarbkopfZustandSchattenEinzelHoehe(t *testing.T) {
	l, _ := schattenLauf(t)
	k := &l.e.seite
	k.fk.auf, k.fk.schattenAuf = false, true
	l.klick(mitte(hakenRahmen(k, canvas.FeldSchatten)))
	l.setle()
	sl := &l.e.schattenL
	if sl.scheibeRahmen.Empty() || sl.weich.Empty() {
		t.Fatal("Einzelheiten fehlen")
	}
	// von der Scheibe bis unter den Regler Weichheit (Stufenknöpfe 26 hoch) plus Abstand 6 und 4
	h := sl.stufeRahmen[1][0].Max.Y + 6 + 4 - sl.scheibeRahmen.Min.Y
	if h != schattenEinzelDp {
		t.Errorf("Einzelheiten %d dp hoch, schattenEinzelDp = %d", h, schattenEinzelDp)
	}
}

// K12: Enter und Leertaste an Zeile und Kästchen wirken wie genau ein Klick (Punkt 7).
func TestFarbkopfZustandEnterLeertasteWieKlick(t *testing.T) {
	for _, name := range []key.Name{key.NameReturn, key.NameSpace} {
		l := neuerMenueLauf(t, image.Pt(1200, 1000))
		// Gio löst die Leertaste an einem Knopf beim Loslassen aus: Drücken und Loslassen senden.
		taste := name
		l2 := l
		_ = l2
		drueck := func(n key.Name) {
			l.r.Queue(key.Event{Name: n, State: key.Press})
			l.setle()
			l.r.Queue(key.Event{Name: n, State: key.Release})
			l.setle()
		}
		id, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(2, 2), document.Pt(30, 20)),
			Fuellung: color.NRGBA{B: 200, A: 255}, Strich: document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 2}})
		if err != nil {
			t.Fatal(err)
		}
		l.e.s.Auswahl = id
		k := &l.e.seite
		k.fk.auf = false
		l.setle()
		i := zeileVon(k, canvas.FeldFuellung)
		l.fokusiere(&k.fk.zeile[i])
		l.setle()
		drueck(taste)
		l.setle()
		l.setle()
		t.Logf("%q an der Zeile Füllung: auf %v, Feld %v", taste, k.fk.auf, l.e.s.AktivesFeld())
		if !k.fk.auf || l.e.s.AktivesFeld() != canvas.FeldFuellung {
			t.Errorf("%q an der Zeile: auf %v, Feld %v", taste, k.fk.auf, l.e.s.AktivesFeld())
		}
		l.fokusiere(&k.fk.haken[i])
		l.setle()
		drueck(taste)
		l.setle()
		l.setle()
		o, _ := l.e.s.D.Objekt(id)
		t.Logf("%q am Kästchen Füllung: Füllung %v", taste, o.(document.Kasten).Fuellung)
		if o.(document.Kasten).Fuellung.A != 0 {
			t.Errorf("%q am Kästchen schaltete die Füllung nicht aus: %v", taste, o.(document.Kasten).Fuellung)
		}
		// „▸“ per Taste
		l.fokusiere(&k.fk.haken[zeileVon(k, canvas.FeldSchatten)])
		l.setle()
		drueck(taste)
		l.setle()
		l.setle()
		if !l.e.s.Schatten().An || k.fk.mehrRahmen.Empty() {
			t.Fatalf("%q am Kästchen Schatten: an %v, ▸ %v", taste, l.e.s.Schatten().An, k.fk.mehrRahmen)
		}
		l.fokusiere(&k.fk.mehr)
		l.setle()
		drueck(taste)
		l.setle()
		l.setle()
		if !k.fk.schattenAuf || l.e.schattenL.scheibeRahmen.Empty() {
			t.Errorf("%q an ▸: schattenAuf %v, Scheibe %v", taste, k.fk.schattenAuf, l.e.schattenL.scheibeRahmen)
		}
	}
}

// K13: Fokusfahrt mit Tab: Kästchen, Zeile je Zeile, dann ⇄, „▸“, dann (offen) die Einzelheiten und der Wähler.
func TestFarbkopfZustandTabReihenfolge(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1400))
	id, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(2, 2), document.Pt(30, 20)),
		Fuellung: color.NRGBA{B: 200, A: 255}, Strich: document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 2},
		Ebene: document.Ebene{Schatten: document.StandardSchatten(1)}})
	if err != nil {
		t.Fatal(err)
	}
	l.e.s.Auswahl = id
	k := &l.e.seite
	k.fk.schattenAuf = true
	l.setle()
	l.fokusiere(&k.fk.haken[0])
	l.setle()
	soll := []struct {
		name string
		tag  any
	}{
		{"Zeile Rand", &k.fk.zeile[0]}, {"Kästchen Füllung", &k.fk.haken[1]}, {"Zeile Füllung", &k.fk.zeile[1]},
		{"Kästchen Schatten", &k.fk.haken[2]}, {"Zeile Schatten", &k.fk.zeile[2]}, {"⇄", &k.fk.tausch}, {"▸", &k.fk.mehr},
		{"Scheibe", &l.e.schattenL.scheibe},
	}
	for _, s := range soll {
		l.tabTaste(0)
		l.setle()
		if !l.fokus(s.tag) {
			t.Errorf("Tab: Fokus nicht an %s", s.name)
			return
		}
	}
	// weiter bis zur Pipette: wie viele Tabs?
	n := 0
	for ; n < 12 && !l.fokus(&k.fw.pipette); n++ {
		l.tabTaste(0)
		l.setle()
	}
	t.Logf("von der Scheibe bis zur Pipette: %d Tabs (Fokus an Pipette %v)", n, l.fokus(&k.fw.pipette))
}
