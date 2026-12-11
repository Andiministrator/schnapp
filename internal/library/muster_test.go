// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"errors"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/fileformat"
)

// ADR-0016 Nachtrag 13 Punkt 3: Platzhalter, Unterordner, Voreinstellung wie das bisherige Schema.
func TestMusterName(t *testing.T) {
	zeit := time.Date(2026, 12, 1, 9, 5, 7, 0, time.UTC)
	for _, f := range []struct {
		muster       string
		n            int
		ordner, name string
	}{
		{"", 1, "2026-12", "2026-12-01_09-05-07.png"},
		{"", 3, "2026-12", "2026-12-01_09-05-07-3.png"},
		{VorgabeMuster, 2, "2026-12", "2026-12-01_09-05-07-2.png"},
		{"Bildschirmfoto {date} {hour}.{minute}.{second}", 1, "", "Bildschirmfoto 2026-12-01 09.05.07.png"},
		{"{year}/{month}/{day}/shot-{n}", 1, "2026/12/01", "shot-1.png"},
		{"{year}/{month}/{day}/shot-{n}", 12, "2026/12/01", "shot-12.png"},
		{"aufnahme.PNG", 2, "", "aufnahme-2.png"},
		{"agents", 1, "", "agents.png"}, // nur als Dateiname: kein Ordner der Agenten
		{"ä {time}", 1, "", "ä 09-05-07.png"},
	} {
		m, err := LeseMuster(f.muster)
		if err != nil {
			t.Errorf("%q: %v", f.muster, err)
			continue
		}
		if o, n := m.Name(zeit, f.n); o != f.ordner || n != f.name {
			t.Errorf("%q, %d: %q %q, erwartet %q %q", f.muster, f.n, o, n, f.ordner, f.name)
		}
	}
}

func TestMusterUngueltig(t *testing.T) {
	for _, s := range []string{
		"/{date}", "{date}/", "a//b", "{datum}", "{date", "date}", "a}{b", "a\\b", "a\tb", "a\nb",
		".versteckt", "a/.b", "agents/{date}", "{n}/{date}", "a/b/c/d/e", strings.Repeat("x", 201),
		"{}", "{{date}}",
	} {
		if _, err := LeseMuster(s); !errors.Is(err, ErrMuster) {
			t.Errorf("%q: %v, erwartet ErrMuster", s, err)
		}
	}
	if _, err := LeseMuster(strings.Repeat("x", 200) + "/" + strings.Repeat("y", 200)); err != nil {
		t.Errorf("200 Bytes je Stufe: %v", err)
	}
}

