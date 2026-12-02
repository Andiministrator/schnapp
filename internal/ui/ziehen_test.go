// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/libview"
)

// Ziehen nach außen (ADR-0061 Teil b, Karte #340).

// mitZiehen ersetzt StartDrag: merkt jede Quelle; err != nil lehnt ab.
func mitZiehen(t *testing.T, err error) *[]app.DragSource {
	t.Helper()
	var quellen []app.DragSource
	alt := starteZiehen
	starteZiehen = func(_ *app.Window, src app.DragSource) error {
		if err != nil {
			return err
		}
		quellen = append(quellen, src)
		return nil
	}
	t.Cleanup(func() { starteZiehen = alt })
	return &quellen
}

// ziehe drückt an p, zieht um d und lässt (bei los) los.
func (l *leistenLauf) zieheVon(p image.Point, d f32.Point, los bool) {
	pos := f32.Pt(float32(p.X), float32(p.Y))
	l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: pos})
	l.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
	l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos.Add(d)})
	if los {
		l.r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: pos.Add(d)})
	} else {
		l.r.Queue(pointer.Event{Kind: pointer.Cancel, Source: pointer.Mouse}) // der Compositor nimmt den Zeiger
	}
	l.setle()
}

// uriPfade liest eine text/uri-list.
func uriPfade(t *testing.T, b []byte) []string {
	t.Helper()
	var pfade []string
	for _, z := range strings.Split(strings.TrimSpace(string(b)), "\r\n") {
		u, err := url.Parse(z)
		if err != nil || u.Scheme != "file" {
			t.Fatalf("keine Datei-Adresse %q: %v", z, err)
		}
		pfade = append(pfade, u.Path)
	}
	return pfade
}

// Ziehen an einer Vorschau der Leiste über die Schwelle: StartDrag mit uri-list und PNG, gerendert als Kopie 0600
// unter drag/, ohne die Aufnahme zu öffnen; das nächste Ziehen räumt die Kopie.
func TestZiehenLeiste(t *testing.T) {
	l := neuerLeistenLauf(t, image.Pt(1200, 800), 3)
	l.e.zieh.ordner = filepath.Join(t.TempDir(), "drag")
	quellen := mitZiehen(t, nil)
	l.warte(func() bool { _, z := l.e.unten.v.Bild(l.e.unten.gezeigt[0]); return z == libview.Da })
	l.zieheVon(l.kachel(0), f32.Pt(30, -40), false)
	if len(*quellen) != 1 {
		t.Fatalf("%d Ziehen begonnen", len(*quellen))
	}
	q := (*quellen)[0]
	if q.Icon == nil || q.Icon.Bounds().Dx() > ziehSymbolPx || q.Icon.Bounds().Dy() > ziehSymbolPx {
		t.Errorf("Ziehsymbol %v (ADR-0061 Nachtrag 3)", q.Icon)
	}
	if !slices.Equal(q.MIMETypes, []string{mimeURIListe, mimePNG}) {
		t.Errorf("Typen %q", q.MIMETypes)
	}
	uris, err := q.Data(mimeURIListe)
	if err != nil {
		t.Fatal(err)
	}
	pfade := uriPfade(t, uris)
	if len(pfade) != 1 || filepath.Dir(pfade[0]) != l.e.zieh.ordner || filepath.Base(pfade[0]) != basis(l.pfade[0])+".png" {
		t.Fatalf("Kopien %q", pfade)
	}
	st, err := os.Stat(pfade[0])
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("Kopie %v %v", st, err)
	}
	roh, err := q.Data(mimePNG)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(roh)); err != nil {
		t.Errorf("kein PNG: %v", err)
	}
	if datei, _ := os.ReadFile(pfade[0]); !bytes.Equal(datei, roh) {
		t.Error("Kopie und PNG verschieden")
	}
	if _, err := q.Data("text/plain"); err == nil {
		t.Error("Inhalt für einen nicht angebotenen Typ")
	}
	l.warte(func() bool { return len(l.e.zieh.kopien) == 1 })
	if len(l.aufrufe()) != 0 {
		t.Errorf("Ziehen öffnete %q", l.aufrufe())
	}
	// Das nächste Ziehen ersetzt die Kopien.
	l.zieheVon(l.kachel(2), f32.Pt(-30, 0), false)
	if len(*quellen) != 2 {
		t.Fatal("zweites Ziehen nicht begonnen")
	}
	if _, err := (*quellen)[1].Data(mimeURIListe); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(pfade[0]); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("alte Kopie liegt noch: %v", err)
	}
}

