// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Ein Ausschnitt ist eine Lupe mit Faktor 1 ohne Linie und Rahmen (Strich 0), Quelle die ganzen Ansichtspixel des
// Bereichs, Ziel daneben nach ZielPlatz; ein Schritt, danach gewählt, Werkzeug Auswählen, der Bereich ist weg
// (ADR-0063 Punkt 3, Teil c).
func TestBereichAusschnitt(t *testing.T) {
	for _, form := range []BereichForm{BereichRechteck, BereichEllipse} {
		s := bereichSitzung(t, 100, 80)
		s.SetzeBereichForm(form)
		ziehe(s, document.Pt(10.4, 12.2), document.Pt(30.6, 28.5))
		if g := s.BereichAusschnittGrund(); g != BereichGeht {
			t.Fatal(g)
		}
		vor := s.D.Stand()
		id, g := s.BereichAusschnitt("Ausschnitt")
		if g != BereichGeht {
			t.Fatal(g)
		}
		o, _ := s.D.Objekt(id)
		l, ok := o.(document.Lupe)
		if !ok {
			t.Fatalf("Objekt %T", o)
		}
		if l.Quelle != rechteck(10, 12, 31, 29) || l.Ziel.Breite() != 21 || l.Ziel.Hoehe() != 17 {
			t.Errorf("Form %v: Quelle %v, Ziel %v", form, l.Quelle, l.Ziel)
		}
		if l.Ziel.Min != document.Pt(47, 12) { // rechts daneben im Abstand LupenAbstand
			t.Errorf("Form %v: Ziel %v", form, l.Ziel)
		}
		if l.Strich.Breite != 0 || l.Name != "Ausschnitt" {
			t.Errorf("Strich %+v, Name %q", l.Strich, l.Name)
		}
		if _, _, ok := l.Linie(); ok && l.Strich.Breite > 0 {
			t.Error("Linie sichtbar")
		}
		wantForm := document.LupeRechteck
		if form == BereichEllipse {
			wantForm = document.LupeEllipse
		}
		if l.Form != wantForm {
			t.Errorf("Form %v → Lupenform %v", form, l.Form)
		}
		if s.Werkzeug != WerkzeugAuswahl || s.Auswahl != id || s.BereichSteht() {
			t.Errorf("danach: Werkzeug %v, Auswahl %d, Bereich %v", s.Werkzeug, s.Auswahl, s.BereichSteht())
		}
		// Die Leiste nennt ihn Ausschnitt (F-1452); mit Strichbreite ist er wieder eine Lupe.
		if i := s.Seitenleiste(); !i.Ausschnitt || i.Werkzeug != WerkzeugLupe {
			t.Errorf("Leiste: %+v", i)
		}
		mit := l
		mit.Strich.Breite = 2
		if istAusschnitt(mit) || istAusschnitt(document.Kasten{}) {
			t.Error("istAusschnitt mit Strich oder an einem Kasten")
		}
		s.Rueckgaengig()
		if s.D.Stand() != vor || len(s.D.Objekte()) != 0 {
			t.Error("nicht ein Schritt")
		}
	}
}

// Lasso: grau mit Erklärung; ohne Bereich: fehlt; mit voller Objektgrenze: voll.
func TestBereichAusschnittGruende(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	if g := s.BereichAusschnittGrund(); g != BereichFehlt {
		t.Errorf("ohne Bereich %v", g)
	}
	zieheLassoZug(s, fuenfeck...)
	if g := s.BereichAusschnittGrund(); g != BereichAusschnittLasso {
		t.Errorf("Lasso %v", g)
	}
	if _, g := s.BereichAusschnitt("x"); g != BereichAusschnittLasso || len(s.D.Objekte()) != 0 {
		t.Error("Lasso hat etwas angelegt")
	}
	s.SetzeBereichForm(BereichRechteck)
	for len(s.D.Objekte()) < document.MaxObjekte {
		if _, err := s.D.Hinzufuegen(document.Kasten{Bereich: rechteck(1, 1, 2, 2)}); err != nil {
			t.Fatal(err)
		}
	}
	if g := s.BereichAusschnittGrund(); g != BereichVoll {
		t.Errorf("voll %v", g)
	}
}

