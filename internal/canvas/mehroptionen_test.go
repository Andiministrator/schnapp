// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0031 Nachtrag 18, Karte #371: Das Kästchen „More options“ blendet die seltenen Einstellungen je Werkzeug ein;
// aus ist die Voreinstellung, der Zustand gehört dem Werkzeug (bei einer Auswahl dem des Objekts) und geht über
// tools.ini in die nächste Sitzung.
func TestMehrOptionenJeWerkzeug(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugPfeil)
	i := s.Seitenleiste()
	if !i.MehrOptionen || i.Mehr || i.Strichart || i.KopfAnfang || !i.Pfeilform || !i.Strich {
		t.Fatalf("Pfeil aus: %+v", i)
	}
	s.SchalteMehrOptionen()
	if i = s.Seitenleiste(); !i.Mehr || !i.Strichart || !i.KopfAnfang {
		t.Fatalf("Pfeil an: %+v", i)
	}
	// Je Werkzeug: der Kasten bleibt aus, der Pfeil an.
	s.SetzeWerkzeug(WerkzeugKasten)
	if i = s.Seitenleiste(); !i.MehrOptionen || i.Mehr || i.Strichart {
		t.Errorf("Kasten: %+v", i)
	}
	s.SetzeWerkzeug(WerkzeugPfeil)
	if !s.Seitenleiste().Mehr {
		t.Error("Pfeil vergaß „More options“")
	}
	// Text: Unterstrichen/Durchgestrichen/Ausrichtung selten.
	s.SetzeWerkzeug(WerkzeugText)
	if i = s.Seitenleiste(); !i.MehrOptionen || i.TextSelten || !i.Text {
		t.Errorf("Text: %+v", i)
	}
	// Lupe: Form selten; Spotlight: Form bleibt (sie ist die Sache selbst).
	s.SetzeWerkzeug(WerkzeugLupe)
	if i = s.Seitenleiste(); i.Lupenform || i.Strichart {
		t.Errorf("Lupe: %+v", i)
	}
	s.SetzeWerkzeug(WerkzeugSpotlight)
	if i = s.Seitenleiste(); !i.Lupenform || i.Strichart || !i.MehrOptionen {
		t.Errorf("Spotlight: %+v", i)
	}
	// Ohne seltene Einstellungen kein Kästchen, Schalten tut nichts.
	s.SetzeWerkzeug(WerkzeugNummer)
	s.SchalteMehrOptionen()
	if i = s.Seitenleiste(); i.MehrOptionen || i.Mehr || s.stilVon(WerkzeugNummer).MehrOptionen {
		t.Errorf("Nummer: %+v", i)
	}

	// Gemerkt über tools.ini.
	stile := s.WerkzeugStile()
	t2, _, _ := sitzung(t)
	t2.SetzeWerkzeugStile(stile)
	t2.SetzeWerkzeug(WerkzeugPfeil)
	if !t2.Seitenleiste().Mehr {
		t.Error("„More options“ des Pfeils nicht übernommen")
	}
	t2.SetzeWerkzeug(WerkzeugKasten)
	if t2.Seitenleiste().Mehr {
		t.Error("„More options“ des Kastens übernommen")
	}
}

// Bei einer Auswahl gilt der Zustand des Werkzeugs des Objekts; Schalten merkt ihn dort, nicht im aktiven Werkzeug.
// „Fixed width“ eines gewählten Texts ist selten.
func TestMehrOptionenBeiAuswahl(t *testing.T) {
	s, _, _ := sitzung(t)
	id, err := s.D.Hinzufuegen(document.Text{Ort: document.Pt(60, 60), Inhalt: "eins", Schriftgrad: 12,
		Farbe: color.NRGBA{A: 255}})
	if err != nil {
		t.Fatal(err)
	}
	_ = s.D.VergissVerlauf()
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(id)
	if i := s.Seitenleiste(); !i.MehrOptionen || i.Mehr || i.FesteBreite || i.TextSelten {
		t.Fatalf("gewählter Text aus: %+v", i)
	}
	s.SchalteMehrOptionen()
	if i := s.Seitenleiste(); !i.Mehr || !i.FesteBreite || !i.TextSelten {
		t.Fatalf("gewählter Text an: %+v", i)
	}
	if !s.stilVon(WerkzeugText).MehrOptionen || s.stilVon(WerkzeugAuswahl).MehrOptionen {
		t.Error("Zustand nicht im Werkzeug Text gemerkt")
	}
	if s.D.KannRueckgaengig() {
		t.Error("Schalten ist ein Rückgängig-Schritt")
	}
}
