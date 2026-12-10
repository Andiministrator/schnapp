// SPDX-License-Identifier: GPL-3.0-or-later

package capture

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// prueferAttrappe meldet feste Antworten; zaehlt die Aufrufe.
type prueferAttrappe struct {
	k, p       bool
	gl         map[string]bool
	kwinFrist  bool // kwin wartet auf das Ende der Frist und meldet dann nein
	unlesbar   bool // die Registry antwortet nicht (globale liefert nil)
	kwinRufe   int
	portalRufe int
}

func (a *prueferAttrappe) kwin(ctx context.Context) bool {
	a.kwinRufe++
	if a.kwinFrist {
		<-ctx.Done()
		return false
	}
	return a.k
}

func (a *prueferAttrappe) portal(context.Context) bool { a.portalRufe++; return a.p }
func (a *prueferAttrappe) globale() map[string]bool {
	if a.unlesbar {
		return nil
	}
	if a.gl == nil {
		return map[string]bool{}
	}
	return a.gl
}

// ohneWlroots nimmt wlroots für einen Test aus den gebauten Schichten (Weg „erkannt, nicht gebaut“, ADR-0078 Nachtrag 2).
func ohneWlroots(t *testing.T) {
	t.Helper()
	gebaut[SchichtWlroots] = false
	t.Cleanup(func() { gebaut[SchichtWlroots] = true })
}

func TestErkenneReihenfolge(t *testing.T) {
	alles := map[string]bool{globalExtKopie: true, globalExtQuelle: true, globalLayerShell: true}
	faelle := []struct {
		name        string
		a           prueferAttrappe
		wahl        Schicht
		schicht     Schicht
		fehler      error
		ebenen      bool
		nichtGebaut bool // wlroots als nicht gebaut
	}{
		{"kwin vor allem", prueferAttrappe{k: true, p: true, gl: alles}, SchichtAuto, SchichtKWin, nil, true, false},
		{"wlroots vor portal", prueferAttrappe{p: true, gl: alles}, SchichtAuto, SchichtWlroots, nil, true, false},
		// ADR-0078 Nachtrag 2: nicht gebautes wlroots hält auto nicht auf, wenn das Portal da ist (Kritik 10.12. Befund 1).
		{"wlroots nicht gebaut, portal gilt", prueferAttrappe{p: true, gl: alles}, SchichtAuto, SchichtPortal, nil, true, true},
		{"nur wlroots, nicht gebaut", prueferAttrappe{gl: alles}, SchichtAuto, SchichtWlroots, ErrSchichtNichtGebaut, true, true},
		{"nur wlroots", prueferAttrappe{gl: alles}, SchichtAuto, SchichtWlroots, nil, true, false},
		{"wlr-screencopy reicht", prueferAttrappe{gl: map[string]bool{globalWlrKopie: true}}, SchichtAuto, SchichtWlroots, nil, false, false},
		// ADR-0080 Punkt 1: ext ohne Quelle je Ausgang zählt nicht.
		{"ext ohne Ausgangsquelle", prueferAttrappe{p: true, gl: map[string]bool{globalExtKopie: true}}, SchichtAuto, SchichtPortal, nil, false, false},
		{"nur portal", prueferAttrappe{p: true}, SchichtAuto, SchichtPortal, nil, false, false},
		{"nichts", prueferAttrappe{}, SchichtAuto, "", ErrKeineSchicht, false, false},
		{"unbekannt gilt als auto", prueferAttrappe{k: true}, "xyz", SchichtKWin, nil, false, false},
		{"leer gilt als auto", prueferAttrappe{k: true}, "", SchichtKWin, nil, false, false},
		{"portal erzwungen trotz kwin", prueferAttrappe{k: true, p: true}, SchichtPortal, SchichtPortal, nil, false, false},
		{"wlroots erzwungen trotz kwin", prueferAttrappe{k: true, gl: alles}, SchichtWlroots, SchichtWlroots, nil, true, false},
		{"wlroots erzwungen, nicht gebaut", prueferAttrappe{k: true, gl: alles}, SchichtWlroots, SchichtWlroots, ErrSchichtNichtGebaut, true, true},
		{"kwin erzwungen, fehlt", prueferAttrappe{p: true}, SchichtKWin, SchichtKWin, ErrSchichtFehlt, false, false},
		{"wlroots erzwungen, fehlt", prueferAttrappe{k: true}, SchichtWlroots, SchichtWlroots, ErrSchichtFehlt, false, false},
		// Kritik Abschluss S18 K-3 b: unlesbare Registry ist „unbekannt“, nicht „kein layer-shell“.
		{"Registry unlesbar", prueferAttrappe{k: true, unlesbar: true}, SchichtAuto, SchichtKWin, nil, true, false},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			if f.nichtGebaut {
				ohneWlroots(t)
			}
			e, err := erkenne(context.Background(), f.wahl, &f.a)
			if f.fehler == nil && err != nil || f.fehler != nil && !errors.Is(err, f.fehler) {
				t.Fatalf("Fehler %v, erwartet %v", err, f.fehler)
			}
			if e.Schicht != f.schicht {
				t.Errorf("Schicht %q, erwartet %q", e.Schicht, f.schicht)
			}
			erzwungen := f.wahl == SchichtKWin || f.wahl == SchichtWlroots || f.wahl == SchichtPortal
			if e.Schicht != "" && e.Erzwungen != erzwungen {
				t.Errorf("Erzwungen %v, erwartet %v", e.Erzwungen, erzwungen)
			}
			if e.Kann.Ebenen != f.ebenen {
				t.Errorf("Ebenen %v, erwartet %v", e.Kann.Ebenen, f.ebenen)
			}
		})
	}
}