// Unter der Schwelle bleibt es ein Klick (öffnet), ein abgelehntes StartDrag tut nichts.
func TestZiehenUnterSchwelle(t *testing.T) {
	l := neuerLeistenLauf(t, image.Pt(1200, 800), 3)
	l.e.zieh.ordner = filepath.Join(t.TempDir(), "drag")
	quellen := mitZiehen(t, nil)
	l.zieheVon(l.kachel(2), f32.Pt(3, 3), true)
	l.ruhig()
	if len(*quellen) != 0 || len(l.aufrufe()) != 1 {
		t.Fatalf("Ziehen %d, geöffnet %q", len(*quellen), l.aufrufe())
	}
	l2 := neuerLeistenLauf(t, image.Pt(1200, 800), 3)
	l2.e.zieh.ordner = filepath.Join(t.TempDir(), "drag")
	mitZiehen(t, app.ErrDragUnsupported)
	l2.zieheVon(l2.kachel(0), f32.Pt(40, 0), false)
	if l2.e.zieh.antwort != nil || len(l2.aufrufe()) != 0 {
		t.Error("abgelehntes Ziehen rendert oder öffnet")
	}
	l3 := neuerLeistenLauf(t, image.Pt(1200, 800), 3) // ohne Ordner (ohne Bibliothek) kein Ziehen
	q3 := mitZiehen(t, nil)
	l3.zieheVon(l3.kachel(0), f32.Pt(40, 0), false)
	if len(*q3) != 0 {
		t.Error("Ziehen ohne Ordner der Kopien")
	}
}

// Volle Ansicht: Ziehen an einer markierten Kachel nimmt alle markierten mit (nur uri-list), die offene als Abzug des
// Fensterstands; über dem Budget fällt eine weg und die Fußzeile sagt es.
func TestZiehenAnsichtMarkierung(t *testing.T) {
	l := bibLauf(t, 3)
	l.e.zieh.ordner = filepath.Join(t.TempDir(), "drag")
	quellen := mitZiehen(t, nil)
	l.bibDruck(l.bibKachel(0), 0)
	l.r.Queue(key.Event{Name: key.NameSpace, Modifiers: key.ModShortcut, State: key.Press})
	l.setle()
	pos := f32.Pt(float32(l.bibKachel(1).X), float32(l.bibKachel(1).Y))
	l.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos,
		Modifiers: key.ModShortcut, Time: time.Second})
	l.r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: pos, Time: time.Second})
	l.setle()
	if n := l.e.bibl.r.Markierung().Anzahl(); n != 2 {
		t.Fatalf("%d markiert", n)
	}
	// Die offene (Stelle 1) zeigt einen ungespeicherten Kasten; die Kopie trägt ihn.
	if _, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(1, 1), document.Pt(9, 9)),
		Fuellung: color.NRGBA{R: 255, A: 255}}); err != nil {
		t.Fatal(err)
	}
	altBudget := pruefeBudget
	pruefeBudget = func(d *document.Dokument) error {
		if len(d.Objekte()) == 0 {
			return errors.New("zu groß")
		}
		return nil
	}
	t.Cleanup(func() { pruefeBudget = altBudget })
	l.zieheVon(l.bibKachel(1), f32.Pt(0, 50), false)
	if len(*quellen) != 1 || !slices.Equal((*quellen)[0].MIMETypes, []string{mimeURIListe}) {
		t.Fatalf("Ziehen %v", *quellen)
	}
	uris, err := (*quellen)[0].Data(mimeURIListe)
	if err != nil {
		t.Fatal(err)
	}
	pfade := uriPfade(t, uris)
	if len(pfade) != 1 || filepath.Base(pfade[0]) != basis(l.pfade[1])+".png" {
		t.Fatalf("Kopien %q", pfade)
	}
	l.warte(func() bool { return strings.Contains(l.e.meldung.Text, "too large to drag") })
	if !l.e.meldung.Fehler {
		t.Error("Meldung nicht als Fehler")
	}
	if _, err := (*quellen)[0].Data(mimePNG); err == nil {
		t.Error("PNG bei mehreren")
	}
	if n := l.e.bibl.r.Markierung().Anzahl(); n != 2 {
		t.Errorf("Markierung nach dem Ziehen %d", n)
	}
	// Ein Klick ohne Ziehen auf eine markierte Kachel hebt die Markierung beim Loslassen auf.
	l.bibDruck(l.bibKachel(0), 5*time.Second)
	if n := l.e.bibl.r.Markierung().Anzahl(); n != 0 {
		t.Errorf("Markierung nach dem Klick %d", n)
	}
}

