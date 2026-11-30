// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"image/color"
	"math"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/render"
)

// ADR-0060 Punkt 10: „Border“, „Rounded corners“ und „Drop shadow“ stehen als Schalter im Menü Bild; jeder Schalter
// meldet in der Fußzeile, setzt den Haken und ändert die Vorschau der Leinwand (Punkt 9), nicht das Leinwandbild.
func TestMenueBildeffekte(t *testing.T) {
	e := testEditor(t)
	eintrag := func(a aktion) menueEintrag {
		for _, en := range e.menueEintraegeVon(menueBild) {
			if en.akt == a {
				return en
			}
		}
		t.Fatalf("Eintrag %v fehlt im Menü Bild", a)
		return menueEintrag{}
	}
	stand := e.s.BildAenderung()
	e.effektPruefen()
	if e.effekt.da || e.effekt.innen != 0 {
		t.Fatal("Vorschau ohne Effekte")
	}
	for _, f := range []struct {
		akt   aktion
		w     canvas.Bildeffekt
		an    string
		rand  bool
		innen bool
	}{
		{aktBildRahmen, canvas.EffektRahmen, "Border on", true, false},
		{aktBildEcken, canvas.EffektEcken, "Rounded corners on", true, false}, // Rahmen 4 < Ecken 12: innen 8
		{aktBildSchatten, canvas.EffektSchatten, "Drop shadow on", true, false},
	} {
		if en := eintrag(f.akt); !en.an || en.aktiv {
			t.Fatalf("%v vorher: an %v aktiv %v", f.akt, en.an, en.aktiv)
		}
		e.fuehreAus(layout.Context{}, f.akt, true)
		if !e.s.BildeffektAn(f.w) || !eintrag(f.akt).aktiv || e.meldung.Text != f.an || !e.s.Geaendert() {
			t.Errorf("%v: an %v, Meldung %q", f.akt, e.s.BildeffektAn(f.w), e.meldung.Text)
		}
		e.effektPruefen()
		if e.effekt.da != f.rand {
			t.Errorf("%v: Vorschau da %v", f.akt, e.effekt.da)
		}
	}
	if len(e.effekt.bretter) != 1 || e.effekt.bretter[0].r != e.s.D.EffektRahmen() {
		t.Errorf("Schachbrett %+v, Effektfläche %v", e.effekt.bretter, e.s.D.EffektRahmen())
	}
	if e.effekt.innen != 8 {
		t.Errorf("innerer Radius %d", e.effekt.innen)
	}
	if e.s.BildAenderung() != stand {
		t.Error("das Leinwandbild hat sich geändert")
	}
	if txt := fussText(feldBildVon(e)); txt == "Image 40 × 30" {
		t.Errorf("Feld Bild nennt die Ausgabe mit Effekten nicht: %q", txt)
	}
	// Ausschalten und Rückgängig.
	e.fuehreAus(layout.Context{}, aktBildSchatten, true)
	if e.s.BildeffektAn(canvas.EffektSchatten) || e.meldung.Text != "Drop shadow off" {
		t.Errorf("Schatten aus: %q", e.meldung.Text)
	}
	if err := e.s.D.Rueckgaengig(); err != nil || !e.s.BildeffektAn(canvas.EffektSchatten) {
		t.Errorf("Rückgängig: %v", err)
	}
	// Beim Zuschneiden keine Vorschau.
	e.s.SetzeWerkzeug(canvas.WerkzeugZuschneiden)
	e.effektPruefen()
	if e.effekt.da || e.effekt.innen != 0 || len(e.effekt.bretter) != 0 {
		t.Error("Vorschau beim Zuschneiden")
	}
}

