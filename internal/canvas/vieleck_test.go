// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"
	"slices"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// eckKlick drückt und lässt am Fensterpunkt p los.
func eckKlick(s *Sitzung, p document.Punkt) {
	s.Druecken(p, TastePrimaer)
	s.Loslassen(p)
}

// vieleckSitzung ist eine Sitzung mit dem Werkzeug Vieleck, ohne Einrasten (Alt), und die Zahl der Objekte davor.
func vieleckSitzung(t *testing.T) (*Sitzung, int) {
	t.Helper()
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugVieleck)
	s.SetzeAlt(true)
	return s, len(s.D.Objekte())
}

// vieleckEcken liefert die Ecken des obersten Objekts, wenn es ein Vieleck ist.
func vieleckEcken(t *testing.T, s *Sitzung) []document.Punkt {
	t.Helper()
	v, ok := letztes(t, s).(document.Vieleck)
	if !ok {
		t.Fatalf("kein Vieleck: %+v", letztes(t, s))
	}
	return v.Punkte()
}

// ADR-0065 Punkt 3: Klicks setzen Ecken, der Doppelklick schließt (seine Ecke zählt einmal), das Schließen ist genau ein
// Schritt, das neue Vieleck ist gewählt; die Form im Aufbau ist kein Schritt.
func TestVieleckKlicksUndDoppelklick(t *testing.T) {
	s, n := vieleckSitzung(t)
	vor := s.D.Stand()
	eckKlick(s, f(60, 10))
	eckKlick(s, f(60, 10)) // dieselbe Ecke noch einmal: zählt einmal
	if s.VieleckEcken() != 1 {
		t.Fatalf("doppelte Ecke: %d Ecken", s.VieleckEcken())
	}
	eckKlick(s, f(90, 10))
	if !s.VieleckLaeuft() || s.D.Stand() != vor || len(s.D.Objekte()) != n {
		t.Fatalf("Aufbau: läuft %v, Stand geändert %v, Objekte %d", s.VieleckLaeuft(), s.D.Stand() != vor, len(s.D.Objekte()))
	}
	eckKlick(s, f(90, 40))
	s.Doppelklick(f(90, 40))
	s.Loslassen(f(90, 40))
	if s.VieleckLaeuft() || len(s.D.Objekte()) != n+1 {
		t.Fatalf("nach dem Doppelklick: läuft %v, Objekte %d", s.VieleckLaeuft(), len(s.D.Objekte()))
	}
	soll := []document.Punkt{document.Pt(60, 10), document.Pt(90, 10), document.Pt(90, 40)}
	if e := vieleckEcken(t, s); !slices.Equal(e, soll) {
		t.Errorf("Ecken %v, Soll %v", e, soll)
	}
	if v := letztes(t, s); s.Auswahl != v.Kennung() {
		t.Errorf("Auswahl %d, Soll das neue Vieleck %d", s.Auswahl, v.Kennung())
	}
	if !s.Rueckgaengig() || len(s.D.Objekte()) != n || s.D.Stand() != vor {
		t.Errorf("ein Rückgängig nimmt das Vieleck nicht weg: %d Objekte", len(s.D.Objekte()))
	}
}

// Ein Klick auf die erste Ecke schließt ab drei Ecken; Enter schließt; unter drei Ecken schließen beide nicht.
func TestVieleckSchliessenErsteEckeUndEnter(t *testing.T) {
	s, n := vieleckSitzung(t)
	eckKlick(s, f(60, 10))
	eckKlick(s, f(90, 10))
	eckKlick(s, f(60.5, 10.5)) // auf die erste Ecke mit zwei Ecken: eine dritte Ecke, kein Schließen
	if !s.VieleckLaeuft() || len(s.D.Objekte()) != n {
		t.Fatalf("mit zwei Ecken geschlossen")
	}
	eckKlick(s, f(80, 45))
	eckKlick(s, f(62, 12)) // in der Fangweite der ersten Ecke
	if s.VieleckLaeuft() || len(s.D.Objekte()) != n+1 || len(vieleckEcken(t, s)) != 4 {
		t.Fatalf("Klick auf die erste Ecke schließt nicht: läuft %v, Objekte %d", s.VieleckLaeuft(), len(s.D.Objekte()))
	}

	s.Abwaehlen()
	eckKlick(s, f(120, 10))
	eckKlick(s, f(150, 10))
	if s.Enter(false) || !s.VieleckLaeuft() {
		t.Fatal("Enter schließt mit zwei Ecken")
	}
	eckKlick(s, f(150, 40))
	if !s.Enter(false) || s.VieleckLaeuft() || len(s.D.Objekte()) != n+2 {
		t.Fatalf("Enter schließt nicht: Objekte %d", len(s.D.Objekte()))
	}
}

