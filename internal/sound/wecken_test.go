// SPDX-License-Identifier: GPL-3.0-or-later

package sound

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// leitung ist eine Attrappe der Eingabe-Leitung: zählt Bytes, merkt Nullen und das Schließen.
type leitung struct {
	mu          sync.Mutex
	n           int
	nurNullen   bool
	zu          bool
	nachBytes   int // ab so vielen Bytes scheitert Write (Programm liest nicht mehr); 0 = nie
	geschrieben chan struct{}
}

func (l *leitung) Write(b []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.zu || l.nachBytes > 0 && l.n >= l.nachBytes {
		return 0, io.ErrClosedPipe
	}
	if bytes.ContainsFunc(b, func(r rune) bool { return r != 0 }) {
		l.nurNullen = false
	}
	l.n += len(b)
	select {
	case l.geschrieben <- struct{}{}:
	default:
	}
	time.Sleep(time.Millisecond) // wie eine Leitung, die auf das Abspielen wartet
	return len(b), nil
}

func (l *leitung) Close() error {
	l.mu.Lock()
	l.zu = true
	l.mu.Unlock()
	return nil
}

// mitWeckNaehten: programme sind vorhanden, startFehler je Name; gestartet sammelt Aufrufe. Der Hintergrund läuft
// wirklich nebenläufig; fertig meldet sein Ende.
func mitWeckNaehten(t *testing.T, programme []string, startFehler map[string]error) (*[][]string, *leitung, chan struct{}) {
	t.Helper()
	altS, altE, altH, altF, altN, altA := suche, starteMitEingabe, imHintergrund, weckFrist, weckNachlauf, weckAnlauf
	t.Cleanup(func() {
		suche, starteMitEingabe, imHintergrund, weckFrist, weckNachlauf, weckAnlauf = altS, altE, altH, altF, altN, altA
	})
	gestartet := new([][]string)
	l := &leitung{nurNullen: true, geschrieben: make(chan struct{}, 1)}
	fertig := make(chan struct{})
	suche = func(n string) (string, error) {
		if slices.Contains(programme, n) {
			return "/bin/" + n, nil
		}
		return "", errors.New("fehlt")
	}
	starteMitEingabe = func(p string, a ...string) (io.WriteCloser, func() error, func(), error) {
		*gestartet = append(*gestartet, append([]string{p}, a...))
		for name, err := range startFehler {
			if p == "/bin/"+name {
				return nil, nil, nil, err
			}
		}
		return l, func() error { return nil }, func() {}, nil
	}
	imHintergrund = func(f func()) { go func() { f(); close(fertig) }() }
	return gestartet, l, fertig
}

func warteAuf(t *testing.T, c <-chan struct{}, was string) {
	t.Helper()
	select {
	case <-c:
	case <-time.After(5 * time.Second):
		t.Fatalf("%s kam nicht binnen 5 s", was)
	}
}

// pw-play zuerst, mit Rohdaten von der Standardeingabe; es kommen nur Nullen an; Stopp schließt die Leitung, mehrfach
// rufbar.
func TestWeckePwPlay(t *testing.T) {
	gestartet, l, fertig := mitWeckNaehten(t, []string{"pw-play", "paplay"}, nil)
	stopp, p := Wecke()
	if p != "/bin/pw-play" {
		t.Errorf("Programm %q", p)
	}
	want := []string{"/bin/pw-play", "--raw", "--rate", "48000", "--channels", "2", "--format", "s16", "-"}
	if len(*gestartet) != 1 || !slices.Equal((*gestartet)[0], want) {
		t.Fatalf("gestartet %v", *gestartet)
	}
	warteAuf(t, l.geschrieben, "Stille")
	stopp()
	stopp()
	warteAuf(t, fertig, "Ende nach Stopp")
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.zu || l.n == 0 || !l.nurNullen {
		t.Errorf("zu %v, Bytes %d, nur Nullen %v", l.zu, l.n, l.nurNullen)
	}
}

// Ohne pw-play oder wenn es nicht startet: paplay mit seinen Angaben.
func TestWeckePaplayRueckfall(t *testing.T) {
	for _, fall := range []struct {
		programme []string
		fehler    map[string]error
	}{
		{[]string{"paplay"}, nil},
		{[]string{"pw-play", "paplay"}, map[string]error{"pw-play": errors.New("startet nicht")}},
	} {
		gestartet, _, fertig := mitWeckNaehten(t, fall.programme, fall.fehler)
		stopp, p := Wecke()
		if p != "/bin/paplay" {
			t.Errorf("%v: Programm %q", fall.programme, p)
		}
		letzter := (*gestartet)[len(*gestartet)-1]
		if !slices.Equal(letzter, []string{"/bin/paplay", "--raw", "--rate=48000", "--channels=2", "--format=s16le"}) {
			t.Errorf("paplay mit %v", letzter)
		}
		stopp()
		warteAuf(t, fertig, "Ende nach Stopp")
	}
}

