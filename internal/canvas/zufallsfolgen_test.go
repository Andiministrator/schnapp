// SPDX-License-Identifier: GPL-3.0-or-later

package canvas_test

// Übernommen aus der Kritik A zum Abschluss von Sprint 14 (F-1484, Karte #474), dort mit 30 000 Folgen ohne Befund;
// hier deterministisch mit festen Startwerten, lange Läufe über SCHNAPP_ZUFALL_FOLGEN.
// Zufallsfolgen von Bedienschritten über alle Format-Beispiele, mit Naht, Zuschnitt,
// Leinwand-Rand, Skala und Bildeffekten. Sollwerte nach jeder Folge:
//   (1) kein Absturz;
//   (2) der Stand lässt sich als Angaben schreiben und wieder lesen (sonst wäre die gespeicherte Datei unlesbar) und
//       trägt dieselben Objekte;
//   (3) render.Bild gelingt, wenn render.Pruefe besteht;
//   (4) Rückgängig bis zum Anschlag stellt Objekte, Ansicht, Skala, Effekte und Pixel des Anfangs her.
//
// Aufruf: SCHNAPP_ZUFALL_FOLGEN=400 go test ./internal/canvas -run TestZufallsfolgenBedienung -v -timeout 60m

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"math/rand"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/fileformat"
	"github.com/Andiministrator/schnapp/internal/render"
)

type kaZustand struct {
	objekte  []document.Objekt
	zuschn   image.Rectangle
	streifen []document.Streifen
	skala    document.Skala
	eff      document.Bildeffekte
	leinwand color.NRGBA
	kante    document.Kante
	pixel    [32]byte
}

func kaNimm(d *document.Dokument) kaZustand {
	return kaZustand{objekte: d.Objekte(), zuschn: d.Zuschnitt(), streifen: d.Streifen(), skala: d.Skala(),
		eff: d.Bildeffekte(), leinwand: d.Leinwand(), kante: d.Kante(), pixel: sha256.Sum256(d.OriginalBild().Pix)}
}

func (a kaZustand) vergleiche(b kaZustand) string {
	if len(a.objekte) != len(b.objekte) {
		return fmt.Sprintf("%d statt %d Objekte", len(b.objekte), len(a.objekte))
	}
	for i := range a.objekte {
		if !document.Gleich(a.objekte[i], b.objekte[i]) {
			return fmt.Sprintf("Objekt %d: %#v ≠ %#v", i, b.objekte[i], a.objekte[i])
		}
	}
	if a.zuschn != b.zuschn || fmt.Sprint(a.streifen) != fmt.Sprint(b.streifen) {
		return fmt.Sprintf("Ansicht %v %v statt %v %v", b.zuschn, b.streifen, a.zuschn, a.streifen)
	}
	if a.skala != b.skala || a.eff != b.eff || a.leinwand != b.leinwand || a.kante != b.kante {
		return "Skala/Effekte/Leinwand/Kante anders"
	}
	if a.pixel != b.pixel {
		return "Pixel des Originals anders"
	}
	return ""
}

