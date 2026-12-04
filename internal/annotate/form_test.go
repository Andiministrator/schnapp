// SPDX-License-Identifier: GPL-3.0-or-later

package annotate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"reflect"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

// Schwärzen in Form über --annotate (ADR-0030 Nachtrag 17, F-1417): dieselbe Rechnung wie das Werkzeug Bereich des
// Editors (canvas.SchwaerzForm, ADR-0063 Nachtrag 4).

// musterDokument ist ein Dokument w×h mit einem Muster (jedes Pixel anders), damit Verpixeln und Weichzeichnen
// sichtbar wirken; mit Streifen st (Nähte) und Zuschnitt z (leer: keiner).
func musterDokument(t *testing.T, w, h int, st []document.Streifen, z image.Rectangle) *document.Dokument {
	t.Helper()
	o := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			o.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 7), G: uint8(y * 11), B: uint8((x + y) * 3), A: 0xFF})
		}
	}
	d, err := document.Neu(o)
	if err != nil {
		t.Fatal(err)
	}
	if !z.Empty() {
		if err := d.SetzeZuschnitt(z); err != nil {
			t.Fatal(err)
		}
	}
	if st != nil {
		if err := d.SetzeStreifen(st); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

// editorBereich zieht im Editor mit dem Werkzeug Bereich in der Form f von a nach b (Lasso: über die Punkte zug) und
// liefert die Sitzung mit dem stehenden Bereich (Zoom 1: Fensterpunkte = Ansichtspunkte).
func editorBereich(t *testing.T, d *document.Dokument, f canvas.BereichForm, zug []document.Punkt) (*canvas.Sitzung, canvas.Bereich) {
	t.Helper()
	s := canvas.NeueSitzung(d)
	s.Abb = canvas.Abbildung{Zoom: 1}
	s.SetzeWerkzeug(canvas.WerkzeugBereich)
	s.SetzeBereichForm(f)
	s.Druecken(zug[0], canvas.TastePrimaer)
	for _, p := range zug[1:] {
		s.Ziehen(p)
	}
	s.Loslassen(zug[len(zug)-1])
	b, ok := s.Bereich()
	if !ok {
		t.Fatalf("Form %v: kein Bereich nach dem Zug", f)
	}
	return s, b
}

// eintragJSON ist der Eintrag von --annotate zum Bereich b des Editors.
func eintragJSON(typ string, b canvas.Bereich) string {
	if b.Form == canvas.BereichLasso {
		pts := make([][2]float64, len(b.Punkte))
		for i, p := range b.Punkte {
			pts[i] = [2]float64{p.X, p.Y}
		}
		j, _ := json.Marshal(pts)
		return fmt.Sprintf(`{"type":%q,"points":%s}`, typ, j)
	}
	form := "rect"
	if b.Form == canvas.BereichEllipse {
		form = "ellipse"
	}
	r := b.Rahmen
	return fmt.Sprintf(`{"type":%q,"from":[%g,%g],"to":[%g,%g],"shape":%q}`, typ, r.Min.X, r.Min.Y, r.Max.X, r.Max.Y, form)
}

// lassoZug ist ein Zug für das Lasso: ein unregelmäßiges Fünfeck um m, in kleinen Schritten.
func lassoZug(m document.Punkt, r float64) []document.Punkt {
	ecken := []document.Punkt{
		document.Pt(m.X-r, m.Y-r*0.4), document.Pt(m.X+r*0.2, m.Y-r), document.Pt(m.X+r, m.Y-r*0.1),
		document.Pt(m.X+r*0.5, m.Y+r), document.Pt(m.X-r*0.7, m.Y+r*0.8),
	}
	var zug []document.Punkt
	for i, a := range ecken {
		b := ecken[(i+1)%len(ecken)]
		for k := range 12 {
			v := float64(k) / 12
			zug = append(zug, document.Pt(a.X+(b.X-a.X)*v, a.Y+(b.Y-a.Y)*v))
		}
	}
	return zug
}

// formLage ist eine Lage für den Vergleich mit dem Editor: Streifen, Zuschnitt und der Zug.
type formLage struct {
	name string
	st   []document.Streifen
	z    image.Rectangle
	a, b document.Punkt // Rahmen für Rechteck und Ellipse
}

var formLagen = []formLage{
	{name: "frei", a: document.Pt(20.5, 15), b: document.Pt(130, 97.25)},
	{name: "naht", st: []document.Streifen{{Von: 60, Bis: 90}, {Zeilen: true, Von: 50, Bis: 70}}, a: document.Pt(30, 20), b: document.Pt(120, 90)},
	{name: "zuschnitt", st: []document.Streifen{{Von: 80, Bis: 95}}, z: image.Rect(10, 5, 190, 150), a: document.Pt(5, 5), b: document.Pt(110, 100)},
}

// TestFormWieEditor: Für jede Art (redact, pixelate, blur), jede Form (Rechteck, Ellipse, Vieleck) und jede Lage
// (frei, über Nähten beider Achsen, mit Zuschnitt) ist das Original nach --annotate bitgleich zu dem nach dem Werkzeug
// Bereich des Editors, und es hat sich etwas geändert.
func TestFormWieEditor(t *testing.T) {
	for _, lage := range formLagen {
		for _, typ := range []string{"redact", "pixelate", "blur"} {
			for _, f := range canvas.BereichFormen {
				name := fmt.Sprintf("%s/%s/%v", lage.name, typ, f)
				ed := musterDokument(t, 200, 160, lage.st, lage.z)
				an := musterDokument(t, 200, 160, lage.st, lage.z)
				zug := []document.Punkt{lage.a, document.Pt((lage.a.X+lage.b.X)/2, (lage.a.Y+lage.b.Y)/2), lage.b}
				if f == canvas.BereichLasso {
					m := document.Pt((lage.a.X+lage.b.X)/2, (lage.a.Y+lage.b.Y)/2)
					zug = lassoZug(m, min(lage.b.X-lage.a.X, lage.b.Y-lage.a.Y)/2)
				}
				s, b := editorBereich(t, ed, f, zug)
				if g := s.BereichSchwaerzen(schwaerzArt(typ)); g != canvas.BereichGeht {
					t.Fatalf("%s: Editor %v", name, g)
				}
				spec := `{"annotations":[` + eintragJSON(typ, b) + `]}`
				erg, err := Wende(context.Background(), an, lies(t, spec))
				if err != nil || erg.Schwaerzungen != 1 {
					t.Fatalf("%s: %+v, %v (%s)", name, erg, err, spec)
				}
				// Dieselbe Schwärzung (Bereich im Original, Art, Form) …
				se, _ := ed.SchwaerzungenImVerlauf()
				sa, _ := an.SchwaerzungenImVerlauf()
				if !reflect.DeepEqual(se, sa) {
					t.Errorf("%s: Schwärzung weicht ab:\nEditor   %+v\nannotate %+v", name, se, sa)
				}
				// … und dieselben Pixel: bitgleich. Das Mosaik rauscht je Lauf anders (ein Block kann dabei zufällig
				// seinen alten Wert treffen); dort gilt: Beide Wege ändern nur Pixel, die der Editor beim Schwärzen
				// derselben Form schwärzt (dieselbe Maske, nichts außerhalb).
				roh := musterDokument(t, 200, 160, nil, image.Rectangle{}).OriginalBild()
				if typ == "pixelate" {
					sw := musterDokument(t, 200, 160, lage.st, lage.z)
					s2, _ := editorBereich(t, sw, f, zug)
					if g := s2.BereichSchwaerzen(canvas.SchwaerzSchwarz); g != canvas.BereichGeht {
						t.Fatalf("%s: Editor schwärzt %v", name, g)
					}
					maske := geaendert(roh, sw.OriginalBild())
					ma := geaendert(roh, an.OriginalBild())
					for i, x := range geaendert(roh, ed.OriginalBild()) {
						if (x || ma[i]) && !maske[i] {
							t.Fatalf("%s: Pixel %d außerhalb der Form geändert", name, i)
						}
					}
				} else if !bytes.Equal(ed.OriginalBild().Pix, an.OriginalBild().Pix) {
					t.Errorf("%s: Original nach --annotate weicht vom Editor ab", name)
				}
				if !an.Geschwaerzt() || bytes.Equal(an.OriginalBild().Pix, roh.Pix) {
					t.Errorf("%s: nichts geschwärzt", name)
				}
			}
		}
	}
}

// geaendert ist je Pixel, ob es sich zwischen vor und nach unterscheidet.
func geaendert(vor, nach *image.NRGBA) []bool {
	m := make([]bool, len(vor.Pix)/4)
	for i := range m {
		m[i] = !bytes.Equal(vor.Pix[4*i:4*i+4], nach.Pix[4*i:4*i+4])
	}
	return m
}

// pixelInForm meldet, ob die Mitte des Ansichtspixels (x, y) in der Form liegt (Ellipse oder Vieleck in Ansichtspunkten).
func pixelInForm(b canvas.Bereich, x, y int) bool { return b.PixelDrin(x, y) }

// [S] TestFormUeberNahtDecktAlles: Über einer Naht (Spalten und Zeilen) ist nach redact mit Ellipse und Vieleck jedes
// Pixel des Originals schwarz, das ein Ansichtspixel mit Mitte in der Form zeigt; jedes Pixel, das ein Ansichtspixel mit
// Mitte außerhalb zeigt, ist unverändert. Reicht die Form nur bis an die Naht, bleibt der verborgene Streifen
// unberührt (F-1418); reicht sie hinüber, gehört der Streifen zwischen den sichtbaren Teilen dazu (F-1412).
func TestFormUeberNahtDecktAlles(t *testing.T) {
	for _, zeilen := range []bool{false, true} {
		st := []document.Streifen{{Zeilen: zeilen, Von: 80, Bis: 120}}
		for _, fall := range []struct {
			name  string
			eintr string
			b     canvas.Bereich
			ueber bool // reicht über die Naht (Ansicht 80)
		}{
			{"ellipse-ueber", `{"type":"redact","from":[30,30],"to":[130,110],"shape":"ellipse"}`,
				canvas.Bereich{Form: canvas.BereichEllipse, Rahmen: document.R(document.Pt(30, 30), document.Pt(130, 110))}, true},
			{"ellipse-bis", `{"type":"redact","from":[20,20],"to":[80,80],"shape":"ellipse"}`,
				canvas.Bereich{Form: canvas.BereichEllipse, Rahmen: document.R(document.Pt(20, 20), document.Pt(80, 80))}, false},
			{"vieleck-ueber", `{"type":"redact","points":[[30,40],[140,20],[120,120],[60,110.5]]}`,
				lasso(document.Pt(30, 40), document.Pt(140, 20), document.Pt(120, 120), document.Pt(60, 110.5)), true},
			{"vieleck-bis", `{"type":"redact","points":[[20,30],[80,20],[80,80],[40,70]]}`,
				lasso(document.Pt(20, 30), document.Pt(80, 20), document.Pt(80, 80), document.Pt(40, 70)), false},
		} {
			name := fmt.Sprintf("zeilen=%v/%s", zeilen, fall.name)
			d := musterDokument(t, 200, 200, st, image.Rectangle{})
			vor := kopie(d.OriginalBild())
			if _, err := Wende(context.Background(), d, lies(t, `{"annotations":[`+fall.eintr+`]}`)); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			nach := d.OriginalBild()
			g := d.Groesse()
			for y := range g.Y {
				for x := range g.X {
					o := d.ZuOriginal(document.Pt(float64(x)+0.5, float64(y)+0.5))
					ox, oy := int(o.X), int(o.Y)
					if pixelInForm(fall.b, x, y) && nach.NRGBAAt(ox, oy) != canvas.Schwaerzfarbe {
						t.Fatalf("%s: Ansichtspixel (%d,%d) mit Mitte in der Form nicht geschwärzt", name, x, y)
					}
					// Die Ellipse wird als umschriebenes Vieleck geschwärzt (höchstens 0,06 px über ihr, ADR-0063
					// Nachtrag 4 Punkt 3): außerhalb gilt erst, was auch die um 0,1 px größere Ellipse nicht enthält.
					if !pixelInForm(gross(fall.b), x, y) && nach.NRGBAAt(ox, oy) != vor.NRGBAAt(ox, oy) {
						t.Fatalf("%s: Ansichtspixel (%d,%d) mit Mitte außerhalb geändert", name, x, y)
					}
				}
			}
			streifen := image.Rect(80, 0, 120, 200)
			if zeilen {
				streifen = image.Rect(0, 80, 200, 120)
			}
			n := 0
			for y := streifen.Min.Y; y < streifen.Max.Y; y++ {
				for x := streifen.Min.X; x < streifen.Max.X; x++ {
					if nach.NRGBAAt(x, y) != vor.NRGBAAt(x, y) {
						n++
					}
				}
			}
			if !fall.ueber && n != 0 {
				t.Errorf("%s: %d Pixel des verborgenen Streifens geändert, die Form berührt die Naht nur", name, n)
			}
			if fall.ueber && n == 0 {
				t.Errorf("%s: Streifen zwischen den sichtbaren Teilen nicht mitgeschwärzt (F-1412)", name)
			}
		}
	}
}

// gross ist eine Ellipse mit um 0,1 px größerem Rahmen (ein Vieleck bleibt).
func gross(b canvas.Bereich) canvas.Bereich {
	if b.Form == canvas.BereichEllipse {
		b.Rahmen = document.R(b.Rahmen.Min.Minus(document.Pt(0.1, 0.1)), b.Rahmen.Max.Plus(document.Pt(0.1, 0.1)))
	}
	return b
}

func lasso(p ...document.Punkt) canvas.Bereich {
	return canvas.Bereich{Form: canvas.BereichLasso, Rahmen: document.VieleckHuelle(p), Punkte: p}
}

func kopie(b *image.NRGBA) *image.NRGBA {
	k := image.NewNRGBA(b.Bounds())
	copy(k.Pix, b.Pix)
	return k
}

// TestFormSchmalWirdSchwarz: Zu schmal zum Verpixeln bzw. Weichzeichnen (kürzere Seite des Rahmens unter MinBlock)
// wird auch in Form geschwärzt — wie im Editor —, und nur in der Form.
func TestFormSchmalWirdSchwarz(t *testing.T) {
	for _, typ := range []string{"pixelate", "blur"} {
		d := musterDokument(t, 200, 100, nil, image.Rectangle{})
		vor := kopie(d.OriginalBild())
		if _, err := Wende(context.Background(), d, lies(t, `{"annotations":[{"type":"`+typ+`","from":[40,10],"to":[43,90],"shape":"ellipse"}]}`)); err != nil {
			t.Fatal(err)
		}
		o := d.OriginalBild()
		if c := o.NRGBAAt(41, 50); c != canvas.Schwaerzfarbe {
			t.Errorf("%s: schmale Ellipse nicht geschwärzt: %v", typ, c)
		}
		if c := o.NRGBAAt(40, 11); c != vor.NRGBAAt(40, 11) { // Ecke des Rahmens, außerhalb der Ellipse
			t.Errorf("%s: Ecke außerhalb der Ellipse geändert", typ)
		}
	}
}

// TestFormBudget: Das Flächenbudget der Schwärzungen zählt auch Formen (Rahmen der Form im Original) und lehnt vorab ab.
func TestFormBudget(t *testing.T) {
	d := dokument(t, 4000, 3000)
	var l strings.Builder
	l.WriteString(`{"annotations":[{"type":"step","at":[1,1]}`)
	passen := int(d.VerlaufPlatz() / (4 * 4000 * 3000))
	for i := 0; i <= passen; i++ {
		if i%2 == 0 {
			l.WriteString(`,{"type":"redact","from":[0,0],"to":[4000,3000],"shape":"ellipse"}`)
		} else {
			l.WriteString(`,{"type":"pixelate","points":[[0,0],[4000,0],[4000,3000],[0,3000]]}`)
		}
	}
	l.WriteString("]}")
	_, err := Wende(context.Background(), d, lies(t, l.String()))
	var f *Fehler
	if !errors.As(err, &f) || !strings.Contains(err.Error(), "megapixels") || f.Index != passen+1 {
		t.Fatalf("%d ganzflächige Formen: %v", passen+1, err)
	}
	if d.Geschwaerzt() || len(d.Objekte()) != 0 {
		t.Error("vor der Ablehnung schon angewendet")
	}
}

// TestFormZuKomplex: Ein Vieleck, das im Original mehr als document.MaxFormPunkte Punkte trüge (viele Nähte unter
// einem Zickzack), lehnt --annotate ab wie der Editor (BereichZuKomplex), ohne etwas anzuwenden.
func TestFormZuKomplex(t *testing.T) {
	var st []document.Streifen
	for i := range 20 {
		st = append(st, document.Streifen{Von: 20 + i*30, Bis: 30 + i*30})
	}
	d := musterDokument(t, 640, 100, st, image.Rectangle{})
	g := d.Groesse()
	var pts []string
	for i := range MaxFormPunkte {
		x := 1.0
		if i%2 == 1 {
			x = float64(g.X) - 1
		}
		pts = append(pts, fmt.Sprintf("[%g,%g]", x, 1+float64(i)*float64(g.Y-2)/MaxFormPunkte))
	}
	_, err := Wende(context.Background(), d, lies(t, `{"annotations":[{"type":"redact","points":[`+strings.Join(pts, ",")+`]}]}`))
	if err == nil || !strings.Contains(err.Error(), "too complex") {
		t.Fatalf("Zickzack über 20 Nähte: %v", err)
	}
	if d.Geschwaerzt() {
		t.Error("trotz Ablehnung geschwärzt")
	}
}

// TestFormFehler: Fehler in Liste und Werten (ADR-0030 Nachtrag 17) — mit Index, nichts angewendet.
func TestFormFehler(t *testing.T) {
	viele := make([]string, MaxFormPunkte+1)
	for i := range viele {
		viele[i] = fmt.Sprintf("[%d,%d]", i%100, i%37)
	}
	for _, tc := range []struct{ spec, teil string }{
		{`{"type":"redact","points":[[1,1],[50,1],[1,50]],"from":[1,1]}`, `takes "points" alone`},
		{`{"type":"blur","points":[[1,1],[50,1],[1,50]],"shape":"ellipse"}`, `takes "points" alone`},
		{`{"type":"pixelate","from":[1,1],"shape":"ellipse"}`, `needs either "from" and "to" or "points"`},
		{`{"type":"redact","shape":"ellipse"}`, `needs either "from" and "to" or "points"`},
		{`{"type":"redact"}`, `needs either "from" and "to" or "points"`},
		{`{"type":"redact","from":[1,1],"to":[50,50],"shape":"rounded"}`, `"shape" must be "rect" or "ellipse"`},
		{`{"type":"redact","points":[[1,1],[50,1]]}`, `"points" needs 3 to 4096 points`},
		{`{"type":"redact","points":[` + strings.Join(viele, ",") + `]}`, `"points" needs 3 to 4096 points`},
		{`{"type":"redact","points":[[1,1],[50,1],[250,50]]}`, `lies outside the visible image`},
		{`{"type":"redact","points":[[1,1],[50,1],[90,1]]}`, `the area is empty`},
		{`{"type":"redact","from":[1,1],"to":[50,1],"shape":"ellipse"}`, `the area is empty`},
	} {
		d := dokument(t, 200, 100)
		es, err := Lies(strings.NewReader(`{"annotations":[{"type":"step","at":[5,5]},` + tc.spec + `]}`))
		if err == nil {
			_, err = Wende(context.Background(), d, es)
		}
		var f *Fehler
		if !errors.As(err, &f) || f.Index != 1 || !strings.Contains(err.Error(), tc.teil) {
			t.Errorf("%.80s: %v, erwartet Index 1 und %q", tc.spec, err, tc.teil)
		}
		if d.Geschwaerzt() {
			t.Errorf("%.80s: trotz Fehler geschwärzt", tc.spec)
		}
	}
}

// TestFormRechteckVoreinstellung: "shape":"rect" und "rectangle" sind dasselbe wie ohne "shape".
func TestFormRechteckVoreinstellung(t *testing.T) {
	var vorher []byte
	for _, zusatz := range []string{``, `,"shape":"rect"`, `,"shape":"rectangle"`} {
		d := musterDokument(t, 120, 80, nil, image.Rectangle{})
		if _, err := Wende(context.Background(), d, lies(t, `{"annotations":[{"type":"blur","from":[10.5,10],"to":[90,70]`+zusatz+`}]}`)); err != nil {
			t.Fatal(err)
		}
		if vorher != nil && !bytes.Equal(vorher, d.OriginalBild().Pix) {
			t.Errorf("shape%s weicht vom Rechteck ohne shape ab", zusatz)
		}
		vorher = bytes.Clone(d.OriginalBild().Pix)
	}
}
