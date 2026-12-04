// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"go/ast"
	"go/parser"
	"go/token"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// ADR-0062 Konsequenzen: Jede Objektart sagt, wie sie sich dreht. Der Test sucht alle Typen des Pakets mit der Methode
// mitKennung (Objektarten) und verlangt für jede einen Eintrag hier — eine neue Art ohne Entscheidung fällt auf.
func TestJedeObjektartHatDrehart(t *testing.T) {
	soll := map[string]struct {
		o   Objekt
		art Drehart
	}{
		"Kasten":   {Kasten{}, DrehtMitWinkel},
		"Text":     {Text{}, DrehtMitWinkel},
		"Nummer":   {Nummer{}, DrehtMitWinkel},
		"Stempel":  {Stempel{}, DrehtMitWinkel},
		"Pfeil":    {Pfeil{}, DrehtUeberPunkte},
		"Freihand": {Freihand{}, DrehtUeberPunkte},
		"Vieleck":  {Vieleck{}, DrehtUeberPunkte},
		"Lupe":     {Lupe{}, DrehtNicht},
	}
	dateien, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fs := token.NewFileSet()
	var arten []string
	for _, n := range dateien {
		if strings.HasSuffix(n, "_test.go") {
			continue
		}
		src, err := os.ReadFile(n)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fs, n, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || fd.Name.Name != "mitKennung" {
				continue
			}
			if id, ok := fd.Recv.List[0].Type.(*ast.Ident); ok {
				arten = append(arten, id.Name)
			}
		}
	}
	sort.Strings(arten)
	if len(arten) != len(soll) {
		t.Errorf("Objektarten %v, Tabelle hat %d Einträge", arten, len(soll))
	}
	for _, a := range arten {
		e, ok := soll[a]
		if !ok {
			t.Errorf("Objektart %s ohne Entscheidung zum Drehen (ADR-0062): Eintrag hier und in DrehartVon", a)
			continue
		}
		if got := DrehartVon(e.o); got != e.art {
			t.Errorf("%s: Drehart %d, Soll %d", a, got, e.art)
		}
	}
	if DrehartVon(Kasten{Aussen: true}) != DrehtNicht {
		t.Error("Spotlight dreht nicht (ADR-0062 Punkt 1)")
	}
}

func TestNormDrehung(t *testing.T) {
	for _, tc := range []struct{ w, soll float64 }{
		{0, 0}, {360, 0}, {-360, 0}, {180, 180}, {-180, 180}, {190, -170}, {-190, 170}, {540, 180}, {-540, 180},
		{90, 90}, {270, -90}, {-270, 90}, {12.3449, 12.34}, {12.3451, 12.35}, {179.996, 180}, {-179.996, 180},
		{-0.004, 0}, {1e9 + 0.5, -79.5}, {math.NaN(), 0}, {math.Inf(1), 0}, {math.Inf(-1), 0},
	} {
		got := NormDrehung(tc.w)
		if got != tc.soll || got == 0 && math.Signbit(got) {
			t.Errorf("NormDrehung(%v) = %v, Soll %v", tc.w, got, tc.soll)
		}
		if !DrehungGueltig(got) {
			t.Errorf("NormDrehung(%v) = %v nicht gültig", tc.w, got)
		}
	}
	for _, w := range []float64{-180, 180.0001, -200, math.NaN()} {
		if DrehungGueltig(w) {
			t.Errorf("DrehungGueltig(%v)", w)
		}
	}
}

