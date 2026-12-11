// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Andiministrator/schnapp/internal/errprefix"
)

// Übernommene Dateien von außen (ADR-0016 Nachtrag 10): Öffnet der Editor eine Datei außerhalb der Ablage, legt er sie
// als Aufnahme ab und merkt sich hier die SHA-256-Summe ihres Inhalts mit dem Pfad der Aufnahme. Dieselbe unveränderte
// Datei führt beim nächsten Öffnen zur vorhandenen Aufnahme. Die Liste ist nur lokal (neben dem Index, 0600) und eine
// Bequemlichkeit: Fehlt sie oder ist sie kaputt, entsteht höchstens eine weitere Kopie.

// importZeile ist eine Zeile der Liste. Erstellt ist die Erstellzeit aus dem snAP-Block der abgelegten Aufnahme
// (RFC 3339, UTC, Sekunden): Sie übersteht das Bearbeiten (Speichern behält sie), eine neue Aufnahme unter demselben
// Namen hat eine andere (F-1739: `{n}` vergibt die höchste Nummer nach dem Löschen wieder). Ältere Zeilen ohne Erstellt
// gelten weiter nur über den Pfad.
type importZeile struct {
	Summe    string `json:"sha256"`
	Pfad     string `json:"pfad"`
	Erstellt string `json:"erstellt,omitempty"`
}

// importDatei liefert den vollen Pfad der Aufnahme rel, wenn rel in der Ablage bleibt und dort eine reguläre Datei liegt.
func (b *Bibliothek) importDatei(rel string) (string, bool) {
	if rel == "" || strings.HasPrefix(rel, "/") || strings.Contains("/"+rel+"/", "/../") {
		return "", false
	}
	voll := filepath.Join(b.Orte.Ablage, filepath.FromSlash(rel))
	fi, err := os.Lstat(voll)
	if err != nil || !fi.Mode().IsRegular() {
		return "", false
	}
	return voll, true
}

// importErstellt liefert die Erstellzeit der Aufnahme rel aus ihrem snAP-Block, wenn sie als reguläre Datei in der
// Ablage liegt und eine eigene Erstellzeit trägt.
func (b *Bibliothek) importErstellt(rel string) (string, bool) {
	voll, ok := b.importDatei(rel)
	if !ok {
		return "", false
	}
	e, ausDatei, ok := b.liesEintragMit(voll, rel)
	if !ok || !ausDatei {
		return "", false
	}
	return e.Erstellt.UTC().Format(time.RFC3339), true
}

// importMax begrenzt das Lesen der Liste (eine Zeile ist rund 120 Byte; 8 MiB reichen für zehntausende Übernahmen).
const importMax = 8 << 20

// importPfad ist die Liste neben dem Index; ein eingestellter Ordner hat wie sein Index eine eigene
// (imports-<Kennung>.jsonl, ADR-0016 Nachtrag 13 Punkt 2, Kritik 11.12. K-4).
func (b *Bibliothek) importPfad() string {
	if k, ok := strings.CutPrefix(strings.TrimSuffix(filepath.Base(b.Orte.Index), ".jsonl"), "bibliothek-"); ok {
		return filepath.Join(filepath.Dir(b.Orte.Index), "imports-"+k+".jsonl")
	}
	return filepath.Join(filepath.Dir(b.Orte.Index), "imports.jsonl")
}

// Importiert liefert die Aufnahme (Pfad relativ zur Ablage), die aus einer Datei mit dem Inhalt summe (SHA-256)
// übernommen wurde, wenn sie noch als reguläre Datei in der Ablage liegt. Von den passenden Zeilen gilt die jüngste, die
// noch stimmt (Verify eb277ced W-4: nach Papierkorb und Wiederherstellen kann eine ältere wieder gelten). Trägt eine Zeile
// eine Erstellzeit, muss die Datei unter dem Pfad dieselbe haben; sonst liegt dort inzwischen eine andere Aufnahme
// (F-1739). Geprüft werden höchstens importPruefMax Zeilen.
func (b *Bibliothek) Importiert(summe []byte) (string, bool) {
	f, err := os.Open(b.importPfad())
	if err != nil {
		return "", false
	}
	defer f.Close()
	suche := hex.EncodeToString(summe)
	var passend []importZeile
	sc := bufio.NewScanner(io.LimitReader(f, importMax))
	for sc.Scan() {
		var z importZeile
		if json.Unmarshal(sc.Bytes(), &z) == nil && z.Summe == suche && z.Pfad != "" {
			passend = append(passend, z)
		}
	}
	for i, n := len(passend)-1, 0; i >= 0 && n < importPruefMax; i, n = i-1, n+1 {
		if b.importGilt(passend[i]) {
			return passend[i].Pfad, true
		}
	}
	return "", false
}

// importPruefMax begrenzt die Zeilen, die Importiert für eine Summe prüft (je Zeile ein Lstat und das Lesen der
// Metadaten); dieselbe Datei wird selten öfter übernommen.
const importPruefMax = 16

// importGilt sagt, ob die Zeile z noch auf ihre Aufnahme zeigt.
func (b *Bibliothek) importGilt(z importZeile) bool {
	if _, ok := b.importDatei(z.Pfad); !ok {
		return false
	}
	if z.Erstellt == "" {
		return true // ältere Zeile ohne Stand: gilt über den Pfad
	}
	erstellt, ok := b.importErstellt(z.Pfad)
	return ok && erstellt == z.Erstellt
}

// MerkeImport hängt die Übernahme der Datei mit dem Inhalt summe als Aufnahme rel an die Liste.
func (b *Bibliothek) MerkeImport(summe []byte, rel string) (fehler error) {
	defer errprefix.Defer("library", &fehler)
	if err := os.MkdirAll(filepath.Dir(b.importPfad()), 0o700); err != nil {
		return err
	}
	// Ohne lesbare Erstellzeit (keine Arbeitsdatei, Lesefehler) bleibt die Zeile wie früher ohne Stand.
	erstellt, _ := b.importErstellt(rel)
	zeile, err := json.Marshal(importZeile{Summe: hex.EncodeToString(summe), Pfad: rel, Erstellt: erstellt})
	if err != nil {
		return err
	}
	f, err := os.OpenFile(b.importPfad(), os.O_WRONLY|os.O_APPEND|os.O_CREATE|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(append(zeile, '\n'))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}
