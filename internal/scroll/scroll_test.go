// SPDX-License-Identifier: GPL-3.0-or-later

package scroll

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/stitch"
)

const (
	breite  = 64
	fenster = 200
)

// welt spielt Seite, Rollen, Aufnahme, Plakette und Uhr nach. Rollen setzt ein Ziel; jede Aufnahme bringt den
// sichtbaren Ausschnitt um höchstens sanft Pixel näher ans Ziel (sanftes Rollen, 0 = sofort).
type welt struct {
	seite       *image.RGBA
	off, ziel   int
	proRaste    int
	sanft       int
	stufen      []int
	aufnahmen   int
	hoehen      []int
	beendetNach int  // nach so vielen Aufnahmen meldet die Plakette „beendet“ (0 = nie)
	sofort      bool // die Plakette meldet von Anfang an „beendet“
	verzug      int  // so viele Aufnahmen nach dem Rollen zeigen noch das alte Bild
	warten      int
	rollFehler  error
	aufFehler   error
	jetzt       time.Time
	hover       [2]int // Zeilen [von, bis) des Ausschnitts, über die ganze Breite hervorgehoben (Zeiger)
}

func neueWelt(seitenHoehe, proRaste int) *welt {
	s := image.NewRGBA(image.Rect(0, 0, breite, seitenHoehe))
	for y := 0; y < seitenHoehe; y++ {
		for x := 0; x < breite; x++ {
			s.SetRGBA(x, y, color.RGBA{uint8(y*7 + x), uint8(y >> 8), uint8(y), 255})
		}
	}
	return &welt{seite: s, proRaste: proRaste, jetzt: time.Unix(1000, 0)}
}

func (w *welt) ausschnitt() image.Image {
	a := w.seite.SubImage(image.Rect(0, w.off, breite, w.off+fenster))
	if w.hover[1] <= w.hover[0] {
		return a
	}
	b := image.NewRGBA(image.Rect(0, 0, breite, fenster))
	for y := 0; y < fenster; y++ {
		for x := 0; x < breite; x++ {
			c := w.seite.RGBAAt(x, w.off+y)
			if y >= w.hover[0] && y < w.hover[1] {
				c.B ^= 0x80
			}
			b.SetRGBA(x, y, c)
		}
	}
	return b
}

func (w *welt) Rolle(_ context.Context, stufen int) error {
	if w.rollFehler != nil {
		return w.rollFehler
	}
	w.stufen = append(w.stufen, stufen)
	w.ziel = min(w.ziel+stufen*w.proRaste, w.seite.Rect.Dy()-fenster)
	w.warten = w.verzug
	return nil
}

func (w *welt) nimm(context.Context) (image.Image, error) {
	if w.aufFehler != nil {
		return nil, w.aufFehler
	}
	w.aufnahmen++
	if w.warten > 0 {
		w.warten--
		return w.ausschnitt(), nil
	}
	if w.sanft == 0 {
		w.off = w.ziel
	} else {
		w.off = min(w.ziel, w.off+w.sanft)
	}
	return w.ausschnitt(), nil
}

func (w *welt) Hoehe(px int) { w.hoehen = append(w.hoehen, px) }
func (w *welt) Beendet() bool {
	return w.sofort || w.beendetNach > 0 && w.aufnahmen >= w.beendetNach
}
func (w *welt) Jetzt() time.Time        { return w.jetzt }
func (w *welt) Schlafe(d time.Duration) { w.jetzt = w.jetzt.Add(d) }

func (w *welt) takt() Takt {
	t := Voreinstellung(stitch.Grenzen{})
	t.Uhr = w
	return t
}

// wieSeite: das Ergebnis ist genau der Anfang der Seite bis bis.
func wieSeite(t *testing.T, got *image.RGBA, w *welt, bis int) {
	t.Helper()
	if got.Rect.Dy() != bis {
		t.Fatalf("Höhe %d, erwartet %d", got.Rect.Dy(), bis)
	}
	for y := 0; y < bis; y++ {
		if !bytes.Equal(got.Pix[y*got.Stride:y*got.Stride+breite*4], w.seite.Pix[y*w.seite.Stride:y*w.seite.Stride+breite*4]) {
			t.Fatalf("Zeile %d weicht ab", y)
		}
	}
}

// Bis zum Seitenende: lückenloses Ergebnis, Schrittweite eingeregelt auf 30–70 % der Höhe, Höhe auf der Plakette.
func TestBisZumSeitenende(t *testing.T) {
	w := neueWelt(2000, 12)
	e := Laufe(context.Background(), w.ausschnitt(), w.nimm, w, w, w.takt())
	if e.Ende != Seitenende || e.Fehler != nil {
		t.Fatalf("Ende %v, %v", e.Ende, e.Fehler)
	}
	wieSeite(t, e.Bild, w, 2000)
	if w.stufen[0] != 1 {
		t.Errorf("erster Schritt %d Rasten", w.stufen[0])
	}
	// Nach dem ersten Schritt (12 px) regelt der Takt auf die halbe Höhe (100 px = 8 Rasten), je Schritt höchstens
	// doppelt so viele Rasten: 1, 2, 4, 8, 8.
	if len(w.stufen) < 5 || w.stufen[1] != 2 || w.stufen[2] != 4 || w.stufen[3] != 8 || w.stufen[4] != 8 {
		t.Errorf("Rasten %v, erwartet 1, 2, 4, 8, 8, …", w.stufen)
	}
	if last := w.hoehen[len(w.hoehen)-1]; last != 2000 || w.hoehen[0] != fenster {
		t.Errorf("Plakette %v", w.hoehen)
	}
}