// Gedreht und Lokal sind Umkehrungen; im Uhrzeigersinn bei y nach unten (wie SVG rotate): rechts wird unten.
// Vielfache von 90° rechnen genau.
func TestDrehungRechnung(t *testing.T) {
	m := Pt(10, 20)
	for _, tc := range []struct {
		w    float64
		soll Punkt
	}{{90, Pt(10, 21)}, {180, Pt(9, 20)}, {-90, Pt(10, 19)}, {270, Pt(10, 19)}, {-180, Pt(9, 20)}} {
		dr := NeueDrehung(tc.w, m)
		if got := dr.Gedreht(Pt(11, 20)); got != tc.soll {
			t.Errorf("%v°: %v, Soll %v (genau)", tc.w, got, tc.soll)
		}
	}
	dr := NeueDrehung(30, m)
	p := Pt(-3.7, 44.1)
	if q := dr.Lokal(dr.Gedreht(p)); q.Minus(p).Laenge() > 1e-12 {
		t.Errorf("Lokal(Gedreht(p)) = %v, Soll %v", q, p)
	}
	g := dr.Gedreht(Pt(11, 20))
	if math.Abs(g.X-(10+math.Cos(math.Pi/6))) > 1e-12 || math.Abs(g.Y-(20+math.Sin(math.Pi/6))) > 1e-12 {
		t.Errorf("30°: %v", g)
	}
	if NeueDrehung(0, m).Gedreht(p) != p || (Drehung{}).Lokal(p) != p || !(Drehung{}).Null() {
		t.Error("Nulldrehung ändert den Punkt")
	}
	v := []Punkt{p}
	if &NeueDrehung(0, m).Vieleck(v)[0] != &v[0] {
		t.Error("Vieleck ohne Drehung kopiert")
	}
	if h := NeueDrehung(90, Pt(0, 0)).Huelle(R(Pt(0, 0), Pt(4, 2))); h != R(Pt(-2, 0), Pt(0, 4)) {
		t.Errorf("Hülle %v", h)
	}
}

// Grenzen gedreht: das achsparallele Rechteck um die gedrehte Gestalt; die Ellipse genau, die Nummer mit dem Kreis.
func TestGrenzenGedreht(t *testing.T) {
	st := Strich{Farbe: color.NRGBA{A: 255}, Breite: 2}
	k := Kasten{Bereich: R(Pt(0, 0), Pt(100, 50)), Strich: st, Drehung: 90}
	if g := k.Grenzen(); g != R(Pt(24, -26), Pt(76, 76)) {
		t.Errorf("Kasten 90°: %v", g)
	}
	e := k
	e.Form, e.Drehung = FormEllipse, 45
	g := e.Grenzen()
	h := math.Sqrt((51*51 + 26*26) / 2.0)
	if math.Abs(g.Min.X-(50-h)) > 1e-9 || math.Abs(g.Max.Y-(25+h)) > 1e-9 {
		t.Errorf("Ellipse 45°: %v, Soll Halbmaß %v", g, h)
	}
	if g, s := (Kasten{Bereich: R(Pt(0, 0), Pt(10, 10)), Aussen: true, Drehung: 30}).Grenzen(),
		R(Pt(0, 0), Pt(10, 10)); g != s {
		t.Errorf("Spotlight dreht nicht: %v", g)
	}
	sp := Stempel{Name: "check", Bereich: R(Pt(0, 0), Pt(40, 20)), Drehung: -90}
	if g := sp.Grenzen(); g != R(Pt(10, -10), Pt(30, 30)) {
		t.Errorf("Stempel −90°: %v", g)
	}
	n := Nummer{Mitte: Pt(50, 50), Wert: 7, Radius: 10}
	n2 := n
	n2.Drehung = 90
	if !enthaltenIn(n.Grenzen(), n2.Grenzen()) || !enthaltenIn(Reichweite(n), Reichweite(n2)) {
		t.Errorf("Nummer 90°: %v / %v, Reichweite %v / %v", n.Grenzen(), n2.Grenzen(), Reichweite(n), Reichweite(n2))
	}
	tx := Text{Ort: Pt(100, 100), Inhalt: "Ein langer Text", Schriftgrad: 20, Farbe: color.NRGBA{A: 255}}
	tdreh := tx
	tdreh.Drehung = 90
	a, b := tx.Grenzen(), tdreh.Grenzen()
	if math.Abs(a.Breite()-b.Hoehe()) > 1e-9 || math.Abs(a.Hoehe()-b.Breite()) > 1e-9 {
		t.Errorf("Text 90°: %v gegen %v", a, b)
	}
	if m := DrehungVon(tdreh).Mitte; m != mitteVon(a) {
		t.Errorf("Mitte der Drehung %v, Soll Mitte des Schilds %v", m, mitteVon(a))
	}
	if m := DrehungVon(k).Mitte; m != Pt(50, 25) {
		t.Errorf("Mitte des Kastens %v", m)
	}
	if ra, rb := Reichweite(tx), Reichweite(tdreh); math.Abs(ra.Breite()-rb.Hoehe()) > 1e-9 ||
		math.Abs(ra.Hoehe()-rb.Breite()) > 1e-9 || !enthaltenIn(rb, b) {
		t.Errorf("Reichweite 90°: %v gegen %v (Grenzen %v)", ra, rb, b)
	}
}

