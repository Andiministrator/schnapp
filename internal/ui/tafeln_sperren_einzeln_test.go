// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/export"
	"github.com/Andiministrator/schnapp/internal/portal"
)

// Jede Sperre der Tafeln für sich (ADR-0057 Nachtrag 3 Punkt 1, F-1525): Die Sperren sichern sich gegenseitig, der
// Ablauftest in tafeln_sperren_test.go fängt deshalb keine einzelne. Hier wirkt jede allein.
func TestTafelSperrenEinzeln(t *testing.T) {
	e := testEditor(t)
	geladen := 0
	e.bib = &Anbindung{Oeffnen: func(string) (Geoeffnet, error) { geladen++; return Geoeffnet{}, nil }}
	for _, f := range []struct {
		name  string
		offen func()
	}{
		{"Drucktafel", func() { e.dt.offen = true }},
		{"Exporttafel", func() { e.ex.offen = true }},
	} {
		e.dt.offen, e.ex.offen = false, false
		f.offen()
		// Wechsel hinter der Tafel: abgelehnt.
		if e.wechselAnfrage(filepath.Join(t.TempDir(), "andere.png")) {
			t.Errorf("%s: Wechsel angenommen", f.name)
		}
		// Antwort des Einfügens wartet hinter der Tafel (wird nicht abgeholt).
		ch := make(chan einfuegeErgebnis, 1)
		ch <- einfuegeErgebnis{neu: true, pfad: "/x/neu.png", gelesen: true}
		e.einf.laeuft, e.einf.antwort = true, ch
		e.einfuegenAbholen()
		if len(ch) != 1 || !e.einf.laeuft {
			t.Errorf("%s: Antwort des Einfügens abgeholt", f.name)
		}
		e.einf.laeuft, e.einf.antwort = false, nil
	}
	e.dt.offen, e.ex.offen = false, false
	// Ein laufendes Lesen der Zwischenablage sperrt das Öffnen beider Tafeln.
	e.einf.laeuft = true
	if e.druckGrau() == "" || e.exportGrau() == "" {
		t.Errorf("laufendes Lesen sperrt nicht: Druck %q, Export %q", e.druckGrau(), e.exportGrau())
	}
	e.einf.laeuft = false
	if geladen != 0 {
		t.Errorf("%d-mal geladen", geladen)
	}
}

// ADR-0025 Nachtrag 6 Punkt 1 (F-1526): Mit Auftrag der Tafel schreibt der Export deren Bild, nicht den Stand des
// Fensters.
func TestExportSchreibtDasBildDerTafel(t *testing.T) {
	e := testEditor(t)
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 7, 5)))
	if err != nil {
		t.Fatal(err)
	}
	e.exAuftrag = &exportAuftrag{d: d, bild: image.NewNRGBA(image.Rect(0, 0, 7, 5)), v: exportVorgabe{format: export.PNG, qualitaet: 90}}
	ziel := filepath.Join(t.TempDir(), "x.png")
	e.exportFertig(exportErgebnis{ergebnis: portal.Ergebnis{URI: "file://" + ziel, Filter: 0}})
	f, err := os.Open(ziel)
	if err != nil {
		t.Fatalf("nicht geschrieben: %v (%+v)", err, e.meldung)
	}
	defer f.Close()
	c, err := png.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	if g := e.s.D.AusgabeGroesse(); c.Width != 7 || c.Height != 5 || g == image.Pt(7, 5) {
		t.Errorf("geschrieben %d × %d, Fenster %v (Soll das Bild der Tafel 7 × 5)", c.Width, c.Height, g)
	}
	if e.exAuftrag != nil {
		t.Error("Auftrag nicht verbraucht")
	}
}
