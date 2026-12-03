// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

// schattenLauf legt einen Kasten an, wählt ihn und zeichnet die Leiste.
func schattenLauf(t *testing.T) (*menueLauf, int) {
	t.Helper()
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	id, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(20, 20), document.Pt(120, 80)),
		Strich: document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 4}})
	if err != nil {
		t.Fatal(err)
	}
	l.e.s.Auswahl = id
	l.setle()
	return l, id
}

// schattenEin schaltet den Schatten über das Kästchen der Zeile Schatten ein und klappt seine Einzelheiten auf
// (ADR-0031 Nachtrag 17 Punkt 5).
func schattenEin(l *menueLauf) {
	l.t.Helper()
	k := &l.e.seite
	l.klick(mitte(hakenRahmen(k, canvas.FeldSchatten)))
	l.setle()
	if !k.fk.schattenAuf {
		l.klick(mitte(k.fk.mehrRahmen))
		l.setle()
	}
}

func schattenVon(t *testing.T, l *menueLauf, id int) document.Schatten {
	t.Helper()
	o, ok := l.e.s.D.Objekt(id)
	if !ok {
		t.Fatal("Objekt fehlt")
	}
	return o.Ebenenwerte().Schatten
}

// ADR-0021 Nachtrag 26 Punkt 7, ADR-0031 Nachtrag 17 Punkt 5: Das Kästchen der Zeile Schatten schaltet den Schatten
// des gewählten Kastens an (ein Rückgängig-Schritt), erst dann steht „▸“ da, und erst „▸“ zeigt Richtung und Regler. Ein Klick auf die Scheibe setzt die Richtung zum
// Zeiger hin (15°-Raster), Pfeile an der Scheibe mit Fokus drehen um 15°.
func TestSchattenLeisteSchalterUndRichtung(t *testing.T) {
	l, id := schattenLauf(t)
	k := &l.e.schattenL
	fk := &l.e.seite.fk
	if hakenRahmen(&l.e.seite, canvas.FeldSchatten).Empty() {
		t.Fatal("Kästchen nicht gezeichnet")
	}
	if !fk.mehrRahmen.Empty() || !k.laenge.Empty() || !k.scheibeRahmen.Empty() {
		t.Error("Einstellungen stehen bei ausgeschaltetem Schatten da")
	}
	l.klick(mitte(hakenRahmen(&l.e.seite, canvas.FeldSchatten)))
	l.setle()
	if sch := schattenVon(t, l, id); !sch.An || sch.Winkel != 135 {
		t.Fatalf("nach dem Einschalten %+v", sch)
	}
	if fk.mehrRahmen.Empty() || !k.scheibeRahmen.Empty() {
		t.Fatalf("eingeschaltet: ▸ %v, Einzelheiten %v (Soll zu)", fk.mehrRahmen, k.scheibeRahmen)
	}
	l.klick(mitte(fk.mehrRahmen))
	l.setle()
	if k.laenge.Empty() || k.weich.Empty() || k.scheibeRahmen.Empty() || k.richtText != "135°" {
		t.Fatalf("Einstellungen fehlen: Richtung %q", k.richtText)
	}
	m, d := mitte(k.scheibeRahmen), k.scheibeRahmen.Dx()/3
	l.klick(m.Add(image.Pt(d, 0))) // rechts: der Schatten fällt nach rechts, Licht von links (180°)
	l.setle()
	if sch := schattenVon(t, l, id); sch.Winkel != 180 || k.richtText != "180°" {
		t.Errorf("nach Klick rechts: %v, Anzeige %q", sch.Winkel, k.richtText)
	}
	l.klick(m.Add(image.Pt(d/5, d))) // unten, ein wenig rechts: 101,3° rastet auf 105° (90° ist genau unten)
	l.setle()
	if sch := schattenVon(t, l, id); sch.Winkel != 105 {
		t.Errorf("nach Klick unten: %v, Soll 105", sch.Winkel)
	}
	l.fokusiere(&k.scheibe)
	l.taste(key.NameRightArrow, 0)
	l.setle()
	if sch := schattenVon(t, l, id); sch.Winkel != 120 {
		t.Errorf("nach Pfeil rechts: %v, Soll 120", sch.Winkel)
	}
	for range 3 {
		l.e.s.Rueckgaengig()
	}
	if sch := schattenVon(t, l, id); !sch.An || sch.Winkel != 135 {
		t.Errorf("drei Rückgängig: %+v", sch)
	}
	l.e.s.Rueckgaengig()
	if schattenVon(t, l, id).An {
		t.Error("das Einschalten ist kein eigener Rückgängig-Schritt")
	}
	// Ausschalten: am Objekt der Nullwert, die Einstellungen verschwinden.
	l.setle()
	l.klick(mitte(hakenRahmen(&l.e.seite, canvas.FeldSchatten)))
	l.setle()
	l.klick(mitte(hakenRahmen(&l.e.seite, canvas.FeldSchatten)))
	l.setle()
	if sch := schattenVon(t, l, id); sch != (document.Schatten{}) || !k.scheibeRahmen.Empty() || !fk.mehrRahmen.Empty() {
		t.Errorf("nach dem Ausschalten %+v", sch)
	}
}

