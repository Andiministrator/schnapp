// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"bytes"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/png"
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
		if o, n := m.Name(zeit, f.n, Herkunft{}); o != f.ordner || n != f.name {
			t.Errorf("%q, %d: %q %q, erwartet %q %q", f.muster, f.n, o, n, f.ordner, f.name)
		}
	}
}

func TestMusterUngueltig(t *testing.T) {
	for _, s := range []string{
		"/{date}", "{date}/", "a//b", "{datum}", "{date", "date}", "a}{b", "a\\b", "a\tb", "a\nb",
		".versteckt", "a/.b", "agents/{date}", "Agents/{date}", "-{n}", "a/-{date}", "{n}/{date}", "a/b/c/d/e", strings.Repeat("x", 201),
		"{}", "{{date}}",
		// F-1751: ungültiges UTF-8, unsichtbare Format- und Trennzeichen, Leerraum am Rand einer Stufe.
		"Aufn\xe4hme-{n}", "\xff\xfe{n}", "Aufn\u202ehme-{n}", "a\u2028{n}", "a\u200b{n}", " {date}", "{date} ",
		"{date}/ {n}", " ", "a/ /{n}",
	} {
		if _, err := LeseMuster(s); !errors.Is(err, ErrMuster) {
			t.Errorf("%q: %v, erwartet ErrMuster", s, err)
		}
	}
	if _, err := LeseMuster("Shot {date}/{n} von {time}"); err != nil {
		t.Errorf("Leerzeichen im Inneren: %v", err)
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
		// Eigener Index, aber der gemeinsame Vorschau-Ordner (ADR-0016 Nachtrag 15, F-1747).
		if x.Index == vor.Index || x.Vorschau != vor.Vorschau || filepath.Dir(x.Index) != filepath.Dir(vor.Index) ||
			!strings.HasPrefix(filepath.Base(x.Index), "bibliothek-") || x.Papierkorb != vor.Papierkorb {
			t.Errorf("eigener Index: %+v", x)
		}
	}
	if a.Index == b.Index {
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

// kritikHeim ist eine Umgebung mit eigenem Heim unter t.TempDir().
func kritikHeim(t *testing.T) (string, func(string) string) {
	heim := t.TempDir()
	return heim, func(k string) string {
		if k == "HOME" {
			return heim
		}
		return ""
	}
}

func ablegenEins(t *testing.T, b *Bibliothek, zeit time.Time, v byte) Eintrag {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 4, 3))
	img.Set(0, 0, color.NRGBA{v, 0, 0, 255})
	d, err := document.Neu(img)
	if err != nil {
		t.Fatal(err)
	}
	e, err := b.Ablegen(d, img, fileformat.Metadaten{Erstellt: zeit})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// Kritik 11.12. K-3: Ein eingestellter Ordner und vorhandene Unterordner behalten ihre Rechte; was Schnapp neu
// anlegt, bekommt 0700. Der voreingestellte Ordner wird wie bisher auf 0700 gestellt.
func TestAblageFremdeRechte(t *testing.T) {
	heim, umg := kritikHeim(t)
	ab := filepath.Join(heim, "Bilder")
	vorhanden := filepath.Join(ab, "Projekt")
	if err := os.MkdirAll(vorhanden, 0o755); err != nil {
		t.Fatal(err)
	}
	o, err := OrteMit(umg, "~/Bilder", "Projekt/{time}/x")
	if err != nil || !o.Fremd {
		t.Fatalf("%+v %v", o, err)
	}
	b := Neu(o)
	b.Zone = time.UTC
	ablegenEins(t, b, time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC), 1)
	for _, p := range []string{ab, vorhanden} {
		if fi, err := os.Stat(p); err != nil || fi.Mode().Perm() != 0o755 {
			t.Errorf("%s: %v %v, Soll unverändert 0755", p, fi.Mode().Perm(), err)
		}
	}
	if fi, err := os.Stat(filepath.Join(vorhanden, "10-00-00")); err != nil || fi.Mode().Perm()&0o077 != 0 {
		t.Errorf("neuer Unterordner: %v %v, Soll 0700", fi.Mode().Perm(), err)
	}
	if o, _ := OrteMit(umg, "", ""); o.Fremd {
		t.Error("Voreinstellung gilt als fremd")
	}
}

