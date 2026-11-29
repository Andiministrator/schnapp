// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"bytes"
	"context"
	"errors"
	"image"
	"io"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/pdf"
	"github.com/Andiministrator/schnapp/internal/portal"
)

// druckAttrappe ersetzt Dialog und Senden: wahl/errVor antworten auf PreparePrint, gesendet bekommt den Inhalt der
// Speicherdatei, errSenden antwortet auf Print.
type druckAttrappe struct {
	titel       []string
	quer        []bool
	wahl        portal.Druckwahl
	errVor      error
	errSenden   error
	gesendet    []byte
	token       uint32
	anzahlSende int
}

func mitDruckAttrappe(t *testing.T, a *druckAttrappe) {
	t.Helper()
	altV, altS := druckVorbereiten, druckSenden
	druckVorbereiten = func(_ context.Context, titel string, quer bool) (portal.Druckwahl, error) {
		a.titel, a.quer = append(a.titel, titel), append(a.quer, quer)
		return a.wahl, a.errVor
	}
	druckSenden = func(_ context.Context, _ string, fd int, token uint32) error {
		a.anzahlSende++
		a.token = token
		kopie, err := syscall.Dup(fd) // die Attrappe liest wie das Portal aus dem Deskriptor
		if err != nil {
			return err
		}
		f := os.NewFile(uintptr(kopie), "druck")
		defer f.Close()
		a.gesendet, err = io.ReadAll(f)
		if err != nil {
			return err
		}
		return a.errSenden
	}
	t.Cleanup(func() { druckVorbereiten, druckSenden = altV, altS })
}

// druckeUndWarte löst Strg+P aus und wartet auf das Ergebnis.
func druckeUndWarte(t *testing.T, l *menueLauf) {
	t.Helper()
	l.taste("P", key.ModShortcut)
	ende := time.Now().Add(5 * time.Second)
	for l.e.druck.laeuft {
		if time.Now().After(ende) {
			t.Fatal("Zeit abgelaufen")
		}
		l.bild()
		time.Sleep(time.Millisecond)
	}
	l.setle()
}

// ADR-0057 Punkte 1 bis 4: Strg+P zeigt den Dialog mit dem Namen der Aufnahme, sendet ein PDF auf der gewählten Seite
// mit dem Token und meldet es.
func TestDruckenSendetPDF(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.titel = "2026-11-29_12-00-00.png"
	a := &druckAttrappe{wahl: portal.Druckwahl{BreiteMM: 210, HoeheMM: 297, RandMM: 10, Quer: true, Token: 42}}
	mitDruckAttrappe(t, a)
	druckeUndWarte(t, l)
	gr := l.e.s.D.Groesse()
	if len(a.titel) != 1 || a.titel[0] != "2026-11-29_12-00-00.png" || a.quer[0] != (gr.X > gr.Y) {
		t.Fatalf("Dialog: %v %v", a.titel, a.quer)
	}
	if a.token != 42 || !bytes.HasPrefix(a.gesendet, []byte("%PDF-1.4\n")) {
		t.Fatalf("gesendet %d Byte, Token %d", len(a.gesendet), a.token)
	}
	if !bytes.Contains(a.gesendet, []byte("/MediaBox [0 0 841.8898 595.2756]")) { // A4 quer
		t.Errorf("Seite: %q", a.gesendet[:min(len(a.gesendet), 300)])
	}
	if !strings.Contains(l.e.meldung.Text, "Sent to the printer") || l.e.meldung.Fehler {
		t.Errorf("Meldung %+v", l.e.meldung)
	}
}