func TestZufallsfolgenBedienung(t *testing.T) {
	folgen := 300
	if v, err := strconv.Atoi(os.Getenv("SCHNAPP_ZUFALL_FOLGEN")); err == nil {
		folgen = v
	}
	pngs, _ := filepath.Glob("../../testdata/format/*.png")
	if len(pngs) < 20 {
		t.Fatalf("nur %d Beispiele", len(pngs))
	}
	fehler := 0
	for fi := 0; fi < folgen && fehler < 12; fi++ {
		pfad := pngs[fi%len(pngs)]
		roh, err := os.ReadFile(pfad)
		if err != nil {
			t.Fatal(err)
		}
		seed := int64(1000 + fi)
		if v, err := strconv.ParseInt(os.Getenv("SCHNAPP_ZUFALL_SEED"), 10, 64); err == nil {
			seed = v
			pfad = pngs[int(seed-1000)%len(pngs)]
			roh, _ = os.ReadFile(pfad)
		}
		var protokoll []string
		func() {
			defer func() {
				if r := recover(); r != nil {
					fehler++
					st := string(debug.Stack())
					if len(st) > 2500 {
						st = st[:2500]
					}
					t.Errorf("ABSTURZ %s seed %d: %v\nletzte Schritte: %s\n%s", filepath.Base(pfad), seed, r, strings.Join(letzte(protokoll, 12), " | "), st)
				}
			}()
			if msg := kaFolge(roh, seed, &protokoll); msg != "" {
				fehler++
				t.Errorf("%s seed %d: %s\nletzte Schritte: %s", filepath.Base(pfad), seed, msg, strings.Join(letzte(protokoll, 25), " | "))
			}
		}()
		if os.Getenv("SCHNAPP_ZUFALL_SEED") != "" {
			break
		}
	}
	t.Logf("Statistik: %+v", kaStat)
}

var kaStat = struct {
	folgen, objekte, geschwaerzt, ansicht, gedreht int
	arten                                          map[string]int
}{arten: map[string]int{}}

func letzte(p []string, n int) []string {
	if len(p) > n {
		return p[len(p)-n:]
	}
	return p
}

