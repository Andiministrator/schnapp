// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"
	"math"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/fonts"
)

// Tests aus der Kritik an Karte #324 Teil b (ADR-0062 Nachtrag 5, F-1384 bis F-1391).

// F-1384: Menü, Feld und Knöpfe drehen ein Objekt nicht aus dem sichtbaren Bild (Regel MinSichtbar, F-160); die
// Ablehnung sagt warum. Ein Drehen, das sichtbar bleibt, geht weiter.
func TestDrehenBleibtImBild(t *testing.T) {
	rot := color.NRGBA{R: 200, A: 255}
	// Bild 400×300: der Kasten ragt 10 px ins Bild; um 90° gedreht stünde er bei x 530..550 ganz daneben.
	k := document.Kasten{Bereich: document.R(document.Pt(390, 100), document.Pt(690, 120)), Fuellung: rot}
	s, id := drehSitzung(t, k)
	vor := s.D.Stand()
	for name, drehe := range map[string]func() bool{
		"Menü":  func() bool { return s.Drehe(90) },
		"Feld":  func() bool { return s.SetzeDrehungText("90") },
		"Knopf": func() bool { return s.DrehungStufe(-90) },
	} {
		if drehe() {
			t.Errorf("%s: dreht aus dem Bild", name)
		}
		if s.Abgelehnt() != AblehnungSichtbar {
			t.Errorf("%s: Ablehnung %v, Soll AblehnungSichtbar", name, s.Abgelehnt())
		}
		if x, y := s.sichtbarIn(objektVon(t, s, id)); !x || !y {
			t.Fatalf("%s: nicht mehr sichtbar: %v", name, objektVon(t, s, id).Grenzen())
		}
	}
	if s.D.Stand() != vor || document.WinkelVon(objektVon(t, s, id)) != 0 {
		t.Errorf("Winkel %v nach den Ablehnungen", document.WinkelVon(objektVon(t, s, id)))
	}
	// Eine ungültige Eingabe danach trägt keine alte Ablehnung weiter (die Oberfläche meldete sonst „aus dem Bild“).
	if s.SetzeDrehungText("abc") || s.Abgelehnt() != AblehnungKeine {
		t.Errorf("ungültige Eingabe: Ablehnung %v", s.Abgelehnt())
	}
	// 180° liegt auf derselben Fläche: geht.
	if !s.Drehe(180) || s.Abgelehnt() != AblehnungKeine {
		t.Errorf("180° abgelehnt: %v", s.Abgelehnt())
	}

	// Ein Pfeil dreht über seine Punkte, dieselbe Regel.
	p := document.GeraderPfeil(document.Pt(385, 150), document.Pt(700, 150), document.Strich{Farbe: rot, Breite: 4})
	s, id = drehSitzung(t, p)
	if s.Drehe(90) || s.Abgelehnt() != AblehnungSichtbar {
		t.Errorf("Pfeil: Drehe(90) %v", s.Abgelehnt())
	}
	if x, y := s.sichtbarIn(objektVon(t, s, id)); !x || !y {
		t.Errorf("Pfeil nicht mehr sichtbar: %v", objektVon(t, s, id).Grenzen())
	}

	// Ein Objekt, das schon unsichtbar geladen wurde, lässt sich weiter drehen (nur sichtbare Achsen zählen).
	weg := document.Kasten{Bereich: document.R(document.Pt(500, 100), document.Pt(600, 120)), Fuellung: rot}
	s, _ = drehSitzung(t, weg)
	if !s.Drehe(90) {
		t.Errorf("unsichtbar geladen: Drehe abgelehnt (%v)", s.Abgelehnt())
	}
}

