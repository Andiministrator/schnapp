// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/render"
)

// F-1379: Gedrehte Texte über vielen Nähten im Editor ohne Fenster. Der Editor zerlegt die Glyphen je Zeile (gemerkt,
// drehL.merk) und füllt je Bereich der Hülle einer Zeile (fuelleGedreht über jeStueck); gemessen wird ein ganzes Bild
// gegen dieselbe Grenze wie beim ungedrehten Text (editorBildZeit). 300 Spaltennähte und 50 Texte zu je vier Zeilen,
// um 30° und −135° gedreht, dazu eine Sprechblase mit Schild.
func TestEditorGedrehteTexteUeberVielenNaehten(t *testing.T) {
	var st []document.Streifen
	for i := 0; i < 300; i++ {
		st = append(st, document.Streifen{Von: 6 * i, Bis: 6*i + 1})
	}
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 2048, 1000)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeStreifen(st); err != nil {
		t.Fatal(err)
	}
	zeilen := strings.TrimSuffix(strings.Repeat("Gedrehter Text über Nähten\n", 4), "\n")
	for i := 0; i < 50; i++ {
		tx := document.Text{Ort: document.Pt(float64(40+(i%10)*170), float64(60+(i/10)*170)), Inhalt: zeilen,
			Schriftgrad: 14, Farbe: color.NRGBA{A: 255}}
		if i%7 == 0 {
			tx.Hintergrund = color.NRGBA{R: 255, G: 230, A: 255}
		}
		w := 30.0
		if i%2 == 1 {
			w = -135
		}
		g, _ := document.MitDrehung(tx, w)
		if _, err := d.Hinzufuegen(g); err != nil {
			t.Fatal(err)
		}
	}
	if err := render.Pruefe(d); err != nil {
		t.Fatalf("Budget: %v", err)
	}
	e := &editor{s: canvas.NeueSitzung(d)}
	s := time.Now()
	headlessBild(t, d.Groesse(), func(gtx layout.Context) { e.zeichneObjekte(gtx) }) // Fläche, Merker der Umrisse
	erstes := time.Since(s)
	s = time.Now()
	headlessBild(t, d.Groesse(), func(gtx layout.Context) { e.zeichneObjekte(gtx) })
	dt := time.Since(s)
	t.Logf("50 gedrehte Texte, 300 Nähte: ganzes Bild %v (erstes %v, Bereiche %d, Objektebene %v)", dt, erstes,
		e.objEbene.bereiche, e.objEbene.an)
	if editorBildZeit > 0 && dt > editorBildZeit {
		t.Errorf("ganzes Bild %v, Grenze %v", dt, editorBildZeit)
	}
	if editorBildZeit > 0 && erstes > 2*editorBildZeit {
		t.Errorf("erstes Bild %v, Grenze %v", erstes, 2*editorBildZeit)
	}
}
