// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Kopf des Abschnitts Farbe (ADR-0031 Nachtrag 17, Karte #428; vorher Reiter, Nachtrag 13, und „Keine“ in den
// Farbfeldern, ADR-0021 Nachtrag 23): je Farbziel eine Zeile mit Kästchen, Name und Farbfeld; ein Klick auf eine Zeile
// wählt das Ziel und klappt den Wähler auf, das Kästchen schaltet zwischen der Farbe und „keine“.

import (
	"image"
	"image/color"
	"slices"
	"testing"

	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

// zeileVon liefert die Stelle der Zeile mit dem Feld f im Kopf (-1: keine).
func zeileVon(k *seitenKnoepfe, f canvas.Farbfeld) int {
	return slices.IndexFunc(k.fk.zeilen, func(z canvas.FarbZeile) bool { return z.Feld == f })
}

// zeileRahmen ist die Klickfläche der Zeile mit dem Feld f (leer: keine).
func zeileRahmen(k *seitenKnoepfe, f canvas.Farbfeld) image.Rectangle {
	if i := zeileVon(k, f); i >= 0 {
		return k.fk.zeilRahmen[i]
	}
	return image.Rectangle{}
}

// hakenRahmen ist das Kästchen der Zeile mit dem Feld f (leer: keins).
func hakenRahmen(k *seitenKnoepfe, f canvas.Farbfeld) image.Rectangle {
	if i := zeileVon(k, f); i >= 0 {
		return k.fk.hakRahmen[i]
	}
	return image.Rectangle{}
}

// namen sind die Namen der gezeigten Zeilen.
func namen(k *seitenKnoepfe) []canvas.FarbzielName {
	var n []canvas.FarbzielName
	for _, z := range k.fk.zeilen {
		n = append(n, z.Name)
	}
	return n
}

func TestFarbkopfZeilenNachWerkzeug(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	k := &l.e.seite
	// Vorrichtung: ein Text ist gewählt — Schrift, Füllung, Schatten, dazwischen ⇄.
	if n := namen(k); !slices.Equal(n, []canvas.FarbzielName{canvas.ZielSchrift, canvas.ZielFuellung, canvas.ZielSchatten}) {
		t.Fatalf("Text: Zeilen %v", n)
	}
	if k.fk.tauschRahmen.Empty() || k.fk.vorschau.Empty() {
		t.Errorf("Text: ⇄ %v, Vorschau %v", k.fk.tauschRahmen, k.fk.vorschau)
	}
	if !hakenRahmen(k, canvas.FeldVordergrund).Empty() || hakenRahmen(k, canvas.FeldFuellung).Empty() {
		t.Errorf("Text: Kästchen der Schrift %v (Soll keins), der Füllung %v", hakenRahmen(k, canvas.FeldVordergrund),
			hakenRahmen(k, canvas.FeldFuellung))
	}
	// Die Zeilen stehen rechts der Vorschau und des ⇄, untereinander, ohne sich zu überlappen.
	for i := 1; i < len(k.fk.zeilen); i++ {
		if k.fk.zeilRahmen[i].Min.Y < k.fk.zeilRahmen[i-1].Max.Y || k.fk.zeilRahmen[i].Min.X <= k.fk.tauschRahmen.Max.X {
			t.Errorf("Zeile %d bei %v, davor %v", i, k.fk.zeilRahmen[i], k.fk.zeilRahmen[i-1])
		}
	}
	// Pfeil ohne Auswahl: nur Füllung (der Pfeil selbst) und Schatten, kein ⇄.
	l.e.s.Auswahl = 0
	l.e.s.SetzeWerkzeug(canvas.WerkzeugPfeil)
	l.setle()
	if n := namen(k); !slices.Equal(n, []canvas.FarbzielName{canvas.ZielFuellung, canvas.ZielSchatten}) {
		t.Errorf("Pfeil: Zeilen %v", n)
	}
	if !k.fk.tauschRahmen.Empty() {
		t.Errorf("Pfeil: ⇄ bei %v", k.fk.tauschRahmen)
	}
}

// Punkt 3: Das Kästchen der Füllung schaltet das Schild an (ohne gemerkte Deckkraft deckend, Punkt 10 b) und wieder
// aus; das Ziel des Wählers und die Schrift bleiben.
func TestFarbkopfKaestchenFuellung(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	k := &l.e.seite
	schrift := l.text().Farbe
	l.klick(mittenPunkt(zeileRahmen(k, canvas.FeldVordergrund)))
	l.setle()
	if z := k.fk.zeilen[zeileVon(k, canvas.FeldFuellung)]; z.An || l.text().Hintergrund.A != 0 {
		t.Fatal("Vorbedingung: der Testtext hat kein Schild")
	}
	l.klick(mittenPunkt(hakenRahmen(k, canvas.FeldFuellung)))
	if tx := l.text(); tx.Hintergrund.A != 255 || tx.Farbe != schrift {
		t.Errorf("an: Schild %v, Schrift %v (vorher %v)", tx.Hintergrund, tx.Farbe, schrift)
	}
	l.setle()
	if z := k.fk.zeilen[zeileVon(k, canvas.FeldFuellung)]; !z.An {
		t.Error("Kästchen der Füllung zeigt aus")
	}
	l.klick(mittenPunkt(hakenRahmen(k, canvas.FeldFuellung)))
	if tx := l.text(); tx.Hintergrund.A != 0 || tx.Farbe != schrift {
		t.Errorf("aus: Schild %v, Schrift %v", tx.Hintergrund, tx.Farbe)
	}
	if l.e.s.AktivesFeld() != canvas.FeldVordergrund {
		t.Errorf("nach dem Kästchen: Feld %v, Soll Schrift", l.e.s.AktivesFeld())
	}
}

// Punkt 1 und 3: Die Zeile Schatten gibt es auch bei ausgeschaltetem Schatten; das Kästchen schaltet ihn, erst danach
// wählt ein Klick auf die Zeile den Schatten zum Ziel, und die Farbwahl färbt ihn, nicht den Rand.
func TestFarbkopfZeileSchatten(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	id, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(2, 2), document.Pt(30, 20)),
		Strich: document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 2}})
	if err != nil {
		t.Fatal(err)
	}
	l.e.s.Auswahl = id
	l.setle()
	k := &l.e.seite
	if zeileVon(k, canvas.FeldSchatten) < 0 {
		t.Fatal("Zeile Schatten fehlt")
	}
	l.klick(mittenPunkt(zeileRahmen(k, canvas.FeldSchatten)))
	if l.e.s.AktivesFeld() == canvas.FeldSchatten {
		t.Fatal("ausgeschalteter Schatten wurde Ziel")
	}
	l.klick(mittenPunkt(hakenRahmen(k, canvas.FeldSchatten)))
	if !l.e.s.Schatten().An {
		t.Fatal("Kästchen schaltete den Schatten nicht an")
	}
	l.setle()
	l.klick(mittenPunkt(zeileRahmen(k, canvas.FeldSchatten)))
	if l.e.s.AktivesFeld() != canvas.FeldSchatten {
		t.Fatalf("Feld %v, Soll Schatten", l.e.s.AktivesFeld())
	}
	gruen := color.NRGBA{G: 180, A: 90}
	l.e.s.SetzeFarbe(gruen)
	o, _ := l.e.s.D.Objekt(id)
	if o.Ebenenwerte().Schatten.Farbe != gruen || o.(document.Kasten).Strich.Farbe == gruen {
		t.Errorf("Schatten %v, Rand %v", o.Ebenenwerte().Schatten.Farbe, o.(document.Kasten).Strich.Farbe)
	}
	l.setle()
	l.klick(mittenPunkt(zeileRahmen(k, canvas.FeldVordergrund)))
	if l.e.s.AktivesFeld() != canvas.FeldVordergrund {
		t.Errorf("nach Zeile Rand: Feld %v", l.e.s.AktivesFeld())
	}
}