// F-1384: Der Drehgriff hält am letzten Winkel, bei dem das Objekt sichtbar bleibt.
func TestDrehgriffBleibtImBild(t *testing.T) {
	k := document.Kasten{Bereich: document.R(document.Pt(100, 280), document.Pt(120, 600)),
		Fuellung: color.NRGBA{R: 200, A: 255}}
	s, id := drehSitzung(t, k)
	g, _, ok := s.Drehgriff()
	if !ok {
		t.Fatal("kein Drehgriff")
	}
	m := f(110, 440) // Drehmitte im Fenster
	bei := func(w float64) document.Punkt {
		r := w * math.Pi / 180
		return m.Plus(document.Pt(math.Sin(r), -math.Cos(r)).Mal(200))
	}
	s.Druecken(g, TastePrimaer)
	s.Ziehen(bei(5))
	if w := document.WinkelVon(objektVon(t, s, id)); math.Abs(w-5) > 0.01 {
		t.Fatalf("5°: Winkel %v", w)
	}
	s.Ziehen(bei(90)) // ganz unter dem Bild
	if w := document.WinkelVon(objektVon(t, s, id)); math.Abs(w-5) > 0.01 {
		t.Errorf("90° hätte das Objekt aus dem Bild gedreht: Winkel %v, Soll der letzte gültige 5°", w)
	}
	if w, ok := s.DrehWinkel(); !ok || math.Abs(w-5) > 0.01 {
		t.Errorf("Fußzeile: %v %v", w, ok)
	}
	s.Loslassen(bei(90))
	if x, y := s.sichtbarIn(objektVon(t, s, id)); !x || !y {
		t.Errorf("nach dem Drehgriff nicht sichtbar: %v", objektVon(t, s, id).Grenzen())
	}
}

// F-1384: Die Spitze einer Sprechblase bleibt beim Drehen im sichtbaren Bild, wie beim Griff der Spitze.
func TestDrehenSpitzeBleibtImBild(t *testing.T) {
	sp := document.Pt(200, 150)
	tx := document.Text{Ort: document.Pt(330, 140), Inhalt: "Hallo", Schriftgrad: 20, Farbe: color.NRGBA{A: 255},
		Hintergrund: color.NRGBA{R: 255, G: 255, A: 255}, Spitze: &sp}
	s, id := drehSitzung(t, tx)
	imBild := func(wo string) {
		t.Helper()
		o := objektVon(t, s, id).(document.Text)
		if p := *o.Spitze; p.X < 0 || p.X > 400 || p.Y < 0 || p.Y > 300 {
			t.Errorf("%s: Spitze %v außerhalb des Bilds 400×300", wo, p)
		}
	}
	if !s.Drehe(90) {
		t.Fatalf("Drehe(90): %v", s.Abgelehnt())
	}
	imBild("90°")
	if !s.Drehe(90) {
		t.Fatalf("Drehe(90): %v", s.Abgelehnt())
	}
	imBild("180°")
	// Eine Spitze im Bild bleibt beim Drehen auf den Punkt, den die Drehung ergibt.
	sp2 := document.Pt(250, 150)
	tx.Spitze, tx.Ort = &sp2, document.Pt(150, 140)
	s, id = drehSitzung(t, tx)
	m, _ := document.DrehMitte(tx)
	soll := document.NeueDrehung(90, m).Gedreht(sp2)
	if !s.Drehe(90) {
		t.Fatal("Drehe(90)")
	}
	if p := *objektVon(t, s, id).(document.Text).Spitze; !fast(p, soll) {
		t.Errorf("Spitze im Bild: %v, Soll %v", p, soll)
	}
}