// Nachtrag 13 Punkte 1 und 2: Ordner der Ablage, eigener Index je Ordner, verbotene Orte.
func TestOrteMit(t *testing.T) {
	heim := "/heim/nutzer"
	env := func(k string) string {
		if k == "HOME" {
			return heim
		}
		return ""
	}
	vor, err := OrteAus(env)
	if err != nil {
		t.Fatal(err)
	}
	o, err := OrteMit(env, "", "")
	if err != nil || o != vor {
		t.Fatalf("Voreinstellung: %+v %v", o, err)
	}
	// Der voreingestellte Ordner ausdrücklich: dieselben Dateien wie ohne Einstellung.
	if o, err := OrteMit(env, "~/Pictures/schnapp/", "{date}"); err != nil || o.Index != vor.Index || o.Ablage != vor.Ablage || o.Muster != "{date}" {
		t.Errorf("voreingestellter Ordner: %+v %v", o, err)
	}
	a, err := OrteMit(env, "~/Screenshots", "")
	if err != nil || a.Ablage != "/heim/nutzer/Screenshots" {
		t.Fatalf("~/Screenshots: %+v %v", a, err)
	}
	b, err := OrteMit(env, "/daten/aufnahmen", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []Orte{a, b} {
		if x.Index == vor.Index || x.Vorschau == vor.Vorschau || filepath.Dir(x.Index) != filepath.Dir(vor.Index) ||
			filepath.Dir(x.Vorschau) != filepath.Dir(vor.Vorschau) || !strings.HasPrefix(filepath.Base(x.Index), "bibliothek-") ||
			x.Papierkorb != vor.Papierkorb {
			t.Errorf("eigener Index: %+v", x)
		}
	}
	if a.Index == b.Index || a.Vorschau == b.Vorschau {
		t.Errorf("zwei Ordner, ein Index: %s", a.Index)
	}
	for _, f := range []string{"", "relativ", "~", "~/", "/", "/heim", "/heim/nutzer", "/heim/nutzer/.local/share",
		"/heim/nutzer/.local/share/schnapp", "/heim/nutzer/.local/share/schnapp/x", "/heim/nutzer/.cache/schnapp/vorschau",
		"/heim/nutzer/.local/share/Trash/files", "~/.cache"} {
		if f == "" {
			continue
		}
		if _, err := OrteMit(env, f, ""); !errors.Is(err, ErrAblage) {
			t.Errorf("%q: %v, erwartet ErrAblage", f, err)
		}
	}
	// Daten und Cache außerhalb des Heims (XDG): Heim und darüber bleiben trotzdem verboten.
	fremd := func(k string) string {
		switch k {
		case "HOME":
			return heim
		case "XDG_DATA_HOME":
			return "/xdg/daten"
		case "XDG_CACHE_HOME":
			return "/xdg/cache"
		}
		return ""
	}
	for _, f := range []string{"~", "/heim/nutzer", "/heim", "/"} {
		if _, err := OrteMit(fremd, f, ""); !errors.Is(err, ErrAblage) {
			t.Errorf("XDG außerhalb, %q: %v, erwartet ErrAblage", f, err)
		}
	}
	if o, err := OrteMit(fremd, "/heim/andere", ""); err != nil || o.Ablage != "/heim/andere" {
		t.Errorf("Nachbarordner: %+v %v", o, err)
	}
	if _, err := OrteMit(env, "", "{kaputt}"); !errors.Is(err, ErrMuster) {
		t.Errorf("Muster: %v", err)
	}
}

// Ablegen folgt dem Muster: Unterordner nach den Stufen, {n} zählt bei Zusammenstößen hoch, Agenten darunter.
func TestAblegenNachMuster(t *testing.T) {
	ab := t.TempDir()
	o := Orte{Ablage: filepath.Join(ab, "ablage"), Index: filepath.Join(ab, "idx.jsonl"), Vorschau: filepath.Join(ab, "vor"),
		Papierkorb: filepath.Join(ab, "Trash"), Muster: "{year}/{day}/shot-{n}"}
	b := Neu(o)
	b.Zone = time.UTC
	zeit := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	img := image.NewNRGBA(image.Rect(0, 0, 4, 3))
	img.Set(0, 0, color.NRGBA{255, 0, 0, 255})
	var pfade []string
	for i := range 3 {
		d, err := document.Neu(img)
		if err != nil {
			t.Fatal(err)
		}
		ablegen := b.Ablegen
		if i == 2 {
			ablegen = b.AblegenAgent
		}
		e, err := ablegen(d, img, fileformat.Metadaten{Erstellt: zeit})
		if err != nil {
			t.Fatal(err)
		}
		pfade = append(pfade, e.Pfad)
		if fi, err := os.Stat(filepath.Join(o.Ablage, filepath.FromSlash(e.Pfad))); err != nil || fi.Mode().Perm() != rechteDatei {
			t.Errorf("%s: %v", e.Pfad, err)
		}
	}
	want := []string{"2026/03/shot-1.png", "2026/03/shot-2.png", "agents/2026/03/shot-1.png"}
	if strings.Join(pfade, " ") != strings.Join(want, " ") {
		t.Errorf("Pfade %v, erwartet %v", pfade, want)
	}
	for _, d := range []string{"2026", "2026/03", "agents/2026"} {
		if fi, err := os.Stat(filepath.Join(o.Ablage, d)); err != nil || fi.Mode().Perm() != rechteOrdner {
			t.Errorf("Ordner %s: %v", d, err)
		}
	}
	// Ungültiges Muster: nichts abgelegt.
	b.Orte.Muster = "{kaputt}"
	d, _ := document.Neu(img)
	if _, err := b.Ablegen(d, img, fileformat.Metadaten{Erstellt: zeit}); !errors.Is(err, ErrMuster) {
		t.Errorf("ungültiges Muster: %v", err)
	}
}
