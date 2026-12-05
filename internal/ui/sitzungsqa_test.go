// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"context"
	"image"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/portal"
)

// Tests aus der Sitzungs-QA vom 30.11.2026 (Q-1 bis Q-4): Verdrahtung von druckAbwarten, eine Dialogsperre für alle
// Dateidialoge, Grau-Zustände und Meldungen beim Anhalten.

// Q-1: zerstoert speichert zuerst und wartet danach auf einen bestätigten Druck; was nicht mehr hinausgeht, steht auf
// der Fehlerausgabe.
func TestZerstoertSpeichertVorDemDruck(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	altAus := fehlerAusgabe
	var aus strings.Builder
	fehlerAusgabe = &aus
	tor := make(chan struct{})
	altV, altS, altF := druckVorbereiten, druckSenden, druckFrist
	druckVorbereiten = func(context.Context, string, portal.Druckvorgabe) (portal.Druckwahl, error) {
		return portal.Druckwahl{Token: 1}, nil
	}
	druckSenden = func(context.Context, string, int, uint32) error { <-tor; return nil }
	druckFrist = 50 * time.Millisecond
	t.Cleanup(func() { fehlerAusgabe, druckVorbereiten, druckSenden, druckFrist = altAus, altV, altS, altF })
	druckUeberTafel(t, l)
	frist := time.Now().Add(5 * time.Second)
	for l.e.druckDialogOffen() {
		if time.Now().After(frist) {
			t.Fatal("Druckdialog endet nicht")
		}
		time.Sleep(time.Millisecond)
	}
	if _, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(1, 1), document.Pt(5, 5))}); err != nil {
		t.Fatal(err)
	}
	gespeichert := false
	l.e.speichern = func(*document.Dokument) (Gespeichert, error) {
		if strings.Contains(aus.String(), "print job may be lost") {
			t.Error("auf den Druck gewartet, bevor notgespeichert wurde")
		}
		gespeichert = true
		return Gespeichert{}, nil
	}
	fertig := l.e.druck.fertig
	_ = l.e.zerstoert(nil)
	if !gespeichert || !strings.Contains(aus.String(), "print job may be lost") {
		t.Errorf("gespeichert %v, Fehlerausgabe %q", gespeichert, aus.String())
	}
	close(tor)
	select {
	case <-fertig:
	case <-time.After(5 * time.Second):
		t.Fatal("Druck-Goroutine endet nicht")
	}
}

// Q-2/Q-3: Mit Bibliothek — solange irgendein Dateidialog offen ist (Ordner, Druck), öffnen Öffnen, Export, Speichern
// unter und Export mehrerer keinen weiteren, und ihre Einträge sind grau, auch im Kontextmenü.
func TestEinDateidialogZugleich(t *testing.T) {
	l := bibLauf(t, 3)
	l.bibRuhig()
	var weitere int
	attrappe := func(context.Context, portal.Anfrage) (portal.Ergebnis, error) {
		weitere++
		return portal.Ergebnis{}, portal.ErrAbgebrochen
	}
	altE, altU, altO, altM := exportDialog, unterDialog, oeffnenDialog, mehrExportDialog
	exportDialog, unterDialog, oeffnenDialog, mehrExportDialog = attrappe, attrappe, attrappe, attrappe
	t.Cleanup(func() { exportDialog, unterDialog, oeffnenDialog, mehrExportDialog = altE, altU, altO, altM })
	for _, f := range []struct {
		name   string
		setze  func(bool)
		pruefe func() bool
	}{
		{"Ordnerdialog", func(an bool) { l.e.mexp.dialog = an }, func() bool { return l.e.mexp.dialog }},
		{"Öffnen", func(an bool) { l.e.oeffnenOffen = an }, func() bool { return l.e.oeffnenOffen }},
		{"Export", func(an bool) { l.e.exportOffen = an }, func() bool { return l.e.exportOffen }},
	} {
		f.setze(true)
		if f.name != "Öffnen" {
			l.e.oeffnenStarten()
		}
		if f.name != "Export" {
			l.e.exportStarten()
		}
		l.e.speichernUnterStarten()
		if f.name != "Ordnerdialog" {
			l.e.exportMehrereStarten([]string{l.rel(0)})
		}
		if g := l.e.exportMehrereGrau(); f.name != "Ordnerdialog" && !strings.Contains(g, "file dialog") {
			t.Errorf("%s: Export mehrerer %q", f.name, g)
		}
		for _, en := range l.e.menueEintraegeRoh(menueDatei) {
			if (en.akt == aktOeffnen || en.akt == aktSpeichernUnter || en.akt == aktExport || en.akt == aktDrucken) && en.an {
				t.Errorf("%s: %s an", f.name, en.text)
			}
		}
		if g := l.e.druckGrau(); !strings.Contains(g, "file dialog") {
			t.Errorf("%s: Drucken %q", f.name, g)
		}
		f.setze(false)
		if l.e.dateidialogOffen() {
			t.Errorf("%s: noch ein Dialog offen (Öffnen %v, Export %v, Unter %v, Ordner %v)", f.name, l.e.oeffnenOffen,
				l.e.exportOffen, l.e.unter.offen, l.e.mexp.dialog)
		}
	}
	if weitere != 0 {
		t.Errorf("%d weitere Dialoge aufgegangen", weitere)
	}
	// Druckdialog offen: Öffnen sperrt (mit Bibliothek, Q-2).
	l.e.druck.laeuft = true
	l.e.druck.dialog = new(atomic.Bool)
	l.e.druck.dialog.Store(true)
	l.e.oeffnenStarten()
	if l.e.oeffnenOffen || weitere != 0 || !strings.Contains(l.e.exportMehrereGrau(), "file dialog") {
		t.Errorf("Druckdialog: Öffnen %v, weitere %d, mehrere %q", l.e.oeffnenOffen, weitere, l.e.exportMehrereGrau())
	}
	l.e.druck.laeuft = false
}

