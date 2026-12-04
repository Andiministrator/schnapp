// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"math"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// ADR-0031 Nachträge 19 und 20: Das Werkzeug Linie legt einen Pfeil ohne Spitzen an (kein Formatwechsel); ein Pfeil ohne
// Spitzen gilt für Leiste, Ebenen und Schnellstile als Linie; sie hat einen eigenen Stil ([line] in tools.ini) und eine
// eigene Schnellstil-Art mit den eingebauten Stilen des Pfeils.

func TestLinieAnlegen(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugPfeil)
	s.SetzeKopf(true, document.KopfPunkt) // der Stil des Pfeils hat Spitzen an beiden Enden …
	s.SetzeWerkzeug(WerkzeugLinie)
	zieh(s, f(60, 60), f(150, 80))
	l, ok := letztes(t, s).(document.Pfeil)
	if !ok || l.Multipliziert() || l.Ende != document.KopfKeine || l.KopfAnfang() != document.KopfKeine {
		t.Fatalf("Linie %+v", letztes(t, s)) // … die Linie hat keine
	}
	if w, ok := objektWerkzeug(l); !ok || w != WerkzeugLinie {
		t.Errorf("objektWerkzeug %v", w)
	}
	// Umschalt: 45° wie beim Pfeil.
	s.Umschalt = true
	zieh(s, f(20, 20), f(120, 90))
	l = letztes(t, s).(document.Pfeil)
	if d := l.B.Minus(l.A); math.Abs(math.Abs(d.X)-math.Abs(d.Y)) > 1e-9 || d.X == 0 || l.Ende != document.KopfKeine {
		t.Errorf("Umschalt: %v → %v", l.A, l.B)
	}
	// Der Pfeil behält seine Spitzen und bleibt ein Pfeil.
	s.Umschalt = false
	s.SetzeWerkzeug(WerkzeugPfeil)
	zieh(s, f(10, 90), f(60, 95))
	if p := letztes(t, s).(document.Pfeil); p.Ende != document.KopfDreieck || p.KopfAnfang() != document.KopfPunkt {
		t.Errorf("Pfeil %+v", p)
	} else if w, _ := objektWerkzeug(p); w != WerkzeugPfeil {
		t.Errorf("Pfeil gilt als %v", w)
	}
}

// Ein Pfeil, dessen Spitzen beide auf „keine“ gesetzt werden, gilt danach als Linie; eine Spitze an einer Linie macht
// sie wieder zum Pfeil. Der Stil der Linie merkt keine Spitze (Nachtrag 20 Punkt 3).
func TestLinieUndPfeilWechseln(t *testing.T) {
	s, _, p := sitzung(t)
	s.waehleNur(p)
	if i := s.Seitenleiste(); !i.Pfeilform || i.Werkzeug != WerkzeugPfeil {
		t.Fatalf("Leiste am Pfeil %+v", i)
	}
	s.SetzeKopf(false, document.KopfKeine)
	if w, _ := objektWerkzeug(mustObjekt(t, s, p)); w != WerkzeugLinie {
		t.Fatalf("ohne Spitzen: %v", w)
	}
	i := s.Seitenleiste()
	if !i.Pfeilform || i.Werkzeug != WerkzeugLinie || !i.Strich || !i.Farbe {
		t.Errorf("Leiste an der Linie %+v", i)
	}
	s.SetzeKopf(false, document.KopfRaute)
	if o := mustObjekt(t, s, p).(document.Pfeil); o.Ende != document.KopfRaute {
		t.Errorf("Spitze an der Linie nicht gesetzt: %+v", o)
	}
	if w, _ := objektWerkzeug(mustObjekt(t, s, p)); w != WerkzeugPfeil {
		t.Errorf("mit Spitze: %v", w)
	}
	if st := s.stilVon(WerkzeugLinie); st.KopfEnde == document.KopfRaute {
		t.Error("die Linie merkt die Spitze in ihrem Stil")
	}
	// Mehrere: die Spitze geht an alle Pfeile, der Stil der Linie bleibt ohne.
	s.SetzeKopf(false, document.KopfKeine)
	s.SetzeWerkzeug(WerkzeugLinie)
	zieh(s, f(60, 60), f(150, 80))
	l := letztes(t, s).Kennung()
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(p)
	s.SchalteGewaehlt(l)
	if !s.SetzeKopf(false, document.KopfPunkt) {
		t.Fatal("Spitze an mehreren ohne Wirkung")
	}
	if s.stilVon(WerkzeugLinie).KopfEnde == document.KopfPunkt {
		t.Error("die Linie merkt die Spitze der Mehrfachauswahl")
	}
}

