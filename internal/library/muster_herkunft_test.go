// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/fileformat"
)

// ADR-0016 Nachtrag 18 Punkt 3: Freitext aus Fenstertitel, Programm und Monitor wird ein sicheres Stück Dateinamen.
func TestBereinigeFreitext(t *testing.T) {
	for _, f := range []struct {
		ein  string
		max  int
		soll string
	}{
		{"Posteingang — Mail", 60, "Posteingang — Mail"},
		{"  a\t\tb\n c  ", 60, "a b c"},
		{"../../etc/passwd", 60, "etc passwd"},
		{`C:\Daten\x`, 60, "C Daten x"},
		{"a/b", 60, "a b"},
		{"...versteckt.", 60, "versteckt"},
		{". . .", 60, ""},
		{"", 60, ""},
		{"\x00\x01\x1f\x7f", 60, ""},
		{"Aufn\xe4hme", 60, "Aufnhme"},                                  // ungültiges UTF-8 fällt weg
		{"ab\u202edc", 60, "abdc"},                                      // Richtungswechsel fällt weg
		{"a\u200bb\u2028c\u2029d", 60, "ab c d"},                        // Formatzeichen fallen weg, Trennzeichen werden Leerzeichen
		{"Silben\u00adtrennung", 60, "Silbentrennung"},                  // weiches Trennzeichen (Kritik S21 K-8)
		{`Re: Angebot? | Mail: "x" <a*b>`, 60, "Re Angebot Mail x a b"}, // FAT/NTFS-fremd (K-1)
		{"\x24(id) `x`", 60, "(id) x"},                                  // Einsetzen in Skripten (K-4)
		{"a\u00a0\u00a0b", 60, "a b"},                                   // geschütztes Leerzeichen
		{"abcdef", 3, "abc"},                                            // gekürzt
		{"ab cdef", 3, "ab"},                                            // nach dem Kürzen kein Leerzeichen am Ende
		{"a.bcdef", 2, "a"},                                             // und kein Punkt
		{"ääää", 5, "ää"},                                               // an einer Zeichengrenze (ä hat 2 Bytes)
		{strings.Repeat("x", 100), 60, strings.Repeat("x", 60)},
	} {
		g := bereinigeFreitext(f.ein, f.max)
		if g != f.soll {
			t.Errorf("bereinigeFreitext(%q, %d) = %q, Soll %q", f.ein, f.max, g, f.soll)
		}
		if !utf8.ValidString(g) || len(g) > f.max {
			t.Errorf("%q: Ergebnis %q ungültig oder zu lang", f.ein, g)
		}
	}
}