// Die Antwort wartet höchstens ziehWarten aufs Rendern; der Start räumt nur alte .png-Dateien.
func TestZiehenFristUndAufraeumen(t *testing.T) {
	alt := ziehWarten
	ziehWarten = 10 * time.Millisecond
	t.Cleanup(func() { ziehWarten = alt })
	z := &ziehInhalt{fertig: make(chan struct{})}
	if _, err := z.daten(mimePNG); err == nil {
		t.Error("Antwort ohne Rendern")
	}
	ordner := t.TempDir()
	jetzt := time.Now()
	schreib := func(name string, alter time.Duration) string {
		p := filepath.Join(ordner, name)
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, jetzt.Add(-alter), jetzt.Add(-alter)); err != nil {
			t.Fatal(err)
		}
		return p
	}
	alt1 := schreib("alt.png", 25*time.Hour)
	neu := schreib("neu.png", time.Hour)
	fremd := schreib("fremd.txt", 48*time.Hour)
	if err := os.Mkdir(filepath.Join(ordner, "unter.png"), 0o700); err != nil {
		t.Fatal(err)
	}
	raeumeAlteKopien(ordner, ziehAlter, jetzt)
	for p, soll := range map[string]bool{alt1: false, neu: true, fremd: true, filepath.Join(ordner, "unter.png"): true} {
		if _, err := os.Stat(p); (err == nil) != soll {
			t.Errorf("%s: vorhanden %v, soll %v", filepath.Base(p), err == nil, soll)
		}
	}
	// raeumeKopien nimmt nur Dateien direkt im Ordner.
	draussen := filepath.Join(t.TempDir(), "x.png")
	if err := os.WriteFile(draussen, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	raeumeKopien(ordner, []string{draussen, neu})
	if _, err := os.Stat(draussen); err != nil {
		t.Error("Datei außerhalb des Ordners geräumt")
	}
	if _, err := os.Stat(neu); err == nil {
		t.Error("Kopie nicht geräumt")
	}
	if ziehOrdnerFuer("/c/schnapp/vorschau") != "/c/schnapp/drag" || ziehOrdnerFuer("") != "" {
		t.Error("Ordner der Kopien")
	}
}

// zieheGriff zieht am Feld „Bild“ der Fußzeile um d.
func (l *menueLauf) zieheGriff(d f32.Point) {
	l.t.Helper()
	r := l.e.griff.rahmen
	if r.Empty() {
		l.t.Fatal("Feld „Bild“ nicht gezeichnet")
	}
	p := mitte(r)
	pos := f32.Pt(float32(p.X), float32(p.Y))
	l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: pos})
	l.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
	l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos.Add(d)})
	l.r.Queue(pointer.Event{Kind: pointer.Cancel, Source: pointer.Mouse})
	l.setle()
}

// Teil c: Ziehen am Feld „Bild“ gibt einen Abzug des Fensterstands (auch ungespeichert) als PNG; ohne Bibliothek
// gibt es keine Datei-Adresse. Über dem Feld sagt die Fußzeile, was es tut; unter der Schwelle geschieht nichts.
func TestZiehenBildGriff(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.titel = "aufnahme.png"
	quellen := mitZiehen(t, nil)
	if _, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(0, 0), document.Pt(4, 4)),
		Fuellung: color.NRGBA{R: 255, A: 255}}); err != nil {
		t.Fatal(err)
	}
	l.setle()
	p := mitte(l.e.griff.rahmen)
	l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(float32(p.X), float32(p.Y))})
	l.setle()
	if links, _, _ := l.e.fussLinks(l.gtx()); !strings.Contains(links, "into another program") {
		t.Errorf("Hinweis %q", links)
	}
	l.zieheGriff(f32.Pt(3, -3))
	if len(*quellen) != 0 {
		t.Fatal("Ziehen unter der Schwelle")
	}
	l.zieheGriff(f32.Pt(0, -60))
	if len(*quellen) != 1 || !slices.Equal((*quellen)[0].MIMETypes, []string{mimePNG}) {
		t.Fatalf("Ziehen %v", *quellen)
	}
	if (*quellen)[0].Icon == nil {
		t.Error("Griff ohne Ziehsymbol")
	}
	roh, err := (*quellen)[0].Data(mimePNG)
	if err != nil {
		t.Fatal(err)
	}
	b, err := png.Decode(bytes.NewReader(roh))
	if err != nil {
		t.Fatal(err)
	}
	if r, g, _, a := b.At(1, 1).RGBA(); r>>8 != 255 || g != 0 || a>>8 != 255 {
		t.Errorf("ungespeicherter Kasten fehlt: %v", b.At(1, 1))
	}
	// Mit Ordner der Kopien: Datei-Adresse auf <Titel>.png.
	l.e.zieh.ordner = filepath.Join(t.TempDir(), "drag")
	l.zieheGriff(f32.Pt(50, 0))
	if len(*quellen) != 2 || !slices.Equal((*quellen)[1].MIMETypes, []string{mimeURIListe, mimePNG}) {
		t.Fatalf("Ziehen %v", *quellen)
	}
	uris, err := (*quellen)[1].Data(mimeURIListe)
	if err != nil {
		t.Fatal(err)
	}
	if pf := uriPfade(t, uris); len(pf) != 1 || filepath.Base(pf[0]) != "aufnahme.png" {
		t.Errorf("Kopien %q", pf)
	}
	// Während eines Zugs auf der Leinwand zieht der Griff nicht.
	l.e.s.SetzeRuhe(true)
	l.zieheGriff(f32.Pt(50, 0))
	l.e.s.SetzeRuhe(false)
	if len(*quellen) != 2 {
		t.Error("Ziehen während der Ruhe")
	}
}