// K-8 (Kritik 88ed9135): Die Leinwand zeichnet Rahmen und Schatten der Effekte am richtigen Ort, das Schachbrett unter
// der Effektfläche, und schneidet Ansicht samt Objekten an der inneren Kontur ab (Gio headless).
func TestEditorZeichnetBildeffekte(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	// Ein deckend roter Kasten über die ganze Ansicht und darüber hinaus: In den runden Ecken darf er nicht stehen.
	if _, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(-5, -5), document.Pt(45, 35)),
		Fuellung: color.NRGBA{R: 255, A: 255}}); err != nil {
		t.Fatal(err)
	}
	for _, w := range []canvas.Bildeffekt{canvas.EffektRahmen, canvas.EffektEcken, canvas.EffektSchatten} {
		if _, ok := l.e.s.SchalteBildeffekt(w); !ok {
			t.Fatalf("%v nicht geschaltet", w)
		}
	}
	flaeche := image.Pt(240, 200)
	b := headlessBild(t, flaeche, func(gtx layout.Context) { l.e.leinwand(gtx) })
	am := func(x, y float64) color.RGBA {
		p := l.e.s.Abb.ZuFenster(document.Pt(x, y))
		return b.RGBAAt(int(math.Floor(p.X)), int(math.Floor(p.Y)))
	}
	nah := func(p color.RGBA, c color.NRGBA) bool {
		d := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
		return d(p.R, c.R) <= 8 && d(p.G, c.G) <= 8 && d(p.B, c.B) <= 8
	}
	// Rahmen links neben der Ansicht (Rahmen 4: −4 … 0).
	if p := am(-2, 15); !nah(p, document.StandardRahmenFarbe) {
		t.Errorf("Rahmen links: %v", p)
	}
	// Ansicht innen: der rote Kasten.
	if p := am(20, 15); !nah(p, color.NRGBA{R: 255}) {
		t.Errorf("Mitte: %v", p)
	}
	// Ecke der Ansicht außerhalb der inneren Rundung (Radius 8): kein Rot, dort liegt der Rahmen.
	if p := am(0.5, 0.5); p.R > 150 && p.G < 60 {
		t.Errorf("Kasten ragt in die runde Ecke: %v", p)
	}
	// Oben links in der Effektfläche, weit vom Schatten: Schachbrett, nicht der Grund des Editors.
	r := l.e.s.D.EffektRahmen()
	if p := am(float64(r.Min.X)+1.5, float64(r.Min.Y)+1.5); nah(p, farbeGrund) {
		t.Errorf("kein Schachbrett unter der Effektfläche: %v", p)
	}
}

// ADR-0060 Nachtrag 3 (F-1240): Über effektSofort rechnet eine Goroutine die Vorschau; bis dahin fehlt das Bild, das
// Bild kommt beim Abholen, und eine überholte Rechnung setzt ihr Bild nie.
func TestEffektVorschauImHintergrund(t *testing.T) {
	e := testEditor(t)
	alt, altRechnen := effektSofort, effektRechnen
	t.Cleanup(func() { effektSofort, effektRechnen = alt, altRechnen })
	effektSofort = 0
	type lauf struct {
		los    chan struct{}
		fertig chan struct{}
	}
	// Jede Rechnung wartet auf den Lauf ihrer Effekte (die Goroutinen starten in beliebiger Reihenfolge).
	var mu sync.Mutex
	laeufe := map[document.Bildeffekte]lauf{}
	effektRechnen = func(g image.Point, ef document.Bildeffekte) *image.NRGBA {
		mu.Lock()
		l := laeufe[ef]
		mu.Unlock()
		<-l.los
		defer close(l.fertig)
		return render.Effektrand(g, ef)
	}
	neuerLauf := func(nach aktion) lauf {
		l := lauf{los: make(chan struct{}), fertig: make(chan struct{})}
		mu.Lock()
		defer mu.Unlock()
		e.fuehreAus(layout.Context{}, nach, true)
		laeufe[e.s.D.Bildeffekte()] = l
		return l
	}
	warte := func(l lauf) {
		select {
		case <-l.fertig:
		case <-time.After(10 * time.Second):
			t.Fatal("Rechnung endet nicht")
		}
	}
	abholen := func() bool {
		frist := time.Now().Add(10 * time.Second)
		for time.Now().Before(frist) {
			if e.effektAbholen() {
				return true
			}
			time.Sleep(time.Millisecond)
		}
		return false
	}

	// Erste Rechnung: Rahmen. Solange sie läuft, keine Vorschau, aber Schachbrett und innerer Radius stehen.
	l1 := neuerLauf(aktBildRahmen)
	e.effektPruefen()
	if e.effekt.da || e.effekt.antwort == nil || len(e.effekt.bretter) != 1 {
		t.Fatalf("während der Rechnung: da %v, läuft %v, Bretter %d", e.effekt.da, e.effekt.antwort != nil,
			len(e.effekt.bretter))
	}
	if e.effektAbholen() {
		t.Fatal("abgeholt, bevor die Rechnung fertig ist")
	}
	// Überholt: Schatten dazu, bevor die erste fertig ist. Ihr Bild (ohne Schatten) darf nie erscheinen.
	l2 := neuerLauf(aktBildSchatten)
	e.effektPruefen()
	close(l1.los)
	warte(l1)
	if e.effektAbholen() || e.effekt.da {
		t.Fatal("Bild der überholten Rechnung übernommen")
	}
	close(l2.los)
	if !abholen() {
		t.Fatal("Bild der aktuellen Rechnung kommt nicht an")
	}
	soll := render.Effektrand(e.s.D.Groesse(), e.s.D.Bildeffekte())
	if !e.effekt.da || e.effekt.ort != soll.Rect.Min || e.effekt.bild.Size() != soll.Rect.Size() ||
		e.effekt.antwort != nil {
		t.Errorf("Vorschau da %v, Ort %v, Größe %v; soll %v", e.effekt.da, e.effekt.ort, e.effekt.bild.Size(), soll.Rect)
	}
	// Gleicher Schlüssel: keine neue Rechnung.
	e.effektPruefen()
	if e.effekt.antwort != nil {
		t.Error("neue Rechnung ohne Änderung")
	}
	// Eine Rechnung, während der Zuschneiden beginnt (keine Vorschau): Ihr Bild erscheint beim Zuschneiden nicht.
	l3 := neuerLauf(aktBildEcken)
	e.effektPruefen()
	e.s.SetzeWerkzeug(canvas.WerkzeugZuschneiden)
	e.effektPruefen()
	close(l3.los)
	warte(l3)
	e.effektAbholen() // gehalten für nach dem Zuschneiden (F-1268), aber nicht gezeigt
	if e.effekt.da {
		t.Error("Bild beim Zuschneiden gezeigt")
	}
}

