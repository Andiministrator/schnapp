// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"errors"
	"testing"
)

// ADR-0044 Nachtrag 4: Neuordnen setzt Reihenfolge und geänderte Objekte als einen Schritt; Rückgängig stellt beides
// her; eine fremde, fehlende oder doppelte Kennung lehnt es ab, eine gleiche Liste macht keinen Schritt.
func TestNeuordnen(t *testing.T) {
	d, err := Neu(testbild(40, 30))
	if err != nil {
		t.Fatal(err)
	}
	var ids []int
	for i := range 3 {
		id, err := d.Hinzufuegen(Kasten{Bereich: R(Pt(float64(i), 0), Pt(float64(i+5), 5)), Strich: Strich{Breite: 1}})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	o := d.Objekte()
	k := o[0].(Kasten)
	k.Ebene.Gruppe = 7
	vor := d.Stand()
	if err := d.Neuordnen([]Objekt{o[1], k, o[2]}); err != nil {
		t.Fatal(err)
	}
	n := d.Objekte()
	if n[0].Kennung() != ids[1] || n[1].Kennung() != ids[0] || n[1].Ebenenwerte().Gruppe != 7 || d.Stand() == vor {
		t.Fatalf("neu %v", n)
	}
	if d.Rueckgaengig() != nil {
		t.Fatal("kein Schritt")
	}
	if r := d.Objekte(); r[0].Kennung() != ids[0] || r[0].Ebenenwerte().Gruppe != 0 {
		t.Errorf("zurück %v", r)
	}
	if d.Wiederholen() != nil || d.Objekte()[1].Ebenenwerte().Gruppe != 7 {
		t.Error("wiederholen")
	}
	stand := d.Stand()
	if err := d.Neuordnen(d.Objekte()); err != nil || d.Stand() != stand {
		t.Errorf("gleiche Liste: %v, Stand %d → %d", err, stand, d.Stand())
	}
	for name, l := range map[string][]Objekt{
		"zu kurz": d.Objekte()[:2],
		"doppelt": {d.Objekte()[0], d.Objekte()[0], d.Objekte()[2]},
		"fremd":   {d.Objekte()[0], d.Objekte()[1], Kasten{Bereich: R(Pt(0, 0), Pt(1, 1))}.mitKennung(999)},
	} {
		if err := d.Neuordnen(l); !errors.Is(err, ErrUnbekannt) || d.Stand() != stand {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// F-1285 (ADR-0032 Nachtrag 3 Punkt 4): Der Schritt hält nur die geänderte Spanne; Rückgängig und Wiederholen stellen
// die ganze Liste her, auch wenn ein Objekt in der Spanne sich ändert und an den Rändern Gleiches steht.
func TestNeuordnenHaeltNurSpanne(t *testing.T) {
	d, err := Neu(testbild(40, 30))
	if err != nil {
		t.Fatal(err)
	}
	for i := range 10 {
		if _, err := d.Hinzufuegen(Kasten{Bereich: R(Pt(float64(i), 0), Pt(float64(i+5), 5)), Strich: Strich{Breite: 1}}); err != nil {
			t.Fatal(err)
		}
	}
	alt := d.Objekte()
	neu := append([]Objekt(nil), alt...)
	neu[4], neu[5] = neu[5], neu[4] // Stellen 4 und 5 tauschen, 6 ändert sich nur im Objekt
	k := neu[6].(Kasten)
	k.Ebene.Gruppe = 3
	neu[6] = k
	if err := d.Neuordnen(neu); err != nil {
		t.Fatal(err)
	}
	b, ok := d.verlauf.erledigt[len(d.verlauf.erledigt)-1].b.(neuordnen)
	if !ok || b.von != 4 || len(b.vorher) != 3 || len(b.nachher) != 3 {
		t.Fatalf("Schritt hält %d ab %d, Spanne 4..7 erwartet", len(b.vorher), b.von)
	}
	kennungen := func(os []Objekt) (k []int) {
		for _, o := range os {
			k = append(k, o.Kennung())
		}
		return k
	}
	gleich := func(a, b []Objekt) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i].Kennung() != b[i].Kennung() || !Gleich(a[i], b[i]) {
				return false
			}
		}
		return true
	}
	if !gleich(d.Objekte(), neu) {
		t.Fatalf("nach Neuordnen %v", kennungen(d.Objekte()))
	}
	if d.Rueckgaengig() != nil || !gleich(d.Objekte(), alt) {
		t.Fatalf("zurück %v, erwartet %v", kennungen(d.Objekte()), kennungen(alt))
	}
	if d.Wiederholen() != nil || !gleich(d.Objekte(), neu) {
		t.Fatalf("wiederholt %v", kennungen(d.Objekte()))
	}
	// nur ein Objekt am Ende geändert: Spanne der Länge 1
	neu2 := d.Objekte()
	k9 := neu2[9].(Kasten)
	k9.Ebene.Gruppe = 5
	neu2[9] = k9
	if err := d.Neuordnen(neu2); err != nil {
		t.Fatal(err)
	}
	if b := d.verlauf.erledigt[len(d.verlauf.erledigt)-1].b.(neuordnen); b.von != 9 || len(b.vorher) != 1 {
		t.Errorf("Spanne %d+%d, erwartet 9+1", b.von, len(b.vorher))
	}
}