func enthaltenIn(innen, aussen Rechteck) bool {
	return innen.Min.X >= aussen.Min.X-1e-9 && innen.Min.Y >= aussen.Min.Y-1e-9 && innen.Max.X <= aussen.Max.X+1e-9 &&
		innen.Max.Y <= aussen.Max.Y+1e-9
}

// Treffer prüfen lokal: ein Punkt im gedrehten Stempel bzw. Text trifft, die freie Ecke der Hülle nicht.
func TestEnthaeltGedreht(t *testing.T) {
	sp := Stempel{Name: "check", Bereich: R(Pt(0, 0), Pt(100, 10)), Drehung: 45}
	if !sp.Enthaelt(Pt(50+30, 5+30)) || sp.Enthaelt(Pt(5, 5)) || !sp.Enthaelt(Pt(50, 5)) {
		t.Error("Stempel 45°: Treffer nicht lokal")
	}
	tx := Text{Ort: Pt(100, 100), Inhalt: "Ein langer Text", Schriftgrad: 20, Drehung: 45}
	g := tx.Grenzen()
	if tx.Enthaelt(g.Min) || !tx.Enthaelt(mitteVon(g)) {
		t.Error("Text 45°: Treffer nicht lokal")
	}
	ohne := tx
	ohne.Drehung = 0
	if !ohne.Enthaelt(Pt(ohne.Grenzen().Min.X+1, ohne.Grenzen().Min.Y+1)) {
		t.Error("Vorbedingung")
	}
}

// Sprechblase gedreht: Dreieck, Umriss und Körper im ungedrehten Rahmen; gedreht zeigt die Spitze auf denselben Punkt
// im Original. Huelle umfasst die Spitze und die gedrehten Kreise der Gedankenblase; die Spitze trifft.
func TestSprechblaseGedreht(t *testing.T) {
	sp := Pt(300, 260)
	for _, f := range Blasenformen {
		tx := Text{Ort: Pt(100, 100), Inhalt: "Hallo", Schriftgrad: 20, Spitze: &sp, Blasenform: f,
			Hintergrund: color.NRGBA{A: 255}, Drehung: 60}
		dr := DrehungVon(tx)
		h := tx.Huelle()
		if !h.Enthaelt(sp) {
			t.Errorf("%v: Hülle %v ohne Spitze", f, h)
		}
		if a, s, b, ok := tx.Spitzendreieck(); ok {
			ecke := false
			for _, p := range Sprechblase(tx) { // der Umriss trägt die zurückgedrehte Spitze als Ecke
				ecke = ecke || p == s
			}
			if !ecke {
				t.Errorf("%v: Sprechblase ohne die lokale Spitze %v", f, s)
			}
			if dr.Gedreht(s).Minus(sp).Laenge() > 1e-9 {
				t.Errorf("%v: Spitze gedreht %v, Soll %v", f, dr.Gedreht(s), sp)
			}
			for _, p := range []Punkt{a, b} {
				if !h.Enthaelt(dr.Gedreht(p)) {
					t.Errorf("%v: Basis %v außerhalb der Hülle", f, dr.Gedreht(p))
				}
			}
			if !tx.Enthaelt(sp.Minus(sp.Minus(dr.Gedreht(a.Plus(b).Mal(0.5))).Mal(0.1))) {
				t.Errorf("%v: Punkt im Dreieck trifft nicht", f)
			}
		}
		kreise, _ := tx.Gedankenkreise()
		for _, k := range kreise {
			r := k.Rahmen()
			r = Rechteck{Min: dr.Gedreht(k.Mitte).Minus(Pt(k.Radius, k.Radius)), Max: dr.Gedreht(k.Mitte).Plus(Pt(k.Radius, k.Radius))}
			if !enthaltenIn(r, h) {
				t.Errorf("%v: Kreis %v außerhalb der Hülle %v", f, r, h)
			}
			if !tx.ImGedankenkreis(dr.Gedreht(k.Mitte), 0) {
				t.Errorf("%v: gedrehte Kreismitte trifft nicht", f)
			}
		}
		if tx.rundeForm() && f != BlaseWolke {
			m := dr.Gedreht(mitteVon(tx.lokal().lokalGrenzen()))
			if !tx.ImKoerper(m, 0) {
				t.Errorf("%v: Mitte des Körpers trifft nicht", f)
			}
			// Nahe dem rechten Ende des Körpers, gedreht: trifft nur, wenn der Punkt zurückgedreht wird.
			k := tx.lokal().lokalGrenzen()
			ende := dr.Gedreht(Pt(k.Max.X-2, (k.Min.Y+k.Max.Y)/2))
			if !tx.ImKoerper(ende, 0) {
				t.Errorf("%v: gedrehtes Ende des Körpers trifft nicht", f)
			}
		}
		l := tx.lokal()
		if l.Drehung != 0 || l.Spitze == tx.Spitze || *tx.Spitze != sp {
			t.Errorf("%v: lokal schreibt durch den Zeiger oder dreht", f)
		}
	}
}

