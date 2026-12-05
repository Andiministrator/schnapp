// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gioui.org/io/key"
	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/portal"
)

// warteVorschau wartet, bis die offene Tafel ihr Bild hat.
func warteVorschau(t *testing.T, l *menueLauf) {
	t.Helper()
	ende := time.Now().Add(10 * time.Second)
	for l.e.dt.vorlage == nil {
		if time.Now().After(ende) {
			t.Fatal("Vorschau kommt nicht")
		}
		l.bild()
		time.Sleep(time.Millisecond)
	}
	l.setle()
}

// warteDruck wartet, bis der Druck fertig ist.
func warteDruck(t *testing.T, l *menueLauf) {
	t.Helper()
	ende := time.Now().Add(5 * time.Second)
	for l.e.druck.laeuft {
		if time.Now().After(ende) {
			t.Fatal("Druck endet nicht")
		}
		l.bild()
		time.Sleep(time.Millisecond)
	}
	l.setle()
}

// ADR-0057 Nachtrag 2 Punkte 1 und 2: Strg+P öffnet erst die Tafel (kein Dialog), rendert einmal; Esc schließt ohne
// Dialog; Enter druckt genau das gerenderte Bild, der Dialog bekommt die Wahl als Vorbelegung.
func TestDrucktafelAblauf(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	a := &druckAttrappe{wahl: portal.Druckwahl{Token: 5}}
	mitDruckAttrappe(t, a)
	var gerendert atomic.Int32
	alt := druckRender
	druckRender = func(d *document.Dokument) (*image.NRGBA, error) { gerendert.Add(1); return alt(d) }
	t.Cleanup(func() { druckRender = alt })

	l.taste("P", key.ModShortcut)
	if !l.e.dt.offen || len(a.titel) != 0 {
		t.Fatalf("Tafel offen %v, Dialoge %d", l.e.dt.offen, len(a.titel))
	}
	if !l.fokus(&l.e.dt) {
		t.Error("Tafel ohne Fokus")
	}
	warteVorschau(t, l)
	l.taste(key.NameEscape, 0)
	if l.e.dt.offen || len(a.titel) != 0 || l.e.druck.laeuft {
		t.Fatalf("Esc: offen %v, Dialoge %d", l.e.dt.offen, len(a.titel))
	}

	l.e.dt.v.papier = papierA4
	l.taste("P", key.ModShortcut)
	warteVorschau(t, l)
	l.taste(key.NameTab, key.ModShift) // vom Drucken zurück auf Abbrechen
	l.taste(key.NameTab, key.ModShift) // Rand
	l.taste(key.NameTab, key.ModShift) // Größe
	l.taste(key.NameTab, key.ModShift) // Ausrichtung
	l.taste(key.NameRightArrow, 0)     // Automatic → Portrait
	l.taste(key.NameRightArrow, 0)     // → Landscape
	l.taste(key.NameTab, key.ModShift) // Papier
	l.taste(key.NameRightArrow, 0)     // A4 → A5
	if l.e.dt.v.papier != 1 || l.e.dt.v.ausrichtung != druckQuer {
		t.Fatalf("Wahl %+v", l.e.dt.v)
	}
	l.taste(key.NameReturn, 0)
	warteDruck(t, l)
	if len(a.vorgaben) != 1 {
		t.Fatalf("Dialoge %d", len(a.vorgaben))
	}
	v := a.vorgaben[0]
	if !v.Quer || v.Papier.PPD != "A5" || v.RandMM != 10 {
		t.Errorf("Vorbelegung %+v", v)
	}
	// Antwort ohne Papier: A5 quer aus der Tafel.
	if !bytes.Contains(a.gesendet, []byte("/MediaBox [0 0 595.2756 419.5276]")) {
		t.Errorf("Seite %q", a.gesendet[:min(len(a.gesendet), 300)])
	}
	if n := gerendert.Load(); n != 2 { // je Öffnen einmal, nicht noch einmal nach dem Dialog
		t.Errorf("%d-mal gerendert, Soll 2", n)
	}
	if !strings.Contains(l.e.meldung.Text, "Sent to the printer") {
		t.Errorf("Meldung %+v", l.e.meldung)
	}
	// Die Wahl bleibt im Fenster.
	l.taste("P", key.ModShortcut)
	if l.e.dt.v.papier != 1 || l.e.dt.v.ausrichtung != druckQuer || l.e.dt.ziel != dzDrucken {
		t.Errorf("gemerkt %+v, Ziel %d", l.e.dt.v, l.e.dt.ziel)
	}
	l.taste(key.NameEscape, 0)
}

