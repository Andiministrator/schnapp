// SPDX-License-Identifier: GPL-3.0-or-later

package main

// Karte #539 (ADR-0076 Nachtrag 3): Aufteilung auf Matrix-Jobs und Annotationen. F-1651: Ein Mutant, der nicht baut,
// ist im echten Lauf FEHLER (der Lauf in der CI baut jeden Mutanten).

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestLeseTeil(t *testing.T) {
	for _, c := range []struct {
		s    string
		k, n int
		ok   bool
	}{
		{"", 0, 0, true},
		{"1/1", 1, 1, true},
		{"3/20", 3, 20, true},
		{"20/20", 20, 20, true},
		{"0/20", 0, 0, false},
		{"21/20", 0, 0, false},
		{"3", 0, 0, false},
		{"a/b", 0, 0, false},
		{"1/0", 0, 0, false},
		{"-1/3", 0, 0, false},
	} {
		k, n, err := leseTeil(c.s)
		if (err == nil) != c.ok || k != c.k || n != c.n {
			t.Errorf("leseTeil(%q) = %d, %d, %v; will %d, %d, ok=%v", c.s, k, n, err, c.k, c.n, c.ok)
		}
	}
}

// mutantenIn erzeugt je Gruppe so viele Mutanten, wie die Zahl sagt.
func mutantenIn(groessen map[string]int) []Mutant {
	var ms []Mutant
	for g, n := range groessen {
		for i := 0; i < n; i++ {
			ms = append(ms, Mutant{Gruppe: g, Name: fmt.Sprint(i)})
		}
	}
	return ms
}

func TestTeilVerteiltGanzeGruppenGenauEinmal(t *testing.T) {
	groessen := map[string]int{"a": 190, "b": 154, "c": 143, "d": 40, "e": 40, "f": 3, "g": 1, "h": 1}
	ms := mutantenIn(groessen)
	const n = 3
	gesehen := map[string]int{}
	summe, groesster := 0, 0
	for k := 1; k <= n; k++ {
		r := teil(ms, k, n)
		summe += len(r)
		groesster = max(groesster, len(r))
		gruppen := map[string]bool{}
		for _, m := range r {
			gruppen[m.Gruppe] = true
		}
		for g := range gruppen {
			gesehen[g]++
		}
		// Gleiche Eingabe, gleiche Verteilung (ein Job je Teil muss dieselben Gruppen sehen wie beim letzten Mal)
		if r2 := teil(ms, k, n); len(r2) != len(r) {
			t.Errorf("Teil %d nicht stabil: %d gegen %d", k, len(r), len(r2))
		}
	}
	if summe != len(ms) {
		t.Errorf("Teile zusammen %d Mutanten, will %d", summe, len(ms))
	}
	for g := range groessen {
		if gesehen[g] != 1 {
			t.Errorf("Gruppe %s in %d Teilen, will genau einem", g, gesehen[g])
		}
	}
	// Ausgeglichen: kein Teil größer als ein Drittel plus die größte Gruppe
	if groesster > len(ms)/n+190 || groesster > 200 {
		t.Errorf("größter Teil %d Mutanten, unausgeglichen", groesster)
	}
}

func TestTeilMehrTeileAlsGruppenIstLeerUndKeinFehler(t *testing.T) {
	q := kritikWurzel(t, "package p\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) {}\n",
		`[{"name":"x","datei":"p/p.go","paket":"./p","alt":"return 1","neu":"return 2"}]`)
	for k, code := range map[string]int{"1/2": 0, "2/2": 0, "3/2": 2} {
		var aus bytes.Buffer
		if c := lauf([]string{"-wurzel", q, "-mutanten", filepath.Join(q, "mutanten"), "-trocken", "-teil", k}, &aus); c != code {
			t.Errorf("-teil %s: Exit %d, will %d:\n%s", k, c, code, aus.String())
		}
	}
}