// Sanftes Rollen: Der Takt wartet, bis zwei Aufnahmen gleich sind, und hängt erst dann an.
func TestSanftesRollen(t *testing.T) {
	w := neueWelt(1200, 20)
	w.sanft = 15
	e := Laufe(context.Background(), w.ausschnitt(), w.nimm, w, w, w.takt())
	if e.Ende != Seitenende {
		t.Fatalf("Ende %v, %v", e.Ende, e.Fehler)
	}
	wieSeite(t, e.Bild, w, 1200)
}

// Steht das Bild nach dem Rollen nicht (Animation), gilt nach höchstens 1,5 s die letzte Aufnahme.
func TestHoechstensWarten(t *testing.T) {
	w := neueWelt(1200, 20)
	w.sanft = 1 // braucht 100 Aufnahmen für 100 px
	t0 := w.jetzt
	w.beendetNach = 30
	e := Laufe(context.Background(), w.ausschnitt(), w.nimm, w, w, w.takt())
	if d := w.jetzt.Sub(t0); d < 1500*time.Millisecond {
		t.Errorf("nur %v gewartet", d)
	}
	if e.Ende != Beendet {
		t.Errorf("Ende %v", e.Ende)
	}
}

// Der Nutzer beendet über die Plakette: das bisherige Ergebnis bleibt.
func TestNutzerBeendet(t *testing.T) {
	w := neueWelt(4000, 50)
	w.beendetNach = 6
	e := Laufe(context.Background(), w.ausschnitt(), w.nimm, w, w, w.takt())
	if e.Ende != Beendet || e.Bild.Rect.Dy() < fenster {
		t.Fatalf("Ende %v, Höhe %d", e.Ende, e.Bild.Rect.Dy())
	}
	wieSeite(t, e.Bild, w, e.Bild.Rect.Dy())
	// Abgelaufener Kontext (Esc, Signal) ebenso.
	w = neueWelt(4000, 50)
	ctx, ende := context.WithCancel(context.Background())
	ende()
	if e := Laufe(ctx, w.ausschnitt(), w.nimm, w, w, w.takt()); e.Ende != Beendet || e.Bild.Rect.Dy() != fenster {
		t.Fatalf("abgelaufen: %v, %d", e.Ende, e.Bild.Rect.Dy())
	}
}

// Grenzen: Höhe des Ergebnisses und Zahl der Schritte.
func TestGrenzen(t *testing.T) {
	w := neueWelt(4000, 50)
	tk := w.takt()
	tk.Grenzen = stitch.Grenzen{Hoehe: 900}
	e := Laufe(context.Background(), w.ausschnitt(), w.nimm, w, w, tk)
	if e.Ende != GrenzeErreicht || e.Bild.Rect.Dy() > 900 {
		t.Fatalf("Ende %v, Höhe %d", e.Ende, e.Bild.Rect.Dy())
	}
	wieSeite(t, e.Bild, w, e.Bild.Rect.Dy())
	w = neueWelt(4000, 50)
	tk = w.takt()
	tk.MaxSchritte = 3
	if e := Laufe(context.Background(), w.ausschnitt(), w.nimm, w, w, tk); e.Ende != GrenzeErreicht || e.Schritte != 3 {
		t.Fatalf("Schritte: %v, %d", e.Ende, e.Schritte)
	}
}

// Zu weit gerollt (eine Raste ist größer als das Fenster): Abbruch mit dem ersten Bild (Nachtrag 1 Punkt 6).
func TestKeineUeberlappung(t *testing.T) {
	w := neueWelt(4000, 250)
	e := Laufe(context.Background(), w.ausschnitt(), w.nimm, w, w, w.takt())
	if e.Ende != KeineUeberlappung || e.Bild.Rect.Dy() != fenster {
		t.Fatalf("Ende %v, Höhe %d", e.Ende, e.Bild.Rect.Dy())
	}
}

// Rollen oder Aufnahme scheitern (Sitzung zu, Nachtrag 1 Punkt 10): Ende mit Ursache und bisherigem Bild.
func TestFehlerBeendenMitBild(t *testing.T) {
	w := neueWelt(2000, 20)
	w.rollFehler = errors.New("sitzung zu")
	e := Laufe(context.Background(), w.ausschnitt(), w.nimm, w, w, w.takt())
	if e.Ende != RollenGescheitert || e.Fehler == nil || e.Bild.Rect.Dy() != fenster {
		t.Fatalf("Rollen: %v, %v", e.Ende, e.Fehler)
	}
	w = neueWelt(2000, 20)
	w.aufFehler = errors.New("kwin weg")
	e = Laufe(context.Background(), w.ausschnitt(), w.nimm, w, w, w.takt())
	if e.Ende != AufnahmeGescheitert || e.Fehler == nil || e.Bild.Rect.Dy() != fenster {
		t.Fatalf("Aufnahme: %v, %v", e.Ende, e.Fehler)
	}
}