// Ohne Programm: nichts gestartet, Stopp wirkungslos.
func TestWeckeOhneProgramm(t *testing.T) {
	gestartet, _, _ := mitWeckNaehten(t, nil, nil)
	stopp, p := Wecke()
	stopp()
	if p != "" || len(*gestartet) != 0 {
		t.Errorf("Programm %q, gestartet %v", p, *gestartet)
	}
}

// Die harte Zeitgrenze beendet den Strom auch ohne Stopp; ein Programm, das nicht mehr liest, ebenso.
func TestWeckeEndetVonSelbst(t *testing.T) {
	_, l, fertig := mitWeckNaehten(t, []string{"pw-play"}, nil)
	weckFrist = 30 * time.Millisecond
	Wecke()
	warteAuf(t, fertig, "Ende nach der Frist")
	l.mu.Lock()
	if !l.zu {
		t.Error("Leitung nach der Frist offen")
	}
	l.mu.Unlock()

	_, l, fertig = mitWeckNaehten(t, []string{"pw-play"}, nil)
	weckFrist = time.Hour // nur das Lesen-Ende darf hier beenden
	l.nachBytes = weckStueck * 2
	Wecke()
	warteAuf(t, fertig, "Ende, wenn das Programm nicht mehr liest")
}

// Die Obergrenze bleibt eine harte Grenze im Minutenbereich (Wächter-Regel: Ende ohne Eingriff).
func TestWeckDauer(t *testing.T) {
	if WeckDauer <= 60*time.Second || WeckDauer > 5*time.Minute {
		t.Errorf("WeckDauer %v: muss den Countdown (bis 60 s) überdauern und begrenzt bleiben", WeckDauer)
	}
}

// Die echte Naht: das Kind liest die Leitung, Schließen beendet es, und es erbt WAYLAND_SOCKET nicht.
func TestStarteMitEingabeEcht(t *testing.T) {
	ziel := filepath.Join(t.TempDir(), "gelesen")
	t.Setenv("WAYLAND_SOCKET", "7")
	ein, warte, _, err := starteMitEingabe("/bin/sh", "-c", `wc -c > "$1"; printf '%s' "${WAYLAND_SOCKET:-leer}" >> "$1"`, "sh", ziel)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ein.Write(make([]byte, 1234)); err != nil {
		t.Fatal(err)
	}
	if err := ein.Close(); err != nil {
		t.Fatal(err)
	}
	if err := warte(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(ziel)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(strings.Fields(string(b)), " "); got != "1234 leer" {
		t.Errorf("Kind sah %q", got)
	}
}

// Kritik B-1: Eine echte Leitung, deren Programm hängt und nie liest — Stopp wie Frist beenden den Lauf trotzdem; das
// Programm wird nach dem Nachlauf beendet (über das beim Start erhaltene Handle).
func TestWeckeBlockierteLeitung(t *testing.T) {
	for _, mitStopp := range []bool{true, false} {
		_, _, fertig := mitWeckNaehten(t, []string{"pw-play"}, nil)
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { r.Close(); w.Close() })
		beendet := make(chan struct{})
		starteMitEingabe = func(string, ...string) (io.WriteCloser, func() error, func(), error) {
			return w, func() error { <-beendet; return nil }, func() { close(beendet) }, nil
		}
		weckNachlauf = 50 * time.Millisecond
		if mitStopp {
			weckFrist = time.Hour
		} else {
			weckFrist = 200 * time.Millisecond
		}
		stopp, _ := Wecke()
		time.Sleep(300 * time.Millisecond) // die Leitung läuft voll, das Schreiben blockiert
		if mitStopp {
			stopp()
		}
		warteAuf(t, fertig, "Ende bei voller Leitung")
		select {
		case <-beendet:
		default:
			t.Errorf("Stopp %v: das hängende Programm wurde nicht beendet", mitStopp)
		}
	}
}

// F-1594 (Kritik B-5): Startet pw-play, endet aber sofort (alte Fassung ohne --raw, kein PipeWire), weckt paplay. Endet
// ein Programm erst nach dem Anlauf oder nach Stopp, kommt kein Rückfall.
func TestWeckeRueckfallWennProgrammSofortEndet(t *testing.T) {
	for _, fall := range []struct {
		name       string
		pwBytes    int // nach so vielen Bytes liest pw-play nicht mehr
		anlauf     time.Duration
		paplayWill bool
	}{
		{"pw-play endet sofort", 1, time.Second, true},
		{"pw-play endet nach dem Anlauf", weckStueck * 40, 5 * time.Millisecond, false},
	} {
		t.Run(fall.name, func(t *testing.T) {
			gestartet, _, fertig := mitWeckNaehten(t, []string{"pw-play", "paplay"}, nil)
			weckAnlauf = fall.anlauf
			pa := &leitung{nurNullen: true, geschrieben: make(chan struct{}, 1)}
			starteMitEingabe = func(p string, a ...string) (io.WriteCloser, func() error, func(), error) {
				*gestartet = append(*gestartet, append([]string{p}, a...))
				if p == "/bin/pw-play" {
					return &leitung{nurNullen: true, nachBytes: fall.pwBytes, geschrieben: make(chan struct{}, 1)},
						func() error { return nil }, func() {}, nil
				}
				return pa, func() error { return nil }, func() {}, nil
			}
			stopp, p := Wecke()
			if p != "/bin/pw-play" {
				t.Errorf("zuerst gestartet %q", p)
			}
			if fall.paplayWill {
				warteAuf(t, pa.geschrieben, "Stille über paplay")
				stopp()
				warteAuf(t, fertig, "Ende nach Stopp")
			} else {
				warteAuf(t, fertig, "Ende ohne Rückfall")
				stopp()
			}
			var namen []string
			for _, g := range *gestartet {
				namen = append(namen, g[0])
			}
			will := []string{"/bin/pw-play"}
			if fall.paplayWill {
				will = append(will, "/bin/paplay")
			}
			if !slices.Equal(namen, will) {
				t.Errorf("gestartet %v, will %v", namen, will)
			}
			pa.mu.Lock()
			defer pa.mu.Unlock()
			if fall.paplayWill && !pa.zu {
				t.Error("Leitung von paplay nach Stopp offen")
			}
		})
	}
}

