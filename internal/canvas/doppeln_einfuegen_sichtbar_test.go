// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

func eckSitzung(t *testing.T) (*Sitzung, int) {
	t.Helper()
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 200, 100)))
	if err != nil {
		t.Fatal(err)
	}
	// 12×12 px unten rechts in der Ecke, ganz sichtbar
	id, err := d.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(186, 86), document.Pt(198, 98)), Fuellung: color.NRGBA{A: 255}})
	if err != nil {
		t.Fatal(err)
	}
	_ = d.VergissVerlauf()
	s := NeueSitzung(d)
	s.SetzeFenster(image.Pt(248, 148)) // Zoom 1
	return s, id
}

// Kritik A des Sprint-Abschlusses 14 (F-1482): Die Regel MinSichtbar (kein Objekt verlässt das sichtbare Bild; Verschieben, Griffe,
// Drehen, Setter, Ausrichten und Verteilen halten sie) gilt auch für Doppeln (Strg+D, Knopf der Ebenenliste,
// Kontextmenü). Sollwert: Die Kopie bleibt auf beiden Achsen sichtbar oder Doppeln lehnt ab.
//
// Aufruf: go test ./internal/canvas -run 'TestDoppelnBleibtImBild|TestEinfuegen' -v
func TestDoppelnBleibtImBild(t *testing.T) {
	s, id := eckSitzung(t)
	if !s.WaehleEbene(id) {
		t.Fatal("wählen")
	}
	for i := 1; i <= 3; i++ {
		if !s.Doppeln() {
			t.Logf("Doppeln %d abgelehnt (in Ordnung): %v", i, s.Abgelehnt())
			return
		}
		o, _ := s.D.Objekt(s.Auswahl)
		x, y := s.sichtbarIn(o)
		t.Logf("Kopie %d bei %v: sichtbar x=%v y=%v, wählbar=%v, verborgene Objekte=%d", i, o.Grenzen(), x, y, s.waehlbar(o.Kennung()), s.VerborgeneObjekte())
		if !x || !y {
			t.Errorf("Kopie %d bei %v liegt außerhalb des Bilds 200×100", i, o.Grenzen())
		}
	}
}

// Dasselbe über Kopieren und Einfügen an derselben Stelle (ADR-0045 Punkt 3: „rückt um den Versatz des Doppelns
// weiter“): Sollwert wie oben.
func TestEinfuegenWandertNichtAusDemBild(t *testing.T) {
	s, id := eckSitzung(t)
	q := kopiere(t, s, id)
	for i := 1; i <= 3; i++ {
		neu, err := s.Einfuegen(q, nil)
		if err != nil {
			t.Logf("Einfügen %d abgelehnt (in Ordnung): %v", i, err)
			return
		}
		o, _ := s.D.Objekt(neu[0])
		x, y := s.sichtbarIn(o)
		t.Logf("Eingefügtes %d bei %v: sichtbar x=%v y=%v", i, o.Grenzen(), x, y)
		if !x || !y {
			t.Errorf("Eingefügtes %d bei %v liegt außerhalb des Bilds 200×100", i, o.Grenzen())
		}
	}
}