// Ziehen an „Distance“ und „Softness“ ist je ein Rückgängig-Schritt; über das Ende hinaus 40 bzw. 20 px (Faktor 1).
func TestSchattenLeisteRegler(t *testing.T) {
	l, id := schattenLauf(t)
	k := &l.e.schattenL
	schattenEin(l)
	vor := schattenVon(t, l, id)
	l.ziehe(lageIn(k.laenge, 0.3, 0.5), lageIn(k.laenge, 1.3, 0.5))
	if sch := schattenVon(t, l, id); sch.Laenge != canvas.SchattenLaengeRegler || sch.Weich != vor.Weich {
		t.Fatalf("nach dem Ziehen an Distance: %+v", sch)
	}
	if k.zieht != schattenReglerKeiner || l.e.s.BreiteZugLaeuft() {
		t.Error("Zug hängt nach dem Loslassen")
	}
	l.setle()
	l.ziehe(lageIn(k.weich, 0.8, 0.5), lageIn(k.weich, 0.5, 0.5))
	if sch := schattenVon(t, l, id); sch.Weich != canvas.SchattenWeichRegler/2 || sch.Laenge != canvas.SchattenLaengeRegler {
		t.Fatalf("nach dem Ziehen an Softness: %+v", sch)
	}
	l.e.s.Rueckgaengig()
	if sch := schattenVon(t, l, id); sch.Weich != vor.Weich || sch.Laenge != canvas.SchattenLaengeRegler {
		t.Errorf("ein Rückgängig nach Softness: %+v", sch)
	}
	l.e.s.Rueckgaengig()
	if sch := schattenVon(t, l, id); sch.Laenge != vor.Laenge {
		t.Errorf("ein Rückgängig nach Distance: %+v", sch)
	}
}

// Die Zeile Schatten macht den Schatten zum aktiven Feld des Farbwählers und klappt ihn auf; die Farbwahl färbt dann
// den Schatten, nicht den Strich.
func TestSchattenLeisteFarbe(t *testing.T) {
	l, id := schattenLauf(t)
	schattenEin(l)
	l.e.seite.fk.auf = false
	l.setle()
	l.klick(mitte(zeileRahmen(&l.e.seite, canvas.FeldSchatten)))
	l.setle()
	if l.e.s.AktivesFeld() != canvas.FeldSchatten || l.e.seite.farbeZu || !l.e.seite.farbeGezeigt {
		t.Fatalf("Feld %v, Farbe zu %v", l.e.s.AktivesFeld(), l.e.seite.farbeZu)
	}
	if zeileRahmen(&l.e.seite, canvas.FeldSchatten).Empty() || !l.e.seite.fk.auf {
		t.Errorf("Zeile Schatten %v, Wähler auf %v", zeileRahmen(&l.e.seite, canvas.FeldSchatten), l.e.seite.fk.auf)
	}
	gruen := color.NRGBA{G: 180, A: 90}
	l.e.s.SetzeFarbe(gruen)
	o, _ := l.e.s.D.Objekt(id)
	if sch := schattenVon(t, l, id); sch.Farbe != gruen || o.(document.Kasten).Strich.Farbe == gruen {
		t.Errorf("Schattenfarbe %v, Strich %v", sch.Farbe, o.(document.Kasten).Strich.Farbe)
	}
}