// Gleich beachtet die Drehung; pruefe lehnt Winkel außerhalb (−180, 180], nicht endliche und das gedrehte Spotlight
// ab.
func TestDrehungGleichUndPruefe(t *testing.T) {
	sp := Pt(1, 2)
	a := Text{Ort: Pt(1, 1), Inhalt: "x", Schriftgrad: 10, Spitze: &sp, Drehung: 10}
	b := a
	b.Drehung = 11
	if Gleich(a, b) {
		t.Error("Gleich übersieht die Drehung")
	}
	st := Strich{Breite: 1}
	for _, o := range []Objekt{
		Kasten{Bereich: R(Pt(0, 0), Pt(5, 5)), Strich: st, Drehung: 181},
		Kasten{Bereich: R(Pt(0, 0), Pt(5, 5)), Strich: st, Drehung: -180},
		Kasten{Bereich: R(Pt(0, 0), Pt(5, 5)), Strich: st, Drehung: math.NaN()},
		Kasten{Bereich: R(Pt(0, 0), Pt(5, 5)), Strich: st, Aussen: true, Drehung: 10},
		Text{Ort: Pt(1, 1), Inhalt: "x", Schriftgrad: 10, Drehung: math.Inf(1)},
		Nummer{Mitte: Pt(1, 1), Radius: 3, Drehung: 200},
		Stempel{Name: "check", Bereich: R(Pt(0, 0), Pt(5, 5)), Drehung: -181},
	} {
		if o.pruefe() == nil {
			t.Errorf("%T mit Drehung angenommen: %+v", o, o)
		}
	}
	for _, o := range []Objekt{
		Kasten{Bereich: R(Pt(0, 0), Pt(5, 5)), Strich: st, Drehung: 180},
		Text{Ort: Pt(1, 1), Inhalt: "x", Schriftgrad: 10, Drehung: -179.99},
		Nummer{Mitte: Pt(1, 1), Radius: 3, Drehung: 45},
		Stempel{Name: "check", Bereich: R(Pt(0, 0), Pt(5, 5)), Drehung: 0.01},
	} {
		if err := o.pruefe(); err != nil {
			t.Errorf("%T: %v", o, err)
		}
	}
	if _, ok := MitDrehung(Kasten{Aussen: true}, 10); ok {
		t.Error("Spotlight nimmt eine Drehung")
	}
	if _, ok := MitDrehung(Pfeil{}, 10); ok {
		t.Error("Pfeil nimmt eine Drehung")
	}
	if o, ok := MitDrehung(Nummer{}, 370); !ok || WinkelVon(o) != 10 {
		t.Errorf("Nummer: %v %v", o, ok)
	}
}

