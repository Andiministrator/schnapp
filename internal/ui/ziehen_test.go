// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/library"
	"github.com/Andiministrator/schnapp/internal/libview"
	"github.com/Andiministrator/schnapp/internal/portal"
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
// in einem eigenen Unterordner von drag/, ohne die Aufnahme zu öffnen; das nächste Ziehen lässt die Kopie liegen
// (ADR-0061 Nachtrag 7, F-1283).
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
	if !slices.Equal(q.MIMETypes, []string{mimeURIListe, mimePortal, mimePortalAlt, mimePNG}) {
		t.Errorf("Typen %q", q.MIMETypes)
	}
	uris, err := q.Data(mimeURIListe)
	if err != nil {
		t.Fatal(err)
	}
	pfade := uriPfade(t, uris)
	unter := filepath.Dir(pfade[0])
	if len(pfade) != 1 || filepath.Dir(unter) != l.e.zieh.ordner || !strings.HasPrefix(filepath.Base(unter), ziehUnterPraefix) ||
		filepath.Base(pfade[0]) != basis(l.pfade[0])+".png" {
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
	bild, err := png.Decode(bytes.NewReader(roh))
	if err != nil {
		t.Fatalf("kein PNG: %v", err)
	}
	// Nie die Arbeitsdatei (sie trägt das Original, ADR-0061 Punkt 3; Kritik #340 K-3): gerendert ohne Schnapp-Blöcke.
	if bytes.Contains(roh, []byte("snAP")) || bytes.Contains(roh, []byte("snAO")) {
		t.Error("Kopie trägt die Blöcke der Arbeitsdatei")
	}
	if arbeit, _ := os.ReadFile(l.pfade[0]); bytes.Equal(arbeit, roh) {
		t.Error("Kopie ist die Arbeitsdatei")
	}
	if bild.Bounds().Empty() {
		t.Error("leeres Bild")
	}
	if datei, _ := os.ReadFile(pfade[0]); !bytes.Equal(datei, roh) {
		t.Error("Kopie und PNG verschieden")
	}
	if _, err := q.Data("text/plain"); err == nil {
		t.Error("Inhalt für einen nicht angebotenen Typ")
	}
	l.warte(func() bool { return ziehAbgeholt(l.e) == 1 })
	if len(l.aufrufe()) != 0 {
		t.Errorf("Ziehen öffnete %q", l.aufrufe())
	}
	if st, err := os.Stat(unter); err != nil || st.Mode().Perm() != 0o700 {
		t.Errorf("Unterordner %v %v", st, err)
	}
	// Das nächste Ziehen lässt die Kopien liegen (ein spät lesendes Ziel braucht sie) und nimmt einen neuen Ordner.
	l.zieheVon(l.kachel(2), f32.Pt(-30, 0), false)
	if len(*quellen) != 2 {
		t.Fatal("zweites Ziehen nicht begonnen")
	}
	uris2, err := (*quellen)[1].Data(mimeURIListe)
	if err != nil {
		t.Fatal(err)
	}
	if p2 := uriPfade(t, uris2); filepath.Dir(p2[0]) == unter {
		t.Errorf("zweites Ziehen im selben Ordner %q", p2[0])
	}
	l.warte(func() bool { return ziehAbgeholt(l.e) == 2 })
	if _, err := os.Stat(pfade[0]); err != nil {
		t.Errorf("alte Kopie vom nächsten Ziehen geräumt: %v", err)
	}
}