// Kritik A des Sprint-Abschlusses 14 (F-1482): Zwei Objekte, die in einer großen Aufnahme weit auseinander liegen, werden in eine
// kleine Aufnahme eingefügt. Sollwert (Regel MinSichtbar, ADR-0045 Punkt 3 „Lage im sichtbaren Bild“): Jedes
// eingefügte Objekt ist im Ziel auf beiden Achsen sichtbar — oder das Einfügen lehnt ab.
//
// Aufruf: go test ./internal/canvas -run TestEinfuegenGroesserAlsZielBleibtSichtbar -v
func TestEinfuegenGroesserAlsZielBleibtSichtbar(t *testing.T) {
	gross, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 3000, 2000)))
	if err != nil {
		t.Fatal(err)
	}
	var ids []int
	for _, p := range []document.Punkt{document.Pt(20, 20), document.Pt(2900, 1900)} {
		id, err := gross.Hinzufuegen(document.Kasten{Bereich: document.R(p, p.Plus(document.Pt(40, 40))), Fuellung: color.NRGBA{A: 255}})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	quelle := NeueSitzung(gross)
	quelle.SetzeFenster(image.Pt(1000, 700))
	q := kopiere(t, quelle, ids...)

	ziel := dreiKaesten(t) // 200×100
	neu, err := ziel.Einfuegen(q, nil)
	if err != nil {
		t.Logf("Einfügen abgelehnt (auch in Ordnung): %v", err)
		return
	}
	for _, id := range neu {
		o, _ := ziel.D.Objekt(id)
		x, y := ziel.sichtbarIn(o)
		if !x || !y {
			t.Errorf("eingefügtes Objekt %d bei %v ist im Ziel 200×100 nicht sichtbar (x=%v y=%v), Treffer auf der Leinwand unmöglich",
				id, o.Grenzen(), x, y)
		}
	}
	// Folge: Verschieben des sichtbaren zieht das unsichtbare mit; lässt sich das unsichtbare je wieder hereinholen?
	t.Logf("Auswahl nach dem Einfügen: %v", ziel.Gewaehlt())
}

// F-1482: Auch Doppeln mehrerer (ein Schritt für alle gewählten) hält jede Kopie im Bild; am rechten unteren Rand
// gehen alle in dieselbe andere Ecke.
func TestDoppelnMehrererBleibtImBild(t *testing.T) {
	s, id := eckSitzung(t)
	id2, err := s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(150, 86), document.Pt(162, 98)), Fuellung: color.NRGBA{A: 255}})
	if err != nil {
		t.Fatal(err)
	}
	s.setzeAuswahl(id, []int{id, id2})
	if !s.Doppeln() {
		t.Fatalf("Doppeln mehrerer abgelehnt: %v", s.Abgelehnt())
	}
	neu := s.Gewaehlt()
	if len(neu) != 2 {
		t.Fatalf("gewählt nach dem Doppeln: %v", neu)
	}
	for _, k := range neu {
		o, _ := s.D.Objekt(k)
		if x, y := s.sichtbarIn(o); !x || !y {
			t.Errorf("Kopie %d bei %v liegt außerhalb des Bilds 200×100", k, o.Grenzen())
		}
		if o.Grenzen().Min.Y != 76 {
			t.Errorf("Kopie %d bei %v: erwartet nach oben versetzt (y 76)", k, o.Grenzen())
		}
	}
}

// F-1482: Am unteren Rand rückt Einfügen nach oben weiter und nimmt dabei eine freie Ecke: zweimal Einfügen landet an
// zwei verschiedenen Stellen, nicht zweimal auf derselben.
func TestEinfuegenAmRandNimmtFreieEcke(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 200, 100)))
	if err != nil {
		t.Fatal(err)
	}
	id, err := d.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(100, 86), document.Pt(112, 98)), Fuellung: color.NRGBA{A: 255}})
	if err != nil {
		t.Fatal(err)
	}
	_ = d.VergissVerlauf()
	s := NeueSitzung(d)
	s.SetzeFenster(image.Pt(248, 148)) // Zoom 1
	q := kopiere(t, s, id)
	var lagen []document.Punkt
	for i := 1; i <= 2; i++ {
		neu, err := s.Einfuegen(q, nil)
		if err != nil {
			t.Fatal(err)
		}
		o, _ := s.D.Objekt(neu[0])
		if x, y := s.sichtbarIn(o); !x || !y {
			t.Errorf("Eingefügtes %d bei %v nicht sichtbar", i, o.Grenzen())
		}
		lagen = append(lagen, o.Grenzen().Min)
	}
	if want := []document.Punkt{document.Pt(110, 76), document.Pt(90, 76)}; lagen[0] != want[0] || lagen[1] != want[1] {
		t.Errorf("Lagen %v, erwartet %v", lagen, want)
	}
}
