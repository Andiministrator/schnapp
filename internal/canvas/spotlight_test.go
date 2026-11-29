// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// ADR-0053: Das Werkzeug Spotlight legt einen Kasten mit Füllung außen an (Schwarz 50 %, ohne Rand), in der Form der
// Leiste; der Treffer liegt im hellen Bereich, nicht in der dunklen Fläche; Schnellstile tragen kein Spotlight.

func TestSpotlightAnlegen(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugSpotlight)
	zieh(s, f(90, 80), f(40, 40))
	k, ok := letztes(t, s).(document.Kasten)
	if !ok || !k.Aussen || k.Form != document.FormRechteck || k.Bereich != document.R(document.Pt(40, 40), document.Pt(90, 80)) {
		t.Fatalf("Spotlight %+v", letztes(t, s))
	}
	if k.Fuellung != SpotlightDunkel || k.Strich.Farbe.A != 0 || k.Eckradius != 0 {
		t.Errorf("Stil %+v", k)
	}
	// Form Ellipse und abgerundet aus der Leiste; Umschalt = Kreis.
	s.Auswahl = 0
	s.SetzeLupenform(document.LupeEllipse)
	s.Umschalt = true
	zieh(s, f(120, 60), f(140, 70))
	if k = letztes(t, s).(document.Kasten); !k.Aussen || k.Form != document.FormEllipse ||
		k.Bereich != document.R(document.Pt(120, 60), document.Pt(140, 80)) {
		t.Errorf("Kreis %+v", k)
	}
	s.Umschalt = false
	s.Auswahl = 0
	s.SetzeLupenform(document.LupeAbgerundet)
	zieh(s, f(150, 10), f(190, 40))
	// Eckradius 0,2 × kürzere Seite des (eingerasteten) Bereichs.
	if k = letztes(t, s).(document.Kasten); k.Form != document.FormRechteck || k.Eckradius != 0.2*min(k.Bereich.Breite(), k.Bereich.Hoehe()) ||
		k.Eckradius == 0 {
		t.Errorf("abgerundet %+v", k)
	}
	// Der Kasten bleibt ein gewöhnlicher Kasten.
	s.SetzeWerkzeug(WerkzeugKasten)
	zieh(s, f(150, 20), f(190, 40))
	if k = letztes(t, s).(document.Kasten); k.Aussen {
		t.Error("Kasten mit Füllung außen")
	}
}

func TestSpotlightFormGewaehlt(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugSpotlight)
	zieh(s, f(40, 40), f(140, 90))
	id := letztes(t, s).Kennung()
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(id)
	if i := s.Seitenleiste(); i.Werkzeug != WerkzeugSpotlight || !i.Lupenform || !i.Farbe || !i.Strich {
		t.Errorf("Leiste %+v", i)
	}
	if !s.SetzeLupenform(document.LupeAbgerundet) {
		t.Fatal("Form nicht geändert")
	}
	k := letztes(t, s).(document.Kasten)
	if k.Eckradius != 10 || s.Lupenform() != document.LupeAbgerundet {
		t.Errorf("abgerundet: %+v, Leiste %v", k, s.Lupenform())
	}
	s.SetzeLupenform(document.LupeEllipse)
	if k = letztes(t, s).(document.Kasten); k.Form != document.FormEllipse || k.Eckradius != 0 || !k.Aussen {
		t.Errorf("Ellipse: %+v", k)
	}
	if s.SetzeLupenform(document.LupeEllipse) {
		t.Error("dieselbe Form ist ein Schritt")
	}
	s.Rueckgaengig()
	if k = letztes(t, s).(document.Kasten); k.Form != document.FormRechteck || k.Eckradius != 10 {
		t.Errorf("rückgängig: %+v", k)
	}
	// Die Wahl gilt für folgende Spotlights, nicht für die Lupe.
	s.SetzeWerkzeug(WerkzeugLupe)
	if s.Stil.Lupenform != document.LupeRechteck {
		t.Errorf("Form der Lupe %v", s.Stil.Lupenform)
	}
	s.SetzeWerkzeug(WerkzeugSpotlight)
	if s.Stil.Lupenform != document.LupeEllipse {
		t.Errorf("Form des Spotlights %v", s.Stil.Lupenform)
	}
	if _, ok := objektStandOhneSchatten(k); ok {
		t.Error("Spotlight als Schnellstil")
	}
	if _, ok := werkzeugArt(WerkzeugSpotlight); ok {
		t.Error("Spotlight mit Schnellstil-Art")
	}
	if werkzeugAbschnitt(WerkzeugSpotlight) != settings.ArtSpotlight {
		t.Error("Abschnitt in tools.ini")
	}
}