// Beim Werkzeug Linie zeigt die Leiste keine Spitzen (sie legt immer keine an), wohl aber Strich, Farbe und Rand.
func TestLinieLeisteUndStil(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugLinie)
	if i := s.Seitenleiste(); i.Pfeilform || !i.Strich || !i.Farbe || i.Werkzeug != WerkzeugLinie {
		t.Errorf("Leiste beim Werkzeug %+v", i)
	}
	if !randWerkzeug(WerkzeugLinie) || fuellWerkzeug(WerkzeugLinie) {
		t.Error("Linie: Rand ja, Füllung nein")
	}
	s.SetzeBreite(17)
	s.SetzeWerkzeug(WerkzeugPfeil)
	if s.Stil.Breite == 17 {
		t.Error("Breite der Linie am Pfeil")
	}
	s.SetzeWerkzeug(WerkzeugLinie)
	if s.Stil.Breite != 17 {
		t.Errorf("Breite der Linie %v", s.Stil.Breite)
	}
	if werkzeugAbschnitt(WerkzeugLinie) != settings.ArtLinie {
		t.Error("Abschnitt in tools.ini")
	}
	var gefunden bool
	for _, w := range s.WerkzeugStile() {
		if w.Stil.Art == settings.ArtLinie && w.Stil.Breite == 17 {
			gefunden = true
		}
	}
	if !gefunden {
		t.Errorf("tools.ini ohne [line]: %+v", s.WerkzeugStile())
	}
}

func TestLinieSchnellstile(t *testing.T) {
	s, _, _ := sitzung(t)
	if a, ok := werkzeugArt(WerkzeugLinie); !ok || a != SchnellLinie {
		t.Errorf("Art %v", a)
	}
	if w, ok := schnellWerkzeug(SchnellLinie); !ok || w != WerkzeugLinie {
		t.Errorf("Werkzeug der Art %v", w)
	}
	ein := EingebauteSchnellstile(SchnellLinie)
	pf := EingebauteSchnellstile(SchnellPfeil)
	if len(ein) != len(pf) || len(ein) == 0 || ein[0].Art != SchnellLinie || ein[0].Farbe != pf[0].Farbe {
		t.Fatalf("eingebaute Stile %+v", ein)
	}
	s.SetzeWerkzeug(WerkzeugLinie)
	zieh(s, f(60, 60), f(150, 80))
	if st, ok := objektStandOhneSchatten(letztes(t, s)); !ok || st.Art != SchnellLinie {
		t.Errorf("Stand: %+v", st)
	}
	eigen, ok := SchnellstilAus(ein[1].Einstellung())
	if !ok || eigen.Art != SchnellLinie || eigen.Breite != ein[1].Breite {
		t.Errorf("Rundlauf über styles.ini: %+v", eigen)
	}
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(letztes(t, s).Kennung())
	if !s.WendeSchnellstilAn(ein[4]) { // „Rot, dick“
		t.Fatal("Schnellstil ohne Wirkung")
	}
	if l := letztes(t, s).(document.Pfeil); l.Strich.Breite != ein[4].Breite || !istLinie(l) {
		t.Errorf("nach dem Schnellstil: %+v", l)
	}
}
