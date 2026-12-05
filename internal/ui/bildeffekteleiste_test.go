// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

// effektLauf zeichnet die Leiste bei Auswählen ohne Auswahl, hoch genug für alle Effekte samt Farbwähler.
func effektLauf(t *testing.T) *menueLauf {
	t.Helper()
	l := neuerMenueLauf(t, image.Pt(1200, 1600))
	l.e.s.SetzeWerkzeug(canvas.WerkzeugAuswahl)
	l.e.s.Auswahl = 0
	l.setle()
	return l
}

// ADR-0060 Nachtrag 7 Punkt 1, seit ADR-0031 Nachtrag 17 Teil c: Rahmen und Schlagschatten schalten die Kästchen der
// Zeilen Border und Shadow im Kopf der Farbe (mit Meldung wie das Menü), die Ecken das Kästchen des Abschnitts. Erst
// eingeschaltet stehen die Regler da, die des Schlagschattens erst unter „▸“. Ein gewähltes Objekt nimmt den Abschnitt weg.
func TestEffektLeisteKaestchen(t *testing.T) {
	l := effektLauf(t)
	k := &l.e.effektL
	se := &l.e.seite
	if !k.gezeigt || k.schalterRahm.Empty() || !k.regler[0].Empty() || !k.scheibeRahmen.Empty() {
		t.Fatal("Abschnitt fehlt oder zeigt Regler ohne Effekt")
	}
	if zeileVon(se, canvas.FeldSchatten) >= 0 {
		t.Error("Zeile Schatten der Ebenen bei Auswählen ohne Auswahl")
	}
	if n := namen(se); !slices.Equal(n, []canvas.FarbzielName{canvas.ZielRahmen, canvas.ZielSchatten}) {
		t.Fatalf("Zeilen %v", n)
	}
	if !se.fw.flaeche.Empty() {
		t.Error("Farbwähler ohne Farbziel der Bildeffekte")
	}
	l.klick(mitte(hakenRahmen(se, canvas.FeldRahmen)))
	l.setle()
	l.klick(mitte(k.schalterRahm))
	l.setle()
	l.klick(mitte(hakenRahmen(se, canvas.FeldBildschatten)))
	l.setle()
	e := l.e.s.D.Bildeffekte()
	if e.Rahmen != document.StandardRahmen || e.Ecken != document.StandardEcken || !e.Schatten.An {
		t.Fatalf("Effekte nach drei Klicks %+v", e)
	}
	if !strings.Contains(l.e.meldung.Text, "Drop shadow on") {
		t.Errorf("Meldung %q", l.e.meldung.Text)
	}
	if k.regler[canvas.EffektWertRahmen].Empty() || k.regler[canvas.EffektWertEcken].Empty() || !k.scheibeRahmen.Empty() {
		t.Fatal("Regler von Rahmen und Ecken fehlen oder der Schlagschatten steht ohne ▸ da")
	}
	if se.fk.mehrRahmen.Empty() {
		t.Fatal("▸ an der Zeile Shadow fehlt")
	}
	l.klick(mitte(se.fk.mehrRahmen))
	l.setle()
	for i := range k.regler {
		if k.regler[i].Empty() {
			t.Errorf("Regler %d fehlt", i)
		}
	}
	if k.scheibeRahmen.Empty() || k.richtText != "135°" {
		t.Fatalf("Scheibe fehlt, Richtung %q", k.richtText)
	}
	l.klick(mitte(hakenRahmen(se, canvas.FeldRahmen)))
	l.setle()
	if l.e.s.D.Bildeffekte().Rahmen != 0 || !k.regler[canvas.EffektWertRahmen].Empty() {
		t.Error("Rahmen nicht aus")
	}
	if !strings.Contains(l.e.meldung.Text, "Border off") {
		t.Errorf("Meldung %q", l.e.meldung.Text)
	}
	id, _ := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(5, 5), document.Pt(40, 40)),
		Strich: document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 2}})
	l.e.s.Auswahl = id
	l.setle()
	if k.gezeigt || len(k.alle()) != 0 {
		t.Error("Abschnitt bei gewähltem Objekt")
	}
}

