// SPDX-License-Identifier: GPL-3.0-or-later

package main

// F-1622 (Kritik K-B8, Verify #520 V-5): was scrolle an den Lauf weitergibt (Zeigerband, Takt), Monitorwechsel,
// Schließen auf Fehlerpfaden, das Token der Portal-Sitzung und --scroll mit --output, --json und --delay.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/capture"
	sichtbar "github.com/Andiministrator/schnapp/internal/countdown"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/portal"
	"github.com/Andiministrator/schnapp/internal/scroll"
	"github.com/Andiministrator/schnapp/internal/selection"
	"github.com/Andiministrator/schnapp/internal/settings"
	"github.com/Andiministrator/schnapp/internal/ui"
)

// grossQuelle ist ein hoher grauer Monitor (200×1000, Skala 2): groß genug, dass das Zeigerband nicht an ein Achtel
// der Bereichshöhe stößt, und der Bereich beginnt nicht bei 0 (relativ gegen absolut unterscheidbar).
type grossQuelle struct{ scrollWelt }

func (g *grossQuelle) Bildschirm(_ context.Context, name string, _ capture.Optionen) (*capture.Bild, error) {
	m := image.NewNRGBA(image.Rect(0, 0, 200, 1000))
	for i := range m.Pix {
		m.Pix[i] = 120
	}
	return &capture.Bild{Pixel: m, Skala: 2, Bildschirm: name}, nil
}

// laufAufzeichnung ersetzt scrollLaufe und scrollLaufeSelbst: hält den Takt fest und endet sofort mit dem ersten Bild.
type laufAufzeichnung struct {
	takte  []scroll.Takt
	selbst []bool
}

func (a *laufAufzeichnung) ein(t *testing.T) {
	t.Helper()
	alt, altSelbst := scrollLaufe, scrollLaufeSelbst
	t.Cleanup(func() { scrollLaufe, scrollLaufeSelbst = alt, altSelbst })
	fertig := func(erstes image.Image) scroll.Ergebnis {
		b := image.NewRGBA(erstes.Bounds().Sub(erstes.Bounds().Min))
		return scroll.Ergebnis{Bild: b, Ende: scroll.Seitenende}
	}
	scrollLaufe = func(_ context.Context, erstes image.Image, _ scroll.Aufnehmer, _ scroll.Roller, _ scroll.Anzeige, tk scroll.Takt) scroll.Ergebnis {
		a.takte, a.selbst = append(a.takte, tk), append(a.selbst, false)
		return fertig(erstes)
	}
	scrollLaufeSelbst = func(_ context.Context, erstes image.Image, _ scroll.Aufnehmer, _ scroll.Anzeige, tk scroll.Takt) scroll.Ergebnis {
		a.takte, a.selbst = append(a.takte, tk), append(a.selbst, true)
		return fertig(erstes)
	}
}

