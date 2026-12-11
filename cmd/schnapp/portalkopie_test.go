// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/capture"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/notify"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// kopienQuelle ist eine Quelle, die wie capture.Portal Kopien im Bilderordner hinterlässt.
type kopienQuelle struct {
	*quelleAttrappe
	ks []capture.Kopie
}

func (q *kopienQuelle) Kopien() []capture.Kopie { return q.ks }

var testKopien = []capture.Kopie{{Pfad: "/bilder/Screenshot_1.png", Inode: 7}, {Pfad: "/bilder/Screenshot_2.png", Inode: 8}}

// anbieterAttrappe zeichnet auf, was mit den Kopien geschah.
type anbieterAttrappe struct {
	geloescht  []string
	ablagen    []string
	uebergeben []kopieUebergabe
	schritte   *[]string // nimmt „zurueck:KENNUNG“ auf, wenn der Server die Frage über den Helfer zurücknimmt
	helferTot  bool      // zurueck meldet: Helfer endete nicht auf das Signal
	loeschErr  error
	helferErr  error
	ablageErr  error
}

func (a *anbieterAttrappe) anbieter() kopieAnbieter {
	return kopieAnbieter{
		ablage: func() (string, error) { return "/bilder/schnapp", a.ablageErr },
		loesche: func(k capture.Kopie, ablage string) error {
			a.ablagen = append(a.ablagen, ablage)
			if a.loeschErr != nil {
				return a.loeschErr
			}
			a.geloescht = append(a.geloescht, k.Pfad)
			return nil
		},
		starteHelfer: func(u kopieUebergabe) (helferLauf, error) {
			a.uebergeben = append(a.uebergeben, u)
			id := uint32(100 + len(a.uebergeben)) // eigene Kennungen, nicht die der Hinweise (1, 2 …)
			return helferLauf{id: id, zurueck: func(context.Context) bool {
				if a.schritte != nil {
					*a.schritte = append(*a.schritte, fmt.Sprintf("zurueck:%d", id))
				}
				return !a.helferTot
			}}, a.helferErr
		},
	}
}

// ADR-0079 Nachtrag 1 Punkte 2 bis 4: ask startet den Helfer mit Kopien und Ablage, delete löscht, keep tut nichts;
// scheitert etwas, steht der Pfad auf stderr und die Kopie bleibt.
func TestKopieAnbieten(t *testing.T) {
	i18n.Setze(nil)
	faelle := []struct {
		name      string
		wahl      settings.Kopiewahl
		einstell  func(a *anbieterAttrappe)
		aus       kopieAusgang
		helfer    int
		geloescht int
		pfade     bool // Pfade auf stderr
	}{
		{"ask", settings.KopieFragen, nil, kopieGefragt, 1, 0, false},
		{"leer gilt als ask", "", nil, kopieGefragt, 1, 0, false},
		{"ask ohne Dienst", settings.KopieFragen, func(a *anbieterAttrappe) { a.helferErr = errors.New("kein Dienst") }, kopieNichtGefragt, 1, 0, true},
		{"ask ohne Ablage", settings.KopieFragen, func(a *anbieterAttrappe) { a.ablageErr = errors.New("kein HOME") }, kopieNichtGefragt, 0, 0, true},
		{"delete", settings.KopieLoeschen, nil, kopieGeloescht, 0, 2, false},
		{"delete scheitert", settings.KopieLoeschen, func(a *anbieterAttrappe) { a.loeschErr = capture.ErrKopieGeaendert }, kopieNichtGeloescht, 0, 0, true},
		{"delete ohne Ablage", settings.KopieLoeschen, func(a *anbieterAttrappe) { a.ablageErr = errors.New("kein HOME") }, kopieNichtGeloescht, 0, 0, true},
		{"keep", settings.KopieBehalten, nil, kopieBehalten, 0, 0, false},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			a := &anbieterAttrappe{}
			if f.einstell != nil {
				f.einstell(a)
			}
			var fehler bytes.Buffer
			if aus := a.anbieter().biete(testKopien, f.wahl, &fehler); aus != f.aus {
				t.Errorf("Ausgang %d, erwartet %d", aus, f.aus)
			}
			if len(a.uebergeben) != f.helfer || len(a.geloescht) != f.geloescht {
				t.Errorf("Helfer %d-mal, gelöscht %v", len(a.uebergeben), a.geloescht)
			}
			if f.helfer > 0 && (a.uebergeben[0].Ablage != "/bilder/schnapp" || len(a.uebergeben[0].Kopien) != 2) {
				t.Errorf("Übergabe %+v", a.uebergeben[0])
			}
			for _, ab := range a.ablagen {
				if ab != "/bilder/schnapp" {
					t.Errorf("gelöscht mit Ablage %q", ab)
				}
			}
			if hat := strings.Contains(fehler.String(), "/bilder/Screenshot_2.png"); hat != f.pfade {
				t.Errorf("stderr %q, Pfade erwartet: %v", fehler.String(), f.pfade)
			}
		})
	}
	a := &anbieterAttrappe{}
	if aus := a.anbieter().biete(nil, settings.KopieLoeschen, io.Discard); aus != kopieKeine || len(a.ablagen)+len(a.uebergeben) != 0 {
		t.Errorf("ohne Kopien: %d", aus)
	}
}

// Nachtrag 1 Punkt 6: Der Satz für den Agenten nennt die Kopie, nie ihren Pfad.
func TestKopieAgentText(t *testing.T) {
	if kopieKeine.agentText() != "" {
		t.Error("ohne Kopie ein Text")
	}
	for a, teil := range map[kopieAusgang]string{kopieGefragt: "asked", kopieGeloescht: "deleted", kopieBehalten: "kept",
		kopieNichtGefragt: "still there", kopieNichtGeloescht: "still there"} {
		if s := a.agentText(); !strings.Contains(s, teil) || !strings.Contains(s, "own copy") || strings.Contains(s, "/") {
			t.Errorf("%d: %q", a, s)
		}
	}
}

// Nach jeder Aufnahme über eine Quelle mit Kopien verfährt Schnapp mit ihnen, auch nach Abbruch und Fehler, und vor dem
// Editor; die Einstellung kommt aus dem Auftrag.
func TestAufnahmeBietetKopieAn(t *testing.T) {
	for _, f := range []struct {
		name string
		mach func(l *lauf, q *kopienQuelle)
		code int
	}{
		{"Erfolg", func(*lauf, *kopienQuelle) {}, exitOK},
		{"Fehler", func(_ *lauf, q *kopienQuelle) { q.alleErr = errors.New("kaputt") }, exitFehler},
		{"Abbruch", func(_ *lauf, q *kopienQuelle) { q.alleErr = fmt.Errorf("x: %w", capture.ErrAbgebrochen) }, exitAbgebrochen},
	} {
		t.Run(f.name, func(t *testing.T) {
			l := neuerLauf(t)
			q := &kopienQuelle{quelleAttrappe: l.q, ks: testKopien}
			f.mach(l, q)
			l.an.quelle = func(capture.Erkannt) (capture.Quelle, error) { return q, nil }
			var folge []string
			l.an.kopie = func(ks []capture.Kopie, wahl settings.Kopiewahl, _ io.Writer) kopieAusgang {
				folge = append(folge, fmt.Sprintf("kopie %d %s geschlossen=%v", len(ks), wahl, q.geschlossen))
				return kopieGefragt
			}
			l.an.bearbeiten = func(abgelegt) error { folge = append(folge, "editor"); return nil }
			code, _, fehler := l.fuehre(Auftrag{Modus: ModusBildschirm, Ziel: Bildschirmziel{Wahl: settings.WahlAlle},
				Editor: true, PortalKopie: settings.KopieLoeschen})
			if code != f.code {
				t.Fatalf("Exit %d, stderr %q", code, fehler)
			}
			if len(folge) == 0 || folge[0] != "kopie 2 delete geschlossen=true" {
				t.Errorf("Folge %v, erwartet zuerst die Kopie nach dem Schließen der Quelle", folge)
			}
			if f.code == exitOK && (len(folge) != 2 || folge[1] != "editor") {
				t.Errorf("Folge %v, erwartet danach den Editor", folge)
			}
		})
	}
	// Eine Quelle ohne Kopien (KWin): kein Aufruf.
	l := neuerLauf(t)
	l.an.kopie = func([]capture.Kopie, settings.Kopiewahl, io.Writer) kopieAusgang {
		t.Error("Kopie ohne Portal")
		return 0
	}
	if code, _, _ := l.fuehre(Auftrag{Modus: ModusBildschirm, Ziel: Bildschirmziel{Wahl: settings.WahlAlle}}); code != exitOK {
		t.Errorf("Exit %d", code)
	}
}

