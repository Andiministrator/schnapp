// SPDX-License-Identifier: GPL-3.0-or-later

package main

// Schnellweg der Mutationsprobe (ADR-0076, F-1634): Zuordnung Mutant → tötende Tests, Stufe 1 nur mit diesen Tests,
// Auswahl der Mutanten geänderter Dateien.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
)

// zuordnungPfad ist die gitignorierte Zuordnung unter <wurzel>/tmp/mutanten.
func zuordnungPfad(wurzel string) string {
	return filepath.Join(wurzel, "tmp", "mutanten", "zuordnung.json")
}

// zuordnungSchluessel kennzeichnet einen Mutanten: Gruppe und Name lesbar, dahinter ein Hash über alles, was den
// Testaufruf und die Änderung bestimmt. Ändert sich der Mutant, zählt der alte Eintrag nicht mehr.
func zuordnungSchluessel(m Mutant) string {
	h := sha256.New()
	for _, s := range []string{m.Datei, m.Paket, m.Modul, m.Tags, m.Alt, m.Neu} {
		h.Write([]byte(s))
		h.Write([]byte{0})
	}
	return m.Gruppe + "/" + m.Name + "#" + hex.EncodeToString(h.Sum(nil))[:16]
}

// ladeZuordnung liest die Zuordnung; fehlt sie oder ist sie unlesbar, beginnt sie leer (sie kostet beim Verlust nur Zeit).
func ladeZuordnung(pfad string) map[string][]string {
	z := map[string][]string{}
	if b, err := os.ReadFile(pfad); err == nil {
		_ = json.Unmarshal(b, &z)
	}
	if z == nil { // Inhalt „null“ (Kritik 08.12. K-10 c)
		z = map[string][]string{}
	}
	return z
}

