// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"context"
	"image"
	"strings"
	"testing"
	"time"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/export"
	"github.com/Andiministrator/schnapp/internal/portal"
)

// warteExport wartet, bis die Tafel gerendert und kodiert hat.
func warteExport(t *testing.T, l *menueLauf) {
	t.Helper()
	ende := time.Now().Add(10 * time.Second)
	for l.e.ex.vorlage == nil || l.e.ex.kodiert == nil {
		if time.Now().After(ende) {
			t.Fatal("Exportvorschau kommt nicht")
		}
		l.bild()
		time.Sleep(time.Millisecond)
	}
	l.setle()
}

// ADR-0025 Nachtrag 5 Punkte 1 bis 3: Strg+Umschalt+E öffnet erst die Tafel; Format und Qualität ändern die
// Dateigröße; „Export…“ öffnet den Dialog mit dem gewählten Filter und der Endung; Esc schließt ohne Dialog.
func TestExporttafelAblauf(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	var anfragen []portal.Anfrage
	alt := exportDialog
	exportDialog = func(_ context.Context, a portal.Anfrage) (portal.Ergebnis, error) {
		anfragen = append(anfragen, a)
		return portal.Ergebnis{}, portal.ErrAbgebrochen
	}
	t.Cleanup(func() { exportDialog = alt })
	l.e.titel = "aufnahme.png"

	l.taste("E", key.ModShortcut|key.ModShift)
	if !l.e.ex.offen || l.e.exportOffen || len(anfragen) != 0 {
		t.Fatalf("Tafel %v, Dialog %v", l.e.ex.offen, l.e.exportOffen)
	}
	warteExport(t, l)
	png := l.e.ex.kodiert.bytes
	if png <= 0 {
		t.Fatalf("PNG-Größe %d", png)
	}
	l.taste(key.NameEscape, 0)
	if l.e.ex.offen || len(anfragen) != 0 {
		t.Fatal("Esc öffnet einen Dialog oder lässt die Tafel offen")
	}

	l.taste("E", key.ModShortcut|key.ModShift)
	warteExport(t, l)
	l.e.ex.fokusAuf(ezFormat)
	l.taste(key.NameRightArrow, 0) // PNG → JPEG
	warteExport(t, l)
	if l.e.ex.v.format != export.JPG || l.e.ex.kodiert.gen != l.e.ex.gen || l.e.ex.kodiert.klein == nil {
		t.Fatalf("Format %v, Kodierung %+v", l.e.ex.v.format, l.e.ex.kodiert)
	}
	q90 := l.e.ex.kodiert.bytes
	l.taste(key.NameTab, 0) // Qualität
	l.tippe("1")
	l.tippe("0")
	if l.e.ex.v.qualitaet != 10 {
		t.Fatalf("Qualität %d", l.e.ex.v.qualitaet)
	}
	warteExport(t, l)
	if q10 := l.e.ex.kodiert.bytes; q10 >= q90 {
		t.Errorf("Qualität 10 nicht kleiner: %d gegen %d", q10, q90)
	}
	l.taste(key.NameReturn, 0)
	ende := time.Now().Add(5 * time.Second)
	for len(anfragen) == 0 && time.Now().Before(ende) {
		l.bild()
		time.Sleep(time.Millisecond)
	}
	if len(anfragen) != 1 || anfragen[0].Aktuell != int(export.JPG) || !strings.HasSuffix(anfragen[0].Dateiname, ".jpg") {
		t.Fatalf("Dialog %+v", anfragen)
	}
	if l.e.ex.offen {
		t.Error("Tafel bleibt offen")
	}
	// Die Wahl bleibt im Fenster.
	l.setle()
	l.taste("E", key.ModShortcut|key.ModShift)
	if l.e.ex.v.format != export.JPG || l.e.ex.v.qualitaet != 10 {
		t.Errorf("gemerkt %+v", l.e.ex.v)
	}
	l.taste(key.NameEscape, 0)
}

// Qualität außerhalb 1 bis 100 sperrt; Größenangaben.
func TestExporttafelQualitaetUndGroesse(t *testing.T) {
	var x exportTafel
	x.gesetzt, x.v = true, exportVorgabe{format: export.JPG, qualitaet: 90}
	x.vorlage = &druckVorschau{bild: image.NewNRGBA(image.Rect(0, 0, 2, 2))}
	x.fokusAuf(ezQualitaet)
	x.tippe("0")
	if x.bereit() {
		t.Error("Qualität 0 gilt")
	}
	x.taste(key.NameUpArrow, key.ModShift)
	if x.v.qualitaet != 100 || x.qText != "100" || !x.bereit() { // vom geltenden Wert 90 aus: +10
		t.Errorf("Qualität %d, Text %q", x.v.qualitaet, x.qText)
	}
	for n, soll := range map[int]string{999: "999 B", 12_400: "12 kB", 2_345_678: "2.3 MB"} {
		if got := groesseText(n); got != soll {
			t.Errorf("%d: %q, Soll %q", n, got, soll)
		}
	}
}