// Ohne Farbe (Auswählen ohne Objekt) steht kein Abschnitt da, und seine Knöpfe fallen aus der Fokusfahrt.
func TestSchattenLeisteNurMitFarbe(t *testing.T) {
	l, _ := schattenLauf(t)
	l.e.s.Auswahl = 0
	l.e.s.SetzeWerkzeug(canvas.WerkzeugAuswahl)
	l.setle()
	if zeileVon(&l.e.seite, canvas.FeldSchatten) >= 0 || len(l.e.schattenL.alle()) != 0 {
		t.Error("Abschnitt Shadow ohne Farbe gezeigt")
	}
}

// Kritik K-4/K-6 #363b: − / + neben den Reglern sind Knöpfe (auch per Tab erreichbar) und ändern um einen Pixel;
// 359,6° zeigt die Leiste als „0°“, nicht als „360°“.
func TestSchattenLeisteStufenUndAnzeige(t *testing.T) {
	l, id := schattenLauf(t)
	k := &l.e.schattenL
	schattenEin(l)
	if len(k.alle()) != 5 {
		t.Fatalf("%d Knöpfe in den Einzelheiten, Soll 5", len(k.alle()))
	}
	l.klick(mitte(k.stufeRahmen[0][1]))
	l.klick(mitte(k.stufeRahmen[1][0]))
	l.setle()
	if sch := schattenVon(t, l, id); sch.Laenge != 7 || sch.Weich != 7 {
		t.Errorf("nach + Abstand und − Weichheit: %+v", sch)
	}
	sch := schattenVon(t, l, id)
	sch.Winkel = 359.6
	l.e.s.SetzeSchatten(sch)
	l.setle()
	if k.richtText != "0°" {
		t.Errorf("Anzeige %q, Soll 0°", k.richtText)
	}
}

// Verify V-2 #363b: Enter am fokussierten + neben „Distance“ macht genau einen Schritt.
func TestSchattenStufePerTastatur(t *testing.T) {
	l, id := schattenLauf(t)
	k := &l.e.schattenL
	schattenEin(l)
	l.fokusiere(&k.stufe[0][1])
	if !l.fokus(&k.stufe[0][1]) {
		t.Fatal("+ neben Distance nimmt keinen Fokus")
	}
	l.taste(key.NameReturn, 0)
	if sch := schattenVon(t, l, id); sch.Laenge != 7 {
		t.Errorf("Enter am +: Länge %v, Soll 7 (genau ein Schritt)", sch.Laenge)
	}
}

// Verify V-3 #363b: Ein eigener Stil mit Schatten sagt es im Hinweis der Statuszeile.
func TestSchnellNameMitSchatten(t *testing.T) {
	st := canvas.Schnellstil{Art: canvas.SchnellKasten, Breite: 4, Schatten: document.StandardSchatten(1)}
	if !strings.Contains(schnellName(st), "drop shadow") {
		t.Errorf("Hinweis %q ohne Schatten", schnellName(st))
	}
	st.Schatten = document.Schatten{}
	if strings.Contains(schnellName(st), "drop shadow") {
		t.Errorf("Hinweis %q nennt einen Schatten, den es nicht gibt", schnellName(st))
	}
}

// ADR-0031 Nachtrag 13 Punkt 3: Ziehen an der Scheibe ist ein Rückgängig-Schritt; mit Umschalt rastet die Richtung nicht
// ein (ganze Grad).
func TestSchattenScheibeZiehenUndUmschalt(t *testing.T) {
	l, id := schattenLauf(t)
	k := &l.e.schattenL
	schattenEin(l)
	m, d := mitte(k.scheibeRahmen), float32(k.scheibeRahmen.Dx()/3)
	mf := f32.Pt(float32(m.X), float32(m.Y))
	senden := func(kind pointer.Kind, p f32.Point, b pointer.Buttons, mod key.Modifiers) {
		l.r.Queue(pointer.Event{Kind: kind, Source: pointer.Mouse, Buttons: b, Position: p, Modifiers: mod})
	}
	senden(pointer.Move, mf.Add(f32.Pt(d, 0)), 0, 0)
	senden(pointer.Press, mf.Add(f32.Pt(d, 0)), pointer.ButtonPrimary, 0)
	senden(pointer.Move, mf.Add(f32.Pt(d, d*0.2)), pointer.ButtonPrimary, key.ModShift) // 168,7° frei: 169° (Router: Move statt Drag)
	senden(pointer.Release, mf.Add(f32.Pt(d, d*0.2)), 0, key.ModShift)
	l.setle()
	if sch := schattenVon(t, l, id); sch.Winkel != 169 {
		t.Errorf("mit Umschalt gezogen: %v, Soll 169", sch.Winkel)
	}
	if k.zieht != schattenReglerKeiner || l.e.s.BreiteZugLaeuft() {
		t.Error("Zug hängt nach dem Loslassen")
	}
	l.e.s.Rueckgaengig()
	if sch := schattenVon(t, l, id); sch.Winkel != 135 {
		t.Errorf("ein Rückgängig nach dem Ziehen: %v, Soll 135", sch.Winkel)
	}
}

