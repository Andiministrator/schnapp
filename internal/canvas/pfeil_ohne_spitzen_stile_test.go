// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Verify #223 zu ADR-0031 Nachtrag 21 Punkt 1 (ADR-0031 Nachtrag 22 Punkte 1 und 2, F-1444, F-1445).

// pfeilOhneSpitzen zeichnet mit dem Werkzeug Pfeil und „End: None“ einen Pfeil ohne Spitzen; er ist danach gewählt.
func pfeilOhneSpitzen(t *testing.T, s *Sitzung, von, bis document.Punkt) document.Objekt {
	t.Helper()
	s.SetzeWerkzeug(WerkzeugPfeil)
	s.waehleNur(0) // sonst bekäme ein gewähltes Objekt die Spitze
	s.SetzeKopf(false, document.KopfKeine)
	zieh(s, von, bis)
	o := letztes(t, s)
	if p, ok := o.(document.Pfeil); !ok || !istLinie(p) || s.Auswahl != o.Kennung() {
		t.Fatalf("Pfeil ohne Spitzen %+v, Auswahl %d", o, s.Auswahl)
	}
	return o
}

// F-1444: Mit aktivem Werkzeug Pfeil zeigt die Leiste die Schnellstile des Pfeils; der Stand des Objekts trägt dieselbe
// Art. Eine angewandte Kachel passt danach (orange), „+“ legt den Stil unter den Pfeilen ab, ein zweites „+“ ist doppelt,
// und die Grenze von 16 eigenen gilt.
func TestSchnellstilPfeilOhneSpitzen(t *testing.T) {
	s, _, _ := sitzung(t)
	o := pfeilOhneSpitzen(t, s, f(60, 60), f(150, 80))
	if a, ok := s.SchnellArt(); !ok || a != SchnellPfeil {
		t.Fatalf("Schnellstil-Art %v %v", a, ok)
	}
	liste := s.Schnellstile(SchnellPfeil)
	if len(liste) < 2 {
		t.Fatalf("eingebaute Stile des Pfeils: %d", len(liste))
	}
	for i, st := range liste {
		vor, _ := s.D.Objekt(o.Kennung())
		s.WendeSchnellstilAn(st)
		nach, _ := s.D.Objekt(o.Kennung())
		p := nach.(document.Pfeil)
		if want := st.mal(s.faktor()); p.Strich.Farbe != want.Farbe || p.Strich.Breite != want.Breite {
			t.Errorf("Kachel %d trifft das Objekt nicht: Farbe %v Breite %v (vorher %+v)", i, p.Strich.Farbe,
				p.Strich.Breite, vor)
		}
		if !s.SchnellstilPasst(st) || s.PassenderSchnellstil(SchnellPfeil) < 0 {
			t.Errorf("Kachel %d: passt %v, passender %d", i, s.SchnellstilPasst(st), s.PassenderSchnellstil(SchnellPfeil))
		}
	}
	linien := len(s.Schnellstile(SchnellLinie))
	s.SetzeBreite(9)
	s.SetzeFarbe(color.NRGBA{R: 1, G: 2, B: 3, A: 255})
	if st, ok := s.SchnellstilAusStand(SchnellPfeil); !ok || st.Art != SchnellPfeil {
		t.Errorf("Stand: Art %v ok %v", st.Art, ok)
	}
	neu, r := s.FuegeSchnellstilHinzu(SchnellPfeil)
	if r != HinzuOK || neu.Art != SchnellPfeil {
		t.Fatalf("Hinzu: Art %v Ergebnis %v", neu.Art, r)
	}
	if n := len(s.Schnellstile(SchnellLinie)); n != linien {
		t.Errorf("Linien: %d → %d", linien, n)
	}
	if got := s.Schnellstile(SchnellPfeil); !got[len(got)-1].gleichWie(neu) {
		t.Errorf("neuer Stil steht nicht am Ende der Pfeile")
	}
	if i := s.PassenderSchnellstil(SchnellPfeil); i != len(s.Schnellstile(SchnellPfeil))-1 {
		t.Errorf("passender nach „+“: %d", i)
	}
	if _, r := s.FuegeSchnellstilHinzu(SchnellPfeil); r != HinzuDoppelt || s.KannSchnellstilHinzufuegen(SchnellPfeil) {
		t.Errorf("zweites „+“: %v", r)
	}
	// Bis zur Grenze: je Breite ein neuer Stil, dann voll.
	for b := 10.0; ; b++ {
		s.SetzeBreite(b)
		_, r := s.FuegeSchnellstilHinzu(SchnellPfeil)
		if r == HinzuVoll {
			break
		}
		if r != HinzuOK || b > 40 {
			t.Fatalf("Breite %v: %v", b, r)
		}
	}
	n := 0
	for _, e := range s.EigeneSchnellstile() {
		if e.Art == SchnellPfeil {
			n++
		} else {
			t.Errorf("eigener Stil der Art %v", e.Art)
		}
	}
	if n != MaxEigeneSchnellstile {
		t.Errorf("eigene Pfeil-Stile %d", n)
	}
}