// Verify #520 V-5 (Mutanten VM9 bis VM12): Das Zeigerband geht relativ zum Bereich und in physischen Pixeln an den
// Lauf, nur wenn der Zeiger bekannt ist, die Bewegung gelang und Schnapp rollt.
func TestScrollZeigerbandWeitergabe(t *testing.T) {
	i18n.Setze(nil)
	bereich := image.Rect(0, 100, 200, 900) // Höhe 800: ein Achtel 100, mehr als 40 logische Pixel bei Skala 2
	for _, f := range []struct {
		name       string
		bekannt    bool
		bewegeErr  error
		rollErr    error
		von, bis   int
		bewegt     int
		selbstLauf bool
	}{
		// Mitte (100, 500), relativ zum Bereich Zeile 400, 40 logische Pixel bei Skala 2 = 80.
		{name: "bekannt", bekannt: true, von: 320, bis: 480, bewegt: 1},
		{name: "Bewegung gescheitert", bekannt: true, bewegeErr: errors.New("weg"), bewegt: 1},
		{name: "Zeiger unbekannt", bekannt: false},
		{name: "Nutzer rollt selbst", bekannt: true, rollErr: portal.ErrKeinPortal, selbstLauf: true},
	} {
		l := neuerScrollLauf(t)
		q := &grossQuelle{}
		l.an.quelle = func(capture.Erkannt) (capture.Quelle, error) { return q, nil }
		l.an.monitore = func() ([]ui.Monitor, error) { return []ui.Monitor{{Name: "S", Breite: 200, Hoehe: 1000}}, nil }
		l.erg = ui.OverlayErgebnis{Bereich: bereich, Zeiger: image.Pt(199, 899), ZeigerBekannt: f.bekannt}
		l.w.bewegeErr, l.rollErr = f.bewegeErr, f.rollErr
		var a laufAufzeichnung
		a.ein(t)
		code, _, fehler := l.fuehre()
		if code != exitOK || len(a.takte) != 1 {
			t.Fatalf("%s: Code %d, fehler %q, %d Läufe", f.name, code, fehler, len(a.takte))
		}
		if tk := a.takte[0]; tk.ZeigerVon != f.von || tk.ZeigerBis != f.bis {
			t.Errorf("%s: Zeigerband [%d, %d), erwartet [%d, %d)", f.name, tk.ZeigerVon, tk.ZeigerBis, f.von, f.bis)
		}
		if len(l.w.bewegt) != f.bewegt || a.selbst[0] != f.selbstLauf {
			t.Errorf("%s: Zeiger %v bewegt, selbst %v", f.name, l.w.bewegt, a.selbst[0])
		}
		if f.bewegt == 1 && l.w.bewegt[0] != [2]float64{-49.5, -199.5} {
			t.Errorf("%s: Zeigerbewegung %v", f.name, l.w.bewegt[0])
		}
		// Der übrige Takt bleibt der eingestellte.
		if soll := scrollTakt(); a.takte[0].Grenzen != soll.Grenzen || a.takte[0].Hoechstens != soll.Hoechstens {
			t.Errorf("%s: Takt verändert: %+v", f.name, a.takte[0])
		}
	}
}

// errMonitorGeaendert: Ändert sich der Monitor vor dem ersten Bild, endet der Lauf übersetzt und ohne Ablage, Sitzung
// und Plakette zu; mitten im Lauf bleibt das Bisherige mit dem Hinweis „vorzeitig beendet“.
func TestScrollMonitorGeaendert(t *testing.T) {
	i18n.Setze(nil)
	l := neuerScrollLauf(t)
	l.w.skalaAb = 2 // die erste Aufnahme ist die des Overlays
	code, aus, fehler := l.fuehre()
	if code != exitFehler || aus != "" || fehler != "The monitor changed before the scrolling capture began. Nothing was captured.\n" {
		t.Fatalf("vorher: Code %d, aus %q, fehler %q", code, aus, fehler)
	}
	if len(l.abgelegt) != 0 || l.klaenge != 0 || !l.w.zu || !l.w.plaketteZu {
		t.Errorf("vorher: %d abgelegt, %d Töne, Sitzung zu %v, Plakette zu %v", len(l.abgelegt), l.klaenge, l.w.zu, l.w.plaketteZu)
	}

	l = neuerScrollLauf(t)
	l.w.skalaAb = 5
	code, _, fehler = l.fuehre()
	if code != exitOK || fehler != "Scrolling capture stopped early. The result so far was kept.\n" || len(l.abgelegt) != 1 {
		t.Fatalf("mittendrin: Code %d, fehler %q, %d abgelegt", code, fehler, len(l.abgelegt))
	}
	if h := l.abgelegt[0].Original().Bounds().Dy(); h <= sBereich.Dy() || h >= sSeite {
		t.Errorf("mittendrin: Höhe %d, erwartet zwischen %d und %d", h, sBereich.Dy(), sSeite)
	}
	if !l.w.zu || !l.w.plaketteZu || l.klaenge != 1 {
		t.Errorf("mittendrin: Sitzung zu %v, Plakette zu %v, %d Töne", l.w.zu, l.w.plaketteZu, l.klaenge)
	}
}

