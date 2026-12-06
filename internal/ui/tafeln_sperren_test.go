// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Proben der Sitzungs-Kritik B zu Druck- und Exporttafel (Karten #445, #454, 05.12.2026), als Regressionstests
// übernommen (F-1525 bis F-1530).

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/export"
	"github.com/Andiministrator/schnapp/internal/portal"
	"github.com/Andiministrator/schnapp/internal/wlclip"
)

// B-1 (F-1525): Liest „New from clipboard“ noch, öffnet die Exporttafel nicht; nach dem Lesen wechselt die Aufnahme,
// und die Tafel öffnet danach mit der neuen.
func TestTafelWechselHinterExporttafel(t *testing.T) {
	l := neuerLeistenLauf(t, image.Pt(1200, 800), 3)
	t.Setenv("WAYLAND_SOCKET", "")
	var p bytes.Buffer
	_ = png.Encode(&p, image.NewNRGBA(image.Rect(0, 0, 9, 4)))
	tor := make(chan struct{})
	altL := liesZwischenablage
	liesZwischenablage = func(_ context.Context, wahl func([]string) string, _ int64) (wlclip.Gelesen, error) {
		<-tor // die Quelle der Zwischenablage ist langsam
		return wlclip.Gelesen{Typen: []string{wlclip.MIME}, Typ: wlclip.MIME, Daten: p.Bytes()}, nil
	}
	l.e.bib.Ablegen = func(*document.Dokument) (string, error) { return l.pfade[0], nil }

	l.taste("V", key.ModShortcut|key.ModShift) // New from clipboard
	if !l.e.einf.laeuft {
		close(tor)
		liesZwischenablage = altL
		t.Fatal("Lesen der Zwischenablage startet nicht")
	}
	l.taste("E", key.ModShortcut|key.ModShift)
	offenWaehrendLesen := l.e.ex.offen
	close(tor)
	l.warte(func() bool { return !l.e.einf.laeuft })
	l.ruhig()
	liesZwischenablage = altL // erst nach dem Ende der Goroutine (sonst Race mit dem Zurücksetzen)
	if offenWaehrendLesen {
		t.Error("Exporttafel öffnet, während die Zwischenablage gelesen wird")
	}
	l.taste("E", key.ModShortcut|key.ModShift)
	if !l.e.ex.offen || l.e.ex.d == nil || l.e.ex.d.AusgabeGroesse() != l.e.s.D.AusgabeGroesse() {
		t.Errorf("Tafel danach: offen %v", l.e.ex.offen)
	}
	l.taste(key.NameEscape, 0)
}

// B-1 (Druck, F-1525): Ein Wechsel hinter der offenen Drucktafel wird abgelehnt; kommt doch einer durch (uebernimm),
// schließt er die Tafel.
func TestTafelWechselHinterDrucktafel(t *testing.T) {
	l := neuerLeistenLauf(t, image.Pt(1200, 800), 3)
	mitDruckAttrappe(t, &druckAttrappe{})
	l.taste("P", key.ModShortcut)
	warteVorschau(t, l.menueLauf)
	if l.e.wechselAnfrage(l.pfade[0]) { // so ruft es einfuegenAbholen nach „New from clipboard“
		t.Error("Wechsel bei offener Drucktafel angenommen")
	}
	l.e.dt.offen = false // Sperre aus, Tafelzustand bleibt: uebernimm muss ihn abräumen
	l.e.dt.d = l.e.s.D
	if !l.e.wechselAnfrage(l.pfade[0]) {
		t.Fatal("Wechsel ohne Tafel nicht möglich")
	}
	l.ruhig()
	if l.e.dt.d != nil || l.e.dt.offen {
		t.Error("Wechsel lässt den Abzug der Drucktafel liegen")
	}
}

// B-3: „Automatic“ entscheidet für Dialog und Seite nach derselben Größe, der des gerenderten Bilds (druckeDokument
// und die Tafel geben sie weiter); bei 10 × 10 also hochkant.
func TestTafelAutomatikUneins(t *testing.T) {
	v := druckVorgabe{papier: papierA4, randMM: 10}
	bild := image.Pt(10, 10) // Ausgabeskala 10 % von 101 × 100
	vor := v.portal(bild)
	s := druckSeiteMit(portal.Druckwahl{}, v, bild, 1)
	if vor.Quer != (s.Breite > s.Hoehe) {
		t.Errorf("Dialog quer=%v, Seite %v × %v", vor.Quer, s.Breite, s.Hoehe)
	}
}

// B-4: Passt der Rand der Tafel nicht auf das Papier der Antwort, fällt er ganz weg statt begrenzt zu werden.
func TestTafelRandFaelltWeg(t *testing.T) {
	v := druckVorgabe{papier: papierA4, randMM: 40}
	s := druckSeiteMit(portal.Druckwahl{BreiteMM: 74, HoeheMM: 105}, v, image.Pt(400, 300), 1) // A7 im Dialog gewählt
	if s.Rand == 0 {
		t.Errorf("Rand 40 mm auf A7: Seite ohne jeden Rand %+v", s)
	}
	s = druckSeiteMit(portal.Druckwahl{BreiteMM: 210, HoeheMM: 297, RandMM: 200}, druckVorgabe{randMM: 10}, image.Pt(400, 300), 1)
	if s.Rand == 0 {
		t.Errorf("unsinniger Rand des Dialogs löscht auch den Rand der Tafel: %+v", s)
	}
}