// F-1385: Ein gedrehter Text bleibt bei jeder Änderung seines Schilds an Ort und Stelle: Die gedrehte obere linke Ecke
// des Schilds wandert höchstens 1 px. Ungedreht bleibt der Ort, wie er war.
func TestGedrehterTextBleibtStehen(t *testing.T) {
	gelb := color.NRGBA{R: 255, G: 255, A: 255}
	basis := document.Text{Ort: document.Pt(150, 120), Inhalt: "Hallo Welt", Schriftgrad: 20,
		Farbe: color.NRGBA{A: 255}, Hintergrund: gelb}
	wege := []struct {
		name string
		tu   func(s *Sitzung) bool
	}{
		{"Texteingabe", func(s *Sitzung) bool {
			return s.TextBearbeiten() && s.Tippe(" und noch viel mehr Text") && s.TextBestaetigen()
		}},
		{"Schriftgrad", func(s *Sitzung) bool { return s.SetzeSchriftgrad(40) }},
		{"Schrift", func(s *Sitzung) bool { return s.SetzeSchrift(fonts.GoMono) }},
		{"Fett", func(s *Sitzung) bool { return s.SchalteStil(StilFett) }},
		{"feste Breite", func(s *Sitzung) bool { return s.SchalteFesteBreite() }},
		{"Schnellstil", func(s *Sitzung) bool {
			st := EingebauteSchnellstile(SchnellText)[0]
			return s.SetzeSchriftgrad(40) && s.WendeSchnellstilAn(st)
		}},
		{"Schriftgrad in der Eingabe", func(s *Sitzung) bool {
			return s.TextBearbeiten() && !s.SetzeSchriftgrad(40) && s.TextBestaetigen()
		}},
	}
	for _, w := range []float64{90, 30, -135} {
		for _, weg := range wege {
			g, _ := document.MitDrehung(basis, w)
			s, id := drehSitzung(t, g)
			alt := objektVon(t, s, id)
			vor := document.SchildEcke(alt.(document.Text))
			if !weg.tu(s) {
				t.Errorf("%v° %s: wirkt nicht", w, weg.name)
				continue
			}
			n := objektVon(t, s, id).(document.Text)
			if document.Gleich(n, alt) {
				t.Errorf("%v° %s: der Text hat sich nicht geändert", w, weg.name)
			}
			if d := document.SchildEcke(n).Minus(vor).Laenge(); d > 1 {
				t.Errorf("%v° %s: gedrehter Text springt um %.1f px", w, weg.name, d)
			}
			if document.WinkelVon(n) != w {
				t.Errorf("%v° %s: Winkel %v", w, weg.name, document.WinkelVon(n))
			}
		}
	}
	// Ungedreht bleibt der Ort.
	for _, weg := range wege {
		s, id := drehSitzung(t, basis)
		if !weg.tu(s) {
			t.Errorf("ungedreht %s: wirkt nicht", weg.name)
			continue
		}
		if o := objektVon(t, s, id).(document.Text).Ort; o != basis.Ort {
			t.Errorf("ungedreht %s: Ort %v, Soll %v", weg.name, o, basis.Ort)
		}
	}
}

// F-1385: Auch mehrere gewählte gedrehte Texte bleiben stehen (setzeMehrere); die Spitze einer Sprechblase bleibt, wo
// sie ist.
func TestGedrehteTexteMehrereBleibenStehen(t *testing.T) {
	sp := document.Pt(60, 260)
	a := document.Text{Ort: document.Pt(80, 60), Inhalt: "Eins", Schriftgrad: 20, Farbe: color.NRGBA{A: 255}}
	b := document.Text{Ort: document.Pt(220, 160), Inhalt: "Zwei drei", Schriftgrad: 18, Farbe: color.NRGBA{A: 255},
		Hintergrund: color.NRGBA{G: 200, A: 255}, Spitze: &sp}
	ga, _ := document.MitDrehung(a, 90)
	gb, _ := document.MitDrehung(b, -40)
	s, ia := drehSitzung(t, ga)
	ib, err := s.D.Hinzufuegen(gb)
	if err != nil {
		t.Fatal(err)
	}
	if !s.SchalteGewaehlt(ib) || s.AnzahlGewaehlt() != 2 {
		t.Fatal("zweiten Text nicht gewählt")
	}
	va, vb := document.SchildEcke(objektVon(t, s, ia).(document.Text)), document.SchildEcke(objektVon(t, s, ib).(document.Text))
	if !s.SetzeSchriftgrad(36) {
		t.Fatal("SetzeSchriftgrad mehrerer wirkt nicht")
	}
	na, nb := objektVon(t, s, ia).(document.Text), objektVon(t, s, ib).(document.Text)
	if na.Schriftgrad != 36 || nb.Schriftgrad != 36 {
		t.Fatalf("Schriftgrad %v, %v", na.Schriftgrad, nb.Schriftgrad)
	}
	if d := document.SchildEcke(na).Minus(va).Laenge(); d > 1 {
		t.Errorf("erster Text springt um %.1f px", d)
	}
	if d := document.SchildEcke(nb).Minus(vb).Laenge(); d > 1 {
		t.Errorf("zweiter Text springt um %.1f px", d)
	}
	if *nb.Spitze != sp {
		t.Errorf("Spitze gewandert: %v", *nb.Spitze)
	}
}