// Fehlerpfade schließen, was offen ist: Scheitert die erste Aufnahme, sind Sitzung und Plakette zu; scheitert der
// Start der Fernsteuerung mit einem unbekannten Fehler, gibt es keine Bereichswahl, keine Plakette und keine Aufnahme.
func TestScrollFehlerpfadeSchliessen(t *testing.T) {
	i18n.Setze(nil)
	l := neuerScrollLauf(t)
	l.w.fehlerAb = 2
	code, _, fehler := l.fuehre()
	if code != exitFehler || !strings.Contains(fehler, "Aufnahme gescheitert") || len(l.abgelegt) != 0 {
		t.Fatalf("erste Aufnahme: Code %d, fehler %q, %d abgelegt", code, fehler, len(l.abgelegt))
	}
	if !l.w.zu || !l.w.plaketteZu || l.klaenge != 0 {
		t.Errorf("erste Aufnahme: Sitzung zu %v, Plakette zu %v, %d Töne", l.w.zu, l.w.plaketteZu, l.klaenge)
	}

	l = neuerScrollLauf(t)
	l.rollErr = errors.New("D-Bus weg")
	code, _, fehler = l.fuehre()
	// Der Start kommt vor der Bereichswahl (F-1619): kein Overlay, keine Aufnahme.
	if code != exitFehler || fehler != "Could not start scrolling.\n" || len(l.abgelegt) != 0 || len(l.w.plakette) != 0 ||
		l.w.aufnahmen != 0 {
		t.Errorf("Start gescheitert: Code %d, fehler %q, %d abgelegt, %d Plaketten, %d Aufnahmen", code, fehler,
			len(l.abgelegt), len(l.w.plakette), l.w.aufnahmen)
	}
}

// fernAttrappe ist ein fernStarter, der festhält, welches Token er bekam und was in der Datei stand, als er startete.
type fernAttrappe struct {
	pfad      string
	bekam     []string
	inDatei   []string
	neu       string
	err       error
	roller    scrollRoller
	verbunden int
}

func (f *fernAttrappe) Starte(_ context.Context, token string) (scrollRoller, string, error) {
	f.bekam = append(f.bekam, token)
	f.inDatei = append(f.inDatei, portal.LiesFernToken(f.pfad))
	if f.err != nil {
		return nil, "", f.err
	}
	return f.roller, f.neu, nil
}

