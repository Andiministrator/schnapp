// SPDX-License-Identifier: GPL-3.0-or-later

package paketstand

// F-1607 (Karte #511): packaging/version.sh und packaging/freigabe-pruefen.sh in Wegwerf-Repos unter t.TempDir(), mit
// eigenem HOME. Fälle aus der Kritik zum Abschluss Sprint 16 (Fund 5e) und der Sitzungs-QA 07.12. (Q-12).

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// repo legt ein git-Repo mit Zweig main an, kopiert die beiden Skripte nach packaging/ und committet. git liefert die
// Ausgabe eines git-Aufrufs in diesem Repo; lauf startet ein Skript und gibt Ausgabe und Fehler zurück.
type repo struct {
	t    *testing.T
	dir  string
	heim string
}

func neuesRepo(t *testing.T) *repo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Fatal("git fehlt")
	}
	r := &repo{t: t, dir: t.TempDir(), heim: t.TempDir()}
	r.git("init", "-q", "-b", "main")
	for _, n := range []string{"version.sh", "freigabe-pruefen.sh"} {
		b, err := os.ReadFile(filepath.Join(wurzel, "packaging", n))
		if err != nil {
			t.Fatal(err)
		}
		r.schreibe("packaging/"+n, string(b), 0o755)
	}
	r.schreibe("README.md", "probe\n", 0o644)
	r.commit("erster")
	return r
}

func (r *repo) umgebung() []string {
	return append(os.Environ(), "HOME="+r.heim, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_AUTHOR_NAME=probe", "GIT_AUTHOR_EMAIL=probe@example.invalid",
		"GIT_COMMITTER_NAME=probe", "GIT_COMMITTER_EMAIL=probe@example.invalid", "LC_ALL=C")
}

func (r *repo) git(args ...string) string {
	r.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	cmd.Env = r.umgebung()
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (r *repo) schreibe(pfad, inhalt string, modus os.FileMode) {
	r.t.Helper()
	p := filepath.Join(r.dir, filepath.FromSlash(pfad))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(inhalt), modus); err != nil {
		r.t.Fatal(err)
	}
}

func (r *repo) commit(nachricht string) {
	r.t.Helper()
	r.git("add", "-A")
	r.git("commit", "-q", "-m", nachricht)
}

// lauf startet ein Skript (Pfad relativ zum Repo) im Ordner dir.
func (r *repo) lauf(dir, skript string, args ...string) (string, error) {
	cmd := exec.Command(filepath.Join(dir, filepath.FromSlash(skript)), args...)
	cmd.Dir = dir
	cmd.Env = r.umgebung()
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func TestVersionSh(t *testing.T) {
	t.Run("auf dem Tag", func(t *testing.T) {
		r := neuesRepo(t)
		r.git("tag", "-a", "v0.9.0", "-m", "x")
		if v, err := r.lauf(r.dir, "packaging/version.sh"); err != nil || v != "0.9.0" {
			t.Errorf("version.sh = %q, %v; will 0.9.0", v, err)
		}
	})
	t.Run("nach dem Tag und schmutzig", func(t *testing.T) {
		r := neuesRepo(t)
		r.git("tag", "v0.9.0")
		r.schreibe("a.txt", "1\n", 0o644)
		r.commit("zwei")
		r.schreibe("a.txt", "2\n", 0o644)
		r.commit("drei")
		kurz := r.git("rev-parse", "--short", "HEAD")
		if v, err := r.lauf(r.dir, "packaging/version.sh"); err != nil || v != "0.9.0+git.2.g"+kurz {
			t.Errorf("version.sh = %q, %v; will 0.9.0+git.2.g%s", v, err, kurz)
		}
		r.schreibe("a.txt", "3\n", 0o644)
		if v, err := r.lauf(r.dir, "packaging/version.sh"); err != nil || v != "0.9.0+git.2.g"+kurz+".dirty" {
			t.Errorf("schmutzig: version.sh = %q, %v", v, err)
		}
	})
	for _, c := range []struct {
		name, tag, meldung string
	}{
		{"ohne Tag", "", "kein v-Tag"},
		{"Vorab-Tag", "v1.0.0-rc1", "kein vX.Y.Z"},
		{"zweistelliger Tag", "v1.0", "kein vX.Y.Z"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := neuesRepo(t)
			if c.tag != "" {
				r.git("tag", c.tag)
			}
			if v, err := r.lauf(r.dir, "packaging/version.sh"); err == nil || !strings.Contains(v, c.meldung) {
				t.Errorf("version.sh = %q, %v; will Fehler mit %q", v, err, c.meldung)
			}
		})
	}
	t.Run("Quellen in einem fremden Repo", func(t *testing.T) {
		r := neuesRepo(t)
		b, err := os.ReadFile(filepath.Join(r.dir, "packaging", "version.sh"))
		if err != nil {
			t.Fatal(err)
		}
		r.schreibe("quelle/packaging/version.sh", string(b), 0o755)
		r.commit("ausgepackter Tarball im fremden Repo")
		r.git("tag", "v5.0.0")
		if v, err := r.lauf(filepath.Join(r.dir, "quelle"), "packaging/version.sh"); err == nil || !strings.Contains(v, "nicht die Wurzel") {
			t.Errorf("version.sh = %q, %v; will Fehler „nicht die Wurzel“", v, err)
		}
	})
	t.Run("flacher Klon ohne Tags", func(t *testing.T) {
		r := neuesRepo(t)
		r.git("tag", "v0.9.0")
		r.schreibe("a.txt", "1\n", 0o644)
		r.commit("zwei")
		klon := filepath.Join(t.TempDir(), "klon")
		r.git("clone", "-q", "--depth", "1", "--no-tags", "file://"+r.dir, klon)
		if v, err := r.lauf(klon, "packaging/version.sh"); err == nil || !strings.Contains(v, "kein v-Tag") {
			t.Errorf("version.sh = %q, %v; will Fehler „kein v-Tag“", v, err)
		}
	})
}