// Die Fähigkeiten folgen der Tabelle in ADR-0078 Punkt 5; die Scroll-Aufnahme hängt an Still (ADR-0073 Nachtrag 12).
func TestErkenneFaehigkeiten(t *testing.T) {
	e, err := erkenne(context.Background(), SchichtAuto, &prueferAttrappe{k: true})
	if err != nil {
		t.Fatal(err)
	}
	if want := (Faehigkeiten{Still: true, Fenster: true, Alle: true, Mauszeiger: true, Farbe: true}); e.Kann != want {
		t.Errorf("kwin: %+v, erwartet %+v", e.Kann, want)
	}
	e, _ = erkenne(context.Background(), SchichtAuto, &prueferAttrappe{p: true})
	// ADR-0079 Punkt 4: Fenster über den Dialog des Desktops, weder still noch Mauszeiger.
	if e.Kann != (Faehigkeiten{Fenster: true, Alle: true, Farbe: true}) {
		t.Errorf("portal: %+v", e.Kann)
	}
	e, _ = erkenne(context.Background(), SchichtAuto, &prueferAttrappe{gl: map[string]bool{globalWlrKopie: true}})
	if !e.Kann.Still || e.Kann.Fenster {
		t.Errorf("wlroots: %+v — still, ohne Fensterwahl", e.Kann)
	}
}

// Eine Prüfung, die nicht antwortet, gilt nach der Frist als „nicht da“; die nächste Schicht wird geprüft.
func TestErkenneFrist(t *testing.T) {
	alt := erkennFrist
	erkennFrist = 50 * time.Millisecond
	t.Cleanup(func() { erkennFrist = alt })
	a := &prueferAttrappe{kwinFrist: true, p: true}
	start := time.Now()
	e, err := erkenne(context.Background(), SchichtAuto, a)
	if d := time.Since(start); d < erkennFrist || d > erkennFrist+time.Second {
		t.Errorf("Dauer %v, erwartet etwa %v", d, erkennFrist)
	}
	if e.Schicht != SchichtPortal || err != nil {
		t.Errorf("Schicht %q, Fehler %v — erwartet portal", e.Schicht, err)
	}
}

// Die automatische Wahl prüft nur so weit wie nötig: Mit KWin wird das Portal nicht gefragt.
func TestErkenneNurBisZumTreffer(t *testing.T) {
	a := &prueferAttrappe{k: true, p: true}
	if _, err := erkenne(context.Background(), SchichtAuto, a); err != nil {
		t.Fatal(err)
	}
	if a.portalRufe != 0 {
		t.Errorf("Portal %d-mal gefragt, erwartet 0", a.portalRufe)
	}
}

func TestSchichtMeldungen(t *testing.T) {
	faelle := []struct {
		err     error
		enthält string
	}{
		{&schichtFehler{sentinel: ErrKeineSchicht}, "No supported way"},
		{&schichtFehler{sentinel: ErrSchichtFehlt, schicht: SchichtWlroots}, `"wlroots"`},
		{&schichtFehler{sentinel: ErrSchichtNichtGebaut, schicht: SchichtPortal}, `"portal"`},
		// Kritik Abschluss S18 K-2: erzwungen nennt die Einstellung und den Ausweg, nicht „needs KDE Plasma“.
		{&schichtFehler{sentinel: ErrSchichtNichtGebaut, schicht: SchichtPortal, erzwungen: true}, "[capture] backend"},
	}
	for _, f := range faelle {
		if !strings.Contains(f.err.Error(), f.enthält) {
			t.Errorf("%q enthält nicht %q", f.err.Error(), f.enthält)
		}
	}
}

