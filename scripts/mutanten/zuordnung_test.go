// SPDX-License-Identifier: GPL-3.0-or-later

package main

// ADR-0076 (F-1634): Schnellweg mit Zuordnung, Rückfall aufs ganze Paket, Grundlauf je Muster, -voll, -seit.

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const testeFG = "package p\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) {\n\tif F() != 1 {\n\t\tt.Fatal(\"F\")\n\t}\n}\n\nfunc TestG(t *testing.T) {}\n"

// vorbelegen schreibt für jeden Mutanten der Wurzel q die Tests in die Zuordnung, als hätte ein früherer Lauf sie gemerkt.
func vorbelegen(t *testing.T, q string, tests ...string) {
	t.Helper()
	ms, err := ladeGruppen(filepath.Join(q, "mutanten"))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range ms {
		if err := merkeTests(zuordnungPfad(q), zuordnungSchluessel(m), tests); err != nil {
			t.Fatal(err)
		}
	}
}

func laufe(t *testing.T, q string, extra ...string) (int, string) {
	t.Helper()
	var aus bytes.Buffer
	code := lauf(append([]string{"-wurzel", q, "-mutanten", filepath.Join(q, "mutanten")}, extra...), &aus)
	return code, aus.String()
}

// Erster Lauf voll, merkt TestF; zweiter Lauf nur mit TestF (Muster).
func TestSchnellwegLerntUndNutztMuster(t *testing.T) {
	q := kritikWurzel(t, testeFG, `[{"name":"rot","datei":"p/p.go","paket":"./p","alt":"return 1","neu":"return 2"}]`)
	code, s := laufe(t, q)
	if code != 0 || !strings.Contains(s, "rot: ROT (voll)") {
		t.Fatalf("erster Lauf: Exit %d, erwartet ROT (voll):\n%s", code, s)
	}
	z := ladeZuordnung(zuordnungPfad(q))
	if len(z) != 1 {
		t.Fatalf("Zuordnung: %v", z)
	}
	for _, tests := range z {
		if strings.Join(tests, ",") != "TestF" {
			t.Errorf("gemerkt %v, will [TestF]", tests)
		}
	}
	code, s = laufe(t, q)
	if code != 0 || !strings.Contains(s, "rot: ROT (Muster)") || !strings.Contains(s, "Stufen: 1 mit gemerkten Tests") {
		t.Errorf("zweiter Lauf: Exit %d, erwartet ROT (Muster):\n%s", code, s)
	}
}

// Die gemerkten Tests töten den Mutanten nicht mehr (hier: TestG): Rückfall aufs ganze Paket, Zuordnung berichtigt.
func TestSchnellwegRueckfallAufsPaket(t *testing.T) {
	q := kritikWurzel(t, testeFG, `[{"name":"rot","datei":"p/p.go","paket":"./p","alt":"return 1","neu":"return 2"}]`)
	vorbelegen(t, q, "TestG")
	code, s := laufe(t, q)
	if code != 0 || !strings.Contains(s, "rot: ROT (voll)") {
		t.Fatalf("Exit %d, erwartet ROT (voll):\n%s", code, s)
	}
	for _, tests := range ladeZuordnung(zuordnungPfad(q)) {
		if strings.Join(tests, ",") != "TestF" {
			t.Errorf("nach dem Rückfall gemerkt %v, will [TestF]", tests)
		}
	}
}

// Ein gemerkter Test, der allein rot ist (hängt von einem früheren Test ab), darf einen wirkungslosen Mutanten nicht als
// getötet ausgeben (ADR-0076 Punkt 3, K-1/Q-1): Grundlauf mit demselben Muster ist rot, also voll, dort ÜBERLEBT.
func TestSchnellwegGrundlaufJeMuster(t *testing.T) {
	q := kritikWurzel(t,
		"package p\n\nimport \"testing\"\n\nvar vorbereitet bool\n\nfunc TestA(t *testing.T) { vorbereitet = true }\n\nfunc TestB(t *testing.T) {\n\tif !vorbereitet {\n\t\tt.Fatal(\"allein rot\")\n\t}\n}\n",
		`[{"name":"kommentar","datei":"p/p.go","paket":"./p","alt":"// Kommentar","neu":"// anderer Kommentar"}]`)
	vorbelegen(t, q, "TestB")
	code, s := laufe(t, q)
	if code == 0 || !strings.Contains(s, "kommentar: ÜBERLEBT (voll)") || !strings.Contains(s, "Grundlauf mit -run") {
		t.Errorf("Exit %d, erwartet ÜBERLEBT (voll) nach rotem Grundlauf des Musters:\n%s", code, s)
	}
	if z := ladeZuordnung(zuordnungPfad(q)); len(z) != 0 {
		t.Errorf("überlebender Mutant bleibt in der Zuordnung: %v", z)
	}
}

