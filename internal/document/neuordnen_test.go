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