func kaFolge(roh []byte, seed int64, prot *[]string) string {
	rnd := rand.New(rand.NewSource(seed))
	g, err := fileformat.LeseArbeitsdatei(bytes.NewReader(roh))
	if err != nil {
		return "Beispiel unlesbar: " + err.Error()
	}
	d := g.Dokument
	og := d.OriginalGroesse()
	// Ausgangslage: je nach Zufall Naht, Zuschnitt, Rand, Skala, Effekte (ohne Schritt im Verlauf)
	lage := rnd.Intn(5)
	if lage == 2 && os.Getenv("SCHNAPP_ZUFALL_OHNE_RAND") != "" {
		lage = 4
	}
	switch lage {
	case 1:
		if og.X >= 120 {
			_ = d.SetzeAnsicht(d.Zuschnitt(), []document.Streifen{{Zeilen: false, Von: og.X/2 - 8, Bis: og.X/2 + 8}})
		}
	case 2:
		_ = d.SetzeZuschnitt(image.Rect(-10, -6, og.X+12, og.Y+9))
		_ = d.SetzeLeinwand(color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	case 3:
		_ = d.SetzeSkala(document.SkalaProzent(200))
		_ = d.SetzeBildeffekte(document.Bildeffekte{Rahmen: 3, RahmenFarbe: color.NRGBA{A: 255}, Ecken: 6})
	case 4:
		_ = d.SetzeZuschnitt(image.Rect(4, 3, og.X-5, og.Y-4))
	}
	_ = d.VergissVerlauf()
	anfang := kaNimm(d)
	s := canvas.NeueSitzung(d)
	s.SetzeFenster(image.Pt(640, 420))
	s.Einpassen()
	pt := func() document.Punkt {
		return document.Pt(rnd.Float64()*700-30, rnd.Float64()*480-30)
	}
	werkzeuge := []canvas.Werkzeug{canvas.WerkzeugAuswahl, canvas.WerkzeugAuswahl, canvas.WerkzeugPfeil, canvas.WerkzeugKasten, canvas.WerkzeugText,
		canvas.WerkzeugNummer, canvas.WerkzeugSchwaerzen, canvas.WerkzeugVerpixeln, canvas.WerkzeugZuschneiden, canvas.WerkzeugStauchen,
		canvas.WerkzeugLupe, canvas.WerkzeugSprechblase, canvas.WerkzeugEllipse, canvas.WerkzeugTextmarker, canvas.WerkzeugFreihand,
		canvas.WerkzeugStempel, canvas.WerkzeugSpotlight, canvas.WerkzeugWeichzeichnen, canvas.WerkzeugBereich, canvas.WerkzeugLinie,
		canvas.WerkzeugVieleck}
	id := func() int {
		os := d.Objekte()
		if len(os) == 0 {
			return 0
		}
		return os[rnd.Intn(len(os))].Kennung()
	}
	schritt := func(name string, f func()) {
		*prot = append(*prot, name)
		f()
	}
	n := 40 + rnd.Intn(80)
	for i := 0; i < n; i++ {
		switch k := rnd.Intn(46); k {
		case 0, 1, 2:
			w := werkzeuge[rnd.Intn(len(werkzeuge))]
			schritt(fmt.Sprintf("Werkzeug(%d)", w), func() { s.SetzeWerkzeug(w) })
		case 3, 4, 5, 6, 7, 8:
			a, b := pt(), pt()
			s.Umschalt, s.Strg = rnd.Intn(6) == 0, rnd.Intn(8) == 0
			schritt(fmt.Sprintf("Zug(%.0f,%.0f→%.0f,%.0f U%v S%v)", a.X, a.Y, b.X, b.Y, s.Umschalt, s.Strg), func() {
				s.Druecken(a, canvas.TastePrimaer)
				for j := 1; j <= 4; j++ {
					s.Ziehen(a.Plus(b.Minus(a).Mal(float64(j) / 4)))
				}
				s.Loslassen(b)
			})
			s.Umschalt, s.Strg = false, false
		case 9, 10:
			a := pt()
			schritt(fmt.Sprintf("Klick(%.0f,%.0f)", a.X, a.Y), func() { s.Druecken(a, canvas.TastePrimaer); s.Loslassen(a) })
		case 11:
			a := pt()
			schritt("Doppelklick", func() { s.Doppelklick(a) })
		case 12:
			schritt("Tippe", func() { s.Tippe("Ab c\nd") })
		case 13:
			schritt("TextBestaetigen", func() { s.TextBestaetigen() })
		case 14:
			schritt("Abbrechen", func() { s.Abbrechen() })
		case 15:
			x := id()
			schritt(fmt.Sprintf("WaehleEbene(%d)", x), func() { s.WaehleEbene(x) })
		case 16:
			x := id()
			schritt(fmt.Sprintf("WaehleEbeneMehr(%d)", x), func() { s.WaehleEbeneMehr(x, rnd.Intn(2) == 0) })
		case 17:
			schritt("WaehleAlle", func() { s.WaehleAlle() })
		case 18:
			w := []float64{90, -90, 15, -15, 1, 33.33}[rnd.Intn(6)]
			schritt(fmt.Sprintf("Drehe(%v)", w), func() { s.Drehe(w) })
		case 19:
			schritt("DrehungStufe", func() { s.DrehungStufe(15) })
		case 20:
			schritt("SetzeDrehungText", func() { s.SetzeDrehungText("47.5") })
		case 21:
			schritt("Drehgriff-Zug", func() {
				if gr, _, ok := s.Drehgriff(); ok {
					s.Druecken(gr, canvas.TastePrimaer)
					s.Ziehen(gr.Plus(document.Pt(40, 25)))
					s.Loslassen(gr.Plus(document.Pt(60, 45)))
				}
			})
		case 22:
			schritt("Doppeln", func() { s.Doppeln() })
		case 23:
			schritt("Loeschen", func() { s.Loeschen() })
		case 24:
			schritt("Gruppieren", func() { s.Gruppieren() })
		case 25:
			schritt("GruppierungAufheben", func() { s.GruppierungAufheben() })
		case 26:
			a := canvas.Ausrichtung(rnd.Intn(6))
			schritt("Ausrichten", func() { s.Ausrichten(a) })
		case 27:
			schritt("Verteilen", func() { s.Verteilen(rnd.Intn(2) == 0) })
		case 28:
			b := []float64{1, 6, 32, 200}[rnd.Intn(4)]
			schritt(fmt.Sprintf("SetzeBreite(%v)", b), func() { s.SetzeBreite(b) })
		case 29:
			schritt("Stil", func() {
				s.SetzeStrichart(document.Strichart(rnd.Intn(3)))
				s.SchalteSchatten()
				s.SetzeFarbe(color.NRGBA{R: uint8(rnd.Intn(256)), A: uint8(rnd.Intn(256))})
			})
		case 30:
			schritt("Form", func() {
				s.SetzeLupenform(document.Lupenform(rnd.Intn(3)))
				s.SetzeBlasenform(document.Blasenform(rnd.Intn(5)))
				s.SchalteSpitze()
			})
		case 31:
			schritt("Text-Setter", func() {
				s.SchalteFesteBreite()
				s.SetzeSchriftgrad([]float64{4, 12, 96, 400}[rnd.Intn(4)])
			})
		case 32:
			schritt("Rand", func() { s.SchalteRandAuto(); s.SetzeRandBreite(float64(rnd.Intn(20))) })
		case 33:
			schritt("Stempel", func() { s.SetzeStempelzeichen("star"); s.StempelGroessenStufe(1 - 2*rnd.Intn(2)) })
		case 34:
			schritt("ErweitereRand", func() {
				if os.Getenv("SCHNAPP_ZUFALL_OHNE_RAND") == "" {
					s.ErweitereRand()
				}
			})
		case 35:
			p := []int{25, 50, 100, 150, 200, 400}[rnd.Intn(6)]
			schritt("SetzeSkala", func() { s.SetzeSkala(document.SkalaProzent(p)) })
		case 36:
			e := canvas.Bildeffekt(rnd.Intn(3))
			schritt("SchalteBildeffekt", func() { s.SchalteBildeffekt(e) })
		case 37:
			schritt("Leinwand/Kante", func() { s.WechsleLeinwand(); s.WechsleKante() })
		case 38:
			f := canvas.BereichForm(rnd.Intn(3))
			schritt("BereichForm", func() { s.SetzeBereichForm(f) })
		case 39:
			schritt("BereichHandlung", func() {
				switch rnd.Intn(6) {
				case 0:
					if b, ok := s.Bereich(); ok {
						s.BereichAbdecken(b, "Erased area")
					}
				case 1:
					s.BereichSpotlight()
				case 2:
					s.BereichAusschnitt("Excerpt")
				case 3:
					s.BereichZuschneiden()
				default:
					s.BereichSchwaerzen(canvas.SchwaerzArt(rnd.Intn(3)))
				}
			})
		case 40, 41:
			schritt("Rueckgaengig", func() { s.Rueckgaengig() })
		case 42:
			schritt("Wiederholen", func() { s.Wiederholen() })
		case 43:
			schritt("Vieleck", func() {
				switch rnd.Intn(3) {
				case 0:
					s.VieleckSchliessen()
				case 1:
					s.VieleckZurueck()
				default:
					s.VieleckUebernehmen()
				}
			})
		case 44:
			schritt("Zurueckholen/Ebene", func() {
				s.HoleGestauchtesZurueck()
				s.EbeneSchritt(1 - 2*rnd.Intn(2))
				s.SchalteAusgeblendet(id())
				s.SchalteGesperrt(id())
			})
		case 45:
			schritt("Kopieren/Einfuegen", func() {
				if q, err := s.KopierObjekte(); err == nil {
					_, _ = s.Einfuegen(q, render.Pruefe)
				}
			})
		}
		// lesende Wege nach jedem Schritt
		p := pt()
		_ = s.Seitenleiste()
		_ = s.Ebenen()
		_ = s.FussFelder(&p)
		_ = s.Zeiger(&p)
		_, _, _ = s.Drehgriff()
		_, _ = s.RahmenMehrerer()
		_ = s.FarbZeilen()
		_ = s.Hilfslinien()
	}
	schritt("Ende", func() {
		s.TextBestaetigen()
		s.Abbrechen()
		s.VieleckVerwerfen()
		s.RahmenVerwerfen()
		s.Abbrechen()
	})
	if s.Zieht() || s.TextLaeuft() || d.ZugLaeuft() {
		return "nach Bestätigen und Abbrechen läuft noch ein Zug"
	}
	kaStat.folgen++
	kaStat.objekte += len(d.Objekte())
	jetzt := kaNimm(d)
	if jetzt.pixel != anfang.pixel {
		kaStat.geschwaerzt++
	}
	if jetzt.zuschn != anfang.zuschn || fmt.Sprint(jetzt.streifen) != fmt.Sprint(anfang.streifen) {
		kaStat.ansicht++
	}
	for _, o := range d.Objekte() {
		if document.WinkelVon(o) != 0 {
			kaStat.gedreht++
		}
		kaStat.arten[fmt.Sprintf("%T", o)]++
	}
	// (5) kein Objekt ganz außerhalb von Original und Zuschnitt (dort holt es auch „Ganzes Bild“ nicht zurück)
	lr := d.LeinwandRahmen()
	for _, o := range d.Objekte() {
		g := o.Grenzen()
		if g.Max.X < float64(lr.Min.X) || g.Max.Y < float64(lr.Min.Y) || g.Min.X > float64(lr.Max.X) || g.Min.Y > float64(lr.Max.Y) {
			return fmt.Sprintf("Objekt %d (%T) mit Grenzen %v liegt ganz außerhalb von Original und Zuschnitt %v", o.Kennung(), o, g, lr)
		}
	}
	// (2) schreiben und lesen
	svg := fileformat.AngabenSVG(d)
	a, err := fileformat.LeseAngaben(bytes.NewReader(svg))
	if err != nil {
		return "Stand lässt sich nicht wieder lesen: " + err.Error()
	}
	os := d.Objekte()
	if len(a.Objekte) != len(os) {
		return fmt.Sprintf("Rundlauf %d statt %d Objekte", len(a.Objekte), len(os))
	}
	gruppen := map[int]int{}
	for _, o := range os {
		gruppen[o.Ebenenwerte().Gruppe]++
	}
	for i := range os {
		if gruppen[os[i].Ebenenwerte().Gruppe] == 1 {
			continue // Gruppe mit einem Mitglied wird bewusst nicht geschrieben (wirksameGruppen)
		}
		if !document.GleichOhneKennung(os[i], a.Objekte[i]) {
			return fmt.Sprintf("Rundlauf Objekt %d anders:\n  im Speicher %#v\n  gelesen     %#v", i, os[i], a.Objekte[i])
		}
	}
	if a.Zuschnitt != d.Zuschnitt() || a.Effekte != d.Bildeffekte() || a.Leinwand != d.Leinwand() {
		return fmt.Sprintf("Rundlauf Ansicht/Effekte anders: %v %v", a.Zuschnitt, d.Zuschnitt())
	}
	// (3) rendern
	if render.Pruefe(d) == nil {
		gr := d.AusgabeGroesse()
		if int64(gr.X)*int64(gr.Y) < 8<<20 {
			if _, err := render.Bild(d); err != nil {
				return "Bild scheitert: " + err.Error()
			}
			if err := fileformat.ExportiereSVG(&bytes.Buffer{}, d); err != nil && err != fileformat.ErrLupenZuGross {
				return "SVG-Export scheitert: " + err.Error()
			}
		}
	}
	// (4) Rückgängig bis zum Anfang — nur wenn nichts geschwärzt wurde? Nein: Rückgängig nimmt auch Schwärzungen zurück.
	for k := 0; k < 5000 && s.Rueckgaengig(); k++ {
	}
	if msg := anfang.vergleiche(kaNimm(d)); msg != "" {
		return "nach Rückgängig bis zum Anschlag nicht der Anfang: " + msg
	}
	return ""
}