// ziehAbgeholt zählt die Ziehen, deren Rendern das Fenster abgeholt hat und deren Kopien noch liegen.
func ziehAbgeholt(e *editor) int {
	n := 0
	for _, a := range e.zieh.ablagen {
		if a.fertig {
			n++
		}
	}
	return n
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
	if len(*quellen) != 1 || !slices.Equal((*quellen)[0].MIMETypes, []string{mimeURIListe, mimePortal, mimePortalAlt}) {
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
	if _, err := z.daten(mimePNG); err == nil || !z.frist.Load() {
		t.Errorf("Antwort ohne Rendern, Frist %v", z.frist.Load())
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
	// Unterordner der Ziehen (Nachtrag 7): alte gehen samt .png, neue und fremde bleiben.
	unter := func(name string, alter time.Duration, dateien ...string) string {
		u := filepath.Join(ordner, name)
		if err := os.Mkdir(u, 0o700); err != nil {
			t.Fatal(err)
		}
		for _, d := range dateien {
			if err := os.WriteFile(filepath.Join(u, d), []byte("x"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Chtimes(u, jetzt.Add(-alter), jetzt.Add(-alter)); err != nil {
			t.Fatal(err)
		}
		return u
	}
	altU := unter("z-alt", 25*time.Hour, "a.png", "b.png")
	neuU := unter("z-neu", time.Hour, "a.png")
	fremdU := unter("fremd", 48*time.Hour, "a.png")
	gemischtU := unter("z-gemischt", 48*time.Hour, "a.png", "notiz.txt")
	raeumeAlteKopien(ordner, ziehAlter, jetzt)
	for p, soll := range map[string]bool{altU: false, neuU: true, fremdU: true, gemischtU: true,
		filepath.Join(gemischtU, "a.png"): false, filepath.Join(gemischtU, "notiz.txt"): true} {
		if _, err := os.Stat(p); (err == nil) != soll {
			t.Errorf("%s: vorhanden %v, soll %v", p, err == nil, soll)
		}
	}
	// raeumeZiehOrdner nimmt nur Unterordner direkt im Ordner mit dem Präfix.
	draussen := t.TempDir()
	if err := os.WriteFile(filepath.Join(draussen, "x.png"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	draussenZ := filepath.Join(draussen, "z-x")
	if err := os.Mkdir(draussenZ, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(draussenZ, "x.png"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	raeumeZiehOrdner(ordner, draussen)
	raeumeZiehOrdner(ordner, draussenZ)
	raeumeZiehOrdner(ordner, fremdU)
	if _, err := os.Stat(filepath.Join(draussen, "x.png")); err != nil {
		t.Error("Ordner außerhalb geräumt")
	}
	if _, err := os.Stat(filepath.Join(draussenZ, "x.png")); err != nil {
		t.Error("Ordner mit Präfix außerhalb geräumt")
	}
	if _, err := os.Stat(filepath.Join(fremdU, "a.png")); err != nil {
		t.Error("Ordner ohne Präfix geräumt")
	}
	raeumeZiehOrdner(ordner, neuU)
	if _, err := os.Stat(neuU); err == nil {
		t.Error("Unterordner nicht geräumt")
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
	if len(*quellen) != 2 || !slices.Equal((*quellen)[1].MIMETypes, []string{mimeURIListe, mimePortal, mimePortalAlt, mimePNG}) {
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

// Kritik #340 K-2: Endet das Ziehen ohne Ablage, hört das Rendern auf; eine abgelaufene Frist sagt die Fußzeile; mehr
// als ziehGrenze Aufnahmen gehen nicht auf einmal.
func TestZiehenAbbruchFristGrenze(t *testing.T) {
	ordner := filepath.Join(t.TempDir(), "drag")
	in := &ziehInhalt{fertig: make(chan struct{})}
	in.ende(true)
	if in.abgebrochen.Load() {
		t.Fatal("Ablage gilt als Abbruch")
	}
	in.ende(false)
	r := rendereZiehen([]mehrExportAuftrag{{name: "a", err: errors.New("nie gerendert")}}, ordner, in)
	if r.gescheitert != 0 || len(r.kopien) != 0 || len(in.uris) != 0 {
		t.Errorf("nach dem Abbruch weiter gerendert: %+v", r)
	}

	l := neuerLeistenLauf(t, image.Pt(1200, 800), 3)
	l.e.zieh.ordner = filepath.Join(t.TempDir(), "drag")
	l.e.zieh.antwort = make(chan ziehEnde, 1)
	l.e.zieh.antwort <- ziehEnde{frist: true}
	if !l.e.ziehenAbholen() || !strings.Contains(l.e.meldung.Text, "took too long") {
		t.Errorf("Frist ohne Meldung: %q", l.e.meldung.Text)
	}
	quellen := mitZiehen(t, nil)
	alt := ziehGrenze
	ziehGrenze = 1
	t.Cleanup(func() { ziehGrenze = alt })
	rel := func(p string) string {
		r, _ := filepath.Rel(l.e.bib.Bibliothek.Orte.Ablage, p)
		return filepath.ToSlash(r)
	}
	if l.e.ziehenVorschauen([]string{rel(l.pfade[0]), rel(l.pfade[1])}) || len(*quellen) != 0 {
		t.Error("über der Grenze gezogen")
	}
	if !strings.Contains(l.e.meldung.Text, "At most 1") {
		t.Errorf("Meldung %q", l.e.meldung.Text)
	}
	if !l.e.ziehenVorschauen([]string{rel(l.pfade[0])}) || len(*quellen) != 1 || (*quellen)[0].Ended == nil {
		t.Error("eine Aufnahme nicht gezogen oder ohne Ende")
	}
	l.warte(func() bool { return ziehAbgeholt(l.e) == 1 })
}

// Kritik #340 K-7: Eine Sperre für alle Auslöser — Einstellungstafel, Arbeit der Bibliothek, Ruhe nach dem Löschen,
// Laden.
func TestZiehenGesperrt(t *testing.T) {
	l := neuerLeistenLauf(t, image.Pt(1200, 800), 3)
	l.e.zieh.ordner = filepath.Join(t.TempDir(), "drag")
	quellen := mitZiehen(t, nil)
	rel, _ := filepath.Rel(l.e.bib.Bibliothek.Orte.Ablage, l.pfade[0])
	for name, setze := range map[string]func(bool){
		"Tafel":  func(an bool) { l.e.einst.offen = an },
		"Arbeit": func(an bool) { l.e.bibl.arbeitLaeuft = an },
		"Laden":  func(an bool) { l.e.wechsel.laedt = an },
		"Löschen": func(an bool) {
			l.e.bibl.loeschRuheBis = time.Time{}
			if an {
				l.e.bibl.loeschRuheBis = leisteUhr().Add(time.Hour)
			}
		},
	} {
		setze(true)
		if l.e.ziehenVorschauen([]string{filepath.ToSlash(rel)}) || l.e.ziehenBild() {
			t.Errorf("%s: gezogen", name)
		}
		setze(false)
	}
	if len(*quellen) != 0 {
		t.Fatalf("%d Ziehen trotz Sperre", len(*quellen))
	}
	if !l.e.ziehenVorschauen([]string{filepath.ToSlash(rel)}) {
		t.Error("ohne Sperre nicht gezogen")
	}
	l.warte(func() bool { return ziehAbgeholt(l.e) == 1 })
}

// Kritik #340 K-8: Rückt zwischen Druck und Ziehen eine andere Aufnahme an die Stelle, gilt der Druck nicht.
func TestZiehenAndereAufnahmeAnDerStelle(t *testing.T) {
	l := neuerLeistenLauf(t, image.Pt(1200, 800), 3)
	l.e.zieh.ordner = filepath.Join(t.TempDir(), "drag")
	quellen := mitZiehen(t, nil)
	p := l.kachel(0)
	pos := f32.Pt(float32(p.X), float32(p.Y))
	l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: pos})
	l.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos})
	l.setle()
	if !l.e.unten.druck.an || l.e.unten.druck.pfad == "" {
		t.Fatalf("Druck %+v", l.e.unten.druck)
	}
	l.e.unten.druck.pfad = "2026-01/andere.png"
	l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos.Add(f32.Pt(30, -40))})
	l.r.Queue(pointer.Event{Kind: pointer.Cancel, Source: pointer.Mouse})
	l.setle()
	if len(*quellen) != 0 {
		t.Error("andere Aufnahme gezogen")
	}
}

// Kritik #340 K-4: Der Ordner der Kopien ist ein echter, eigener Ordner mit 0700; ein Verweis wird weder beschrieben
// noch geräumt.
func TestZiehOrdnerBereit(t *testing.T) {
	basis := t.TempDir()
	ordner := filepath.Join(basis, "drag")
	if err := os.Mkdir(ordner, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := ziehOrdnerBereit(ordner); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(ordner); st.Mode().Perm() != 0o700 {
		t.Errorf("Rechte %v", st.Mode().Perm())
	}
	ziel := filepath.Join(basis, "bilder")
	if err := os.Mkdir(ziel, 0o700); err != nil {
		t.Fatal(err)
	}
	alt := filepath.Join(ziel, "alt.png")
	if err := os.WriteFile(alt, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	vor := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(alt, vor, vor); err != nil {
		t.Fatal(err)
	}
	verweis := filepath.Join(basis, "verweis")
	if err := os.Symlink(ziel, verweis); err != nil {
		t.Fatal(err)
	}
	if err := ziehOrdnerBereit(verweis); err == nil {
		t.Error("Verweis als Ordner angenommen")
	}
	raeumeAlteKopien(verweis, ziehAlter, time.Now())
	if _, err := os.Stat(alt); err != nil {
		t.Error("durch den Verweis geräumt")
	}
	r := rendereZiehen([]mehrExportAuftrag{{name: "a", err: errors.New("x")}}, verweis, &ziehInhalt{})
	if r.gescheitert != 1 {
		t.Errorf("in den Verweis geschrieben: %+v", r)
	}
}

// ADR-0061 Nachtrag 5: Programme in einer Sandbox holen die Kopien über das Portal. Der Schlüssel kommt mit NUL wie bei
// GTK, unter beiden Namen derselbe, die Übergabe entsteht einmal und nur für die Kopien; das nächste Ziehen beendet sie.
func TestZiehenUebergabePortal(t *testing.T) {
	var angemeldet [][]string
	alt := starteUebergabe
	starteUebergabe = func(_ context.Context, pfade []string) (*portal.Uebergabe, error) {
		angemeldet = append(angemeldet, pfade)
		return &portal.Uebergabe{Schluessel: "schluessel-" + strconv.Itoa(len(angemeldet))}, nil
	}
	t.Cleanup(func() { starteUebergabe = alt })
	l := neuerLeistenLauf(t, image.Pt(1200, 800), 3)
	l.e.zieh.ordner = filepath.Join(t.TempDir(), "drag")
	quellen := mitZiehen(t, nil)
	l.zieheVon(l.kachel(0), f32.Pt(30, -40), false)
	if len(*quellen) != 1 {
		t.Fatalf("%d Ziehen", len(*quellen))
	}
	q := (*quellen)[0]
	k1, err := q.Data(mimePortal)
	if err != nil || string(k1) != "schluessel-1\x00" {
		t.Fatalf("Schlüssel %q %v", k1, err)
	}
	// je Anfrage eine eigene Übergabe (autostop verbraucht sie beim ersten Abholen, Kritik K-A2)
	if k2, _ := q.Data(mimePortalAlt); string(k2) != "schluessel-2\x00" || len(angemeldet) != 2 {
		t.Errorf("zweite Anfrage %q, %d Anmeldungen", k2, len(angemeldet))
	}
	uris, _ := q.Data(mimeURIListe)
	if !slices.Equal(angemeldet[0], uriPfade(t, uris)) {
		t.Errorf("angemeldet %q", angemeldet[0])
	}
	l.warte(func() bool { return ziehAbgeholt(l.e) == 1 })
	erstes := l.e.zieh.letzter
	l.zieheVon(l.kachel(1), f32.Pt(30, -40), false)
	l.warte(func() bool {
		erstes.mu.Lock()
		defer erstes.mu.Unlock()
		return erstes.zu && len(erstes.uebergaben) == 0
	})
	if _, err := q.Data(mimePortal); err == nil {
		t.Error("Übergabe nach dem nächsten Ziehen")
	}
	l.warte(func() bool { return ziehAbgeholt(l.e) == 2 }) // die Kopien des ersten bleiben (Nachtrag 7)
	// Ohne Portal: kein Inhalt für den Typ, das Ziehen bleibt.
	starteUebergabe = func(context.Context, []string) (*portal.Uebergabe, error) { return nil, portal.ErrKeineUebergabe }
	in := &ziehInhalt{fertig: make(chan struct{}), pfade: []string{"/x.png"}}
	close(in.fertig)
	if _, err := in.daten(mimePortal); err == nil {
		t.Error("Schlüssel ohne Portal")
	}
}

// Kritik K-A1/K-A3/C-1/C-2: Schliessen wartet nicht auf eine hängende Anmeldung und bricht sie ab; eine gescheiterte
// Anmeldung lässt die nächste Anfrage neu versuchen; ein Ende ohne Ablage nach einer Anfrage rendert weiter; ein
// Verweis als Ordner wird nicht geräumt; ohne Ordner gibt es das PNG einer Aufnahme trotzdem.
func TestZiehenUebergabeRandfaelle(t *testing.T) {
	alt := starteUebergabe
	t.Cleanup(func() { starteUebergabe = alt })
	gestartet := make(chan struct{})
	starteUebergabe = func(ctx context.Context, _ []string) (*portal.Uebergabe, error) {
		close(gestartet)
		<-ctx.Done() // hängendes Portal
		return nil, ctx.Err()
	}
	in := &ziehInhalt{fertig: make(chan struct{}), pfade: []string{"/x.png"}}
	close(in.fertig)
	fehler := make(chan error, 1)
	go func() { _, err := in.daten(mimePortal); fehler <- err }()
	<-gestartet
	start := time.Now()
	in.schliesse()
	if d := time.Since(start); d > 200*time.Millisecond {
		t.Errorf("Schliessen wartete %v auf das Portal", d)
	}
	select {
	case err := <-fehler:
		if err == nil {
			t.Error("Schlüssel nach dem Schliessen")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Anmeldung nicht abgebrochen")
	}
	// gescheitert, dann neu versucht
	n := 0
	starteUebergabe = func(context.Context, []string) (*portal.Uebergabe, error) {
		n++
		if n == 1 {
			return nil, portal.ErrKeineUebergabe
		}
		return &portal.Uebergabe{Schluessel: "k"}, nil
	}
	in2 := &ziehInhalt{fertig: make(chan struct{}), pfade: []string{"/x.png"}}
	close(in2.fertig)
	if _, err := in2.daten(mimePortal); err == nil {
		t.Error("erste Anmeldung sollte scheitern")
	}
	if k, err := in2.daten(mimePortal); err != nil || string(k) != "k\x00" {
		t.Errorf("kein zweiter Versuch: %q %v", k, err)
	}
	// Ende ohne Ablage nach einer Anfrage: kein Abbruch
	in3 := &ziehInhalt{fertig: make(chan struct{})}
	go func() { _, _ = in3.daten(mimeURIListe) }()
	for in3.anfragen.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	in3.ende(false)
	if in3.abgebrochen.Load() {
		t.Error("Ende nach einer Anfrage bricht das Rendern ab")
	}
	close(in3.fertig)
	// Verweis als Ordner: raeumeZiehOrdner rührt nichts an, weder als Ordner noch als Unterordner
	basis := t.TempDir()
	ziel := filepath.Join(basis, "echt")
	if err := os.Mkdir(ziel, 0o700); err != nil {
		t.Fatal(err)
	}
	datei := filepath.Join(ziel, "a.png")
	if err := os.WriteFile(datei, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	verweis := filepath.Join(basis, "verweis")
	if err := os.Symlink(ziel, verweis); err != nil {
		t.Fatal(err)
	}
	zVerweis := filepath.Join(basis, "z-verweis")
	if err := os.Symlink(ziel, zVerweis); err != nil {
		t.Fatal(err)
	}
	raeumeZiehOrdner(basis, zVerweis)
	raeumeZiehOrdner(verweis, filepath.Join(verweis, "z-x"))
	if _, err := os.Stat(datei); err != nil {
		t.Error("durch den Verweis geräumt")
	}
	// Ordner unbrauchbar, eine Aufnahme: PNG trotzdem
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 4, 4)))
	if err != nil {
		t.Fatal(err)
	}
	in4 := &ziehInhalt{fertig: make(chan struct{})}
	r := rendereZiehen([]mehrExportAuftrag{{name: "a", d: d}}, verweis, in4)
	if in4.png == nil || r.gescheitert != 0 {
		t.Errorf("ohne Ordner kein PNG: %+v", r)
	}
}

// F-1283, ADR-0061 Nachtrag 7: Die Kopien eines Ziehens gehen, sobald die offene Quelle neu geschwärzt wird (auch
// ungespeichert) oder eine Quelle in den Papierkorb geht; Kopien anderer Ziehen bleiben. Über ziehBehalten räumt das
// nächste Ziehen das älteste.
func TestZiehKopienGehenMitDerQuelle(t *testing.T) {
	l := neuerLeistenLauf(t, image.Pt(1200, 800), 3)
	l.e.zieh.ordner = filepath.Join(t.TempDir(), "drag")
	quellen := mitZiehen(t, nil)
	kopie := func(i int) string {
		t.Helper()
		uris, err := (*quellen)[i].Data(mimeURIListe)
		if err != nil {
			t.Fatal(err)
		}
		return uriPfade(t, uris)[0]
	}
	weg := func(p string) func() bool {
		return func() bool { _, err := os.Stat(p); return errors.Is(err, os.ErrNotExist) }
	}
	if !l.e.istOffen(l.pfade[1]) {
		t.Fatal("Stelle 1 nicht offen")
	}
	l.zieheVon(l.kachel(1), f32.Pt(30, -40), false) // die offene
	offen := kopie(0)
	l.zieheVon(l.kachel(0), f32.Pt(30, -40), false) // eine andere
	andere := kopie(1)
	l.warte(func() bool { return ziehAbgeholt(l.e) == 2 })
	l.bild()
	if _, err := os.Stat(offen); err != nil {
		t.Fatalf("Kopie ohne Schwärzen geräumt: %v", err)
	}
	if err := l.e.s.D.Schwaerzen(image.Rect(0, 0, 4, 4), document.Schwaerzung{Farbe: color.NRGBA{A: 255}}); err != nil {
		t.Fatal(err)
	}
	// Erst die Datei, dann der leere Unterordner (raeumeZiehOrdner): auf beides warten, sonst trifft die Prüfung den
	// Augenblick dazwischen (CI e1ea5f41, F-1601). Bleibt der Ordner liegen, läuft warte ab.
	l.warte(weg(offen))
	l.warte(weg(filepath.Dir(offen)))
	if _, err := os.Stat(andere); err != nil {
		t.Errorf("Kopie einer anderen Quelle geräumt: %v", err)
	}
	// Papierkorb einer Quelle räumt ihre Kopien.
	rel, _ := l.b.Relativ(l.pfade[0])
	l.e.papierkorbAnfrage(rel, false, nil)
	l.warte(weg(andere))
	l.warte(func() bool { return !l.e.bibl.arbeitLaeuft && !l.e.loeschRuht() && len(l.e.unten.l.Eintraege()) == 2 })

	// ziehBehalten: das dritte Ziehen bei Grenze 2 räumt das erste.
	alt := ziehBehalten
	ziehBehalten = 2
	t.Cleanup(func() { ziehBehalten = alt })
	l.zieheVon(l.kachel(0), f32.Pt(30, -40), false)
	k1 := kopie(2)
	l.zieheVon(l.kachel(1), f32.Pt(30, -40), false)
	k2 := kopie(3)
	l.warte(func() bool { return ziehAbgeholt(l.e) == 2 })
	l.zieheVon(l.kachel(0), f32.Pt(30, -40), false)
	k3 := kopie(4)
	l.warte(weg(k1))
	for _, p := range []string{k2, k3} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s geräumt: %v", p, err)
		}
	}
	// Papierkorb mehrerer (papierkorbArbeit) räumt ebenso.
	l.warte(func() bool { return ziehAbgeholt(l.e) == 2 })
	rel2, _ := l.b.Relativ(l.pfade[2])
	l.e.papierkorbArbeit([]string{rel2}, false)
	l.warte(weg(k2))
	if _, err := os.Stat(k3); err != nil {
		t.Errorf("Kopie der offenen geräumt: %v", err)
	}
	l.warte(func() bool { return !l.e.bibl.arbeitLaeuft })
}

// Ein Dokument, das nach dem Ziehen neu geladen wurde (Wechsel und zurück), vergleicht gegen 0: Erst eine neue
// Schwärzung räumt, das Laden allein nicht.
func TestZiehKopienNeuGeladen(t *testing.T) {
	e := &editor{}
	e.zieh.ordner = t.TempDir()
	unter, err := os.MkdirTemp(e.zieh.ordner, ziehUnterPraefix+"*")
	if err != nil {
		t.Fatal(err)
	}
	kopie := filepath.Join(unter, "a.png")
	if err := os.WriteFile(kopie, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	alt, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 8, 8)))
	if err != nil {
		t.Fatal(err)
	}
	if err := alt.Schwaerzen(image.Rect(0, 0, 2, 2), document.Schwaerzung{Farbe: color.NRGBA{A: 255}}); err != nil {
		t.Fatal(err)
	}
	e.zieh.ablagen = []*ziehAblage{{unter: unter, fertig: true, quellen: []string{"/a/x.png"}, dok: alt,
		stand: alt.SchwaerzStand(), zeit: time.Now()}}
	// Dasselbe Dokument mit einer Schwärzung schon vor dem Ziehen: kein Räumen ohne neue.
	e.s = canvas.NeueSitzung(alt)
	e.pfad = func() string { return "/a/x.png" }
	e.ziehKopienRaeumen(true)
	if len(e.zieh.ablagen) != 1 {
		t.Fatal("Schwärzung vor dem Ziehen räumt")
	}
	neu, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 8, 8)))
	if err != nil {
		t.Fatal(err)
	}
	e.s = canvas.NeueSitzung(neu)
	e.ziehKopienRaeumen(true)
	if len(e.zieh.ablagen) != 1 {
		t.Fatal("neu geladenes Dokument ohne Schwärzung räumt")
	}
	if err := neu.Schwaerzen(image.Rect(0, 0, 2, 2), document.Schwaerzung{Farbe: color.NRGBA{A: 255}}); err != nil {
		t.Fatal(err)
	}
	e.ziehKopienRaeumen(true)
	if _, err := os.Stat(unter); !errors.Is(err, os.ErrNotExist) || len(e.zieh.ablagen) != 0 {
		t.Errorf("nach neuer Schwärzung liegt %v, %d Ziehen", err, len(e.zieh.ablagen))
	}
}

