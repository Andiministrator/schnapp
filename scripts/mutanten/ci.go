// SPDX-License-Identifier: GPL-3.0-or-later

package main

// Lauf in der CI (Karte #539, ADR-0076 Nachtrag 3): Aufteilung der Gruppen auf Matrix-Jobs und Annotationen im Format
// der GitHub-Workflow-Befehle.

import (
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// leseTeil liest „K/N“ (1 ≤ K ≤ N); leer heißt kein Teil.
func leseTeil(s string) (k, n int, err error) {
	if s == "" {
		return 0, 0, nil
	}
	a, b, ok := strings.Cut(s, "/")
	if ok {
		k, err = strconv.Atoi(a)
		if err == nil {
			n, err = strconv.Atoi(b)
		}
	}
	if !ok || err != nil || n < 1 || k < 1 || k > n {
		return 0, 0, fmt.Errorf("-teil %q: erwartet K/N mit 1 ≤ K ≤ N, etwa 3/20", s)
	}
	return k, n, nil
}

// teil liefert die Mutanten des Teils k von n. Ganze Gruppen bleiben zusammen (die Zuordnung und der Grundlauf eines
// Pakets bleiben in einem Job); die Gruppen werden der Größe nach absteigend immer dem bisher kleinsten Teil
// zugeschlagen, bei Gleichstand dem mit der kleineren Nummer. Die Verteilung hängt nur von den Gruppendateien ab.
func teil(ms []Mutant, k, n int) []Mutant {
	groesse := map[string]int{}
	for _, m := range ms {
		groesse[m.Gruppe]++
	}
	gruppen := make([]string, 0, len(groesse))
	for g := range groesse {
		gruppen = append(gruppen, g)
	}
	sort.Slice(gruppen, func(i, j int) bool {
		if groesse[gruppen[i]] != groesse[gruppen[j]] {
			return groesse[gruppen[i]] > groesse[gruppen[j]]
		}
		return gruppen[i] < gruppen[j]
	})
	last := make([]int, n)
	zu := map[string]int{}
	for _, g := range gruppen {
		klein := 0
		for i := range last {
			if last[i] < last[klein] {
				klein = i
			}
		}
		zu[g] = klein
		last[klein] += groesse[g]
	}
	var r []Mutant
	for _, m := range ms {
		if zu[m.Gruppe] == k-1 {
			r = append(r, m)
		}
	}
	return r
}

// escapeDaten maskiert den Text eines Workflow-Befehls, escapeEigenschaft den Wert einer Eigenschaft (file, title).
func escapeDaten(s string) string {
	return strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A").Replace(s)
}

func escapeEigenschaft(s string) string {
	return strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A", ":", "%3A", ",", "%2C").Replace(s)
}

// annotiere schreibt eine Annotation (art error oder warning) zu m; die Datei zeigt GitHub im Lauf und im Diff.
func annotiere(aus io.Writer, art string, m Mutant, text string) {
	fmt.Fprintf(aus, "::%s file=%s,title=%s::%s\n", art, escapeEigenschaft(m.Datei),
		escapeEigenschaft("Mutant "+m.Gruppe+"/"+m.Name), escapeDaten(text))
}
