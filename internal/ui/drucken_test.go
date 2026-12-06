// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/pdf"
	"github.com/Andiministrator/schnapp/internal/portal"
)

// druckAttrappe ersetzt Dialog und Senden: wahl/errVor antworten auf PreparePrint, gesendet bekommt den Inhalt der
// Speicherdatei, errSenden antwortet auf Print.
type druckAttrappe struct {
	titel       []string
	quer        []bool
	vorgaben    []portal.Druckvorgabe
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
	druckVorbereiten = func(_ context.Context, titel string, v portal.Druckvorgabe) (portal.Druckwahl, error) {
		a.titel, a.quer, a.vorgaben = append(a.titel, titel), append(a.quer, v.Quer), append(a.vorgaben, v)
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

// druckeUndWarte löst Strg+P aus, wartet auf die Vorschau der Drucktafel, druckt mit Enter und wartet auf das
// Ergebnis (ADR-0057 Nachtrag 2). Öffnet die Tafel nicht (Budget, Sperre), endet es gleich.
func druckeUndWarte(t *testing.T, l *menueLauf) {
	t.Helper()
	l.taste("P", key.ModShortcut)
	tafelDrucken(t, l)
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
	l.taste("P", key.ModShortcut)
	if l.e.dt.offen || l.e.druck.laeuft || len(a.titel) != 0 {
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
		{"ohne Papier, Bild quer", portal.Druckwahl{}, true, pdf.Seite{Breite: mmZuPt(297), Hoehe: mmZuPt(210), Rand: mmZuPt(10), DPI: 96}},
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

// Kritik 3245c15 K-1: Code 2 von Print (KDE meldet so auch Erfolg) ist ein Hinweis, Code 1 ein Fehler; der Text nennt
// den Druckdialog, nicht den Dateidialog.
func TestDruckenAntwortcodes(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	a := &druckAttrappe{wahl: portal.Druckwahl{Token: 1}}
	mitDruckAttrappe(t, a)
	for _, f := range []struct {
		vor, senden error
		text        string
		fehler      bool
	}{
		{nil, fmt.Errorf("portal: %w (Antwort 2)", portal.ErrDruckUnbestaetigt), "did not confirm", false},
		{nil, portal.ErrDruckGescheitert, "print job failed", true},
		{fmt.Errorf("portal: %w (Antwort 2)", portal.ErrAntwort), nil, "print dialog ended without a result", true},
		{context.Canceled, nil, "vorher", false},
	} {
		a.errVor, a.errSenden = f.vor, f.senden
		l.e.melde("vorher", false)
		druckeUndWarte(t, l)
		if !strings.Contains(l.e.meldung.Text, f.text) || l.e.meldung.Fehler != f.fehler || strings.Contains(l.e.meldung.Text, "file dialog") {
			t.Errorf("%v/%v: %+v", f.vor, f.senden, l.e.meldung)
		}
	}
}

// Kritik 3245c15 K-2: Solange der Druckdialog offen ist, öffnen Export, Speichern unter, Öffnen und Export mehrerer
// keinen zweiten Dialog, und ihre Menüeinträge sind grau; danach gehen sie wieder.
func TestDruckDialogSperrtDateidialoge(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	tor := make(chan struct{})
	altV, altS := druckVorbereiten, druckSenden
	druckVorbereiten = func(context.Context, string, portal.Druckvorgabe) (portal.Druckwahl, error) {
		<-tor
		return portal.Druckwahl{}, portal.ErrAbgebrochen
	}
	druckSenden = func(context.Context, string, int, uint32) error { return nil }
	var andere atomic.Int32
	attrappe := func(context.Context, portal.Anfrage) (portal.Ergebnis, error) {
		andere.Add(1)
		return portal.Ergebnis{}, portal.ErrAbgebrochen
	}
	altE, altU, altO, altM := exportDialog, unterDialog, oeffnenDialog, mehrExportDialog
	exportDialog, unterDialog, oeffnenDialog, mehrExportDialog = attrappe, attrappe, attrappe, attrappe
	t.Cleanup(func() {
		druckVorbereiten, druckSenden = altV, altS
		exportDialog, unterDialog, oeffnenDialog, mehrExportDialog = altE, altU, altO, altM
	})
	druckUeberTafel(t, l)
	if !l.e.druckDialogOffen() || !strings.Contains(l.e.druckGrau(), "print dialog is open") {
		t.Fatalf("Dialog offen %v, Grund %q", l.e.druckDialogOffen(), l.e.druckGrau())
	}
	l.e.exportStarten()
	l.e.speichernUnterStarten()
	l.e.oeffnenStarten()
	if l.e.exportOffen || l.e.unter.offen || l.e.oeffnenOffen || l.e.exportMehrereGrau() == "" {
		t.Errorf("zweiter Dialog: Export %v, Speichern unter %v, Öffnen %v, mehrere %q", l.e.exportOffen, l.e.unter.offen,
			l.e.oeffnenOffen, l.e.exportMehrereGrau())
	}
	for _, en := range l.e.menueEintraegeVon(menueDatei) {
		if (en.akt == aktExport || en.akt == aktSpeichernUnter || en.akt == aktOeffnen) && en.an {
			t.Errorf("%s bei offenem Druckdialog an", en.text)
		}
	}
	close(tor)
	ende := time.Now().Add(5 * time.Second)
	for l.e.druck.laeuft && time.Now().Before(ende) {
		l.bild()
		time.Sleep(time.Millisecond)
	}
	if l.e.druckDialogOffen() || andere.Load() != 0 {
		t.Errorf("danach: Dialog %v, weitere Dialoge %d", l.e.druckDialogOffen(), andere.Load())
	}
}

// Kritik 3245c15 K-3: Ist der Dialog bestätigt, wartet das Zerstören auf das Senden; ein zu langsamer Druck steht auf
// der Fehlerausgabe. Ein offener Dialog hält das Zerstören nicht auf.
func TestDruckAbwarten(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	altAus := fehlerAusgabe
	var aus strings.Builder
	fehlerAusgabe = &aus
	t.Cleanup(func() { fehlerAusgabe = altAus })
	tor := make(chan struct{})
	gesendet := make(chan struct{}, 1)
	altV, altS := druckVorbereiten, druckSenden
	druckVorbereiten = func(context.Context, string, portal.Druckvorgabe) (portal.Druckwahl, error) {
		return portal.Druckwahl{Token: 1}, nil
	}
	druckSenden = func(context.Context, string, int, uint32) error { <-tor; gesendet <- struct{}{}; return nil }
	t.Cleanup(func() { druckVorbereiten, druckSenden = altV, altS })
	druckUeberTafel(t, l)
	frist := time.Now().Add(5 * time.Second)
	for l.e.druckDialogOffen() { // mit Frist: ein Mutant, der die Phase nie beendet, scheitert statt zu hängen
		if time.Now().After(frist) {
			t.Fatal("Druckdialog endet nicht")
		}
		time.Sleep(time.Millisecond)
	}
	mitFrist := func(frist time.Duration) { // ein Mutant, der falsch wartet, scheitert statt zu hängen
		t.Helper()
		fertig := make(chan struct{})
		go func() { l.e.druckAbwarten(frist); close(fertig) }()
		select {
		case <-fertig:
		case <-time.After(frist + 5*time.Second):
			t.Fatal("druckAbwarten hält die Frist nicht ein")
		}
	}
	mitFrist(20 * time.Millisecond) // zu kurz: Hinweis auf der Fehlerausgabe
	if !strings.Contains(aus.String(), "print job may be lost") {
		t.Errorf("Fehlerausgabe %q", aus.String())
	}
	l.e.druck.laeuft = true // noch einmal, diesmal mit Erfolg innerhalb der Frist
	aus.Reset()
	close(tor)
	mitFrist(5 * time.Second)
	if aus.Len() != 0 || l.e.druck.laeuft {
		t.Errorf("Fehlerausgabe %q, läuft %v", aus.String(), l.e.druck.laeuft)
	}
	select {
	case <-gesendet:
	case <-time.After(5 * time.Second):
		t.Fatal("nicht gesendet")
	}
	// Offener Dialog: kein Warten.
	block := make(chan struct{})
	druckVorbereiten = func(context.Context, string, portal.Druckvorgabe) (portal.Druckwahl, error) {
		<-block
		return portal.Druckwahl{}, portal.ErrAbgebrochen
	}
	druckUeberTafel(t, l)
	start := time.Now()
	l.e.druckAbwarten(5 * time.Second)
	if time.Since(start) > time.Second {
		t.Error("Zerstören wartete auf den offenen Dialog")
	}
	close(block)
	select { // die Goroutine endet, bevor die Nähte zurückgesetzt werden
	case <-l.e.druck.fertig:
	case <-time.After(5 * time.Second):
		t.Fatal("Druck-Goroutine endet nicht")
	}
}

// Kritik 3245c15 K-4: Budget, Abzug (Stand bei Strg+P), Kontext des Fensters, Titel ohne Aufnahme, Faktor des Originals.
func TestDruckenRandfaelle(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	a := &druckAttrappe{wahl: portal.Druckwahl{Token: 1}}
	mitDruckAttrappe(t, a)
	// Budget: über der Grenze wird nicht gedruckt.
	altP := pruefeBudget
	pruefeBudget = func(*document.Dokument) error { return errors.New("render: zu teuer") }
	druckeUndWarte(t, l)
	pruefeBudget = altP
	if len(a.titel) != 0 || !strings.Contains(l.e.meldung.Text, "too many or too large") {
		t.Errorf("Budget: Dialoge %d, Meldung %q", len(a.titel), l.e.meldung.Text)
	}
	// Titel ohne Aufnahme.
	l.e.titel = ""
	druckeUndWarte(t, l)
	if len(a.titel) != 1 || a.titel[0] != "Schnapp" {
		t.Errorf("Titel %v", a.titel)
	}
	erst := a.gesendet
	// Abzug: eine Änderung, während die Tafel noch rendert, gehört nicht in den Druck (das Rendern läuft in einer
	// Goroutine auf dem Abzug von Strg+P, nicht auf dem lebenden Dokument).
	tor := make(chan struct{})
	altR := druckRender
	druckRender = func(d *document.Dokument) (*image.NRGBA, error) { <-tor; return altR(d) }
	l.taste("P", key.ModShortcut)
	gr := l.e.s.D.Groesse()
	if _, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(0, 0), document.Pt(float64(gr.X), float64(gr.Y))),
		Fuellung: color.NRGBA{R: 255, A: 255}}); err != nil {
		t.Fatal(err)
	}
	close(tor)
	tafelDrucken(t, l)
	ende := time.Now().Add(5 * time.Second)
	for l.e.druck.laeuft && time.Now().Before(ende) {
		l.bild()
		time.Sleep(time.Millisecond)
	}
	druckRender = altR
	if !bytes.Equal(a.gesendet, erst) {
		t.Error("Druck trägt eine Änderung nach Strg+P (kein Abzug)")
	}
	altV := druckVorbereiten
	// Kontext: Schließen des Fensters beendet den offenen Dialog.
	ctx, abbruch := context.WithCancel(context.Background())
	l.e.exportCtx = ctx
	beendet := make(chan error, 1)
	druckVorbereiten = func(c context.Context, _ string, _ portal.Druckvorgabe) (portal.Druckwahl, error) {
		<-c.Done()
		beendet <- c.Err()
		return portal.Druckwahl{}, c.Err()
	}
	druckUeberTafel(t, l)
	abbruch()
	select {
	case err := <-beendet:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Kontext: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Schließen des Fensters beendet den Dialog nicht")
	}
	<-l.e.druck.fertig
	druckVorbereiten = altV
}

// Kritik 3245c15 K-4/K-5/K-8: Faktor aus dem Original, Ledger bleibt breit, riesiges Papier wird begrenzt.
func TestDruckSeiteGrenzen(t *testing.T) {
	if got := druckSeite(portal.Druckwahl{BreiteMM: 431.8, HoeheMM: 279.4}, false, 1); got.Breite < got.Hoehe {
		t.Errorf("Ledger hochkant gedreht: %+v", got)
	}
	got := druckSeite(portal.Druckwahl{BreiteMM: 1e4, HoeheMM: 1e4, RandMM: 3000}, false, 1)
	if got.Breite != pdf.MaxSeite || got.Rand != 0 {
		t.Errorf("riesiges Papier: %+v", got)
	}
	if err := pdf.SchreibeBild(io.Discard, image.NewNRGBA(image.Rect(0, 0, 4, 4)), got); err != nil {
		t.Errorf("Seite unbrauchbar: %v", err)
	}
	bild := image.NewNRGBA(image.Rect(0, 0, 3840, 2160))
	d, err := document.Neu(bild)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeZuschnitt(image.Rect(0, 0, 3840, 255)); err != nil {
		t.Fatal(err)
	}
	a := &druckAttrappe{wahl: portal.Druckwahl{BreiteMM: 5000, HoeheMM: 5000, Token: 1}}
	mitDruckAttrappe(t, a)
	if err := druckeDokument(context.Background(), d, "x", new(atomic.Bool), druckVorgabe{}, gerendert(t, d)); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(a.gesendet, []byte("q 1440 0 0 95.625 ")) { // 3840 px bei 192 dpi
		t.Errorf("Faktor: %q", a.gesendet[:min(len(a.gesendet), 400)])
	}
}

// Kritik 3245c15 K-6: Strg+P in der Texteingabe tut nichts (wie Strg+Umschalt+E); der Menüeintrag ist während eines
// Zugs oder Ladens grau mit Erklärung.
func TestDruckenTexteingabeUndGrau(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	a := &druckAttrappe{wahl: portal.Druckwahl{Token: 1}}
	mitDruckAttrappe(t, a)
	l.e.s.SetzeWerkzeug(canvas.WerkzeugText)
	l.e.s.Druecken(l.e.s.Abb.ZuFenster(document.Pt(10, 10)), canvas.TastePrimaer)
	l.e.s.Loslassen(l.e.s.Abb.ZuFenster(document.Pt(10, 10)))
	if !l.e.s.TextLaeuft() {
		t.Fatal("keine Texteingabe")
	}
	l.taste("P", key.ModShortcut)
	if l.e.druck.laeuft || len(a.titel) != 0 || l.e.dt.offen { // seit #445 öffnet Strg+P erst die Tafel (DR35)
		t.Error("Strg+P in der Texteingabe druckt oder öffnet die Drucktafel")
	}
	l.e.s.Esc()
	l.e.wechsel.laedt = true
	if grund := l.e.druckGrau(); !strings.Contains(grund, "current action") {
		t.Errorf("Laden: %q", grund)
	}
	l.e.wechsel.laedt = false
}

// K-7 (Kritik 88ed9135, ADR-0060): Die Ausrichtung richtet sich nach dem gedruckten Bild mit Effekten. Eine hohe
// Ansicht (90×100) mit langem Schatten nach rechts ist als Bild breiter als hoch (121×102): quer.
func TestDruckAusrichtungMitBildeffekten(t *testing.T) {
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 90, 100)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeBildeffekte(document.Bildeffekte{Schatten: document.Schatten{An: true, Winkel: 180, Laenge: 30,
		Farbe: color.NRGBA{A: 255}}}); err != nil {
		t.Fatal(err)
	}
	if g := d.EffektGroesse(); g != image.Pt(121, 102) {
		t.Fatalf("Effektgröße %v", g)
	}
	a := &druckAttrappe{wahl: portal.Druckwahl{Token: 1}}
	mitDruckAttrappe(t, a)
	var dialog atomic.Bool
	if err := druckeDokument(context.Background(), d, "t", &dialog, druckVorgabe{}, gerendert(t, d)); err != nil {
		t.Fatal(err)
	}
	if len(a.quer) != 1 || !a.quer[0] {
		t.Errorf("quer %v", a.quer)
	}
	// Gegenfall (V-3): eine breite Ansicht (100×90) mit langem Schatten nach unten ist als Bild hochkant (101×121).
	h, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 100, 90)))
	if err != nil {
		t.Fatal(err)
	}
	if err := h.SetzeBildeffekte(document.Bildeffekte{Schatten: document.Schatten{An: true, Winkel: 90, Laenge: 30,
		Farbe: color.NRGBA{A: 255}}}); err != nil {
		t.Fatal(err)
	}
	if g := h.EffektGroesse(); g.X >= g.Y {
		t.Fatalf("Effektgröße %v nicht hochkant", g)
	}
	if err := druckeDokument(context.Background(), h, "t", &dialog, druckVorgabe{}, gerendert(t, h)); err != nil {
		t.Fatal(err)
	}
	if len(a.quer) != 2 || a.quer[1] {
		t.Errorf("hochkant: quer %v", a.quer)
	}
}