// Q-4: Drucken ist während eines Zugs grau; ein Zug beim Eintreffen der Ordnerwahl verhindert den Export mehrerer.
func TestGrauWaehrendEinesZugs(t *testing.T) {
	l := bibLauf(t, 3)
	ordner := t.TempDir()
	tor := make(chan struct{})
	alt := mehrExportDialog
	mehrExportDialog = func(context.Context, portal.Anfrage) (portal.Ergebnis, error) {
		<-tor
		return portal.Ergebnis{URI: "file://" + ordner}, nil
	}
	t.Cleanup(func() { mehrExportDialog = alt })
	l.taste("L", key.ModShortcut|key.ModShift) // Ansicht zu, damit die Leinwand Züge annimmt
	l.e.s.SetzeWerkzeug(canvas.WerkzeugKasten)
	l.e.s.Druecken(l.e.s.Abb.ZuFenster(document.Pt(2, 2)), canvas.TastePrimaer)
	l.e.s.Ziehen(l.e.s.Abb.ZuFenster(document.Pt(20, 20)))
	if !l.e.s.Zieht() {
		t.Fatal("kein Zug")
	}
	if g := l.e.druckGrau(); !strings.Contains(g, "current action") {
		t.Errorf("Drucken im Zug: %q", g)
	}
	l.e.exportMehrereStarten([]string{l.rel(0)})
	close(tor)
	l.warte(func() bool { return !l.e.mexp.dialog })
	if l.e.mexp.laeuft || !strings.Contains(l.e.meldung.Text, "finish the current action") {
		t.Errorf("Export im Zug: läuft %v, Meldung %q", l.e.mexp.laeuft, l.e.meldung.Text)
	}
	l.e.s.Abbrechen()
}

// Q-4 (A17): Esc während der Schlagworte vieler lässt eine haltende Meldung stehen.
func TestSchlagworteVieleEscLaesstHaltendeMeldung(t *testing.T) {
	l, tor, _, _ := schlagworteViele(t, false)
	l.e.meldeHaltend(haltVerwerfen, "Speichern gescheitert", true)
	l.taste(key.NameEscape, 0)
	if !l.e.bibl.abbruch.Load() || l.e.meldungHaelt != haltVerwerfen || l.e.meldung.Text != "Speichern gescheitert" {
		t.Errorf("angehalten %v, hält %v, Meldung %q", l.e.bibl.abbruch.Load(), l.e.meldungHaelt, l.e.meldung.Text)
	}
	tor <- struct{}{}
	l.bibRuhig()
}
