// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/color"
	"sync/atomic"
	"testing"
	"time"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/export"

	"github.com/Andiministrator/schnapp/internal/document"
)

// renderZaehler ersetzt druckRender: jedes Rendern wartet auf tor, ab dem zweiten zusätzlich auf tor2 (Voreinstellung
// offen; vor dem ersten Öffnen ersetzbar), zählt Aufrufe und die höchste Zahl gleichzeitiger Läufe.
type renderZaehler struct {
	tor, tor2    chan struct{}
	aufrufe, max atomic.Int32
	jetzt        atomic.Int32
}

func mitRenderZaehler(t *testing.T) *renderZaehler {
	t.Helper()
	z := &renderZaehler{tor: make(chan struct{}), tor2: make(chan struct{})}
	close(z.tor2)
	alt := druckRender
	druckRender = func(d *document.Dokument) (*image.NRGBA, error) {
		nr := z.aufrufe.Add(1)
		n := z.jetzt.Add(1)
		for m := z.max.Load(); n > m && !z.max.CompareAndSwap(m, n); m = z.max.Load() {
		}
		defer z.jetzt.Add(-1)
		<-z.tor
		if nr >= 2 {
			<-z.tor2
		}
		return alt(d)
	}
	t.Cleanup(func() {
		for _, c := range []chan struct{}{z.tor, z.tor2} {
			select {
			case <-c:
			default:
				close(c)
			}
		}
		ende := time.Now().Add(5 * time.Second) // laufende Renderläufe enden, bevor die Naht zurückgesetzt wird
		for z.jetzt.Load() > 0 && time.Now().Before(ende) {
			time.Sleep(time.Millisecond)
		}
		druckRender = alt
	})
	return z
}

// bilderBis lässt Bilder laufen, bis ok gilt (höchstens 5 s).
func bilderBis(t *testing.T, l *menueLauf, ok func() bool) {
	t.Helper()
	ende := time.Now().Add(5 * time.Second)
	for !ok() {
		if time.Now().After(ende) {
			t.Fatal("Zustand kommt nicht")
		}
		l.bild()
		time.Sleep(time.Millisecond)
	}
}

// F-1533: Schließen und Wiederöffnen von Druck- und Exporttafel startet kein zweites Rendern: beim gleichen Stand hängt
// sich die Tafel an das laufende (gleicher Abzug), nach einer Änderung wartet ihr Abzug, bis das laufende endet.
func TestVorschauEinRendernZugleich(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	mitDruckAttrappe(t, &druckAttrappe{})
	z := mitRenderZaehler(t)
	z.tor2 = make(chan struct{})

	l.taste("P", key.ModShortcut)
	erster := l.e.dt.d
	l.taste(key.NameEscape, 0)
	l.taste("P", key.ModShortcut)
	if l.e.dt.d != erster || z.aufrufe.Load() != 1 {
		t.Fatalf("Wiederöffnen: gleicher Abzug %v, Renderläufe %d", l.e.dt.d == erster, z.aufrufe.Load())
	}
	l.taste(key.NameEscape, 0)
	l.taste("E", key.ModShortcut|key.ModShift)
	if !l.e.ex.offen || l.e.ex.d != erster || z.aufrufe.Load() != 1 {
		t.Fatalf("Exporttafel: offen %v, gleicher Abzug %v, Renderläufe %d", l.e.ex.offen, l.e.ex.d == erster, z.aufrufe.Load())
	}
	l.taste(key.NameEscape, 0)

	// Änderung: neuer Abzug, der wartet.
	gr := l.e.s.D.Groesse()
	if _, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(0, 0), document.Pt(float64(gr.X), float64(gr.Y))),
		Fuellung: color.NRGBA{R: 255, A: 255}}); err != nil {
		t.Fatal(err)
	}
	l.taste("P", key.ModShortcut)
	if l.e.dt.d == erster || !l.e.dt.vv.neu || z.aufrufe.Load() != 1 {
		t.Fatalf("nach Änderung: neuer Abzug %v, wartet %v, Renderläufe %d", l.e.dt.d != erster, l.e.dt.vv.neu, z.aufrufe.Load())
	}
	close(z.tor)
	// Das alte Ergebnis gehört nicht der wartenden Tafel: Bis das zweite Rendern fertig ist, hat sie kein Bild.
	bilderBis(t, l, func() bool { return l.e.vl.nr == 2 })
	for range 10 {
		l.bild()
	}
	if l.e.dt.vorlage != nil {
		t.Fatal("die wartende Tafel zeigt das Bild des alten Stands")
	}
	close(z.tor2)
	warteVorschau(t, l)
	if z.aufrufe.Load() != 2 || z.max.Load() != 1 {
		t.Errorf("Renderläufe %d, zugleich höchstens %d", z.aufrufe.Load(), z.max.Load())
	}
	if c := l.e.dt.vorlage.bild.(*image.NRGBA).NRGBAAt(0, 0); c.R != 255 || c.G != 0 {
		t.Errorf("Vorschau zeigt den alten Stand: %v", c)
	}
	l.taste(key.NameEscape, 0)
}