// ADR-0073 Nachtrag 12: Die Scroll-Aufnahme braucht Still und Ebenen; die Begründung nennt, was fehlt.
func TestOhneScroll(t *testing.T) {
	faelle := []struct {
		e       Erkannt
		enthält string
	}{
		{Erkannt{Schicht: SchichtKWin, Kann: Faehigkeiten{Still: true, Ebenen: true}}, ""},
		{Erkannt{Schicht: SchichtPortal, Kann: Faehigkeiten{Ebenen: true}}, `"portal"`},
		{Erkannt{Schicht: SchichtPortal}, `"portal"`},
		{Erkannt{Schicht: SchichtWlroots, Kann: Faehigkeiten{Still: true}}, "layer-shell"},
	}
	for _, f := range faelle {
		g := f.e.OhneScroll()
		if f.enthält == "" && g != "" || f.enthält != "" && !strings.Contains(g, f.enthält) {
			t.Errorf("%+v: %q, erwartet mit %q", f.e, g, f.enthält)
		}
	}
	if g := (Erkannt{Schicht: SchichtKWin, Kann: Faehigkeiten{Fenster: true}}).OhneFenster(); g != "" {
		t.Errorf("kwin: %q", g)
	}
	if g := (Erkannt{Schicht: SchichtWlroots}).OhneFenster(); !strings.Contains(g, `"wlroots"`) {
		t.Errorf("wlroots: %q", g)
	}
}

// Eine erzwungene, nicht gebaute Schicht meldet die Einstellung (Kritik Abschluss S18 K-2).
func TestErzwungenNichtGebautNenntEinstellung(t *testing.T) {
	ohneWlroots(t)
	wlr := map[string]bool{globalWlrKopie: true}
	_, err := erkenne(context.Background(), SchichtWlroots, &prueferAttrappe{k: true, gl: wlr})
	if !errors.Is(err, ErrSchichtNichtGebaut) || !strings.Contains(err.Error(), "Set it to auto") {
		t.Errorf("erzwungen: %v", err)
	}
	_, err = erkenne(context.Background(), SchichtAuto, &prueferAttrappe{gl: wlr})
	if strings.Contains(err.Error(), "settings.ini") {
		t.Errorf("automatisch nennt die Einstellung: %v", err)
	}
}

// ADR-0078 Nachtrag 1 Punkt 5: Lief eine Prüfung vor der gewählten Schicht in ihre Frist, ist das Ergebnis unsicher;
// ohne Fristablauf ist es sicher.
func TestErkenneUnsicher(t *testing.T) {
	alt := erkennFrist
	erkennFrist = 30 * time.Millisecond
	t.Cleanup(func() { erkennFrist = alt })
	e, _ := erkenne(context.Background(), SchichtAuto, &prueferAttrappe{kwinFrist: true, p: true})
	if !e.Unsicher {
		t.Errorf("kwin lief in die Frist, Ergebnis %+v nicht unsicher", e)
	}
	e, _ = erkenne(context.Background(), SchichtAuto, &prueferAttrappe{p: true})
	if e.Unsicher {
		t.Errorf("ohne Fristablauf unsicher: %+v", e)
	}
	e, err := erkenne(context.Background(), SchichtAuto, &prueferAttrappe{kwinFrist: true})
	if !e.Unsicher || !errors.Is(err, ErrKeineSchicht) {
		t.Errorf("nichts gefunden nach Fristablauf: %+v, %v", e, err)
	}
	e, err = erkenne(context.Background(), SchichtKWin, &prueferAttrappe{kwinFrist: true})
	if !e.Unsicher || !errors.Is(err, ErrSchichtFehlt) {
		t.Errorf("erzwungen nach Fristablauf: %+v, %v", e, err)
	}
	// F-1677: Unlesbare Registry ist unbekannt, nicht „kein wlroots“; das Portal wird gewählt, aber unsicher.
	e, err = erkenne(context.Background(), SchichtAuto, &prueferAttrappe{unlesbar: true, p: true})
	if e.Schicht != SchichtPortal || !e.Unsicher || err != nil {
		t.Errorf("unlesbare Registry: %+v, %v", e, err)
	}
	// Abbruch von außen (Editor geschlossen) zählt wie ein Fristablauf.
	ctx, abbruch := context.WithCancel(context.Background())
	abbruch()
	e, _ = erkenne(ctx, SchichtAuto, &prueferAttrappe{kwinFrist: true, p: true})
	if !e.Unsicher {
		t.Errorf("abgebrochen, Ergebnis %+v nicht unsicher", e)
	}
}

