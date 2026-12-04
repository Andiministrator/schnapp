// SPDX-License-Identifier: GPL-3.0-or-later

package rescue

import (
	"encoding/json"
	"image"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/document"
)

// formDok schwärzt in bild(64, 64) ein Lasso und weichzeichnet eine Ellipse (beides in Form, ADR-0063 Nachtrag 4).
func formDok(t *testing.T) *document.Dokument {
	t.Helper()
	d, err := document.Neu(bild(64, 64))
	if err != nil {
		t.Fatal(err)
	}
	lasso := []document.Punkt{document.Pt(3.25, 4.5), document.Pt(40.75, 8), document.Pt(20.5, 30.25)}
	if err := d.Schwaerzen(image.Rect(0, 0, 64, 64), document.Schwaerzung{Block: 8, Mosaik: 4, Form: &lasso}); err != nil {
		t.Fatal(err)
	}
	el := document.EllipsenVieleck(document.R(document.Pt(20, 30), document.Pt(60, 60)))
	if err := d.Schwaerzen(image.Rect(0, 0, 64, 64), document.Schwaerzung{Weich: 5, Form: &el}); err != nil {
		t.Fatal(err)
	}
	return d
}

// Mit einer Form schreibt Erzeuge Fassung 3 und das Feld „form“ in Hundertsteln; Anwenden auf das Ausgangsbild ergibt
// dieselben Pixel (ADR-0063 Nachtrag 4). Ohne Form bleibt es bei 1 bzw. 2.
func TestRundlaufForm(t *testing.T) {
	pfad, k := ausgang(t, "datei")
	ort := filepath.Join(t.TempDir(), "state", "schnapp", "rescue")
	d := formDok(t)
	kp, err := Erzeuge(d, k, time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if kp.Format != Format || Format != 3 {
		t.Errorf("Fassung %d", kp.Format)
	}
	if f := kp.Schwaerzungen[0].Form; len(f) != 6 || f[0] != 325 || f[1] != 450 || f[5] != 3025 {
		t.Errorf("Form im JSON %v", f)
	}
	if err := Schreibe(ort, kp); err != nil {
		t.Fatal(err)
	}
	gelesen, err := Lies(ort, pfad)
	if err != nil {
		t.Fatal(err)
	}
	neu, err := document.Neu(bild(64, 64))
	if err != nil {
		t.Fatal(err)
	}
	// Das Mosaik ist zufällig: verglichen wird, welche Pixel sich ändern, und beim Weichzeichnen der Wert.
	if err := Anwenden(neu, gelesen, nil); err != nil {
		t.Fatal(err)
	}
	roh := bild(64, 64)
	a, b := d.OriginalBild(), neu.OriginalBild()
	for y := range 64 {
		for x := range 64 {
			i := a.PixOffset(x, y)
			gleichRoh := string(a.Pix[i:i+4]) == string(roh.Pix[i:i+4])
			if gleichRoh != (string(b.Pix[i:i+4]) == string(roh.Pix[i:i+4])) {
				t.Fatalf("Pixel (%d,%d): geändert in der Sitzung %v, nach dem Wiederherstellen %v", x, y, !gleichRoh, gleichRoh)
			}
			if y >= 40 && string(a.Pix[i:i+4]) != string(b.Pix[i:i+4]) { // nur Weichzeichnen, ohne Zufall
				t.Fatalf("Pixel (%d,%d) nach dem Weichzeichnen in Form verschieden", x, y)
			}
		}
	}
	if ohne, _ := Erzeuge(neuDok(t), k, time.Now()); ohne.Format != FormatOhneWeich {
		t.Errorf("ohne Form und Weichzeichnen Fassung %d", ohne.Format)
	}
}

// Eine Form in einer Kopie der Fassung 2 (präpariert), eine ungerade Zahl von Werten oder eine Form ohne Pixel im Bild
// lehnt Anwenden ab und lässt das Dokument unverändert; eine Kopie der Fassung 4 liest Lies nicht (ErrNeuer).
func TestAnwendenPraepariertForm(t *testing.T) {
	_, k := ausgang(t, "datei")
	for name, f := range map[string]struct {
		format int
		form   []int64
	}{
		"Fassung 2":    {2, []int64{0, 0, 2000, 0, 0, 2000}},
		"ungerade":     {3, []int64{0, 0, 2000, 0, 0, 2000, 7}}, // drei gültige Punkte und ein Rest
		"zwei Punkte":  {3, []int64{0, 0, 2000, 2000}},
		"ohne Pixel":   {3, []int64{900000, 900000, 910000, 900000, 900000, 910000}},
		"zu weit":      {3, []int64{0, 0, 1e9, 0, 0, 2000}},
		"keine Punkte": {3, []int64{}},
	} {
		d, _ := document.Neu(bild(64, 64))
		vorher := string(d.OriginalBild().Pix)
		kp, _ := Erzeuge(d, k, time.Now())
		kp.Format = f.format
		kp.Schwaerzungen = []Schwaerzung{{Bereich: [4]int{2, 2, 6, 6}, Farbe: "#000000ff"},
			{Bereich: [4]int{0, 0, 30, 30}, Farbe: "#000000ff", Form: f.form}}
		if err := Anwenden(d, &kp, nil); err == nil {
			t.Errorf("%s: angewendet", name)
		}
		if string(d.OriginalBild().Pix) != vorher {
			t.Errorf("%s: Dokument verändert", name)
		}
	}
	// Eine leere Liste im JSON ist „form“: [] — kein Rechteck: sie wird oben abgelehnt; fehlt das Feld, gilt das Rechteck.
	var s Schwaerzung
	if err := json.Unmarshal([]byte(`{"bereich":[0,0,4,4],"farbe":"#000000ff"}`), &s); err != nil || s.Form != nil {
		t.Errorf("ohne Feld: %v %v", err, s.Form)
	}
	daten, _ := json.Marshal(Schwaerzung{Farbe: "#000000ff"})
	if strings.Contains(string(daten), "form") {
		t.Errorf("Feld form ohne Form geschrieben: %s", daten)
	}
}