// ADR-0073 Nachtrag 1 Punkt 9: Das Token gilt einmal. Es geht an den Start, ist vor dem Start schon aus der Datei
// geleert und wird danach durch das neue ersetzt; ohne Verbindung bleibt es liegen; ohne Token-Pfad startet die
// Sitzung ohne Token.
func TestRollenMitToken(t *testing.T) {
	pfad := filepath.Join(t.TempDir(), "state", "schnapp", "remote-desktop-token")
	schreib := func(tk string) {
		t.Helper()
		if err := portal.SchreibeFernToken(pfad, tk); err != nil {
			t.Fatal(err)
		}
	}
	lauf := func(f *fernAttrappe, verbindeErr error, pfadErr error) (scrollRoller, error) {
		f.pfad = pfad
		return rollenMitToken(context.Background(), io.Discard, func() (fernStarter, error) {
			f.verbunden++
			if verbindeErr != nil {
				return nil, verbindeErr
			}
			return f, nil
		}, func() (string, error) { return pfad, pfadErr })
	}
	w := neueScrollWelt()

	// Gelungen: altes Token an den Start, Datei dabei leer, danach das neue.
	schreib("alt")
	f := &fernAttrappe{neu: "neu", roller: w}
	if r, err := lauf(f, nil, nil); err != nil || r != scrollRoller(w) {
		t.Fatalf("gelungen: %v, %v", r, err)
	}
	if f.bekam[0] != "alt" || f.inDatei[0] != "" || portal.LiesFernToken(pfad) != "neu" {
		t.Errorf("gelungen: bekam %q, in der Datei beim Start %q, danach %q", f.bekam, f.inDatei, portal.LiesFernToken(pfad))
	}

	// Start gescheitert (abgelehnt): Fehler durchgereicht, das verbrauchte Token kommt nicht zurück.
	schreib("alt")
	f = &fernAttrappe{err: portal.ErrAbgebrochen}
	if r, err := lauf(f, nil, nil); !errors.Is(err, portal.ErrAbgebrochen) || r != nil {
		t.Fatalf("abgelehnt: %v, %v", r, err)
	}
	if f.bekam[0] != "alt" || portal.LiesFernToken(pfad) != "" {
		t.Errorf("abgelehnt: bekam %q, danach %q", f.bekam, portal.LiesFernToken(pfad))
	}

	// Gelungen ohne neues Token: die Datei bleibt leer.
	schreib("alt")
	f = &fernAttrappe{roller: w}
	if _, err := lauf(f, nil, nil); err != nil || portal.LiesFernToken(pfad) != "" {
		t.Errorf("ohne neues Token: %v, danach %q", err, portal.LiesFernToken(pfad))
	}

	// Ohne Portal: das Token bleibt liegen, gestartet wird nichts.
	schreib("alt")
	f = &fernAttrappe{}
	if _, err := lauf(f, portal.ErrKeinPortal, nil); !errors.Is(err, portal.ErrKeinPortal) || len(f.bekam) != 0 ||
		portal.LiesFernToken(pfad) != "alt" {
		t.Errorf("ohne Portal: %v, %d Starts, Token %q", err, len(f.bekam), portal.LiesFernToken(pfad))
	}

	// Ohne Token-Pfad: Start ohne Token, die Datei bleibt unberührt.
	f = &fernAttrappe{neu: "neu", roller: w}
	if _, err := lauf(f, nil, errors.New("kein HOME")); err != nil || f.bekam[0] != "" || portal.LiesFernToken(pfad) != "alt" {
		t.Errorf("ohne Pfad: %v, bekam %q, Token %q", err, f.bekam, portal.LiesFernToken(pfad))
	}

	// Ohne gespeichertes Token: Start mit leerem Token, danach das neue.
	leer := filepath.Join(t.TempDir(), "token")
	f = &fernAttrappe{neu: "erstes", roller: w, pfad: leer}
	r, err := rollenMitToken(context.Background(), io.Discard, func() (fernStarter, error) { return f, nil },
		func() (string, error) { return leer, nil })
	if err != nil || r == nil || f.bekam[0] != "" || portal.LiesFernToken(leer) != "erstes" {
		t.Errorf("erstes Mal: %v, bekam %q, danach %q", err, f.bekam, portal.LiesFernToken(leer))
	}
}

// --scroll verträgt sich mit --output, --json und --delay (Argumente und Plan): kein Editor, kein Klang bei --output.
func TestAuswertenScroll(t *testing.T) {
	i18n.Setze(nil)
	a, err := Auswerten([]string{"--scroll", "--output=lang.png", "--json", "--delay=3"})
	soll := Aufruf{Modus: ModusScroll, Ausgabe: "lang.png", JSON: true, Verzoegerung: 3, VerzoegerungGesetzt: true}
	if err != nil || a != soll {
		t.Fatalf("%+v, %v; Soll %+v", a, err, soll)
	}
	e := settings.Voreinstellungen()
	e.Klang = true
	p := plane(a, e)
	if p.Modus != ModusScroll || p.Editor || p.Klang || p.Ausgabe != "lang.png" || !p.JSON || p.Verzoegerung != 3 {
		t.Errorf("Plan %+v", p)
	}
}

