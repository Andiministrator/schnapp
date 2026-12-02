// SPDX-License-Identifier: GPL-3.0-or-later

package annotate

import (
	"context"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Grenzfälle Karte #320 (Kritik Fable, F-1297 bis F-1302): "width" beim Text ist laut ADR-0021 Nachtrag 30 Punkt 8 in Pixeln der Ansicht „wie at“. Liegt
// ein Stauch-Streifen im Feld, müsste die feste Breite (Original) um den Streifen größer sein — so rechnet der Editor
// beim Aufziehen (canvas.zieheTextfeld). Beobachtung, was annotate setzt.
func TestTextfeldGrenzfallWidthUeberStreifen(t *testing.T) {
	d := dokument(t, 300, 100)
	if err := d.SetzeStreifen([]document.Streifen{{Von: 80, Bis: 120}}); err != nil { // 40 Spalten fehlen
		t.Fatal(err)
	}
	if _, err := Wende(context.Background(), d, lies(t,
		`{"annotations":[{"type":"text","at":[20,10],"text":"eins zwei drei vier fünf sechs","size":10,"width":100,"fill":"#FFFF00"}]}`)); err != nil {
		t.Fatal(err)
	}
	tx := d.Objekte()[len(d.Objekte())-1].(document.Text)
	links := d.ZuAnsicht(document.Pt(tx.Ort.X, tx.Ort.Y)).X
	rechts := d.ZuAnsicht(document.Pt(tx.Ort.X+tx.BreiteGrenze, tx.Ort.Y)).X
	t.Logf("feste Breite im Original %v; in der Ansicht reicht das Feld von %v bis %v (Breite %v, verlangt 100)",
		tx.BreiteGrenze, links, rechts, rechts-links)
	if rechts-links != 100 {
		t.Errorf("Feld in der Ansicht %v breit, verlangt 100 (Pixel der Ansicht)", rechts-links)
	}
}