// F-1386: Der Druck, der eine Texteingabe bestätigt, beginnt keinen Drehzug, auch wo der (in der Eingabe nicht
// gezeigte) Drehgriff läge.
func TestDruckBestaetigtTextOhneDrehzug(t *testing.T) {
	tx := document.Text{Ort: document.Pt(150, 120), Inhalt: "Hallo", Schriftgrad: 20, Farbe: color.NRGBA{A: 255}}
	s, id := drehSitzung(t, tx)
	g, _, ok := s.Drehgriff()
	if !ok {
		t.Fatal("kein Drehgriff")
	}
	if !s.TextBearbeiten() {
		t.Fatal("TextBearbeiten")
	}
	s.Druecken(g, TastePrimaer)
	if s.zug == zugDrehen {
		t.Error("der bestätigende Druck beginnt einen Drehzug")
	}
	s.Ziehen(g.Plus(document.Pt(40, 30)))
	s.Loslassen(g.Plus(document.Pt(40, 30)))
	if w := document.WinkelVon(objektVon(t, s, id)); w != 0 {
		t.Errorf("gedreht um %v°", w)
	}
	// Der nächste Druck auf den nun gezeigten Drehgriff dreht.
	s.WaehleEbene(id)
	g, _, _ = s.Drehgriff()
	s.Druecken(g, TastePrimaer)
	if s.zug != zugDrehen {
		t.Error("ohne Texteingabe beginnt der Druck auf den Drehgriff keinen Drehzug")
	}
	s.Abbrechen()
}

// F-1389: Läge der Drehgriff außerhalb der Leinwandfläche, steht er unter der Unterkante; Treffer und Zeiger gelten
// dort.
func TestDrehgriffWeichtAus(t *testing.T) {
	k := document.Kasten{Bereich: document.R(document.Pt(100, 0), document.Pt(200, 60)), Fuellung: color.NRGBA{R: 200, A: 255}}
	s, id := drehSitzung(t, k) // Fenster 448×348, Bild ab (24, 24)
	s.SetzeDrehgriffAbstand(26)
	g, fuss, ok := s.Drehgriff()
	if !ok {
		t.Fatal("kein Drehgriff")
	}
	if g.Y < 0 || g.Y > 348 || g.X < 0 || g.X > 448 {
		t.Fatalf("Drehgriff %v außerhalb der Leinwandfläche", g)
	}
	if !fast(fuss, f(150, 60)) || !fast(g, f(150, 86)) {
		t.Errorf("Drehgriff %v, Fuß %v; Soll unter der Unterkante (%v, %v)", g, fuss, f(150, 86), f(150, 60))
	}
	if z := s.Zeiger(&g); z != ZeigerDrehen {
		t.Errorf("Zeiger am ausgewichenen Drehgriff: %d", z)
	}
	m := f(150, 30)
	s.Druecken(g, TastePrimaer)
	s.Ziehen(m.Plus(document.Pt(-50, 0))) // vom Griff unten nach links: 90° im Uhrzeigersinn
	if w := document.WinkelVon(objektVon(t, s, id)); w != 90 {
		t.Errorf("Ziehen am ausgewichenen Drehgriff: %v°, Soll 90", w)
	}
	s.Abbrechen()
	// Läge er auch unten außerhalb (Objekt über die ganze Höhe), bleibt er oben.
	k.Bereich = document.R(document.Pt(100, 0), document.Pt(200, 300))
	s, _ = drehSitzung(t, k)
	s.SetzeDrehgriffAbstand(26)
	if g, _, _ := s.Drehgriff(); !fast(g, f(150, -26)) {
		t.Errorf("Drehgriff %v, Soll über der Oberkante %v (unten wäre auch außerhalb)", g, f(150, -26))
	}
	// Weiter unten im Bild bleibt er oben.
	k.Bereich = document.R(document.Pt(100, 100), document.Pt(200, 160))
	s, _ = drehSitzung(t, k)
	s.SetzeDrehgriffAbstand(26)
	if g, _, _ := s.Drehgriff(); !fast(g, f(150, 74)) {
		t.Errorf("Drehgriff %v, Soll über der Oberkante %v", g, f(150, 74))
	}
}