// plane übernimmt [capture] portal-copy in den Auftrag.
func TestPlanePortalKopie(t *testing.T) {
	e := settings.Voreinstellungen()
	e.PortalKopie = settings.KopieBehalten
	if a := plane(Aufruf{Modus: ModusBereich}, e); a.PortalKopie != settings.KopieBehalten {
		t.Errorf("PortalKopie %q", a.PortalKopie)
	}
}

// Nachtrag 1 Punkt 6 (F-1668): Das Ergebnis an den Agenten nennt die Kopie, auch wenn die Aufnahme scheitert; die
// Ablage ist die des Servers.
func TestMcpNenntKopie(t *testing.T) {
	for _, f := range []struct {
		name   string
		wahl   settings.Kopiewahl
		alle   error
		fehler bool
		teil   string
	}{
		{"ask", settings.KopieFragen, nil, false, "the user was asked"},
		{"delete", settings.KopieLoeschen, nil, false, "it was deleted"},
		{"Fehler nach der Aufnahme", settings.KopieFragen, errors.New("Lage passt nicht"), true, "the user was asked"},
	} {
		t.Run(f.name, func(t *testing.T) {
			l := neuerMcpLauf(t)
			q := &kopienQuelle{quelleAttrappe: l.q, ks: testKopien[:1]}
			q.alleErr = f.alle
			l.an.quelle = func(capture.Erkannt) (capture.Quelle, error) { return q, nil }
			lade := l.an.lade
			l.an.lade = func() (settings.Einstellungen, []string) {
				e, w := lade()
				e.PortalKopie = f.wahl
				return e, w
			}
			a := &anbieterAttrappe{}
			l.an.kopie = a.anbieter()
			r := l.rufe(t, "capture_screen", `{"all":true}`)
			if r.Fehler != f.fehler || !strings.Contains(text(r), f.teil) || strings.Contains(text(r), "Screenshot_1") {
				t.Errorf("Ergebnis %v %q, erwartet %q ohne Pfad", r.Fehler, text(r), f.teil)
			}
			soll := l.orte.Ablage
			for _, u := range a.uebergeben {
				if u.Ablage != soll {
					t.Errorf("Ablage %q, erwartet die des Servers %q", u.Ablage, soll)
				}
			}
			for _, ab := range a.ablagen {
				if ab != soll {
					t.Errorf("gelöscht mit Ablage %q, erwartet %q", ab, soll)
				}
			}
		})
	}
	// Ohne Kopien kein Zusatz.
	l := neuerMcpLauf(t)
	a := &anbieterAttrappe{}
	l.an.kopie = a.anbieter()
	if r := l.rufe(t, "capture_screen", `{"all":true}`); strings.Contains(text(r), "own copy") || len(a.uebergeben) != 0 {
		t.Errorf("ohne Portal: %q", text(r))
	}
}

// helferAttrappe ersetzt den Benachrichtigungsdienst des Helfers.
type helferAttrappe struct {
	klicks    chan notify.Aktion
	fragen    []string
	gezeigt   []string
	geloescht []string
	ablagen   []string
	loeschErr error
	frageErr  error
	aboErr    error
	reihe     []string
	zu        []uint32 // zurückgenommene Benachrichtigungen
	zuErr     error    // Schließen scheitert (Dienst lehnt ab oder hängt)
	stopp     chan os.Signal
	// ohneKnoepfe: Dienst ohne Fähigkeit actions; knoepfeErr: Abfrage scheitert (F-1672)
	ohneKnoepfe bool
	knoepfeErr  error
	// ersetzt: „KENNUNG|Titel|Text“ je Aufruf von ersetze (F-1707); ersetzeErr, zeigeErr lassen sie scheitern;
	// nachErsetzen läuft nach einem gelungenen Ersetzen (etwa das Signal des Servers).
	ersetzt      []string
	ersetzeErr   error
	zeigeErr     error
	nachErsetzen func()
	// gleicheKennung: ersetze liefert die Kennung der Frage (42) statt einer neuen.
	gleicheKennung bool
}

func (h *helferAttrappe) helfer(frist time.Duration) kopieHelfer {
	return kopieHelfer{
		knoepfe: func(context.Context) (bool, error) {
			h.reihe = append(h.reihe, "knoepfe")
			return !h.ohneKnoepfe, h.knoepfeErr
		},
		aktionen: func(context.Context, time.Duration) (<-chan notify.Aktion, error) {
			h.reihe = append(h.reihe, "abo")
			return h.klicks, h.aboErr
		},
		frage: func(_ context.Context, titel, text string, aktionen ...string) (uint32, error) {
			h.reihe = append(h.reihe, "frage")
			h.fragen = append(h.fragen, titel+"|"+text+"|"+strings.Join(aktionen, ","))
			return 42, h.frageErr
		},
		schliesse: func(_ context.Context, id uint32) error { h.zu = append(h.zu, id); return h.zuErr },
		zeige: func(_ context.Context, titel, text string) (uint32, error) {
			h.gezeigt = append(h.gezeigt, titel+"|"+text)
			return 1, h.zeigeErr
		},
		ersetze: func(_ context.Context, alt uint32, titel, text string) (uint32, error) {
			h.ersetzt = append(h.ersetzt, fmt.Sprintf("%d|%s|%s", alt, titel, text))
			if h.ersetzeErr != nil {
				return 0, h.ersetzeErr
			}
			if h.nachErsetzen != nil {
				h.nachErsetzen()
			}
			if h.gleicheKennung {
				return 42, nil
			}
			return 43, nil // der Dienst hat die Frage beim Klick geschlossen: neue Kennung
		},
		loesche: func(k capture.Kopie, ablage string) error {
			h.ablagen = append(h.ablagen, ablage)
			if h.loeschErr != nil {
				return h.loeschErr
			}
			h.geloescht = append(h.geloescht, k.Pfad)
			return nil
		},
		frist: frist,
		stopp: h.stopp,
	}
}

// meldungPuffer ist die Meldung an den Aufrufer (Deskriptor 3); zählt das Schließen.
type meldungPuffer struct {
	bytes.Buffer
	zu int
}

func (m *meldungPuffer) Close() error { m.zu++; return nil }

func uebergabe(t *testing.T, u kopieUebergabe) io.Reader {
	t.Helper()
	b, err := json.Marshal(u)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(b)
}

// F-1672 (Kritik Abschluss S19 S-2): Zeigt der Dienst keine Knöpfe oder scheitert die Abfrage, fragt der Helfer nicht,
// sondern meldet einen Fehler; der Aufrufer wertet das als „nicht gefragt“ und nennt den Pfad der Kopie.
func TestKopieHelferOhneKnoepfe(t *testing.T) {
	for _, f := range []struct {
		name string
		ohne bool
		err  error
	}{{"ohne actions", true, nil}, {"Abfrage scheitert", false, errors.New("kein Dienst")}} {
		h := &helferAttrappe{klicks: make(chan notify.Aktion), ohneKnoepfe: f.ohne, knoepfeErr: f.err}
		var m meldungPuffer
		code := h.helfer(time.Second).lauf(uebergabe(t, kopieUebergabe{Ablage: "/ablage",
			Kopien: []capture.Kopie{{Pfad: "/bilder/Screenshot.png"}}}), &m)
		if code == exitOK || !strings.HasPrefix(m.String(), kopieMeldungFehler) || m.zu != 1 {
			t.Errorf("%s: Code %d, Meldung %q, geschlossen %d", f.name, code, m.String(), m.zu)
		}
		if len(h.fragen) != 0 || len(h.geloescht) != 0 || slices.Contains(h.reihe, "abo") {
			t.Errorf("%s: trotzdem gefragt oder gelöscht: %v %v %v", f.name, h.reihe, h.fragen, h.geloescht)
		}
	}
	// Mit Knöpfen fragt die Abfrage zuerst, dann Abonnement und Frage.
	h := &helferAttrappe{klicks: make(chan notify.Aktion)}
	var m meldungPuffer
	h.helfer(10*time.Millisecond).lauf(uebergabe(t, kopieUebergabe{Ablage: "/ablage",
		Kopien: []capture.Kopie{{Pfad: "/bilder/Screenshot.png"}}}), &m)
	if len(h.reihe) < 3 || h.reihe[0] != "knoepfe" || h.reihe[1] != "abo" || h.reihe[2] != "frage" {
		t.Errorf("Reihenfolge %v", h.reihe)
	}
}

