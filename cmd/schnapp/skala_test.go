// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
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

// skalaArbeitsdatei schreibt eine Arbeitsdatei 200×100 mit Ausgabeskala 50 % nach pfad.
func skalaArbeitsdatei(t *testing.T, pfad string) {
	t.Helper()
	d, err := document.Neu(testbild(200, 100, 3))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeSkala(document.SkalaProzent(50)); err != nil {
		t.Fatal(err)
	}
	sichtbar, err := render.Bild(d)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := fileformat.SchreibeArbeitsdatei(&b, d, sichtbar, fileformat.Metadaten{}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pfad, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func pngGroesse(t *testing.T, pfad string) image.Point {
	t.Helper()
	f, err := os.Open(pfad)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	c, err := png.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	return image.Pt(c.Width, c.Height)
}

// ADR-0059 Nachtrag 4 Punkt 1 (F-1231): --export --json meldet die Größe der geschriebenen Datei.
func TestExportJSONMitSkala(t *testing.T) {
	i18n.Setze(nil)
	dir := t.TempDir()
	quelle := filepath.Join(dir, "arbeit.png")
	skalaArbeitsdatei(t, quelle)
	ziel := filepath.Join(dir, "aus.png")
	code, aus, fehler := fuehre(t, keineMonitore, "--export="+ziel, "--json", quelle)
	var e ergebnis
	if code != exitOK || fehler != "" || json.Unmarshal([]byte(aus), &e) != nil {
		t.Fatalf("Code %d, aus %q, fehler %q", code, aus, fehler)
	}
	if g := pngGroesse(t, ziel); g != image.Pt(100, 50) || e.Width != g.X || e.Height != g.Y || e.Scale != 50 {
		t.Errorf("Datei %v, gemeldet %dx%d scale %v", g, e.Width, e.Height, e.Scale)
	}
}

// F-1231: library_read liefert das Bild in Ansichtspixeln (die Koordinaten von annotate) und nennt die Skala; export
// meldet die Größe der geschriebenen Datei; library_search nennt die Ansicht wie library_read (F-1237).
func TestMcpSkala(t *testing.T) {
	l := neuerMcpLauf(t)
	d, err := document.Neu(testbild(200, 100, 3))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeSkala(document.SkalaProzent(50)); err != nil {
		t.Fatal(err)
	}
	sichtbar, _ := render.Bild(d)
	eint, err := library.Neu(l.orte).Ablegen(d, sichtbar, fileformat.Metadaten{Erstellt: zeitAus(t, "2026-11-01T10:00:00Z")})
	if err != nil {
		t.Fatal(err)
	}
	pfad := filepath.Join(l.orte.Ablage, filepath.FromSlash(eint.Pfad))
	l.agenten.Bibliothek = true
	r := l.rufe(t, "library_read", `{"path":"`+pfad+`"}`)
	if r.Fehler {
		t.Fatal(text(r))
	}
	var e ergebnis
	if err := json.Unmarshal([]byte(text(r)), &e); err != nil || e.Width != 200 || e.Height != 100 || e.Scale != 50 {
		t.Errorf("library_read: %s", text(r))
	}
	if b := bild(t, r); b == nil || b.Bounds().Size() != image.Pt(200, 100) {
		t.Errorf("Bild in Ansichtspixeln erwartet: %v", b)
	}
	if s := text(l.rufe(t, "library_search", `{}`)); !strings.Contains(s, `"width":200,"height":100`) {
		t.Errorf("library_search: %s", s)
	}
	ziel := filepath.Join(l.heim, "ziel.png")
	x := l.rufe(t, "export", `{"file":"`+pfad+`","target":"`+ziel+`"}`)
	if x.Fehler {
		t.Fatal(text(x))
	}
	var ex ergebnis
	if err := json.Unmarshal([]byte(text(x)), &ex); err != nil || ex.Width != 100 || ex.Height != 50 || ex.Scale != 50 ||
		pngGroesse(t, ziel) != image.Pt(100, 50) {
		t.Errorf("export: %s, Datei %v", text(x), pngGroesse(t, ziel))
	}
}

// F-1236: Die Werkzeugbeschreibungen, die ein Agent liest, nennen den richtigen Koordinatenraum: annotate verweist auf
// library_read (100 %), nicht auf die Größe von export.
func TestMcpBeschreibungenSkala(t *testing.T) {
	l := neuerMcpLauf(t)
	besch := map[string]string{}
	for _, w := range l.an.werkzeuge() {
		besch[w.Name] = w.Beschreibung
	}
	if b := besch["annotate"]; strings.Contains(b, "as export reports") || !strings.Contains(b, "library_read") {
		t.Errorf("annotate: %s", b)
	}
	if b := besch["library_read"]; !strings.Contains(b, "100 %") || !strings.Contains(b, "scale") {
		t.Errorf("library_read: %s", b)
	}
	if b := besch["export"]; !strings.Contains(b, "scale") {
		t.Errorf("export: %s", b)
	}
}