// Kritik 11.12. K-4: Die Liste der Übernahmen gehört zum Ordner; Ordner B kennt die Übernahmen von A nicht.
func TestImportlisteJeOrdner(t *testing.T) {
	_, umg := kritikHeim(t)
	zeit := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	oA, _ := OrteMit(umg, "~/A", "{n}")
	oB, _ := OrteMit(umg, "~/B", "{n}")
	oV, _ := OrteMit(umg, "", "")
	bA, bB := Neu(oA), Neu(oB)
	if bA.importPfad() == bB.importPfad() || Neu(oV).importPfad() != filepath.Join(filepath.Dir(oV.Index), "imports.jsonl") {
		t.Fatalf("Listen %s %s %s", bA.importPfad(), bB.importPfad(), Neu(oV).importPfad())
	}
	eA := ablegenEins(t, bA, zeit, 1)
	summe := []byte("0123456789abcdef0123456789abcdef")
	if err := bA.MerkeImport(summe, eA.Pfad); err != nil {
		t.Fatal(err)
	}
	ablegenEins(t, bB, zeit, 2)
	if rel, ok := bB.Importiert(summe); ok {
		t.Errorf("Ordner B hält %q für übernommen", rel)
	}
	if rel, ok := bA.Importiert(summe); !ok || rel != eA.Pfad {
		t.Errorf("Ordner A: %q %v", rel, ok)
	}
}

// Kritik 11.12. K-5: Ein Muster, dessen Name nach dem Einsetzen über NAME_MAX läge, ist schon beim Lesen ungültig.
func TestMusterLaengeNachEinsetzen(t *testing.T) {
	if _, err := LeseMuster(strings.Repeat("{date}", 33)); !errors.Is(err, ErrMuster) {
		t.Errorf("33 × {date}: %v", err)
	}
	m, err := LeseMuster(strings.Repeat("{date}", 23)) // 230 + „-10000.png“ = 240
	if err != nil {
		t.Fatalf("23 × {date}: %v", err)
	}
	if _, n := m.Name(time.Now(), 10000, Herkunft{}); len(n) > 255 {
		t.Errorf("Name %d Bytes", len(n))
	}
}

