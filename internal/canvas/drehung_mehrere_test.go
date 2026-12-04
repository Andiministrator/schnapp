// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"
	"math"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Drehen mehrerer und von Gruppen um die gemeinsame Mitte, Texteingabe gedreht (ADR-0062 Punkt 5, Nachtrag 6).

var schwarz = color.NRGBA{A: 255}

func mehrKasten(x0, y0, x1, y1, w float64) document.Objekt {
	k := document.Kasten{Bereich: document.R(document.Pt(x0, y0), document.Pt(x1, y1)), Fuellung: color.NRGBA{R: 200, A: 255},
		Strich: document.Strich{Farbe: schwarz, Breite: 4}}
	o, _ := document.MitDrehung(k, w)
	return o
}

// mehrSitzung legt die Objekte os ab (das erste über drehSitzung) und wählt alle.
func mehrSitzung(t *testing.T, os ...document.Objekt) (*Sitzung, []int) {
	t.Helper()
	s, k := drehSitzung(t, os[0])
	ids := []int{k}
	for _, o := range os[1:] {
		id, err := s.D.Hinzufuegen(o)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	if !s.WaehleAlle() || s.AnzahlGewaehlt() != len(os) {
		t.Fatalf("nicht alle gewählt: %d", s.AnzahlGewaehlt())
	}
	return s, ids
}

// gemeinsameMitte ist die Mitte der Hülle der Grenzen von os.
func gemeinsameMitte(os ...document.Objekt) document.Punkt {
	r := os[0].Grenzen()
	for _, o := range os[1:] {
		r = r.Vereint(o.Grenzen())
	}
	return document.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
}

func nahe(a, b document.Punkt, tol float64) bool { return a.Minus(b).Laenge() <= tol }

// Menü/Kürzel: Kasten (Winkel und Lage), Pfeil (Punkte) und Sprechblase (Winkel, Lage, Spitze) drehen um die gemeinsame
// Mitte, die Lupe bleibt; ein Rückgängig-Schritt.
func TestDreheMehrereUmGemeinsameMitte(t *testing.T) {
	sp := document.Pt(120, 230)
	tx := document.Text{Ort: document.Pt(150, 160), Inhalt: "Hallo", Schriftgrad: 20, Farbe: schwarz,
		Hintergrund: color.NRGBA{G: 200, A: 255}, Spitze: &sp}
	k := mehrKasten(100, 100, 160, 140, 10)
	p := document.GeraderPfeil(document.Pt(200, 120), document.Pt(260, 120), document.Strich{Farbe: schwarz, Breite: 4})
	l := document.Lupe{Quelle: document.R(document.Pt(10, 10), document.Pt(40, 40)),
		Ziel: document.R(document.Pt(320, 220), document.Pt(380, 280))}
	s, ids := mehrSitzung(t, k, p, tx, l)
	vor := s.D.Stand()
	ko, po, to := objektVon(t, s, ids[0]), objektVon(t, s, ids[1]), objektVon(t, s, ids[2])
	lo := objektVon(t, s, ids[3])
	m := gemeinsameMitte(ko, po, to) // ohne die Lupe: sie dreht nicht
	dr := document.NeueDrehung(90, m)
	if s.DrehenGrund() != DrehGrundKeiner || !s.Drehe(90) {
		t.Fatalf("Drehe mehrerer: Grund %v, Ablehnung %v", s.DrehenGrund(), s.Abgelehnt())
	}
	kn := objektVon(t, s, ids[0])
	if document.WinkelVon(kn) != 100 {
		t.Errorf("Kasten: Winkel %v, Soll 100", document.WinkelVon(kn))
	}
	ck, _ := document.DrehMitte(ko)
	if c, _ := document.DrehMitte(kn); !nahe(c, dr.Gedreht(ck), 1e-9) {
		t.Errorf("Kasten: Mitte %v, Soll %v", c, dr.Gedreht(ck))
	}
	pn := objektVon(t, s, ids[1]).(document.Pfeil)
	pa := po.(document.Pfeil)
	if !nahe(pn.A, dr.Gedreht(pa.A), 1e-9) || !nahe(pn.B, dr.Gedreht(pa.B), 1e-9) || !nahe(pn.K, dr.Gedreht(pa.K), 1e-9) {
		t.Errorf("Pfeil: %v %v %v", pn.A, pn.B, pn.K)
	}
	tn := objektVon(t, s, ids[2]).(document.Text)
	ct, _ := document.DrehMitte(to)
	if c, _ := document.DrehMitte(tn); document.WinkelVon(tn) != 90 || !nahe(c, dr.Gedreht(ct), 1e-9) {
		t.Errorf("Sprechblase: Winkel %v, Mitte %v, Soll %v", document.WinkelVon(tn), c, dr.Gedreht(ct))
	}
	if !nahe(*tn.Spitze, dr.Gedreht(sp), 1e-9) {
		t.Errorf("Spitze %v, Soll %v", *tn.Spitze, dr.Gedreht(sp))
	}
	if !document.Gleich(objektVon(t, s, ids[3]), lo) {
		t.Error("die Lupe hat sich bewegt")
	}
	if s.AnzahlGewaehlt() != 4 {
		t.Errorf("Auswahl nach dem Drehen: %d", s.AnzahlGewaehlt())
	}
	if !s.Rueckgaengig() || s.D.Stand() != vor || !document.Gleich(objektVon(t, s, ids[0]), ko) ||
		!document.Gleich(objektVon(t, s, ids[2]), to) {
		t.Error("Drehen mehrerer ist nicht ein Rückgängig-Schritt")
	}
}

// Drehgriff am gemeinsamen Rahmen: über der Mitte seiner Oberkante; Ziehen dreht alle um die Mitte, Rahmen und Griff
// drehen mit, die Fußzeile nennt den gezogenen Winkel; ein Schritt; Abbrechen stellt alle her.
func TestDrehgriffMehrere(t *testing.T) {
	k := mehrKasten(100, 100, 160, 140, 0)
	p := document.GeraderPfeil(document.Pt(200, 120), document.Pt(260, 120), document.Strich{Farbe: schwarz, Breite: 4})
	s, ids := mehrSitzung(t, k, p)
	ko, po := objektVon(t, s, ids[0]), objektVon(t, s, ids[1])
	r := ko.Grenzen().Vereint(po.Grenzen())
	m := gemeinsameMitte(ko, po)
	s.WaehleEbene(ids[0])
	if _, ok := s.RahmenMehrerer(); ok {
		t.Error("gemeinsamer Rahmen bei einem einzelnen Objekt")
	}
	s.WaehleAlle()
	g, fuss, ok := s.Drehgriff()
	if !ok || !nahe(fuss, f(m.X, r.Min.Y), 1e-9) || !nahe(g, f(m.X, r.Min.Y-DrehgriffDp), 1e-9) {
		t.Fatalf("Drehgriff %v, Fuß %v (ok %v)", g, fuss, ok)
	}
	if ecken, ok := s.RahmenMehrerer(); !ok || !nahe(ecken[0], r.Min, 1e-9) || !nahe(ecken[2], r.Max, 1e-9) {
		t.Errorf("gemeinsamer Rahmen %v", ecken)
	}
	if z := s.Zeiger(&g); z != ZeigerDrehen {
		t.Errorf("Zeiger über dem Drehgriff: %d", z)
	}
	vor := s.D.Stand()
	s.Druecken(g, TastePrimaer)
	ziel := f(m.X, m.Y).Plus(document.Pt(60, 0)) // rechts der Mitte: 90°
	s.Ziehen(ziel)
	dr := document.NeueDrehung(90, m)
	if w := document.WinkelVon(objektVon(t, s, ids[0])); w != 90 {
		t.Errorf("Kasten im Zug: %v°", w)
	}
	if pn := objektVon(t, s, ids[1]).(document.Pfeil); !nahe(pn.A, dr.Gedreht(po.(document.Pfeil).A), 1e-9) {
		t.Errorf("Pfeil im Zug: %v", pn.A)
	}
	if !feldDreht(s.FussFelder(nil), 90) {
		t.Errorf("Fußzeile im Zug: %+v", s.FussFelder(nil))
	}
	if g2, _, ok := s.Drehgriff(); !ok || !nahe(g2, f(m.X, m.Y).Plus(document.Pt(m.Y-r.Min.Y+DrehgriffDp, 0)), 1e-9) {
		t.Errorf("Drehgriff im Zug %v", g2)
	}
	if ecken, ok := s.RahmenMehrerer(); !ok || !nahe(ecken[0], dr.Gedreht(r.Min), 1e-9) {
		t.Errorf("Rahmen im Zug nicht gedreht: %v", ecken)
	}
	if s.AnzahlGewaehlt() != 2 {
		t.Errorf("Auswahl im Zug: %d", s.AnzahlGewaehlt())
	}
	s.Abbrechen()
	if s.D.Stand() != vor || !document.Gleich(objektVon(t, s, ids[0]), ko) || !document.Gleich(objektVon(t, s, ids[1]), po) {
		t.Error("Abbrechen stellt nicht her")
	}
	s.Druecken(g, TastePrimaer)
	s.Umschalt = true
	w := 37 * math.Pi / 180 // mit Umschalt: 30°
	s.Ziehen(f(m.X, m.Y).Plus(document.Pt(math.Sin(w), -math.Cos(w)).Mal(60)))
	s.Loslassen(f(m.X, m.Y).Plus(document.Pt(math.Sin(w), -math.Cos(w)).Mal(60)))
	s.Umschalt = false
	if w := document.WinkelVon(objektVon(t, s, ids[0])); w != 30 {
		t.Errorf("Umschalt: %v°, Soll 30", w)
	}
	if !s.Rueckgaengig() || s.D.Stand() != vor {
		t.Error("Drehgriff mehrerer ist nicht ein Rückgängig-Schritt")
	}
}

// Eine Gruppe dreht als Ganzes: Klick auf ein Mitglied wählt sie, Drehgriff und Menü drehen alle um ihre Mitte.
func TestDreheGruppe(t *testing.T) {
	a := mehrKasten(100, 100, 160, 140, 0)
	b := mehrKasten(200, 150, 240, 190, 20)
	s, ids := mehrSitzung(t, a, b)
	if !s.Gruppieren() {
		t.Fatal("Gruppieren")
	}
	s.Abwaehlen()
	s.Druecken(f(130, 120), TastePrimaer)
	s.Loslassen(f(130, 120))
	if s.AnzahlGewaehlt() != 2 {
		t.Fatalf("Gruppe nicht gewählt: %d", s.AnzahlGewaehlt())
	}
	if _, _, ok := s.Drehgriff(); !ok {
		t.Error("kein Drehgriff an der Gruppe")
	}
	ao, bo := objektVon(t, s, ids[0]), objektVon(t, s, ids[1])
	m := gemeinsameMitte(ao, bo)
	if !s.Drehe(-90) {
		t.Fatal("Gruppe dreht nicht")
	}
	dr := document.NeueDrehung(-90, m)
	for i, o := range []document.Objekt{ao, bo} {
		n := objektVon(t, s, ids[i])
		c0, _ := document.DrehMitte(o)
		if c, _ := document.DrehMitte(n); !nahe(c, dr.Gedreht(c0), 1e-9) || document.WinkelVon(n) != document.NormDrehung(document.WinkelVon(o)-90) {
			t.Errorf("Mitglied %d: Mitte %v, Winkel %v", i, c, document.WinkelVon(n))
		}
		if n.Ebenenwerte().Gruppe != o.Ebenenwerte().Gruppe {
			t.Errorf("Mitglied %d: Gruppe verloren", i)
		}
	}
}

// Feld und „Reset rotation“ bei mehreren: jedes Objekt mit Winkel bekommt den Wert um seine eigene Mitte, Pfeile
// bleiben; ein Schritt. ±1° im Feld und ↺ ↻ drehen dagegen alle um die gemeinsame Mitte.
func TestSetzeDrehungMehrere(t *testing.T) {
	a := mehrKasten(100, 100, 160, 140, 10)
	b := mehrKasten(200, 100, 260, 140, 40)
	p := document.GeraderPfeil(document.Pt(120, 200), document.Pt(220, 200), document.Strich{Farbe: schwarz, Breite: 4})
	s, ids := mehrSitzung(t, a, b, p)
	if _, gem, ok := s.DrehungWert(); !gem || !ok || !s.KannDrehungSetzen() || !s.KannDrehungZuruecksetzen() {
		t.Fatalf("Leiste bei mehreren: gemischt %v, Setzen %v", gem, s.KannDrehungSetzen())
	}
	ca, _ := document.DrehMitte(objektVon(t, s, ids[0]))
	cb, _ := document.DrehMitte(objektVon(t, s, ids[1]))
	po := objektVon(t, s, ids[2])
	if !s.SetzeDrehungText("30") {
		t.Fatal("Feld setzt nicht")
	}
	vor := s.D.Stand()
	for i, c := range []document.Punkt{ca, cb} {
		n := objektVon(t, s, ids[i])
		if m, _ := document.DrehMitte(n); document.WinkelVon(n) != 30 || !nahe(m, c, 1e-9) {
			t.Errorf("Kasten %d: %v° um %v", i, document.WinkelVon(n), m)
		}
	}
	if !document.Gleich(objektVon(t, s, ids[2]), po) {
		t.Error("Pfeil verändert")
	}
	if w, gem, _ := s.DrehungWert(); w != 30 || gem {
		t.Errorf("Wert nach dem Setzen: %v gemischt %v", w, gem)
	}
	if !s.DrehungZuruecksetzen() {
		t.Fatal("zurücksetzen")
	}
	for i, c := range []document.Punkt{ca, cb} {
		n := objektVon(t, s, ids[i])
		if m, _ := document.DrehMitte(n); document.WinkelVon(n) != 0 || !nahe(m, c, 1e-9) {
			t.Errorf("zurückgesetzt %d: %v° um %v", i, document.WinkelVon(n), m)
		}
	}
	if s.KannDrehungZuruecksetzen() {
		t.Error("„Reset rotation“ bei lauter 0° nicht grau")
	}
	if !s.Rueckgaengig() || s.D.Stand() != vor {
		t.Error("Zurücksetzen mehrerer ist nicht ein Schritt")
	}
	// ±1°: um die gemeinsame Mitte, auch der Pfeil.
	m := gemeinsameMitte(objektVon(t, s, ids[0]), objektVon(t, s, ids[1]), po)
	if !s.DrehungStufe(1) {
		t.Fatal("Stufe")
	}
	dr := document.NeueDrehung(1, m)
	if pn := objektVon(t, s, ids[2]).(document.Pfeil); !nahe(pn.A, dr.Gedreht(po.(document.Pfeil).A), 1e-9) {
		t.Errorf("Pfeil bei ±1°: %v", pn.A)
	}
	if c, _ := document.DrehMitte(objektVon(t, s, ids[0])); !nahe(c, dr.Gedreht(ca), 1e-9) {
		t.Errorf("Kasten bei ±1°: %v", c)
	}
}

// Drehen mehrerer bleibt im sichtbaren Bild (F-1384): Menü, Feld und Drehgriff lehnen ab bzw. halten an, wenn eins
// das Bild verließe.
func TestDreheMehrereBleibtImBild(t *testing.T) {
	a := mehrKasten(2, 130, 40, 170, 0)
	b := mehrKasten(360, 130, 398, 170, 0)
	s, ids := mehrSitzung(t, a, b)
	vor := s.D.Stand()
	if s.Drehe(90) || s.Abgelehnt() != AblehnungSichtbar || s.D.Stand() != vor {
		t.Errorf("Drehe aus dem Bild: Ablehnung %v", s.Abgelehnt())
	}
	g, _, _ := s.Drehgriff()
	m := gemeinsameMitte(objektVon(t, s, ids[0]), objektVon(t, s, ids[1]))
	s.Druecken(g, TastePrimaer)
	w := 10 * math.Pi / 180
	s.Ziehen(f(m.X, m.Y).Plus(document.Pt(math.Sin(w), -math.Cos(w)).Mal(60)))
	if document.WinkelVon(objektVon(t, s, ids[0])) != 10 {
		t.Fatalf("10° gehen: %v", document.WinkelVon(objektVon(t, s, ids[0])))
	}
	s.Ziehen(f(m.X, m.Y).Plus(document.Pt(60, 0)))
	if document.WinkelVon(objektVon(t, s, ids[0])) != 10 {
		t.Errorf("Drehgriff hält nicht am letzten gültigen Winkel: %v", document.WinkelVon(objektVon(t, s, ids[0])))
	}
	s.Loslassen(f(m.X, m.Y).Plus(document.Pt(60, 0)))
}

// Nur Lupen und Spotlights gewählt: grau, kein Drehgriff.
func TestDreheMehrereNichtDrehbar(t *testing.T) {
	l1 := document.Lupe{Quelle: document.R(document.Pt(10, 10), document.Pt(40, 40)),
		Ziel: document.R(document.Pt(100, 100), document.Pt(160, 160))}
	l2 := document.Lupe{Quelle: document.R(document.Pt(200, 10), document.Pt(230, 40)),
		Ziel: document.R(document.Pt(250, 100), document.Pt(310, 160))}
	s, _ := mehrSitzung(t, l1, l2)
	if s.DrehenGrund() != DrehGrundArt || s.Drehe(90) {
		t.Errorf("Lupen: %v", s.DrehenGrund())
	}
	if _, _, ok := s.Drehgriff(); ok {
		t.Error("Drehgriff an Lupen")
	}
	if _, ok := s.RahmenMehrerer(); ok {
		t.Error("gemeinsamer Rahmen an Lupen")
	}
}

// Texteingabe gedreht an Ort und Stelle: Die gedrehte Ecke des Schilds bleibt schon beim Tippen stehen, auch bei
// Schriftgrad und Zeilenumbruch in der Eingabe; nach dem Bestätigen ebenso.
func TestTexteingabeGedrehtEckeFest(t *testing.T) {
	tx := document.Text{Ort: document.Pt(150, 120), Inhalt: "Hallo", Schriftgrad: 20, Farbe: schwarz,
		Hintergrund: color.NRGBA{R: 255, G: 255, A: 255}}
	for _, w := range []float64{30, -135} {
		g, _ := document.MitDrehung(tx, w)
		s, id := drehSitzung(t, g)
		vor := document.SchildEcke(objektVon(t, s, id).(document.Text))
		if !s.TextBearbeiten() {
			t.Fatal("TextBearbeiten")
		}
		pruefe := func(was string) {
			t.Helper()
			n, ok := s.TextObjekt()
			if !ok {
				n = objektVon(t, s, id).(document.Text)
			}
			if d := document.SchildEcke(n).Minus(vor).Laenge(); d > 1e-6 {
				t.Errorf("%v° %s: Ecke wandert um %.3f px", w, was, d)
			}
			if document.WinkelVon(n) != w {
				t.Errorf("%v° %s: Winkel %v", w, was, document.WinkelVon(n))
			}
		}
		s.Tippe(" Welt und mehr")
		pruefe("Tippen")
		s.TextZeilenumbruch()
		s.Tippe("zweite Zeile")
		pruefe("Zeilenumbruch")
		s.SetzeSchriftgrad(32)
		pruefe("Schriftgrad")
		s.TextZurueck()
		pruefe("Rücktaste")
		s.TextBestaetigen()
		pruefe("Bestätigen")
	}
}

// F-1381: Seitengriff am gedrehten Textfeld mit Umbruch: Drei Zeilen auf eine gezogen (gedreht 30°), die Gegenkante
// bleibt im Original stehen — die gedrehte obere linke Ecke des Schilds und die Richtung der linken Kante.
func TestSeitengriffGedrehtesTextfeldUmbruch(t *testing.T) {
	tx := document.Text{Ort: document.Pt(60, 60), Inhalt: "eins zwei drei", Schriftgrad: 20, Farbe: schwarz,
		Hintergrund: color.NRGBA{R: 255, G: 255, A: 255}, BreiteGrenze: 60}
	if n := len(tx.Zeilen()); n != 3 {
		t.Fatalf("Ausgang: %d Zeilen, Soll 3", n)
	}
	g, _ := document.MitDrehung(tx, 30)
	var ost document.Punkt
	for _, gr := range Griffe(g) {
		if gr.Art == GriffO {
			ost = gr.Ort
		}
	}
	dr := document.DrehungVon(g)
	ziel := dr.Gedreht(dr.Lokal(ost).Plus(document.Pt(300, 0))) // entlang der gedrehten Breite
	neu := ZieheGriff(g, GriffO, ziel).(document.Text)
	if n := len(neu.Zeilen()); n != 1 {
		t.Fatalf("nach dem Ziehen %d Zeilen, Soll 1 (Breite %v)", n, neu.BreiteGrenze)
	}
	if document.WinkelVon(neu) != 30 {
		t.Errorf("Winkel %v", document.WinkelVon(neu))
	}
	if d := document.SchildEcke(neu).Minus(document.SchildEcke(g.(document.Text))).Laenge(); d > 1e-6 {
		t.Errorf("obere linke Ecke wandert um %.4f px", d)
	}
	// Die linke Kante liegt auf derselben Geraden: ihr unterer Punkt (gedreht) auf der alten Kante.
	lk := func(t0 document.Text) (document.Punkt, document.Punkt) {
		l := document.Lokal(t0).(document.Text)
		h := l.Huelle()
		d := document.DrehungVon(t0)
		return d.Gedreht(h.Min), d.Gedreht(document.Pt(h.Min.X, h.Max.Y))
	}
	a0, b0 := lk(g.(document.Text))
	_, b1 := lk(neu)
	richtung := b0.Minus(a0).Mal(1 / b0.Minus(a0).Laenge())
	v := b1.Minus(a0)
	if quer := math.Abs(v.X*richtung.Y - v.Y*richtung.X); quer > 1e-6 {
		t.Errorf("linke Kante verschoben (Abstand %.4f px)", quer)
	}
}