// Hängt sich eine Tafel an ein laufendes Rendern, bekommt sie dessen Bild; ein Ergebnis ohne wartende Tafel fällt weg.
func TestVorschauAngehaengtBekommtBild(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	mitDruckAttrappe(t, &druckAttrappe{})
	z := mitRenderZaehler(t)
	l.taste("E", key.ModShortcut|key.ModShift)
	l.taste(key.NameEscape, 0)
	l.taste("P", key.ModShortcut)
	if l.e.dt.vv.nr == 0 || l.e.dt.vv.neu {
		t.Fatalf("nicht angehängt: %+v", l.e.dt.vv)
	}
	close(z.tor)
	warteVorschau(t, l)
	if l.e.ex.vorlage != nil || z.aufrufe.Load() != 1 || l.e.vl.ch != nil {
		t.Errorf("Export-Vorlage %v, Renderläufe %d, läuft %v", l.e.ex.vorlage != nil, z.aufrufe.Load(), l.e.vl.ch != nil)
	}
	l.taste(key.NameEscape, 0)
	// Geschlossen fertig geworden: das Ergebnis fällt weg, die nächste Tafel rendert neu.
	z2 := mitRenderZaehler(t)
	l.taste("P", key.ModShortcut)
	l.taste(key.NameEscape, 0)
	close(z2.tor)
	bilderBis(t, l, func() bool { return l.e.vl.ch == nil })
	if l.e.dt.vorlage != nil || l.e.dt.offen {
		t.Error("Ergebnis in der geschlossenen Tafel")
	}
}

// F-1533: Das Kodieren der Exporttafel läuft höchstens einmal zugleich; ein altes Ergebnis nach dem Wiederöffnen
// gilt nicht.
func TestExportKodierenEinsZugleich(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	tor := make(chan struct{})
	var aufrufe, jetzt, hoechst atomic.Int32
	alt := exportKodieren
	exportKodieren = func(gen int, d *document.Dokument, b image.Image, v exportVorgabe, og bool) exportKodiert {
		aufrufe.Add(1)
		n := jetzt.Add(1)
		if n > hoechst.Load() {
			hoechst.Store(n)
		}
		defer jetzt.Add(-1)
		<-tor
		return alt(gen, d, b, v, og)
	}
	t.Cleanup(func() {
		ende := time.Now().Add(5 * time.Second)
		for jetzt.Load() > 0 && time.Now().Before(ende) {
			time.Sleep(time.Millisecond)
		}
		exportKodieren = alt
	})
	l.taste("E", key.ModShortcut|key.ModShift)
	bilderBis(t, l, func() bool { return aufrufe.Load() == 1 })
	l.taste(key.NameEscape, 0)
	l.taste("E", key.ModShortcut|key.ModShift)
	bilderBis(t, l, func() bool { return l.e.ex.vorlage != nil })
	for range 20 {
		l.bild()
	}
	if aufrufe.Load() != 1 || l.e.ex.kodiert != nil {
		t.Fatalf("Kodierläufe %d, kodiert %v", aufrufe.Load(), l.e.ex.kodiert != nil)
	}
	close(tor)
	bilderBis(t, l, func() bool { return l.e.ex.kodiert != nil })
	if aufrufe.Load() != 2 || hoechst.Load() != 1 || l.e.ex.kodiert.gen != l.e.ex.gen {
		t.Errorf("Kodierläufe %d, zugleich %d, gen %d/%d", aufrufe.Load(), hoechst.Load(), l.e.ex.kodiert.gen, l.e.ex.gen)
	}
	l.taste(key.NameEscape, 0)
}