// Die Schwelle effektSofort gilt für die ganze Effektfläche: knapp darunter im Bild, knapp darüber im Hintergrund
// (ADR-0060 Nachtrag 3, F-1240).
func TestEffektVorschauSchwelle(t *testing.T) {
	alt := effektSofort
	t.Cleanup(func() { effektSofort = alt })
	for _, f := range []struct {
		delta       int
		hintergrund bool
	}{{0, false}, {-1, true}} {
		e := testEditor(t)
		e.fuehreAus(layout.Context{}, aktBildRahmen, true)
		r := e.s.D.EffektRahmen()
		effektSofort = r.Dx()*r.Dy() + f.delta
		e.effektPruefen()
		if (e.effekt.antwort != nil) != f.hintergrund || e.effekt.da == f.hintergrund {
			t.Errorf("Schwelle %d bei Fläche %d: Hintergrund %v, da %v", effektSofort, r.Dx()*r.Dy(),
				e.effekt.antwort != nil, e.effekt.da)
		}
	}
}

// F-1253 (Kritik f4691c24 K-1): Schnelle Schlüsselwechsel stapeln keine Rechnungen — höchstens eine läuft, danach kommt
// nur der zuletzt aktuelle Schlüssel dran —, und das alte Bild bleibt stehen, bis das neue da ist.
func TestEffektVorschauStapeltNicht(t *testing.T) {
	e := testEditor(t)
	alt, altRechnen := effektSofort, effektRechnen
	t.Cleanup(func() { effektSofort, effektRechnen = alt, altRechnen })
	effektSofort = 0
	var mu sync.Mutex
	laufend, hoechst, gerechnet := 0, 0, []document.Bildeffekte{}
	los := make(chan struct{}, 100)
	effektRechnen = func(g image.Point, ef document.Bildeffekte) *image.NRGBA {
		mu.Lock()
		laufend++
		hoechst = max(hoechst, laufend)
		gerechnet = append(gerechnet, ef)
		mu.Unlock()
		<-los
		mu.Lock()
		laufend--
		mu.Unlock()
		return render.Effektrand(g, ef)
	}
	abholen := func() bool {
		frist := time.Now().Add(10 * time.Second)
		for time.Now().Before(frist) {
			if e.effektAbholen() {
				return true
			}
			time.Sleep(time.Millisecond)
		}
		return false
	}
	e.fuehreAus(layout.Context{}, aktBildRahmen, true)
	e.effektPruefen()
	los <- struct{}{}
	if !abholen() {
		t.Fatal("erstes Bild kommt nicht")
	}
	erstes := e.effekt.fuer
	// 20-mal Zuschneiden an und aus, dann der Schatten: keine neue Rechnung, solange eine läuft; das Bild bleibt.
	e.fuehreAus(layout.Context{}, aktBildEcken, true)
	e.effektPruefen()
	for range 20 {
		e.s.SetzeWerkzeug(canvas.WerkzeugZuschneiden)
		e.effektPruefen()
		e.s.SetzeWerkzeug(canvas.WerkzeugAuswahl)
		e.effektPruefen()
	}
	e.fuehreAus(layout.Context{}, aktBildSchatten, true)
	e.effektPruefen()
	if !e.effekt.da || e.effekt.fuer != erstes {
		t.Error("altes Bild nicht gehalten, während die neue Rechnung läuft")
	}
	for range 3 {
		los <- struct{}{}
	}
	frist := time.Now().Add(10 * time.Second)
	for e.effekt.fuer.effekte != e.s.D.Bildeffekte() && time.Now().Before(frist) {
		e.effektPruefen()
		time.Sleep(time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	if e.effekt.fuer.effekte != e.s.D.Bildeffekte() {
		t.Fatal("Bild des letzten Schlüssels kommt nicht")
	}
	// Gerechnet: Rahmen, Rahmen+Ecken (lief schon), dann nur der letzte Stand.
	if hoechst != 1 || len(gerechnet) != 3 || gerechnet[2] != e.s.D.Bildeffekte() {
		t.Errorf("zugleich höchstens %d, gerechnet %d: %+v", hoechst, len(gerechnet), gerechnet)
	}
}

// F-1255 (Kritik f4691c24 K-3): Das Ende einer Rechnung im Hintergrund weckt die Ereignisschleife, und nachEreignis holt
// ihr Bild ab — ohne Bild der Oberfläche dazwischen (F-231).
func TestEffektVorschauWecktUndHoltAb(t *testing.T) {
	e := testEditor(t)
	alt := effektSofort
	t.Cleanup(func() { effektSofort = alt })
	effektSofort = 0
	var geweckt atomic.Int32
	e.wecker = canvas.NeuerWecker(func() { geweckt.Add(1) }, 5*time.Millisecond, time.Second)
	t.Cleanup(e.wecker.Ende)
	sig := make(chan os.Signal)
	e.wache = canvas.NeueSignalwache(sig, func() {}, func(os.Signal, bool) {})
	t.Cleanup(e.wache.Ende)
	e.fuehreAus(layout.Context{}, aktBildRahmen, true)
	e.effektPruefen()
	frist := time.Now().Add(10 * time.Second)
	for geweckt.Load() == 0 && time.Now().Before(frist) {
		time.Sleep(time.Millisecond)
	}
	if geweckt.Load() == 0 {
		t.Fatal("Ende der Rechnung weckt nicht")
	}
	e.wecker.Quittieren()
	e.nachEreignis()
	if !e.effekt.da || e.effekt.antwort != nil {
		t.Errorf("nachEreignis holt nicht ab: da %v, läuft %v", e.effekt.da, e.effekt.antwort != nil)
	}
	if !e.wecker.Offen() {
		t.Error("nach dem Abholen kein neues Bild angefordert")
	}
}

// F-1253: Das alte Bild bleibt nur bei gleicher Größe der Ansicht stehen; bei anderer Größe säße es falsch.
func TestEffektVorschauAndereGroesse(t *testing.T) {
	e := testEditor(t)
	alt, altRechnen := effektSofort, effektRechnen
	t.Cleanup(func() { effektSofort, effektRechnen = alt, altRechnen })
	effektSofort = 0
	los := make(chan struct{}, 2)
	effektRechnen = func(g image.Point, ef document.Bildeffekte) *image.NRGBA {
		<-los
		return render.Effektrand(g, ef)
	}
	e.fuehreAus(layout.Context{}, aktBildRahmen, true)
	e.effektPruefen()
	los <- struct{}{}
	frist := time.Now().Add(10 * time.Second)
	for !e.effektAbholen() && time.Now().Before(frist) {
		time.Sleep(time.Millisecond)
	}
	if !e.effekt.da {
		t.Fatal("erstes Bild kommt nicht")
	}
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 50, 30)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeBildeffekte(e.s.D.Bildeffekte()); err != nil {
		t.Fatal(err)
	}
	e.s = canvas.NeueSitzung(d)
	e.effektPruefen()
	if e.effekt.da {
		t.Error("Bild der alten Größe gezeigt")
	}
	los <- struct{}{}
}

// V-1 bis V-3 (Verify 72db1250): Ein Schlüssel, dessen Bild schon da ist, wird nicht neu gerechnet — weder nach
// Zuschneiden an/aus noch wenn ein überholtes Bild eines anderen Schlüssels ankommt —, und ohne Rahmen und Schatten gibt
// die Vorschau ihr Bild frei.
func TestEffektVorschauRechnetNichtDoppelt(t *testing.T) {
	e := testEditor(t)
	alt, altRechnen := effektSofort, effektRechnen
	t.Cleanup(func() { effektSofort, effektRechnen = alt, altRechnen })
	effektSofort = 0
	var mu sync.Mutex
	gerechnet := 0
	los := make(chan struct{}, 10)
	effektRechnen = func(g image.Point, ef document.Bildeffekte) *image.NRGBA {
		mu.Lock()
		gerechnet++
		mu.Unlock()
		<-los
		return render.Effektrand(g, ef)
	}
	zahl := func() int { mu.Lock(); defer mu.Unlock(); return gerechnet }
	fertig := func() {
		t.Helper()
		frist := time.Now().Add(10 * time.Second)
		for (e.effekt.antwort != nil || !e.effekt.da) && time.Now().Before(frist) {
			e.effektPruefen()
			time.Sleep(time.Millisecond)
		}
		if e.effekt.antwort != nil {
			t.Fatal("Rechnung endet nicht")
		}
	}
	e.fuehreAus(layout.Context{}, aktBildRahmen, true) // K2
	e.effektPruefen()
	los <- struct{}{}
	fertig()
	k2 := e.effekt.fuer
	// Zuschneiden an und aus: das Bild von K2 gilt weiter, keine Rechnung.
	e.s.SetzeWerkzeug(canvas.WerkzeugZuschneiden)
	e.effektPruefen()
	e.s.SetzeWerkzeug(canvas.WerkzeugAuswahl)
	e.effektPruefen()
	if zahl() != 1 || !e.effekt.da || e.effekt.fuer != k2 || e.effekt.antwort != nil {
		t.Fatalf("nach Zuschneiden an/aus: gerechnet %d, da %v, läuft %v", zahl(), e.effekt.da, e.effekt.antwort != nil)
	}
	// K3 startet, zurück zu K2, das überholte Bild von K3 kommt: K2 wird nicht neu gerechnet.
	e.fuehreAus(layout.Context{}, aktBildSchatten, true)
	e.effektPruefen()
	e.fuehreAus(layout.Context{}, aktBildSchatten, true)
	e.effektPruefen()
	if !e.effekt.da || e.effekt.fuer != k2 {
		t.Fatal("zurück zu K2: Bild nicht sofort da")
	}
	los <- struct{}{}
	frist := time.Now().Add(10 * time.Second)
	for e.effekt.antwort != nil && time.Now().Before(frist) {
		e.effektAbholen()
		time.Sleep(time.Millisecond)
	}
	if zahl() != 2 || e.effekt.antwort != nil || e.effekt.fuer != k2 {
		t.Errorf("nach dem überholten Bild: gerechnet %d (soll 2), läuft %v", zahl(), e.effekt.antwort != nil)
	}
	// Ohne Effekte gibt die Vorschau ihr Bild frei.
	e.fuehreAus(layout.Context{}, aktBildRahmen, true)
	e.effektPruefen()
	if e.effekt.hat || e.effekt.da {
		t.Error("Bild ohne Effekte gehalten")
	}
}

// F-1268 (Verify 85018d14 V-1): Kommt die Rechnung während des Zuschneidens an, bleibt ihr Bild (nicht gezeigt) und gilt
// danach ohne neue Rechnung.
func TestEffektVorschauZuschneidenWaehrendRechnung(t *testing.T) {
	e := testEditor(t)
	alt, altRechnen := effektSofort, effektRechnen
	t.Cleanup(func() { effektSofort, effektRechnen = alt, altRechnen })
	effektSofort = 0
	var mu sync.Mutex
	gerechnet := 0
	los := make(chan struct{}, 4)
	effektRechnen = func(g image.Point, ef document.Bildeffekte) *image.NRGBA {
		mu.Lock()
		gerechnet++
		mu.Unlock()
		<-los
		return render.Effektrand(g, ef)
	}
	e.fuehreAus(layout.Context{}, aktBildRahmen, true)
	e.effektPruefen()
	e.s.SetzeWerkzeug(canvas.WerkzeugZuschneiden)
	e.effektPruefen()
	los <- struct{}{}
	frist := time.Now().Add(10 * time.Second)
	for e.effekt.antwort != nil && time.Now().Before(frist) {
		e.effektPruefen()
		time.Sleep(time.Millisecond)
	}
	if !e.effekt.hat || e.effekt.da {
		t.Fatalf("beim Zuschneiden: hat %v (soll true), da %v (soll false)", e.effekt.hat, e.effekt.da)
	}
	e.s.SetzeWerkzeug(canvas.WerkzeugAuswahl)
	e.effektPruefen()
	mu.Lock()
	defer mu.Unlock()
	if !e.effekt.da || e.effekt.antwort != nil || gerechnet != 1 {
		t.Errorf("nach dem Zuschneiden: da %v, läuft %v, gerechnet %d (soll 1)", e.effekt.da, e.effekt.antwort != nil, gerechnet)
	}
}
