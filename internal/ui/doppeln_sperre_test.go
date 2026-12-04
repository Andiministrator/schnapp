// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"testing"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/canvas"
)

// F-1464 (Verify #325c V-1, Nachfolger von F-1461): Die Sperre nach einem Ausschnitt schluckt nur die Wiederholungen
// des gehaltenen Strg+D, das ihn anlegte. Jedes andere Tastenereignis (Loslassen von D mit oder ohne Strg, Loslassen
// oder Drücken von Strg, eine andere Taste) und der Verlust des Fensterfokus heben sie auf; Maus, Menü und Leiste
// setzen sie nicht und werden nicht gesperrt; eine Zeitfrist gibt es nicht (ADR-0063 Nachtrag 7 Punkt 18).
func TestDoppelnSperreNurGehaltenesStrgD(t *testing.T) {
	// ausschnittPerTaste legt mit Strg+D einen Ausschnitt an und liefert den Lauf und die Zahl der Objekte davor.
	ausschnittPerTaste := func(t *testing.T) (*menueLauf, int) {
		t.Helper()
		l := bereichLauf(t, canvas.BereichRechteck)
		vor := len(l.e.s.D.Objekte())
		l.taste("D", key.ModShortcut)
		if len(l.e.s.D.Objekte()) != vor+1 || !l.e.ber.doppelnHaelt {
			t.Fatalf("kein Ausschnitt per Taste oder keine Sperre (%d Objekte)", len(l.e.s.D.Objekte()))
		}
		return l, vor
	}
	soll := func(t *testing.T, l *menueLauf, n int, wozu string) {
		t.Helper()
		if got := len(l.e.s.D.Objekte()); got != n {
			t.Fatalf("%s: %d Objekte, Soll %d", wozu, got, n)
		}
	}
	loslassen := func(l *menueLauf, n key.Name, m key.Modifiers) {
		l.r.Queue(key.Event{Name: n, Modifiers: m, State: key.Release})
		l.setle()
	}

	t.Run("gehalten ohne Frist", func(t *testing.T) {
		// Die Wiederholung kann beliebig spät einsetzen (Verzögerung über 1 s, Szenario C): Ohne anderes Ereignis
		// bleibt jedes Strg+D gesperrt.
		l, vor := ausschnittPerTaste(t)
		for range 20 {
			l.taste("D", key.ModShortcut)
		}
		soll(t, l, vor+1, "gehaltenes Strg+D")
	})
	t.Run("Strg zuerst losgelassen", func(t *testing.T) {
		// Szenario A: Strg los, dann D ohne Umschalter los; ein bewusstes Strg+D danach doppelt.
		l, vor := ausschnittPerTaste(t)
		loslassen(l, key.NameCtrl, 0)
		loslassen(l, "D", 0)
		l.taste("D", key.ModShortcut)
		soll(t, l, vor+2, "Strg+D nach dem Loslassen von Strg")
	})
	t.Run("D ohne Strg losgelassen", func(t *testing.T) {
		// Das Loslassen von D ohne Umschalter erreicht den Editor allein (Filter nur während der Sperre).
		l, vor := ausschnittPerTaste(t)
		loslassen(l, "D", 0)
		if l.e.ber.doppelnHaelt {
			t.Fatal("Loslassen von D ohne Strg hebt die Sperre nicht auf")
		}
		l.taste("D", key.ModShortcut)
		soll(t, l, vor+2, "Strg+D nach dem Loslassen von D")
	})
	t.Run("nur Strg losgelassen", func(t *testing.T) {
		// Gio beendet die Wiederholung von D schon beim Loslassen von Strg.
		l, vor := ausschnittPerTaste(t)
		loslassen(l, key.NameCtrl, key.ModShortcut)
		if l.e.ber.doppelnHaelt {
			t.Fatal("Loslassen von Strg hebt die Sperre nicht auf")
		}
		l.taste("D", key.ModShortcut)
		soll(t, l, vor+2, "Strg+D nach dem Loslassen von Strg")
	})
	t.Run("andere Taste", func(t *testing.T) {
		l, vor := ausschnittPerTaste(t)
		l.taste(key.NameAlt, key.ModShortcut|key.ModAlt)
		l.taste("D", key.ModShortcut)
		soll(t, l, vor+2, "Strg+D nach einer anderen Taste")
	})
	t.Run("Fensterfokus", func(t *testing.T) {
		l, vor := ausschnittPerTaste(t)
		l.e.fensterFokus(false)
		l.e.fensterFokus(true)
		l.taste("D", key.ModShortcut)
		soll(t, l, vor+2, "Strg+D nach Fokusverlust")
	})
	t.Run("Ausschnitt per Maus", func(t *testing.T) {
		// Szenario B: Leiste, Menü oder Kontextmenü setzen keine Sperre.
		l := bereichLauf(t, canvas.BereichRechteck)
		vor := len(l.e.s.D.Objekte())
		l.e.bereichAusschnitt()
		l.setle()
		soll(t, l, vor+1, "Ausschnitt per Maus")
		if l.e.ber.doppelnHaelt {
			t.Fatal("Ausschnitt ohne Taste setzt die Sperre")
		}
		l.taste("D", key.ModShortcut)
		soll(t, l, vor+2, "Strg+D nach Ausschnitt per Maus")
	})
	t.Run("Ausschnitt per Menü", func(t *testing.T) {
		l := bereichLauf(t, canvas.BereichRechteck)
		vor := len(l.e.s.D.Objekte())
		l.e.fuehreAus(l.gtx(), aktDoppeln, true)
		l.setle()
		soll(t, l, vor+1, "Ausschnitt per Menü")
		l.taste("D", key.ModShortcut)
		soll(t, l, vor+2, "Strg+D nach Ausschnitt per Menü")
	})
	t.Run("Menüeintrag Duplicate", func(t *testing.T) {
		// Szenario D: Der Menüeintrag ist kein Tastendruck und wird nie gesperrt, auch nicht während Strg+D gehalten ist.
		l, vor := ausschnittPerTaste(t)
		l.e.fuehreAus(l.gtx(), aktDoppeln, true)
		l.setle()
		soll(t, l, vor+2, "Menü Duplicate nach Ausschnitt per Taste")
	})
	t.Run("ohne Sperre kein Filter", func(t *testing.T) {
		// Ein einfaches D gehört dem Editor nur während der Sperre (sonst bliebe es unberührt).
		l := bereichLauf(t, canvas.BereichRechteck)
		if f := l.e.doppelnHaltenFilter(); f != nil {
			t.Fatalf("Filter ohne Sperre: %v", f)
		}
		l.taste("D", key.ModShortcut)
		if len(l.e.doppelnHaltenFilter()) == 0 {
			t.Fatal("kein Filter während der Sperre")
		}
	})
	t.Run("Doppeln ohne Ausschnitt", func(t *testing.T) {
		// Ein Strg+D, das nur doppelt (kein Bereich), sperrt nichts: Gehaltenes Strg+D doppelt wie immer weiter.
		l, vor := ausschnittPerTaste(t)
		loslassen(l, "D", key.ModShortcut)
		l.taste("D", key.ModShortcut)
		l.taste("D", key.ModShortcut)
		soll(t, l, vor+3, "Doppeln per Strg+D ohne Ausschnitt")
		if l.e.ber.doppelnHaelt {
			t.Fatal("Doppeln setzt die Sperre")
		}
	})
}