func TestNaechsteStufen(t *testing.T) {
	for _, f := range []struct {
		stufen, versatz int
		pro             float64
		soll            int
	}{
		{3, 100, 33.3, 3}, // 50 % bleibt
		{3, 60, 20, 3},    // 30 % bleibt
		{3, 140, 46.7, 3}, // 70 % bleibt
		{1, 12, 12, 2},    // zu klein: auf die Hälfte, aber höchstens verdoppelt (Kritik K-B7)
		{4, 48, 12, 8},    // zu klein: auf die Hälfte (8 ≤ 2·4)
		{10, 180, 18, 6},  // zu groß
		{40, 40, 1, 50},   // höchstens 50
		{2, 198, 99, 1},   // mindestens 1
	} {
		if got := naechsteStufen(f.stufen, f.versatz, f.pro, fenster, 50); got != f.soll {
			t.Errorf("%+v: %d", f, got)
		}
	}
}

// Sofort beendet (Klick vor dem ersten Schritt): nicht gerollt, Ergebnis ist das erste Bild.
func TestSofortBeendet(t *testing.T) {
	w := neueWelt(2000, 20)
	w.sofort = true
	e := Laufe(context.Background(), w.ausschnitt(), w.nimm, w, w, w.takt())
	if e.Ende != Beendet || len(w.stufen) != 0 || e.Bild.Rect.Dy() != fenster {
		t.Fatalf("Ende %v, Rasten %v, Höhe %d", e.Ende, w.stufen, e.Bild.Rect.Dy())
	}
}

// Der Inhalt bewegt sich erst nach zwei Aufnahmen (Programm reagiert verzögert): Zwei gleiche Aufnahmen des alten
// Bilds sind nicht „ruhig“, sonst endete der Lauf als Seitenende nach dem ersten Schritt.
func TestVerzoegerterRollbeginn(t *testing.T) {
	w := neueWelt(1500, 30)
	w.verzug = 2
	e := Laufe(context.Background(), w.ausschnitt(), w.nimm, w, w, w.takt())
	if e.Ende != Seitenende {
		t.Fatalf("Ende %v, %v", e.Ende, e.Fehler)
	}
	wieSeite(t, e.Bild, w, 1500)
}

// Wiederholmuster (Periode 30 px): Nur mit der Rollweite aus dem vorigen Schritt als Vermutung ist der Versatz
// eindeutig; ohne sie nähme der Zusammensetzer den kleinsten.
func TestWiederholmusterBrauchtVermutung(t *testing.T) {
	w := neueWelt(1500, 12)
	for y := 0; y < 1500; y++ {
		for x := 0; x < breite; x++ {
			c := color.RGBA{uint8((y%30)*7 + x), 0, 0, 255}
			if y < 40 {
				c = color.RGBA{0, uint8(y), 200, 255} // eindeutiger Anfang, damit der erste Schritt bestimmt ist
			}
			w.seite.SetRGBA(x, y, c)
		}
	}
	tk := w.takt()
	tk.MaxSchritte = 4
	e := Laufe(context.Background(), w.ausschnitt(), w.nimm, w, w, tk)
	if e.Ende != GrenzeErreicht || e.Schritte != 4 {
		t.Fatalf("Ende %v, Schritte %d", e.Ende, e.Schritte)
	}
	wieSeite(t, e.Bild, w, w.off+fenster)
}

// F-1620: Eine Hover-Zeile unter dem Zeiger (Mitte des Bereichs) steht in jedem Bild an derselben Stelle. Ohne die
// Zeilen unter dem Zeiger im Takt bricht der Lauf bei kleinen Schritten ab; mit ihnen läuft er bis zum Seitenende.
func TestHoverZeileUnterDemZeiger(t *testing.T) {
	w := neueWelt(2000, 12)
	w.hover = [2]int{100, 116}
	if e := Laufe(context.Background(), w.ausschnitt(), w.nimm, w, w, w.takt()); e.Ende != KeineUeberlappung {
		t.Errorf("ohne Zeigerzeilen: Ende %v nach %d Schritten — der Test prüft die Weitergabe nicht mehr", e.Ende, e.Schritte)
	}
	w = neueWelt(2000, 12)
	w.hover = [2]int{100, 116}
	tk := w.takt()
	tk.ZeigerVon, tk.ZeigerBis = 75, 125
	e := Laufe(context.Background(), w.ausschnitt(), w.nimm, w, w, tk)
	if e.Ende != Seitenende || e.Bild.Rect.Dy() != 2000 {
		t.Fatalf("mit Zeigerzeilen: Ende %v, Höhe %d, %v", e.Ende, e.Bild.Rect.Dy(), e.Fehler)
	}
}