// F-1533: Unter 400 dp Breite bleiben Wahlfelder und Knöpfe beider Tafeln in der Tafel und die Tafel im Fenster.
func TestVorschauTafelnSchmal(t *testing.T) {
	for _, breite := range []int{300, 380, 420, 1200} {
		l := neuerMenueLauf(t, image.Pt(breite, 700))
		mitDruckAttrappe(t, &druckAttrappe{})
		fenster := image.Rect(0, 0, breite, 700)
		l.taste("P", key.ModShortcut)
		warteVorschau(t, l)
		if !l.e.dt.tafelR.In(fenster) {
			t.Errorf("%d: Drucktafel %v außerhalb des Fensters", breite, l.e.dt.tafelR)
		}
		for z, r := range l.e.dt.rahmen {
			if !r.Empty() && !r.In(l.e.dt.tafelR) {
				t.Errorf("%d: Drucktafel Feld %d %v außerhalb %v", breite, z, r, l.e.dt.tafelR)
			}
		}
		if r := l.e.dt.rahmen[dzPapier]; r.Dx() < 120 { // ADR-0057 Nachtrag 4 Punkt 4 (Skala 1: dp = px)
			t.Errorf("%d: Wahlfeld nur %d px breit", breite, r.Dx())
		}
		l.taste(key.NameEscape, 0)
		l.taste("E", key.ModShortcut|key.ModShift)
		bilderBis(t, l, func() bool { return l.e.ex.vorlage != nil })
		l.setle()
		if !l.e.ex.tafelR.In(fenster) {
			t.Errorf("%d: Exporttafel %v außerhalb des Fensters", breite, l.e.ex.tafelR)
		}
		for z, r := range l.e.ex.rahmen {
			if !r.Empty() && !r.In(l.e.ex.tafelR) {
				t.Errorf("%d: Exporttafel Feld %d %v außerhalb %v", breite, z, r, l.e.ex.tafelR)
			}
		}
		if r := l.e.ex.rahmen[ezFormat]; r.Dx() < 120 {
			t.Errorf("%d: Wahlfeld der Exporttafel nur %d px breit", breite, r.Dx())
		}
		l.taste(key.NameEscape, 0)
	}
}

// F-1536 (Kritik sk2-a A-4): Im kleinsten Fenster (480×320, app.MinSize) liegen die Wahlfelder beider Tafeln zwischen
// Kopf und Fuß, für PNG, JPEG und GIF.
func TestVorschauTafelnNiedrig(t *testing.T) {
	for _, gr := range []image.Point{{480, 320}, {1200, 320}} {
		l := neuerMenueLauf(t, gr)
		mitDruckAttrappe(t, &druckAttrappe{})
		l.taste("P", key.ModShortcut)
		warteVorschau(t, l)
		inhalt := l.e.dt.tafelR
		inhalt.Min.Y += tafelKopfDp
		inhalt.Max.Y -= tafelFussDp
		for z := dzPapier; z <= dzRand; z++ {
			if r := l.e.dt.rahmen[z]; !r.In(inhalt) {
				t.Errorf("%v Drucktafel: Feld %d %v außerhalb %v", gr, z, r, inhalt)
			}
		}
		l.taste(key.NameEscape, 0)
		for _, f := range []export.Format{export.PNG, export.JPG, export.GIF} {
			l.taste("E", key.ModShortcut|key.ModShift)
			bilderBis(t, l, func() bool { return l.e.ex.vorlage != nil })
			for l.e.ex.v.format != f {
				l.e.ex.wechsleFormat(1)
			}
			l.setle()
			inhalt := l.e.ex.tafelR
			inhalt.Min.Y += tafelKopfDp
			inhalt.Max.Y -= tafelFussDp
			for _, z := range []int{ezFormat, ezQualitaet, ezFarben, ezDither} {
				if r := l.e.ex.rahmen[z]; !r.Empty() && !r.In(inhalt) {
					t.Errorf("%v Exporttafel %v: Feld %d %v außerhalb %v", gr, f, z, r, inhalt)
				}
			}
			l.taste(key.NameEscape, 0)
		}
	}
}