// Kritik 03.12. K-1: Der Pfad der offenen Datei wechselt beim Speichern als neue Aufnahme (Datei von außen, einfaches
// Bild, Ausweichen), das Dokument bleibt dasselbe. Eine Schwärzung danach räumt die Kopie trotzdem, und der neue Pfad
// gilt für den Papierkorb.
func TestZiehKopienPfadwechsel(t *testing.T) {
	e := &editor{}
	e.zieh.ordner = t.TempDir()
	neuKopie := func() string {
		t.Helper()
		unter, err := os.MkdirTemp(e.zieh.ordner, ziehUnterPraefix+"*")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(unter, "a.png"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		return unter
	}
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 8, 8)))
	if err != nil {
		t.Fatal(err)
	}
	e.s = canvas.NeueSitzung(d)
	pfad := "/aussen/x.png"
	e.pfad = func() string { return pfad }
	alt := pfad
	u1 := neuKopie()
	e.zieh.ablagen = []*ziehAblage{{unter: u1, fertig: true, quellen: []string{pfad}, dok: d, zeit: time.Now()}}
	pfad = "/bilder/schnapp/2026-12/x.png" // Übernahme: neuer Pfad, dasselbe Dokument
	e.ziehKopienRaeumen(true)
	e.ziehKopienVerwerfen(pfad) // der Papierkorb der neuen Aufnahme findet es (räumt im Hintergrund)
	for ende := time.Now().Add(5 * time.Second); time.Now().Before(ende); time.Sleep(time.Millisecond) {
		if _, err := os.Stat(u1); err != nil {
			break
		}
	}
	if _, err := os.Stat(u1); err == nil || len(e.zieh.ablagen) != 0 {
		t.Fatalf("Papierkorb nach Pfadwechsel: %v, %d Ziehen", err, len(e.zieh.ablagen))
	}
	u2 := neuKopie()
	e.zieh.ablagen = []*ziehAblage{{unter: u2, fertig: true, quellen: []string{alt}, dok: d, zeit: time.Now()}}
	if err := d.Schwaerzen(image.Rect(0, 0, 2, 2), document.Schwaerzung{Farbe: color.NRGBA{A: 255}}); err != nil {
		t.Fatal(err)
	}
	e.ziehKopienRaeumen(true)
	if _, err := os.Stat(u2); err == nil || len(e.zieh.ablagen) != 0 {
		t.Errorf("Schwärzen nach Pfadwechsel: %v, %d Ziehen", err, len(e.zieh.ablagen))
	}
}