// Kritik 11.12. K-7: {n} beginnt nach der höchsten vorhandenen Nummer und füllt keine Lücken.
func TestZaehlerOhneLuecken(t *testing.T) {
	_, umg := kritikHeim(t)
	o, _ := OrteMit(umg, "~/Z", "Shot {n}")
	b := Neu(o)
	b.Zone = time.UTC
	zeit := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	for i := range 3 {
		ablegenEins(t, b, zeit, byte(i))
	}
	if err := os.Remove(filepath.Join(o.Ablage, "Shot 2.png")); err != nil {
		t.Fatal(err)
	}
	for _, fremd := range []string{"Shot x.png", "Shot -9.png", "Shot 3.jpg", "Andere 50.png"} {
		if err := os.WriteFile(filepath.Join(o.Ablage, fremd), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if e := ablegenEins(t, b, zeit, 9); e.Pfad != "Shot 4.png" {
		t.Errorf("vierte heißt %q, Soll „Shot 4.png“", e.Pfad)
	}
	if m, _ := LeseMuster("{n}-{n}"); m.ErsteFreieNummer(zeit, o.Ablage, Herkunft{}) != 1 {
		t.Error("mehrere {n}: Start nicht 1")
	}
}

// Kritik 11.12. K-8, QA Q-3: Ein Symlink auf das Heim, den Papierkorb oder Schnapps Daten besteht die Prüfung nicht.
func TestOrteMitSymlink(t *testing.T) {
	heim, umg := kritikHeim(t)
	o, _ := OrteAus(umg)
	for _, d := range []string{o.Papierkorb, filepath.Dir(o.Index)} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for name, ziel := range map[string]string{"aufs-heim": heim, "auf-wurzel": "/", "papierkorb": o.Papierkorb, "daten": filepath.Dir(o.Index)} {
		if err := os.Symlink(ziel, filepath.Join(heim, name)); err != nil {
			t.Fatal(err)
		}
		faelle := []string{"~/" + name}
		if name == "papierkorb" || name == "daten" { // darunter bleibt es verboten; unter Heim und Wurzel nicht
			faelle = append(faelle, "~/"+name+"/unter/noch-nicht-da")
		}
		for _, f := range faelle {
			if _, err := OrteMit(umg, f, ""); !errors.Is(err, ErrAblage) {
				t.Errorf("%s → %s: %v, erwartet ErrAblage", f, ziel, err)
			}
		}
	}
	if err := os.MkdirAll(filepath.Join(heim, "echt"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(heim, "echt"), filepath.Join(heim, "gut")); err != nil {
		t.Fatal(err)
	}
	if _, err := OrteMit(umg, "~/gut", ""); err != nil {
		t.Errorf("Symlink auf einen gewöhnlichen Ordner: %v", err)
	}
}

// Verify 4502bb5b V-5: Platz für „.trashinfo“ im Papierkorb; V-6: hängender Symlink und Schleife; V-7: Heim hinter
// einem Symlink (geschriebener und aufgelöster Pfad werden beide geprüft).
func TestOrteMitVerify(t *testing.T) {
	// 140 + 10 × {date}: 200 Bytes im Muster, 240 eingesetzt, mit „-10000.png“ 250 — über 245, unter 255.
	if _, err := LeseMuster(strings.Repeat("x", 140) + strings.Repeat("{date}", 10)); !errors.Is(err, ErrMuster) {
		t.Errorf("Name über 245 Bytes: %v", err)
	}
	heim, umg := kritikHeim(t)
	o, _ := OrteAus(umg)
	for name, ziel := range map[string]string{"haengt": o.Papierkorb, "schleife": filepath.Join(heim, "schleife")} {
		if err := os.Symlink(ziel, filepath.Join(heim, name)); err != nil {
			t.Fatal(err)
		}
		if _, err := OrteMit(umg, "~/"+name, ""); !errors.Is(err, ErrAblage) {
			t.Errorf("%s: %v, erwartet ErrAblage", name, err)
		}
	}
	echt := filepath.Join(t.TempDir(), "echt")
	if err := os.MkdirAll(filepath.Join(echt, ".local", "share", "schnapp"), 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "heim")
	if err := os.Symlink(echt, link); err != nil {
		t.Fatal(err)
	}
	ueberLink := func(k string) string {
		if k == "HOME" {
			return link
		}
		return ""
	}
	datenAussen := func(k string) string {
		switch k {
		case "HOME":
			return link
		case "XDG_DATA_HOME", "XDG_CACHE_HOME": // außerhalb: dann greift allein die Prüfung des Heims
			return filepath.Join(echt, "..", "xdg-"+k)
		}
		return ""
	}
	if _, err := OrteMit(datenAussen, echt, ""); !errors.Is(err, ErrAblage) {
		t.Errorf("Heim über Symlink, Daten außerhalb: %v, erwartet ErrAblage", err)
	}
	for _, f := range []string{echt, filepath.Join(echt, ".local", "share", "schnapp", "x")} {
		if _, err := OrteMit(ueberLink, f, ""); !errors.Is(err, ErrAblage) {
			t.Errorf("Heim über Symlink, %s: %v, erwartet ErrAblage", f, err)
		}
	}
}

// F-1739 (Verify 4502bb5b V-1): Nach dem Löschen der höchsten Nummer vergibt `{n}` sie wieder. Die Liste der
// Übernahmen merkt die Erstellzeit der abgelegten Aufnahme und zeigt deshalb nicht auf die neue Aufnahme gleichen
// Namens; nach dem Bearbeiten (Speichern behält die Erstellzeit) findet sie die Übernahme weiter. Ältere Zeilen ohne
// Erstellzeit gelten wie bisher über den Pfad.
func TestImportNachWiedervergabe(t *testing.T) {
	_, umg := kritikHeim(t)
	o, err := OrteMit(umg, "~/Z", "{n}")
	if err != nil {
		t.Fatal(err)
	}
	b := Neu(o)
	b.Zone = time.UTC
	zeit := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	ablegenEins(t, b, zeit, 1)
	e2 := ablegenEins(t, b, zeit.Add(time.Second), 2)
	summe := []byte("0123456789abcdef0123456789abcdef")
	if err := b.MerkeImport(summe, e2.Pfad); err != nil {
		t.Fatal(err)
	}
	voll := filepath.Join(o.Ablage, filepath.FromSlash(e2.Pfad))
	// Bearbeiten: Speichern ersetzt die Datei (neuer Inode, neue Größe), die Erstellzeit bleibt.
	stand, err := StandVon(voll)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewNRGBA(image.Rect(0, 0, 6, 5))
	d, err := document.Neu(img)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.Speichern(e2.Pfad, stand, d, img); err != nil {
		t.Fatal(err)
	}
	if rel, ok := b.Importiert(summe); !ok || rel != e2.Pfad {
		t.Fatalf("nach dem Bearbeiten: %q %v, erwartet %q", rel, ok, e2.Pfad)
	}
	if err := os.Remove(voll); err != nil {
		t.Fatal(err)
	}
	neu := ablegenEins(t, b, zeit.Add(time.Minute), 7)
	if neu.Pfad != e2.Pfad {
		t.Fatalf("Vorbedingung: neue Aufnahme heißt %q, nicht %q", neu.Pfad, e2.Pfad)
	}
	if rel, ok := b.Importiert(summe); ok {
		t.Errorf("Importiert liefert %q, die neue fremde Aufnahme", rel)
	}
	// Ältere Zeile ohne Erstellzeit: gilt über den Pfad.
	alt := []byte("fedcba9876543210fedcba9876543210")
	f, err := os.OpenFile(b.importPfad(), os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(`{"sha256":"` + hex.EncodeToString(alt) + `","pfad":"` + neu.Pfad + `"}` + "\n"); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	if rel, ok := b.Importiert(alt); !ok || rel != neu.Pfad {
		t.Errorf("Zeile ohne Erstellzeit: %q %v", rel, ok)
	}
}

// Verify eb277ced W-2: Trägt die Zeile eine Erstellzeit, gilt eine Datei ohne lesbare Erstellzeit unter dem Pfad nicht
// (einfaches PNG, Müll, leer, Arbeitsdatei ohne Erstellzeit). W-4: Von den passenden Zeilen gilt die jüngste, die
// noch stimmt, auch wenn die letzte nicht mehr passt.
func TestImportZeileMitStand(t *testing.T) {
	_, umg := kritikHeim(t)
	o, err := OrteMit(umg, "~/Z", "{n}")
	if err != nil {
		t.Fatal(err)
	}
	b := Neu(o)
	b.Zone = time.UTC
	zeit := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	summe := []byte("0123456789abcdef0123456789abcdef")
	e1 := ablegenEins(t, b, zeit, 1)
	e2 := ablegenEins(t, b, zeit.Add(time.Second), 2)
	for _, rel := range []string{e1.Pfad, e2.Pfad} {
		if err := b.MerkeImport(summe, rel); err != nil {
			t.Fatal(err)
		}
	}
	voll2 := filepath.Join(o.Ablage, filepath.FromSlash(e2.Pfad))
	var einfach bytes.Buffer
	if err := png.Encode(&einfach, image.NewNRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	ohneZeit := new(bytes.Buffer)
	img := image.NewNRGBA(image.Rect(0, 0, 4, 3))
	d, err := document.Neu(img)
	if err != nil {
		t.Fatal(err)
	}
	if err := fileformat.SchreibeArbeitsdatei(ohneZeit, d, img, fileformat.Metadaten{}); err != nil {
		t.Fatal(err)
	}
	for name, inhalt := range map[string][]byte{"einfaches PNG": einfach.Bytes(), "Müll": []byte("kein Bild"),
		"leer": nil, "ohne Erstellzeit": ohneZeit.Bytes()} {
		if err := os.WriteFile(voll2, inhalt, 0o600); err != nil {
			t.Fatal(err)
		}
		// Die letzte Zeile (2) passt nicht mehr; die frühere (1) stimmt noch und gilt (W-4).
		if rel, ok := b.Importiert(summe); !ok || rel != e1.Pfad {
			t.Errorf("%s unter %q: Importiert %q %v, erwartet %q", name, e2.Pfad, rel, ok, e1.Pfad)
		}
	}
	if err := os.Remove(filepath.Join(o.Ablage, filepath.FromSlash(e1.Pfad))); err != nil {
		t.Fatal(err)
	}
	if rel, ok := b.Importiert(summe); ok {
		t.Errorf("keine Zeile stimmt mehr, Importiert liefert %q", rel)
	}
}