// Nachtrag 18 Punkte 2 und 4: Platzhalter {screen}, {window}, {app}; leere Werte fallen weg, leere Ordner auch, ein leerer
// Dateiname heißt „capture“, der Ordner der Agenten bekommt ein „_“, kein Name beginnt mit einem Punkt.
func TestMusterHerkunft(t *testing.T) {
	zeit := time.Date(2026, 12, 1, 9, 5, 7, 0, time.UTC)
	voll := Herkunft{Bildschirm: "DP-1", Fenster: "Rechnung / März", Programm: "firefox"}
	for _, f := range []struct {
		muster       string
		h            Herkunft
		n            int
		ordner, name string
	}{
		{"{app}/{date} {window}", voll, 1, "firefox", "2026-12-01 Rechnung März.png"},
		{"{screen}/{time}", voll, 1, "DP-1", "09-05-07.png"},
		{"{app}/{date} {window}", Herkunft{}, 1, "", "2026-12-01.png"},                          // leerer Ordner fällt weg
		{"{year}/{app}/{window}/{n}", Herkunft{}, 3, "2026", "3.png"},                           // mittlere Ordner fallen weg
		{"{window}", Herkunft{}, 1, "", "capture.png"},                                          // leerer Dateiname
		{"{window}", Herkunft{}, 2, "", "capture-2.png"},                                        // Zusammenstoß ohne {n}
		{"{window}  {app}", Herkunft{Programm: "kate"}, 1, "", "kate.png"},                      // Leerraum am Rand, Folgen
		{"x  {window}  y", Herkunft{}, 1, "", "x y.png"},                                        // Leerraumfolge zu einem
		{"{app}/{time}", Herkunft{Programm: "agents"}, 1, "_agents", "09-05-07.png"},            // Ordner der Agenten
		{"{window}/agents/{time}", Herkunft{}, 1, "_agents", "09-05-07.png"},                    // auch nach dem Wegfall davor
		{"{year}/{app}/{time}", Herkunft{Programm: "agents"}, 1, "2026/agents", "09-05-07.png"}, // nur der erste
		{"{app}.{n}", Herkunft{}, 4, "", "4.png"},                                               // kein Punkt am Anfang
		{"{app}/{window}.{time}", Herkunft{}, 1, "", "09-05-07.png"},
		{"{window}", Herkunft{Fenster: ".."}, 1, "", "capture.png"},
		{"{window}", Herkunft{Fenster: strings.Repeat("w", 80)}, 1, "", strings.Repeat("w", 60) + ".png"},
		{"{app}", Herkunft{Programm: strings.Repeat("a", 80)}, 1, "", strings.Repeat("a", 40) + ".png"},
		{"{screen}", Herkunft{Bildschirm: strings.Repeat("s", 80)}, 1, "", strings.Repeat("s", 32) + ".png"},
		{"{app}-{n}", Herkunft{}, 1, "", "1.png"}, // kein Bindestrich am Anfang (K-4)
		{"{window}", Herkunft{Fenster: "-rf ~"}, 1, "", "rf ~.png"},
		{"{app}/{time}", Herkunft{Programm: "Agents"}, 1, "_Agents", "09-05-07.png"}, // jede Schreibung (K-8)
	} {
		m, err := LeseMuster(f.muster)
		if err != nil {
			t.Errorf("%q: %v", f.muster, err)
			continue
		}
		o, n := m.Name(zeit, f.n, f.h)
		if o != f.ordner || n != f.name {
			t.Errorf("%q %+v %d: %q %q, Soll %q %q", f.muster, f.h, f.n, o, n, f.ordner, f.name)
		}
		for _, st := range append(strings.Split(o, "/"), n) {
			if strings.HasPrefix(st, ".") || strings.HasPrefix(st, " ") || strings.HasPrefix(st, "-") || strings.ContainsAny(st, "\\\x00") {
				t.Errorf("%q: Stufe %q", f.muster, st)
			}
		}
	}
	// Die Längenprüfung rechnet mit der größten Breite: 4 × {window} = 240 Bytes + „-10000.png“ ist zu lang.
	if _, err := LeseMuster(strings.Repeat("{window}", 4)); !errors.Is(err, ErrMuster) {
		t.Errorf("4 × {window}: %v", err)
	}
	if _, err := LeseMuster(strings.Repeat("{window}", 3) + strings.Repeat("{app}", 1) + strings.Repeat("{screen}", 1)); !errors.Is(err, ErrMuster) {
		t.Errorf("3 × {window} + {app} + {screen}: %v", err)
	}
	m, err := LeseMuster(strings.Repeat("{window}", 3) + "{app}") // 220 + 10 = 230
	if err != nil {
		t.Fatalf("3 × {window} + {app}: %v", err)
	}
	lang := Herkunft{Fenster: strings.Repeat("ü", 100), Programm: strings.Repeat("p", 100)}
	if _, n := m.Name(zeit, 10000, lang); len(n) > nameMax {
		t.Errorf("Name %d Bytes", len(n))
	}
	if _, err := LeseMuster("{Window}"); !errors.Is(err, ErrMuster) {
		t.Errorf("{Window}: %v", err)
	}
}

// Nachtrag 18 Punkt 5: Ablegen mit Herkunft; {n} zählt nach der bereinigten Herkunft, Agenten liegen darunter. Punkt 6:
// Fenstertitel und Programm stehen nur im Namen, nie in den Metadaten der Datei.
func TestAblegenMitHerkunft(t *testing.T) {
	ab := t.TempDir()
	o := Orte{Ablage: filepath.Join(ab, "ablage"), Index: filepath.Join(ab, "idx.jsonl"), Vorschau: filepath.Join(ab, "vor"),
		Papierkorb: filepath.Join(ab, "Trash"), Muster: "{app}/{window} {n}"}
	b := Neu(o)
	b.Zone = time.UTC
	zeit := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	img := image.NewNRGBA(image.Rect(0, 0, 4, 3))
	h := Herkunft{Bildschirm: "DP-1", Fenster: "  Geheimer\tBetreff ", Programm: "org.kde.kmail2"}
	var pfade []string
	for i := range 4 {
		d, err := document.Neu(img)
		if err != nil {
			t.Fatal(err)
		}
		ablegen := b.AblegenMit
		if i == 3 {
			ablegen = b.AblegenAgentMit
		}
		hi := h
		if i == 2 {
			hi = Herkunft{} // ohne Herkunft: Ordner weg, Zähler für sich
		}
		e, err := ablegen(d, img, fileformat.Metadaten{Erstellt: zeit}, hi)
		if err != nil {
			t.Fatal(err)
		}
		pfade = append(pfade, e.Pfad)
		if e.Quelle != "" {
			t.Errorf("Quelle %q im Eintrag", e.Quelle)
		}
		roh, err := os.Open(filepath.Join(o.Ablage, filepath.FromSlash(e.Pfad)))
		if err != nil {
			t.Fatal(err)
		}
		k, err := fileformat.LeseMetadaten(roh)
		roh.Close()
		if err != nil {
			t.Fatal(err)
		}
		if s := fmt.Sprintf("%+v", k); strings.Contains(s, "Geheim") || strings.Contains(s, "kmail") || strings.Contains(s, "DP-1") {
			t.Errorf("Herkunft in den Metadaten: %s", s)
		}
		// Auch kein Block außerhalb der gelesenen Metadaten und keine Vorschau trägt sie (Kritik S21 K-6).
		for _, p := range []string{filepath.Join(o.Ablage, filepath.FromSlash(e.Pfad)), b.VorschauPfad(e.Pfad)} {
			bs, err := os.ReadFile(p)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range []string{"Geheim", "kmail", "DP-1"} {
				if strings.Contains(string(bs), w) {
					t.Errorf("%q in den Bytes von %s", w, filepath.Base(p))
				}
			}
		}
	}
	want := []string{"org.kde.kmail2/Geheimer Betreff 1.png", "org.kde.kmail2/Geheimer Betreff 2.png", "1.png",
		"agents/org.kde.kmail2/Geheimer Betreff 1.png"}
	if strings.Join(pfade, "|") != strings.Join(want, "|") {
		t.Errorf("Pfade %q, Soll %q", pfade, want)
	}
	m, _ := LeseMuster(o.Muster)
	if n := m.ErsteFreieNummer(zeit, filepath.Join(o.Ablage, "org.kde.kmail2"), h); n != 3 {
		t.Errorf("ErsteFreieNummer mit Herkunft: %d, Soll 3", n)
	}
	if n := m.ErsteFreieNummer(zeit, filepath.Join(o.Ablage, "org.kde.kmail2"), Herkunft{}); n != 1 {
		t.Errorf("ErsteFreieNummer ohne Herkunft: %d, Soll 1", n)
	}
	// Ohne Herkunft fällt der Ordner weg; der Agent mit „agents“ als Programm landet nicht in einem fremden Agentenordner.
	b.Orte.Muster = "{app}/{n}"
	d, _ := document.Neu(img)
	e, err := b.AblegenMit(d, img, fileformat.Metadaten{Erstellt: zeit}, Herkunft{Programm: "agents"})
	if err != nil || e.Pfad != "_agents/1.png" || b.IstAgent(e) {
		t.Errorf("Programm agents: %q %v, Agent %v", e.Pfad, err, b.IstAgent(e))
	}
}