// B-6: LC_ALL geht nach POSIX vor LC_PAPER.
func TestTafelPapierLCALL(t *testing.T) {
	m := map[string]string{"LC_ALL": "de_DE.UTF-8", "LC_PAPER": "en_US.UTF-8"}
	if got := papierVorgabe(func(k string) string { return m[k] }); got != papierA4 {
		t.Errorf("LC_ALL=de_DE, LC_PAPER=en_US: Papier %d, POSIX: LC_ALL gilt (A4)", got)
	}
	m = map[string]string{"LANG": "es_MX.UTF-8"}
	if got := papierVorgabe(func(k string) string { return m[k] }); got != papierLetter {
		t.Errorf("es_MX (Letter-Land nach CLDR/glibc): Papier %d", got)
	}
}

// Lücke: verspätete Kodierung einer alten Wahl (Zähler gen). Erwartet grün; kein Test im Repo deckt es.
func TestTafelAlteKodierungVerworfen(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	alt := exportKodierer
	t.Cleanup(func() { exportKodierer = alt })
	tor := make(chan struct{})
	erster := true
	exportKodierer = func(d *document.Dokument, b image.Image, f export.Format, w io.Writer, o export.Optionen) error {
		if erster {
			erster = false
			<-tor
		}
		return alt(d, b, f, w, o)
	}
	l.taste("E", key.ModShortcut|key.ModShift)
	ende := time.Now().Add(5 * time.Second)
	for !l.e.ex.laeuft && time.Now().Before(ende) {
		l.bild()
		time.Sleep(time.Millisecond)
	}
	l.e.ex.fokusAuf(ezFormat)
	l.taste(key.NameRightArrow, 0) // PNG → JPEG, das PNG kodiert noch
	close(tor)
	warteExport(t, l)
	if l.e.ex.kodiert.gen != l.e.ex.gen || l.e.ex.kodiert.klein == nil {
		t.Errorf("alte Kodierung angenommen: %+v gegen gen %d", l.e.ex.kodiert, l.e.ex.gen)
	}
	l.taste(key.NameEscape, 0)
}

// B-5: gemerkte JPEG-Qualität gilt still, wenn die Tafel PNG zeigt und der Dialog .jpg wählt.
func TestTafelQualitaetStill(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	ordner := t.TempDir()
	altD := exportDialog
	t.Cleanup(func() { exportDialog = altD })
	name := "a.jpg"
	exportDialog = func(context.Context, portal.Anfrage) (portal.Ergebnis, error) {
		return portal.Ergebnis{URI: "file://" + filepath.Join(ordner, name), Filter: -1}, nil
	}
	groesse := func() int64 {
		ende := time.Now().Add(5 * time.Second)
		for time.Now().Before(ende) {
			l.bild()
			if st, err := os.Stat(filepath.Join(ordner, name)); err == nil && !l.e.exportOffen {
				return st.Size()
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatalf("%s nicht geschrieben: %q", name, l.e.meldung.Text)
		return 0
	}
	// 1. Export: Tafel zeigt PNG (Qualität unsichtbar, Vorgabe 90), der Dialog wählt a.jpg.
	l.taste("E", key.ModShortcut|key.ModShift)
	warteExport(t, l)
	l.taste(key.NameReturn, 0)
	q90 := groesse()
	// 2. einmal JPEG mit Qualität 1 exportieren.
	name = "b.jpg"
	l.taste("E", key.ModShortcut|key.ModShift)
	warteExport(t, l)
	l.e.ex.fokusAuf(ezFormat)
	l.taste(key.NameRightArrow, 0)
	l.taste(key.NameTab, 0)
	l.tippe("1")
	warteExport(t, l)
	l.taste(key.NameReturn, 0)
	groesse()
	// 3. Tafel zurück auf PNG; der Dialog wählt wieder .jpg.
	name = "c.jpg"
	l.taste("E", key.ModShortcut|key.ModShift)
	warteExport(t, l)
	l.e.ex.fokusAuf(ezFormat)
	l.taste(key.NameLeftArrow, 0)
	if l.e.ex.v.format != export.PNG {
		t.Fatalf("Format %v", l.e.ex.v.format)
	}
	warteExport(t, l)
	l.e.ex.fokusAuf(ezExportieren) // Enter am Formatfeld öffnet seit ADR-0025 Nachtrag 8 die Liste
	l.taste(key.NameReturn, 0)
	if c := groesse(); c != q90 {
		t.Errorf("Tafel zeigte PNG ohne Qualitätsfeld; .jpg aus dem Dialog: %d Byte statt %d (Qualität 1 von vorher)", c, q90)
	}
}