// Die Obergrenze gilt für alle Programme zusammen: Ein Rückfall verlängert sie nicht.
func TestWeckeRueckfallInnerhalbDerFrist(t *testing.T) {
	gestartet, _, fertig := mitWeckNaehten(t, []string{"pw-play", "paplay"}, nil)
	weckFrist = 150 * time.Millisecond
	starteMitEingabe = func(p string, a ...string) (io.WriteCloser, func() error, func(), error) {
		*gestartet = append(*gestartet, append([]string{p}, a...))
		n := 0
		if p == "/bin/pw-play" {
			n = 1
		}
		return &leitung{nurNullen: true, nachBytes: n, geschrieben: make(chan struct{}, 1)}, func() error { return nil }, func() {}, nil
	}
	start := time.Now()
	Wecke()
	warteAuf(t, fertig, "Ende an der Frist")
	if d := time.Since(start); d > time.Second {
		t.Errorf("Ende nach %v, die Frist war 150 ms", d)
	}
	if len(*gestartet) != 2 {
		t.Errorf("gestartet %v", *gestartet)
	}
}

// zeitLeitung nimmt Stille bis zum Zeitpunkt bis an und scheitert danach (das Programm hört auf zu lesen) oder nach
// dem Schließen.
type zeitLeitung struct {
	bis time.Time
	zu  atomic.Bool
}

func (z *zeitLeitung) Write(b []byte) (int, error) {
	if z.zu.Load() || time.Now().After(z.bis) {
		return 0, io.ErrClosedPipe
	}
	time.Sleep(time.Millisecond)
	return len(b), nil
}

func (z *zeitLeitung) Close() error { z.zu.Store(true); return nil }

// Sitzungskritik 10.12. K-2: Hört pw-play auf zu lesen und kommt Stopp, bevor sein Ende abgeholt ist, startet kein
// Rückfall mehr.
func TestWeckeKeinRueckfallNachStopp(t *testing.T) {
	gestartet, _, fertig := mitWeckNaehten(t, []string{"pw-play", "paplay"}, nil)
	freigabe := make(chan struct{})
	amWarten := make(chan struct{})
	starteMitEingabe = func(p string, a ...string) (io.WriteCloser, func() error, func(), error) {
		*gestartet = append(*gestartet, append([]string{p}, a...))
		if p == "/bin/pw-play" {
			return &zeitLeitung{}, func() error { close(amWarten); <-freigabe; return nil }, func() {}, nil
		}
		return &zeitLeitung{bis: time.Now().Add(time.Hour)}, func() error { return nil }, func() {}, nil
	}
	stopp, _ := Wecke()
	warteAuf(t, amWarten, "Ende von pw-play")
	stopp()
	close(freigabe)
	warteAuf(t, fertig, "Ende nach Stopp")
	if len(*gestartet) != 1 {
		t.Errorf("nach Stopp gestartet %v", *gestartet)
	}
}

// Sitzungskritik 10.12. K-2: Die Frist gilt für alle Programme zusammen. pw-play liest 250 ms und hört dann auf, die
// Frist ist 400 ms: paplay darf nur den Rest bekommen (Ende um 400 ms), nicht eine neue volle Frist (um 650 ms).
func TestWeckeGemeinsameFrist(t *testing.T) {
	gestartet, _, fertig := mitWeckNaehten(t, []string{"pw-play", "paplay"}, nil)
	weckFrist = 400 * time.Millisecond
	start := time.Now()
	starteMitEingabe = func(p string, a ...string) (io.WriteCloser, func() error, func(), error) {
		*gestartet = append(*gestartet, append([]string{p}, a...))
		bis := time.Now().Add(time.Hour)
		if p == "/bin/pw-play" {
			bis = start.Add(250 * time.Millisecond)
		}
		return &zeitLeitung{bis: bis}, func() error { return nil }, func() {}, nil
	}
	Wecke()
	warteAuf(t, fertig, "Ende an der Frist")
	if d := time.Since(start); d > 560*time.Millisecond {
		t.Errorf("Ende nach %v, die gemeinsame Frist war 400 ms", d)
	}
	if len(*gestartet) != 2 {
		t.Errorf("gestartet %v", *gestartet)
	}
}