// Kritik 12.12. K-6: Liegt der eingestellte Ordner über der voreingestellten Ablage, trifft ein Muster mit Titel
// „schnapp“ und Programm „agents“ nicht deren Agenten-Ordner, auch nicht in anderer Schreibung; die Aufnahme bleibt
// eine Nutzer-Aufnahme. Ein Muster, das den Ordner nur teilweise trifft, bleibt unberührt.
func TestAblegenMeidetAgentenordnerDerVorgabe(t *testing.T) {
	env, heim := umgebung(t, nil)
	o, err := OrteMit(env, filepath.Join(heim, "Pictures"), "{window}/{app}/{date}")
	if err != nil {
		t.Fatal(err)
	}
	b := Neu(o)
	b.Zone = time.UTC
	zeit := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	for _, f := range []struct {
		h    Herkunft
		soll string
	}{
		{Herkunft{Fenster: "schnapp", Programm: "agents"}, "schnapp/_agents/2026-12-03.png"},
		{Herkunft{Fenster: "Schnapp", Programm: "AGENTS"}, "Schnapp/_AGENTS/2026-12-03.png"},
		{Herkunft{Fenster: "schnapp", Programm: "agent"}, "schnapp/agent/2026-12-03.png"},
		{Herkunft{Fenster: "andere", Programm: "agents"}, "andere/agents/2026-12-03.png"},
	} {
		d := neuesDokument(t, 4, 3)
		e, err := b.AblegenMit(d, d.Original(), fileformat.Metadaten{Erstellt: zeit}, f.h)
		if err != nil || e.Pfad != f.soll || b.IstAgent(e) {
			t.Errorf("%+v: %q %v, Agent %v; Soll %q", f.h, e.Pfad, err, b.IstAgent(e), f.soll)
		}
	}
}

// F-1798: ablegen fragt ErsteFreieNummer mit derselben Herkunft wie Name. Mit leerer Herkunft fände es x-1 und x-3 nicht,
// begänne bei 1, und das exklusive Anlegen füllte die Lücke x-2 (Kritik 11.12. K-7).
func TestAblegenNummerNachHerkunftOhneLuecke(t *testing.T) {
	ab := t.TempDir()
	o := Orte{Ablage: filepath.Join(ab, "ablage"), Index: filepath.Join(ab, "idx.jsonl"), Vorschau: filepath.Join(ab, "vor"),
		Papierkorb: filepath.Join(ab, "Trash"), Muster: "{app}-{n}"}
	if err := os.MkdirAll(o.Ablage, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"x-1.png", "x-3.png"} {
		if err := os.WriteFile(filepath.Join(o.Ablage, n), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	b := Neu(o)
	b.Zone = time.UTC
	img := image.NewNRGBA(image.Rect(0, 0, 4, 3))
	d, err := document.Neu(img)
	if err != nil {
		t.Fatal(err)
	}
	e, err := b.AblegenMit(d, img, fileformat.Metadaten{Erstellt: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)},
		Herkunft{Programm: "x"})
	if err != nil || e.Pfad != "x-4.png" {
		t.Errorf("Pfad %q %v, Soll x-4.png", e.Pfad, err)
	}
}