// Punkt 2: Namen nach der Regel „Rand = Umrandung, Füllung = Fläche innen“.
func TestFarbReiterName(t *testing.T) {
	for _, f := range []struct {
		feld canvas.Farbfeld
		w    canvas.Werkzeug
		art  bool
		soll string
	}{
		{canvas.FeldVordergrund, canvas.WerkzeugAuswahl, false, "Color"},
		{canvas.FeldFuellung, canvas.WerkzeugAuswahl, false, "Fill"},
		{canvas.FeldSchatten, canvas.WerkzeugAuswahl, false, "Shadow"},
		{canvas.FeldVordergrund, canvas.WerkzeugPfeil, true, "Fill"},
		{canvas.FeldVordergrund, canvas.WerkzeugKasten, true, "Outline"},
		{canvas.FeldVordergrund, canvas.WerkzeugText, true, "Text"},
		{canvas.FeldFuellung, canvas.WerkzeugSpotlight, true, "Dimming"},
		{canvas.FeldVordergrund, canvas.WerkzeugStempel, true, "Symbol"},
	} {
		if got := farbzielNameFuer(f.feld, f.w, f.art); got != f.soll {
			t.Errorf("%v bei %v: %q, Soll %q", f.feld, f.w, got, f.soll)
		}
	}
}

