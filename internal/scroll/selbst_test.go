// SPDX-License-Identifier: GPL-3.0-or-later

package scroll

import (
	"context"
	"errors"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/stitch"
)

// selbstWelt: Der Nutzer rollt selbst; vor der Aufnahme n steht der Ausschnitt bei lage(n) (geklemmt an die Seite).
func selbstWelt(seitenHoehe int, lage func(n int) int) (*welt, Aufnehmer) {
	w := neueWelt(seitenHoehe, 0)
	auf := func(ctx context.Context) (image.Image, error) {
		if w.aufFehler != nil {
			return nil, w.aufFehler
		}
		w.aufnahmen++
		w.off = min(max(0, lage(w.aufnahmen)), seitenHoehe-fenster)
		return w.ausschnitt(), nil
	}
	return w, auf
}

func (w *welt) selbstTakt() Takt {
	t := w.takt()
	t.SelbstAbstand, t.SelbstRuhe, t.SelbstStart = 250*time.Millisecond, 2*time.Second, 10*time.Second
	return t
}

// Gleichmäßig gerollt bis ans Seitenende, dann still: lückenloses Ergebnis, Ende nach der Ruhe (acht Aufnahmen à
// 250 ms ohne neue Zeilen).
func TestSelbstBisStillstand(t *testing.T) {
	w, auf := selbstWelt(1000, func(n int) int { return 60 * n })
	start := w.jetzt
	e := LaufeSelbst(context.Background(), w.ausschnitt(), auf, w, w.selbstTakt())
	if e.Ende != Stillstand || e.Fehler != nil {
		t.Fatalf("Ende %v, %v", e.Ende, e.Fehler)
	}
	wieSeite(t, e.Bild, w, 1000)
	if e.Schritte != 14 { // 60 px je Aufnahme bis 800: 13 volle Schritte und der Rest von 20 px
		t.Errorf("%d Schritte", e.Schritte)
	}
	// Ende frühestens 2 s nach dem letzten Schritt (Aufnahme 14 bei 3,5 s), spätestens eine Aufnahme danach.
	if d := w.jetzt.Sub(start); d < 5500*time.Millisecond || d > 5750*time.Millisecond {
		t.Errorf("Ende nach %v", d)
	}
	if last := w.hoehen[len(w.hoehen)-1]; last != 1000 {
		t.Errorf("Plakette %v", w.hoehen)
	}
}

// Zu schnell gerollt (weiter als die Bildhöhe zwischen zwei Aufnahmen): Das Bisherige bleibt, der Lauf wartet die
// Ruhe ab und endet mit KeineUeberlappung.
func TestSelbstZuSchnell(t *testing.T) {
	w, auf := selbstWelt(2000, func(n int) int {
		if n == 1 {
			return 50
		}
		return 600
	})
	e := LaufeSelbst(context.Background(), w.ausschnitt(), auf, w, w.selbstTakt())
	if e.Ende != KeineUeberlappung || e.Schritte != 1 {
		t.Fatalf("Ende %v nach %d Schritten", e.Ende, e.Schritte)
	}
	wieSeite(t, e.Bild, w, 250)
}

// Zu weit gerollt, dann zurück: Ein späteres Bild passt wieder, der Lauf geht weiter.
func TestSelbstZurueck(t *testing.T) {
	lagen := []int{0, 100, 500, 500, 150, 250, 350}
	w, auf := selbstWelt(2000, func(n int) int { return lagen[min(n, len(lagen)-1)] })
	e := LaufeSelbst(context.Background(), w.ausschnitt(), auf, w, w.selbstTakt())
	if e.Ende != Stillstand || e.Schritte != 4 {
		t.Fatalf("Ende %v nach %d Schritten", e.Ende, e.Schritte)
	}
	wieSeite(t, e.Bild, w, 550)
}

