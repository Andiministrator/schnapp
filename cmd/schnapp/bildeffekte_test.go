// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/fileformat"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/library"
	"github.com/Andiministrator/schnapp/internal/render"
)

// effektTestDok ist ein 200×100-Bild mit Rahmen 4 und hartem Schatten nach rechts unten: Versatz (4, 4) in einer
// 213×113 großen Datei (Rahmen −4…204, Schatten 0…208 ± 1, also −4…209).
func effektTestDok(t *testing.T, skala int) *document.Dokument {
	t.Helper()
	d, err := document.Neu(testbild(200, 100, 3))
	if err != nil {
		t.Fatal(err)
	}
	e := document.Bildeffekte{Rahmen: 4, RahmenFarbe: color.NRGBA{A: 255},
		Schatten: document.Schatten{An: true, Winkel: 135, Laenge: 6, Farbe: color.NRGBA{A: 128}}}
	if err := d.SetzeBildeffekte(e); err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeSkala(document.SkalaProzent(skala)); err != nil {
		t.Fatal(err)
	}
	return d
}

// ADR-0060 Punkt 6: --export --json meldet die Größe der Datei mit Effekten und den Versatz der Ansicht darin.
func TestExportJSONMitBildeffekten(t *testing.T) {
	i18n.Setze(nil)
	dir := t.TempDir()
	quelle := filepath.Join(dir, "arbeit.png")
	d := effektTestDok(t, 100)
	sichtbar, err := render.Bild(d)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := fileformat.SchreibeArbeitsdatei(&b, d, sichtbar, fileformat.Metadaten{}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(quelle, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	ziel := filepath.Join(dir, "aus.png")
	code, aus, fehler := fuehre(t, keineMonitore, "--export="+ziel, "--json", quelle)
	var e ergebnis
	if code != exitOK || fehler != "" || json.Unmarshal([]byte(aus), &e) != nil {
		t.Fatalf("Code %d, aus %q, fehler %q", code, aus, fehler)
	}
	g := pngGroesse(t, ziel)
	if g != d.EffektGroesse() || g == d.Groesse() || e.Width != g.X || e.Height != g.Y || e.Scale != 0 {
		t.Errorf("Datei %v, gemeldet %dx%d scale %v", g, e.Width, e.Height, e.Scale)
	}
	if e.Offset == nil || *e.Offset != [2]int{4, 4} || e.EffectSize == nil || *e.EffectSize != [2]int{g.X, g.Y} {
		t.Errorf("offset %v, effect_size %v in %s", e.Offset, e.EffectSize, aus)
	}
	// Ohne Effekte kein offset.
	if strings.Contains(string(mustJSON(t, exportErgebnis("/x", effektTestDok(t, 100)))), "offset") == false {
		t.Error("mit Effekten fehlt offset")
	}
	ohne, _ := document.Neu(testbild(4, 4, 1))
	if s := string(mustJSON(t, exportErgebnis("/x", ohne))); strings.Contains(s, "offset") {
		t.Errorf("ohne Effekte: %s", s)
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// ADR-0060 Punkt 6: MCP export meldet Dateigröße, Skala und Versatz; library_read bleibt bei der Ansicht ohne Effekte.
func TestMcpBildeffekte(t *testing.T) {
	l := neuerMcpLauf(t)
	d := effektTestDok(t, 50)
	sichtbar, _ := render.Bild(d)
	eint, err := library.Neu(l.orte).Ablegen(d, sichtbar, fileformat.Metadaten{Erstellt: zeitAus(t, "2026-11-01T10:00:00Z")})
	if err != nil {
		t.Fatal(err)
	}
	pfad := filepath.Join(l.orte.Ablage, filepath.FromSlash(eint.Pfad))
	l.agenten.Bibliothek = true
	r := l.rufe(t, "library_read", `{"path":"`+pfad+`"}`)
	if b := bild(t, r); r.Fehler || b == nil || b.Bounds().Size() != image.Pt(200, 100) {
		t.Errorf("library_read: %s", text(r))
	}
	ziel := filepath.Join(l.heim, "ziel.png")
	x := l.rufe(t, "export", `{"file":"`+pfad+`","target":"`+ziel+`"}`)
	if x.Fehler {
		t.Fatal(text(x))
	}
	var ex ergebnis
	a := d.AusgabeGroesse()
	if err := json.Unmarshal([]byte(text(x)), &ex); err != nil || ex.Width != a.X || ex.Height != a.Y || ex.Scale != 50 ||
		ex.Offset == nil || *ex.Offset != [2]int{4, 4} || pngGroesse(t, ziel) != a ||
		ex.EffectSize == nil || *ex.EffectSize != [2]int{d.EffektGroesse().X, d.EffektGroesse().Y} {
		t.Errorf("export: %s, Datei %v, soll %v", text(x), pngGroesse(t, ziel), a)
	}
	besch := ""
	for _, w := range l.an.werkzeuge() {
		if w.Name == "export" {
			besch = w.Beschreibung
		}
	}
	if !strings.Contains(besch, "offset") || !strings.Contains(besch, "effect_size[1] / height") {
		t.Errorf("export-Beschreibung ohne offset: %s", besch)
	}
}

// V-1 (Verify b85c80e): Ein Schatten nach rechts unten, dessen Unschärfe nicht über den Versatz reicht, vergrößert das
// Bild nur rechts und unten — Versatz (0, 0). offset und effect_size stehen trotzdem.
func TestExportErgebnisSchattenOhneVersatz(t *testing.T) {
	d, err := document.Neu(testbild(200, 100, 3))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeBildeffekte(document.Bildeffekte{Schatten: document.Schatten{An: true, Winkel: 135, Laenge: 6,
		Weich: 2, Farbe: color.NRGBA{A: 255}}}); err != nil {
		t.Fatal(err)
	}
	if d.EffektVersatz() != (image.Point{}) || d.EffektGroesse() != image.Pt(208, 108) {
		t.Fatalf("Versatz %v, Effektgröße %v", d.EffektVersatz(), d.EffektGroesse())
	}
	e := exportErgebnis("/x", d)
	if e.Offset == nil || *e.Offset != [2]int{0, 0} || e.EffectSize == nil || *e.EffectSize != [2]int{208, 108} {
		t.Errorf("offset %v, effect_size %v", e.Offset, e.EffectSize)
	}
}
