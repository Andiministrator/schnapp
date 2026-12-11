// SPDX-License-Identifier: GPL-3.0-or-later

package main

// F-1712: Der Trockenlauf zählte nur die Muster. H490-1 war „MUSTER OK“, baute aber nicht (declared and not used) und
// fiel erst im vollen Lauf der CI als FEHLER auf. Mit -trocken -bau baut jeder Mutant in einer Kopie, ohne Testlauf.

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const bauMutanten = `[
 {"name":"baut","datei":"p/p.go","paket":"./p","alt":"return 1","neu":"return 2"},
 {"name":"unbenutzt","datei":"p/p.go","paket":"./p","alt":"func F() int { return 1 }","neu":"func F() int { x := 1; return 2 }"},
 {"name":"testbau","datei":"p/p.go","paket":"./p","alt":"func F() int","neu":"func G() int"},
 {"name":"muster","datei":"p/p.go","paket":"./p","alt":"nirgends","neu":"x"}
]`

const bauTest = "package p\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) {\n\tif F() != 1 {\n\t\tt.Fatal(\"F\")\n\t}\n}\n"

// zeileVon liefert die Ausgabezeile des Mutanten name.
func zeileVon(s, name string) string {
	for _, z := range strings.Split(s, "\n") {
		if strings.HasPrefix(z, "[g] "+name+":") {
			return z
		}
	}
	return ""
}

func TestTrockenMitBauFindetBaufehler(t *testing.T) {
	q := kritikWurzel(t, bauTest, bauMutanten)
	vorher, _ := os.ReadFile(filepath.Join(q, "p", "p.go"))

	// Ohne -bau: alles außer dem fehlenden Muster ist MUSTER OK (der bisherige Trockenlauf).
	var ohne bytes.Buffer
	if c := lauf([]string{"-wurzel", q, "-mutanten", filepath.Join(q, "mutanten"), "-trocken"}, &ohne); c != 1 {
		t.Errorf("ohne -bau: Exit %d, will 1 (fehlendes Muster):\n%s", c, ohne.String())
	}
	if z := zeileVon(ohne.String(), "unbenutzt"); !strings.Contains(z, "MUSTER OK") {
		t.Errorf("ohne -bau: %q, will MUSTER OK", z)
	}

	var aus bytes.Buffer
	code := lauf([]string{"-wurzel", q, "-mutanten", filepath.Join(q, "mutanten"), "-trocken", "-bau"}, &aus)
	s := aus.String()
	if code != 1 {
		t.Errorf("Exit %d, will 1:\n%s", code, s)
	}
	for name, will := range map[string][]string{
		"baut":      {StatusBauOK},
		"unbenutzt": {"FEHLER", "— Bau: ", "declared and not used"}, // Produktcode baut nicht (wie H490-1)
		"testbau":   {"FEHLER", "— Bau: "},                          // Produktcode baut, die Tests nicht mehr
		"muster":    {"FEHLER", "— Muster 0-mal gefunden"},
	} {
		z := zeileVon(s, name)
		for _, w := range will {
			if !strings.Contains(z, w) {
				t.Errorf("%s: %q, will %q", name, z, w)
			}
		}
	}
	if !strings.Contains(s, "Gebaut: 1 von 4 Mutanten") || !strings.Contains(s, "3 FEHLER") {
		t.Errorf("Summe fehlt oder falsch:\n%s", s)
	}
	nachher, _ := os.ReadFile(filepath.Join(q, "p", "p.go"))
	if string(vorher) != string(nachher) {
		t.Error("der Quellbaum wurde verändert")
	}
	if !strings.Contains(s, "Laufordner bleibt zur Ansicht:") {
		t.Errorf("mit Beanstandung muss der Laufordner bleiben:\n%s", s)
	}
}

// Ohne Beanstandung: Exit 0, die Kopie ist danach wiederhergestellt und der Laufordner weg.
func TestTrockenMitBauOhneBeanstandung(t *testing.T) {
	q := kritikWurzel(t, bauTest,
		`[{"name":"baut","datei":"p/p.go","paket":"./p","alt":"return 1","neu":"return 2"}]`)
	var aus bytes.Buffer
	if c := lauf([]string{"-wurzel", q, "-mutanten", filepath.Join(q, "mutanten"), "-trocken", "-bau"}, &aus); c != 0 {
		t.Fatalf("Exit %d:\n%s", c, aus.String())
	}
	if !strings.Contains(aus.String(), "Gebaut: 1 von 1 Mutanten") {
		t.Errorf("Summe fehlt:\n%s", aus.String())
	}
	// Ohne Beanstandung wird der Laufordner geräumt. Die Testwurzel ist nicht das Repo, darum lehnt die Schutzprüfung
	// das Löschen ab (raeumen.go): Die Meldung belegt den Versuch, „bleibt zur Ansicht“ darf nicht stehen.
	if s := aus.String(); strings.Contains(s, "Laufordner bleibt zur Ansicht") || !strings.Contains(s, "nicht die Wurzel des Repos") {
		t.Errorf("Räumen nicht versucht:\n%s", s)
	}
}