// Unter der Werkzeugleiste: Ohne Füllung sind Füllfeld und ⇄ nicht angemeldet — der Zeiger darüber zeigt keinen
// Hinweis und trifft keinen Knopf.
func TestFarbpaarLinksOhneFuellungNichtAngemeldet(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	_, farbe := werkzeugRahmen(l.gtx(), l.e.werkzeugKnoepfe())
	_, fuel, tausch := farbpaarRahmen(farbe)
	l.maus(pointer.Move, mittenPunkt(fuel), 0)
	l.setle()
	if !l.e.knoepfe.fuellung.Hovered() {
		t.Fatal("Vorbedingung: mit Füllung ist das Füllfeld unter dem Zeiger")
	}
	l.e.s.Auswahl = 0
	l.e.s.SetzeWerkzeug(canvas.WerkzeugPfeil)
	l.setle()
	for _, p := range []image.Point{mittenPunkt(fuel), mittenPunkt(tausch)} {
		l.maus(pointer.Move, p, 0)
		l.setle()
		if l.e.knoepfe.fuellung.Hovered() || l.e.knoepfe.tausch.Hovered() {
			t.Errorf("Pfeil: Zeiger bei %v trifft Füllung %v / Tauschen %v", p, l.e.knoepfe.fuellung.Hovered(),
				l.e.knoepfe.tausch.Hovered())
		}
	}
}

// Punkt 4: Beim Start ist der Wähler zu; ein Klick auf eine Zeile wählt das Ziel und klappt ihn auf, ein zweiter Klick
// auf dieselbe Zeile klappt ihn zu, ein Klick auf eine andere wechselt nur das Ziel; Esc an der Zeile klappt zu.
func TestFarbkopfStartZuUndAufklappen(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	k := &l.e.seite
	k.fk.auf = false // Start wie im Fenster (neuerMenueLauf klappt ihn für die Wähler-Tests auf)
	l.setle()
	if !k.fw.flaeche.Empty() || !k.fw.hex.rahmen.Empty() {
		t.Fatalf("zugeklappt: Fläche %v, Hex %v", k.fw.flaeche, k.fw.hex.rahmen)
	}
	l.klick(mittenPunkt(zeileRahmen(k, canvas.FeldVordergrund)))
	l.setle()
	if !k.fk.auf || k.fw.flaeche.Empty() || l.e.s.AktivesFeld() != canvas.FeldVordergrund {
		t.Fatalf("nach Klick: auf %v, Fläche %v, Feld %v", k.fk.auf, k.fw.flaeche, l.e.s.AktivesFeld())
	}
	l.klick(mittenPunkt(zeileRahmen(k, canvas.FeldFuellung)))
	l.setle()
	if !k.fk.auf || l.e.s.AktivesFeld() != canvas.FeldFuellung {
		t.Errorf("andere Zeile: auf %v, Feld %v", k.fk.auf, l.e.s.AktivesFeld())
	}
	l.klick(mittenPunkt(zeileRahmen(k, canvas.FeldFuellung)))
	l.setle()
	if k.fk.auf || !k.fw.flaeche.Empty() {
		t.Errorf("zweiter Klick: auf %v, Fläche %v", k.fk.auf, k.fw.flaeche)
	}
	l.klick(mittenPunkt(zeileRahmen(k, canvas.FeldFuellung)))
	l.setle()
	i := zeileVon(k, canvas.FeldFuellung)
	l.fokusiere(&k.fk.zeile[i])
	l.taste(key.NameEscape, 0)
	l.setle()
	if k.fk.auf {
		t.Error("Esc an der Zeile klappte den Wähler nicht zu")
	}
	if !l.fokus(&k.fk.zeile[i]) {
		t.Error("Esc bei offenem Wähler nahm der Zeile den Fokus")
	}
	l.taste(key.NameEscape, 0)
	l.setle()
	if !l.fokus(l.e) {
		t.Error("Esc bei zugeklapptem Wähler gab den Fokus nicht an die Leinwand")
	}
}