// Verify 4 Abschluss S19 N4-1: Nimmt der Helfer seine Frage zurück (Rücknahme des Servers oder Ablauf), endet er nur mit
// Exit 0, wenn das Schließen gelang; sonst mit Fehler, damit der Server selbst schließt.
func TestKopieHelferRuecknahmeMeldetSchliessen(t *testing.T) {
	u := kopieUebergabe{Ablage: "/ablage", Kopien: []capture.Kopie{{Pfad: "/bilder/Screenshot.png"}}}
	for _, f := range []struct {
		name  string
		stopp bool
		zuErr error
		code  int
	}{
		{"Rücknahme", true, nil, exitOK},
		{"Rücknahme, Schließen scheitert", true, errors.New("Dienst hängt"), exitFehler},
		{"Ablauf, Schließen scheitert", false, errors.New("Dienst hängt"), exitFehler},
	} {
		h := &helferAttrappe{klicks: make(chan notify.Aktion), zuErr: f.zuErr, stopp: make(chan os.Signal, 1)}
		frist := 20 * time.Millisecond
		if f.stopp {
			frist = time.Minute
			h.stopp <- syscall.SIGTERM
		}
		var m meldungPuffer
		if code := h.helfer(frist).lauf(uebergabe(t, u), &m); code != f.code || len(h.zu) != 1 || len(h.ablagen) != 0 {
			t.Errorf("%s: Exit %d (erwartet %d), zurückgenommen %v, gelöscht %v", f.name, code, f.code, h.zu, h.ablagen)
		}
	}
}

// Verify 5 Abschluss S19 Fund 2: Ohne Prozesszustand gilt der Ausgang als unklar, nicht als Panik.
func TestHelferErfolg(t *testing.T) {
	if helferErfolg(nil) {
		t.Error("nil gilt als Erfolg")
	}
	for _, f := range []struct {
		prog string
		want bool
	}{{"true", true}, {"false", false}} {
		c := exec.Command(f.prog)
		_ = c.Run()
		if got := helferErfolg(c.ProcessState); got != f.want {
			t.Errorf("%s: %v", f.prog, got)
		}
	}
}

// Verify 3 und 4 Abschluss S19 (N3-1, N4-1, N4-2, N4-4): Die Rücknahme gilt nur bei Exit 0 des Helfers als gelungen,
// auch wenn er schon vorher endete; ein Helfer, der nicht endet, oder ein Abbruch heißt „unklar“.
func TestWarteHelferEnde(t *testing.T) {
	if helferEndeFrist <= kopieAufbau {
		t.Errorf("Frist %v nicht über der Schließfrist des Helfers %v", helferEndeFrist, kopieAufbau)
	}
	zu := func() chan struct{} { c := make(chan struct{}); close(c); return c }
	for _, f := range []struct {
		name    string
		fertig  chan struct{}
		endet   bool // endet auf das Signal
		erfolg  bool
		abbruch bool
		want    bool
		signal  bool // Signal erwartet
	}{
		{"schon sauber beendet", zu(), false, true, false, true, false},
		{"schon beendet mit Fehler", zu(), false, false, false, false, false},
		{"endet sauber auf das Signal", make(chan struct{}), true, true, false, true, true},
		{"endet mit Fehler auf das Signal", make(chan struct{}), true, false, false, false, true},
		{"endet nicht", make(chan struct{}), false, true, false, false, true},
		{"Abbruch", make(chan struct{}), false, true, true, false, true},
	} {
		ctx, ende := context.WithCancel(context.Background())
		if f.abbruch {
			ende()
		}
		signalisiert := false
		signal := func() error {
			signalisiert = true
			if f.endet {
				close(f.fertig)
			}
			return nil
		}
		frist := 20 * time.Millisecond
		if f.abbruch {
			frist = time.Minute
		}
		if got := warteHelferEnde(ctx, signal, f.fertig, func() bool { return f.erfolg }, frist); got != f.want || signalisiert != f.signal {
			t.Errorf("%s: %v, signalisiert %v; erwartet %v, %v", f.name, got, signalisiert, f.want, f.signal)
		}
		ende()
	}
}