// --scroll --output=DATEI --json: die ganze Seite in die Datei, eine Zeile JSON mit ihrer Größe, nichts in der
// Bibliothek, kein Auslöseton.
func TestScrollAusgabeJSON(t *testing.T) {
	i18n.Setze(nil)
	l := neuerScrollLauf(t)
	ziel := filepath.Join(t.TempDir(), "lang.png")
	var aus, fehler bytes.Buffer
	code := l.an.Ausfuehren(Auftrag{Modus: ModusScroll, Ausgabe: ziel, JSON: true, Klang: true}, &aus, &fehler)
	var e ergebnis
	if code != exitOK || fehler.Len() != 0 || json.Unmarshal(aus.Bytes(), &e) != nil ||
		e != (ergebnis{Path: ziel, Width: sBereich.Dx(), Height: sSeite}) {
		t.Fatalf("Code %d, aus %q, fehler %q", code, aus.String(), fehler.String())
	}
	if len(l.abgelegt) != 0 || l.klaenge != 0 {
		t.Errorf("%d abgelegt, %d Töne", len(l.abgelegt), l.klaenge)
	}
	b, err := os.ReadFile(ziel)
	if err != nil {
		t.Fatal(err)
	}
	p, err := png.Decode(bytes.NewReader(b))
	if err != nil || p.Bounds().Size() != image.Pt(sBereich.Dx(), sSeite) {
		t.Fatalf("PNG %v, %v", p.Bounds(), err)
	}
}

// --scroll --delay: erst wählen, dann der Countdown über dem Bereich, dann rollen; abgebrochen wird nichts abgelegt.
func TestScrollVerzoegerung(t *testing.T) {
	i18n.Setze(nil)
	for _, abbruch := range []bool{false, true} {
		l := neuerScrollLauf(t)
		l.verzoegert = true
		var ziele []sichtbar.Ziel
		var folge []string
		l.an.warteZiel = func(sek int, z sichtbar.Ziel, _ io.Writer) (bool, func()) {
			ziele = append(ziele, z)
			folge = append(folge, "countdown")
			return abbruch, func() { folge = append(folge, "countdown weg") }
		}
		plakette := l.an.plakette
		l.an.plakette = func(z sichtbar.Ziel, selbst bool) (scrollAnzeige, error) {
			folge = append(folge, "plakette")
			return plakette(z, selbst)
		}
		var aus, fehler bytes.Buffer
		code := l.an.Ausfuehren(Auftrag{Modus: ModusScroll, Verzoegerung: 3, Klang: true}, &aus, &fehler)
		if len(ziele) != 1 || ziele[0] != (sichtbar.Ziel{Monitor: "S", Bereich: sBereich}) {
			t.Errorf("abbruch %v: Countdown über %v", abbruch, ziele)
		}
		if abbruch {
			if code != exitAbgebrochen || len(l.abgelegt) != 0 || len(l.w.bewegt) != 0 || l.klaenge != 0 {
				t.Errorf("abgebrochen: Code %d, %d abgelegt, Zeiger %v, %d Töne", code, len(l.abgelegt), l.w.bewegt, l.klaenge)
			}
			continue
		}
		if code != exitOK || len(l.abgelegt) != 1 || l.abgelegt[0].Original().Bounds().Dy() != sSeite || l.klaenge != 1 {
			t.Fatalf("Code %d, fehler %q, %d abgelegt, %d Töne", code, fehler.String(), len(l.abgelegt), l.klaenge)
		}
		if got := strings.Join(folge, ","); !strings.HasPrefix(got, "countdown,plakette") {
			t.Errorf("Folge %q: Plakette nicht nach dem Countdown", got)
		}
		// F-1619: Nach dem Countdown gilt der Loslass-Punkt nicht mehr als Ort des Zeigers: nicht bewegen.
		if len(l.w.bewegt) != 0 {
			t.Errorf("Zeiger nach dem Countdown bewegt: %v", l.w.bewegt)
		}
	}
}