// Esc verwirft die Form, Rücktaste und Rückgängig nehmen die letzte Ecke; nichts davon ist ein Schritt.
func TestVieleckEscRuecktasteRueckgaengig(t *testing.T) {
	s, n := vieleckSitzung(t)
	vor := s.D.Stand()
	eckKlick(s, f(60, 10))
	eckKlick(s, f(90, 10))
	eckKlick(s, f(90, 40))
	if !s.VieleckZurueck() || s.VieleckEcken() != 2 {
		t.Fatalf("Rücktaste: %d Ecken", s.VieleckEcken())
	}
	if !s.Rueckgaengig() || s.VieleckEcken() != 1 || s.D.Stand() != vor {
		t.Fatalf("Rückgängig: %d Ecken", s.VieleckEcken())
	}
	s.Esc()
	if s.VieleckLaeuft() || len(s.D.Objekte()) != n || s.D.Stand() != vor || s.Werkzeug != WerkzeugVieleck {
		t.Fatalf("Esc: läuft %v, Objekte %d, Werkzeug %v", s.VieleckLaeuft(), len(s.D.Objekte()), s.Werkzeug)
	}
}

// Ein Werkzeugwechsel übernimmt eine Form mit drei Ecken und verwirft eine mit zwei.
func TestVieleckWerkzeugwechselUebernimmt(t *testing.T) {
	s, n := vieleckSitzung(t)
	eckKlick(s, f(60, 10))
	eckKlick(s, f(90, 10))
	s.SetzeWerkzeug(WerkzeugKasten)
	if s.VieleckLaeuft() || len(s.D.Objekte()) != n {
		t.Fatalf("zwei Ecken: Objekte %d", len(s.D.Objekte()))
	}
	s.SetzeWerkzeug(WerkzeugVieleck)
	eckKlick(s, f(60, 10))
	eckKlick(s, f(90, 10))
	eckKlick(s, f(90, 40))
	s.SetzeWerkzeug(WerkzeugAuswahl)
	if s.VieleckLaeuft() || len(s.D.Objekte()) != n+1 || len(vieleckEcken(t, s)) != 3 {
		t.Fatalf("drei Ecken nicht übernommen: Objekte %d", len(s.D.Objekte()))
	}
}

// Umschalt legt die neue Ecke ins 45°-Raster zur vorigen; Ziehen setzt die Ecke beim Loslassen.
func TestVieleckUmschaltUndZiehen(t *testing.T) {
	s, _ := vieleckSitzung(t)
	eckKlick(s, f(60, 10))
	s.Umschalt = true
	eckKlick(s, f(100, 14)) // fast waagerecht: waagerecht
	s.Umschalt = false
	s.Druecken(f(100, 60), TastePrimaer)
	s.Ziehen(f(110, 70))
	s.Loslassen(f(120, 80))
	s.Enter(false)
	e := vieleckEcken(t, s)
	if len(e) != 3 || e[1].Y != 10 || !nah(e[2], document.Pt(120, 80)) {
		t.Errorf("Ecken %v: zweite Ecke waagerecht zur ersten, dritte am Loslassen", e)
	}
}

// Zu klein bleibt nichts liegen (MinObjekt Fensterpixel in beiden Richtungen).
func TestVieleckZuKleinVerworfen(t *testing.T) {
	s, n := vieleckSitzung(t)
	eckKlick(s, f(60, 10))
	eckKlick(s, f(63, 10))
	eckKlick(s, f(63, 13))
	if !s.Enter(false) || s.VieleckLaeuft() || len(s.D.Objekte()) != n {
		t.Errorf("ein winziges Vieleck blieb liegen: %d Objekte", len(s.D.Objekte()))
	}
}