// Die Plakette beendet; Kontext beendet; ein Aufnahmefehler beendet mit dem Bisherigen.
func TestSelbstBeenden(t *testing.T) {
	w, auf := selbstWelt(2000, func(n int) int { return 40 * n })
	w.beendetNach = 3
	if e := LaufeSelbst(context.Background(), w.ausschnitt(), auf, w, w.selbstTakt()); e.Ende != Beendet || e.Schritte != 3 {
		t.Errorf("Plakette: Ende %v nach %d Schritten", e.Ende, e.Schritte)
	}
	ctx, ab := context.WithCancel(context.Background())
	ab()
	w, auf = selbstWelt(2000, func(n int) int { return 40 * n })
	if e := LaufeSelbst(ctx, w.ausschnitt(), auf, w, w.selbstTakt()); e.Ende != Beendet || e.Bild.Rect.Dy() != fenster {
		t.Errorf("Kontext: Ende %v, Höhe %d", e.Ende, e.Bild.Rect.Dy())
	}
	w, auf = selbstWelt(2000, func(n int) int { return 40 * n })
	w.aufFehler = errors.New("kaputt")
	if e := LaufeSelbst(context.Background(), w.ausschnitt(), auf, w, w.selbstTakt()); e.Ende != AufnahmeGescheitert || e.Fehler == nil {
		t.Errorf("Aufnahmefehler: Ende %v, %v", e.Ende, e.Fehler)
	}
}

// Die Höhe begrenzt: GrenzeErreicht mit dem Bisherigen.
func TestSelbstGrenze(t *testing.T) {
	w, auf := selbstWelt(2000, func(n int) int { return 50 * n })
	tk := w.selbstTakt()
	tk.Grenzen = stitch.Grenzen{Hoehe: 400}
	e := LaufeSelbst(context.Background(), w.ausschnitt(), auf, w, tk)
	if e.Ende != GrenzeErreicht || e.Bild.Rect.Dy() != 400 {
		t.Fatalf("Ende %v, Höhe %d", e.Ende, e.Bild.Rect.Dy())
	}
}

// Rollt der Nutzer gar nicht, endet der Lauf erst nach der Startfrist (zehn Sekunden), mit dem ersten Bild.
func TestSelbstStartfrist(t *testing.T) {
	w, auf := selbstWelt(2000, func(int) int { return 0 })
	start := w.jetzt
	e := LaufeSelbst(context.Background(), w.ausschnitt(), auf, w, w.selbstTakt())
	if e.Ende != Stillstand || e.Schritte != 0 || e.Bild.Rect.Dy() != fenster {
		t.Fatalf("Ende %v, %d Schritte, Höhe %d", e.Ende, e.Schritte, e.Bild.Rect.Dy())
	}
	if d := w.jetzt.Sub(start); d < 10*time.Second || d > 10250*time.Millisecond {
		t.Errorf("Ende nach %v", d)
	}
}

// Kritik K-2: Zu weit gerollt und genau zurück auf das zuletzt angehängte Bild ist kein Verlust mehr — Ende Stillstand.
func TestSelbstZurueckAufDenAnker(t *testing.T) {
	lagen := []int{0, 100, 600, 100}
	w, auf := selbstWelt(2000, func(n int) int { return lagen[min(n, len(lagen)-1)] })
	if e := LaufeSelbst(context.Background(), w.ausschnitt(), auf, w, w.selbstTakt()); e.Ende != Stillstand || e.Schritte != 1 {
		t.Fatalf("Ende %v nach %d Schritten", e.Ende, e.Schritte)
	}
}

// Kritik K-2: Nach einem Verlust beginnt die Ruhe neu — wer erst 2,25 s nach dem letzten Schritt zurückrollt (1,75 s
// nach dem Verlust), verliert nichts; ohne den Neubeginn endete der Lauf nach 2 s.
func TestSelbstFristNachVerlust(t *testing.T) {
	// Aufnahmen alle 250 ms: 1 bei 50, 2 bei 100 (letzter Schritt, 0,5 s), ab 3 (0,75 s) zu weit (600), ab 11
	// (2,75 s) zurück und weiter.
	w, auf := selbstWelt(2000, func(n int) int {
		switch {
		case n <= 2:
			return 50 * n
		case n <= 10:
			return 600
		}
		return 100 + 40*(n-10)
	})
	e := LaufeSelbst(context.Background(), w.ausschnitt(), auf, w, w.selbstTakt())
	if e.Ende != Stillstand || e.Bild.Rect.Dy() != 2000 {
		t.Fatalf("Ende %v, Höhe %d", e.Ende, e.Bild.Rect.Dy())
	}
}