// Kritik 03.12. K-2 und K-3: Reste eines abgebrochenen Schreibens gehen mit; nach dem Räumen liefert der Inhalt im
// Speicher nichts mehr; das Schließen holt laufendes Rendern ab.
func TestZiehKopienResteUndSpeicher(t *testing.T) {
	ordner := t.TempDir()
	unter, err := os.MkdirTemp(ordner, ziehUnterPraefix+"*")
	if err != nil {
		t.Fatal(err)
	}
	rest := filepath.Join(unter, ".schnapp-export-0011223344556677")
	if err := os.WriteFile(rest, []byte("png-inhalt"), 0o600); err != nil {
		t.Fatal(err)
	}
	alt := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(unter, alt, alt); err != nil {
		t.Fatal(err)
	}
	raeumeAlteKopien(ordner, ziehAlter, time.Now())
	if _, err := os.Stat(unter); err == nil {
		t.Error("Rest des Schreibens hält den Ordner")
	}

	e := &editor{}
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 8, 8)))
	if err != nil {
		t.Fatal(err)
	}
	e.s = canvas.NeueSitzung(d)
	e.pfad = func() string { return "/a/x.png" }
	in := &ziehInhalt{fertig: make(chan struct{}), png: []byte("png")}
	close(in.fertig)
	e.zieh.ablagen = []*ziehAblage{{fertig: true, quellen: []string{"/a/x.png"}, dok: d, zeit: time.Now(), inhalt: in}}
	if _, err := in.daten(mimePNG); err != nil {
		t.Fatal(err)
	}
	if err := d.Schwaerzen(image.Rect(0, 0, 2, 2), document.Schwaerzung{Farbe: color.NRGBA{A: 255}}); err != nil {
		t.Fatal(err)
	}
	e.ziehKopienRaeumen(true)
	if _, err := in.daten(mimePNG); err == nil {
		t.Error("PNG nach der Schwärzung noch ausgeliefert")
	}

	// Schließen: ein laufendes Rendern wird abgebrochen und abgeholt.
	in2 := &ziehInhalt{fertig: make(chan struct{})}
	a := &ziehAblage{quellen: []string{"/a/y.png"}, zeit: time.Now(), inhalt: in2}
	e.zieh.ablagen = []*ziehAblage{a}
	e.zieh.antwort = make(chan ziehEnde, 1)
	go func() {
		for !in2.abgebrochen.Load() {
			time.Sleep(time.Millisecond)
		}
		e.zieh.antwort <- ziehEnde{ablage: a, unter: "/x/z-1"}
	}()
	e.ziehenAbwarten(5 * time.Second)
	if !a.fertig || a.unter != "/x/z-1" {
		t.Errorf("Rendern beim Schließen nicht abgeholt: %+v", a)
	}
}