func TestFreigabePruefen(t *testing.T) {
	const gut = "{\n  outputs = { self }: let\n      # Freigabe: basis = \"0.9.0\"; freigabe = true;\n      basis = \"0.9.0\";\n      freigabe = true;\n    in { };\n}\n"
	for _, c := range []struct {
		name, flake string
		ok          bool
	}{
		{"normal", gut, true},
		{"CRLF", strings.ReplaceAll(gut, "\n", "\r\n"), true},
		{"Kommentar hinter der Zeile", strings.Replace(gut, "      freigabe = true;\n", "      freigabe = true; # Tag\n", 1), true},
		{"freigabe false", strings.Replace(gut, "      freigabe = true;\n", "      freigabe = false;\n", 1), false},
		{"nur im Zeilenkommentar", strings.Replace(gut, "      freigabe = true;\n", "      # freigabe = true;\n      freigabe = false;\n", 1), false},
		{"nur im Blockkommentar", strings.Replace(gut, "      freigabe = true;\n", "      /*\n      freigabe = true;\n      */\n      freigabe = false;\n", 1), false},
		{"Blockkommentar in einer Zeile", strings.Replace(gut, "      freigabe = true;\n", "      /* freigabe = true; */\n      freigabe = false;\n", 1), false},
		{"doppelte Zuweisung", strings.Replace(gut, "      freigabe = true;\n", "      freigabe = true;\n      freigabe = true;\n", 1), false},
		{"Punkt als Joker", strings.Replace(gut, "      basis = \"0.9.0\";\n", "      basis = \"0x9y0\";\n", 1), false},
		{"andere basis", strings.Replace(gut, "      basis = \"0.9.0\";\n", "      basis = \"0.8.0\";\n", 1), false},
		// Sitzungskritik 10.12. K-9
		{"doppelte basis", strings.Replace(gut, "      basis = \"0.9.0\";\n", "      basis = \"0.9.0\";\n      basis = \"0.9.0\";\n", 1), false},
		{"freigabe fehlt", strings.Replace(gut, "      freigabe = true;\n", "", 1), false},
		{"Tabs", strings.ReplaceAll(gut, "      ", "\t\t"), true},
		{"Zuweisung über zwei Zeilen", strings.Replace(gut, "      freigabe = true;\n", "      freigabe =\n        true;\n", 1), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.name != "normal" && c.flake == gut {
				t.Fatal("Fall ändert das Beispiel nicht")
			}
			r := neuesRepo(t)
			r.schreibe("flake.nix", c.flake, 0o644)
			r.schreibe("docs/releases/v0.9.0.md", "Notizen\n", 0o644)
			r.commit("Freigabe")
			r.git("tag", "-a", "v0.9.0", "-m", "Schnapp 0.9.0")
			aus, err := r.lauf(r.dir, "packaging/freigabe-pruefen.sh", "v0.9.0")
			if (err == nil) != c.ok {
				t.Errorf("Exit %v, will ok=%v:\n%s", err, c.ok, aus)
			}
			if c.ok && !strings.Contains(aus, "Freigabe v0.9.0 in Ordnung") {
				t.Errorf("Ausgabe ohne Bestätigung:\n%s", aus)
			}
		})
	}
	t.Run("Notizen fehlen", func(t *testing.T) {
		r := neuesRepo(t)
		r.schreibe("flake.nix", gut, 0o644)
		r.commit("ohne Notizen")
		r.git("tag", "v0.9.0")
		if aus, err := r.lauf(r.dir, "packaging/freigabe-pruefen.sh", "v0.9.0"); err == nil || !strings.Contains(aus, "Notizen fehlen") {
			t.Errorf("Exit %v, will Fehler „Notizen fehlen“:\n%s", err, aus)
		}
	})
	t.Run("nicht auf main", func(t *testing.T) {
		r := neuesRepo(t)
		r.git("checkout", "-q", "-b", "seite")
		r.schreibe("flake.nix", gut, 0o644)
		r.schreibe("docs/releases/v0.9.0.md", "Notizen\n", 0o644)
		r.commit("auf einem Seitenzweig")
		r.git("tag", "v0.9.0")
		if aus, err := r.lauf(r.dir, "packaging/freigabe-pruefen.sh", "v0.9.0"); err == nil || !strings.Contains(aus, "liegt nicht auf main") {
			t.Errorf("Exit %v, will Fehler „liegt nicht auf main“:\n%s", err, aus)
		}
	})
}