// Sichtbarkeit gedreht (ADR-0062 Punkt 3): Das gedrehte Vieleck zählt, nicht seine Hülle. Ein dünner Kasten um 45°
// gedreht berührt den Zuschnitt mit seiner Hülle, nicht aber mit sich selbst.
func TestSichtbarkeitGedreht(t *testing.T) {
	d, err := Neu(image.NewNRGBA(image.Rect(0, 0, 200, 200)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeZuschnitt(image.Rect(10, 30, 30, 45)); err != nil {
		t.Fatal(err)
	}
	r := R(Pt(0, 0), Pt(100, 10))
	dr := NeueDrehung(45, mitteVon(r))
	if !d.Sichtbar(dr.Huelle(r)) {
		t.Fatal("Vorbedingung: die Hülle reicht in den Zuschnitt")
	}
	if d.rechteckSichtbar(r, dr) {
		t.Error("gedrehtes Rechteck gilt als sichtbar, obwohl nur die Hülle hineinreicht")
	}
	if !d.rechteckSichtbar(R(Pt(0, 30), Pt(100, 40)), NeueDrehung(0, Pt(0, 0))) {
		t.Error("ungedreht sichtbar")
	}
	// Berührt nur die Kante: keine positive Fläche.
	if d.rechteckSichtbar(R(Pt(-20, 30), Pt(10, 40)), NeueDrehung(90, Pt(-5, 35))) {
		t.Error("nur berührend gilt als sichtbar")
	}
	// Text um 45° mit Schild: dasselbe für TextSichtbar.
	tx := Text{Ort: Pt(0, 0), Inhalt: "WWWWWWWWWWWWWWWWWWWW", Schriftgrad: 8, Hintergrund: color.NRGBA{A: 255}, Drehung: 45}
	g := tx.lokalGrenzen()
	d2, _ := Neu(image.NewNRGBA(image.Rect(0, 0, 400, 400)))
	drt := DrehungVon(tx)
	// Ecke der Hülle, die das Schild nicht berührt: unten links.
	h := drt.Huelle(g)
	ecke := image.Rect(int(math.Ceil(h.Min.X))+1, int(math.Floor(h.Max.Y))-8, int(math.Ceil(h.Min.X))+9, int(math.Floor(h.Max.Y))-1)
	if ecke.Min.X < 0 || ecke.Min.Y < 0 {
		tx.Ort = Pt(100, 100)
		g = tx.lokalGrenzen()
		drt = DrehungVon(tx)
		h = drt.Huelle(g)
		ecke = image.Rect(int(math.Ceil(h.Min.X))+1, int(math.Floor(h.Max.Y))-8, int(math.Ceil(h.Min.X))+9, int(math.Floor(h.Max.Y))-1)
	}
	if err := d2.SetzeZuschnitt(ecke); err != nil {
		t.Fatal(err)
	}
	if !d2.Sichtbar(Reichweite(tx)) {
		t.Fatal("Vorbedingung: die Reichweite (Hülle) reicht in den Zuschnitt")
	}
	if d2.ObjektSichtbar(tx) { // F-1373: gedreht zählt das gedrehte Viereck, nicht die Hülle
		t.Errorf("gedrehter Text in der leeren Ecke %v gilt als Objekt sichtbar", ecke)
	}
	if schrift, _ := d2.TextSichtbar(tx); schrift {
		t.Errorf("gedrehter Text in der leeren Ecke %v gilt als sichtbar", ecke)
	}
	if err := d2.SetzeZuschnitt(image.Rect(int(drt.Mitte.X)-2, int(drt.Mitte.Y)-2, int(drt.Mitte.X)+2, int(drt.Mitte.Y)+2)); err != nil {
		t.Fatal(err)
	}
	if schrift, _ := d2.TextSichtbar(tx); !schrift {
		t.Error("gedrehter Text an seiner Mitte gilt als verborgen")
	}
}

// Sprechblase gedreht: Dreieck sichtbar nur, wo das gedrehte Dreieck ist; Kreise der Gedankenblase gedreht.
func TestSpitzeSichtbarGedreht(t *testing.T) {
	sp := Pt(300, 300)
	tx := Text{Ort: Pt(100, 100), Inhalt: "Hallo", Schriftgrad: 20, Spitze: &sp, Hintergrund: color.NRGBA{A: 255},
		Drehung: 90}
	dr := DrehungVon(tx)
	a, s, b, ok := tx.Spitzendreieck()
	if !ok {
		t.Fatal("kein Dreieck")
	}
	m := dr.Gedreht(a.Plus(b).Mal(0.5).Plus(s).Mal(0.5)) // ein Punkt im gedrehten Dreieck
	d, _ := Neu(image.NewNRGBA(image.Rect(0, 0, 400, 400)))
	if err := d.SetzeZuschnitt(image.Rect(int(m.X)-1, int(m.Y)-1, int(m.X)+1, int(m.Y)+1)); err != nil {
		t.Fatal(err)
	}
	if _, dreieck := d.TextSichtbar(tx); !dreieck {
		t.Error("gedrehtes Dreieck gilt als verborgen")
	}
	u := a.Plus(b).Mal(0.5).Plus(s).Mal(0.5) // derselbe Punkt ungedreht: dort liegt das gedrehte Dreieck nicht
	if err := d.SetzeZuschnitt(image.Rect(int(u.X)-1, int(u.Y)-1, int(u.X)+1, int(u.Y)+1)); err != nil {
		t.Fatal(err)
	}
	if schrift, dreieck := d.TextSichtbar(tx); dreieck && !schrift && u.Minus(m).Laenge() > 30 {
		t.Error("ungedrehtes Dreieck gilt als sichtbar")
	}
	w := tx
	w.Blasenform = BlaseWolke
	kreise, _ := w.Gedankenkreise()
	if len(kreise) == 0 {
		t.Fatal("keine Kreise")
	}
	k := DrehungVon(w).Gedreht(kreise[0].Mitte)
	if err := d.SetzeZuschnitt(image.Rect(int(k.X)-1, int(k.Y)-1, int(k.X)+1, int(k.Y)+1)); err != nil {
		t.Fatal(err)
	}
	if _, dreieck := d.TextSichtbar(w); !dreieck {
		t.Error("gedrehter Kreis gilt als verborgen")
	}
}

// Körper einer runden Blase gedreht: sichtbar nur über die gedrehten Teile.
func TestKoerperSichtbarGedreht(t *testing.T) {
	sp := Pt(400, 400)
	tx := Text{Ort: Pt(100, 100), Inhalt: "Ein langer Text hier", Schriftgrad: 10, Spitze: &sp,
		Hintergrund: color.NRGBA{A: 255}, Blasenform: BlaseEllipse, Drehung: 45}
	dr := DrehungVon(tx)
	k := tx.lokal().lokalGrenzen()
	m := dr.Gedreht(Pt(k.Max.X-3, mitteVon(k).Y)) // rechtes Ende der Ellipse, gedreht
	d, _ := Neu(image.NewNRGBA(image.Rect(0, 0, 500, 500)))
	if err := d.SetzeZuschnitt(image.Rect(int(m.X)-1, int(m.Y)-1, int(m.X)+1, int(m.Y)+1)); err != nil {
		t.Fatal(err)
	}
	if !d.koerperSichtbar(tx) {
		t.Error("gedrehter Körper an seinem Ende gilt als verborgen")
	}
	u := Pt(k.Max.X-3, mitteVon(k).Y) // ungedreht: dort ist der gedrehte Körper nicht
	if err := d.SetzeZuschnitt(image.Rect(int(u.X)-1, int(u.Y)-1, int(u.X)+1, int(u.Y)+1)); err != nil {
		t.Fatal(err)
	}
	if d.koerperSichtbar(tx) {
		t.Error("ungedrehter Körper gilt als sichtbar")
	}
}

// EllipseSichtbar gedreht: Ein Rechteck ganz im Innern des Rings ist ohne Füllung unsichtbar, mit Füllung sichtbar; ein
// Rechteck in der freien Ecke der Hülle ist unsichtbar.
func TestEllipseSichtbarGedreht(t *testing.T) {
	k := Kasten{Bereich: R(Pt(0, 0), Pt(400, 100)), Strich: Strich{Farbe: color.NRGBA{A: 255}, Breite: 2},
		Form: FormEllipse, Drehung: 30}
	m := Pt(200, 50)
	innen := Rechteck{Min: m.Minus(Pt(5, 5)), Max: m.Plus(Pt(5, 5))}
	if EllipseSichtbar(k, innen) {
		t.Error("Innen ohne Füllung sichtbar")
	}
	k.Fuellung = color.NRGBA{A: 255}
	if !EllipseSichtbar(k, innen) {
		t.Error("Innen mit Füllung verborgen")
	}
	h := k.Grenzen()
	weit := Rechteck{Min: h.Max.Plus(Pt(1, 1)), Max: h.Max.Plus(Pt(9, 9))}
	if EllipseSichtbar(k, weit) {
		t.Error("außerhalb der Hülle sichtbar")
	}
	// Auf der gedrehten großen Achse im Innern: ungedreht läge der Punkt außerhalb der Ellipse.
	achse := NeueDrehung(30, m).Gedreht(Pt(350, 50))
	klein := Rechteck{Min: achse.Minus(Pt(2, 2)), Max: achse.Plus(Pt(2, 2))}
	if !EllipseSichtbar(k, klein) {
		t.Error("Innen auf der gedrehten Achse mit Füllung verborgen")
	}
	k.Fuellung = color.NRGBA{}
	if EllipseSichtbar(k, klein) {
		t.Error("Innen auf der gedrehten Achse ohne Füllung sichtbar")
	}
	auf := NeueDrehung(30, m).Gedreht(Pt(400, 50)) // auf dem gedrehten Ring
	if !EllipseSichtbar(k, Rechteck{Min: auf.Minus(Pt(1, 1)), Max: auf.Plus(Pt(1, 1))}) {
		t.Error("Ring gedreht verborgen")
	}
}