// Rand: getippt, mit Pfeilen, ungültig sperrt das Drucken; Klick auf „Print…“ druckt.
func TestDrucktafelRandUndKlick(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	a := &druckAttrappe{wahl: portal.Druckwahl{BreiteMM: 210, HoeheMM: 297, RandMM: 5, Token: 1}}
	mitDruckAttrappe(t, a)
	l.taste("P", key.ModShortcut)
	warteVorschau(t, l)
	l.e.dt.fokusAuf(dzRand)
	l.tippe("6")
	l.tippe("0")
	if l.e.dt.bereit() || l.e.dt.randText != "60" {
		t.Errorf("60 mm gilt: %+v", l.e.dt)
	}
	l.taste(key.NameReturn, 0)
	if len(a.titel) != 0 || !l.e.dt.offen {
		t.Fatal("trotz ungültigem Rand gedruckt")
	}
	l.taste(key.NameDeleteBackward, 0)
	l.taste(key.NameDeleteBackward, 0)
	l.tippe("2")
	l.taste(key.NameUpArrow, key.ModShift) // 2 → 12
	if l.e.dt.v.randMM != 12 || !l.e.dt.bereit() {
		t.Fatalf("Rand %d, bereit %v", l.e.dt.v.randMM, l.e.dt.bereit())
	}
	l.klick(mittenPunkt(l.e.dt.rahmen[dzDrucken]))
	warteDruck(t, l)
	if len(a.titel) != 1 || l.e.dt.offen {
		t.Fatalf("Klick: Dialoge %d, offen %v", len(a.titel), l.e.dt.offen)
	}
	// Rand = größerer aus Dialog (5 mm) und Tafel (12 mm).
	if !bytes.Contains(a.gesendet, []byte("/MediaBox [0 0 595.2756 841.8898]")) {
		t.Errorf("Seite %q", a.gesendet[:min(len(a.gesendet), 300)])
	}
}

// Seite aus Tafel und Dialog: Papier der Antwort geht vor, sonst das der Tafel; „Fit to page“ füllt die Fläche.
func TestDruckSeiteMit(t *testing.T) {
	v := druckVorgabe{papier: papierLetter, randMM: 10}
	s := druckSeiteMit(portal.Druckwahl{}, v, image.Pt(400, 300), 1)
	if d := s.Breite - mmZuPt(279.4); d > 1e-6 || d < -1e-6 || s.Rand != mmZuPt(10) || s.DPI != 96 {
		t.Errorf("Letter quer: %+v", s)
	}
	s = druckSeiteMit(portal.Druckwahl{BreiteMM: 210, HoeheMM: 297, RandMM: 20}, v, image.Pt(400, 300), 1)
	if s.Hoehe <= s.Breite || s.Rand != mmZuPt(20) {
		t.Errorf("Antwort A4 hoch mit größerem Rand: %+v", s)
	}
	v.fuellen = true
	s = druckSeiteMit(portal.Druckwahl{}, v, image.Pt(400, 300), 1)
	_, _, _, _, w, _ := s.Platz(400, 300)
	if d := w - (s.Breite - 2*s.Rand); d > 1e-6 || d < -1e-6 {
		t.Errorf("Fit to page: Breite %v von %v", w, s.Breite-2*s.Rand)
	}
	v.fuellen = false
	_, _, _, _, w, _ = druckSeiteMit(portal.Druckwahl{}, v, image.Pt(400, 300), 1).Platz(400, 300)
	if d := w - 300; d > 1e-6 || d < -1e-6 { // 400 px bei 96 dpi
		t.Errorf("Shrink to fit: %v pt", w)
	}
	if got := druckSeiteMit(portal.Druckwahl{}, druckVorgabe{ausrichtung: druckHoch}, image.Pt(400, 300), 1); got.Breite > got.Hoehe {
		t.Errorf("Portrait erzwungen: %+v", got)
	}
}

func TestPapierVorgabe(t *testing.T) {
	for umg, soll := range map[string]int{
		"LANG=en_US.UTF-8": papierLetter, "LANG=de_DE.UTF-8": papierA4, "LC_PAPER=en_CA.UTF-8 LANG=de_DE": papierLetter,
		"LC_ALL=fr_FR@euro LANG=en_US": papierA4, "LANG=C.UTF-8": papierA4, "": papierA4,
	} {
		m := map[string]string{}
		for _, kv := range strings.Fields(umg) {
			k, w, _ := strings.Cut(kv, "=")
			m[k] = w
		}
		if got := papierVorgabe(func(k string) string { return m[k] }); got != soll {
			t.Errorf("%q: %d, Soll %d", umg, got, soll)
		}
	}
}

// Die Tafel sperrt wie die übrigen: offen ist sie eine Tafel; bei laufendem Druck öffnet sie nicht.
func TestDrucktafelSperren(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	mitDruckAttrappe(t, &druckAttrappe{})
	l.e.druck.laeuft = true
	l.taste("P", key.ModShortcut)
	if l.e.dt.offen {
		t.Error("Tafel trotz laufendem Druck")
	}
	l.e.druck.laeuft = false
	l.taste("P", key.ModShortcut)
	if !l.e.tafelOffen() {
		t.Error("Drucktafel zählt nicht als Tafel")
	}
	l.taste(key.NameEscape, 0)
}

// Bild der Tafel ohne Fenster (Sichtprobe mit SCHNAPP_BILD_ORDNER): das Papier ist weiß und trägt das Bild.
func TestDrucktafelGezeichnet(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1000, 700))
	mitDruckAttrappe(t, &druckAttrappe{})
	l.e.dt.gesetzt, l.e.dt.v = true, druckVorgabe{papier: papierA4, fuellen: true, randMM: 10} // das kleine Testbild füllt die Seite
	l.taste("P", key.ModShortcut)
	warteVorschau(t, l)
	bild := headlessBild(t, l.fenst, func(gtx layout.Context) { l.e.frame(gtx) })
	if zaehleFarbe(bild, farbeWeiss) < 1000 {
		t.Error("kein weißes Papier")
	}
	if o := os.Getenv("SCHNAPP_BILD_ORDNER"); o != "" {
		f, err := os.Create(filepath.Join(o, "drucktafel.png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, bild); err != nil {
			t.Fatal(err)
		}
	}
}