// ADR-0053 Nachtrag 4 Punkt 3 (F-1110 c), seit Nachtrag 17 über das Kästchen: Der Rand eines Spotlights lässt sich
// ausschalten; die Abdunklung bleibt, das Ziel des Wählers auch. Ein Spotlight hat keine Zeile Schatten.
func TestFarbkopfSpotlightRandAus(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	id, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(2, 2), document.Pt(30, 20)), Aussen: true,
		Fuellung: canvas.SpotlightDunkel, Strich: document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 2}})
	if err != nil {
		t.Fatal(err)
	}
	l.e.s.Auswahl = id
	l.setle()
	k := &l.e.seite
	if n := namen(k); !slices.Equal(n, []canvas.FarbzielName{canvas.ZielRand, canvas.ZielAbdunklung}) {
		t.Fatalf("Spotlight: Zeilen %v", n)
	}
	l.klick(mittenPunkt(zeileRahmen(k, canvas.FeldVordergrund)))
	l.setle()
	l.klick(mittenPunkt(hakenRahmen(k, canvas.FeldVordergrund)))
	o, _ := l.e.s.D.Objekt(id)
	if sp := o.(document.Kasten); sp.Strich.Farbe.A != 0 || sp.Fuellung != canvas.SpotlightDunkel {
		t.Errorf("nach dem Kästchen: Rand %v, Füllung %v", sp.Strich.Farbe, sp.Fuellung)
	}
	if l.e.s.AktivesFeld() != canvas.FeldVordergrund {
		t.Errorf("nach dem Kästchen: Feld %v, Soll Rand", l.e.s.AktivesFeld())
	}
}

// Punkt 10 c: Ist die Füllung eines Rechtecks das letzte Sichtbare, ist ihr Kästchen gesperrt: ein Klick tut nichts,
// der Hinweis sagt, warum.
func TestFarbkopfKaestchenGesperrt(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	id, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(2, 2), document.Pt(30, 20)),
		Fuellung: color.NRGBA{B: 200, A: 255}, Strich: document.Strich{Breite: 2}})
	if err != nil {
		t.Fatal(err)
	}
	l.e.s.Auswahl = id
	l.setle()
	k := &l.e.seite
	r := hakenRahmen(k, canvas.FeldFuellung)
	l.maus(pointer.Move, mittenPunkt(r), 0)
	l.setle()
	if k.fk.hinweis != "Outline and fill cannot both be off." {
		t.Errorf("Hinweis %q", k.fk.hinweis)
	}
	l.klick(mittenPunkt(r))
	if o, _ := l.e.s.D.Objekt(id); o.(document.Kasten).Fuellung.A == 0 {
		t.Error("gesperrtes Kästchen schaltete die Füllung aus")
	}
}

// ADR-0053 Nachtrag 4 Punkt 2 (Kritik K-1): Das Kontextmenü eines Spotlights mit verborgenem hellem Bereich trägt nach
// den Einträgen des Objekts auch die des Bilds (Einfügen, Export, Einpassen, „Ganzes Bild“); ein sichtbares nicht.
func TestKontextVerborgenesSpotlightMitBild(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	g := l.e.s.D.Groesse()
	if err := l.e.s.D.SetzeZuschnitt(image.Rect(0, 0, g.X/2, g.Y)); err != nil {
		t.Fatal(err)
	}
	r := document.R(document.Pt(float64(g.X)*0.7, 2), document.Pt(float64(g.X)*0.9, float64(g.Y)-2))
	id, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: r, Aussen: true, Fuellung: canvas.SpotlightDunkel})
	if err != nil {
		t.Fatal(err)
	}
	l.e.s.Auswahl = id
	l.e.kontext.objekt = true
	akt := func() []aktion {
		var a []aktion
		for _, en := range l.e.kontextEintraege() {
			a = append(a, en.akt)
		}
		return a
	}
	got := akt()
	for _, a := range []aktion{aktLoeschen, aktBildKopieren, aktEinfuegen, aktExport, aktEinpassen, aktGanzesBild} {
		if !slices.Contains(got, a) {
			t.Errorf("Eintrag %v fehlt: %v", a, got)
		}
	}
	if slices.Index(got, aktEinfuegen) < slices.Index(got, aktLoeschen) {
		t.Errorf("Bild-Einträge vor denen des Objekts: %v", got)
	}
	if n := len(l.e.kontextEintraege()); n > len(l.e.menue.eintraege) {
		t.Errorf("%d Einträge, %d Plätze", n, len(l.e.menue.eintraege))
	}
	sp := r
	sp.Min.X, sp.Max.X = 2, float64(g.X)/4 // jetzt sichtbar
	o, _ := l.e.s.D.Objekt(id)
	k := o.(document.Kasten)
	k.Bereich = sp
	if err := l.e.s.D.Ersetzen(k); err != nil {
		t.Fatal(err)
	}
	if got := akt(); slices.Contains(got, aktGanzesBild) {
		t.Errorf("sichtbares Spotlight mit Bild-Einträgen: %v", got)
	}
}
