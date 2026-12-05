// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"testing"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// mehrOptionenAn schaltet „More options“ für alle Werkzeuge an (Tests der seltenen Zeilen); die übrigen Werte der
// Stile bleiben bei der Voreinstellung.
func mehrOptionenAn(s *canvas.Sitzung) {
	var l []settings.WerkzeugStil
	for _, art := range []string{settings.ArtPfeil, settings.ArtKasten, settings.ArtText, settings.ArtLupe,
		settings.ArtEllipse, settings.ArtTextmarker, settings.ArtFreihand, settings.ArtSpotlight} {
		l = append(l, settings.WerkzeugStil{Stil: settings.Stil{Art: art}, MehrOptionen: true,
			Gesetzt: map[string]bool{"more_options": true}})
	}
	s.SetzeWerkzeugStile(l)
}

// ADR-0031 Nachtrag 18, Karte #371: Am Ende des Werkzeug-Abschnitts steht „More options“; aus zeigt die Leiste die
// seltenen Zeilen nicht, ein Klick blendet sie ein, je Werkzeug gemerkt. Werkzeuge ohne seltene Einstellungen haben
// kein Kästchen.
func TestMehrOptionenKaestchen(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 1000))
	l.e.s.Auswahl = 0
	l.e.s.SetzeWerkzeug(canvas.WerkzeugPfeil)
	l.setle()
	if l.e.mehr.rahmen.Empty() || !l.e.strichart.rahm.Empty() || !l.e.pfeilform.rahm[0].Empty() ||
		l.e.pfeilform.rahm[1].Empty() {
		t.Fatalf("Pfeil aus: Kästchen %v, Strichart %v, Anfang %v, Ende %v", l.e.mehr.rahmen, l.e.strichart.rahm,
			l.e.pfeilform.rahm[0], l.e.pfeilform.rahm[1])
	}
	vor := l.e.mehr.rahmen
	l.klick(mittenPunkt(l.e.mehr.rahmen))
	if l.e.strichart.rahm.Empty() || l.e.pfeilform.rahm[0].Empty() || !l.e.s.Seitenleiste().Mehr {
		t.Fatalf("Pfeil an: Strichart %v, Anfang %v", l.e.strichart.rahm, l.e.pfeilform.rahm[0])
	}
	if l.e.mehr.rahmen.Min.Y <= vor.Min.Y {
		t.Errorf("Kästchen nicht unter den seltenen Zeilen: %v vor %v", l.e.mehr.rahmen, vor)
	}
	// Text: Unterstrichen und Durchgestrichen immer (Karte #447, ADR-0031 Nachtrag 23), Ausrichtung erst mit dem
	// Kästchen.
	l.e.s.SetzeWerkzeug(canvas.WerkzeugText)
	l.setle()
	sw := &l.e.seite.sw
	if sw.stilRahmen[3].Empty() || !sw.ausrRahmen[0].Empty() {
		t.Fatalf("Text aus: Stil %v, Ausrichtung %v", sw.stilRahmen, sw.ausrRahmen)
	}
	l.klick(mittenPunkt(l.e.mehr.rahmen))
	if sw.stilRahmen[3].Empty() || sw.ausrRahmen[2].Empty() {
		t.Fatalf("Text an: Stil %v, Ausrichtung %v", sw.stilRahmen, sw.ausrRahmen)
	}
	// Zurück zum Pfeil: sein Zustand bleibt.
	l.e.s.SetzeWerkzeug(canvas.WerkzeugPfeil)
	l.setle()
	if l.e.strichart.rahm.Empty() {
		t.Error("Pfeil vergaß „More options“")
	}
	// Nummer: kein Kästchen.
	l.e.s.SetzeWerkzeug(canvas.WerkzeugNummer)
	l.setle()
	if !l.e.mehr.rahmen.Empty() {
		t.Error("Kästchen bei der Schritt-Nummer")
	}
}