// Nachtrag 1 Punkt 3: Der Helfer abonniert vor der Benachrichtigung, meldet „ok“, löscht nur nach „Delete copy“ an
// seiner eigenen Benachrichtigung, und endet bei „Keep“ und nach der Frist, ohne zu löschen.
func TestKopieHelfer(t *testing.T) {
	i18n.Setze(nil)
	u := kopieUebergabe{Ablage: "/bilder/schnapp", Kopien: testKopien}
	t.Run("löschen", func(t *testing.T) {
		h := &helferAttrappe{klicks: make(chan notify.Aktion, 4)}
		h.klicks <- notify.Aktion{ID: 41, Schluessel: aktionKopieLoeschen} // fremde Benachrichtigung
		h.klicks <- notify.Aktion{ID: 42, Schluessel: "default"}           // Klick auf den Text
		h.klicks <- notify.Aktion{ID: 42, Schluessel: aktionKopieLoeschen}
		var m meldungPuffer
		if code := h.helfer(time.Minute).lauf(uebergabe(t, u), &m); code != exitOK {
			t.Fatalf("Exit %d", code)
		}
		if strings.TrimSpace(m.String()) != kopieMeldungOK+" 42" || m.zu != 1 {
			t.Errorf("Meldung %q, %d-mal geschlossen", m.String(), m.zu)
		}
		if strings.Join(h.reihe, ",") != "knoepfe,abo,frage" {
			t.Errorf("Reihenfolge %v, erwartet erst das Abonnement", h.reihe)
		}
		if len(h.geloescht) != 2 || h.ablagen[0] != "/bilder/schnapp" {
			t.Errorf("gelöscht %v mit %v", h.geloescht, h.ablagen)
		}
		if f := h.fragen[0]; !strings.Contains(f, "in /bilder: Screenshot_1.png, Screenshot_2.png") ||
			!strings.HasSuffix(f, "|delete,Delete copy,keep,Keep") || !strings.Contains(f, "2 copies") {
			t.Errorf("Frage %q", f)
		}
	})
	t.Run("fremde Kennung", func(t *testing.T) {
		h := &helferAttrappe{klicks: make(chan notify.Aktion, 2)}
		h.klicks <- notify.Aktion{ID: 41, Schluessel: aktionKopieLoeschen} // Knopf einer anderen Benachrichtigung
		h.klicks <- notify.Aktion{ID: 42, Schluessel: aktionKopieBehalten}
		var m meldungPuffer
		if code := h.helfer(time.Minute).lauf(uebergabe(t, u), &m); code != exitOK || len(h.ablagen) != 0 {
			t.Errorf("Exit %d, gelöscht %v", code, h.ablagen)
		}
	})
	t.Run("geschlossen", func(t *testing.T) {
		h := &helferAttrappe{klicks: make(chan notify.Aktion, 2)}
		h.klicks <- notify.Aktion{ID: 41, Geschlossen: true} // eine fremde
		h.klicks <- notify.Aktion{ID: 42, Geschlossen: true}
		var m meldungPuffer
		start := time.Now()
		if code := h.helfer(time.Minute).lauf(uebergabe(t, u), &m); code != exitOK || len(h.ablagen) != 0 || time.Since(start) > 5*time.Second {
			t.Errorf("Exit %d, gelöscht %v, Dauer %v", code, h.ablagen, time.Since(start))
		}
	})
	t.Run("behalten", func(t *testing.T) {
		h := &helferAttrappe{klicks: make(chan notify.Aktion, 1)}
		h.klicks <- notify.Aktion{ID: 42, Schluessel: aktionKopieBehalten}
		var m meldungPuffer
		if code := h.helfer(time.Minute).lauf(uebergabe(t, u), &m); code != exitOK || len(h.ablagen) != 0 {
			t.Errorf("Exit %d, gelöscht %v", code, h.ablagen)
		}
	})
	t.Run("Frist", func(t *testing.T) {
		h := &helferAttrappe{klicks: make(chan notify.Aktion)}
		var m meldungPuffer
		start := time.Now()
		if code := h.helfer(20*time.Millisecond).lauf(uebergabe(t, u), &m); code != exitOK || len(h.ablagen) != 0 {
			t.Errorf("Exit %d, gelöscht %v", code, h.ablagen)
		}
		if len(h.zu) != 1 || h.zu[0] != 42 { // keine toten Knöpfe (Kritik 10.12. K-1)
			t.Errorf("zurückgenommen %v, erwartet [42]", h.zu)
		}
		if d := time.Since(start); d > 5*time.Second {
			t.Errorf("Dauer %v", d)
		}
	})
	// F-1707, ADR-0079 Nachtrag 5: „Copy not deleted“ ersetzt die Frage, mit Ordner und Dateinamen; der Helfer wartet
	// weiter, bis der Nutzer sie schließt (unter der neuen Kennung) oder der Server sie zurücknimmt.
	t.Run("Löschen scheitert", func(t *testing.T) {
		h := &helferAttrappe{klicks: make(chan notify.Aktion, 3), loeschErr: capture.ErrKopieGeaendert}
		h.klicks <- notify.Aktion{ID: 42, Schluessel: aktionKopieLoeschen}
		h.klicks <- notify.Aktion{ID: 42, Geschlossen: true} // die alte Frage: zählt nicht mehr
		h.klicks <- notify.Aktion{ID: 43, Geschlossen: true}
		var m meldungPuffer
		if code := h.helfer(time.Minute).lauf(uebergabe(t, kopieUebergabe{Ablage: u.Ablage, Kopien: testKopien[:1]}), &m); code != exitOK {
			t.Errorf("Exit %d", code)
		}
		if len(h.ersetzt) != 1 || !strings.HasPrefix(h.ersetzt[0], "0|Copy not deleted|") || !strings.Contains(h.ersetzt[0], "1 copy of the screenshot in /bilder: Screenshot_1.png.") ||
			!strings.Contains(h.ersetzt[0], "redactions") {
			t.Errorf("ersetzt %v", h.ersetzt)
		}
		// Kritik 11.12. K-1: erst die Frage (42) schließen, dann eine neue Meldung; deren Schließen beendet den Helfer.
		if len(h.gezeigt) != 0 || !slices.Equal(h.zu, []uint32{42}) || len(h.klicks) != 0 {
			t.Errorf("gezeigt %v, geschlossen %v, %d Signale ungelesen", h.gezeigt, h.zu, len(h.klicks))
		}
	})
	// Kritik 11.12. K-1: Vergibt der Dienst für die neue Meldung die Kennung der Frage, ist ein wartendes Schließen
	// nicht zuzuordnen; der Helfer nimmt die Meldung mit Ort gleich zurück und meldet nur die Anzahl.
	t.Run("Löschen scheitert, Dienst vergibt dieselbe Kennung", func(t *testing.T) {
		h := &helferAttrappe{klicks: make(chan notify.Aktion, 2), loeschErr: capture.ErrKopieGeaendert, gleicheKennung: true}
		h.klicks <- notify.Aktion{ID: 42, Schluessel: aktionKopieLoeschen}
		h.klicks <- notify.Aktion{ID: 42, Geschlossen: true}
		var m meldungPuffer
		if code := h.helfer(time.Minute).lauf(uebergabe(t, kopieUebergabe{Ablage: u.Ablage, Kopien: testKopien[:1]}), &m); code != exitOK {
			t.Errorf("Exit %d", code)
		}
		if !slices.Equal(h.zu, []uint32{42, 42}) || len(h.gezeigt) != 1 || strings.Contains(h.gezeigt[0], "Screenshot_1") {
			t.Errorf("geschlossen %v, gezeigt %v", h.zu, h.gezeigt)
		}
	})
	t.Run("Löschen scheitert, Server nimmt zurück", func(t *testing.T) {
		stopp := make(chan os.Signal, 1)
		h := &helferAttrappe{klicks: make(chan notify.Aktion, 1), loeschErr: capture.ErrKopieGeaendert, stopp: stopp,
			nachErsetzen: func() { stopp <- syscall.SIGTERM }}
		h.klicks <- notify.Aktion{ID: 42, Schluessel: aktionKopieLoeschen}
		var m meldungPuffer
		if code := h.helfer(time.Minute).lauf(uebergabe(t, kopieUebergabe{Ablage: u.Ablage, Kopien: testKopien[:1]}), &m); code != exitOK {
			t.Errorf("Exit %d", code)
		}
		if !slices.Equal(h.zu, []uint32{42, 43}) { // die Frage, dann die Meldung mit Ort unter ihrer Kennung
			t.Errorf("zurückgenommen %v, erwartet [42 43]", h.zu)
		}
	})
	t.Run("Löschen scheitert, Frist", func(t *testing.T) {
		h := &helferAttrappe{klicks: make(chan notify.Aktion, 1), loeschErr: capture.ErrKopieGeaendert}
		h.klicks <- notify.Aktion{ID: 42, Schluessel: aktionKopieLoeschen}
		var m meldungPuffer
		if code := h.helfer(50*time.Millisecond).lauf(uebergabe(t, kopieUebergabe{Ablage: u.Ablage, Kopien: testKopien[:1]}), &m); code != exitOK {
			t.Errorf("Exit %d", code)
		}
		if !slices.Equal(h.zu, []uint32{42, 43}) {
			t.Errorf("zurückgenommen %v, erwartet [42 43]", h.zu)
		}
	})
	// Verify 4502bb5b V-2: dieselbe Kennung und das Zurücknehmen scheitert → Exit-Fehler, damit der Server schließt.
	t.Run("dieselbe Kennung, Zurücknehmen scheitert", func(t *testing.T) {
		h := &helferAttrappe{klicks: make(chan notify.Aktion, 1), loeschErr: capture.ErrKopieGeaendert, gleicheKennung: true,
			zuErr: errors.New("abgelehnt")}
		h.klicks <- notify.Aktion{ID: 42, Schluessel: aktionKopieLoeschen}
		var m meldungPuffer
		if code := h.helfer(time.Minute).lauf(uebergabe(t, kopieUebergabe{Ablage: u.Ablage, Kopien: testKopien[:1]}), &m); code != exitFehler {
			t.Errorf("Exit %d, erwartet Fehler", code)
		}
	})
	// Rückfall: Ersetzen scheitert → die Meldung nur mit der Anzahl (nicht unter der Rücknahme, also ohne Ort);
	// scheitert auch sie, endet der Helfer mit Fehler, damit der Server selbst schließt und erneut fragt.
	t.Run("Ersetzen scheitert", func(t *testing.T) {
		for _, f := range []struct {
			zeigeErr error
			code     int
		}{{nil, exitOK}, {errors.New("kein Dienst"), exitFehler}} {
			h := &helferAttrappe{klicks: make(chan notify.Aktion, 1), loeschErr: capture.ErrKopieGeaendert,
				ersetzeErr: errors.New("abgelehnt"), zeigeErr: f.zeigeErr}
			h.klicks <- notify.Aktion{ID: 42, Schluessel: aktionKopieLoeschen}
			var m meldungPuffer
			if code := h.helfer(time.Minute).lauf(uebergabe(t, kopieUebergabe{Ablage: u.Ablage, Kopien: testKopien[:1]}), &m); code != f.code {
				t.Errorf("zeigen %v: Exit %d, erwartet %d", f.zeigeErr, code, f.code)
			}
			if len(h.gezeigt) != 1 || strings.Contains(h.gezeigt[0], "Screenshot_1") || strings.Contains(h.gezeigt[0], "/bilder") || !strings.Contains(h.gezeigt[0], "1 copy") {
				t.Errorf("Meldung %v", h.gezeigt)
			}
			if !slices.Equal(h.zu, []uint32{42}) { // nur die Frage
				t.Errorf("geschlossen %v, erwartet [42]", h.zu)
			}
		}
	})
	// Verify 7 Abschluss S19 V-1: Die Meldung zählt nur, was liegen blieb, mit Mehrzahl.
	for _, f := range []struct {
		name   string
		bleibt map[string]bool
		text   string
	}{
		{"eine von zwei", map[string]bool{testKopien[1].Pfad: true}, "did not delete 1 copy of the screenshot in /bilder: Screenshot_2.png."},
		{"beide", map[string]bool{testKopien[0].Pfad: true, testKopien[1].Pfad: true}, "did not delete 2 copies of the screenshot in /bilder: Screenshot_1.png, Screenshot_2.png."},
	} {
		h := &helferAttrappe{}
		k := h.helfer(time.Minute)
		k.loesche = func(kp capture.Kopie, _ string) error {
			if f.bleibt[kp.Pfad] {
				return capture.ErrKopieGeaendert
			}
			return nil
		}
		if neu, code, steht := k.loescheAlle(testKopien, "/ablage", 42); neu != 43 || code != exitOK || !steht || len(h.ersetzt) != 1 || !strings.Contains(h.ersetzt[0], f.text) {
			t.Errorf("%s: Kennung %d, Exit %d, steht %v, Meldung %v, erwartet %q", f.name, neu, code, steht, h.ersetzt, f.text)
		}
		// Auch der Rückfall ohne Ort zählt nur die gebliebenen.
		h.ersetzeErr = errors.New("abgelehnt")
		anzahl := f.text[:strings.Index(f.text, " of the")] + " "
		if _, code, steht := k.loescheAlle(testKopien, "/ablage", 42); code != exitOK || steht || len(h.gezeigt) != 1 || !strings.Contains(h.gezeigt[0], anzahl) {
			t.Errorf("%s Rückfall: Exit %d, steht %v, Meldung %v, erwartet %q", f.name, code, steht, h.gezeigt, anzahl)
		}
	}
	for name, f := range map[string]struct {
		h     *helferAttrappe
		ein   string
		meldg string
	}{
		"kein JSON":       {&helferAttrappe{}, "quatsch", "keine Kopien"},
		"keine Kopien":    {&helferAttrappe{}, `{"library":"/a","copies":[]}`, "keine Kopien"},
		"relative Ablage": {&helferAttrappe{}, `{"library":"a","copies":[{"path":"/b"}]}`, "keine Ablage"},
		"Abo scheitert":   {&helferAttrappe{aboErr: errors.New("kein Bus")}, `{"library":"/a","copies":[{"path":"/b"}]}`, "kein Bus"},
		"Frage scheitert": {&helferAttrappe{frageErr: errors.New("kein Dienst")}, `{"library":"/a","copies":[{"path":"/b"}]}`, "kein Dienst"},
	} {
		t.Run(name, func(t *testing.T) {
			var m meldungPuffer
			if code := f.h.helfer(time.Minute).lauf(strings.NewReader(f.ein), &m); code != exitFehler {
				t.Errorf("Exit %d", code)
			}
			if !strings.HasPrefix(m.String(), kopieMeldungFehler) || !strings.Contains(m.String(), f.meldg) || m.zu != 1 {
				t.Errorf("Meldung %q", m.String())
			}
			if len(f.h.ablagen) != 0 {
				t.Error("gelöscht")
			}
		})
	}
}