// Verify 03.12. V-1: Eine Aufnahme, die beim Ziehen nicht offen war, wird geöffnet und als neue Aufnahme gespeichert
// (Pfadwechsel des offenen Dokuments); eine Schwärzung danach räumt ihre Kopie trotzdem.
func TestZiehKopienPfadwechselNichtOffen(t *testing.T) {
	e := &editor{}
	e.zieh.ordner = t.TempDir()
	unter, err := os.MkdirTemp(e.zieh.ordner, ziehUnterPraefix+"*")
	if err != nil {
		t.Fatal(err)
	}
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 8, 8)))
	if err != nil {
		t.Fatal(err)
	}
	e.s = canvas.NeueSitzung(d)
	pfad := "/bilder/schnapp/2026-12/x.png"
	e.pfad = func() string { return pfad }
	e.zieh.ablagen = []*ziehAblage{{unter: unter, fertig: true, quellen: []string{pfad}, zeit: time.Now()}}
	e.ziehKopienRaeumen(true) // geöffnet, Stand 0: bleibt
	pfad = "/bilder/schnapp/2026-12/x-2.png"
	e.ziehKopienRaeumen(true)
	if err := d.Schwaerzen(image.Rect(0, 0, 2, 2), document.Schwaerzung{Farbe: color.NRGBA{A: 255}}); err != nil {
		t.Fatal(err)
	}
	e.ziehKopienRaeumen(true)
	if _, err := os.Stat(unter); err == nil {
		t.Errorf("Kopie liegt nach Pfadwechsel und Schwärzung noch (%d Ziehen)", len(e.zieh.ablagen))
	}
}