// Kritik K-5: Passt vor dem ersten Schritt kein Bild zum ersten (etwas Vorübergehendes lag über dem Bereich), wird
// neu geankert; das Ergebnis beginnt beim neuen Anker und enthält nichts vom ersten Bild.
func TestSelbstNeuAnkernVorDemErstenSchritt(t *testing.T) {
	w, auf := selbstWelt(2000, func(n int) int { return 40 * (n - 1) })
	erstes := image.NewRGBA(image.Rect(0, 0, breite, fenster)) // schwarz: ein Dialog über dem ganzen Bereich
	e := LaufeSelbst(context.Background(), erstes, auf, w, w.selbstTakt())
	if e.Ende != Stillstand || e.Bild.Rect.Dy() != 2000 {
		t.Fatalf("Ende %v, Höhe %d", e.Ende, e.Bild.Rect.Dy())
	}
	wieSeite(t, e.Bild, w, 2000)
}

// Ändert sich nur ein Pixel (Textmarke, Hover), kommen keine neuen Zeilen: Der Lauf endet nach der Ruhe, statt sich
// am Leben zu halten.
func TestSelbstBlinkendesPixelHaeltNichtAmLeben(t *testing.T) {
	w, auf0 := selbstWelt(1000, func(n int) int { return min(60*n, 300) })
	n := 0
	auf := func(ctx context.Context) (image.Image, error) {
		b, err := auf0(ctx)
		if err != nil {
			return nil, err
		}
		c := rgba(b)
		n++
		if n%2 == 0 {
			c.SetRGBA(3, 3, color.RGBA{1, 2, 3, 255})
		}
		return c, nil
	}
	start := w.jetzt
	e := LaufeSelbst(context.Background(), w.ausschnitt(), auf, w, w.selbstTakt())
	if e.Ende != Stillstand || w.jetzt.Sub(start) > 10*time.Second {
		t.Fatalf("Ende %v nach %v", e.Ende, w.jetzt.Sub(start))
	}
}

// Die Plakette zeigt von Anfang an die Höhe des ersten Bilds; ein Bild anderer Größe ist ein Aufnahmefehler; ein
// Aufnahmefehler bei abgelaufenem Kontext heißt Beendet.
func TestSelbstRaender(t *testing.T) {
	w, auf := selbstWelt(1000, func(n int) int { return 60 * n })
	w.beendetNach = 1
	LaufeSelbst(context.Background(), w.ausschnitt(), auf, w, w.selbstTakt())
	if len(w.hoehen) == 0 || w.hoehen[0] != fenster {
		t.Errorf("Plakette %v", w.hoehen)
	}
	w, _ = selbstWelt(1000, nil)
	klein := func(context.Context) (image.Image, error) { return image.NewRGBA(image.Rect(0, 0, breite, 10)), nil }
	if e := LaufeSelbst(context.Background(), w.ausschnitt(), klein, w, w.selbstTakt()); e.Ende != AufnahmeGescheitert ||
		!errors.Is(e.Fehler, stitch.ErrGroesse) {
		t.Errorf("andere Größe: Ende %v, %v", e.Ende, e.Fehler)
	}
	ctx, ab := context.WithCancel(context.Background())
	w, _ = selbstWelt(1000, nil)
	kaputt := func(context.Context) (image.Image, error) { ab(); return nil, errors.New("kaputt") }
	if e := LaufeSelbst(ctx, w.ausschnitt(), kaputt, w, w.selbstTakt()); e.Ende != Beendet || e.Fehler != nil {
		t.Errorf("Kontext ab: Ende %v, %v", e.Ende, e.Fehler)
	}
}
