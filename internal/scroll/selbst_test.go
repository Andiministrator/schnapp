// SPDX-License-Identifier: GPL-3.0-or-later

package scroll

import (
	"context"
	"errors"
	"image"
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
