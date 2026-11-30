// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/json"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/fileformat"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

// ADR-0056 Punkt 5: --export=ZIEL.pdf schreibt ein einseitiges PDF ohne Metadaten; qpdf (wenn vorhanden) hält es für
// gültig.
func TestExportPDF(t *testing.T) {
	i18n.Setze(nil)
	dir := t.TempDir()
	quelle := filepath.Join(dir, "arbeit.png")
	d, err := document.Neu(testbild(40, 30, 7))
	if err != nil {
		t.Fatal(err)
	}
	var a bytes.Buffer
	if err := fileformat.SchreibeArbeitsdatei(&a, d, image.NewNRGBA(image.Rect(0, 0, 40, 30)), fileformat.Metadaten{}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(quelle, a.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	ziel := filepath.Join(dir, "aus.pdf")
	code, aus, fehler := fuehre(t, keineMonitore, "--export="+ziel, "--json", quelle)
	var e ergebnis
	if code != exitOK || fehler != "" || json.Unmarshal([]byte(aus), &e) != nil || e != (ergebnis{Path: ziel, Width: 40, Height: 30}) {
		t.Fatalf("Code %d, aus %q, fehler %q", code, aus, fehler)
	}
	b, err := os.ReadFile(ziel)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte("%PDF-1.4\n")) || !bytes.Contains(b, []byte("/MediaBox [0 0 30 22.5]")) ||
		bytes.Contains(b, []byte(dir)) || bytes.Contains(b, []byte("/Info")) {
		t.Errorf("PDF: Kopf, Seite oder Metadaten falsch")
	}
	t.Run("qpdf", func(t *testing.T) { // fremder Leser; in der CI installiert, lokal sichtbar übersprungen (F-714)
		q, err := exec.LookPath("qpdf")
		if err != nil {
			t.Skip("qpdf nicht installiert")
		}
		if aus, err := exec.Command(q, "--check", ziel).CombinedOutput(); err != nil {
			t.Errorf("qpdf --check: %v\n%s", err, aus)
		}
	})
}
