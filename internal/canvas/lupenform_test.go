// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// ADR-0050 Punkt 9: Die Form gilt für folgende Lupen, ändert eine gewählte Lupe als einen Rückgängig-Schritt, mehrere
// gewählte in einem, und das Werkzeug merkt sie (auch über tools.ini). Schnellstile lassen sie stehen.
func TestLupenformWerkzeugUndAuswahl(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugLupe)
	if s.Seitenleiste().Lupenform { // seltene Einstellung der Lupe (ADR-0031 Nachtrag 18)
		t.Fatal("Form ohne „More options“")
	}
	s.SchalteMehrOptionen()
	if !s.Seitenleiste().Lupenform || s.Lupenform() != document.LupeRechteck {
		t.Fatalf("Leiste %+v, Form %v", s.Seitenleiste(), s.Lupenform())
	}
	vor := s.D.Stand()
	if s.SetzeLupenform(document.LupeEllipse) || s.D.Stand() != vor {
		t.Error("ohne Auswahl ein Rückgängig-Schritt")
	}
	if s.SetzeLupenform(document.Lupenform(9)) || s.Lupenform() != document.LupeEllipse {
		t.Error("ungültige Form angenommen")
	}
	zieh(s, f(20, 20), f(60, 50))
	l := letztes(t, s).(document.Lupe)
	if l.Form != document.LupeEllipse {
		t.Fatalf("neue Lupe mit Form %v", l.Form)
	}
	// Andere Werkzeuge zeigen keine Form; der Stil der Lupe bleibt beim Wechsel.
	s.SetzeWerkzeug(WerkzeugKasten)
	if s.Seitenleiste().Lupenform {
		t.Error("Kasten zeigt die Lupenform")
	}
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.Auswahl = l.ID
	if !s.Seitenleiste().Lupenform || s.Lupenform() != document.LupeEllipse {
		t.Errorf("gewählte Lupe: Leiste %v, Form %v", s.Seitenleiste().Lupenform, s.Lupenform())
	}
	vor = s.D.Stand()
	if !s.SetzeLupenform(document.LupeAbgerundet) || s.D.Stand() == vor {
		t.Fatal("gewählte Lupe nicht geändert")
	}
	if s.SetzeLupenform(document.LupeAbgerundet) {
		t.Error("dieselbe Form ist ein Schritt")
	}
	if g, _ := s.D.Objekt(l.ID); g.(document.Lupe).Form != document.LupeAbgerundet {
		t.Errorf("Form %v", g.(document.Lupe).Form)
	}
	s.Rueckgaengig()
	if s.Lupenform() != document.LupeEllipse {
		t.Errorf("nach Rückgängig %v", s.Lupenform())
	}
	// Ein Schnellstil lässt die Form stehen.
	if !s.WendeSchnellstilAn(Schnellstil{Art: SchnellLupe, Farbe: Beschriftungsfarben[1], Breite: 12}) {
		t.Fatal("Schnellstil nicht angewandt")
	}
	if g, _ := s.D.Objekt(l.ID); g.(document.Lupe).Form != document.LupeEllipse {
		t.Errorf("Schnellstil änderte die Form: %v", g.(document.Lupe).Form)
	}
	// Das Werkzeug merkt die Form der zuletzt geänderten Lupe und legt sie in tools.ini ab.
	if !s.SetzeLupenform(document.LupeAbgerundet) {
		t.Fatal("zweite Änderung")
	}
	var gefunden bool
	for _, w := range s.WerkzeugStile() {
		if w.Art == settings.ArtLupe {
			gefunden = true
			if w.Lupenform != document.LupeAbgerundet {
				t.Errorf("tools.ini: Form %v", w.Lupenform)
			}
		}
	}
	if !gefunden {
		t.Fatal("kein Stil der Lupe")
	}
	// Eine neue Sitzung übernimmt die Form aus der Liste.
	n, _, _ := sitzung(t)
	n.SetzeWerkzeugStile([]settings.WerkzeugStil{{Stil: settings.Stil{Art: settings.ArtLupe}, Lupenform: document.LupeEllipse,
		Gesetzt: map[string]bool{"shape": true}}})
	n.SetzeWerkzeug(WerkzeugLupe)
	if n.Lupenform() != document.LupeEllipse {
		t.Errorf("aus tools.ini: %v", n.Lupenform())
	}
}

// Mehrere gewählte: ein Schritt für alle Lupen, andere Objekte bleiben; gemischte Formen meldet Gemischt.
func TestLupenformMehrere(t *testing.T) {
	s, kid, _ := sitzung(t)
	ko, _ := s.D.Objekt(kid)
	k := ko.(document.Kasten)
	s.SetzeWerkzeug(WerkzeugLupe)
	zieh(s, f(60, 60), f(75, 70))
	a := letztes(t, s).(document.Lupe)
	zieh(s, f(60, 80), f(75, 90))
	b := letztes(t, s).(document.Lupe)
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.Auswahl = b.ID
	if !s.SetzeLupenform(document.LupeEllipse) {
		t.Fatal("b nicht geändert")
	}
	bo, _ := s.D.Objekt(b.ID)
	b = bo.(document.Lupe)
	if !s.WaehleAlle() {
		t.Fatal("nichts gewählt")
	}
	s.SchalteMehrOptionen() // ADR-0031 Nachtrag 18
	if !s.Seitenleiste().Lupenform {
		t.Error("Leiste ohne Lupenform bei mehreren mit Lupe")
	}
	if a.Form == b.Form || !s.Gemischt(EigLupenform) {
		t.Errorf("Formen %v/%v nicht gemischt", a.Form, b.Form)
	}
	vor := s.D.Stand()
	if !s.SetzeLupenform(document.LupeAbgerundet) {
		t.Fatal("mehrere nicht geändert")
	}
	for _, id := range []int{a.ID, b.ID} {
		if g, _ := s.D.Objekt(id); g.(document.Lupe).Form != document.LupeAbgerundet {
			t.Errorf("Lupe %d: %v", id, g.(document.Lupe).Form)
		}
	}
	if g, _ := s.D.Objekt(k.ID); g != document.Objekt(k) {
		t.Errorf("Kasten geändert: %+v", g)
	}
	if s.Gemischt(EigLupenform) {
		t.Error("nach dem Setzen noch gemischt")
	}
	s.Rueckgaengig()
	if s.D.Stand() != vor {
		t.Error("nicht ein Schritt")
	}
}

// shape gilt nur für die Lupe: ein Eintrag eines anderen Werkzeugs gibt seine Form nicht weiter (Kritik #322 K-4).
func TestLupenformNurBeiDerLupe(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeugStile([]settings.WerkzeugStil{{Stil: settings.Stil{Art: settings.ArtPfeil}, Lupenform: document.LupeEllipse}})
	for _, w := range s.WerkzeugStile() {
		if w.Art == settings.ArtPfeil && w.Lupenform != document.LupeRechteck {
			t.Errorf("Pfeil trägt die Form %v", w.Lupenform)
		}
	}
}