func TestAnnotationMaskiert(t *testing.T) {
	var aus bytes.Buffer
	annotiere(&aus, "error", Mutant{Gruppe: "g", Name: "a,b: c", Datei: "p/p.go"}, "100% kaputt\nzweite Zeile")
	will := "::error file=p/p.go,title=Mutant g/a%2Cb%3A c::100%25 kaputt%0Azweite Zeile\n"
	if aus.String() != will {
		t.Errorf("Annotation\n%q\nwill\n%q", aus.String(), will)
	}
}

func TestAnnotationNurMitSchalter(t *testing.T) {
	mutanten := `[{"name":"fehlt","datei":"p/p.go","paket":"./p","alt":"gibt es nicht","neu":"x"}]`
	q := kritikWurzel(t, "package p\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) {}\n", mutanten)
	for _, mit := range []bool{false, true} {
		args := []string{"-wurzel", q, "-mutanten", filepath.Join(q, "mutanten"), "-trocken"}
		if mit {
			args = append(args, "-annotationen")
		}
		var aus bytes.Buffer
		if code := lauf(args, &aus); code != 1 {
			t.Errorf("Exit %d, will 1:\n%s", code, aus.String())
		}
		if got := strings.Contains(aus.String(), "::error file=p/p.go,title=Mutant g/fehlt::FEHLER Muster 0-mal gefunden"); got != mit {
			t.Errorf("mit Schalter %v: Annotation da = %v:\n%s", mit, got, aus.String())
		}
	}
}

// F-1651: Ein Mutant, der nicht mehr baut, ist im echten Lauf FEHLER „Bau“ (nicht „MUSTER OK“ wie im Trockenlauf),
// mit Annotation. Die CI fährt alle Mutanten echt und fängt veraltete Muster so ein.
func TestNichtBauenderMutantIstFehlerMitAnnotation(t *testing.T) {
	q := kritikWurzel(t, "package p\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) {\n\tif F() != 1 {\n\t\tt.Fatal(\"F\")\n\t}\n}\n",
		`[{"name":"baut nicht","datei":"p/p.go","paket":"./p","alt":"return 1","neu":"return \"eins\""}]`)
	var aus bytes.Buffer
	code := lauf([]string{"-wurzel", q, "-mutanten", filepath.Join(q, "mutanten"), "-annotationen"}, &aus)
	if code != 1 || !strings.Contains(aus.String(), "baut nicht: FEHLER") ||
		!strings.Contains(aus.String(), "::error file=p/p.go,title=Mutant g/baut nicht::FEHLER Bau") {
		t.Errorf("Exit %d, erwartet FEHLER Bau mit Annotation:\n%s", code, aus.String())
	}
	var trocken bytes.Buffer
	if c := lauf([]string{"-wurzel", q, "-mutanten", filepath.Join(q, "mutanten"), "-trocken"}, &trocken); c != 0 {
		t.Errorf("Trockenlauf zählt nur das Muster: Exit %d:\n%s", c, trocken.String())
	}
}

// Sitzungskritik 10.12. K-1: Ein Tippfehler in -gruppe oder -nur ist auch mit -teil ein Fehler (Exit 2), kein leerer
// Teil.
func TestTeilMitLeererAuswahlIstFehler(t *testing.T) {
	q := kritikWurzel(t, "package p\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) {}\n",
		`[{"name":"x","datei":"p/p.go","paket":"./p","alt":"return 1","neu":"return 2"}]`)
	for _, args := range [][]string{{"-gruppe", "gibtesnicht", "-teil", "1/2"}, {"-nur", "gibtesnicht", "-teil", "2/2"}} {
		var aus bytes.Buffer
		a := append([]string{"-wurzel", q, "-mutanten", filepath.Join(q, "mutanten"), "-trocken"}, args...)
		if code := lauf(a, &aus); code != 2 || !strings.Contains(aus.String(), "kein Mutant gewählt") {
			t.Errorf("%v: Exit %d, will 2 mit „kein Mutant gewählt“:\n%s", args, code, aus.String())
		}
	}
}