// Abbruch im Dialog: nichts gesendet, nichts gemeldet; kein Portal und Fehler beim Senden: Meldung als Fehler.
func TestDruckenAbbruchUndFehler(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	a := &druckAttrappe{errVor: portal.ErrAbgebrochen}
	mitDruckAttrappe(t, a)
	l.e.melde("vorher", false)
	druckeUndWarte(t, l)
	if a.anzahlSende != 0 || l.e.meldung.Text != "vorher" {
		t.Errorf("Abbruch: gesendet %d, Meldung %q", a.anzahlSende, l.e.meldung.Text)
	}
	a.errVor = errors.Join(portal.ErrKeinPortal, errors.New("kein Dienst"))
	druckeUndWarte(t, l)
	if !strings.Contains(l.e.meldung.Text, "desktop portal missing") || !l.e.meldung.Fehler {
		t.Errorf("kein Portal: %+v", l.e.meldung)
	}
	a.errVor, a.wahl, a.errSenden = nil, portal.Druckwahl{Token: 1}, errors.New("portal: Drucker aus")
	druckeUndWarte(t, l)
	if !strings.Contains(l.e.meldung.Text, "Could not print: Drucker aus") || !l.e.meldung.Fehler {
		t.Errorf("Fehler: %+v", l.e.meldung)
	}
}

// Ein anderer Dateidialog oder ein laufender Druck sperren; Menüeintrag grau mit Erklärung.
func TestDruckenGesperrt(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	a := &druckAttrappe{}
	mitDruckAttrappe(t, a)
	l.e.exportOffen = true
	if grund := l.e.druckGrau(); !strings.Contains(grund, "file dialog") {
		t.Errorf("Grund %q", grund)
	}
	l.e.druckStarten()
	if l.e.druck.laeuft || len(a.titel) != 0 {
		t.Error("trotz offenem Dialog gestartet")
	}
	l.e.exportOffen = false
	l.e.druck.laeuft = true
	for _, en := range l.e.menueEintraegeVon(menueDatei) {
		if en.akt == aktDrucken && (en.an || en.erklaerung == "") {
			t.Errorf("Eintrag während eines Drucks: %+v", en)
		}
	}
	l.e.druck.laeuft = false
}

// ADR-0057 Punkt 3: Seite aus der Wahl — mm in pt, quer getauscht, größter Rand, ohne Papier A4 nach dem Bild.
func TestDruckSeite(t *testing.T) {
	for _, f := range []struct {
		name     string
		w        portal.Druckwahl
		bildQuer bool
		soll     pdf.Seite
	}{
		{"A4 hoch", portal.Druckwahl{BreiteMM: 210, HoeheMM: 297, RandMM: 25.4}, true, pdf.Seite{Breite: mmZuPt(210), Hoehe: mmZuPt(297), Rand: 72, DPI: 96}},
		{"quer, hochkant gemeldet", portal.Druckwahl{BreiteMM: 210, HoeheMM: 297, Quer: true}, false, pdf.Seite{Breite: mmZuPt(297), Hoehe: mmZuPt(210), DPI: 96}},
		{"quer, schon quer gemeldet", portal.Druckwahl{BreiteMM: 297, HoeheMM: 210, Quer: true}, false, pdf.Seite{Breite: mmZuPt(297), Hoehe: mmZuPt(210), DPI: 96}},
		{"ohne Papier, Bild quer", portal.Druckwahl{}, true, pdf.Seite{Breite: pdf.A4.Hoehe, Hoehe: pdf.A4.Breite, Rand: mmZuPt(10), DPI: 96}},
		{"Rand ohne Fläche", portal.Druckwahl{BreiteMM: 100, HoeheMM: 100, RandMM: 60}, false, pdf.Seite{Breite: mmZuPt(100), Hoehe: mmZuPt(100), DPI: 96}},
	} {
		got := druckSeite(f.w, f.bildQuer, 1)
		if d := got.Breite - f.soll.Breite + got.Hoehe - f.soll.Hoehe + got.Rand - f.soll.Rand; d > 1e-9 || d < -1e-9 || got.DPI != f.soll.DPI {
			t.Errorf("%s: %+v, soll %+v", f.name, got, f.soll)
		}
	}
	if got := druckSeite(portal.Druckwahl{BreiteMM: 210, HoeheMM: 297}, false, 2); got.DPI != 192 {
		t.Errorf("Faktor 2: DPI %v", got.DPI)
	}
}