// F-875: Ein Klick auf die Scheibe gibt ihr den Tastaturfokus; danach drehen Pfeile ±15° (rechts/hoch mehr,
// links/runter weniger), mit Umschalter nicht; ohne Fokus wirken sie nicht. Ein Umschalt-Klick ohne Bewegung ist frei.
func TestSchattenScheibeKlickFokus(t *testing.T) {
	l, id := schattenLauf(t)
	k := &l.e.schattenL
	schattenEin(l)
	m, d := mitte(k.scheibeRahmen), k.scheibeRahmen.Dx()/3
	l.klick(m.Add(image.Pt(d, 0))) // 180°
	l.setle()
	if !l.fokus(&k.scheibe) {
		t.Fatal("die Scheibe hat nach dem Klick keinen Fokus")
	}
	for _, f := range []struct {
		n    key.Name
		mod  key.Modifiers
		soll float64
	}{
		{key.NameUpArrow, 0, 195}, {key.NameLeftArrow, 0, 180}, {key.NameDownArrow, 0, 165},
		{key.NameRightArrow, key.ModShift, 165},
	} {
		l.taste(f.n, f.mod)
		l.setle()
		if w := schattenVon(t, l, id).Winkel; w != f.soll {
			t.Errorf("%s (Umschalter %v): %v, Soll %v", f.n, f.mod, w, f.soll)
		}
	}
	l.fokusiere(&k.stufe[0][0])
	l.taste(key.NameRightArrow, 0)
	l.setle()
	if w := schattenVon(t, l, id).Winkel; w != 165 {
		t.Errorf("Pfeil ohne Fokus auf der Scheibe drehte auf %v", w)
	}
	// Umschalt-Klick ohne Bewegung: frei, nicht gerastet.
	mf := f32.Pt(float32(m.X+d), float32(m.Y)+float32(d)*0.2)
	l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: mf})
	l.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: mf, Modifiers: key.ModShift})
	l.r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: mf, Modifiers: key.ModShift})
	l.setle()
	if w := schattenVon(t, l, id).Winkel; w != 169 {
		t.Errorf("Umschalt-Klick: %v, Soll 169", w)
	}
}

// F-881: In der Texteingabe nimmt ein Klick auf die Scheibe der Leinwand nicht die Tastatur; Getipptes kommt weiter im
// Text an.
func TestSchattenScheibeKlickInTexteingabe(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	l.textEingabeStarten()
	k := &l.e.schattenL
	schattenEin(l)
	if k.scheibeRahmen.Empty() {
		t.Fatal("Vorbedingung: Scheibe gezeigt")
	}
	l.klick(mitte(k.scheibeRahmen).Add(image.Pt(k.scheibeRahmen.Dx()/3, 0)))
	l.tippe("c")
	if !l.e.s.TextLaeuft() || l.fokus(&k.scheibe) || !strings.HasSuffix(l.text().Inhalt, "c") {
		t.Errorf("Text läuft %v, Fokus Scheibe %v, Text %q", l.e.s.TextLaeuft(), l.fokus(&k.scheibe), l.text().Inhalt)
	}
}

// F-884: Schon der Druck mit Umschalt setzt die Richtung frei, vor dem Loslassen (Zwischenstand während des Ziehens).
func TestSchattenScheibeUmschaltDruck(t *testing.T) {
	l, id := schattenLauf(t)
	k := &l.e.schattenL
	schattenEin(l)
	m, d := mitte(k.scheibeRahmen), float32(k.scheibeRahmen.Dx()/3)
	mf := f32.Pt(float32(m.X)+d, float32(m.Y)+d*0.2)
	l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: mf})
	l.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: mf, Modifiers: key.ModShift})
	l.setle()
	if w := schattenVon(t, l, id).Winkel; w != 169 { // während des Zugs der laufende Stand
		t.Errorf("nach dem Umschalt-Druck: %v, Soll 169", w)
	}
	l.r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: mf, Modifiers: key.ModShift})
	l.setle()
}