// ADR-0068 Nachtrag 1 Punkt 2, ADR-0025 Nachtrag 8 Punkt 3: WebP in der Exporttafel — Kästchen „Lossless“ an als
// Voreinstellung (kein Qualitätsfeld); aus zeigt Wertfeld und Regler mit 90, Ziffern und Pfeile setzen die Qualität,
// das Kästchen merkt sie über das Ein- und Ausschalten; sie gilt nur, wenn auch WebP geschrieben wird.
func TestExporttafelWebP(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.taste("E", key.ModShortcut|key.ModShift)
	ex := &l.e.ex
	warteExport(t, l)
	ex.fokusAuf(ezFormat)
	for i := 0; ex.v.format != export.WEBP && i < len(export.Formate); i++ {
		l.taste(key.NameRightArrow, 0)
	}
	if ex.v.format != export.WEBP || !ex.schalterAn() || ex.rahmen[ezSchalter].Empty() || !ex.rahmen[ezQualitaet].Empty() ||
		!ex.regler.Empty() || ex.mitQualitaet() {
		t.Fatalf("WebP: %v, Kästchen %v, Qualität %v, Regler %v", ex.v.format, ex.rahmen[ezSchalter], ex.rahmen[ezQualitaet], ex.regler)
	}
	warteExport(t, l)
	if ex.kodiert.err != nil || ex.kodiert.bytes <= 0 || ex.kodiert.klein != nil {
		t.Errorf("verlustfrei: %+v", ex.kodiert)
	}
	verlustfrei := ex.kodiert.bytes
	l.taste(key.NameTab, 0) // Kästchen
	l.taste(key.NameSpace, 0)
	if ex.ziel != ezSchalter || ex.v.webp != 90 || ex.qText != "90" || ex.rahmen[ezQualitaet].Empty() || ex.regler.Empty() {
		t.Fatalf("Lossless aus: Ziel %d, %d %q, Zeile %v, Regler %v", ex.ziel, ex.v.webp, ex.qText, ex.rahmen[ezQualitaet], ex.regler)
	}
	l.taste(key.NameTab, 0) // Qualität
	l.taste(key.NameDownArrow, 0)
	if ex.v.webp != 89 || ex.qText != "89" {
		t.Errorf("↓: %d %q", ex.v.webp, ex.qText)
	}
	l.taste(key.NameEnd, 0)
	l.taste(key.NameUpArrow, 0)
	if ex.v.webp != 100 || ex.schalterAn() {
		t.Errorf("über 100: %d, verlustfrei %v", ex.v.webp, ex.schalterAn())
	}
	l.tippe("5")
	l.tippe("0")
	if ex.v.webp != 50 || !ex.bereit() {
		t.Fatalf("Tippen: %d, bereit %v", ex.v.webp, ex.bereit())
	}
	warteExport(t, l)
	if ex.kodiert.err != nil || ex.kodiert.klein == nil || ex.kodiert.bytes == verlustfrei {
		t.Errorf("mit Qualität 50: %+v, verlustfrei %d B", ex.kodiert, verlustfrei)
	}
	a := &exportAuftrag{v: ex.v}
	if a.optionen(export.WEBP, false).WebPQualitaet != 50 || a.optionen(export.PNG, false).WebPQualitaet != 0 {
		t.Error("Qualität des WebP gilt nicht nur für WebP")
	}
	if (&exportAuftrag{v: exportVorgabe{format: export.PNG, webp: 50}}).optionen(export.WEBP, false).WebPQualitaet != 0 {
		t.Error("Tafel zeigte PNG, Dialog wählt WebP: nicht verlustfrei")
	}
	// Das Kästchen schaltet zurück auf verlustfrei und merkt die 50.
	l.taste(key.NameTab, key.ModShift)
	l.taste(key.NameSpace, 0)
	if ex.v.webp != 0 || !ex.schalterAn() || !ex.rahmen[ezQualitaet].Empty() || !ex.bereit() {
		t.Errorf("Lossless an: %d, Zeile %v", ex.v.webp, ex.rahmen[ezQualitaet])
	}
	if o := (&exportAuftrag{v: ex.v}).optionen(export.WEBP, false); o.WebPQualitaet != 0 {
		t.Errorf("verlustfrei mit Qualität %d", o.WebPQualitaet)
	}
	l.taste(key.NameSpace, 0)
	if ex.v.webp != 50 || ex.qText != "50" {
		t.Errorf("gemerkte Qualität: %d %q", ex.v.webp, ex.qText)
	}
	l.taste(key.NameEscape, 0)
}

// ADR-0068 Nachtrag 1 Punkt 2: Export mehrerer kennt „webp“ (verlustfrei).
func TestFormatAusWebP(t *testing.T) {
	if f := formatAus(map[string]string{formatAuswahl: "webp"}); f != export.WEBP || formatName(export.WEBP) != "WebP" {
		t.Errorf("webp → %v, Name %q", f, formatName(export.WEBP))
	}
}