// F-1619: Die Fernsteuerung startet vor der Bereichswahl (der Freigabedialog kommt zuerst, der Zeiger steht beim
// Loslassen dort, von wo Bewege rechnet); Esc in der Bereichswahl schließt die Sitzung.
func TestScrollSitzungVorDerBereichswahl(t *testing.T) {
	i18n.Setze(nil)
	l := neuerScrollLauf(t)
	var folge []string
	rollen, overlay := l.an.rollen, l.an.overlay
	l.an.rollen = func(ctx context.Context, w io.Writer) (scrollRoller, error) {
		folge = append(folge, "rollen")
		return rollen(ctx, w)
	}
	warteNachDialog = func() { folge = append(folge, "warten") }
	l.an.overlay = func(b []ui.MonitorBild, m selection.Modus, bei func(ui.OverlayErgebnis)) (ui.OverlayErgebnis, error) {
		folge = append(folge, "overlay")
		return overlay(b, m, bei)
	}
	if code, _, fehler := l.fuehre(); code != exitOK || strings.Join(folge, ",") != "rollen,warten,overlay" {
		t.Fatalf("Code %d, fehler %q, Folge %v", code, fehler, folge)
	}

	l = neuerScrollLauf(t)
	l.an.overlay = func([]ui.MonitorBild, selection.Modus, func(ui.OverlayErgebnis)) (ui.OverlayErgebnis, error) {
		return ui.OverlayErgebnis{}, ui.ErrAbgebrochen
	}
	if code, _, _ := l.fuehre(); code != exitAbgebrochen || !l.w.zu || l.w.zuZahl != 1 || len(l.abgelegt) != 0 {
		t.Errorf("Esc: Code %d, Sitzung zu %v (%d-mal), %d abgelegt", code, l.w.zu, l.w.zuZahl, len(l.abgelegt))
	}

	// Kritik A-2: Auch nach einer Ablehnung blendet der Dialog aus — gewartet wird; ohne Portal (kein Dialog) nicht.
	for _, f := range []struct {
		err    error
		warten int
	}{{portal.ErrAbgebrochen, 1}, {portal.ErrKeinZeiger, 1}, {portal.ErrKeinPortal, 0}} {
		l = neuerScrollLauf(t)
		l.rollErr = f.err
		l.w.nutzer = 30
		if l.fuehre(); l.gewartet != f.warten {
			t.Errorf("%v: %d-mal gewartet, Soll %d", f.err, l.gewartet, f.warten)
		}
	}
}

// ADR-0046 Nachtrag 5, Kritik 08.12. K-1: Aus dem Editor (Datei → „Scrolling capture“) wartet die Scroll-Aufnahme erst
// die Pause nach dem Minimieren ab, dann holt sie den Weg zum Rollen (Freigabedialog), dann das Overlay — sonst stünde
// das halb ausgeblendete Editorfenster im ersten Bild oder unter dem Dialog.
func TestScrollPauseVorDemRollen(t *testing.T) {
	i18n.Setze(nil)
	l := neuerScrollLauf(t)
	var folge []string
	rollen, overlay := l.an.rollen, l.an.overlay
	l.an.nachMinimieren = func() { folge = append(folge, "pause") }
	l.an.rollen = func(ctx context.Context, w io.Writer) (scrollRoller, error) {
		folge = append(folge, "rollen")
		return rollen(ctx, w)
	}
	warteNachDialog = func() { folge = append(folge, "warten") }
	l.an.overlay = func(b []ui.MonitorBild, m selection.Modus, bei func(ui.OverlayErgebnis)) (ui.OverlayErgebnis, error) {
		folge = append(folge, "overlay")
		return overlay(b, m, bei)
	}
	if code, _, fehler := l.fuehre(); code != exitOK || strings.Join(folge, ",") != "pause,rollen,warten,overlay" {
		t.Fatalf("Code %d, fehler %q, Folge %v", code, fehler, folge)
	}
}

// F-1619: Rollt nichts (der Zeiger stand nicht über dem Inhalt, oder die Seite ist zu Ende), sagt Schnapp es; das eine
// Bild wird abgelegt. (Rollt der Nutzer selbst, endet LaufeSelbst nie mit Seitenende; dort gilt Nachtrag 6 Punkt 5.)
func TestScrollHinweisNichtsGerollt(t *testing.T) {
	i18n.Setze(nil)
	l := neuerScrollLauf(t)
	alt := sProRasteTest
	sProRasteTest = 0
	defer func() { sProRasteTest = alt }()
	code, _, fehler := l.fuehre()
	if want := "The content did not scroll, so only one image was captured. Is the area over a scrollable page?\n"; code != exitOK ||
		fehler != want || len(l.abgelegt) != 1 || l.abgelegt[0].Original().Bounds().Dy() != sBereich.Dy() {
		t.Errorf("Code %d, fehler %q, %d abgelegt", code, fehler, len(l.abgelegt))
	}
}
