// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Beweistests der Kritik zu c7257778 (Fable, Karte #420; ADR-0060 Nachtrag 8).

// K-1: Ein Farbzug am Schlagschatten über Deckkraft 0 und zurück lässt die Effekte, wie sie waren; das Ziel bleibt im
// Zug der Schatten, der Rahmen färbt sich nicht.
func TestEffektFarbzugDeckkraftNull(t *testing.T) {
	for _, mitRahmen := range []bool{true, false} {
		s, _, _ := sitzung(t)
		if mitRahmen {
			s.SchalteBildeffekt(EffektRahmen)
		}
		s.SchalteBildeffekt(EffektSchatten)
		s.EffektRichtungStufe(1)
		if !s.SetzeFeld(FeldBildschatten) {
			t.Fatal("Feld")
		}
		h := s.FarbeHSV()
		if !s.BeginneFarbZug() {
			t.Fatal("Zug")
		}
		s.FarbZugHSV(h, 128)
		s.BeendeFarbZug()
		vor := s.D.Bildeffekte()
		s.BeginneFarbZug()
		s.FarbZugHSV(h, 0)
		if !s.D.Bildeffekte().Schatten.An || s.AktivesFeld() != FeldBildschatten || !s.Seitenleiste().Farbe {
			t.Errorf("Rahmen %v: bei Deckkraft 0 Schatten %+v, Feld %v", mitRahmen, s.D.Bildeffekte().Schatten,
				s.AktivesFeld())
		}
		s.FarbZugHSV(h, 128)
		s.BeendeFarbZug()
		if nach := s.D.Bildeffekte(); nach != vor {
			t.Errorf("Rahmen %v: vor %+v, nach %+v", mitRahmen, vor, nach)
		}
	}
}

// K-1 und D-1: Deckkraft „0“ im Feld lässt den Schatten an (mit seinen Werten) und den Rahmen sichtbar (≥ 1/255).
func TestEffektFarbeDeckkraftNull(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SchalteBildeffekt(EffektRahmen)
	s.SchalteBildeffekt(EffektSchatten)
	s.EffektRichtungStufe(1)
	s.EffektStufe(EffektWertLaenge, 1)
	vor := s.D.Bildeffekte().Schatten
	s.SetzeFeld(FeldBildschatten)
	s.SetzeDeckkraftText("0")
	if sch := s.D.Bildeffekte().Schatten; !sch.An || sch.Winkel != vor.Winkel || sch.Laenge != vor.Laenge || sch.Farbe.A != 1 {
		t.Errorf("Schatten nach 0 %%: %+v", sch)
	}
	s.SetzeFeld(FeldRahmen)
	s.SetzeDeckkraftText("0")
	if a := s.D.Bildeffekte().RahmenFarbe.A; a != 1 {
		t.Errorf("Rahmen mit Deckkraft %d", a)
	}
}

// K-2: Über dem Budget lässt sich noch verkleinern, vergrößern nicht.
func TestEffekteUeberBudgetVerkleinern(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SchalteBildeffekt(EffektRahmen)
	for range 20 {
		s.EffektStufe(EffektWertRahmen, 1)
	}
	r := s.D.Bildeffekte().Rahmen
	// Wie render.EffekteAnnehmbar mit Kosten = Breite und Grenze 10.
	s.EffektePassen = func(_ image.Point, _ document.Skala, alt, neu document.Bildeffekte) bool {
		return neu.Rahmen <= 10 || neu.Rahmen <= alt.Rahmen
	}
	if s.EffektStufe(EffektWertRahmen, 1) || !s.EffektStufe(EffektWertRahmen, -1) {
		t.Fatalf("Stufen über dem Budget bei Rahmen %d", r)
	}
	s.BeginneEffektZug()
	s.EffektZiehe(EffektWertRahmen, 0.4)
	s.EffektZiehe(EffektWertRahmen, 0.6) // 1 + 0,6·39 = 24,4: teurer als vor dem Zug (21), abgelehnt
	if got := s.D.Bildeffekte().Rahmen; got != 17 {
		t.Errorf("Rahmen %d im Zug, Soll 17", got)
	}
	// Zurück bis zum Stand vor dem Zug geht im selben Zug (Nachtrag 9 Punkt 2, Verify V-4): 1 + 0,45·39 = 18,55.
	s.EffektZiehe(EffektWertRahmen, 0.45)
	s.BeendeBreiteZug()
	if got := s.D.Bildeffekte().Rahmen; got != 19 {
		t.Errorf("Rahmen %d nach dem Zug, Soll 19", got)
	}
}

