// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/document"
)

// F-1571 (Kritik A-3 zum Abschluss Sprint 15): Im ganzen Fenster läuft höchstens ein Kodieren der Tafeln zugleich,
// auch wenn die Exporttafel mit laufendem Kodieren geschlossen und die Web-Tafel geöffnet wird (ADR-0057 Nachtrag 4).
func TestKodierenFensterweitEinesZugleich(t *testing.T) {
	l := neuerWebLauf(t, image.Pt(1200, 800), 160, 120)
	var jetzt, hoechst atomic.Int32
	rein := func() {
		n := jetzt.Add(1)
		for {
			h := hoechst.Load()
			if n <= h || hoechst.CompareAndSwap(h, n) {
				break
			}
		}
	}
	frei := make(chan struct{})
	var einmal sync.Once
	gestartet := make(chan struct{}, 1)
	altEx, altWeb, altOrig := exportKodieren, webKodierer, webOriginalGroesse
	t.Cleanup(func() { exportKodieren, webKodierer, webOriginalGroesse = altEx, altWeb, altOrig })
	exportKodieren = func(gen int, d *document.Dokument, b image.Image, v exportVorgabe, og bool) exportKodiert {
		rein()
		defer jetzt.Add(-1)
		select {
		case gestartet <- struct{}{}:
		default:
		}
		<-frei // blockiert, bis der Test freigibt
		return altEx(gen, d, b, v, og)
	}
	webKodierer = func(gen int, d *document.Dokument, b image.Image, v webVorgabe, og bool) webKodiert {
		rein()
		defer jetzt.Add(-1)
		return altWeb(gen, d, b, v, og)
	}
	webOriginalGroesse = func(d *document.Dokument, b image.Image, og bool) (int, error) {
		rein()
		defer jetzt.Add(-1)
		return altOrig(d, b, og)
	}

	l.taste("E", key.ModShortcut|key.ModShift)
	if !l.e.ex.offen {
		t.Fatal("Exporttafel nicht offen")
	}
	ende := time.Now().Add(10 * time.Second)
	for len(gestartet) == 0 {
		if time.Now().After(ende) {
			t.Fatal("Kodieren der Exporttafel startet nicht")
		}
		l.bild()
		time.Sleep(time.Millisecond)
	}
	l.taste(key.NameEscape, 0) // Exporttafel zu, ihr Kodieren läuft weiter
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	if !l.e.web.offen {
		t.Fatal("Web-Tafel nicht offen")
	}
	for range 50 {
		l.bild()
		time.Sleep(time.Millisecond)
	}
	if h := hoechst.Load(); h > 1 {
		t.Errorf("%d Kodierungen zugleich, erwartet höchstens 1", h)
	}
	einmal.Do(func() { close(frei) })
	warteWeb(t, l)
	if h := hoechst.Load(); h > 1 {
		t.Errorf("%d Kodierungen zugleich nach der Freigabe", h)
	}
	if l.e.web.orig == nil || l.e.web.letztes == nil {
		t.Error("Web-Tafel kodiert nach der Freigabe nicht")
	}
}

// Gegenrichtung: Läuft das Kodieren der Web-Tafel noch, startet die Exporttafel ihres erst danach.
func TestKodierenFensterweitUmgekehrt(t *testing.T) {
	l := neuerWebLauf(t, image.Pt(1200, 800), 160, 120)
	frei, gestartet := make(chan struct{}), make(chan struct{}, 1)
	var exportLief atomic.Bool
	altEx, altWeb := exportKodieren, webKodierer
	t.Cleanup(func() { exportKodieren, webKodierer = altEx, altWeb })
	webKodierer = func(gen int, d *document.Dokument, b image.Image, v webVorgabe, og bool) webKodiert {
		select {
		case gestartet <- struct{}{}:
		default:
		}
		<-frei
		return altWeb(gen, d, b, v, og)
	}
	exportKodieren = func(gen int, d *document.Dokument, b image.Image, v exportVorgabe, og bool) exportKodiert {
		exportLief.Store(true)
		return altEx(gen, d, b, v, og)
	}
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	ende := time.Now().Add(10 * time.Second)
	for len(gestartet) == 0 {
		if time.Now().After(ende) {
			t.Fatal("Kodieren der Web-Tafel startet nicht")
		}
		l.bild()
		time.Sleep(time.Millisecond)
	}
	l.taste(key.NameEscape, 0)
	l.taste("E", key.ModShortcut|key.ModShift)
	if !l.e.ex.offen {
		t.Fatal("Exporttafel nicht offen")
	}
	for range 50 {
		l.bild()
		time.Sleep(time.Millisecond)
	}
	if exportLief.Load() {
		t.Error("Exporttafel kodiert, während die Web-Tafel noch kodiert")
	}
	close(frei)
	ende = time.Now().Add(10 * time.Second)
	for !exportLief.Load() {
		if time.Now().After(ende) {
			t.Fatal("Exporttafel kodiert nach der Freigabe nicht")
		}
		l.bild()
		time.Sleep(time.Millisecond)
	}
}