// Kritik 10.12. K-4: Der MCP-Server stellt höchstens eine Frage. Vor der nächsten Aufnahme nimmt er die offene zurück
// (sonst stünde sie im Bild) und fragt danach für alle noch vorhandenen Kopien zusammen.
func TestMcpEineFrageFuerAlleKopien(t *testing.T) {
	ordner := t.TempDir()
	datei := func(name string) capture.Kopie {
		p := filepath.Join(ordner, name)
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		return capture.Kopie{Pfad: p}
	}
	l := neuerMcpLauf(t)
	q := &kopienQuelle{quelleAttrappe: l.q, ks: []capture.Kopie{datei("eins.png")}}
	l.an.quelle = func(capture.Erkannt) (capture.Quelle, error) {
		l.schritte = append(l.schritte, "aufnahme")
		return q, nil
	}
	a := &anbieterAttrappe{schritte: &l.schritte}
	l.an.kopie = a.anbieter()
	l.an.kopieOffen = new(offeneKopien)
	l.an.hinweis = nil // ohne eigenen Hinweis: die Wartezeit gilt allein der Frage
	if r := l.rufe(t, "capture_screen", `{"all":true}`); r.Fehler {
		t.Fatalf("erste Aufnahme: %q", text(r))
	}
	q.ks = []capture.Kopie{datei("zwei.png")}
	l.schritte = nil
	if r := l.rufe(t, "capture_screen", `{"all":true}`); r.Fehler || !strings.Contains(text(r), "own copy") {
		t.Fatalf("zweite Aufnahme: %q", text(r))
	}
	// F-1674: über den Helfer zurückgenommen (nicht über die Verbindung des Servers), dann die Wartezeit, dann die
	// Aufnahme: Das ausblendende Popup mit Ordner und Dateinamen steht nicht im Bild.
	if i := slices.Index(l.schritte, "zurueck:101"); i < 0 || !slices.Equal(l.schritte[i:min(i+3, len(l.schritte))], []string{"zurueck:101", "warte-hinweis", "aufnahme"}) {
		t.Errorf("Schritte %v: erwartet zurueck:101, warte-hinweis, aufnahme", l.schritte)
	}
	if slices.Contains(l.schritte, "schliesse:101") {
		t.Errorf("Schritte %v: Frage des Helfers über die Verbindung des Servers geschlossen", l.schritte)
	}
	if len(a.uebergeben) != 2 || len(a.uebergeben[1].Kopien) != 2 {
		t.Fatalf("Übergaben %+v, erwartet zweite mit beiden Kopien", a.uebergeben)
	}
	// Eine inzwischen gelöschte Kopie wird nicht erneut angeboten; ohne neue Kopie erfährt der Agent nichts.
	if err := os.Remove(a.uebergeben[1].Kopien[0].Pfad); err != nil {
		t.Fatal(err)
	}
	q.ks = nil
	if r := l.rufe(t, "capture_screen", `{"all":true}`); r.Fehler || strings.Contains(text(r), "own copy") {
		t.Fatalf("dritte Aufnahme: %q", text(r))
	}
	if len(a.uebergeben) != 3 || len(a.uebergeben[2].Kopien) != 1 {
		t.Errorf("dritte Übergabe %+v, erwartet nur die verbliebene Kopie", a.uebergeben[2:])
	}
}

// F-1684 (Verify Abschluss S19 N-3): Fragt der Helfer nicht (etwa ein Dienst ohne Knöpfe), zeigt der Server Ordner und
// Dateinamen der Kopie in einer Benachrichtigung, merkt sie sich und nimmt sie vor der nächsten Aufnahme zurück (F-490).
// Der Agent bekommt den Pfad nicht.
func TestMcpKopieOhneFrageMitHinweis(t *testing.T) {
	ordner := t.TempDir()
	p := filepath.Join(ordner, "eins.png")
	if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	l := neuerMcpLauf(t)
	q := &kopienQuelle{quelleAttrappe: l.q, ks: []capture.Kopie{{Pfad: p}}}
	l.an.quelle = func(capture.Erkannt) (capture.Quelle, error) {
		l.schritte = append(l.schritte, "aufnahme")
		return q, nil
	}
	a := &anbieterAttrappe{helferErr: errors.New("Benachrichtigungsdienst ohne Knöpfe")}
	l.an.kopie = a.anbieter()
	l.an.kopieOffen = new(offeneKopien)
	r := l.rufe(t, "capture_screen", `{"all":true}`)
	if r.Fehler || !strings.Contains(text(r), "still there") || strings.Contains(text(r), "eins.png") {
		t.Fatalf("erste Aufnahme: %q", text(r))
	}
	hinweis := slices.IndexFunc(l.schritte, func(s string) bool {
		return strings.HasPrefix(s, "hinweis:") && strings.Contains(s, "eins.png") && strings.Contains(s, ordner)
	})
	if hinweis < 0 || l.an.kopieOffen.id == 0 {
		t.Fatalf("Schritte %v, gemerkt %+v: kein Hinweis mit Ordner und Datei", l.schritte, *l.an.kopieOffen)
	}
	id := l.an.kopieOffen.id
	q.ks = nil
	l.schritte = nil
	if r := l.rufe(t, "capture_screen", `{"all":true}`); r.Fehler {
		t.Fatalf("zweite Aufnahme: %q", text(r))
	}
	// F-1674: Der Hinweis nennt Ordner und Dateinamen; er wird vor der Wartezeit geschlossen, nicht erst danach.
	i, w, j := slices.Index(l.schritte, fmt.Sprintf("schliesse:%d", id)), slices.Index(l.schritte, "warte-hinweis"), slices.Index(l.schritte, "aufnahme")
	if i < 0 || w < 0 || !(i < w && w < j) {
		t.Errorf("Schritte %v: Hinweis auf die Kopie nicht vor der Wartezeit zurückgenommen", l.schritte)
	}
}

