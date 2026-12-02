// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// fuenfKaesten legt Kästen 1 bis 5 von unten nach oben an.
func fuenfKaesten(t *testing.T) *Sitzung {
	t.Helper()
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 300, 100)))
	if err != nil {
		t.Fatal(err)
	}
	for i := range 5 {
		x := float64(10 + 50*i)
		if _, err := d.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(x, 10), document.Pt(x+20, 30)),
			Fuellung: color.NRGBA{A: 255}}); err != nil {
			t.Fatal(err)
		}
	}
	_ = d.VergissVerlauf()
	s := NeueSitzung(d)
	s.SetzeFenster(image.Pt(348, 148))
	return s
}

// folge liefert die Kennungen von unten nach oben.
func folge(s *Sitzung) []int {
	var ids []int
	for _, o := range s.D.Objekte() {
		ids = append(ids, o.Kennung())
	}
	return ids
}

// ADR-0044 Nachtrag 4 Punkt 1: Strg+G holt die Mitglieder unter das oberste zusammen (Reihenfolge bleibt), was
// dazwischen lag rückt darunter; Gruppe und Folge sind ein Schritt. Liegen sie schon zusammen, ändert sich die Folge
// nicht.
func TestGruppierenHoltZusammen(t *testing.T) {
	s := fuenfKaesten(t)
	s.setzeAuswahl(4, []int{1})
	ok, um := s.GruppierenZusammen()
	if !ok || !um {
		t.Fatalf("ok %v, umgestellt %v", ok, um)
	}
	if f := folge(s); !slices.Equal(f, []int{2, 3, 1, 4, 5}) {
		t.Fatalf("Folge %v, Soll [2 3 1 4 5]", f)
	}
	if s.GruppeVon(1) == 0 || s.GruppeVon(1) != s.GruppeVon(4) || s.GruppeVon(2) != 0 {
		t.Errorf("Gruppen %d %d %d", s.GruppeVon(1), s.GruppeVon(4), s.GruppeVon(2))
	}
	if !s.Rueckgaengig() || !slices.Equal(folge(s), []int{1, 2, 3, 4, 5}) || s.GruppeVon(1) != 0 {
		t.Errorf("ein Schritt: Folge %v, Gruppe %d", folge(s), s.GruppeVon(1))
	}
	s.setzeAuswahl(3, []int{2})
	if ok, um := s.GruppierenZusammen(); !ok || um || !slices.Equal(folge(s), []int{1, 2, 3, 4, 5}) {
		t.Errorf("benachbart: ok %v, umgestellt %v, Folge %v", ok, um, folge(s))
	}
	if s.Gruppieren() { // nichts mehr zu tun: dieselbe Gruppe
		t.Log("Gruppieren erneut wirksam")
	}
}

// ADR-0044 Nachtrag 4 Punkt 2: Eine ganz gewählte Gruppe wandert mit ↑/↓ als Block an der nächsten Einheit vorbei
// (Objekt oder ganzer Block); ein einzeln gewähltes Mitglied wie bisher allein.
func TestEbeneSchrittBlock(t *testing.T) {
	s := fuenfKaesten(t)
	s.setzeAuswahl(2, []int{3})
	s.Gruppieren() // 2, 3 zusammen
	s.setzeAuswahl(5, []int{4})
	s.Gruppieren() // 4, 5 zusammen: [1 (2 3) (4 5)]
	s.waehleGruppe(2)
	if !s.KannEbeneSchritt(1) || !s.EbeneSchritt(1) || !slices.Equal(folge(s), []int{1, 4, 5, 2, 3}) {
		t.Fatalf("Block hoch: %v", folge(s))
	}
	if s.KannEbeneSchritt(1) {
		t.Error("oben noch ein Schritt")
	}
	if !s.EbeneSchritt(-1) || !slices.Equal(folge(s), []int{1, 2, 3, 4, 5}) {
		t.Fatalf("Block runter: %v", folge(s))
	}
	if !s.EbeneSchritt(-1) || !slices.Equal(folge(s), []int{2, 3, 1, 4, 5}) {
		t.Fatalf("an einem Objekt vorbei: %v", folge(s))
	}
	s.waehleNur(3) // einzeln: wie bisher eine Stelle
	if !s.EbeneSchritt(1) || !slices.Equal(folge(s), []int{2, 1, 3, 4, 5}) {
		t.Errorf("einzeln: %v", folge(s))
	}
}

// ADR-0032 Nachtrag 1 Punkt 5: OrdneEbenen setzt Zeilen oder einen Block an eine Stelle der Liste (von oben), als ein
// Schritt.
func TestOrdneEbenen(t *testing.T) {
	s := fuenfKaesten(t) // Liste von oben: 5 4 3 2 1
	if !s.OrdneEbenen([]int{1}, 0) || !slices.Equal(folge(s), []int{2, 3, 4, 5, 1}) {
		t.Fatalf("nach oben: %v", folge(s))
	}
	if !s.OrdneEbenen([]int{5, 4}, 5) || !slices.Equal(folge(s), []int{4, 5, 2, 3, 1}) {
		t.Fatalf("Block nach unten: %v", folge(s))
	}
	if s.OrdneEbenen([]int{1}, 0) || s.OrdneEbenen([]int{1}, 1) {
		t.Error("ohne Änderung ein Schritt")
	}
	if s.OrdneEbenen([]int{3, 2}, 1) { // Liste von oben 1 3 2 5 4: der Block steht schon dort
		t.Error("Block an seiner Stelle geordnet")
	}
	if !s.OrdneEbenen([]int{3, 2}, 0) || !slices.Equal(folge(s), []int{4, 5, 1, 2, 3}) {
		t.Errorf("Block nach oben: %v", folge(s))
	}
	if s.OrdneEbenen([]int{99}, 0) || s.OrdneEbenen(nil, 0) {
		t.Error("unbekannt geordnet")
	}
	if !s.Rueckgaengig() || !slices.Equal(folge(s), []int{4, 5, 2, 3, 1}) {
		t.Errorf("Rückgängig: %v", folge(s))
	}
}

