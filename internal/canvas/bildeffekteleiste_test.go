// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0060 Nachtrag 7 Punkt 1: Der Abschnitt steht bei Auswählen ohne Auswahl da, ohne Schatten der Ebenen; die Farbe
// steht immer (Zeilen Rahmen und Schatten, ADR-0031 Nachtrag 17 Teil c), der Wähler wirkt erst mit einem gewählten
// Farbziel eines eingeschalteten Effekts (EffektFarbe). Ein gewähltes Objekt, die Texteingabe
// oder ein anderes Werkzeug zeigen ihn nicht.
func TestBildeffekteImInhalt(t *testing.T) {
	s, _, _ := sitzung(t)
	i := s.Seitenleiste()
	if !i.Bildeffekte || !i.OhneSchatten || !i.Farbe || i.EffektFarbe {
		t.Fatalf("Auswählen ohne Auswahl: %+v", i)
	}
	if s.SetzeFeld(FeldRahmen) {
		t.Error("Farbziel Rahmen ohne Rahmen gewählt")
	}
	s.SchalteBildeffekt(EffektRahmen)
	if !s.SetzeFeld(FeldRahmen) || !s.Seitenleiste().EffektFarbe || s.AktivesFeld() != FeldRahmen {
		t.Fatal("Farbziel Rahmen nicht gewählt")
	}
	if s.Farbe(FeldRahmen) != document.StandardRahmenFarbe {
		t.Errorf("Farbe des Rahmens %v", s.Farbe(FeldRahmen))
	}
	if s.KeineMoeglich() || s.Fuellbar() {
		t.Error("„Keine“ oder Füllung bei den Bildeffekten")
	}
	id, err := s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(10, 10), document.Pt(50, 50)),
		Strich: document.Strich{Farbe: color.NRGBA{R: 255, A: 255}, Breite: 2}})
	if err != nil {
		t.Fatal(err)
	}
	s.Auswahl = id
	if i := s.Seitenleiste(); i.Bildeffekte || s.AktivesFeld() == FeldRahmen {
		t.Errorf("mit gewähltem Objekt: %+v, Feld %v", i, s.AktivesFeld())
	}
	s.Auswahl = 0
	s.SetzeWerkzeug(WerkzeugKasten)
	if i := s.Seitenleiste(); i.Bildeffekte || s.AktivesFeld() == FeldRahmen {
		t.Error("beim Werkzeug Kasten")
	}
	s.SetzeWerkzeug(WerkzeugAuswahl)
	if s.AktivesFeld() == FeldRahmen {
		t.Error("das Farbziel überlebt den Werkzeugwechsel (Kritik B-1)")
	}
	// Rahmen aus, Schatten an: das andere Ziel gilt.
	s.SetzeFeld(FeldRahmen)
	s.SchalteBildeffekt(EffektSchatten)
	s.SchalteBildeffekt(EffektRahmen)
	if s.AktivesFeld() != FeldBildschatten {
		t.Errorf("Feld %v nach Rahmen aus, Soll Bildschatten", s.AktivesFeld())
	}
	s.SchalteBildeffekt(EffektSchatten)
	if s.Seitenleiste().EffektFarbe {
		t.Error("Farbziel ohne eingeschalteten Effekt")
	}
}

// Punkt 3: Die Farbwahl färbt den Rahmen als einen Rückgängig-Schritt und lässt das Farbpaar des Werkzeugs; ein
// Farbzug ist ein Schritt, ein Abbruch stellt her.
func TestBildeffekteFarbe(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SchalteBildeffekt(EffektRahmen)
	s.SchalteBildeffekt(EffektSchatten)
	stil := s.Stil
	s.SetzeFeld(FeldBildschatten)
	gruen := color.NRGBA{G: 200, A: 255}
	if !s.SetzeFarbe(gruen) || s.D.Bildeffekte().Schatten.Farbe != gruen {
		t.Fatalf("Schattenfarbe %v", s.D.Bildeffekte().Schatten.Farbe)
	}
	if s.Stil != stil {
		t.Error("der Stil des Werkzeugs hat sich geändert")
	}
	s.Rueckgaengig()
	if s.D.Bildeffekte().Schatten.Farbe == gruen {
		t.Error("Rückgängig nahm die Farbe nicht zurück")
	}
	s.SetzeFeld(FeldRahmen)
	vor, stand := s.D.Bildeffekte(), s.D.Stand()
	if !s.BeginneFarbZug() {
		t.Fatal("Farbzug beginnt nicht")
	}
	s.FarbZugHSV(HSV{H: 240, S: 1, V: 1}, 255)
	blau := color.NRGBA{B: 255, A: 255}
	if s.D.Bildeffekte().RahmenFarbe != blau || s.D.BildeffekteOhneZug() != vor {
		t.Fatalf("im Zug %v, ohne Zug %+v", s.D.Bildeffekte().RahmenFarbe, s.D.BildeffekteOhneZug())
	}
	s.BrecheFarbZugAb()
	if s.D.Bildeffekte() != vor || s.D.Stand() != stand || s.D.ZugLaeuft() {
		t.Fatal("Abbruch stellt nicht her")
	}
	s.BeginneFarbZug()
	s.FarbZugHSV(HSV{H: 240, S: 1, V: 1}, 255)
	s.BeendeFarbZug()
	if s.D.Bildeffekte().RahmenFarbe != blau || s.D.Stand() == stand || s.Zuletzt()[0] != blau {
		t.Fatal("Farbzug nicht übernommen")
	}
	s.Rueckgaengig()
	if s.D.Bildeffekte() != vor {
		t.Error("Farbzug ist nicht ein Schritt")
	}
	if s.Stil != stil {
		t.Error("der Stil des Werkzeugs hat sich geändert")
	}
}

