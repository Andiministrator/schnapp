// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

// randLauf: Editor 1200×1000 mit einem gewählten Pfeil.
func randLauf(t *testing.T) (*menueLauf, int) {
	t.Helper()
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	id, err := l.e.s.D.Hinzufuegen(document.GeraderPfeil(document.Pt(20, 20), document.Pt(160, 80),
		document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 6}))
	if err != nil {
		t.Fatal(err)
	}
	l.e.s.Auswahl = id
	l.setle()
	return l, id
}

func randVon(t *testing.T, l *menueLauf, id int) document.Rand {
	t.Helper()
	o, ok := l.e.s.D.Objekt(id)
	if !ok {
		t.Fatal("Objekt fehlt")
	}
	r, _ := document.RandVon(o)
	return r
}

// ADR-0021 Nachtrag 31 Punkt 7: Am Pfeil die Zeilen Füllung · Rand · Schatten; das Kästchen schaltet den Rand ein
// (Weiß), erst dann steht „▸“; es klappt Regler und „Auto“ auf, der Regler setzt die Breite in einem Schritt, „Auto“
// schaltet zurück auf automatisch; ⇄ steht und tauscht Füllung und Rand.
func TestRandLeiste(t *testing.T) {
	l, id := randLauf(t)
	k := &l.e.seite
	if n := namen(k); !slices.Equal(n, []canvas.FarbzielName{canvas.ZielFuellung, canvas.ZielRand, canvas.ZielSchatten}) {
		t.Fatalf("Pfeil: Zeilen %v", n)
	}
	if !k.fk.randMehrRahmen.Empty() {
		t.Error("„▸“ am ausgeschalteten Rand")
	}
	if !k.fk.tauschRahmen.Empty() {
		t.Error("⇄ am Pfeil ohne Rand (F-1341)")
	}
	l.klick(mitte(hakenRahmen(k, canvas.FeldRand)))
	l.setle()
	if k.fk.tauschRahmen.Empty() {
		t.Error("kein ⇄ am Pfeil mit Rand")
	}
	if r := randVon(t, l, id); r.Farbe != canvas.Weiss || r.Breite != 0 {
		t.Fatalf("eingeschaltet: %+v", r)
	}
	if k.fk.randMehrRahmen.Empty() {
		t.Fatal("kein „▸“ am Rand")
	}
	l.klick(mitte(k.fk.randMehrRahmen))
	l.setle()
	rl := &l.e.randL
	if rl.regler.Empty() || rl.autoRahmen.Empty() || rl.wertText != "2 px" {
		t.Fatalf("Einzelheiten: Regler %v, Auto %v, Wert %q", rl.regler, rl.autoRahmen, rl.wertText)
	}
	vor := l.e.s.D.Stand()
	l.ziehe(lageIn(rl.regler, 0.2, 0.5), lageIn(rl.regler, 1.4, 0.5))
	if r := randVon(t, l, id); r.Breite != l.e.s.RandMax() {
		t.Fatalf("nach dem Ziehen %+v, Soll Breite %v", r, l.e.s.RandMax())
	}
	if l.e.s.BreiteZugLaeuft() || rl.zieht {
		t.Error("Zug hängt nach dem Loslassen")
	}
	l.e.s.Rueckgaengig()
	if l.e.s.D.Stand() != vor || randVon(t, l, id).Breite != 0 {
		t.Errorf("ein Rückgängig: %+v", randVon(t, l, id))
	}
	l.e.s.Wiederholen()
	l.setle()
	l.klick(mitte(rl.autoRahmen))
	l.setle()
	if r := randVon(t, l, id); r.Breite != 0 {
		t.Errorf("„Auto“: %+v", r)
	}
	l.klick(mitte(rl.stufeRahmen[1])) // +: von automatisch 2 auf 3
	l.setle()
	if r := randVon(t, l, id); r.Breite != 3 {
		t.Errorf("+: %+v", r)
	}
	l.klick(mitte(k.fk.tauschRahmen))
	l.setle()
	o, _ := l.e.s.D.Objekt(id)
	if p := o.(document.Pfeil); p.Strich.Farbe != canvas.Weiss || p.Rand.Farbe != (color.NRGBA{R: 200, A: 255}) {
		t.Errorf("⇄: Strich %v, Rand %v", p.Strich.Farbe, p.Rand.Farbe)
	}
}

// Die Zeile Rand macht den Rand zum Ziel des Farbwählers: er färbt dann den Rand, nicht den Strich; ausgeschaltet
// verschwinden „▸“ und die Einzelheiten.
func TestRandLeisteFarbeUndAus(t *testing.T) {
	l, id := randLauf(t)
	k := &l.e.seite
	l.klick(mitte(hakenRahmen(k, canvas.FeldRand)))
	l.setle()
	l.klick(mitte(zeileRahmen(k, canvas.FeldRand)))
	l.setle()
	if l.e.s.AktivesFeld() != canvas.FeldRand || !k.fk.auf {
		t.Fatalf("Feld %v, Wähler auf %v", l.e.s.AktivesFeld(), k.fk.auf)
	}
	gruen := color.NRGBA{G: 200, A: 255}
	l.e.s.SetzeFarbe(gruen)
	if r := randVon(t, l, id); r.Farbe != gruen {
		t.Errorf("Rand %+v, Soll grün", r)
	}
	k.fk.randAuf = true
	l.klick(mitte(hakenRahmen(k, canvas.FeldRand)))
	l.setle()
	if randVon(t, l, id).An() || !k.fk.randMehrRahmen.Empty() || !l.e.randL.regler.Empty() {
		t.Errorf("aus: Rand %+v, „▸“ %v, Regler %v", randVon(t, l, id), k.fk.randMehrRahmen, l.e.randL.regler)
	}
}

// randEinzelDp ist die gezeichnete Höhe der Einzelheiten; farbkopfHoehe die des Kopfs mit vier Zeilen (Text).
func TestRandEinzelHoehe(t *testing.T) {
	l, _ := randLauf(t)
	k := &l.e.seite
	k.fk.randAuf = true
	l.klick(mitte(hakenRahmen(k, canvas.FeldRand)))
	l.setle()
	rl := &l.e.randL
	if h := rl.autoRahmen.Max.Y + 6 + 4 - rl.stufeRahmen[0].Min.Y; h != randEinzelDp {
		t.Errorf("Einzelheiten %d dp hoch, randEinzelDp = %d", h, randEinzelDp)
	}
	if farbkopfHoehe(3) != farbkopfHoeheDp || farbkopfHoehe(4) != 4*farbZeileDp+3*farbZeileAbstDp+10 {
		t.Errorf("Kopf: %d, %d", farbkopfHoehe(3), farbkopfHoehe(4))
	}
}