// portalZeit misst die Frist, mit der die Prüfung portal gerufen wird.
type portalZeit struct {
	prueferAttrappe
	frist time.Duration
}

func (a *portalZeit) portal(ctx context.Context) bool {
	if d, ok := ctx.Deadline(); ok {
		a.frist = time.Until(d)
	}
	return true
}

// ADR-0078 Nachtrag 1 Punkt 8: Die Prüfung portal bekommt die längere Frist (Aktivierung), kwin die kurze.
func TestPortalFrist(t *testing.T) {
	a := &portalZeit{}
	if _, err := erkenne(context.Background(), SchichtAuto, a); err != nil {
		t.Fatal(err)
	}
	if a.frist <= ErkennFrist || a.frist > PortalFrist {
		t.Errorf("Frist der Portal-Prüfung %v, erwartet über %v bis %v", a.frist, ErkennFrist, PortalFrist)
	}
}

// ADR-0078 Nachtrag 1 Punkt 3: eine Werteliste; gebaut sind kwin und portal (ADR-0079), wlroots folgt mit #461.
func TestWerteliste(t *testing.T) {
	for _, w := range []string{"auto", "kwin", "wlroots", "portal"} {
		if s, ok := GueltigeSchicht(w); !ok || string(s) != w {
			t.Errorf("%q: %q %v", w, s, ok)
		}
	}
	for _, w := range []string{"", "KWin", "x11", "gnome"} {
		if _, ok := GueltigeSchicht(w); ok {
			t.Errorf("%q gilt als gültig", w)
		}
	}
	for _, s := range Schichten {
		if Gebaut(s) != (s != SchichtAuto) {
			t.Errorf("Gebaut(%q) = %v", s, Gebaut(s))
		}
	}
}

// ADR-0078 Nachtrag 1 Punkt 2: Oeffne öffnet nur, was gebaut ist; die übrigen melden ErrSchichtNichtGebaut mit dem
// Namen der Schicht, erzwungen mit der Einstellung.
func TestOeffne(t *testing.T) {
	ohneWlroots(t)
	for _, s := range []Schicht{SchichtWlroots} {
		q, err := Oeffne(Erkannt{Schicht: s})
		if q != nil || !errors.Is(err, ErrSchichtNichtGebaut) || !strings.Contains(err.Error(), string(s)) {
			t.Errorf("%s: %v, %v", s, q, err)
		}
	}
	if _, err := Oeffne(Erkannt{Schicht: SchichtWlroots, Erzwungen: true}); err == nil || !strings.Contains(err.Error(), "[capture] backend") {
		t.Errorf("erzwungen: %v", err)
	}
	// kwin (und der Nullwert) gehen über die Naht verbindeTransport.
	alt := verbindeTransport
	t.Cleanup(func() { verbindeTransport = alt })
	gerufen := 0
	verbindeTransport = func(context.Context) (transport, error) { gerufen++; return nil, errors.New("kein Bus") }
	for _, s := range []Schicht{"", SchichtKWin} {
		if _, err := Oeffne(Erkannt{Schicht: s}); err == nil || errors.Is(err, ErrSchichtNichtGebaut) {
			t.Errorf("%q: %v", s, err)
		}
	}
	if gerufen != 2 {
		t.Errorf("Naht %d-mal gerufen, erwartet 2", gerufen)
	}
}

// ADR-0078 Nachtrag 1 Punkt 4: „alle Monitore“ hängt an der Fähigkeit Alle.
func TestOhneAlle(t *testing.T) {
	if g := (Erkannt{Schicht: SchichtKWin, Kann: Faehigkeiten{Alle: true}}).OhneAlle(); g != "" {
		t.Errorf("mit Alle: %q", g)
	}
	if g := (Erkannt{Schicht: SchichtWlroots}).OhneAlle(); !strings.Contains(g, `"wlroots"`) {
		t.Errorf("ohne Alle: %q", g)
	}
}