// ADR-0032 Nachtrag 1 Punkt 5: Auge und Schloss der Kopfzeile schalten alle Mitglieder (ein Schritt), WaehleGruppe wählt
// die ganze Gruppe mit dem obersten Mitglied als Hauptauswahl.
func TestGruppeKopfzeile(t *testing.T) {
	s := fuenfKaesten(t)
	s.setzeAuswahl(2, []int{3})
	s.Gruppieren()
	g := s.GruppeVon(2)
	s.waehleNur(0)
	if !s.WaehleGruppe(g) || s.Auswahl != 3 || !s.IstGewaehlt(2) {
		t.Fatalf("Auswahl %d, 2 gewählt %v", s.Auswahl, s.IstGewaehlt(2))
	}
	if s.WaehleGruppe(0) || s.WaehleGruppe(99) {
		t.Error("ohne Gruppe gewählt")
	}
	if !s.SchalteGruppenEbene(g, SchalterAusblenden) || !s.GruppeAlleAn(g, SchalterAusblenden) {
		t.Fatal("nicht ausgeblendet")
	}
	if !s.SchalteGruppenEbene(g, SchalterAusblenden) || s.GruppeAlleAn(g, SchalterAusblenden) {
		t.Fatal("nicht eingeblendet")
	}
	o, _ := s.D.Objekt(2)
	e := o.Ebenenwerte()
	e.Gesperrt = true
	_ = s.D.Ersetzen(document.MitEbene(o, e)) // eines gesperrt: Schloss sperrt alle
	if !s.SchalteGruppenEbene(g, SchalterSperren) || !s.GruppeAlleAn(g, SchalterSperren) {
		t.Fatal("nicht alle gesperrt")
	}
	vor := s.D.Stand()
	if !s.Rueckgaengig() || s.D.Stand() == vor || s.GruppeAlleAn(g, SchalterSperren) {
		t.Error("kein einzelner Schritt")
	}
	if s.SchalteGruppenEbene(0, SchalterSperren) {
		t.Error("Gruppe 0 geschaltet")
	}
}

// gruppiereIDs macht ids zur Gruppe (ohne Fußzeile), Hauptauswahl die erste.
func gruppiereIDs(t *testing.T, s *Sitzung, ids ...int) {
	t.Helper()
	s.setzeAuswahl(ids[0], ids)
	if !s.Gruppieren() {
		t.Fatalf("Gruppieren %v", ids)
	}
	s.waehleNur(0)
}

// Kritik #314 B-1: Strg+G mitten in einer fremden Gruppe holt deren Rest im selben Schritt wieder zusammen.
func TestGruppierenHeiltFremdeGruppe(t *testing.T) {
	s := fuenfKaesten(t)
	gruppiereIDs(t, s, 2, 4, 5) // holt 2 unter 4: [1 3 2 4 5]
	if f := folge(s); !slices.Equal(f, []int{1, 3, 2, 4, 5}) {
		t.Fatalf("Ausgang %v", f)
	}
	h := s.GruppeVon(2)
	s.setzeAuswahl(3, []int{4})
	if !s.Gruppieren() {
		t.Fatal("Gruppieren")
	}
	if z := zusammenhaengend(s.D.Objekte()); !z[h] || !z[s.GruppeVon(3)] {
		t.Errorf("zerrissen: Folge %v, zusammen %v", folge(s), z)
	}
	if s.Rueckgaengig(); !slices.Equal(folge(s), []int{1, 3, 2, 4, 5}) {
		t.Errorf("nicht ein Schritt: %v", folge(s))
	}
}

// Kritik #314 B-2: ↑ an einem Objekt außerhalb von Gruppen springt über einen ganzen Block.
func TestEinzelschrittUeberBlock(t *testing.T) {
	s := fuenfKaesten(t)
	gruppiereIDs(t, s, 2, 3, 4) // [1 2 3 4 5]
	s.waehleNur(1)
	if !s.KannEbeneSchritt(1) || !s.EbeneSchritt(1) || !slices.Equal(folge(s), []int{2, 3, 4, 1, 5}) {
		t.Fatalf("über den Block: %v", folge(s))
	}
	if !s.EbeneSchritt(1) || !slices.Equal(folge(s), []int{2, 3, 4, 5, 1}) {
		t.Errorf("danach eine Stelle: %v", folge(s))
	}
}

// Kritik #314 B-4: Der Kopf wählt die Gruppe auch, wenn ihr oberstes Mitglied gesperrt ist.
func TestWaehleGruppeObenGesperrt(t *testing.T) {
	s := fuenfKaesten(t)
	gruppiereIDs(t, s, 1, 2, 3)
	o, _ := s.D.Objekt(3)
	e := o.Ebenenwerte()
	e.Gesperrt = true
	_ = s.D.Ersetzen(document.MitEbene(o, e))
	if !s.WaehleGruppe(s.GruppeVon(1)) || s.Auswahl != 2 || !s.IstGewaehlt(1) {
		t.Errorf("Auswahl %d, gewählt %v", s.Auswahl, s.Gewaehlt())
	}
}