// Punkte 2 und 4: Ziehen an einem Regler ist ein Schritt (über das Ende: Ende des Bereichs), − / + ein Pixel, die
// Scheibe dreht mit Klick und Pfeil.
func TestEffektLeisteRegler(t *testing.T) {
	l := effektLauf(t)
	k := &l.e.effektL
	l.e.s.SchalteBildeffekt(canvas.EffektRahmen)
	l.e.s.SchalteBildeffekt(canvas.EffektSchatten)
	l.e.seite.fk.schattenAuf = true // Einzelheiten des Schlagschattens unter „▸“
	l.setle()
	stand := l.e.s.D.Stand()
	r := k.regler[canvas.EffektWertRahmen]
	l.ziehe(lageIn(r, 0.3, 0.5), lageIn(r, 1.4, 0.5))
	if b := l.e.s.D.Bildeffekte().Rahmen; b != canvas.EffektRahmenRegler || k.zieht != 0 || l.e.s.Zieht() {
		t.Fatalf("Rahmen %d nach dem Ziehen, zieht %d", b, k.zieht)
	}
	l.e.s.Rueckgaengig()
	if l.e.s.D.Stand() != stand {
		t.Error("Ziehen war nicht ein Schritt")
	}
	l.setle()
	l.klick(mitte(k.stufeRahmen[canvas.EffektWertRahmen][1]))
	if b := l.e.s.D.Bildeffekte().Rahmen; b != document.StandardRahmen+1 {
		t.Errorf("Rahmen %d nach +", b)
	}
	l.setle()
	m, d := mitte(k.scheibeRahmen), k.scheibeRahmen.Dx()/3
	l.klick(m.Add(image.Pt(d, 0)))
	l.setle()
	if w := l.e.s.D.Bildeffekte().Schatten.Winkel; w != 180 || k.richtText != "180°" || !l.fokus(&k.scheibe) {
		t.Fatalf("Richtung %v, Anzeige %q nach Klick rechts", w, k.richtText)
	}
	l.taste(key.NameRightArrow, 0)
	l.setle()
	if w := l.e.s.D.Bildeffekte().Schatten.Winkel; w != 195 {
		t.Errorf("Richtung %v nach Pfeil rechts, Soll 195", w)
	}
	weich := k.regler[canvas.EffektWertWeich]
	l.ziehe(lageIn(weich, 0.5, 0.5), lageIn(weich, -1, 0.5))
	if w := l.e.s.D.Bildeffekte().Schatten.Weich; w != 0 {
		t.Errorf("Weich %v nach Ziehen nach links", w)
	}
}

// Punkt 3: Die Zeile Border macht den Rahmen zum Ziel des Farbwählers und klappt ihn auf; der Kopf zeigt nur die Zeilen
// der Bildeffekte, Ziehen in der Farbfläche färbt den Rahmen als einen Schritt, nicht das Werkzeug.
func TestEffektLeisteFarbe(t *testing.T) {
	l := effektLauf(t)
	l.e.seite.fk.auf = false
	l.e.s.SchalteBildeffekt(canvas.EffektRahmen)
	l.e.s.SchalteBildeffekt(canvas.EffektSchatten)
	l.setle()
	if !l.e.seite.fw.flaeche.Empty() {
		t.Fatal("Wähler vor dem Klick offen")
	}
	l.klick(mitte(zeileRahmen(&l.e.seite, canvas.FeldRahmen)))
	l.setle()
	if l.e.s.AktivesFeld() != canvas.FeldRahmen || !l.e.seite.farbeGezeigt || l.e.seite.fw.flaeche.Empty() {
		t.Fatalf("Feld %v, Farbe gezeigt %v", l.e.s.AktivesFeld(), l.e.seite.farbeGezeigt)
	}
	if n := namen(&l.e.seite); !slices.Equal(n, []canvas.FarbzielName{canvas.ZielRahmen, canvas.ZielSchatten}) || !l.e.seite.fk.auf {
		t.Fatalf("Zeilen %v, Wähler auf %v", n, l.e.seite.fk.auf)
	}
	stil, vor := l.e.s.Stil, l.e.s.D.Bildeffekte()
	fl := l.e.seite.fw.flaeche
	l.ziehe(lageIn(fl, 0.9, 0.1), lageIn(fl, 0.95, 0.05))
	if c := l.e.s.D.Bildeffekte().RahmenFarbe; c == vor.RahmenFarbe || l.e.s.Stil != stil {
		t.Fatalf("Rahmenfarbe %v, Stil geändert %v", c, l.e.s.Stil != stil)
	}
	l.e.s.Rueckgaengig()
	if l.e.s.D.Bildeffekte() != vor {
		t.Error("Farbzug war nicht ein Schritt")
	}
	l.setle()
	l.klick(mitte(zeileRahmen(&l.e.seite, canvas.FeldBildschatten)))
	l.setle()
	if l.e.s.AktivesFeld() != canvas.FeldBildschatten || !l.e.seite.fk.auf {
		t.Error("Zeile Shadow wählt den Schlagschatten nicht")
	}
}

// Punkt 5: Über dem Budget sagt die Fußzeile es, und nichts ändert sich.
func TestEffektLeisteBudget(t *testing.T) {
	l := effektLauf(t)
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 40, 30)))
	if err != nil {
		t.Fatal(err)
	}
	if neuerEditor("datei.png", d, nil, nil).s.EffektePassen == nil {
		t.Fatal("Editor ohne Budgetprüfung der Bildeffekte")
	}
	l.e.uebernimm(Geoeffnet{Titel: "neu.png", Dokument: freiTestDokument(t), Rettung: &leistenRettung{}})
	if l.e.s.EffektePassen == nil {
		t.Fatal("nach dem Wechsel ohne Budgetprüfung der Bildeffekte")
	}
	l.setle()
	l.e.s.EffektePassen = func(image.Point, document.Skala, document.Bildeffekte, document.Bildeffekte) bool { return false }
	l.klick(mitte(hakenRahmen(&l.e.seite, canvas.FeldRahmen)))
	l.setle()
	if l.e.s.D.Bildeffekte().Rahmen != 0 || !strings.Contains(l.e.meldung.Text, "too large") || !l.e.meldung.Fehler {
		t.Errorf("Rahmen %d, Meldung %q", l.e.s.D.Bildeffekte().Rahmen, l.e.meldung.Text)
	}
}