// Verify V-1 (Nachtrag 9 Punkt 3): Ein gewähltes Objekt gibt das Farbziel der Bildeffekte auf; nach dem Abwählen
// färben Hex und Farbliste nicht wieder den Rahmen.
func TestEffektFarbzielObjektwahl(t *testing.T) {
	s, k, _ := sitzung(t)
	s.SchalteBildeffekt(EffektRahmen)
	if !s.SetzeFeld(FeldRahmen) || !s.WaehleEbene(k) {
		t.Fatal("Feld oder Wahl")
	}
	vor := s.D.Bildeffekte().RahmenFarbe
	s.setzeAuswahl(0, nil)
	s.SetzeHex("#0000ff")
	if s.AktivesFeld() == FeldRahmen || s.D.Bildeffekte().RahmenFarbe != vor {
		t.Errorf("Farbziel nach Objektwahl und Abwählen: %v, Rahmen %v", s.AktivesFeld(), s.D.Bildeffekte().RahmenFarbe)
	}
}

// Verify V-3: Wechselt im Farbzug am Rahmen die Auswahl, bleibt der Rahmen das Ziel (farbZugFeld); Strg+A ist im Zug
// gesperrt.
func TestEffektFarbzugZielBeiAuswahl(t *testing.T) {
	s, k, _ := sitzung(t)
	s.SchalteBildeffekt(EffektRahmen)
	s.SchalteBildeffekt(EffektSchatten)
	if !s.SetzeFeld(FeldRahmen) {
		t.Fatal("Feld")
	}
	vor := s.D.Bildeffekte()
	h := s.FarbeHSV()
	if !s.BeginneFarbZug() {
		t.Fatal("Zug")
	}
	if s.KannAlleWaehlen() || s.WaehleAlle() {
		t.Error("Strg+A im Farbzug")
	}
	s.setzeAuswahl(k, nil)
	h.H, h.S, h.V = 120, 1, 1
	s.FarbZugHSV(h, 200)
	s.BeendeFarbZug()
	nach := s.D.Bildeffekte()
	if nach.Schatten != vor.Schatten || nach.RahmenFarbe == vor.RahmenFarbe {
		t.Errorf("Ziel im Zug gewechselt: Schatten %+v, Rahmen %v", nach.Schatten, nach.RahmenFarbe)
	}
}

// B-1: Ein Werkzeugwechsel und die Wahl eines Felds des Werkzeugs geben das Farbziel der Bildeffekte auf.
func TestEffektFarbzielWerkzeugwechsel(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SchalteBildeffekt(EffektRahmen)
	s.SetzeFeld(FeldRahmen)
	s.SetzeWerkzeug(WerkzeugPfeil)
	s.SetzeWerkzeug(WerkzeugAuswahl)
	if s.AktivesFeld() == FeldRahmen {
		t.Error("Farbziel Rahmen nach dem Werkzeugwechsel")
	}
	s.SetzeFeld(FeldRahmen)
	s.SetzeFeld(FeldVordergrund)
	vor := s.D.Bildeffekte().RahmenFarbe
	s.SetzeHex("#00ff00")
	if s.AktivesFeld() == FeldRahmen || s.D.Bildeffekte().RahmenFarbe != vor {
		t.Errorf("Hex färbt den Rahmen: %v", s.D.Bildeffekte().RahmenFarbe)
	}
}