// F-1391: Die Fußzeile nennt bei einem gedrehten Objekt seine eigene Größe, nicht die der Hülle.
func TestFussGroesseGedreht(t *testing.T) {
	k := document.Kasten{Bereich: document.R(document.Pt(100, 100), document.Pt(200, 140)), Fuellung: color.NRGBA{R: 200, A: 255}}
	g, _ := document.MitDrehung(k, 45)
	s, _ := drehSitzung(t, g)
	for _, ff := range s.FussFelder(nil) {
		if ff.Art == FeldAuswahl && (ff.Groesse.X != 100 || ff.Groesse.Y != 40) {
			t.Errorf("Fußzeile %v, Soll 100 × 40", ff.Groesse)
		}
	}
}

// F-1390 (M1): Alt als Taste rechnet einen laufenden Drehzug sofort neu (der Fang an 90° fällt weg).
func TestAltTasteImDrehzug(t *testing.T) {
	s, k := drehSitzung(t, nil)
	g, _, _ := s.Drehgriff()
	m := f(150, 130)
	w := 91.5 * math.Pi / 180
	p := m.Plus(document.Pt(math.Sin(w), -math.Cos(w)).Mal(60))
	s.Druecken(g, TastePrimaer)
	s.Ziehen(p)
	if w := document.WinkelVon(objektVon(t, s, k)); w != 90 {
		t.Fatalf("ohne Alt: %v°", w)
	}
	s.AltTaste(true)
	if w := document.WinkelVon(objektVon(t, s, k)); math.Abs(w-91.5) > 0.01 {
		t.Errorf("Alt als Taste: %v°, Soll 91,5", w)
	}
	s.AltTaste(false)
	if w := document.WinkelVon(objektVon(t, s, k)); w != 90 {
		t.Errorf("Alt losgelassen: %v°, Soll 90", w)
	}
	s.Abbrechen()
}

// F-1390 (M2): Drehen bestätigt eine laufende Texteingabe und dreht dann.
func TestDreheBestaetigtTexteingabe(t *testing.T) {
	tx := document.Text{Ort: document.Pt(100, 100), Inhalt: "Hallo", Schriftgrad: 20, Farbe: color.NRGBA{A: 255}}
	s, id := drehSitzung(t, tx)
	if !s.TextBearbeiten() || !s.Tippe("X") {
		t.Fatal("Texteingabe")
	}
	if !s.Drehe(90) {
		t.Fatalf("Drehe in der Texteingabe: %v", s.DrehenGrund())
	}
	o := objektVon(t, s, id).(document.Text)
	if s.TextLaeuft() || o.Inhalt != "HalloX" || o.Drehung != 90 {
		t.Errorf("nach Drehe: Eingabe %v, Inhalt %q, Winkel %v", s.TextLaeuft(), o.Inhalt, o.Drehung)
	}
}