// -voll und äquivalente Mutanten laufen immer über das ganze Paket.
func TestSchnellwegVollUndAequivalent(t *testing.T) {
	q := kritikWurzel(t, testeFG, `[
 {"name":"rot","datei":"p/p.go","paket":"./p","alt":"return 1","neu":"return 2"},
 {"name":"gleich","datei":"p/p.go","paket":"./p","alt":"// Kommentar","neu":"// anders","aequivalent":true,"grund":"Kommentar"}
]`)
	vorbelegen(t, q, "TestF")
	code, s := laufe(t, q, "-voll")
	if code != 0 || strings.Contains(s, "ROT (Muster)") || !strings.Contains(s, "rot: ROT (voll)") {
		t.Errorf("-voll: Exit %d:\n%s", code, s)
	}
	vorbelegen(t, q, "TestF")
	code, s = laufe(t, q)
	if code != 0 || !strings.Contains(s, "rot: ROT (Muster)") || !strings.Contains(s, "gleich: ÄQUIVALENT (überlebt erwartungsgemäß) (voll)") {
		t.Errorf("äquivalent: Exit %d:\n%s", code, s)
	}
}

// Der Schlüssel ändert sich mit jeder Angabe, die den Mutanten bestimmt, nicht aber bleibt er bei gleichen Angaben.
func TestZuordnungSchluessel(t *testing.T) {
	a := Mutant{Gruppe: "g", Name: "n", Datei: "d", Paket: "./p", Alt: "x", Neu: "y"}
	if zuordnungSchluessel(a) != zuordnungSchluessel(a) {
		t.Fatal("nicht stabil")
	}
	for _, b := range []Mutant{
		{Gruppe: "g", Name: "n", Datei: "d", Paket: "./p", Alt: "x", Neu: "z"},
		{Gruppe: "g", Name: "n", Datei: "d", Paket: "./p", Alt: "w", Neu: "y"},
		{Gruppe: "g", Name: "n", Datei: "e", Paket: "./p", Alt: "x", Neu: "y"},
		{Gruppe: "g", Name: "n", Datei: "d", Paket: "./q", Alt: "x", Neu: "y"},
		{Gruppe: "g", Name: "n", Datei: "d", Paket: "./p", Alt: "x", Neu: "y", Tags: "probe"},
		{Gruppe: "g", Name: "n", Datei: "d", Paket: "./p", Alt: "x", Neu: "y", Modul: "ocr"},
		{Gruppe: "h", Name: "n", Datei: "d", Paket: "./p", Alt: "x", Neu: "y"},
	} {
		if zuordnungSchluessel(a) == zuordnungSchluessel(b) {
			t.Errorf("gleicher Schlüssel für %+v", b)
		}
	}
}

func TestRunMusterUndOberste(t *testing.T) {
	o := obersteTests([]string{"TestB/x", "TestA", "TestB", "TestB/y"})
	if strings.Join(o, ",") != "TestA,TestB" {
		t.Errorf("obersteTests = %v", o)
	}
	re := regexp.MustCompile(runMuster([]string{"TestA", "TestB"}))
	for name, will := range map[string]bool{"TestA": true, "TestB": true, "TestAB": false, "XTestA": false} {
		if re.MatchString(name) != will {
			t.Errorf("Muster trifft %s: %v", name, !will)
		}
	}
}