// ADR-0065 Punkt 4: je Ecke ein Punktgriff; Ziehen verschiebt nur diese Ecke als einen Schritt. Treffer: mit Füllung
// innen, ohne nur am Strich.
func TestVieleckGriffeUndTreffer(t *testing.T) {
	s, _ := vieleckSitzung(t)
	eckKlick(s, f(60, 10))
	eckKlick(s, f(150, 10))
	eckKlick(s, f(150, 90))
	s.Enter(false)
	v := letztes(t, s).(document.Vieleck)
	if g := Griffe(v); len(g) != 3 || g[2].Art != GriffEcke+2 || g[2].Ort != document.Pt(150, 90) {
		t.Fatalf("Griffe %v", g)
	}
	s.SetzeWerkzeug(WerkzeugAuswahl)
	vor := s.D.Stand()
	s.Druecken(f(150, 90), TastePrimaer)
	s.Ziehen(f(140, 80))
	s.Loslassen(f(130, 70))
	e := vieleckEcken(t, s)
	if e[2] != document.Pt(130, 70) || e[0] != document.Pt(60, 10) || !s.Rueckgaengig() || s.D.Stand() != vor {
		t.Errorf("Griff: Ecken %v", e)
	}
	innen := document.Pt(130, 40)
	if trifft(v, innen, 1) {
		t.Error("ohne Füllung im Inneren getroffen")
	}
	v.Fuellung = color.NRGBA{A: 255}
	if !trifft(v, innen, 1) || !trifft(v, document.Pt(100, 11), 1) {
		t.Error("mit Füllung innen bzw. am Strich nicht getroffen")
	}
}

// ADR-0065 Punkt 4: Drehen über die Punkte (Menü), ein Schritt; das Vieleck hat keinen Winkel.
func TestVieleckDrehenUeberPunkte(t *testing.T) {
	s, _ := vieleckSitzung(t)
	eckKlick(s, f(60, 20))
	eckKlick(s, f(100, 20))
	eckKlick(s, f(100, 60))
	s.Enter(false)
	if document.DrehartVon(letztes(t, s)) != document.DrehtUeberPunkte {
		t.Fatal("Drehart")
	}
	if !s.Drehe(90) {
		t.Fatal("Drehen abgelehnt")
	}
	e := vieleckEcken(t, s)
	// um den Schwerpunkt der Ecken (document.PunktMitte, ADR-0062 Nachtrag 12; vorher die Mitte ihrer Hülle)
	dr := document.NeueDrehung(90, document.Pt(260.0/3, 100.0/3))
	soll := []document.Punkt{dr.Gedreht(document.Pt(60, 20)), dr.Gedreht(document.Pt(100, 20)), dr.Gedreht(document.Pt(100, 60))}
	for i := range soll {
		if !nahe(e[i], soll[i], 0.006) { // Ecken auf 1/100 px
			t.Errorf("gedreht %v, Soll %v", e, soll)
			break
		}
	}
}

// Die Leiste zeigt für das Werkzeug Vieleck Farbe, Füllung, Strich und Strichart wie beim Kasten.
func TestVieleckLeisteWieKasten(t *testing.T) {
	s, _ := vieleckSitzung(t)
	i := s.Seitenleiste()
	if !i.Strich || !i.Farbe {
		t.Errorf("Leiste %+v", i)
	}
	if !fuellWerkzeug(WerkzeugVieleck) || werkzeugAbschnitt(WerkzeugVieleck) != "polygon" {
		t.Error("Füllung bzw. Abschnitt in tools.ini")
	}
	if a, ok := werkzeugArt(WerkzeugVieleck); !ok || len(EingebauteSchnellstile(a)) != len(EingebauteSchnellstile(SchnellKasten)) {
		t.Error("Schnellstile wie der Kasten")
	}
}

// Höchstens MaxVieleckEcken Ecken.
func TestVieleckHoechstensMaxEcken(t *testing.T) {
	s, _ := vieleckSitzung(t)
	eckKlick(s, f(195, 95)) // die erste Ecke abseits: kein späterer Klick trifft sie
	for i := range document.MaxVieleckEcken + 5 {
		eckKlick(s, f(float64(10+i%170), float64(5+i/170*10)))
	}
	if s.VieleckEcken() != document.MaxVieleckEcken {
		t.Errorf("%d Ecken, Soll %d", s.VieleckEcken(), document.MaxVieleckEcken)
	}
}