// F-1390 (M4): Der Drehrahmen eines Texts ist seine Hülle samt Spitze (die Sprechblase dreht samt Spitze im Rahmen).
func TestDrehRahmenTextMitSpitze(t *testing.T) {
	sp := document.Pt(60, 260)
	tx := document.Text{Ort: document.Pt(150, 120), Inhalt: "Blase", Schriftgrad: 20, Farbe: color.NRGBA{A: 255},
		Hintergrund: color.NRGBA{G: 200, A: 255}, Spitze: &sp}
	g, _ := document.MitDrehung(tx, 30)
	r, _ := drehRahmen(g)
	l := document.Lokal(g).(document.Text)
	if r != l.Huelle() {
		t.Errorf("Drehrahmen %v, Soll die Hülle samt Spitze %v", r, l.Huelle())
	}
	if p := *l.Spitze; p.X < r.Min.X-1e-9 || p.X > r.Max.X+1e-9 || p.Y < r.Min.Y-1e-9 || p.Y > r.Max.Y+1e-9 {
		t.Errorf("lokale Spitze %v außerhalb des Drehrahmens %v", p, r)
	}
}

// F-1390 (M7): Menü und Kürzel drehen keine gesperrte Ebene.
func TestDreheGesperrt(t *testing.T) {
	k := document.Kasten{Bereich: document.R(document.Pt(100, 100), document.Pt(200, 160)), Fuellung: color.NRGBA{A: 255}}
	k.Gesperrt = true
	s, id := drehSitzung(t, k)
	if g := s.DrehenGrund(); g != DrehGrundGesperrt {
		t.Errorf("DrehenGrund %v, Soll gesperrt", g)
	}
	if s.Drehe(90) || document.WinkelVon(objektVon(t, s, id)) != 0 {
		t.Error("gesperrte Ebene gedreht")
	}
	// Die Leiste zeigt die Zeile „Rotation“, aber grau (F-1649, Mutant DC10).
	if i := s.Seitenleiste(); !i.Drehung || i.DrehungAn {
		t.Errorf("Leiste an gesperrter Ebene: gezeigt %v, bedienbar %v (Soll gezeigt, grau)", i.Drehung, i.DrehungAn)
	}
}

// F-1390 (M11): In der Texteingabe gibt es keinen Drehgriff.
func TestKeinDrehgriffInTexteingabe(t *testing.T) {
	tx := document.Text{Ort: document.Pt(150, 120), Inhalt: "Hallo", Schriftgrad: 20, Farbe: color.NRGBA{A: 255}}
	s, _ := drehSitzung(t, tx)
	if _, _, ok := s.Drehgriff(); !ok {
		t.Fatal("ohne Eingabe kein Drehgriff")
	}
	if !s.TextBearbeiten() {
		t.Fatal("TextBearbeiten")
	}
	if _, _, ok := s.Drehgriff(); ok {
		t.Error("Drehgriff in der Texteingabe")
	}
}

// F-1390 (M12): Die Spitze einer gedrehten Sprechblase rastet weiter an Kanten anderer Objekte ein.
func TestSpitzeGedrehtRastetEin(t *testing.T) {
	sp := document.Pt(60, 220)
	tx := document.Text{Ort: document.Pt(150, 120), Inhalt: "Blase", Schriftgrad: 20, Farbe: color.NRGBA{A: 255},
		Hintergrund: color.NRGBA{G: 200, A: 255}, Spitze: &sp}
	g, _ := document.MitDrehung(tx, 30)
	s, id := drehSitzung(t, g)
	kasten := document.Kasten{Bereich: document.R(document.Pt(250, 20), document.Pt(330, 60)), Fuellung: color.NRGBA{B: 200, A: 255}}
	if _, err := s.D.Hinzufuegen(kasten); err != nil {
		t.Fatal(err)
	}
	s.WaehleEbene(id)
	s.Druecken(f(60, 220), TastePrimaer)
	s.Ziehen(f(247, 240))
	s.Loslassen(f(247, 240))
	if p := *objektVon(t, s, id).(document.Text).Spitze; math.Abs(p.X-250) > 1e-6 {
		t.Errorf("Spitze %v rastet nicht auf die Kante x = 250 ein", p)
	}
}

