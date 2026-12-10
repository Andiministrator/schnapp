// SPDX-License-Identifier: GPL-3.0-or-later

package capture

import (
	"context"
	"errors"
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/wloutputs"
)

// ADR-0079 Nachtrag 1 Punkt 1: Die gelesene Datei wird als Kopie gemerkt, auch wenn die Aufnahme danach scheitert;
// eine Datei, die älter ist als die Anfrage, und eine unlesbare nicht.
func TestPortalMerktKopie(t *testing.T) {
	pfad := schreibeBild(t, 320, 100)
	d := &dialogAttrappe{uri: "file://" + pfad}
	p := neuesTestPortal(d, zweiMonitore)
	if _, err := p.Alle(context.Background(), Optionen{}); err != nil {
		t.Fatal(err)
	}
	ks := p.Kopien()
	if len(ks) != 1 || ks[0].Pfad != pfad || ks[0].Inode == 0 || ks[0].Groesse == 0 || ks[0].Zeit == 0 {
		t.Fatalf("Kopien %+v, erwartet eine für %s", ks, pfad)
	}
	ks[0].Pfad = "verändert" // Kopien liefert eine Kopie der Liste
	if p.Kopien()[0].Pfad != pfad {
		t.Error("Kopien gibt die eigene Liste heraus")
	}

	// Aufnahme scheitert nach dem Lesen (Lage passt nicht): Die Datei liegt trotzdem da.
	schief := neuesTestPortal(&dialogAttrappe{uri: "file://" + pfad},
		[]wloutputs.Lage{{Name: "A", Bereich: image.Rect(0, 0, 100, 10)}})
	if _, err := schief.Bildschirm(context.Background(), "A", Optionen{}); !errors.Is(err, ErrLageUnpassend) {
		t.Fatalf("ohne passende Lage: %v", err)
	}
	if n := len(schief.Kopien()); n != 1 {
		t.Errorf("nach gescheitertem Ausschnitt %d Kopien, erwartet 1", n)
	}

	// Älter als die Anfrage: nicht vom Portal für diese Anfrage angelegt.
	alt := time.Now().Add(-time.Hour)
	if err := os.Chtimes(pfad, alt, alt); err != nil {
		t.Fatal(err)
	}
	q := neuesTestPortal(&dialogAttrappe{uri: "file://" + pfad}, zweiMonitore)
	if _, err := q.Alle(context.Background(), Optionen{}); err != nil {
		t.Fatal(err)
	}
	if ks := q.Kopien(); len(ks) != 0 {
		t.Errorf("alte Datei gemerkt: %+v", ks)
	}

	// Unlesbar (kein Bild): nicht gemerkt.
	kaputt := filepath.Join(t.TempDir(), "Screenshot.png")
	if err := os.WriteFile(kaputt, []byte("kein Bild"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := neuesTestPortal(&dialogAttrappe{uri: "file://" + kaputt}, zweiMonitore)
	if _, err := r.Alle(context.Background(), Optionen{}); !errors.Is(err, ErrPortalBild) {
		t.Fatalf("kaputtes Bild: %v", err)
	}
	if ks := r.Kopien(); len(ks) != 0 {
		t.Errorf("unlesbare Datei gemerkt: %+v", ks)
	}
}

// Grenze der Änderungszeit: Eine Datei aus derselben und der vorigen Sekunde zählt, eine aus zwei Sekunden davor nicht.
func TestKopieAusZeitgrenze(t *testing.T) {
	pfad := schreibeBild(t, 2, 2)
	st, err := os.Stat(pfad)
	if err != nil {
		t.Fatal(err)
	}
	m := st.ModTime()
	if kopieAus(pfad, st, m.Truncate(time.Second).Add(999*time.Millisecond)) == nil {
		t.Error("Datei aus derselben Sekunde wie der Anfragebeginn nicht gemerkt")
	}
	// Eine Sekunde Spielraum (FAT und exFAT speichern gerade Sekunden, Kritik 10.12. K-8 Punkt 3).
	if kopieAus(pfad, st, m.Truncate(time.Second).Add(time.Second)) == nil {
		t.Error("Datei aus der Sekunde vor dem Anfragebeginn nicht gemerkt")
	}
	if kopieAus(pfad, st, m.Truncate(time.Second).Add(2*time.Second)) != nil {
		t.Error("Datei aus zwei Sekunden vor dem Anfragebeginn gemerkt")
	}
}

// kopieVon liest die Angaben einer Datei wie ladePortalBild.
func kopieVon(t *testing.T, pfad string) Kopie {
	t.Helper()
	st, err := os.Stat(pfad)
	if err != nil {
		t.Fatal(err)
	}
	k := kopieAus(pfad, st, time.Time{})
	if k == nil {
		t.Fatal("kopieAus: nil")
	}
	return *k
}

// ADR-0079 Nachtrag 1 Punkt 4: gelöscht wird nur genau die gelesene Datei, nie in der Bibliothek.
func TestLoescheKopie(t *testing.T) {
	ablage := t.TempDir()
	besteht := func(p string) bool { _, err := os.Lstat(p); return err == nil }

	t.Run("gleich", func(t *testing.T) {
		p := schreibeBild(t, 3, 3)
		if err := LoescheKopie(kopieVon(t, p), ablage); err != nil || besteht(p) {
			t.Fatalf("Fehler %v, Datei noch da: %v", err, besteht(p))
		}
		if err := LoescheKopie(kopieVon2(p), ablage); err != nil {
			t.Errorf("schon fehlend: %v", err)
		}
	})
	t.Run("ersetzt", func(t *testing.T) {
		p := schreibeBild(t, 3, 3)
		k := kopieVon(t, p)
		// Gleicher Inhalt, gleiche Größe und Änderungszeit, nur eine andere Datei (Inode): bleibt.
		inhalt, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		neu := p + ".neu"
		if err := os.WriteFile(neu, inhalt, 0o600); err != nil {
			t.Fatal(err)
		}
		zeit := time.Unix(0, k.Zeit)
		if err := os.Chtimes(neu, zeit, zeit); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(neu, p); err != nil {
			t.Fatal(err)
		}
		if err := LoescheKopie(k, ablage); !errors.Is(err, ErrKopieGeaendert) || !besteht(p) {
			t.Errorf("ersetzte Datei: %v, noch da: %v", err, besteht(p))
		}
	})
	t.Run("verändert", func(t *testing.T) {
		p := schreibeBild(t, 3, 3)
		k := kopieVon(t, p)
		f, err := os.OpenFile(p, os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte("x")); err != nil {
			t.Fatal(err)
		}
		f.Close()
		zeit := time.Unix(0, k.Zeit) // nur die Größe weicht ab
		if err := os.Chtimes(p, zeit, zeit); err != nil {
			t.Fatal(err)
		}
		if err := LoescheKopie(k, ablage); !errors.Is(err, ErrKopieGeaendert) || !besteht(p) {
			t.Errorf("veränderte Datei: %v, noch da: %v", err, besteht(p))
		}
	})
	t.Run("Zeit", func(t *testing.T) {
		p := schreibeBild(t, 3, 3)
		k := kopieVon(t, p)
		k.Zeit++
		if err := LoescheKopie(k, ablage); !errors.Is(err, ErrKopieGeaendert) || !besteht(p) {
			t.Errorf("andere Änderungszeit: %v, noch da: %v", err, besteht(p))
		}
	})
	t.Run("Symlink", func(t *testing.T) {
		ziel := schreibeBild(t, 3, 3)
		k := kopieVon(t, ziel)
		link := filepath.Join(t.TempDir(), "Screenshot.png")
		if err := os.Symlink(ziel, link); err != nil {
			t.Fatal(err)
		}
		k.Pfad = link
		if err := LoescheKopie(k, ablage); !errors.Is(err, ErrKopieGeaendert) || !besteht(link) || !besteht(ziel) {
			t.Errorf("Symlink: %v", err)
		}
	})
	t.Run("Bibliothek", func(t *testing.T) {
		p := filepath.Join(ablage, "2026-12", "Screenshot.png")
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := LoescheKopie(kopieVon(t, p), ablage); !errors.Is(err, ErrKopieInBibliothek) || !besteht(p) {
			t.Errorf("in der Ablage: %v", err)
		}
		// Über einen verlinkten Ordner in die Ablage.
		link := filepath.Join(t.TempDir(), "zur-ablage")
		if err := os.Symlink(filepath.Dir(p), link); err != nil {
			t.Fatal(err)
		}
		k := kopieVon(t, p)
		k.Pfad = filepath.Join(link, "Screenshot.png")
		if err := LoescheKopie(k, ablage); !errors.Is(err, ErrKopieInBibliothek) || !besteht(p) {
			t.Errorf("über verlinkten Ordner: %v", err)
		}
		// Die Ablage selbst ist verlinkt.
		ablageLink := filepath.Join(t.TempDir(), "ablage")
		if err := os.Symlink(ablage, ablageLink); err != nil {
			t.Fatal(err)
		}
		if err := LoescheKopie(kopieVon(t, p), ablageLink); !errors.Is(err, ErrKopieInBibliothek) || !besteht(p) {
			t.Errorf("Ablage als Link: %v", err)
		}
	})
	t.Run("Ordner mit zwei Punkten in der Ablage", func(t *testing.T) {
		// „..daten“ liegt in der Ablage, auch wenn der relative Pfad mit „..“ beginnt.
		p := filepath.Join(ablage, "..daten", "Screenshot.png")
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := LoescheKopie(kopieVon(t, p), ablage); !errors.Is(err, ErrKopieInBibliothek) || !besteht(p) {
			t.Errorf("„..daten“ in der Ablage: %v", err)
		}
	})
	t.Run("Ablage leer oder relativ", func(t *testing.T) {
		p := schreibeBild(t, 3, 3)
		for _, ab := range []string{"", "schnapp"} {
			if err := LoescheKopie(kopieVon(t, p), ab); !errors.Is(err, ErrKopieInBibliothek) || !besteht(p) {
				t.Errorf("Ablage %q: %v", ab, err)
			}
		}
	})
	t.Run("leerer Ordner gleichen Namens", func(t *testing.T) {
		// Ein Verzeichnis unter dem Namen der Kopie wird nie entfernt (unlinkat ohne rmdir).
		d := filepath.Join(t.TempDir(), "Screenshot.png")
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
		st, err := os.Stat(d)
		if err != nil {
			t.Fatal(err)
		}
		k := *kopieAus(d, st, time.Time{})
		if err := LoescheKopie(k, ablage); !errors.Is(err, ErrKopieGeaendert) || !besteht(d) {
			t.Errorf("Ordner: %v", err)
		}
	})
	t.Run("relativ", func(t *testing.T) {
		if err := LoescheKopie(Kopie{Pfad: "Screenshot.png"}, ablage); !errors.Is(err, ErrKopieGeaendert) {
			t.Errorf("relativer Pfad: %v", err)
		}
	})
	t.Run("Nachbar der Ablage", func(t *testing.T) {
		// Ein Ordner, dessen Name mit dem der Ablage beginnt, liegt nicht darunter.
		basis := t.TempDir()
		eigene := filepath.Join(basis, "ablage")
		p := filepath.Join(basis, "ablage-nachbar", "Screenshot.png")
		for _, o := range []string{eigene, filepath.Dir(p)} {
			if err := os.Mkdir(o, 0o700); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := LoescheKopie(kopieVon(t, p), eigene); err != nil || besteht(p) {
			t.Errorf("Nachbarordner: %v, noch da: %v", err, besteht(p))
		}
	})
}

// kopieVon2 baut die Angaben einer schon gelöschten Datei (nur der Pfad zählt).
func kopieVon2(p string) Kopie { return Kopie{Pfad: p} }