// merkeTests trägt tests für den Schlüssel ein (leer: Eintrag löschen) und schreibt die Datei: unter flock, frisch
// gelesen und zusammengeführt, per Umbenennen, damit parallele oder abgebrochene Läufe nichts zerreißen.
func merkeTests(pfad, schluessel string, tests []string) error {
	if err := os.MkdirAll(filepath.Dir(pfad), 0o755); err != nil {
		return err
	}
	l, err := os.OpenFile(pfad+".lock", os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer l.Close()
	if err := syscall.Flock(int(l.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(int(l.Fd()), syscall.LOCK_UN)
	z := ladeZuordnung(pfad)
	if len(tests) == 0 {
		if _, da := z[schluessel]; !da {
			return nil
		}
		delete(z, schluessel)
	} else {
		z[schluessel] = tests
	}
	b, err := json.MarshalIndent(z, "", " ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(pfad), "zuordnung-*.tmp")
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		os.Remove(f.Name())
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(f.Name())
		return err
	}
	return os.Rename(f.Name(), pfad)
}

// obersteTests macht aus Testnamen (auch Untertests „TestA/x“) die sortierten, eindeutigen Namen der obersten Ebene.
func obersteTests(namen []string) []string {
	gesehen := map[string]bool{}
	var r []string
	for _, n := range namen {
		n, _, _ = strings.Cut(n, "/")
		if n != "" && !gesehen[n] {
			gesehen[n] = true
			r = append(r, n)
		}
	}
	sort.Strings(r)
	return r
}

// runMuster baut das -run-Muster, das genau diese Tests der obersten Ebene trifft.
func runMuster(tests []string) string {
	q := make([]string, len(tests))
	for i, t := range tests {
		q[i] = regexp.QuoteMeta(t)
	}
	return "^(" + strings.Join(q, "|") + ")$"
}

// geaenderteDateien liefert die Dateien (relativ zur Wurzel, mit /), die sich seit rev geändert haben, Arbeitsbaum
// und neue, noch nicht versionierte Dateien eingeschlossen (Kritik 08.12. K-4). --relative: Pfade relativ zu wurzel,
// auch wenn wurzel nicht die git-Wurzel ist (K-3); -z: Namen ohne Anführungszeichen. Nur lesend.
func geaenderteDateien(wurzel, rev string) (map[string]bool, error) {
	r := map[string]bool{}
	for _, args := range [][]string{{"diff", "--name-only", "--relative", "-z", rev, "--"},
		{"ls-files", "--others", "--exclude-standard", "-z"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = wurzel
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
		}
		for _, z := range strings.Split(string(out), "\x00") {
			if z != "" {
				r[z] = true
			}
		}
	}
	return r, nil
}

// alteGruppen liest die Gruppendateien im Stand rev (git show rev:<ordner>/<gruppe>.json) und liefert je Gruppe die
// Menge ihrer Einträge; eine Datei, die es dort nicht gab oder die nicht lesbar ist, ergibt eine leere Menge (dann gilt
// jeder Eintrag als neu). Nur lesend.
func alteGruppen(wurzel, rev, gruppenOrdner string) func(string) map[Mutant]bool {
	gemerkt := map[string]map[Mutant]bool{}
	return func(gruppe string) map[Mutant]bool {
		if m, ok := gemerkt[gruppe]; ok {
			return m
		}
		m := map[Mutant]bool{}
		gemerkt[gruppe] = m
		cmd := exec.Command("git", "show", rev+":"+path.Join(gruppenOrdner, gruppe+".json"))
		cmd.Dir = wurzel
		out, err := cmd.Output()
		if err != nil {
			return m
		}
		var alt []Mutant
		if json.Unmarshal(out, &alt) != nil {
			return m
		}
		for _, a := range alt {
			a.Gruppe = gruppe
			m[a] = true
		}
		return m
	}
}

// gruppenOrdnerIn nennt den Ordner der Gruppendateien relativ zu wurzel (für den Abgleich mit git); geht das nicht
// (anderes Laufwerk, Fehler), einen Namen, den git nie meldet.
func gruppenOrdnerIn(wurzel, ordner string) string {
	w, err1 := filepath.Abs(wurzel)
	o, err2 := filepath.Abs(ordner)
	if err1 != nil || err2 != nil {
		return "\x00"
	}
	r, err := filepath.Rel(w, o)
	if err != nil {
		return "\x00"
	}
	return filepath.ToSlash(r)
}

// nurGeaendert behält die Mutanten, deren Datei in geaendert steht oder in deren Ordner sich eine Testdatei
// (*_test.go) geändert hat: Ein geschwächter Test lässt die Mutanten der unveränderten Datei überleben (Kritik
// 08.12. K-4). Dazu alle Mutanten einer geänderten Gruppendatei: Ein neuer oder geänderter Mutant einer unveränderten
// Datei liefe sonst vor dem Release nie echt (F-1642). gruppenOrdner ist der Ordner der *.json relativ zur Wurzel,
// wie git ihn nennt (Schrägstriche).
//
// Für den Bau-Trockenlauf (-trocken -bau, F-1712) gilt engerFuerBau: ein Baufehler hängt an Produktdatei und
// Mustertext, nicht an den Tests. Ein geänderter Testordner zählt dann nicht, und aus einer geänderten Gruppendatei
// kommen nur die Einträge, die es in alteEintraege nicht wortgleich gab (Kritik 11.12. K-3: sonst wählte eine
// Testdatei in cmd/schnapp 346 Mutanten, der CI-Schritt dauerte 20 Minuten).
func nurGeaendert(ms []Mutant, geaendert map[string]bool, gruppenOrdner string) []Mutant {
	return waehleGeaendert(ms, geaendert, gruppenOrdner, false, nil)
}

// waehleGeaendert ist nurGeaendert mit der engeren Regel für den Bau (siehe dort); alteEintraege liefert je Gruppe die
// Einträge der Gruppendatei im Stand von -seit (nil: keine solche Datei).
func waehleGeaendert(ms []Mutant, geaendert map[string]bool, gruppenOrdner string, engerFuerBau bool,
	alteEintraege func(gruppe string) map[Mutant]bool) []Mutant {
	testOrdner := map[string]bool{}
	for d := range geaendert {
		if strings.HasSuffix(d, "_test.go") {
			testOrdner[filepath.ToSlash(filepath.Dir(filepath.FromSlash(d)))] = true
		}
	}
	var r []Mutant
	for _, m := range ms {
		d := filepath.ToSlash(filepath.Clean(filepath.FromSlash(m.Datei)))
		gruppeGeaendert := geaendert[path.Join(gruppenOrdner, m.Gruppe+".json")]
		if engerFuerBau {
			if geaendert[d] || gruppeGeaendert && (alteEintraege == nil || !alteEintraege(m.Gruppe)[m]) {
				r = append(r, m)
			}
			continue
		}
		if geaendert[d] || testOrdner[filepath.ToSlash(filepath.Dir(filepath.FromSlash(d)))] || gruppeGeaendert {
			r = append(r, m)
		}
	}
	return r
}

// Stufen des Schnellwegs in der Ausgabe (ADR-0076 Punkt 2).
const (
	StufeMuster = "Muster"
	StufeVoll   = "voll"
)

// pruefeMutant testet m zweistufig (ADR-0076): Stufe 1 nur mit den gemerkten Tests, wenn es welche gibt, m nicht als
// äquivalent markiert ist und voll nicht gesetzt ist. ROT oder HÄNGT gilt dort nur, wenn derselbe Aufruf ohne Mutation
// grün ist (Grundlauf je Muster, einmal je Lauf in grund gemerkt). Sonst Stufe 2 über das ganze Paket. Danach wird die
// Zuordnung nachgeführt: tötende Tests eintragen, bei jedem anderen Ausgang den Eintrag löschen.
//
// ausgang liefert den Grund, wenn der volle Grundlauf des Pakets rot ist (sonst leer); er läuft erst vor Stufe 2. Ist er
// rot, ist der Mutant FEHLER, und die Zuordnung bleibt unberührt.
func pruefeMutant(baum, lauf, cache string, m Mutant, voll bool, zuPfad string, zu map[string][]string,
	grund map[string]bool, ausgang func() string, aus io.Writer) (status string, rote []string, detail, stufe string) {
	schluessel := zuordnungSchluessel(m)
	status, stufe = "", StufeVoll
	if tests := zu[schluessel]; !voll && !m.Aequivalent && len(tests) > 0 {
		muster := runMuster(tests)
		st, r, d := testeMutant(baum, lauf, cache, m, muster)
		if st == Rot || st == Haengt {
			gk := ausgangSchluessel(m) + "\x00" + muster
			gruen, gesehen := grund[gk]
			if !gesehen {
				text, err := goTest(baum, lauf, cache, m, muster)
				gruen = err == nil
				grund[gk] = gruen
				if !gruen {
					fmt.Fprintf(aus, "Paket %s: Grundlauf mit -run %s rot (ohne Mutation), dort nur voll: %s\n", m.Paket,
						muster, kurz(text))
				}
			}
			if gruen {
				status, rote, detail, stufe = st, r, d, StufeMuster
			}
		}
	}
	if status == "" {
		if g := ausgang(); g != "" {
			return Fehler, nil, g, StufeVoll
		}
		status, rote, detail = testeMutant(baum, lauf, cache, m, "")
	}
	var neu []string
	if status == Rot || status == Haengt {
		neu = obersteTests(rote)
	}
	alt, da := zu[schluessel]
	if (len(neu) == 0 && da) || (len(neu) > 0 && strings.Join(neu, "\x00") != strings.Join(alt, "\x00")) {
		if len(neu) == 0 {
			delete(zu, schluessel)
		} else {
			zu[schluessel] = neu
		}
		if err := merkeTests(zuPfad, schluessel, neu); err != nil {
			fmt.Fprintf(aus, "Zuordnung %s nicht geschrieben: %v\n", zuPfad, err)
		}
	}
	return status, rote, detail, stufe
}
