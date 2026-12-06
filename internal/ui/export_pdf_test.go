// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/portal"
)

// ADR-0056 Punkt 5 (Kritik f81ecde K-2): Der Export-Dialog trägt PDF als vierten Filter; mit Filter 3 und einem Namen
// ohne Endung schreibt der Editor name.pdf.
func TestExportDialogPDF(t *testing.T) {
	e := testEditor(t)
	anfragen := make(chan portal.Anfrage, 1)
	alt := exportDialog
	exportDialog = func(_ context.Context, a portal.Anfrage) (portal.Ergebnis, error) {
		anfragen <- a
		return portal.Ergebnis{}, portal.ErrAbgebrochen
	}
	t.Cleanup(func() { exportDialog = alt })
	e.exportStarten()
	a := <-anfragen
	if len(a.Filter) != 6 || a.Filter[3].Globs[0] != "*.pdf" || a.Filter[3].MIMEs[0] != "application/pdf" ||
		a.Filter[4].Globs[0] != "*.gif" || // GIF als fünfter (ADR-0067)
		a.Filter[5].Globs[0] != "*.webp" || a.Filter[5].MIMEs[0] != "image/webp" { // WebP als sechster (ADR-0068 Nachtrag 1)
		t.Fatalf("Filter %+v", a.Filter)
	}
	for !e.exportAbholen() {
	}
	ziel := filepath.Join(t.TempDir(), "bericht")
	e.exportFertig(exportErgebnis{ergebnis: portal.Ergebnis{URI: "file://" + ziel, Filter: 3}})
	b, err := os.ReadFile(ziel + ".pdf")
	if err != nil {
		t.Fatalf("kein PDF: %v (Meldung %q)", err, e.meldung.Text)
	}
	if !bytes.HasPrefix(b, []byte("%PDF-1.4\n")) || !strings.Contains(e.meldung.Text, "bericht.pdf") {
		t.Errorf("Kopf %q, Meldung %q", b[:min(len(b), 9)], e.meldung.Text)
	}
}