// ADR-0061 Nachtrag 3: Das Symbol ist auf ziehSymbolPx verkleinert, deckt 85 %, hat einen hellen Rand und bei mehreren
// einen versetzten Rahmen dahinter; ein kleines Bild bleibt in seiner Größe.
func TestZiehSymbol(t *testing.T) {
	if ziehSymbol(nil, 1) != nil || ziehSymbol(image.NewNRGBA(image.Rect(0, 0, 0, 5)), 1) != nil {
		t.Error("Symbol ohne Fläche")
	}
	b := image.NewNRGBA(image.Rect(0, 0, 400, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 400; x++ {
			c := color.NRGBA{R: 200, A: 255}
			if x >= 200 {
				c = color.NRGBA{B: 200, A: 255}
			}
			b.SetNRGBA(x, y, c)
		}
	}
	s := ziehSymbol(b, 1)
	if s.Rect != image.Rect(0, 0, 128, 32) {
		t.Fatalf("Größe %v", s.Rect)
	}
	if c := s.NRGBAAt(10, 10); c != (color.NRGBA{R: 200, A: 216}) {
		t.Errorf("links %v", c)
	}
	if c := s.NRGBAAt(100, 10); c != (color.NRGBA{B: 200, A: 216}) {
		t.Errorf("rechts %v", c)
	}
	if c := s.NRGBAAt(0, 10); c != (color.NRGBA{R: 240, G: 240, B: 240, A: 216}) {
		t.Errorf("Rand %v", c)
	}
	m := ziehSymbol(b, 3)
	if m.Rect != image.Rect(0, 0, 128+ziehSymbolVersatz, 32+ziehSymbolVersatz) {
		t.Fatalf("mehrere: Größe %v", m.Rect)
	}
	if c := m.NRGBAAt(130, 30); c != (color.NRGBA{R: 128, G: 128, B: 128, A: 216}) {
		t.Errorf("Rahmen dahinter %v", c)
	}
	if c := m.NRGBAAt(130, 2); c.A != 0 {
		t.Errorf("über dem Rahmen %v", c)
	}
	k := ziehSymbol(image.NewNRGBA(image.Rect(5, 5, 25, 15)), 1)
	if k.Rect != image.Rect(0, 0, 20, 10) {
		t.Errorf("kleines Bild %v", k.Rect)
	}
	// Halb durchsichtige Kästen mitteln vormultipliziert: Farbe bleibt, Deckung halbiert.
	h := image.NewNRGBA(image.Rect(0, 0, 256, 2))
	for x := 0; x < 256; x += 2 {
		h.SetNRGBA(x, 0, color.NRGBA{G: 100, A: 255})
		h.SetNRGBA(x, 1, color.NRGBA{G: 100, A: 255})
		h.SetNRGBA(x+1, 0, color.NRGBA{G: 250}) // durchsichtig mit Farbe: zählt nicht
		h.SetNRGBA(x+1, 1, color.NRGBA{G: 250})
	}
	if c := verkleinere(h, 128).NRGBAAt(5, 0); c != (color.NRGBA{G: 100, A: 127}) {
		t.Errorf("Mittel %v", c)
	}
}