// -bau ohne -trocken ist ein Aufruffehler: der echte Lauf baut ohnehin.
func TestBauNurMitTrocken(t *testing.T) {
	q := kritikWurzel(t, bauTest, `[{"name":"baut","datei":"p/p.go","paket":"./p","alt":"return 1","neu":"return 2"}]`)
	var aus bytes.Buffer
	if c := lauf([]string{"-wurzel", q, "-mutanten", filepath.Join(q, "mutanten"), "-bau"}, &aus); c != 2 ||
		!strings.Contains(aus.String(), "-bau nur zusammen mit -trocken") {
		t.Errorf("Exit %d:\n%s", c, aus.String())
	}
}

// Kritik 11.12. K-3: Für den Bau zählt ein geänderter Testordner nicht, und aus einer geänderten Gruppendatei kommen nur
// die geänderten Einträge.
func TestBauWaehltEnger(t *testing.T) {
	a := Mutant{Name: "a", Gruppe: "g", Datei: "p/p.go", Alt: "x", Neu: "y"}
	b := Mutant{Name: "b", Gruppe: "g", Datei: "p/p.go", Alt: "u", Neu: "v"}
	c := Mutant{Name: "c", Gruppe: "h", Datei: "q/q.go", Alt: "x", Neu: "y"}
	alle := []Mutant{a, b, c}
	// Nur eine Testdatei in p geändert: der echte Lauf nimmt a und b, der Bau keinen.
	nurTest := map[string]bool{"p/p_test.go": true}
	if n := len(nurGeaendert(alle, nurTest, "m")); n != 2 {
		t.Errorf("echter Lauf: %d, will 2", n)
	}
	if n := len(waehleGeaendert(alle, nurTest, "m", true, nil)); n != 0 {
		t.Errorf("Bau, nur Test geändert: %d, will 0", n)
	}
	// Gruppendatei g geändert, im alten Stand gab es a schon wortgleich: nur b.
	alt := func(g string) map[Mutant]bool { return map[Mutant]bool{a: true} }
	r := waehleGeaendert(alle, map[string]bool{"m/g.json": true}, "m", true, alt)
	if len(r) != 1 || r[0].Name != "b" {
		t.Errorf("Bau, Gruppe geändert: %v, will nur b", r)
	}
	// Produktdatei geändert: alle Mutanten der Datei, auch für den Bau.
	if n := len(waehleGeaendert(alle, map[string]bool{"q/q.go": true}, "m", true, alt)); n != 1 {
		t.Errorf("Bau, Produktdatei geändert: %d, will 1", n)
	}
}

// Kritik 11.12. K-5: Baut das Paket schon ohne Mutation nicht, wird die Ausgangslage einmal gemeldet, und jeder Mutant
// trägt sie als Grund. K-4: mit -annotationen als ::error.
func TestBauAusgangslageUndAnnotation(t *testing.T) {
	q := kritikWurzel(t, "package p\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { gibtsNicht() }\n",
		`[{"name":"eins","datei":"p/p.go","paket":"./p","alt":"return 1","neu":"return 2"},
 {"name":"zwei","datei":"p/p.go","paket":"./p","alt":"// Kommentar","neu":"// anders"}]`)
	var aus bytes.Buffer
	code := lauf([]string{"-wurzel", q, "-mutanten", filepath.Join(q, "mutanten"), "-trocken", "-bau", "-annotationen"}, &aus)
	s := aus.String()
	if code != 1 || strings.Count(s, "Paket ./p: Ausgangslage baut nicht") != 1 {
		t.Errorf("Exit %d, Ausgangslage nicht genau einmal gemeldet:\n%s", code, s)
	}
	for _, name := range []string{"eins", "zwei"} {
		if z := zeileVon(s, name); !strings.Contains(z, "FEHLER") || !strings.Contains(z, "Ausgangslage baut nicht") {
			t.Errorf("%s: %q", name, z)
		}
	}
	if !strings.Contains(s, "::error") || !strings.Contains(s, "undefined: gibtsNicht") {
		t.Errorf("Annotation oder erster Compilerfehler fehlt:\n%s", s)
	}
}
