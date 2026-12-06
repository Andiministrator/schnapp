// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// wurzelAttrappe legt eine Wurzel mit dem go.mod des Repos und tmp/mutanten an.
func wurzelAttrappe(t *testing.T) string {
	t.Helper()
	w := t.TempDir()
	if err := os.WriteFile(filepath.Join(w, "go.mod"), []byte(modulZeile+"\ngo 1.25\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(w, "tmp", "mutanten"), 0o755); err != nil {
		t.Fatal(err)
	}
	return w
}

// laufOrdnerSicher lässt nur echte Laufordner zu: kein fremdes Präfix, kein Verweis, keine leere Wurzel, kein
// anderes Repo, kein Ordner außerhalb von tmp/mutanten.
func TestLaufOrdnerSicher(t *testing.T) {
	w := wurzelAttrappe(t)
	eltern := filepath.Join(w, "tmp", "mutanten")
	gut := filepath.Join(eltern, "lauf-20261205-112036-1635930796")
	if err := os.MkdirAll(filepath.Join(gut, "baum"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := laufOrdnerSicher(w, gut); err != nil {
		t.Fatalf("echter Laufordner abgelehnt: %v", err)
	}
	ziel := t.TempDir()
	verweis := filepath.Join(eltern, "lauf-20261205-112036-1")
	if err := os.Symlink(ziel, verweis); err != nil {
		t.Fatal(err)
	}
	andere := filepath.Join(w, "tmp", "lauf-20261205-112036-2")
	if err := os.MkdirAll(andere, 0o755); err != nil {
		t.Fatal(err)
	}
	gocache := filepath.Join(eltern, "gocache")
	if err := os.MkdirAll(gocache, 0o755); err != nil {
		t.Fatal(err)
	}
	fremd := t.TempDir()
	if err := os.WriteFile(filepath.Join(fremd, "go.mod"), []byte("module anders\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, f := range []struct{ w, p string }{
		{w, verweis}, {w, andere}, {w, gocache}, {w, eltern}, {"", gut}, {w, ""}, {"/", gut},
		{fremd, gut}, {w, filepath.Join(eltern, "lauf-x")}, {w, gut + "/../../.."}, {"relativ", gut},
	} {
		if err := laufOrdnerSicher(f.w, f.p); err == nil {
			t.Errorf("%q / %q gilt als sicher", f.w, f.p)
		}
	}
	// Ein Verweis als tmp macht alles unsicher.
	w2 := wurzelAttrappe(t)
	if err := os.RemoveAll(filepath.Join(w2, "tmp")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(w, "tmp"), filepath.Join(w2, "tmp")); err != nil {
		t.Fatal(err)
	}
	if err := laufOrdnerSicher(w2, filepath.Join(w2, "tmp", "mutanten", filepath.Base(gut))); err == nil {
		t.Error("tmp als Verweis gilt als sicher")
	}
	if _, err := os.Stat(ziel); err != nil {
		t.Errorf("Ziel des Verweises angefasst: %v", err)
	}
}

// -raeumen entfernt nur alte Laufordner; -trocken listet nur; der Verweis und sein Ziel bleiben.
func TestRaeumeAlte(t *testing.T) {
	w := wurzelAttrappe(t)
	eltern := filepath.Join(w, "tmp", "mutanten")
	alt := filepath.Join(eltern, "lauf-20261201-000000-1")
	jung := filepath.Join(eltern, "lauf-20261205-230000-2")
	for _, p := range []string{alt, jung, filepath.Join(eltern, "gocache")} {
		if err := os.MkdirAll(filepath.Join(p, "x"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	jetzt := time.Now()
	if err := os.Chtimes(alt, jetzt.Add(-48*time.Hour), jetzt.Add(-48*time.Hour)); err != nil {
		t.Fatal(err)
	}
	ziel := t.TempDir()
	verweis := filepath.Join(eltern, "lauf-20261201-000000-3")
	if err := os.Symlink(ziel, verweis); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ziel, "wichtig"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(ziel, jetzt.Add(-48*time.Hour), jetzt.Add(-48*time.Hour)); err != nil {
		t.Fatal(err)
	}
	var aus bytes.Buffer
	raeumeAlte(w, true, jetzt, raeumAlter, &aus)
	if _, err := os.Stat(alt); err != nil || !strings.Contains(aus.String(), "entfiele: "+alt) {
		t.Fatalf("trocken: %v %q", err, aus.String())
	}
	aus.Reset()
	raeumeAlte(w, false, jetzt, raeumAlter, &aus)
	if _, err := os.Stat(alt); !os.IsNotExist(err) {
		t.Errorf("alter Ordner bleibt: %q", aus.String())
	}
	for _, p := range []string{jung, filepath.Join(eltern, "gocache"), filepath.Join(ziel, "wichtig")} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s entfernt: %v", p, err)
		}
	}
	if _, err := os.Lstat(verweis); err != nil {
		t.Errorf("Verweis entfernt: %v", err)
	}
}