// [S] Der Ausschnitt zeigt, was die Ansicht zeigt: geschwärzte Pixel geschwärzt, über einer Naht ohne den verborgenen
// Streifen; das Bild im Ziel gleicht Pixel für Pixel dem Ansichtsbild unter der Quelle (im Spalt der Naht durchsichtig).
func TestBereichAusschnittZeigtGeschwaerztes(t *testing.T) {
	s := buntSitzung(t, 120, 90)
	if err := s.D.SetzeStreifen([]document.Streifen{{Von: 30, Bis: 36}}); err != nil {
		t.Fatal(err)
	}
	ziehe(s, document.Pt(20, 20), document.Pt(40, 40))
	if g := s.BereichSchwaerzen(SchwaerzSchwarz); g != BereichGeht {
		t.Fatal(g)
	}
	ziehe(s, document.Pt(10, 10), document.Pt(50, 45)) // größer als die Schwärzung, über der Naht
	id, g := s.BereichAusschnitt("a")
	if g != BereichGeht {
		t.Fatal(g)
	}
	o, _ := s.D.Objekt(id)
	l := o.(document.Lupe)
	if x, y := l.Vergroesserung(); y != 1 || x >= 1 {
		t.Logf("Vergrößerung im Original %v × %v (Quelle über dem Streifen breiter)", x, y)
	}
	q := s.D.LupenQuelle(l)
	zv := document.R(s.D.ZuAnsicht(l.Ziel.Min), s.D.ZuAnsicht(l.Ziel.Max))
	zr := image.Rect(int(l.Ziel.Min.X), int(l.Ziel.Min.Y), int(l.Ziel.Max.X), int(l.Ziel.Max.Y))
	bild := q.Zielbild(zr)
	ansicht := s.D.Ansichtsbild()
	qa := q.InAnsicht()
	if zv.Breite() != qa.Breite() || zv.Hoehe() != qa.Hoehe() {
		t.Fatalf("Faktor nicht 1 in der Ansicht: Quelle %v, Ziel %v", qa, zv)
	}
	geschwaerzt, soll := 0, 0
	for y := 0; y < zr.Dy(); y++ {
		for x := 0; x < zr.Dx(); x++ {
			vx, vy := int(qa.Min.X)+x, int(qa.Min.Y)+y
			want := ansicht.NRGBAAt(vx, vy)
			if q.ImSpalt(vx, vy) { // der durchsichtige Spalt der Naht, wie der Renderer die Ansicht zeigt
				want = color.NRGBA{}
			}
			if c := bild.NRGBAAt(zr.Min.X+x, zr.Min.Y+y); c != want {
				t.Fatalf("Pixel (%d,%d): %v, Ansicht %v", x, y, c, want)
			}
			if want == Schwaerzfarbe {
				geschwaerzt++
			}
			if ansicht.NRGBAAt(vx, vy) == Schwaerzfarbe && !q.ImSpalt(vx, vy) {
				soll++
			}
		}
	}
	if geschwaerzt == 0 || geschwaerzt != soll {
		t.Errorf("%d geschwärzte Pixel im Ausschnitt, Soll %d", geschwaerzt, soll)
	}
}

// Ohne Naht trägt der Ausschnitt jedes geschwärzte Pixel der Quelle geschwärzt.
func TestBereichAusschnittOhneNahtGeschwaerzt(t *testing.T) {
	s := buntSitzung(t, 120, 90)
	ziehe(s, document.Pt(20, 20), document.Pt(40, 40))
	if g := s.BereichSchwaerzen(SchwaerzMosaik); g != BereichGeht {
		t.Fatal(g)
	}
	nachher := s.D.Ansichtsbild()
	id, _ := s.BereichAusschnitt("a")
	o, _ := s.D.Objekt(id)
	l := o.(document.Lupe)
	zr := image.Rect(int(l.Ziel.Min.X), int(l.Ziel.Min.Y), int(l.Ziel.Max.X), int(l.Ziel.Max.Y))
	bild := s.D.LupenQuelle(l).Zielbild(zr)
	for y := range 20 {
		for x := range 20 {
			if c := bild.NRGBAAt(zr.Min.X+x, zr.Min.Y+y); c != nachher.NRGBAAt(20+x, 20+y) {
				t.Fatalf("Pixel (%d,%d): %v, verpixelt %v", x, y, c, nachher.NRGBAAt(20+x, 20+y))
			}
		}
	}
	if s.D.OriginalBild().NRGBAAt(25, 25) != nachher.NRGBAAt(25, 25) {
		t.Error("Original nicht verpixelt")
	}
}