// gruppePfeilOhneSpitzen legt eine Gruppe aus einem Pfeil ohne Spitzen und dem Pfeil mit Spitze der Sitzung an und
// wählt sie mit dem Werkzeug Pfeil per Rechtsklick auf den Pfeil ohne Spitzen (der einzige Weg zu mehreren gewählten
// mit aktivem Werkzeug Pfeil, ADR-0031 Nachtrag 22 Punkt 2). Liefert die Kennung des Pfeils ohne Spitzen.
func gruppePfeilOhneSpitzen(t *testing.T) (*Sitzung, int, int) {
	t.Helper()
	s, _, p := sitzung(t)
	lin := pfeilOhneSpitzen(t, s, f(60, 80), f(150, 90)).Kennung()
	s.setzeAuswahl(lin, []int{lin, p})
	if !s.Gruppieren() {
		t.Fatal("Gruppieren")
	}
	s.waehleNur(0)
	if offen, obj := s.KontextBei(f(105, 85)); !offen || !obj {
		t.Fatalf("Rechtsklick: offen %v objekt %v", offen, obj)
	}
	if s.Werkzeug != WerkzeugPfeil || s.AnzahlGewaehlt() != 2 || !s.stilMehrere() {
		t.Fatalf("Werkzeug %v, gewählt %d", s.Werkzeug, s.AnzahlGewaehlt())
	}
	return s, lin, p
}

// F-1445 (H2 bis H6, H9, H10): Mit dem Werkzeug Pfeil und einer Gruppe mit einem Pfeil ohne Spitzen gilt auch dieser in
// allen Zweigen für mehrere gewählte als Pfeil: Farbziele heißen nach dem Pfeil, Änderungen merkt der Stil des Pfeils,
// Ersatzwerte von Schatten und Rand kommen aus ihm, Schnellstile des Pfeils treffen ihn.
func TestPfeilOhneSpitzenInGruppeGiltAlsPfeil(t *testing.T) {
	s, lin, p := gruppePfeilOhneSpitzen(t)
	if w, ok := s.FarbzielArt(); !ok || w != WerkzeugPfeil {
		t.Errorf("FarbzielArt %v %v", w, ok)
	}
	linie := s.stilVon(WerkzeugLinie)
	// Ersatzwerte im Stil des Pfeils (Schatten aus, Werte gemerkt; Randfarbe gemerkt).
	schatten := document.Schatten{Winkel: 45, Laenge: 21, Weich: 3, Farbe: color.NRGBA{R: 200, A: 255}}
	randFarbe := color.NRGBA{G: 180, A: 255}
	s.aendereStil(WerkzeugPfeil, func(z *Stil) {
		z.Schatten = schatten
		z.Rand.Farbe = randFarbe
		z.MehrOptionen = false
	})
	s.SetzeBreite(13)
	if b := s.stilVon(WerkzeugPfeil).Breite; b != 13 {
		t.Errorf("Breite im Stil des Pfeils %v", b)
	}
	s.SchalteSchatten()
	o, _ := s.D.Objekt(lin)
	if sch := o.Ebenenwerte().Schatten; !sch.An || sch.Laenge != schatten.Laenge || sch.Farbe != schatten.Farbe {
		t.Errorf("Schatten des Pfeils ohne Spitzen: %+v", sch)
	}
	if !s.SchalteFarbziel(FeldRand) {
		t.Fatal("Rand einschalten")
	}
	o, _ = s.D.Objekt(lin)
	if r, _ := document.RandVon(o); r.Farbe != randFarbe {
		t.Errorf("Randfarbe des Pfeils ohne Spitzen: %v", r.Farbe)
	}
	s.SchalteMehrOptionen()
	if !s.stilVon(WerkzeugPfeil).MehrOptionen {
		t.Error("„More options“ nicht im Stil des Pfeils")
	}
	st := s.Schnellstile(SchnellPfeil)[1]
	s.WendeSchnellstilAn(st)
	o, _ = s.D.Objekt(lin)
	if want := st.mal(s.faktor()); o.(document.Pfeil).Strich.Farbe != want.Farbe {
		t.Errorf("Schnellstil trifft den Pfeil ohne Spitzen nicht: %v", o.(document.Pfeil).Strich.Farbe)
	}
	if q, _ := s.D.Objekt(p); q.(document.Pfeil).Strich.Farbe != st.mal(s.faktor()).Farbe {
		t.Errorf("Schnellstil trifft den Pfeil nicht")
	}
	if got := s.stilVon(WerkzeugLinie); got.Breite != linie.Breite || got.Schatten != linie.Schatten ||
		got.Rand != linie.Rand || got.MehrOptionen != linie.MehrOptionen || got.Farbe != linie.Farbe {
		t.Errorf("Stil der Linie geändert: %+v → %+v", linie, got)
	}
}

// F-1445 (H3): Allein gewählt heißt das Farbziel des Pfeils ohne Spitzen nach dem Werkzeug Pfeil.
func TestFarbzielArtPfeilOhneSpitzen(t *testing.T) {
	s, _, _ := sitzung(t)
	pfeilOhneSpitzen(t, s, f(60, 60), f(150, 80))
	if w, ok := s.FarbzielArt(); !ok || w != WerkzeugPfeil {
		t.Errorf("FarbzielArt %v %v", w, ok)
	}
}