// Punkte 2 und 4: − / + ändern um einen Pixel (Breite nicht unter 1), Ziehen ist ein Zug bis zum Ende des Bereichs
// mal Faktor; Esc bricht ab.
func TestBildeffekteRegler(t *testing.T) {
	s, _, _ := sitzung(t)
	if s.EffektStufe(EffektWertRahmen, 1) {
		t.Error("Stufe am ausgeschalteten Rahmen")
	}
	s.SchalteBildeffekt(EffektRahmen)
	if !s.EffektStufe(EffektWertRahmen, 1) || s.D.Bildeffekte().Rahmen != document.StandardRahmen+1 {
		t.Fatalf("Rahmen %d", s.D.Bildeffekte().Rahmen)
	}
	for range 10 {
		s.EffektStufe(EffektWertRahmen, -1)
	}
	if r := s.D.Bildeffekte().Rahmen; r != 1 {
		t.Errorf("Rahmen %d nach vielen −, Soll 1", r)
	}
	if s.EffektBereich(EffektWertRahmen) != EffektRahmenRegler || s.EffektBereich(EffektWertEcken) != EffektEckenRegler {
		t.Error("Bereich bei Faktor 1")
	}
	stand := s.D.Stand()
	if !s.BeginneEffektZug() || !s.Zieht() || s.KannBildeffekt() {
		t.Fatal("Zug beginnt nicht oder sperrt nicht")
	}
	s.EffektZiehe(EffektWertRahmen, 1.5)
	if r := s.D.Bildeffekte().Rahmen; r != EffektRahmenRegler || s.D.BildeffekteOhneZug().Rahmen != 1 {
		t.Fatalf("Rahmen im Zug %d", r)
	}
	s.EffektZiehe(EffektWertRahmen, 0.5)
	s.BeendeBreiteZug()
	if r := s.D.Bildeffekte().Rahmen; r != 21 || s.D.ZugLaeuft() { // 1 + 0,5·39 = 20,5, aufgerundet
		t.Fatalf("Rahmen nach dem Zug %d", r)
	}
	s.Rueckgaengig()
	if s.D.Bildeffekte().Rahmen != 1 || s.D.Stand() != stand {
		t.Error("der Zug war nicht ein Schritt")
	}
	s.SchalteBildeffekt(EffektSchatten)
	vor := s.D.Bildeffekte()
	s.BeginneEffektZug()
	s.EffektRichtungZiehe(10, 0, false) // nach rechts: Licht von links
	s.EffektZiehe(EffektWertWeich, 0)
	if sch := s.D.Bildeffekte().Schatten; sch.Winkel != 180 || sch.Weich != 0 {
		t.Fatalf("Schatten im Zug %+v", sch)
	}
	s.Esc()
	if s.D.Bildeffekte() != vor || s.Zieht() {
		t.Error("Esc stellt nicht her")
	}
	if !s.EffektRichtungStufe(1) || s.D.Bildeffekte().Schatten.Winkel != 150 {
		t.Errorf("Richtung %v nach Stufe", s.D.Bildeffekte().Schatten.Winkel)
	}
}