// Verify 3 Abschluss S19 N3-1: Endet der Helfer nicht auf das Signal (tot, hängt), schließt der Server die Frage
// selbst, vor der Wartezeit und der Aufnahme.
func TestMcpKopieFrageRueckfallOhneHelfer(t *testing.T) {
	p := filepath.Join(t.TempDir(), "eins.png")
	if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	l := neuerMcpLauf(t)
	q := &kopienQuelle{quelleAttrappe: l.q, ks: []capture.Kopie{{Pfad: p}}}
	l.an.quelle = func(capture.Erkannt) (capture.Quelle, error) {
		l.schritte = append(l.schritte, "aufnahme")
		return q, nil
	}
	a := &anbieterAttrappe{schritte: &l.schritte, helferTot: true}
	l.an.kopie = a.anbieter()
	l.an.kopieOffen = new(offeneKopien)
	l.an.hinweis = nil
	if r := l.rufe(t, "capture_screen", `{"all":true}`); r.Fehler {
		t.Fatalf("erste Aufnahme: %q", text(r))
	}
	l.schritte = nil
	if r := l.rufe(t, "capture_screen", `{"all":true}`); r.Fehler {
		t.Fatalf("zweite Aufnahme: %q", text(r))
	}
	if i := slices.Index(l.schritte, "zurueck:101"); i < 0 || !slices.Equal(l.schritte[i:min(i+4, len(l.schritte))], []string{"zurueck:101", "schliesse:101", "warte-hinweis", "aufnahme"}) {
		t.Errorf("Schritte %v: erwartet zurueck:101, schliesse:101, warte-hinweis, aufnahme", l.schritte)
	}
	// Ohne eigenes Schließen (N4-3) bleibt es unklar: trotzdem warten, nicht sofort aufnehmen.
	l.an.schliesse = nil
	l.schritte = nil
	if r := l.rufe(t, "capture_screen", `{"all":true}`); r.Fehler {
		t.Fatalf("dritte Aufnahme: %q", text(r))
	}
	if i := slices.Index(l.schritte, "zurueck:102"); i < 0 || !slices.Equal(l.schritte[i:min(i+3, len(l.schritte))], []string{"zurueck:102", "warte-hinweis", "aufnahme"}) {
		t.Errorf("Schritte %v: ohne eigenes Schließen erwartet zurueck:102, warte-hinweis, aufnahme", l.schritte)
	}
}

// F-1674: Bricht die Wartezeit nach der Rücknahme ab, kommt die Frage wieder: Sonst stünde die Kopie bis zur nächsten
// Aufnahme ohne Hinweis da.
func TestMcpKopieFrageNachAbbruchWieder(t *testing.T) {
	p := filepath.Join(t.TempDir(), "eins.png")
	if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	l := neuerMcpLauf(t)
	q := &kopienQuelle{quelleAttrappe: l.q, ks: []capture.Kopie{{Pfad: p}}}
	l.an.quelle = func(capture.Erkannt) (capture.Quelle, error) { return q, nil }
	a := &anbieterAttrappe{schritte: &l.schritte}
	l.an.kopie = a.anbieter()
	l.an.kopieOffen = new(offeneKopien)
	l.an.hinweis = nil
	if r := l.rufe(t, "capture_screen", `{"all":true}`); r.Fehler {
		t.Fatalf("erste Aufnahme: %q", text(r))
	}
	q.ks = nil
	l.an.warte = func(_ context.Context, d time.Duration) error {
		if d == hinweisWeg {
			return context.Canceled
		}
		return nil
	}
	r := l.rufe(t, "capture_screen", `{"all":true}`)
	if !r.Fehler || !strings.Contains(text(r), "Cancelled") || strings.Contains(text(r), "own copy") {
		t.Fatalf("abgebrochene Aufnahme: %q", text(r))
	}
	if len(a.uebergeben) != 2 || len(a.uebergeben[1].Kopien) != 1 || l.an.kopieOffen.id != 102 {
		t.Errorf("Übergaben %+v, offen %+v: Frage nach dem Abbruch nicht erneut gestellt", a.uebergeben, *l.an.kopieOffen)
	}
}

// Verify 2 Abschluss S19 N2-1, N2-2: portal-copy = delete, eine alte Kopie ließ sich nicht löschen. Bei der nächsten
// Aufnahme wird die neue gelöscht: Der Agent erfährt „gelöscht“, der Hinweis nennt nur die geblieben alte. Bleibt auch
// die neue liegen, erfährt er „still there“ und der Hinweis nennt beide.
func TestMcpKopieLoeschenNenntNurGebliebene(t *testing.T) {
	for _, f := range []struct {
		name      string
		neuBleibt bool
		teil      string
		namen     []string
	}{
		{"neue gelöscht", false, "it was deleted", []string{"alt.png"}},
		{"neue geblieben", true, "it is still there", []string{"neu.png", "alt.png"}},
	} {
		t.Run(f.name, func(t *testing.T) {
			ordner := t.TempDir()
			datei := func(name string) capture.Kopie {
				p := filepath.Join(ordner, name)
				if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
					t.Fatal(err)
				}
				return capture.Kopie{Pfad: p}
			}
			l := neuerMcpLauf(t)
			q := &kopienQuelle{quelleAttrappe: l.q, ks: []capture.Kopie{datei("alt.png")}}
			l.an.quelle = func(capture.Erkannt) (capture.Quelle, error) { return q, nil }
			lade := l.an.lade
			l.an.lade = func() (settings.Einstellungen, []string) {
				e, w := lade()
				e.PortalKopie = settings.KopieLoeschen
				return e, w
			}
			l.an.kopie = kopieAnbieter{
				loesche: func(k capture.Kopie, _ string) error {
					if b := filepath.Base(k.Pfad); b == "alt.png" || (f.neuBleibt && b == "neu.png") {
						return capture.ErrKopieGeaendert
					}
					return os.Remove(k.Pfad)
				},
				starteHelfer: func(kopieUebergabe) (helferLauf, error) {
					t.Error("delete startet keinen Helfer")
					return helferLauf{}, errors.New("nein")
				},
			}
			l.an.kopieOffen = new(offeneKopien)
			if r := l.rufe(t, "capture_screen", `{"all":true}`); r.Fehler || !strings.Contains(text(r), "it is still there") {
				t.Fatalf("erste Aufnahme: %q", text(r))
			}
			q.ks = []capture.Kopie{datei("neu.png")}
			l.schritte = nil
			r := l.rufe(t, "capture_screen", `{"all":true}`)
			if r.Fehler || !strings.Contains(text(r), f.teil) || strings.Contains(text(r), "alt.png") || strings.Contains(text(r), "neu.png") {
				t.Fatalf("zweite Aufnahme: %q, erwartet %q ohne Dateinamen", text(r), f.teil)
			}
			var hinweis string
			for _, s := range l.schritte {
				if strings.HasPrefix(s, "hinweis:") && strings.Contains(s, ordner) {
					hinweis = s
				}
			}
			for _, n := range []string{"alt.png", "neu.png"} {
				if soll := slices.Contains(f.namen, n); strings.Contains(hinweis, n) != soll {
					t.Errorf("Hinweis %q: %s genannt = %v, erwartet %v", hinweis, n, !soll, soll)
				}
			}
			if len(l.an.kopieOffen.ks) != len(f.namen) {
				t.Errorf("gemerkt %+v, erwartet %v", l.an.kopieOffen.ks, f.namen)
			}
		})
	}
}

// Kritik 10.12. K-9: Nur genau das Helferargument startet den Helfer, und vorher schließt er Geerbtes ab 4 (3 bleibt
// die Meldung an den Aufrufer).
func TestKopieHelferEinstieg(t *testing.T) {
	var ab []int
	schliesse := func(n int) []int { ab = append(ab, n); return nil }
	lauf := func() int { return 7 }
	if code, ok := kopieHelferEinstieg([]string{portalKopieArgument}, schliesse, lauf); !ok || code != 7 || len(ab) != 1 || ab[0] != 4 {
		t.Errorf("Helfer: %d %v, geschlossen ab %v", code, ok, ab)
	}
	for _, args := range [][]string{nil, {"--region"}, {portalKopieArgument, "x"}} {
		ab = nil
		if _, ok := kopieHelferEinstieg(args, schliesse, lauf); ok || len(ab) != 0 {
			t.Errorf("%q: als Helfer gestartet", args)
		}
	}
}

