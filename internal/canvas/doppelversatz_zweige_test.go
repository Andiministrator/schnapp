// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Zweige der Rechnung aus F-1482, die die Tests der Nacharbeit nicht trafen (Verify Abschluss S14 V-1, F-1490;
// Mutanten DV8 bis DV13).

// zweigSitzung ist ein Bild 200×100 bei Zoom 1 mit den Objekten os.
func zweigSitzung(t *testing.T, os ...document.Objekt) *Sitzung {
	t.Helper()
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 200, 100)))
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range os {
		if _, err := d.Hinzufuegen(o); err != nil {
			t.Fatal(err)
		}
	}
	_ = d.VergissVerlauf()
	s := NeueSitzung(d)
	s.SetzeFenster(image.Pt(248, 148)) // Zoom 1
	if s.Abb.Zoom != 1 {
		t.Fatalf("Zoom %v", s.Abb.Zoom)
	}
	return s
}

func kasten(x0, y0, x1, y1 float64) document.Kasten {
	return document.Kasten{Bereich: document.R(document.Pt(x0, y0), document.Pt(x1, y1)), Fuellung: color.NRGBA{A: 255}}
}

// Gegenpole: oben links und unten rechts je ein Kasten, kleiner als der Versatz. Jede Richtung schiebt einen hinaus.
func gegenpole() []document.Objekt {
	return []document.Objekt{kasten(0, 0, 6, 6), kasten(194, 94, 200, 100)}
}

// DV8: Ist eine Strecke länger als der Bereich, beginnt sie bei 0, nicht an ihrem alten Anfang.
func TestInsIntervallZuLang(t *testing.T) {
	for _, f := range []struct{ lo, hi, max, soll float64 }{
		{5, 300, 200, 0}, {-40, 260, 200, 0}, {0, 200, 200, 0}, // länger oder gleich lang
		{-30, 20, 200, 0}, {190, 230, 200, 160}, {50, 80, 200, 50}, // hineingeschoben oder unverändert
	} {
		if g := insIntervall(f.lo, f.hi, f.max); g != f.soll {
			t.Errorf("insIntervall(%v, %v, %v) = %v, Soll %v", f.lo, f.hi, f.max, g, f.soll)
		}
	}
}

// DV9: Geht keine Richtung, ist der Versatz null (die Kopie liegt auf der Vorlage), nicht die erste Richtung.
func TestDoppelVersatzOhneRichtung(t *testing.T) {
	s := zweigSitzung(t)
	if d := s.doppelVersatz(gegenpole()); d != (document.Punkt{}) {
		t.Errorf("Versatz %v, Soll null", d)
	}
	if d := s.doppelVersatz(gegenpole()[:1]); d != document.Pt(DoppelVersatz, DoppelVersatz) {
		t.Errorf("ein Kasten oben links: Versatz %v, Soll rechts unten", d)
	}
}

// DV10: sichtbarWie prüft jedes Paar, nicht nur das erste.
func TestSichtbarWieJedesObjekt(t *testing.T) {
	s := zweigSitzung(t)
	alt := []document.Objekt{kasten(50, 40, 60, 50), kasten(150, 40, 160, 50)}
	neu := []document.Objekt{alt[0], Verschiebe(alt[1], document.Pt(100, 0))}
	if s.sichtbarWie(alt, neu) {
		t.Error("zweites Objekt verlässt das Bild, sichtbarWie meldet sichtbar")
	}
	if !s.sichtbarWie(alt, alt) {
		t.Error("unverändert gilt nicht als sichtbar")
	}
}

// DV11: Sind alle sichtbaren Richtungen belegt, rückt weiterRuecken in die erste davon (statt gar nicht).
func TestWeiterRueckenBelegteEcke(t *testing.T) {
	v := DoppelVersatz
	vorlage := kasten(186, 86, 198, 98) // unten rechts: nur links oben bleibt sichtbar
	s := zweigSitzung(t, Verschiebe(vorlage, document.Pt(-v, -v)))
	n, ok := s.weiterRuecken([]document.Objekt{vorlage}, v)
	if !ok || len(n) != 1 || n[0].Grenzen() != Verschiebe(vorlage, document.Pt(-v, -v)).Grenzen() {
		t.Errorf("ok %v, %v; Soll die belegte Ecke links oben", ok, n)
	}
	// Ganz ohne sichtbare Richtung: nichts.
	if n, ok := s.weiterRuecken(gegenpole(), v); ok || n != nil {
		t.Errorf("Gegenpole: ok %v, %v", ok, n)
	}
}

// DV12: Einfügen auf die Vorlage, keine Richtung geht: Die Kopien bleiben, wo sie sind, statt hinauszuwandern.
func TestEinfuegenOhneRichtungBleibt(t *testing.T) {
	s := zweigSitzung(t, gegenpole()...)
	ids := []int{}
	for _, o := range s.D.Objekte() {
		ids = append(ids, o.Kennung())
	}
	q := kopiere(t, s, ids...)
	neu, err := s.Einfuegen(q, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range neu {
		o, _ := s.D.Objekt(id)
		if o.Grenzen() != gegenpole()[i].Grenzen() {
			t.Errorf("Kopie %d bei %v, Soll %v", i, o.Grenzen(), gegenpole()[i].Grenzen())
		}
		if x, y := s.sichtbarIn(o); !x || !y {
			t.Errorf("Kopie %d bei %v nicht sichtbar", i, o.Grenzen())
		}
	}
}

// DV13: insBild schiebt nur, wenn das Objekt danach sichtbar ist. Staucht eine Naht das Bild bis auf ein Pixel, bleibt
// ein hineingeschobener Kasten unsichtbar und darum, wo er war.
func TestInsBildNachpruefung(t *testing.T) {
	k := kasten(-40, 40, -30, 50)
	s := zweigSitzung(t)
	if err := s.D.SetzeStreifen([]document.Streifen{{Von: 0, Bis: 199}}); err != nil {
		t.Fatal(err)
	}
	if out := s.insBild([]document.Objekt{k}); out[0].Grenzen() != k.Grenzen() {
		t.Errorf("unsichtbar verschoben nach %v, Soll unverändert %v", out[0].Grenzen(), k.Grenzen())
	}
	// Ohne Naht kommt derselbe Kasten sichtbar ins Bild.
	s = zweigSitzung(t)
	if out := s.insBild([]document.Objekt{k}); out[0].Grenzen() == k.Grenzen() {
		t.Errorf("nicht ins Bild geschoben: %v", out[0].Grenzen())
	} else if x, y := s.sichtbarIn(out[0]); !x || !y {
		t.Errorf("nach %v geschoben, nicht sichtbar", out[0].Grenzen())
	}
}
