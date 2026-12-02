// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

// ADR-0060 Nachtrag 7 Punkt 4: Ein Zug über die Bildeffekte ändert sie ohne Schritt, BeendeZug macht daraus genau
// einen (keinen bei gleichem Stand), BrecheZugAb stellt her. Während des Zugs sehen BildeffekteOhneZug und
// ObjekteOhneZug den Stand davor; Rückgängig, Abzug, SetzeBildeffekte und Objekt-Züge warten.
func TestEffektZug(t *testing.T) {
	d, err := Neu(image.NewNRGBA(image.Rect(0, 0, 40, 30)))
	if err != nil {
		t.Fatal(err)
	}
	id, _ := d.Hinzufuegen(Kasten{Bereich: R(Pt(1, 1), Pt(9, 9)), Fuellung: color.NRGBA{A: 255}})
	vor := Bildeffekte{Rahmen: 2, RahmenFarbe: color.NRGBA{R: 9, A: 255}}
	if err := d.SetzeBildeffekte(vor); err != nil {
		t.Fatal(err)
	}
	stand := d.Stand()
	if err := d.EffektZugSetze(vor); !errors.Is(err, ErrKeinZug) {
		t.Errorf("EffektZugSetze ohne Zug: %v", err)
	}
	if err := d.BeginneZug(id); err != nil {
		t.Fatal(err)
	}
	if err := d.EffektZugSetze(vor); !errors.Is(err, ErrKeinZug) {
		t.Errorf("EffektZugSetze im Objekt-Zug: %v", err)
	}
	_ = d.BrecheZugAb()

	if err := d.BeginneEffektZug(); err != nil || !d.EffektZugLaeuft() {
		t.Fatal(err)
	}
	if err := d.BeginneEffektZug(); !errors.Is(err, ErrZugLaeuft) {
		t.Error("zweiter Zug begann")
	}
	neu := vor
	neu.Rahmen = 7
	if err := d.EffektZugSetze(neu); err != nil || d.Bildeffekte() != neu || d.BildeffekteOhneZug() != vor {
		t.Fatalf("im Zug: %v, %+v, ohne Zug %+v", err, d.Bildeffekte(), d.BildeffekteOhneZug())
	}
	if err := d.EffektZugSetze(Bildeffekte{Rahmen: MaxRahmen + 1}); err == nil || d.Bildeffekte() != neu {
		t.Error("ungültige Effekte im Zug angenommen")
	}
	if len(d.ObjekteOhneZug()) != 1 {
		t.Error("ObjekteOhneZug verliert das Objekt im Effekt-Zug")
	}
	if o, _ := d.Objekt(id); d.ZugSetze(o) == nil {
		t.Error("ZugSetze eines Objekts im Effekt-Zug")
	}
	if d.Rueckgaengig() == nil || d.SetzeBildeffekte(vor) == nil || d.BeginneZug(id) == nil {
		t.Error("Rückgängig, SetzeBildeffekte oder Objekt-Zug während des Effekt-Zugs")
	}
	if _, err := d.Abzug(); err == nil {
		t.Error("Abzug während des Effekt-Zugs")
	}
	if err := d.BrecheZugAb(); err != nil || d.Bildeffekte() != vor || d.Stand() != stand || d.EffektZugLaeuft() {
		t.Fatal("Abbruch stellt nicht her")
	}
	// Gleicher Stand: kein Schritt.
	_ = d.BeginneEffektZug()
	_ = d.EffektZugSetze(neu)
	_ = d.EffektZugSetze(vor)
	if err := d.BeendeZug(); err != nil || d.Stand() != stand {
		t.Error("unveränderter Zug hinterließ einen Schritt")
	}
	_ = d.BeginneEffektZug()
	_ = d.EffektZugSetze(neu)
	if err := d.BeendeZug(); err != nil || d.Stand() == stand || d.Bildeffekte() != neu {
		t.Fatal("Zug nicht übernommen")
	}
	_ = d.Rueckgaengig()
	if d.Bildeffekte() != vor || d.Stand() != stand {
		t.Error("Rückgängig nach dem Zug")
	}
	_ = d.Wiederholen()
	if d.Bildeffekte() != neu {
		t.Error("Wiederholen nach dem Zug")
	}
	// In gespeicherter Form: ein ausgeschalteter Schatten wird zum Nullwert.
	_ = d.BeginneEffektZug()
	aus := neu
	aus.Schatten = Schatten{Laenge: 3}
	_ = d.EffektZugSetze(aus)
	if d.Bildeffekte().Schatten != (Schatten{}) {
		t.Errorf("Schatten im Zug %+v", d.Bildeffekte().Schatten)
	}
	_ = d.BrecheZugAb()
}