// Punkt 2: Regler mal Faktor des Originals, begrenzt durch die Grenzen des Dokuments; ein größerer Wert aus einer Datei
// steht am Ende des Reglers.
func TestBildeffekteBereichFaktor(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 3000, 2200)))
	if err != nil {
		t.Fatal(err)
	}
	s := NeueSitzung(d)
	f := float64(document.KantenFaktor(image.Pt(3000, 2200)))
	if f < 2 {
		t.Fatalf("Faktor %v", f)
	}
	if b := s.EffektBereich(EffektWertRahmen); b != EffektRahmenRegler*f {
		t.Errorf("Rahmen bis %v, Soll %v", b, EffektRahmenRegler*f)
	}
	if b := s.EffektBereich(EffektWertEcken); b != EffektEckenRegler*f {
		t.Errorf("Ecken bis %v, Soll %v", b, EffektEckenRegler*f)
	}
	if err := s.D.SetzeBildeffekte(document.Bildeffekte{Rahmen: document.MaxRahmen,
		RahmenFarbe: document.StandardRahmenFarbe}); err != nil {
		t.Fatal(err)
	}
	if l := s.EffektReglerLage(EffektWertRahmen); l != 1 {
		t.Errorf("Lage %v des großen Rahmens", l)
	}
	if s.EffektStufe(EffektWertRahmen, 1) {
		t.Error("über MaxRahmen")
	}
}

// Punkt 5: Effekte über dem Budget nimmt die Sitzung nicht an; im Zug bleibt der letzte passende Wert.
func TestBildeffekteBudget(t *testing.T) {
	s, _, _ := sitzung(t)
	s.EffektePassen = func(_ image.Point, _ document.Skala, _, e document.Bildeffekte) bool { return e.Rahmen <= 10 }
	if _, ok := s.SchalteBildeffekt(EffektRahmen); !ok || s.EffekteAbgelehnt() {
		t.Fatal("Rahmen 4 abgelehnt")
	}
	s.BeginneEffektZug()
	s.EffektZiehe(EffektWertRahmen, 0.2) // 1 + 0,2·39 = 8,8 → 9
	s.EffektZiehe(EffektWertRahmen, 1)
	if r := s.D.Bildeffekte().Rahmen; r != 9 || !s.EffekteAbgelehnt() {
		t.Fatalf("Rahmen %d im Zug über der Grenze", r)
	}
	s.BeendeBreiteZug()
	s.EffektStufe(EffektWertRahmen, 1)
	s.EffektStufe(EffektWertRahmen, 1)
	if r := s.D.Bildeffekte().Rahmen; r != 10 || !s.EffekteAbgelehnt() || s.EffekteAbgelehnt() {
		t.Errorf("Rahmen %d nach zwei +, Meldung einmal", r)
	}
	s.SchalteBildeffekt(EffektRahmen)
	s.EffektePassen = func(image.Point, document.Skala, document.Bildeffekte, document.Bildeffekte) bool { return false }
	if an, ok := s.SchalteBildeffekt(EffektRahmen); an || ok || !s.EffekteAbgelehnt() {
		t.Error("Einschalten über dem Budget")
	}
}

// Kritik der eigenen Mutanten (BE43, BE119, BE123): Während einer Texteingabe schaltet nichts (das Menü bestätigt sie
// vorher); ein Abbruch des Effekt-Zugs stellt keinen Stil aus einem früheren, abgeschlossenen Zug her; die Scheibe
// rastet ohne Umschalt auf 15°.
func TestBildeffekteZugGrenzen(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugText)
	s.Druecken(f(120, 80), TastePrimaer)
	s.Loslassen(f(120, 80))
	if !s.TextLaeuft() || s.KannBildeffekt() {
		t.Fatal("Bildeffekte während der Texteingabe")
	}
	s.Esc()
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.SchalteBildeffekt(EffektSchatten)
	// Ein liegen gebliebener Merker eines früheren Zugs (er bleibt nach dem Ende stehen, zugStilZurueck).
	kasten := s.stilVon(WerkzeugKasten)
	alt := kasten
	alt.Breite = kasten.Breite + 7
	s.zugStil = zugStilStand{vor: map[Werkzeug]Stil{WerkzeugKasten: alt}}
	s.BeginneEffektZug()
	s.EffektRichtungZiehe(10, 1, false)
	if w := s.D.Bildeffekte().Schatten.Winkel; w != 180 {
		t.Errorf("Richtung %v mit Raster, Soll 180", w)
	}
	s.EffektRichtungZiehe(10, 1, true)
	if w := s.D.Bildeffekte().Schatten.Winkel; w == 180 {
		t.Error("Umschalt rastet")
	}
	s.BrecheBreiteZugAb()
	if s.stilVon(WerkzeugKasten) != kasten {
		t.Error("Abbruch des Effekt-Zugs stellte einen alten Stil her")
	}
}
