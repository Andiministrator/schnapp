// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Tests aus der Kritik zu Karte #219 (B-1, B-2, B-5). Dass Hex und Deckkraft in niedrigen Fenstern unter die
// Fußzeile laufen, bleibt offen (Bericht b219, Finding-Vorschlag): Die Einklapp-Logik kann nur die Ebenen einklappen.

import (
	"image"
	"testing"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/canvas"
)

// TestTonReglerAufKeinerFuellung: Der Farbton-Regler macht eine ganz durchsichtige Füllung („keine“, {0,0,0,0}) zu
// einem sichtbaren Farbton, nicht zu deckendem Schwarz (Kritik B-1).
func TestTonReglerAufKeinerFuellung(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800)) // Schild {0,0,0,0}, Feld Füllung aktiv
	fw := &l.e.seite.fw
	l.ziehe(lageIn(fw.ton, 0.3, 0.5), lageIn(fw.ton, 0.6, 0.5))
	c := l.text().Hintergrund
	if c.A != 255 || (c.R == 0 && c.G == 0 && c.B == 0) {
		t.Errorf("Farbton-Regler auf „keine“: %v, erwartet ein deckender Farbton", c)
	}
}

// TestEnterAmTauschKnopf: Enter am Knopf ⇄ tauscht Schrift und Schild in einem Schritt, statt eine Texteingabe zu
// beginnen.
func TestEnterAmTauschKnopf(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.s.SetzeFarbe(canvas.Beschriftungsfarben[1])
	alt, vor := l.text(), l.e.s.D.Stand()
	l.fokusiere(&l.e.seite.fk.tausch) // ⇄ im Kopf der Farbe (ADR-0031 Nachtrag 17)
	l.taste(key.NameReturn, 0)
	if l.e.s.TextLaeuft() {
		t.Fatal("Enter am Knopf ⇄ begann eine Texteingabe")
	}
	if tx := l.text(); tx.Farbe != alt.Hintergrund || tx.Hintergrund != alt.Farbe || schritteSeit(l, vor) != 1 {
		t.Errorf("Enter am Knopf ⇄: Schrift %v, Schild %v", tx.Farbe, tx.Hintergrund)
	}
}

// TestFarbwaehlerHoehe bindet farbwaehlerHoeheDp an die gezeichnete Höhe des aufgeklappten Farbwählers, von der
// Zeile der Pipette bis unter Hex und Deckkraft (Kritik B-5): Die Schwelle für das Einklappen der Ebenen rechnet damit.
func TestFarbwaehlerHoehe(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 900)) // PxPerDp 1
	se := &l.e.seite
	if !se.farbeGezeigt {
		t.Fatal("Farbwähler nicht gezeichnet")
	}
	h := se.fw.hex.rahmen.Max.Y - se.fw.pipRahmen.Min.Y
	if d := se.fw.deckkraft.rahmen.Max.Y - se.fw.pipRahmen.Min.Y; d > h {
		h = d
	}
	if h != farbwaehlerHoeheDp {
		t.Errorf("Farbwähler %d dp hoch, farbwaehlerHoeheDp = %d", h, farbwaehlerHoeheDp)
	}
	// Zeile „Palette“, Farben und „Erweitert“ darunter (ADR-0021 Nachträge 24 Punkt 7 und 29), zu und offen.
	breite := se.fw.pipRahmen.Max.X - se.fw.flaeche.Min.X // die Pipette steht am rechten Rand
	unten := se.ff.erwUnten                               // bis unter den Bereich „Erweitert“ (ADR-0021 Nachtrag 29 Punkt 5)
	if ff := unten - h - se.fw.pipRahmen.Min.Y; ff != l.e.farbfelderHoehe(l.gtx(), breite) {
		t.Errorf("Farbfelder %d dp hoch, farbfelderHoehe = %d", ff, l.e.farbfelderHoehe(l.gtx(), breite))
	}
	se.ff.datei.Erweitert = true
	l.setle()
	if ff := se.ff.erwUnten - h - se.fw.pipRahmen.Min.Y; ff != l.e.farbfelderHoehe(l.gtx(), breite) {
		t.Errorf("mit „Erweitert“: %d dp hoch, farbfelderHoehe = %d", ff, l.e.farbfelderHoehe(l.gtx(), breite))
	}
}