// Verify 03.12. V-3: Die Quelle wird auch über einen Verweis auf die Ablage erkannt; verwerfe beendet die Übergabe
// und bricht das Rendern ab; ohne Änderung prüft das nächste Bild ohne Dateizugriff (V-2).
func TestZiehQuelleVerweisUndVerwerfen(t *testing.T) {
	wurzel := t.TempDir()
	ablage := filepath.Join(wurzel, "Bilder", "schnapp")
	monat := filepath.Join(ablage, "2026-12")
	if err := os.MkdirAll(monat, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(ablage, filepath.Join(wurzel, "verweis")); err != nil {
		t.Fatal(err)
	}
	x := filepath.Join(monat, "x.png")
	if err := os.WriteFile(x, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	e := &editor{}
	e.bib = &Anbindung{Bibliothek: library.Neu(library.Orte{Ablage: ablage})}
	a := &ziehAblage{quellen: []string{x}}
	if !e.ziehQuelle(a, filepath.Join(wurzel, "verweis", "2026-12", "x.png")) {
		t.Error("Verweis nicht erkannt")
	}
	if e.ziehQuelle(a, filepath.Join(monat, "y.png")) {
		t.Error("andere Aufnahme als Quelle erkannt")
	}

	alt := starteUebergabe
	starteUebergabe = func(context.Context, []string) (*portal.Uebergabe, error) {
		return &portal.Uebergabe{Schluessel: "k"}, nil
	}
	t.Cleanup(func() { starteUebergabe = alt })
	in := &ziehInhalt{fertig: make(chan struct{}), pfade: []string{x}}
	close(in.fertig)
	if _, err := in.daten(mimePortal); err != nil {
		t.Fatal(err)
	}
	in.verwerfe()
	in.mu.Lock()
	zu, offen := in.zu, len(in.uebergaben)
	in.mu.Unlock()
	if !zu || offen != 0 || !in.abgebrochen.Load() {
		t.Errorf("verwerfe: zu %v, %d Übergaben offen, abgebrochen %v", zu, offen, in.abgebrochen.Load())
	}
}

// Verify 03.12. V-3: Das Schließen holt laufendes Rendern ab und räumt danach ein zum Räumen markiertes Ziehen.
func TestZiehenSchliessenRaeumtNachRendern(t *testing.T) {
	l := neuerLeistenLauf(t, image.Pt(1200, 800), 2)
	l.e.zieh.ordner = t.TempDir()
	unter, err := os.MkdirTemp(l.e.zieh.ordner, ziehUnterPraefix+"*")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(unter, "a.png"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	in := &ziehInhalt{fertig: make(chan struct{})}
	a := &ziehAblage{quellen: []string{"/a/x.png"}, zeit: time.Now(), inhalt: in, weg: true}
	l.e.zieh.ablagen = []*ziehAblage{a}
	l.e.zieh.antwort = make(chan ziehEnde, 1)
	go func() {
		for !in.abgebrochen.Load() {
			time.Sleep(time.Millisecond)
		}
		l.e.zieh.antwort <- ziehEnde{ablage: a, unter: unter}
	}()
	_ = l.e.zerstoert(nil)
	if _, err := os.Stat(unter); err == nil {
		t.Error("Kopie des verworfenen Ziehens nach dem Schließen noch da")
	}
}