// Verify 2 Abschluss S19 N2-1, Kommandozeile: Nach „delete“ nennt die Benachrichtigung nur die Kopie, die geblieben ist.
func TestAufnahmeKopieMeldetNurGebliebene(t *testing.T) {
	ordner := t.TempDir()
	var ks []capture.Kopie
	for _, n := range []string{"weg.png", "da.png"} {
		p := filepath.Join(ordner, n)
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		ks = append(ks, capture.Kopie{Pfad: p})
	}
	l := neuerLauf(t)
	q := &kopienQuelle{quelleAttrappe: l.q, ks: ks}
	l.an.quelle = func(capture.Erkannt) (capture.Quelle, error) { return q, nil }
	l.an.kopie = func(ks []capture.Kopie, _ settings.Kopiewahl, _ io.Writer) kopieAusgang {
		if err := os.Remove(ks[0].Pfad); err != nil {
			t.Fatal(err)
		}
		return kopieNichtGeloescht
	}
	var gemeldet []string
	l.an.melde = func(text string) { gemeldet = append(gemeldet, text) }
	if code, _, fehler := l.fuehre(Auftrag{Modus: ModusBildschirm, Ziel: Bildschirmziel{Wahl: settings.WahlAlle},
		PortalKopie: settings.KopieLoeschen}); code != exitOK {
		t.Fatalf("Exit %d, stderr %q", code, fehler)
	}
	alle := strings.Join(gemeldet, "\n")
	if strings.Contains(alle, "weg.png") || !strings.Contains(alle, "da.png") {
		t.Errorf("gemeldet %q, erwartet nur da.png", gemeldet)
	}
}