// druckUeberTafel löst Strg+P aus und druckt aus der Tafel (Enter), ohne auf das Ergebnis zu warten — der einzige Weg
// zum Druckdialog (F-1531). Öffnet die Tafel nicht, scheitert der Test.
func druckUeberTafel(t *testing.T, l *menueLauf) {
	t.Helper()
	l.taste("P", key.ModShortcut)
	if !l.e.dt.offen {
		t.Fatalf("Drucktafel öffnet nicht: %q", l.e.druckGrau())
	}
	tafelDrucken(t, l)
	if !l.e.druck.laeuft {
		t.Fatal("Enter in der Tafel startet keinen Druck")
	}
}

// tafelDrucken wartet, bis die offene Drucktafel ihr Bild hat, und drückt Enter (Drucken). Ohne offene Tafel nichts.
func tafelDrucken(t *testing.T, l *menueLauf) {
	t.Helper()
	if !l.e.dt.offen {
		return
	}
	ende := time.Now().Add(10 * time.Second)
	for l.e.dt.vorlage == nil {
		if time.Now().After(ende) {
			t.Fatal("Vorschau der Drucktafel kommt nicht")
		}
		l.bild()
		time.Sleep(time.Millisecond)
	}
	l.taste(key.NameReturn, 0)
}

// druckSeite ist die Seite ohne Wahl der Tafel (ADR-0057 Punkt 3), nur noch für die Tests der Seitenrechnung:
// ohne Papier A4 nach dem Bild mit 10 mm Rand, sonst der Rand des Dialogs (F-1535: aus dem Produktivcode genommen).
func druckSeite(w portal.Druckwahl, bildQuer bool, faktor float64) pdf.Seite {
	v := druckVorgabe{papier: papierA4}
	if w.BreiteMM <= 0 || w.HoeheMM <= 0 {
		v.randMM = druckRandVorgabe
	}
	bild := image.Pt(1, 2)
	if bildQuer {
		bild = image.Pt(2, 1)
	}
	return druckSeiteMit(w, v, bild, faktor)
}

// gerendert ist das Bild, das die Drucktafel für d rendert (druckeDokument bekommt es immer fertig, F-1535).
func gerendert(t *testing.T, d *document.Dokument) image.Image {
	t.Helper()
	b, err := druckRender(d)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