// -seit wählt nur Mutanten geänderter Dateien; ohne Treffer endet der Lauf ohne Fehler.
func TestSeitWaehltGeaenderteDateien(t *testing.T) {
	q := kritikWurzel(t, testeFG, `[
 {"name":"p","datei":"p/p.go","paket":"./p","alt":"return 1","neu":"return 2"},
 {"name":"q","datei":"q/q.go","paket":"./q","alt":"return 1","neu":"return 2"}
]`)
	schreibe(t, filepath.Join(q, "q", "q.go"), "package q\n\nfunc F() int { return 1 }\n")
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = q
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	git("add", ".")
	git("commit", "-q", "-m", "a")
	code, s := laufe(t, q, "-seit", "HEAD", "-trocken")
	if code != 0 || !strings.Contains(s, "Mutanten darin: 0") {
		t.Errorf("ohne Änderung: Exit %d:\n%s", code, s)
	}
	schreibe(t, filepath.Join(q, "p", "p.go"), "package p\n\n// Kommentar\nfunc F() int { return 1 } // geändert\n")
	code, s = laufe(t, q, "-seit", "HEAD", "-trocken")
	if code != 0 || !strings.Contains(s, "[g] p: MUSTER OK") || strings.Contains(s, "[g] q:") {
		t.Errorf("p geändert: Exit %d:\n%s", code, s)
	}
	if code, s = laufe(t, q, "-seit", "gibtsnicht", "-trocken"); code != 2 {
		t.Errorf("unbekannte Revision: Exit %d:\n%s", code, s)
	}
	// Tippfehler in -gruppe ist auch mit -seit ein Fehler (Kritik 08.12. K-3).
	if code, s = laufe(t, q, "-seit", "HEAD", "-gruppe", "gibtsnicht", "-trocken"); code != 2 {
		t.Errorf("unbekannte Gruppe: Exit %d:\n%s", code, s)
	}
	// Eine geänderte Testdatei wählt die Mutanten ihres Ordners, eine neue Datei zählt mit (K-4).
	git("add", ".")
	git("commit", "-q", "-m", "b")
	schreibe(t, filepath.Join(q, "q", "q_test.go"), "package q\n")
	code, s = laufe(t, q, "-seit", "HEAD", "-trocken")
	if code != 0 || !strings.Contains(s, "[g] q: MUSTER OK") || strings.Contains(s, "[g] p:") {
		t.Errorf("neue Testdatei in q: Exit %d:\n%s", code, s)
	}
}

// Der volle Grundlauf läuft erst vor einem vollen Lauf (ADR-0076 Punkt 3): Töten die gemerkten Tests den Mutanten und
// ist ihr Grundlauf grün, bleibt das ganze Paket ungetestet — hier wäre es rot (TestImmerRot), es fällt nicht auf.
// Ohne Zuordnung bleibt der rote volle Grundlauf ein FEHLER.
func TestSchnellwegVollerGrundlaufNurBeiBedarf(t *testing.T) {
	q := kritikWurzel(t,
		"package p\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) {\n\tif F() != 1 {\n\t\tt.Fatal(\"F\")\n\t}\n}\n\nfunc TestImmerRot(t *testing.T) { t.Fatal(\"rot\") }\n",
		`[{"name":"rot","datei":"p/p.go","paket":"./p","alt":"return 1","neu":"return 2"}]`)
	vorbelegen(t, q, "TestF")
	code, s := laufe(t, q)
	if code != 0 || !strings.Contains(s, "rot: ROT (Muster)") || strings.Contains(s, "Ausgangslage rot") {
		t.Errorf("mit Zuordnung: Exit %d:\n%s", code, s)
	}
	code, s = laufe(t, q, "-voll")
	if code == 0 || !strings.Contains(s, "rot: FEHLER (voll)") || !strings.Contains(s, "Ausgangslage rot") {
		t.Errorf("-voll: Exit %d, erwartet FEHLER mit roter Ausgangslage:\n%s", code, s)
	}
}

// Eine Zuordnung mit Inhalt „null“ beginnt leer, statt beim Merken abzustürzen (Kritik 08.12. K-10 c).
func TestZuordnungNull(t *testing.T) {
	p := filepath.Join(t.TempDir(), "zuordnung.json")
	schreibe(t, p, "null")
	if z := ladeZuordnung(p); z == nil {
		t.Fatal("nil")
	}
	if err := merkeTests(p, "k", []string{"TestA"}); err != nil {
		t.Fatal(err)
	}
	if z := ladeZuordnung(p); len(z["k"]) != 1 {
		t.Errorf("%v", z)
	}
}

// nurGeaendert: geänderte Produktdatei, Testdatei im Ordner, geänderte Gruppendatei (F-1642), sonst nichts.
func TestNurGeaendert(t *testing.T) {
	ms := []Mutant{
		{Name: "a", Gruppe: "x", Datei: "internal/a/a.go"},
		{Name: "b", Gruppe: "y", Datei: "internal/b/b.go"},
		{Name: "c", Gruppe: "z", Datei: "internal/c/c.go"},
		{Name: "d", Gruppe: "w", Datei: "internal/d/d.go"},
	}
	geaendert := map[string]bool{"internal/a/a.go": true, "internal/b/b_test.go": true, "scripts/mutanten/z.json": true}
	var namen []string
	for _, m := range nurGeaendert(ms, geaendert, "scripts/mutanten") {
		namen = append(namen, m.Name)
	}
	if strings.Join(namen, ",") != "a,b,c" {
		t.Errorf("gewählt %v, will a,b,c", namen)
	}
	if g := gruppenOrdnerIn("../..", "."); g != "scripts/mutanten" {
		t.Errorf("gruppenOrdnerIn = %q", g)
	}
}