// F-1689: Der Hinweis auf eine liegen gebliebene Kopie hat keine Ablaufzeit (meldeBleibend). Schließt der Nutzer ihn
// (NotificationClosed, Grund 2), nennt der Server diese Kopien nicht wieder; abgelaufen (1), zurückgenommen (3) und
// fremde Hinweise zählen nicht. Ohne Abonnement kommt er nach jeder Aufnahme wieder.
func TestMcpKopieHinweisBleibtBisGeschlossen(t *testing.T) {
	type lauf struct {
		l       *mcpLauf
		q       *kopienQuelle
		klicks  chan notify.Aktion
		abos    int
		aboErr  error
		gezeigt []uint32
	}
	neu := func(t *testing.T, aboErr error) (*lauf, string) {
		p := filepath.Join(t.TempDir(), "eins.png")
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		w := &lauf{l: neuerMcpLauf(t), klicks: make(chan notify.Aktion), aboErr: aboErr}
		w.q = &kopienQuelle{quelleAttrappe: w.l.q, ks: []capture.Kopie{{Pfad: p}}}
		w.l.an.quelle = func(capture.Erkannt) (capture.Quelle, error) { return w.q, nil }
		w.l.an.kopie = (&anbieterAttrappe{helferErr: errors.New("Benachrichtigungsdienst ohne Knöpfe")}).anbieter()
		w.l.an.kopieOffen = new(offeneKopien)
		w.l.an.kopieAbo = new(kopieHinweisAbo)
		w.l.an.aktionen = func(_ context.Context, aufbau time.Duration) (<-chan notify.Aktion, error) {
			w.abos++
			w.l.schritte = append(w.l.schritte, "abo")
			if aufbau != kopieAufbau {
				t.Errorf("Aufbau %v", aufbau)
			}
			if w.aboErr != nil {
				return nil, w.aboErr
			}
			return w.klicks, nil
		}
		w.l.an.meldeBleibend = func(_ context.Context, titel, text string) (uint32, error) {
			id := uint32(200 + len(w.gezeigt))
			w.gezeigt = append(w.gezeigt, id)
			w.l.schritte = append(w.l.schritte, "bleibend:"+text)
			return id, nil
		}
		return w, p
	}
	// schicke stellt ein Signal zu und wartet, bis das Abonnement es verarbeitet hat (das zweite Signal wird erst
	// angenommen, wenn das erste vermerkt ist).
	schicke := func(w *lauf, a notify.Aktion) {
		w.klicks <- a
		w.klicks <- notify.Aktion{}
	}
	nimm := func(t *testing.T, w *lauf) []string {
		t.Helper()
		w.l.schritte = nil
		if r := w.l.rufe(t, "capture_screen", `{"all":true}`); r.Fehler {
			t.Fatalf("Aufnahme: %q", text(r))
		}
		w.q.ks = nil
		return w.l.schritte
	}
	bleibend := func(s []string) int {
		n := 0
		for _, x := range s {
			if strings.HasPrefix(x, "bleibend:") && strings.Contains(x, "eins.png") {
				n++
			}
		}
		return n
	}

	t.Run("Grund 2 beendet die Wiederholung", func(t *testing.T) {
		w, _ := neu(t, nil)
		s := nimm(t, w)
		a, b := slices.Index(s, "abo"), slices.IndexFunc(s, func(x string) bool { return strings.HasPrefix(x, "bleibend:") })
		if a < 0 || b < 0 || a > b {
			t.Fatalf("Schritte %v: erwartet Abonnement vor dem bleibenden Hinweis", s)
		}
		// Der Hinweis auf die Aufnahme selbst bleibt der gewöhnliche (melde, 8 s).
		if !slices.ContainsFunc(s, func(x string) bool { return strings.HasPrefix(x, "hinweis:") }) {
			t.Errorf("Schritte %v: Aufnahme-Hinweis fehlt", s)
		}
		for _, g := range []uint32{notify.GrundAbgelaufen, notify.GrundZurueckgenommen} {
			schicke(w, notify.Aktion{ID: w.gezeigt[len(w.gezeigt)-1], Geschlossen: true, Grund: g})
			if s := nimm(t, w); bleibend(s) != 1 {
				t.Fatalf("Grund %d: Schritte %v, erwartet den Hinweis erneut", g, s)
			}
		}
		// Ein fremder Hinweis, vom Nutzer geschlossen, zählt nicht; ebensowenig ein Klick ohne Schließen.
		schicke(w, notify.Aktion{ID: 999, Geschlossen: true, Grund: notify.GrundVomNutzer})
		schicke(w, notify.Aktion{ID: w.gezeigt[len(w.gezeigt)-1], Schluessel: "x", Grund: notify.GrundVomNutzer})
		if s := nimm(t, w); bleibend(s) != 1 {
			t.Fatalf("fremd: Schritte %v, erwartet den Hinweis erneut", s)
		}
		schicke(w, notify.Aktion{ID: w.gezeigt[len(w.gezeigt)-1], Geschlossen: true, Grund: notify.GrundVomNutzer})
		if s := nimm(t, w); bleibend(s) != 0 {
			t.Fatalf("Grund 2: Schritte %v, Hinweis kam wieder", s)
		}
		if w.abos != 1 {
			t.Errorf("%d Abonnements, erwartet eines", w.abos)
		}
		// Eine neue Kopie wird wieder gezeigt, die geschlossene nicht mitgenannt.
		p2 := filepath.Join(t.TempDir(), "zwei.png")
		if err := os.WriteFile(p2, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		w.q.ks = []capture.Kopie{{Pfad: p2}}
		s = nimm(t, w)
		if !slices.ContainsFunc(s, func(x string) bool { return strings.HasPrefix(x, "bleibend:") && strings.Contains(x, "zwei.png") }) || bleibend(s) != 0 {
			t.Errorf("Schritte %v: erwartet nur die neue Kopie", s)
		}
	})

	// Verify 4502bb5b V-4: Ein Schließen für eine Kennung, die erst später vergeben wird, gilt nicht für den neuen
	// Hinweis (vorZeigen vergisst frühe Schließen).
	t.Run("altes Schließen gilt nicht für einen neuen Hinweis", func(t *testing.T) {
		w, _ := neu(t, nil)
		if s := nimm(t, w); bleibend(s) != 1 {
			t.Fatalf("erste Aufnahme: %v", s)
		}
		schicke(w, notify.Aktion{ID: 201, Geschlossen: true, Grund: notify.GrundVomNutzer}) // die nächste Kennung
		if s := nimm(t, w); bleibend(s) != 1 || w.gezeigt[len(w.gezeigt)-1] != 201 {
			t.Fatalf("zweite Aufnahme: %v, gezeigt %v", s, w.gezeigt)
		}
		if s := nimm(t, w); bleibend(s) != 1 {
			t.Errorf("dritte Aufnahme: %v — Hinweis 201 galt als vom Nutzer geschlossen", s)
		}
	})
	t.Run("ohne Abonnement immer wieder", func(t *testing.T) {
		w, _ := neu(t, errors.New("kein Bus"))
		for i := range 3 {
			if s := nimm(t, w); bleibend(s) != 1 {
				t.Fatalf("Aufnahme %d: Schritte %v", i, s)
			}
		}
		if w.abos != 3 { // jeder Hinweis versucht es erneut
			t.Errorf("%d Abonnement-Versuche, erwartet 3", w.abos)
		}
	})
}

// F-1689: Das Abonnement merkt nur eigene Hinweise; geschlossene fremde wachsen die Liste nicht.
func TestKopieHinweisAboNurEigene(t *testing.T) {
	a := new(kopieHinweisAbo)
	a.beobachte(5)
	a.beobachte(0) // keine Kennung: nichts
	a.geschlossen(999)
	a.geschlossen(5)
	if len(a.beobachtet) != 1 || !a.vergiss(5) || len(a.beobachtet) != 0 || a.vergiss(5) {
		t.Errorf("beobachtet %v", a.beobachtet)
	}
	// Kritik 11.12. K-9: Ein Schließen, das vor beobachte eintrifft, zählt trotzdem; gemerkt werden höchstens acht.
	a.geschlossen(6)
	a.beobachte(6)
	if !a.vergiss(6) {
		t.Error("frühes Schließen verloren")
	}
	for i := uint32(100); i < 120; i++ {
		a.geschlossen(i)
	}
	if len(a.frueh) != 8 {
		t.Errorf("%d frühe Kennungen gemerkt, höchstens 8", len(a.frueh))
	}
	// Verify 4502bb5b V-4: frühe Schließen gelten nur bis zum nächsten Hinweis und werden verbraucht.
	a.geschlossen(9)
	a.vorZeigen()
	a.beobachte(9)
	if a.vergiss(9) {
		t.Error("Schließen von vor dem Hinweis gilt für ihn")
	}
	a.geschlossen(10)
	a.beobachte(10)
	a.beobachte(11)
	if !a.vergiss(10) || a.vergiss(11) || len(a.frueh) != 0 {
		t.Errorf("frueh %v nicht verbraucht", a.frueh)
	}
	var nichts *kopieHinweisAbo // abgeschaltet: alles ohne Wirkung
	nichts.beobachte(1)
	nichts.starte(nil, nil)
	if nichts.vergiss(1) {
		t.Error("abgeschaltetes Abonnement meldet geschlossen")
	}
}

// Kritik 11.12. K-2: Endet der Server, nimmt er den Hinweis mit Ordner und Dateinamen zurück; ein späterer Server kennt
// seine Kennung nicht. K-9: Hat der Nutzer ihn schon geschlossen, wird nicht noch einmal geschlossen.
func TestMcpNimmtHinweisAmEndeZurueck(t *testing.T) {
	if probeGuard() != nil {
		return // Probe-Build außerhalb des virtuellen KWin: der Server startet nicht (wie TestLaufeMcpEndeZuEnde)
	}
	for _, nutzerZu := range []bool{false, true} {
		l := neuerMcpLauf(t)
		l.an.kopieOffen = &offeneKopien{id: 77, ks: []capture.Kopie{{Pfad: "/bilder/x.png"}}}
		l.an.kopieAbo = new(kopieHinweisAbo)
		l.an.kopieAbo.beobachte(77)
		if nutzerZu {
			l.an.kopieAbo.geschlossen(77)
		}
		var aus, fehler bytes.Buffer
		if code := laufeMcp(strings.NewReader(""), &aus, &fehler, l.an); code != exitOK {
			t.Fatalf("Exit %d: %s", code, fehler.String())
		}
		geschlossen := slices.Contains(l.schritte, "schliesse:77")
		if geschlossen == nutzerZu || l.an.kopieOffen.id != 0 {
			t.Errorf("vom Nutzer geschlossen %v: Schritte %v, offen %+v", nutzerZu, l.schritte, *l.an.kopieOffen)
		}
	}
}

// schreibtNie scheitert an jedem Schreiben: Ende des Servers durch einen Schreibfehler.
type schreibtNie struct{}

func (schreibtNie) Write([]byte) (int, error) { return 0, errors.New("Leser weg") }

// F-1740 (Verify 4502bb5b V-7): Die Rücknahme am Serverende gilt für jedes Ende (Eingabe zu Ende, Schreibfehler,
// Signal), mit eigener Frist, die nach dem Warten auf den Helfer noch Zeit für den Rückfall lässt. Sagt der Helfer,
// er habe geschlossen, schließt der Server nicht noch einmal; sonst schließt er selbst.
func TestMcpRuecknahmeAmEndeJedesEnde(t *testing.T) {
	if probeGuard() != nil {
		return // Probe-Build außerhalb des virtuellen KWin: der Server startet nicht (wie TestLaufeMcpEndeZuEnde)
	}
	type lauf struct {
		name      string
		helfer    *bool // nil: eigener Hinweis; sonst Antwort des Helfers
		ende      string
		wantExit  int
		wantSchli bool
	}
	ja, nein := true, false
	for _, f := range []lauf{
		{"Eingabe zu Ende, Helfer schließt", &ja, "eingabe", exitOK, false},
		{"Eingabe zu Ende, Helfer scheitert", &nein, "eingabe", exitOK, true},
		{"Schreibfehler, eigener Hinweis", nil, "schreibfehler", exitFehler, true},
		{"Schreibfehler, Helfer scheitert", &nein, "schreibfehler", exitFehler, true},
		{"Signal, eigener Hinweis", nil, "signal", exitOK, true},
		{"Signal, Helfer schließt", &ja, "signal", exitOK, false},
	} {
		t.Run(f.name, func(t *testing.T) {
			l := neuerMcpLauf(t)
			l.an.kopieOffen = &offeneKopien{id: 77, ks: []capture.Kopie{{Pfad: "/bilder/x.png"}}}
			l.an.kopieAbo = new(kopieHinweisAbo)
			l.an.kopieAbo.beobachte(77)
			if f.helfer != nil {
				antwort := *f.helfer
				l.an.kopieOffen.zurueck = func(ctx context.Context) bool {
					l.schritte = append(l.schritte, "zurueck")
					// Der Helfer darf bis helferEndeFrist warten; danach braucht der Rückfall noch Zeit (V-3).
					dl, ok := ctx.Deadline()
					if rest := time.Until(dl); !ok || rest < helferEndeFrist+kopieAufbau-time.Second {
						t.Errorf("Frist der Rücknahme: %v (gesetzt %v), braucht mehr als %v", rest, ok, helferEndeFrist)
					}
					if ctx.Err() != nil {
						return false
					}
					return antwort
				}
			}
			var ein io.Reader = strings.NewReader("")
			var aus io.Writer = new(bytes.Buffer)
			switch f.ende {
			case "schreibfehler":
				ein = strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}` + "\n")
				aus = schreibtNie{}
			case "signal":
				pr, pw := io.Pipe()
				t.Cleanup(func() { pw.Close() })
				ein = pr
				alteAn, alteAb := meldeAn, meldeAb
				t.Cleanup(func() { meldeAn, meldeAb = alteAn, alteAb })
				meldeAn = func(c chan<- os.Signal, _ ...os.Signal) {
					go func() { c <- syscall.SIGTERM }()
				}
				meldeAb = func(chan<- os.Signal) {}
			}
			var fehler bytes.Buffer
			fertig := make(chan int, 1)
			go func() { fertig <- laufeMcp(ein, aus, &fehler, l.an) }()
			var code int
			select {
			case code = <-fertig:
			case <-time.After(30 * time.Second):
				t.Fatal("Server endet nicht")
			}
			if code != f.wantExit {
				t.Errorf("Exit %d, erwartet %d: %s", code, f.wantExit, fehler.String())
			}
			if (f.helfer != nil) != slices.Contains(l.schritte, "zurueck") {
				t.Errorf("Helfer gefragt: Schritte %v", l.schritte)
			}
			if got := slices.Contains(l.schritte, "schliesse:77"); got != f.wantSchli {
				t.Errorf("selbst geschlossen %v, erwartet %v: Schritte %v", got, f.wantSchli, l.schritte)
			}
			if slices.Contains(l.schritte, "schliesse-abgebrochen:77") || l.an.kopieOffen.id != 0 {
				t.Errorf("Schritte %v, offen %+v", l.schritte, *l.an.kopieOffen)
			}
		})
	}
}