func TestSpotlightTreffer(t *testing.T) {
	r := document.R(document.Pt(100, 100), document.Pt(200, 160))
	k := document.Kasten{Bereich: r, Aussen: true, Fuellung: SpotlightDunkel}
	ell := k
	ell.Form = document.FormEllipse
	for _, fall := range []struct {
		p       document.Punkt
		k, ellT bool
	}{
		{document.Pt(150, 130), true, true},  // Mitte
		{document.Pt(102, 102), true, false}, // Ecke: im Rechteck, außerhalb des Ovals
		{document.Pt(201, 130), true, true},  // am Rand mit Toleranz
		{document.Pt(20, 20), false, false},  // dunkle Fläche
		{document.Pt(250, 130), false, false},
	} {
		if g := trifft(k, fall.p, 2); g != fall.k {
			t.Errorf("Rechteck %v: %v, Soll %v", fall.p, g, fall.k)
		}
		if g := trifft(ell, fall.p, 2); g != fall.ellT {
			t.Errorf("Ellipse %v: %v, Soll %v", fall.p, g, fall.ellT)
		}
	}
}

// tools.ini: [spotlight] trägt Farben, Breite, Strichart, Form und Schatten und kommt im Rundlauf an.
func TestSpotlightWerkzeugStil(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugSpotlight)
	s.SetzeLupenform(document.LupeEllipse)
	s.SetzeWerkzeug(WerkzeugPfeil)
	var gefunden *settings.WerkzeugStil
	liste := s.WerkzeugStile()
	for i := range liste {
		if liste[i].Art == settings.ArtSpotlight {
			gefunden = &liste[i]
		}
	}
	if gefunden == nil || gefunden.Lupenform != document.LupeEllipse || gefunden.Fuellung != SpotlightDunkel {
		t.Fatalf("Stil des Spotlights %+v", gefunden)
	}
	s2, _, _ := sitzung(t)
	s2.SetzeWerkzeugStile(liste)
	s2.SetzeWerkzeug(WerkzeugSpotlight)
	if s2.Stil.Lupenform != document.LupeEllipse || s2.Stil.Fuellung != SpotlightDunkel {
		t.Errorf("nach dem Übernehmen %+v", s2.Stil)
	}
}

// Auch ohne Abdunkeln (Füllung „Keine“) trifft ein Klick in den hellen Bereich das Spotlight, nicht nur sein Rand.
func TestSpotlightTrefferOhneFuellung(t *testing.T) {
	k := document.Kasten{Bereich: document.R(document.Pt(100, 100), document.Pt(200, 160)), Aussen: true}
	if !trifft(k, document.Pt(150, 130), 2) {
		t.Error("Mitte ohne Füllung nicht getroffen")
	}
	if trifft(k, document.Pt(20, 20), 2) {
		t.Error("außen getroffen")
	}
}

// ADR-0053 Nachtrag 1: Ein Spotlight bekommt keinen Schatten aus dem Stil, die Leiste zeigt keinen Abschnitt „Shadow“,
// und ein Griff macht es nicht flach (F-1103 bis F-1105, F-1109).
func TestSpotlightOhneSchattenUndFlach(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugSpotlight)
	s.Stil.Schatten.An = true
	if i := s.Seitenleiste(); !i.OhneSchatten {
		t.Error("Leiste mit Schatten beim Werkzeug Spotlight")
	}
	zieh(s, f(60, 20), f(140, 80))
	k := letztes(t, s).(document.Kasten)
	if k.Ebene.Schatten.An {
		t.Error("Spotlight mit Schatten aus dem Stil")
	}
	if i := s.Seitenleiste(); !i.OhneSchatten {
		t.Error("Leiste mit Schatten beim gewählten Spotlight")
	}
	if g := ZieheGriff(k, GriffO, k.Bereich.Min); g.(document.Kasten).Bereich.Breite() != 1 {
		t.Errorf("Griff macht das Spotlight flach: %+v", g)
	}
	s.SetzeWerkzeug(WerkzeugKasten)
	if i := s.Seitenleiste(); i.OhneSchatten {
		t.Error("Kasten ohne Schatten-Abschnitt")
	}
}