// F-1390 (M13): Die Regel der Seitengriffe (F-1297) prüft am gedrehten Text im ungedrehten Rahmen: Ein Punkt neben
// dem gedrehten Schild, aber in seiner Hülle, gehört dem Griff.
func TestSeitengriffGedrehtLokal(t *testing.T) {
	tx := document.Text{Ort: document.Pt(150, 120), Inhalt: "Hallo Welt", Schriftgrad: 30, Farbe: color.NRGBA{A: 255},
		Hintergrund: color.NRGBA{R: 255, G: 255, A: 255}}
	g, _ := document.MitDrehung(tx, 30)
	s, _ := drehSitzung(t, g)
	s.SetzeWerkzeug(WerkzeugText)
	dr := document.DrehungVon(g)
	var w document.Punkt
	for _, gr := range Griffe(g) {
		if gr.Art == GriffW {
			w = gr.Ort
		}
	}
	aussen := dr.Gedreht(dr.Lokal(w).Plus(document.Pt(-2, 0))) // 2 px links neben dem Schild, lokal
	h := g.Grenzen()
	if aussen.X <= h.Min.X || aussen.X >= h.Max.X || aussen.Y <= h.Min.Y || aussen.Y >= h.Max.Y {
		t.Fatalf("Prüfpunkt %v liegt nicht in der Hülle %v", aussen, h)
	}
	if !s.seitengriffGilt(g, GriffW, aussen) {
		t.Error("neben dem gedrehten Schild gilt der Seitengriff nicht")
	}
	innen := dr.Gedreht(dr.Lokal(w).Plus(document.Pt(4, 0)))
	if s.seitengriffGilt(g, GriffW, innen) {
		t.Error("im gedrehten Schild gilt der Seitengriff im Textwerkzeug")
	}
}

// F-1390: Am gedrehten Objekt bleibt beim Ziehen jedes Griffs der lokale Rahmen starr: Was der Griff nicht bewegt
// (Gegenecke, Gegenseite), steht danach an derselben Stelle im Bild.
func TestGriffGedrehtRahmenStarr(t *testing.T) {
	k := document.Kasten{Bereich: document.R(document.Pt(100, 100), document.Pt(200, 160)), Fuellung: color.NRGBA{A: 255}}
	tx := document.Text{Ort: document.Pt(100, 100), Inhalt: "Ein Text zum Umbrechen", Schriftgrad: 20,
		Farbe: color.NRGBA{A: 255}, BreiteGrenze: 160}
	st := document.Stempel{Name: "check", Bereich: document.R(document.Pt(100, 100), document.Pt(148, 148)), Farbe: color.NRGBA{A: 255}}
	for _, o := range []document.Objekt{k, tx, st} {
		g, _ := document.MitDrehung(o, 35)
		dr := document.DrehungVon(g)
		l := document.Lokal(g)
		for _, gr := range Griffe(g) {
			if gr.Art == GriffSpitze {
				continue
			}
			neu := ZieheGriff(g, gr.Art, gr.Ort.Plus(document.Pt(13, -7)))
			ndr := document.DrehungVon(neu)
			// Ecken des lokalen Rahmens, die der Griff nicht bewegt: gleich in alt und neu (lokal), gleich im Bild.
			for _, a := range Griffe(l) {
				for _, b := range Griffe(document.Lokal(neu)) {
					if a.Art == b.Art && a.Art != gr.Art && fast(a.Ort, b.Ort) && !fast(dr.Gedreht(a.Ort), ndr.Gedreht(b.Ort)) {
						t.Errorf("%T Griff %d: Griff %d wandert im Bild %v → %v", o, gr.Art, a.Art,
							dr.Gedreht(a.Ort), ndr.Gedreht(b.Ort))
					}
				}
			}
		}
	}
}
